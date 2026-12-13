package main

import (
	"log"
	"net/http"
	"time"

	"github.com/CR1MS0N-Operator/nightforge/internal/api"
	"github.com/CR1MS0N-Operator/nightforge/internal/collector"
	"github.com/CR1MS0N-Operator/nightforge/internal/config"
)

func main() {
	cfg := config.Load()
	collector.SetDataDir(cfg.DataDir)

	if err := config.ValidateListenAddr(cfg.ListenAddr); err != nil {
		log.Fatalf("unsafe listen address %q: %v", cfg.ListenAddr, err)
	}

	log.Printf("TETHER harness control plane starting on %s", cfg.ListenAddr)
	router := api.NewRouterWithConfig(cfg)
	server := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
		// WriteTimeout stays unset because /api/v1/events is a long-lived SSE stream.
	}

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
