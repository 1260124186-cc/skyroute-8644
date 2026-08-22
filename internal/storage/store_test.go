package storage

import (
	"context"
	"example.com/skyroute/internal/domain"
	"testing"
)

func TestMemoryStoreSite(t *testing.T) {
	s := NewMemory()
	v := domain.Site{ID: "s", Name: "S", Latitude: 1, Longitude: 2, Instruments: []string{"x"}}
	if err := s.SaveSite(context.Background(), v); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetSite(context.Background(), "s")
	if err != nil || got.ID != "s" {
		t.Fatalf("got=%#v err=%v", got, err)
	}
}
