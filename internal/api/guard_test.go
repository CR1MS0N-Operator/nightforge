package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

const (
	testListenAddr = "127.0.0.1:9191"
	testToken      = "0123456789abcdef0123456789abcdef"
)

func TestAccessGuard(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		host   string
		remote string
		origin string
		auth   string
		token  string
		listen string
		want   int
	}{
		{name: "loopback ip host", method: http.MethodGet, path: "/api/v1/config", host: "127.0.0.1:9191", want: http.StatusOK},
		{name: "localhost host", method: http.MethodGet, path: "/api/v1/config", host: "localhost:9191", want: http.StatusOK},
		{name: "ipv6 loopback host", method: http.MethodGet, path: "/api/v1/config", host: "[::1]:9191", want: http.StatusOK},
		{name: "rebinding host", method: http.MethodGet, path: "/api/v1/config", host: "evil.example", want: http.StatusForbidden},
		{name: "rebinding host with port", method: http.MethodGet, path: "/api/v1/config", host: "evil.example:9191", want: http.StatusForbidden},
		{name: "rebinding host on sse", method: http.MethodGet, path: "/api/v1/events", host: "evil.example", want: http.StatusForbidden},
		{name: "rebinding host on static", method: http.MethodGet, path: "/", host: "evil.example", want: http.StatusForbidden},
		{name: "rebinding host preflight", method: http.MethodOptions, path: "/api/v1/notifications", host: "evil.example", want: http.StatusForbidden},
		{name: "alternate loopback listen host", method: http.MethodGet, path: "/api/v1/config", host: "127.0.0.2:9191", listen: "127.0.0.2:9191", want: http.StatusOK},
		{name: "alternate loopback not listening", method: http.MethodGet, path: "/api/v1/config", host: "127.0.0.2:9191", want: http.StatusForbidden},
		{name: "loopback host wrong port", method: http.MethodGet, path: "/api/v1/config", host: "127.0.0.1:8080", want: http.StatusForbidden},
		{name: "cross-site post", method: http.MethodPost, path: "/api/v1/notifications/read", host: "127.0.0.1:9191", origin: "https://evil.example", want: http.StatusForbidden},
		{name: "cross-site delete", method: http.MethodDelete, path: "/api/v1/notifications", host: "127.0.0.1:9191", origin: "https://evil.example", want: http.StatusForbidden},
		{name: "opaque origin post", method: http.MethodPost, path: "/api/v1/notifications/read", host: "127.0.0.1:9191", origin: "null", want: http.StatusForbidden},
		{name: "same-origin post", method: http.MethodPost, path: "/api/v1/notifications/read", host: "127.0.0.1:9191", origin: "http://127.0.0.1:9191", want: http.StatusOK},
		{name: "post without origin", method: http.MethodPost, path: "/api/v1/notifications/read", host: "127.0.0.1:9191", want: http.StatusOK},
		{name: "remote peer without token", method: http.MethodGet, path: "/api/v1/config", host: "127.0.0.1:9191", remote: "192.0.2.10:40000", want: http.StatusForbidden},
		{name: "remote peer token not configured", method: http.MethodGet, path: "/api/v1/config", host: "127.0.0.1:9191", remote: "192.0.2.10:40000", auth: "Bearer " + testToken, want: http.StatusForbidden},
		{name: "remote peer wrong token", method: http.MethodGet, path: "/api/v1/config", host: "harnessd.lan:9191", remote: "192.0.2.10:40000", auth: "Bearer wrong", token: testToken, want: http.StatusForbidden},
		{name: "remote peer valid token", method: http.MethodDelete, path: "/api/v1/notifications", host: "harnessd.lan:9191", remote: "192.0.2.10:40000", auth: "Bearer " + testToken, token: testToken, want: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			listen := testListenAddr
			if tt.listen != "" {
				listen = tt.listen
			}
			router := NewRouter(listen, tt.token)
			req := httptest.NewRequest(tt.method, tt.path, nil)
			req.Host = tt.host
			req.RemoteAddr = "127.0.0.1:50000"
			if tt.remote != "" {
				req.RemoteAddr = tt.remote
			}
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}
			if tt.auth != "" {
				req.Header.Set("Authorization", tt.auth)
			}

			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != tt.want {
				t.Fatalf("%s %s Host=%q Origin=%q: status = %d, want %d", tt.method, tt.path, tt.host, tt.origin, rec.Code, tt.want)
			}
		})
	}
}
