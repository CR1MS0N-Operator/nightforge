package api

import (
	"log"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const csrfHeader = "X-NightForge-Request"

const securityCSP = "default-src 'self'; script-src 'self' https://cdn.jsdelivr.net; style-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net; font-src 'self' https://cdn.jsdelivr.net data:; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

// securityHeadersMiddleware adds browser hardening headers to API and static
// responses. The same CSP is duplicated in web/index.html because embedded
// static files are served verbatim.
func securityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", securityCSP)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		next.ServeHTTP(w, r)
	})
}

// hostValidationMiddleware rejects DNS-rebinding-style requests whose Host is
// not loopback. Binding to 127.0.0.1 alone does not stop a browser on the
// operator workstation from connecting to that address with a hostile Host.
func hostValidationMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isLoopbackHost(r.Host) {
			http.Error(w, "loopback host required", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isLoopbackHost(hostport string) bool {
	if hostport == "" || strings.TrimSpace(hostport) != hostport {
		return false
	}
	host := hostport
	if strings.HasPrefix(hostport, "[") {
		if h, port, err := net.SplitHostPort(hostport); err == nil {
			portNumber, portErr := strconv.Atoi(port)
			if portErr != nil || portNumber < 0 || portNumber > 65535 {
				return false
			}
			host = h
		} else if strings.HasSuffix(hostport, "]") {
			host = strings.Trim(hostport, "[]")
		} else {
			return false
		}
	} else if strings.Count(hostport, ":") == 1 {
		parts := strings.Split(hostport, ":")
		if parts[0] == "" || parts[1] == "" {
			return false
		}
		port, err := strconv.Atoi(parts[1])
		if err != nil || port < 0 || port > 65535 {
			return false
		}
		host = parts[0]
	} else if strings.Contains(hostport, ":") {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// fetchMetadataMiddleware rejects browser cross-site requests. TETHER is
// loopback-only and unauthenticated, so fetch metadata is the browser boundary
// that keeps a remote page from using the operator's browser as a confused
// deputy for GETs or long-lived SSE connections. Non-browser local clients do
// not send the header and remain allowed; they are already same-user code.
func fetchMetadataMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.EqualFold(r.Header.Get("Sec-Fetch-Site"), "cross-site") {
			http.Error(w, "cross-site browser request forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// csrfMiddleware requires a custom header for state-changing requests. A
// cross-site form cannot set it, and the loopback-only CORS policy only
// permits it after a successful loopback preflight.
func csrfMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
			if r.Header.Get(csrfHeader) != "1" {
				http.Error(w, "missing CSRF header", http.StatusForbidden)
				return
			}
		}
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

// corsMiddleware echoes the request Origin only when it is a loopback origin
// (127.0.0.1, localhost, ::1, any port): the embedded UI is same-origin and local
// dev servers are loopback, while a remote website can never legitimately present
// one. Without an allow header, cross-origin reads are blocked by the browser.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); isLoopbackOrigin(origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, "+csrfHeader)
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// isLoopbackOrigin reports whether origin's host is loopback.
func isLoopbackOrigin(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	switch u.Hostname() {
	case "localhost", "127.0.0.1", "::1":
		return true
	}
	return false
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

// Flush preserves streaming support through the logging wrapper. Without it,
// type assertions to http.Flusher fail and /api/v1/events cannot stream.
func (rw *responseWriter) Flush() {
	if flusher, ok := rw.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}
