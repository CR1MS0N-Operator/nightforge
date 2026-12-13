package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newTestDigestAuthenticator(t *testing.T) *digestAuthenticator {
	t.Helper()
	authenticator, err := newDigestAuthenticator(middlewareTestToken)
	if err != nil {
		t.Fatal(err)
	}
	return authenticator
}

func verifyTestDigestRequest(authenticator *digestAuthenticator, method, path, secret, nonce string) (bool, bool) {
	req := middlewareRequest(method, path)
	req.Header.Set("Authorization", digestAuthorizationHeader(method, path, authUsername, secret, nonce))
	return authenticator.verify(req, time.Now())
}

func TestDigestAuthAcceptsValidProof(t *testing.T) {
	authenticator := newTestDigestAuthenticator(t)
	nonce, err := authenticator.newNonce(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	ok, stale := verifyTestDigestRequest(authenticator, http.MethodGet, "/api/v1/config?limit=10", middlewareTestToken, nonce)
	if !ok || stale {
		t.Fatalf("valid digest proof rejected (ok=%v stale=%v)", ok, stale)
	}
}

func TestDigestAuthRejectsReplayAcrossMethodOrURI(t *testing.T) {
	authenticator := newTestDigestAuthenticator(t)
	nonce, err := authenticator.newNonce(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	authorization := digestAuthorizationHeader(http.MethodGet, "/api/v1/config", authUsername, middlewareTestToken, nonce)
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/api/v1/config"},
		{http.MethodGet, "/api/v1/health"},
	} {
		req := middlewareRequest(tc.method, tc.path)
		req.Header.Set("Authorization", authorization)
		if ok, _ := authenticator.verify(req, time.Now()); ok {
			t.Errorf("digest proof for GET /api/v1/config accepted for %s %s", tc.method, tc.path)
		}
	}
}

func TestDigestAuthRejectsNonceFromAnotherProcess(t *testing.T) {
	authenticator := newTestDigestAuthenticator(t)
	otherProcess := newTestDigestAuthenticator(t)
	foreignNonce, err := otherProcess.newNonce(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	ok, stale := verifyTestDigestRequest(authenticator, http.MethodGet, "/api/v1/config", middlewareTestToken, foreignNonce)
	if ok || !stale {
		t.Fatalf("foreign nonce result ok=%v stale=%v, want ok=false stale=true", ok, stale)
	}
}

func TestDigestAuthDoesNotMarkWrongCredentialStale(t *testing.T) {
	authenticator := newTestDigestAuthenticator(t)
	otherProcess := newTestDigestAuthenticator(t)
	foreignNonce, err := otherProcess.newNonce(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	ok, stale := verifyTestDigestRequest(authenticator, http.MethodGet, "/api/v1/config", strings.Repeat("x", 32), foreignNonce)
	if ok || stale {
		t.Fatalf("wrong credential with foreign nonce result ok=%v stale=%v, want ok=false stale=false", ok, stale)
	}
}

func TestDigestAuthMarksExpiredNonceStale(t *testing.T) {
	authenticator := newTestDigestAuthenticator(t)
	expiredAt := time.Now().Add(-digestNonceMaxAge - time.Minute)
	nonce, err := authenticator.newNonce(expiredAt)
	if err != nil {
		t.Fatal(err)
	}
	ok, stale := verifyTestDigestRequest(authenticator, http.MethodGet, "/api/v1/config", middlewareTestToken, nonce)
	if ok || !stale {
		t.Fatalf("expired nonce result ok=%v stale=%v, want ok=false stale=true", ok, stale)
	}

	handler := authenticator.middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	req := middlewareRequest(http.MethodGet, "/api/v1/config")
	req.Header.Set("Authorization", digestAuthorizationHeader(http.MethodGet, "/api/v1/config", authUsername, middlewareTestToken, nonce))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expired nonce status = %d, want 401", recorder.Code)
	}
	if challenge := recorder.Header().Get("WWW-Authenticate"); !strings.Contains(challenge, "stale=true") {
		t.Fatalf("expired nonce challenge %q lacks stale=true", challenge)
	}
}

func TestDigestAuthRejectsMalformedParameters(t *testing.T) {
	authenticator := newTestDigestAuthenticator(t)
	for _, authorization := range []string{
		"Digest",
		"Digest username",
		`Digest username="operator"`,
		`Basic dXNlcjpwYXNz`,
	} {
		req := middlewareRequest(http.MethodGet, "/api/v1/config")
		req.Header.Set("Authorization", authorization)
		if ok, _ := authenticator.verify(req, time.Now()); ok {
			t.Errorf("malformed authorization accepted: %q", authorization)
		}
	}
}
