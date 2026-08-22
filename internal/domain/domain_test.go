package domain

import (
	"testing"
	"time"
)

func TestSiteNormalization(t *testing.T) {
	s := Site{ID: " s ", Name: " Ridge ", Latitude: 1, Longitude: 2, Instruments: []string{" Scope-A ", "scope-a"}}
	s = s.Normalized()
	if s.ID != "s" || len(s.Instruments) != 1 {
		t.Fatalf("bad normalization: %#v", s)
	}
}
func TestWindowOverlap(t *testing.T) {
	a := Window{Instrument: "x", Start: time.Unix(0, 0), End: time.Unix(10, 0)}
	b := Window{Instrument: "x", Start: time.Unix(5, 0), End: time.Unix(12, 0)}
	if !a.Overlaps(b) {
		t.Fatal("expected overlap")
	}
}
