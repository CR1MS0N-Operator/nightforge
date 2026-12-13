package api

import (
	"crypto/subtle"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	basicAuthUsername = "operator"
	csrfHeader        = "X-Tether-Request"
)

// securityHeadersMiddleware keeps the embedded dashboard self-contained and
// reduces the impact of any HTML injection in data rendered by the UI.
func securityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'; worker-src 'none'; manifest-src 'none'")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}

// loggingMiddleware logs method, path, status, and duration for each request.
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		wr := &responseWriter{w, http.StatusOK}
		next.ServeHTTP(wr, r)
		log.Printf("%s %s %d %s", r.Method, r.URL.Path, wr.status, time.Since(start))
	})
}

// hostOriginMiddleware rejects DNS-rebinding-style Host headers and any
// Origin that is not exactly the loopback origin serving the request. A local
// process can still ask the operator's browser to contact 127.0.0.1, but it
// cannot make that request same-origin or reuse the dashboard's authority.
func hostOriginMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isLoopbackHostHeader(r.Host) {
			http.Error(w, "host must be loopback", http.StatusForbidden)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" && !isSameLoopbackOrigin(origin, r.Host) {
			http.Error(w, "origin must match the loopback host", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isLoopbackHostHeader(hostport string) bool {
	host := hostOnly(hostport)
	if host == "" {
		return false
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func hostOnly(hostport string) string {
	if hostport == "" {
		return ""
	}
	if strings.HasPrefix(hostport, "[") {
		end := strings.IndexByte(hostport, ']')
		if end < 0 {
			return ""
		}
		rest := hostport[end+1:]
		if rest != "" {
			if !strings.HasPrefix(rest, ":") || !digitsOnly(rest[1:]) {
				return ""
			}
		}
		return hostport[1:end]
	}
	if strings.Count(hostport, ":") == 1 {
		host, port, _ := strings.Cut(hostport, ":")
		if port != "" && !digitsOnly(port) {
			return ""
		}
		return host
	}
	return hostport
}

func digitsOnly(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func isSameLoopbackOrigin(origin, host string) bool {
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "http" || !strings.EqualFold(u.Host, host) {
		return false
	}
	return isLoopbackHostHeader(u.Host)
}

// basicAuthMiddleware requires the dashboard token for every route. Basic
// auth is appropriate here because harnessd is loopback-only: browsers cache
// the credential for the origin, while CLI clients can read the same token
// from its owner-only file.
func basicAuthMiddleware(token string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			username, password, ok := r.BasicAuth()
			if !ok || !constantTimeEqual(username, basicAuthUsername) || !constantTimeEqual(password, token) {
				w.Header().Set("WWW-Authenticate", `Basic realm="nightforge-harness", charset="UTF-8"`)
				http.Error(w, "authentication required", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func constantTimeEqual(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// csrfMiddleware requires a custom header for state-changing API requests.
// Browsers cannot add that header cross-origin without a CORS preflight, and
// harnessd does not enable CORS. This protects the cookieless basic-auth
// session from forms or pages served by another local process.
func csrfMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			next.ServeHTTP(w, r)
			return
		}
		if r.Header.Get(csrfHeader) != "1" {
			http.Error(w, "missing "+csrfHeader+" header", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// recoveryMiddleware catches panics in handlers and returns 500.
func recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic: %v", rec)
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// responseWriter wraps http.ResponseWriter to capture the status code.
type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

// Flush forwards streaming flushes through middleware wrappers. Without this,
// Server-Sent Events can remain buffered until the underlying writer fills.
func (rw *responseWriter) Flush() {
	if flusher, ok := rw.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}
