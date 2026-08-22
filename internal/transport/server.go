package transport

import (
	"context"
	"encoding/json"
	"errors"
	"example.com/skyroute/internal/domain"
	"example.com/skyroute/internal/service"
	"net/http"
	"strings"
)

type Server struct{ app *service.App }

func New(app *service.App) http.Handler {
	s := &Server{app: app}
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.health)
	mux.HandleFunc("/api/sites", s.sites)
	mux.HandleFunc("/api/sites/", s.site)
	mux.HandleFunc("/api/observations", s.observations)
	mux.HandleFunc("/api/windows", s.windows)
	mux.HandleFunc("/api/windows/plan", s.plan)
	mux.HandleFunc("/api/summary", s.summary)
	return mux
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func decode(r *http.Request, v any) error {
	if r.Body == nil {
		return errors.New("body required")
	}
	return json.NewDecoder(r.Body).Decode(v)
}
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]string{"status": "ok"})
}
func (s *Server) sites(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		writeJSON(w, 200, s.app.Sites(r.Context()))
		return
	}
	if r.Method != "POST" {
		writeJSON(w, 405, map[string]string{"error": "method not allowed"})
		return
	}
	var v domain.Site
	if err := decode(r, &v); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	out, err := s.app.RegisterSite(r.Context(), v)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 201, out)
}
func (s *Server) site(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/sites/")
	v, err := s.app.GetSite(r.Context(), id)
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "site not found"})
		return
	}
	writeJSON(w, 200, v)
}
func (s *Server) observations(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		f := domain.ObservationFilter{SiteID: r.URL.Query().Get("site_id"), Tag: r.URL.Query().Get("tag"), Target: r.URL.Query().Get("target")}
		writeJSON(w, 200, s.app.Observations(r.Context(), f))
		return
	}
	var v domain.Observation
	if err := decode(r, &v); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	// Honor client cancellation: do not detach the request context, so a
	// cancelled POST /api/observations aborts before the observation is
	// persisted (and never returns a 201 with stale data that would later
	// pollute the summary).
	out, err := s.app.Capture(r.Context(), v)
	if err != nil {
		status := 400
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			status = 499
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 201, out)
}
func (s *Server) windows(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeJSON(w, 405, map[string]string{"error": "method not allowed"})
		return
	}
	var v domain.Window
	if err := decode(r, &v); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	out, err := s.app.AddWindow(r.Context(), v)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 201, out)
}
func (s *Server) plan(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeJSON(w, 405, map[string]string{"error": "method not allowed"})
		return
	}
	var v domain.PlanRequest
	if err := decode(r, &v); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	out, err := s.app.Plan(r.Context(), v)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, out)
}
func (s *Server) summary(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, s.app.Summary(r.Context()))
}
