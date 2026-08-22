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
	"time"
)

func newPlanTestHandler(t *testing.T) http.Handler {
	t.Helper()
	store := storage.NewMemory()
	ctx := context.Background()
	if err := store.SaveSite(ctx, domain.Site{ID: "ridge", Name: "Ridge", Latitude: 1, Longitude: 2, Instruments: []string{"scope"}}); err != nil {
		t.Fatal(err)
	}
	window := domain.Window{ID: "night-1", SiteID: "ridge", Instrument: "scope", Target: "M42", Start: time.Date(2026, time.August, 22, 1, 0, 0, 0, time.UTC), End: time.Date(2026, time.August, 22, 2, 0, 0, 0, time.UTC), Priority: 1}
	if err := store.SaveWindow(ctx, window); err != nil {
		t.Fatal(err)
	}
	return New(service.New(catalog.New(store), planner.New(store), store))
}

func planBody() []byte {
	return []byte(`{"night_start":"2026-08-22T00:00:00Z","night_end":"2026-08-22T03:00:00Z"}`)
}

func TestCancelledPlanRequestDoesNotReturnSchedule(t *testing.T) {
	h := newPlanTestHandler(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r := httptest.NewRequest(http.MethodPost, "/api/windows/plan", bytes.NewReader(planBody())).WithContext(ctx)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code == http.StatusOK {
		t.Fatalf("cancelled request unexpectedly returned a plan: status=%d body=%s", w.Code, w.Body.String())
	}
}

func TestActiveStoredWindowPlanSucceeds(t *testing.T) {
	h := newPlanTestHandler(t)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/windows/plan", bytes.NewReader(planBody())))
	if w.Code != http.StatusOK {
		t.Fatalf("active request status=%d body=%s", w.Code, w.Body.String())
	}
	if !bytes.Contains(w.Body.Bytes(), []byte(`"night-1"`)) {
		t.Fatalf("active request did not return stored window: %s", w.Body.String())
	}
}
