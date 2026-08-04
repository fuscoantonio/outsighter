package server

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"outsighter/internal/event/store"
	"outsighter/internal/ui/assets"
	uiConfig "outsighter/internal/ui/config"
	"outsighter/internal/ui/handler"

	"github.com/gin-gonic/gin"
)

const shutdownGrace = 10 * time.Second

func Initialize() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := uiConfig.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	eventStore, err := store.New(ctx, cfg.EventsDSN)
	if err != nil {
		log.Fatal(err)
	}
	defer eventStore.Close()

	app, err := assets.Dist()
	if err != nil {
		log.Fatalf("reading embedded app: %v", err)
	}
	if !assets.Built() {
		log.Print("no frontend embedded; serving the API only")
	}

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           newRouter(eventStore, cfg.Map, app, assets.Built()),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("ui listening on %s", server.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server failed: %v", err)
		}
	}()

	<-ctx.Done()
	log.Print("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownGrace)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}

func newRouter(eventStore *store.Store, mapConfig uiConfig.Map, app fs.FS, built bool) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())

	events := handler.NewEvents(eventStore)
	config := handler.NewConfig(handler.Config{
		Map: handler.MapConfig{Bounds: mapConfig.Bounds},
	})

	api := router.Group("/api")
	{
		api.GET("/config", config.Get)
		api.GET("/events", events.List)
		api.GET("/events/:id", events.Get)
	}

	router.GET("/healthz", func(context *gin.Context) {
		context.String(http.StatusOK, "ok")
	})

	router.NoRoute(handler.Static(app, built))

	return router
}
