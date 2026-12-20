package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/example/gohoneypot/internal/storage"
)

type Server struct{ Store *storage.Store }

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", s.health)
	mux.HandleFunc("/api/events", s.events)
	mux.HandleFunc("/api/stats", s.stats)
	return mux
}
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	events, err := s.Store.Events(r.Context(), limit)
	if err != nil {
		http.Error(w, "storage error", 500)
		return
	}
	writeJSON(w, 200, events)
}
func (s *Server) stats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.Store.Stats(r.Context())
	if err != nil {
		http.Error(w, "storage error", 500)
		return
	}
	writeJSON(w, 200, stats)
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
