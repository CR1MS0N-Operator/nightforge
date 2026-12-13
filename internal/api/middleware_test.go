package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/CR1MS0N-Operator/nightforge/internal/config"
)

func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
}

func TestSecurityHeadersAreSet(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:9191/", nil)
	rr := httptest.NewRecorder()
	securityHeadersMiddleware(okHandler()).ServeHTTP(rr, req)
	if got := rr.Header().Get("Content-Security-Policy"); got != securityCSP {
		t.Fatalf("CSP = %q, want policy", got)
	}
	for header, want := range map[string]string{
		"X-Content-Type-Options": "nosniff",
		"Referrer-Policy":        "no-referrer",
	} {
		if got := rr.Header().Get(header); got != want {
			t.Errorf("%s = %q, want %q", header, got, want)
		}
	}
	if strings.Contains(securityCSP, "script-src 'unsafe-inline'") {
		t.Fatal("CSP permits inline scripts")
	}
}

func TestHostValidationRejectsNonLoopbackHost(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://evil.example/api/v1/health", nil)
	rr := httptest.NewRecorder()
	hostValidationMiddleware(okHandler()).ServeHTTP(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rr.Code)
	}
}

func TestHostValidationAllowsLoopbackHosts(t *testing.T) {
	for _, host := range []string{"127.0.0.1:9191", "localhost:9191", "[::1]:9191", "[::1]", "127.0.0.1"} {
		req := httptest.NewRequest(http.MethodGet, "http://"+host+"/api/v1/health", nil)
		req.Host = host
		rr := httptest.NewRecorder()
		hostValidationMiddleware(okHandler()).ServeHTTP(rr, req)
		if rr.Code != http.StatusNoContent {
			t.Errorf("host %q status = %d, want 204", host, rr.Code)
		}
	}
}

func TestHostValidationRejectsMalformedLoopbackHosts(t *testing.T) {
	for _, host := range []string{"127.0.0.1:", "127.0.0.1:bad", "localhost:", "evil:9191", "::1", "[::1]:bad"} {
		req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/api/v1/health", nil)
		req.Host = host
		rr := httptest.NewRecorder()
		hostValidationMiddleware(okHandler()).ServeHTTP(rr, req)
		if rr.Code != http.StatusForbidden {
			t.Errorf("host %q status = %d, want 403", host, rr.Code)
		}
	}
}

func TestCSRFRequiredForMutations(t *testing.T) {
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		req := httptest.NewRequest(method, "http://127.0.0.1:9191/api/v1/notifications", nil)
		rr := httptest.NewRecorder()
		csrfMiddleware(okHandler()).ServeHTTP(rr, req)
		if rr.Code != http.StatusForbidden {
			t.Errorf("%s without header status = %d, want 403", method, rr.Code)
		}

		req = httptest.NewRequest(method, "http://127.0.0.1:9191/api/v1/notifications", nil)
		req.Header.Set(csrfHeader, "1")
		rr = httptest.NewRecorder()
		csrfMiddleware(okHandler()).ServeHTTP(rr, req)
		if rr.Code != http.StatusNoContent {
			t.Errorf("%s with header status = %d, want 204", method, rr.Code)
		}
	}
}

type flushRecorder struct {
	*httptest.ResponseRecorder
	flushed bool
}

func (r *flushRecorder) Flush() {
	r.flushed = true
}

func TestLoggingMiddlewarePreservesFlusher(t *testing.T) {
	handler := loggingMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			t.Error("logging middleware hid http.Flusher")
			return
		}
		flusher.Flush()
	}))
	recorder := &flushRecorder{ResponseRecorder: httptest.NewRecorder()}
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:9191/", nil))
	if !recorder.flushed {
		t.Fatal("flush was not forwarded to the underlying response writer")
	}
}

func TestCORSAllowsLoopbackMutationPreflightOnly(t *testing.T) {
	req := httptest.NewRequest(http.MethodOptions, "http://127.0.0.1:9191/api/v1/notifications", nil)
	req.Header.Set("Origin", "http://127.0.0.1:5173")
	rr := httptest.NewRecorder()
	corsMiddleware(okHandler()).ServeHTTP(rr, req)
	if rr.Code != http.StatusNoContent {
		t.Fatalf("preflight status = %d, want 204", rr.Code)
	}
	if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "http://127.0.0.1:5173" {
		t.Fatalf("allow-origin = %q", got)
	}
	if got := rr.Header().Get("Access-Control-Allow-Headers"); got != "Content-Type, "+csrfHeader {
		t.Fatalf("allow-headers = %q", got)
	}

	req = httptest.NewRequest(http.MethodOptions, "http://127.0.0.1:9191/api/v1/notifications", nil)
	req.Header.Set("Origin", "file://127.0.0.1/index.html")
	rr = httptest.NewRecorder()
	corsMiddleware(okHandler()).ServeHTTP(rr, req)
	if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("non-http origin allowed: %q", got)
	}

	req = httptest.NewRequest(http.MethodOptions, "http://127.0.0.1:9191/api/v1/notifications", nil)
	req.Header.Set("Origin", "https://evil.example")
	rr = httptest.NewRecorder()
	corsMiddleware(okHandler()).ServeHTTP(rr, req)
	if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("remote origin allowed: %q", got)
	}
}

func TestConfigEndpointReflectsServedConfig(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.ListenAddr = "127.0.0.1:9192"
	cfg.DataDir = t.TempDir()

	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:9192/api/v1/config", nil)
	rr := httptest.NewRecorder()
	NewRouterWithConfig(cfg).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	var body struct {
		ListenAddr string `json:"listen_addr"`
		DataDir    string `json:"data_dir"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.ListenAddr != cfg.ListenAddr || body.DataDir != cfg.DataDir {
		t.Fatalf("config response = %+v, want listen/data from served config", body)
	}
}

func TestFetchMetadataRejectsCrossSiteBrowserRequests(t *testing.T) {
	for _, site := range []string{"cross-site", "Cross-Site"} {
		req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:9191/api/v1/events", nil)
		req.Header.Set("Sec-Fetch-Site", site)
		rr := httptest.NewRecorder()
		fetchMetadataMiddleware(okHandler()).ServeHTTP(rr, req)
		if rr.Code != http.StatusForbidden {
			t.Errorf("Sec-Fetch-Site %q status = %d, want 403", site, rr.Code)
		}
	}
	for _, site := range []string{"", "same-origin", "same-site", "none"} {
		req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:9191/api/v1/events", nil)
		if site != "" {
			req.Header.Set("Sec-Fetch-Site", site)
		}
		rr := httptest.NewRecorder()
		fetchMetadataMiddleware(okHandler()).ServeHTTP(rr, req)
		if rr.Code != http.StatusNoContent {
			t.Errorf("Sec-Fetch-Site %q status = %d, want 204", site, rr.Code)
		}
	}
}
