package transport

import (
	"bytes"
	"context"
	"example.com/skyroute/internal/catalog"
	"example.com/skyroute/internal/domain"
	"example.com/skyroute/internal/planner"
	"example.com/skyroute/internal/service"
	"example.com/skyroute/internal/storage"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newWindowTestHandler() http.Handler {
	s := storage.NewMemory()
	_ = s.SaveSite(context.Background(), domain.Site{ID: "ridge", Name: "Ridge", Latitude: 1, Longitude: 2, Instruments: []string{"scope"}})
	return New(service.New(catalog.New(s), planner.New(s), s))
}

func TestDuplicateWindowReturnsConflict(t *testing.T) {
	h := newWindowTestHandler()
	body := []byte(`{"id":"w-1","site_id":"ridge","instrument":"scope","target":"M42","start":"1970-01-01T00:00:00Z","end":"1970-01-01T01:00:00Z"}`)
	first := httptest.NewRecorder()
	h.ServeHTTP(first, httptest.NewRequest(http.MethodPost, "/api/windows", bytes.NewReader(body)))
	if first.Code != http.StatusCreated {
		t.Fatalf("first status=%d body=%s", first.Code, first.Body.String())
	}
	second := httptest.NewRecorder()
	h.ServeHTTP(second, httptest.NewRequest(http.MethodPost, "/api/windows", bytes.NewReader(body)))
	if second.Code != http.StatusConflict {
		t.Fatalf("duplicate status=%d body=%s", second.Code, second.Body.String())
	}
}

func TestInvalidWindowStillReturnsBadRequest(t *testing.T) {
	h := newWindowTestHandler()
	body := []byte(`{"id":"w-invalid","site_id":"ridge","instrument":"scope","target":"","start":"1970-01-01T00:00:00Z","end":"1970-01-01T01:00:00Z"}`)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/windows", bytes.NewReader(body)))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("invalid status=%d body=%s", rr.Code, rr.Body.String())
	}
}
