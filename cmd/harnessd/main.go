package main

import (
	"log"
	"net/http"

	"github.com/CR1MS0N-Operator/nightforge/internal/api"
	"github.com/CR1MS0N-Operator/nightforge/internal/collector"
	"github.com/CR1MS0N-Operator/nightforge/internal/config"
)

func main() {
	cfg := config.Load()
	collector.SetDataDir(cfg.DataDir)

	token, err := cfg.ResolveToken()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	log.Printf("TETHER harness control plane starting on %s", cfg.ListenAddr)
	router := api.NewRouter(cfg.ListenAddr, token)

	if err := http.ListenAndServe(cfg.ListenAddr, router); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
