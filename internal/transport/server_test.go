package transport

import (
	"example.com/skyroute/internal/catalog"
	"example.com/skyroute/internal/planner"
	"example.com/skyroute/internal/service"
	"example.com/skyroute/internal/storage"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	s := storage.NewMemory()
	h := New(service.New(catalog.New(s), planner.New(s), s))
	r := httptest.NewRequest("GET", "/healthz", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatalf("status %d", w.Code)
	}
}
