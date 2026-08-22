package catalog

import (
	"context"
	"example.com/skyroute/internal/domain"
	"fmt"
	"time"
)

func (s *Service) CaptureObservation(ctx context.Context, o domain.Observation) (domain.Observation, error) {
	o = o.Normalized()
	if o.ID == "" {
		o.ID = fmt.Sprintf("obs-%d", time.Now().UnixNano())
	}
	if err := o.Validate(); err != nil {
		return domain.Observation{}, fmt.Errorf("capture validation: %w", err)
	}
	if _, err := s.store.GetSite(ctx, o.SiteID); err != nil {
		return domain.Observation{}, err
	}
	if err := s.store.SaveObservation(ctx, o); err != nil {
		return domain.Observation{}, err
	}
	return o, nil
}
func (s *Service) Observations(ctx context.Context, f domain.ObservationFilter) []domain.Observation {
	return s.store.ListObservations(ctx, f)
}
