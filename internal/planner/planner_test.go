package planner

import (
	"context"
	"example.com/skyroute/internal/domain"
	"example.com/skyroute/internal/storage"
	"testing"
	"time"
)

func TestPlanNightSkipsOverlap(t *testing.T) {
	s := storage.NewMemory()
	_ = s.SaveSite(context.Background(), domain.Site{ID: "s", Name: "S", Latitude: 1, Longitude: 2, Instruments: []string{"x"}})
	p := New(s)
	a := domain.Window{ID: "a", SiteID: "s", Instrument: "x", Target: "A", Start: time.Unix(100, 0), End: time.Unix(200, 0), Priority: 2}
	b := a
	b.ID = "b"
	b.Priority = 1
	b.Start = time.Unix(150, 0)
	b.End = time.Unix(250, 0)
	out, err := p.PlanNight(context.Background(), domain.PlanRequest{NightStart: time.Unix(0, 0), NightEnd: time.Unix(300, 0), Windows: []domain.Window{a, b}})
	if err != nil || len(out.Windows) != 1 {
		t.Fatalf("plan=%#v err=%v", out, err)
	}
}
