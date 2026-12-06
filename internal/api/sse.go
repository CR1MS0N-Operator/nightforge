package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/CR1MS0N-Operator/nightforge/internal/collector"
)

// Hub manages SSE client connections and broadcasts collector snapshots.
type Hub struct {
	mu           sync.RWMutex
	clients      map[chan []byte]struct{}
	register     chan chan []byte
	unregister   chan chan []byte
	pollInterval time.Duration
	snapshotFn   func() []byte
}

// NewHub creates an SSE hub and starts the background polling goroutine.
func NewHub() *Hub {
	h := &Hub{
		clients:      make(map[chan []byte]struct{}),
		register:     make(chan chan []byte),
		unregister:   make(chan chan []byte),
		pollInterval: 10 * time.Second,
		snapshotFn:   snapshot,
	}
	go h.run()
	return h
}

// snapshot collects all dashboard data into a combined JSON payload.
func snapshot() []byte {
	health := collector.GetHealth()
	services := collector.GetServices()
	ports := collector.GetPorts()

	data := map[string]any{
		"health":   health,
		"services": services,
		"ports":    ports,
		"tasks":    collector.GetTasks(),
		"analysis": collector.GetAnalysis(health, services, ports),
		"layers":   collector.GetLayers(),
		"alerts":   collector.GetAlerts(health, services),
	}

	// Log files list (non-fatal if it fails).
	if logs, err := collector.GetLogFiles(); err == nil {
		data["logs"] = logs
	}

	b, err := json.Marshal(data)
	if err != nil {
		log.Printf("sse: marshal snapshot: %v", err)
		return []byte(`{"error":"marshal failed"}`)
	}
	return b
}

// run is the hub event loop. While clients are connected it polls collectors
// every 10 seconds and re-broadcasts the latest snapshot. With no clients it
// does no collector work.
func (h *Hub) run() {
	interval := h.pollInterval
	if interval <= 0 {
		interval = 10 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	collect := h.snapshotFn
	if collect == nil {
		collect = snapshot
	}

	var latest []byte
	for {
		select {
		case ch := <-h.register:
			h.mu.Lock()
			h.clients[ch] = struct{}{}
			clientCount := len(h.clients)
			h.mu.Unlock()

			// The first client after an idle period needs a fresh snapshot.
			// Clients joining an active stream can reuse the latest broadcast.
			if clientCount == 1 || latest == nil {
				latest = collect()
			}
			select {
			case ch <- latest:
			default:
			}

		case ch := <-h.unregister:
			h.mu.Lock()
			delete(h.clients, ch)
			close(ch)
			clientCount := len(h.clients)
			h.mu.Unlock()
			if clientCount == 0 {
				latest = nil
			}

		case <-ticker.C:
			h.mu.RLock()
			clientCount := len(h.clients)
			h.mu.RUnlock()
			if clientCount == 0 {
				continue
			}

			latest = collect()
			h.mu.RLock()
			for ch := range h.clients {
				// Non-blocking send: drop slow clients.
				select {
				case ch <- latest:
				default:
				}
			}
			h.mu.RUnlock()
		}
	}
}

// ServeHTTP handles an SSE connection. It registers the client's channel,
// streams events, and cleans up on disconnect.
func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch := make(chan []byte, 32)
	h.register <- ch

	defer func() {
		h.unregister <- ch
	}()

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case payload, ok := <-ch:
			if !ok {
				return
			}
			fmt.Fprintf(w, "data: %s\n\n", payload)
			flusher.Flush()
		}
	}
}
