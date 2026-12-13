package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

var middlewareTestToken = strings.Repeat("t", 32)

func middlewareTestRouter() http.Handler {
	return NewRouter(middlewareTestToken)
}

func TestDashboardRequiresBasicAuth(t *testing.T) {
	router := middlewareTestRouter()
	for _, path := range []string{"/", "/api/v1/config"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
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
	req := httptest.NewRequest(http.MethodGet, "/api/v1/config", nil)
	req.SetBasicAuth(basicAuthUsername, middlewareTestToken)
	rec := httptest.NewRecorder()
	middlewareTestRouter().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("authenticated GET /api/v1/config = %d, want 200", rec.Code)
	}
}

func TestDashboardRejectsWrongCredential(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/config", nil)
	req.SetBasicAuth(basicAuthUsername, strings.Repeat("x", 32))
	rec := httptest.NewRecorder()
	middlewareTestRouter().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong credential = %d, want 401", rec.Code)
	}
}

func TestDashboardDoesNotEnableCORS(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/config", nil)
	req.SetBasicAuth(basicAuthUsername, middlewareTestToken)
	req.Header.Set("Origin", "http://127.0.0.1:9999")
	rec := httptest.NewRecorder()
	middlewareTestRouter().ServeHTTP(rec, req)
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want empty", got)
	}
}

func TestMutationRequiresCSRFHeader(t *testing.T) {
	router := middlewareTestRouter()
	newReq := func(withHeader bool) *http.Request {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/notifications/read", nil)
		req.SetBasicAuth(basicAuthUsername, middlewareTestToken)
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
