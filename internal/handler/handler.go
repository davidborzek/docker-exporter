package handler

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type handler struct {
	expectedToken string
	mux           *http.ServeMux
	metrics       http.Handler
}

func New(authToken string) *handler {
	s := &handler{
		expectedToken: authToken,
		mux:           http.NewServeMux(),
		metrics:       promhttp.Handler(),
	}

	s.mux.HandleFunc("/metrics", s.handleMetrics())
	s.mux.HandleFunc("/health", s.handleHealth())

	return s
}

func (s *handler) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(rw, r)
}
