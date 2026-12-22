package httpapi

import (
	"crypto/subtle"
	"net/http"
	"strings"
)

// AuthConfig configures optional bearer or basic authentication for non-loopback deployments.
type AuthConfig struct {
	BearerToken string
	BasicUser   string
	BasicPass   string
}

// Enabled reports whether any auth method is configured.
func (c AuthConfig) Enabled() bool {
	return c.BearerToken != "" || (c.BasicUser != "" && c.BasicPass != "")
}

func authMiddleware(cfg AuthConfig, next http.Handler) http.Handler {
	if !cfg.Enabled() {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		if cfg.BearerToken != "" {
			if auth := r.Header.Get("Authorization"); strings.HasPrefix(auth, "Bearer ") {
				tok := strings.TrimPrefix(auth, "Bearer ")
				if subtle.ConstantTimeCompare([]byte(tok), []byte(cfg.BearerToken)) == 1 {
					next.ServeHTTP(w, r)
					return
				}
			}
		}
		if cfg.BasicUser != "" && cfg.BasicPass != "" {
			user, pass, ok := r.BasicAuth()
			if ok &&
				subtle.ConstantTimeCompare([]byte(user), []byte(cfg.BasicUser)) == 1 &&
				subtle.ConstantTimeCompare([]byte(pass), []byte(cfg.BasicPass)) == 1 {
				next.ServeHTTP(w, r)
				return
			}
		}
		w.Header().Set("WWW-Authenticate", `Basic realm="buildy-server"`)
		writeJSONError(w, http.StatusUnauthorized, "unauthorized", "authentication required")
	})
}
