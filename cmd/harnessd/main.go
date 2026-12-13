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

	if !config.IsLoopbackListenAddr(cfg.ListenAddr) {
		log.Fatalf("refusing non-loopback listen_addr %q: harnessd authentication is local-only", cfg.ListenAddr)
	}
	token, tokenPath, err := config.LoadOrCreateAuthToken()
	if err != nil {
		log.Fatalf("dashboard auth token: %v", err)
	}

	log.Printf("TETHER harness control plane starting on %s", cfg.ListenAddr)
	log.Printf("dashboard auth: user %q, token in %s (mode 0600)", "operator", tokenPath)
	router := api.NewRouter(token)

	if err := http.ListenAndServe(cfg.ListenAddr, router); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
