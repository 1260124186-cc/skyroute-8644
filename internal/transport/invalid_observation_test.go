package transport

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/skyroute/internal/catalog"
	"example.com/skyroute/internal/planner"
	"example.com/skyroute/internal/service"
	"example.com/skyroute/internal/storage"
)

func TestInvalidObservationSignalStatus(t *testing.T) {
	s := storage.NewMemory()
	h := New(service.New(catalog.New(s), planner.New(s), s))
	r := httptest.NewRequest(
		http.MethodPost,
		"/api/observations",
		bytes.NewBufferString(`{"site_id":"ridge","target":"M42","signal":-1,"captured_at":"2026-08-22T20:00:00Z"}`),
	)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}

func TestKnownObservationStillCreated(t *testing.T) {
	s := storage.NewMemory()
	h := New(service.New(catalog.New(s), planner.New(s), s))

	r := httptest.NewRequest(
		http.MethodPost,
		"/api/sites",
		bytes.NewBufferString(`{"id":"ridge","name":"Ridge","latitude":1,"longitude":2,"instruments":["scope-a"]}`),
	)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusCreated {
		t.Fatalf("site status=%d body=%s", w.Code, w.Body.String())
	}

	r = httptest.NewRequest(
		http.MethodPost,
		"/api/observations",
		bytes.NewBufferString(`{"id":"obs","site_id":"ridge","target":"M42","signal":1,"captured_at":"2026-08-22T20:00:00Z"}`),
	)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}
