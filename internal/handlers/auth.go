package handlers

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
)

// BasicAuth implements HTTP Basic Authentication middleware
// If username and password are not configured (empty), authentication is bypassed
func BasicAuth(username, password string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Skip auth if not configured
			if username == "" || password == "" {
				next.ServeHTTP(w, r)
				return
			}

			user, pass, ok := r.BasicAuth()
			if !ok {
				unauthorized(w)
				return
			}

			// Use constant-time comparison to prevent timing attacks
			usernameMatch := subtle.ConstantTimeCompare(
				sha256Hash(user),
				sha256Hash(username),
			) == 1

			passwordMatch := subtle.ConstantTimeCompare(
				sha256Hash(pass),
				sha256Hash(password),
			) == 1

			if !usernameMatch || !passwordMatch {
				unauthorized(w)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// sha256Hash returns the SHA256 hash of a string
func sha256Hash(s string) []byte {
	h := sha256.Sum256([]byte(s))
	return h[:]
}

// unauthorized sends a 401 response with WWW-Authenticate header
func unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Basic realm="TManOZ", charset="UTF-8"`)
	http.Error(w, "Unauthorized", http.StatusUnauthorized)
}
