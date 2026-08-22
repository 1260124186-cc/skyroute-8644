package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type Observation struct {
	ID         string    `json:"id"`
	SiteID     string    `json:"site_id"`
	Target     string    `json:"target"`
	Signal     float64   `json:"signal"`
	Tags       []string  `json:"tags"`
	CapturedAt time.Time `json:"captured_at"`
}

func (o Observation) Validate() error {
	if strings.TrimSpace(o.SiteID) == "" || strings.TrimSpace(o.Target) == "" {
		return errors.New("site_id and target are required")
	}
	if o.Signal < 0 {
		return fmt.Errorf("%w: signal must be non-negative", ErrInvalidObservation)
	}
	if o.CapturedAt.IsZero() {
		return errors.New("captured_at is required")
	}
	return nil
}
func (o Observation) Normalized() Observation {
	o.SiteID = strings.TrimSpace(o.SiteID)
	o.Target = strings.TrimSpace(o.Target)
	tags := make([]string, 0, len(o.Tags))
	for _, tag := range o.Tags {
		tag = strings.ToLower(strings.TrimSpace(tag))
		if tag != "" {
			tags = append(tags, tag)
		}
	}
	o.Tags = tags
	return o
}
