package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"

	router "github.com/Thrashy190/Ushortener/internal/adapter/http"
	"github.com/Thrashy190/Ushortener/internal/app"
	"github.com/Thrashy190/Ushortener/internal/config"
)

var (
	version = "dev"
	commit  = "none"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	// Create Router Engine (Gin)
	r := router.New(router.RouterDeps{
		Version: version,
		Commit:  commit,
	})

	// Create Server
	srv := app.CreateServer(cfg, r)

	// Run Server
	go func() {
		log.Printf("listening on %s", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	// graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	<-ctx.Done()
	stop()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
}
