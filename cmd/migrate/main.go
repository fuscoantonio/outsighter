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

	collectormigrations "vita/internal/collector/migrations"
	"vita/internal/config"
	eventmigrations "vita/internal/event/migrations"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/database"
	"github.com/pressly/goose/v3/lock"
)

type store struct {
	name string
	fsys fs.FS
}

var stores = map[string]store{
	collectormigrations.Database: {collectormigrations.Database, collectormigrations.FS},
	eventmigrations.Database:     {eventmigrations.Database, eventmigrations.FS},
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
	dsn := func(db string) string {
		return config.PostgresDSN(*host, *port, *user, *pass, db, *sslMode)
	}

	for _, s := range targets {
		if err := ensureDatabase(ctx, dsn("postgres"), s.name); err != nil {
			log.Fatalf("%s: %v", s.name, err)
		}
		if err := run(ctx, s, dsn(s.name), *action); err != nil {
			log.Fatalf("%s: %v", s.name, err)
		}
	}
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

func ensureDatabase(ctx context.Context, adminDSN, name string) error {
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
	if exists {
		return nil
	}

	if _, err := db.ExecContext(ctx, fmt.Sprintf("CREATE DATABASE %q", name)); err != nil {
		return fmt.Errorf("creating database: %w", err)
	}
	log.Printf("%s: created database", name)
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
