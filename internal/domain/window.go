package domain

import (
	"errors"
	"strings"
	"time"
)

type Window struct {
	ID         string    `json:"id"`
	SiteID     string    `json:"site_id"`
	Instrument string    `json:"instrument"`
	Target     string    `json:"target"`
	Start      time.Time `json:"start"`
	End        time.Time `json:"end"`
	Priority   int       `json:"priority"`
}

func (w Window) Validate() error {
	if strings.TrimSpace(w.ID) == "" || strings.TrimSpace(w.SiteID) == "" || strings.TrimSpace(w.Instrument) == "" {
		return errors.New("window id, site_id, instrument are required")
	}
	if strings.TrimSpace(w.Target) == "" {
		return errors.New("target is required")
	}
	if !w.End.After(w.Start) {
		return errors.New("window end must be after start")
	}
	return nil
}
func (w Window) Duration() time.Duration { return w.End.Sub(w.Start) }
func (w Window) Overlaps(other Window) bool {
	return w.Instrument == other.Instrument && w.Start.Before(other.End) && other.Start.Before(w.End)
}
