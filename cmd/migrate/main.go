package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"strings"
	"time"

	collectormigrations "outsighter/internal/collector/migrations"
	"outsighter/internal/config"
	eventmigrations "outsighter/internal/event/migrations"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/database"
	"github.com/pressly/goose/v3/lock"
)

type store struct {
	name       string
	fsys       fs.FS
	extensions []string
}

var stores = map[string]store{
	collectormigrations.Database: {
		collectormigrations.Database, collectormigrations.FS, collectormigrations.Extensions,
	},
	eventmigrations.Database: {
		eventmigrations.Database, eventmigrations.FS, eventmigrations.Extensions,
	},
}

func main() {
	var (
		target  = flag.String("db", "", "database to migrate ('all' for migration all of them)")
		action  = flag.String("action", "up", "up, down, status, or version")
		host    = flag.String("host", envOr("POSTGRES_HOST", "localhost"), "postgres host")
		port    = flag.String("port", envOr("POSTGRES_PORT", "5432"), "postgres port")
		user    = flag.String("user", envOr("POSTGRES_USER", "postgres"), "postgres user")
		pass    = flag.String("password", envOr("POSTGRES_PASSWORD", "postgres"), "postgres password")
		sslMode = flag.String("sslmode", envOr("POSTGRES_SSLMODE", config.DefaultPostgresSSLMode), "postgres sslmode")
	)
	flag.Parse()

	if *target == "" {
		log.Fatalf("-db is required (one of: %s, all)", strings.Join(storeNames(), ", "))
	}

	targets, err := resolve(*target)
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	adminDSN := config.PostgresDSN(*host, *port, *user, *pass, "postgres", *sslMode)

	for _, s := range targets {
		prefix := strings.ToUpper(s.name)
		role := s.name
		rolePassword := envOr(prefix+"_DATABASE_PASSWORD", s.name)
		schema := envOr(prefix+"_DATABASE_SCHEMA", s.name)

		if err := ensureRole(ctx, adminDSN, role, rolePassword); err != nil {
			log.Fatalf("%s: %v", s.name, err)
		}
		if err := ensureDatabase(ctx, adminDSN, s.name, role); err != nil {
			log.Fatalf("%s: %v", s.name, err)
		}

		targetAdminDSN := config.PostgresDSN(*host, *port, *user, *pass, s.name, *sslMode)
		if err := ensureSchema(ctx, targetAdminDSN, s, schema, role); err != nil {
			log.Fatalf("%s: %v", s.name, err)
		}

		serviceDSN := config.PostgresDSN(*host, *port, role, rolePassword, s.name, *sslMode)
		if err := run(ctx, s, serviceDSN, *action); err != nil {
			log.Fatalf("%s: %v", s.name, err)
		}
	}
}

func ensureRole(ctx context.Context, adminDSN, role, password string) error {
	db, err := sql.Open("pgx", adminDSN)
	if err != nil {
		return fmt.Errorf("opening admin connection: %w", err)
	}
	defer db.Close()

	var exists bool
	err = db.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = $1)`, role).Scan(&exists)
	if err != nil {
		return fmt.Errorf("checking for role: %w", err)
	}

	template := "CREATE ROLE %I LOGIN PASSWORD %L"
	if exists {
		template = "ALTER ROLE %I WITH LOGIN PASSWORD %L"
	}

	var statement string
	err = db.QueryRowContext(ctx,
		`SELECT format($1::text, $2::text, $3::text)`, template, role, password).Scan(&statement)
	if err != nil {
		return fmt.Errorf("building role statement: %w", err)
	}
	if _, err := db.ExecContext(ctx, statement); err != nil {
		return fmt.Errorf("ensuring role: %w", err)
	}

	if !exists {
		log.Printf("%s: created role", role)
	}
	return nil
}

func ensureSchema(ctx context.Context, adminDSN string, s store, schema, role string) error {
	db, err := sql.Open("pgx", adminDSN)
	if err != nil {
		return fmt.Errorf("opening admin connection: %w", err)
	}
	defer db.Close()

	for _, extension := range s.extensions {
		var statement string
		err := db.QueryRowContext(ctx,
			`SELECT format('CREATE EXTENSION IF NOT EXISTS %I', $1::text)`, extension).Scan(&statement)
		if err != nil {
			return fmt.Errorf("building extension statement: %w", err)
		}
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("installing extension %s: %w", extension, err)
		}
	}

	var statement string
	err = db.QueryRowContext(ctx,
		`SELECT format('CREATE SCHEMA IF NOT EXISTS %I AUTHORIZATION %I', $1::text, $2::text)`,
		schema, role).Scan(&statement)
	if err != nil {
		return fmt.Errorf("building schema statement: %w", err)
	}
	if _, err := db.ExecContext(ctx, statement); err != nil {
		return fmt.Errorf("creating schema: %w", err)
	}

	err = db.QueryRowContext(ctx,
		`SELECT format('ALTER ROLE %I IN DATABASE %I SET search_path = %I, public', $1::text, $2::text, $3::text)`,
		role, s.name, schema).Scan(&statement)
	if err != nil {
		return fmt.Errorf("building search_path statement: %w", err)
	}
	if _, err := db.ExecContext(ctx, statement); err != nil {
		return fmt.Errorf("setting search_path: %w", err)
	}

	return nil
}

func run(ctx context.Context, s store, dsn, action string) error {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return fmt.Errorf("opening: %w", err)
	}
	defer db.Close()

	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("connecting: %w", err)
	}

	// Without this, two replicas starting together can both decide a migration
	// is unapplied and both try to apply it.
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return fmt.Errorf("building lock: %w", err)
	}

	provider, err := goose.NewProvider(database.DialectPostgres, db, s.fsys,
		goose.WithSessionLocker(locker))
	if err != nil {
		return fmt.Errorf("building provider: %w", err)
	}

	switch action {
	case "up":
		results, err := provider.Up(ctx)
		if err != nil {
			return err
		}
		if len(results) == 0 {
			log.Printf("%s: already up to date", s.name)
			return nil
		}
		for _, r := range results {
			log.Printf("%s: applied %d %s in %s", s.name, r.Source.Version, r.Source.Path, r.Duration.Round(time.Millisecond))
		}

	case "down":
		result, err := provider.Down(ctx)
		if err != nil {
			return err
		}
		log.Printf("%s: rolled back %d %s", s.name, result.Source.Version, result.Source.Path)

	case "status":
		status, err := provider.Status(ctx)
		if err != nil {
			return err
		}
		for _, st := range status {
			state := "pending"
			if st.State == goose.StateApplied {
				state = "applied"
			}
			log.Printf("%s: %-8s %d %s", s.name, state, st.Source.Version, st.Source.Path)
		}

	case "version":
		version, err := provider.GetDBVersion(ctx)
		if err != nil {
			return err
		}
		log.Printf("%s: version %d", s.name, version)

	default:
		return fmt.Errorf("unknown action %q", action)
	}

	return nil
}

func ensureDatabase(ctx context.Context, adminDSN, name, role string) error {
	db, err := sql.Open("pgx", adminDSN)
	if err != nil {
		return fmt.Errorf("opening admin connection: %w", err)
	}
	defer db.Close()

	var exists bool
	err = db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)`, name).Scan(&exists)
	if err != nil {
		return fmt.Errorf("checking for database: %w", err)
	}

	template := "CREATE DATABASE %I OWNER %I"
	if exists {
		template = "ALTER DATABASE %I OWNER TO %I"
	}

	var statement string
	err = db.QueryRowContext(ctx,
		`SELECT format($1::text, $2::text, $3::text)`, template, name, role).Scan(&statement)
	if err != nil {
		return fmt.Errorf("building database statement: %w", err)
	}
	if _, err := db.ExecContext(ctx, statement); err != nil {
		return fmt.Errorf("ensuring database: %w", err)
	}

	if !exists {
		log.Printf("%s: created database owned by %s", name, role)
	}
	return nil
}

func resolve(target string) ([]store, error) {
	if target == "all" {
		out := make([]store, 0, len(stores))
		for _, name := range storeNames() {
			out = append(out, stores[name])
		}
		return out, nil
	}

	s, ok := stores[target]
	if !ok {
		return nil, fmt.Errorf("unknown database %q (want one of: %s, all)", target, strings.Join(storeNames(), ", "))
	}
	return []store{s}, nil
}

func storeNames() []string {
	return []string{collectormigrations.Database, eventmigrations.Database}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
