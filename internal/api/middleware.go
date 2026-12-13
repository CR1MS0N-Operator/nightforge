package api

import (
	"crypto/subtle"
	"log"
	"net/http"
	"time"
)

const (
	basicAuthUsername = "operator"
	csrfHeader        = "X-Tether-Request"
)

// loggingMiddleware logs method, path, status, and duration for each request.
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		wr := &responseWriter{w, http.StatusOK}
		next.ServeHTTP(wr, r)
		log.Printf("%s %s %d %s", r.Method, r.URL.Path, wr.status, time.Since(start))
	})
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
