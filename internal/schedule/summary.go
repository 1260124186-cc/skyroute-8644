package schedule

import (
	"context"
	"example.com/skyroute/internal/domain"
	"example.com/skyroute/internal/storage"
	"sort"
)

type Service struct{ store storage.Store }

func New(s storage.Store) *Service { return &Service{store: s} }
func (s *Service) Summary(ctx context.Context) domain.Summary {
	sites := s.store.ListSites(ctx)
	obs := s.store.ListObservations(ctx, domain.ObservationFilter{})
	windows := s.store.ListWindows(ctx)
	set := map[string]bool{}
	for _, o := range obs {
		set[o.Target] = true
	}
	targets := make([]string, 0, len(set))
	for t := range set {
		targets = append(targets, t)
	}
	sort.Strings(targets)
	return domain.Summary{Sites: len(sites), Observations: len(obs), PlannedWindows: len(windows), Targets: targets}
}
