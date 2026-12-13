package api

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	digestRealm          = "nightforge-harness"
	digestNonceMaxAge    = 15 * time.Minute
	digestNonceClockSkew = time.Minute
)

// digestAuthenticator verifies RFC 7616 SHA-256 digest authentication. The
// nonce key is ephemeral: a process occupying the port while harnessd is
// stopped cannot mint a valid nonce or reuse one issued by a previous
// harnessd process.
type digestAuthenticator struct {
	secret string
	key    [32]byte
}

func newDigestAuthenticator(secret string) (*digestAuthenticator, error) {
	a := &digestAuthenticator{secret: secret}
	if _, err := rand.Read(a.key[:]); err != nil {
		return nil, fmt.Errorf("generate digest nonce key: %w", err)
	}
	return a, nil
}

func (a *digestAuthenticator) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ok, stale := a.verify(r, time.Now())
		if !ok {
			nonce, err := a.newNonce(time.Now())
			if err != nil {
				http.Error(w, "authentication unavailable", http.StatusInternalServerError)
				return
			}
			challenge := fmt.Sprintf(`Digest realm="%s", nonce="%s", algorithm=SHA-256, qop="auth"`, digestRealm, nonce)
			if stale {
				challenge += ", stale=true"
			}
			w.Header().Set("WWW-Authenticate", challenge)
			http.Error(w, "authentication required", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *digestAuthenticator) verify(r *http.Request, now time.Time) (ok, stale bool) {
	authorization := r.Header.Get("Authorization")
	scheme, value, found := strings.Cut(authorization, " ")
	if !found || !strings.EqualFold(scheme, "Digest") {
		return false, false
	}
	params, err := parseDigestParams(value)
	if err != nil {
		return false, false
	}
	if !constantTimeEqual(params["username"], authUsername) || params["realm"] != digestRealm {
		return false, false
	}
	if algorithm := params["algorithm"]; algorithm != "" && !strings.EqualFold(algorithm, "SHA-256") {
		return false, false
	}
	if !strings.EqualFold(params["qop"], "auth") {
		return false, false
	}
	if params["uri"] == "" || params["uri"] != r.URL.RequestURI() {
		return false, false
	}
	nc := params["nc"]
	cnonce := params["cnonce"]
	response := params["response"]
	if nc == "" || cnonce == "" || !isLowerHexDigest(response) {
		return false, false
	}
	expected := digestResponse(r.Method, params["uri"], authUsername, a.secret, params["nonce"], nc, cnonce)
	if !constantTimeEqual(response, expected) {
		return false, false
	}
	validNonce, expiredNonce := a.validateNonce(params["nonce"], now)
	if !validNonce {
		return false, expiredNonce
	}
	return true, false
}

func digestResponse(method, uri, username, secret, nonce, nc, cnonce string) string {
	ha1 := sha256Hex(username + ":" + digestRealm + ":" + secret)
	ha2 := sha256Hex(method + ":" + uri)
	return sha256Hex(ha1 + ":" + nonce + ":" + nc + ":" + cnonce + ":auth:" + ha2)
}

func sha256Hex(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func isLowerHexDigest(value string) bool {
	if len(value) != sha256.Size*2 {
		return false
	}
	for _, r := range value {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}

func (a *digestAuthenticator) newNonce(now time.Time) (string, error) {
	var randomness [16]byte
	if _, err := rand.Read(randomness[:]); err != nil {
		return "", fmt.Errorf("generate digest nonce: %w", err)
	}
	payload := strconv.FormatInt(now.Unix(), 10) + "." + base64.RawURLEncoding.EncodeToString(randomness[:])
	return payload + "." + a.nonceSignature(payload), nil
}

func (a *digestAuthenticator) validateNonce(nonce string, now time.Time) (valid, expired bool) {
	parts := strings.Split(nonce, ".")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return false, false
	}
	payload := parts[0] + "." + parts[1]
	unixSeconds, timestampErr := strconv.ParseInt(parts[0], 10, 64)
	if !constantTimeEqual(parts[2], a.nonceSignature(payload)) {
		// A well-formed nonce with a bad signature is most often one issued by
		// the previous harnessd process. Telling the browser it is stale lets it
		// transparently recompute against a fresh nonce. This exposes nothing:
		// digest responses are proofs, not the reusable token, and a proof minted
		// for the old process remains useless here.
		return false, timestampErr == nil
	}
	if timestampErr != nil {
		return false, false
	}
	age := now.Sub(time.Unix(unixSeconds, 0))
	if age < -digestNonceClockSkew {
		return false, false
	}
	if age > digestNonceMaxAge {
		return false, true
	}
	return true, false
}

func (a *digestAuthenticator) nonceSignature(payload string) string {
	mac := hmac.New(sha256.New, a.key[:])
	_, _ = mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func parseDigestParams(value string) (map[string]string, error) {
	params := make(map[string]string)
	i := 0
	for {
		for i < len(value) && (value[i] == ' ' || value[i] == '\t') {
			i++
		}
		if i >= len(value) {
			break
		}
		keyStart := i
		for i < len(value) && value[i] != '=' && value[i] != ',' {
			i++
		}
		if i >= len(value) || value[i] != '=' {
			return nil, fmt.Errorf("malformed digest parameter")
		}
		key := strings.ToLower(strings.TrimSpace(value[keyStart:i]))
		if key == "" {
			return nil, fmt.Errorf("empty digest parameter name")
		}
		i++
		for i < len(value) && (value[i] == ' ' || value[i] == '\t') {
			i++
		}
		if i >= len(value) {
			return nil, fmt.Errorf("missing digest parameter value")
		}

		var parsed string
		if value[i] == '"' {
			i++
			var b strings.Builder
			closed := false
			for i < len(value) {
				switch value[i] {
				case '\\':
					if i+1 >= len(value) {
						return nil, fmt.Errorf("unterminated digest escape")
					}
					b.WriteByte(value[i+1])
					i += 2
				case '"':
					closed = true
					i++
				default:
					b.WriteByte(value[i])
					i++
				}
				if closed {
					break
				}
			}
			if !closed {
				return nil, fmt.Errorf("unterminated quoted digest value")
			}
			parsed = b.String()
		} else {
			valueStart := i
			for i < len(value) && value[i] != ',' {
				i++
			}
			parsed = strings.TrimSpace(value[valueStart:i])
		}
		params[key] = parsed

		for i < len(value) && (value[i] == ' ' || value[i] == '\t') {
			i++
		}
		if i >= len(value) {
			break
		}
		if value[i] != ',' {
			return nil, fmt.Errorf("missing digest parameter separator")
		}
		i++
	}
	if len(params) == 0 {
		return nil, fmt.Errorf("no digest parameters")
	}
	return params, nil
}
