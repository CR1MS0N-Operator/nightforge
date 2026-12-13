package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

var middlewareTestToken = strings.Repeat("t", 32)

const middlewareTestHost = "127.0.0.1:9191"

func middlewareTestRouter() http.Handler {
	return NewRouter(middlewareTestToken)
}

func middlewareRequest(method, path string) *http.Request {
	return httptest.NewRequest(method, "http://"+middlewareTestHost+path, nil)
}

func authenticatedMiddlewareRequest(method, path string) *http.Request {
	req := middlewareRequest(method, path)
	req.SetBasicAuth(basicAuthUsername, middlewareTestToken)
	return req
}

func TestDashboardRequiresBasicAuth(t *testing.T) {
	router := middlewareTestRouter()
	for _, path := range []string{"/", "/api/v1/config"} {
		req := middlewareRequest(http.MethodGet, path)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("GET %s without auth = %d, want 401", path, rec.Code)
		}
		if rec.Header().Get("WWW-Authenticate") == "" {
			t.Fatalf("GET %s without auth lacks WWW-Authenticate", path)
		}
	}
}

func TestDashboardAcceptsOperatorToken(t *testing.T) {
	req := authenticatedMiddlewareRequest(http.MethodGet, "/api/v1/config")
	rec := httptest.NewRecorder()
	middlewareTestRouter().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("authenticated GET /api/v1/config = %d, want 200", rec.Code)
	}
}

func TestDashboardSetsSecurityHeaders(t *testing.T) {
	req := authenticatedMiddlewareRequest(http.MethodGet, "/api/v1/config")
	rec := httptest.NewRecorder()
	middlewareTestRouter().ServeHTTP(rec, req)
	for _, header := range []string{"Content-Security-Policy", "Referrer-Policy", "X-Content-Type-Options", "X-Frame-Options"} {
		if rec.Header().Get(header) == "" {
			t.Errorf("missing %s", header)
		}
	}
	if got := rec.Header().Get("Content-Security-Policy"); !strings.Contains(got, "default-src 'self'") || strings.Contains(got, "cdn.jsdelivr.net") {
		t.Errorf("unexpected Content-Security-Policy %q", got)
	}
}

func TestDashboardRejectsWrongCredential(t *testing.T) {
	req := middlewareRequest(http.MethodGet, "/api/v1/config")
	req.SetBasicAuth(basicAuthUsername, strings.Repeat("x", 32))
	rec := httptest.NewRecorder()
	middlewareTestRouter().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong credential = %d, want 401", rec.Code)
	}
}

func TestDashboardRejectsNonLoopbackHost(t *testing.T) {
	req := authenticatedMiddlewareRequest(http.MethodGet, "/api/v1/config")
	req.Host = "attacker.example:9191"
	rec := httptest.NewRecorder()
	middlewareTestRouter().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("non-loopback Host = %d, want 403", rec.Code)
	}
}

func TestDashboardRejectsCrossOrigin(t *testing.T) {
	req := authenticatedMiddlewareRequest(http.MethodGet, "/api/v1/config")
	req.Header.Set("Origin", "http://127.0.0.1:9999")
	rec := httptest.NewRecorder()
	middlewareTestRouter().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cross-origin request = %d, want 403", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want empty", got)
	}
}

func TestDashboardAcceptsSameLoopbackOrigin(t *testing.T) {
	req := authenticatedMiddlewareRequest(http.MethodGet, "/api/v1/config")
	req.Header.Set("Origin", "http://"+middlewareTestHost)
	rec := httptest.NewRecorder()
	middlewareTestRouter().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("same loopback Origin = %d, want 200", rec.Code)
	}
}

func TestMutationRequiresCSRFHeader(t *testing.T) {
	router := middlewareTestRouter()
	newReq := func(withHeader bool) *http.Request {
		req := authenticatedMiddlewareRequest(http.MethodPost, "/api/v1/notifications/read")
		if withHeader {
			req.Header.Set(csrfHeader, "1")
		}
		return req
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, newReq(false))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("POST without CSRF header = %d, want 403", rec.Code)
	}

	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, newReq(true))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST with CSRF header = %d, want 200", rec.Code)
	}
}

type flushTrackingResponseWriter struct {
	header  http.Header
	flushes int
}

func (w *flushTrackingResponseWriter) Header() http.Header {
	if w.header == nil {
		w.header = make(http.Header)
	}
	return w.header
}

func (w *flushTrackingResponseWriter) Write(p []byte) (int, error) {
	return len(p), nil
}

func (w *flushTrackingResponseWriter) WriteHeader(int) {}

func (w *flushTrackingResponseWriter) Flush() {
	w.flushes++
}

func TestLoggingResponseWriterForwardsFlush(t *testing.T) {
	inner := &flushTrackingResponseWriter{}
	wrapped := &responseWriter{ResponseWriter: inner, status: http.StatusOK}
	flusher, ok := http.ResponseWriter(wrapped).(http.Flusher)
	if !ok {
		t.Fatal("logging response writer does not implement http.Flusher")
	}
	flusher.Flush()
	if inner.flushes != 1 {
		t.Fatalf("underlying flushes = %d, want 1", inner.flushes)
	}
}

func TestLoopbackHostHeader(t *testing.T) {
	for _, host := range []string{"127.0.0.1:9191", "localhost:9191", "[::1]:9191", "127.0.0.1", "localhost", "::1"} {
		if !isLoopbackHostHeader(host) {
			t.Errorf("%s should be a loopback Host", host)
		}
	}
	for _, host := range []string{"", "example.com:9191", "localhost.evil:9191", "127.0.0.1.evil:9191", "0.0.0.0:9191", "127.0.0.1:notaport", "[::1", "[::1]:abc"} {
		if isLoopbackHostHeader(host) {
			t.Errorf("%s should not be a loopback Host", host)
		}
	}
}
