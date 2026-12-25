package handler

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"strings"
)

// authenticate authenticates a request when a token is configured.
func (s *handler) authenticate(r *http.Request) error {
	if len(s.expectedToken) == 0 {
		return nil
	}

	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	// Constant-time comparison: a plain != leaks the token through timing.
	if !ok || subtle.ConstantTimeCompare([]byte(token), []byte(s.expectedToken)) != 1 {
		return errors.New("authentication failed")
	}

	return nil
}

// handleMetrics is a prometheus metrics handler.
func (s *handler) handleMetrics() func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := s.authenticate(r); err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		s.metrics.ServeHTTP(w, r)
	}
}
