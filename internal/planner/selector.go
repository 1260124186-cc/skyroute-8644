package planner

import (
	"context"
	"example.com/skyroute/internal/domain"
	"example.com/skyroute/internal/storage"
	"sort"
	"time"
)

type Service struct{ store storage.Store }

func New(s storage.Store) *Service { return &Service{store: s} }
func (s *Service) AddWindow(ctx context.Context, w domain.Window) (domain.Window, error) {
	if err := w.Validate(); err != nil {
		return domain.Window{}, err
	}
	if _, err := s.store.GetSite(ctx, w.SiteID); err != nil {
		return domain.Window{}, err
	}
	if err := s.store.SaveWindow(ctx, w); err != nil {
		return domain.Window{}, err
	}
	return w, nil
}
func (s *Service) PlanNight(ctx context.Context, req domain.PlanRequest) (domain.Plan, error) {
	if err := ctx.Err(); err != nil {
		return domain.Plan{}, err
	}
	if !req.NightEnd.After(req.NightStart) {
		return domain.Plan{}, domain.ErrInvalid
	}
	all := append([]domain.Window(nil), req.Windows...)
	if len(all) == 0 {
		all = s.store.ListWindows(ctx)
		if err := ctx.Err(); err != nil {
			return domain.Plan{}, err
		}
	}
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].Priority == all[j].Priority {
			return all[i].Start.Before(all[j].Start)
		}
		return all[i].Priority > all[j].Priority
	})
	chosen := []domain.Window{}
	rejected := []string{}
	for _, w := range all {
		if err := ctx.Err(); err != nil {
			return domain.Plan{}, err
		}
		if !w.Start.Before(req.NightEnd) || !w.End.After(req.NightStart) {
			rejected = append(rejected, w.ID)
			continue
		}
		overlap := false
		for _, c := range chosen {
			if w.Overlaps(c) {
				overlap = true
				break
			}
		}
		if overlap {
			rejected = append(rejected, w.ID)
			continue
		}
		chosen = append(chosen, w)
		time.Sleep(1 * time.Millisecond)
	}
	sort.SliceStable(chosen, func(i, j int) bool { return chosen[i].Start.Before(chosen[j].Start) })
	return domain.Plan{NightStart: req.NightStart, NightEnd: req.NightEnd, Windows: chosen, Rejected: rejected}, nil
}
