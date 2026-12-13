package api

import (
	"io/fs"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	nightforge "github.com/CR1MS0N-Operator/nightforge"
	"github.com/CR1MS0N-Operator/nightforge/internal/collector"
	"github.com/CR1MS0N-Operator/nightforge/internal/config"
)

// NewRouter creates the chi router with default configuration.
func NewRouter() http.Handler {
	return NewRouterWithConfig(config.DefaultConfig())
}

// NewRouterWithConfig creates the chi router with all API routes, SSE, and
// static files. The served discovery/config responses must reflect the same
// validated configuration harnessd uses, not a second set of hardcoded values.
func NewRouterWithConfig(cfg *config.Config) http.Handler {
	if cfg == nil {
		cfg = config.DefaultConfig()
	}
	r := chi.NewRouter()

	// Global middleware.
	r.Use(recoveryMiddleware)
	r.Use(loggingMiddleware)
	r.Use(securityHeadersMiddleware)
	r.Use(hostValidationMiddleware)
	r.Use(fetchMetadataMiddleware)
	r.Use(corsMiddleware)
	r.Use(csrfMiddleware)

	// Compress JSON responses. SSE is excluded: buffering or transforming its
	// byte stream would delay or break event delivery.
	r.Use(middleware.Compress(5, "application/json"))

	// API v1 routes.
	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", healthHandler)
		r.Get("/services", servicesHandler)
		r.Get("/ports", portsHandler)
		r.Get("/tasks", tasksHandler)
		r.Get("/analysis", analysisHandler)
		r.Get("/logs", logsHandler)
		r.Get("/usage", usageHandler)
		r.Get("/layers", layersHandler)
		r.Get("/layers/l4/failures", failuresHandler)
		r.Get("/layers/l5/proposals", proposalsHandler)
		r.Get("/layers/l6/gates", gatesHandler)
		r.Get("/layers/l7/snapshots", snapshotsHandler)
		r.Get("/alerts", alertsHandler)
		r.Get("/history", historyHandler)
		r.Get("/discovery", func(w http.ResponseWriter, req *http.Request) {
			agentDefs := make([]collector.AgentDef, 0, len(cfg.Agents))
			for _, agent := range cfg.Agents {
				agentDefs = append(agentDefs, collector.AgentDef{Name: agent.Name, Command: agent.Command, Type: agent.Type})
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"services": collector.GetAllDiscoveredServices(cfg.Herdr.SocketPath, cfg.Langfuse.OTLPEndpoint, agentDefs),
			})
		})
		r.Get("/config", func(w http.ResponseWriter, req *http.Request) {
			writeJSON(w, http.StatusOK, map[string]any{
				"listen_addr": cfg.ListenAddr,
				"data_dir":    cfg.DataDir,
				"version":     "0.1.0",
				"status":      "running",
			})
		})
		r.Get("/notifications", notificationsHandler)
		r.Post("/notifications/read", markNotificationsReadHandler)
		r.Delete("/notifications", clearNotificationsHandler)
	})

	// SSE hub.
	hub := NewHub()
	r.Get("/api/v1/events", hub.ServeHTTP)

	// Static files from embedded web/ directory.
	webContent, err := fs.Sub(nightforge.WebFS, "web")
	if err != nil {
		panic("embedded web/ directory not found: " + err.Error())
	}
	fileServer := http.FileServer(http.FS(webContent))
	r.Get("/*", func(w http.ResponseWriter, r *http.Request) {
		// Strip the leading "/" so chi's wildcard captures everything.
		// chi strips the route pattern prefix, so in /* the captured path
		// includes the leading /. FileServer needs that stripped.
		fileServer.ServeHTTP(w, r)
	})

	return r
}
