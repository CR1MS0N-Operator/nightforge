package api

import (
	"crypto/subtle"
	"net"
	"net/http"
	"strings"
)

// accessGuard rejects requests that a browser on this host could be tricked
// into sending (DNS rebinding, cross-site POST/DELETE) and requests from other
// hosts that do not present the per-install bearer token.
type accessGuard struct {
	allowedHosts map[string]bool
	token        []byte
}

func newAccessGuard(listenAddr, token string) *accessGuard {
	g := &accessGuard{allowedHosts: make(map[string]bool)}
	if token != "" {
		g.token = []byte(token)
	}
	listenHost, port, err := net.SplitHostPort(listenAddr)
	if err != nil || port == "" {
		return g
	}
	hosts := []string{"127.0.0.1", "localhost", "[::1]"}
	if ip := net.ParseIP(listenHost); ip != nil && ip.IsLoopback() {
		h := ip.String()
		if ip.To4() == nil {
			h = "[" + h + "]"
		}
		hosts = append(hosts, h)
	}
	for _, h := range hosts {
		g.allowedHosts[h+":"+port] = true
		if port == "80" {
			g.allowedHosts[h] = true
		}
	}
	return g
}

func (g *accessGuard) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Browsers never attach an Authorization header on their own, so a
		// valid bearer token cannot come from a rebinding or cross-site page.
		if g.hasValidToken(r) {
			next.ServeHTTP(w, r)
			return
		}
		if !isLoopbackRemote(r.RemoteAddr) || !g.allowedHosts[strings.ToLower(r.Host)] {
			http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)
			return
		}
		if !isSafeMethod(r.Method) {
			if origin := r.Header.Get("Origin"); origin != "" && !isLoopbackOrigin(origin) {
				http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (g *accessGuard) hasValidToken(r *http.Request) bool {
	if len(g.token) == 0 {
		return false
	}
	scheme, cred, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(strings.TrimSpace(cred)), g.token) == 1
}

func isLoopbackRemote(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func isSafeMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	}
	return false
}
