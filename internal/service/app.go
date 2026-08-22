package service

import (
	"context"
	"example.com/skyroute/internal/catalog"
	"example.com/skyroute/internal/domain"
	"example.com/skyroute/internal/planner"
	"example.com/skyroute/internal/schedule"
	"example.com/skyroute/internal/storage"
)

type App struct {
	Catalog  *catalog.Service
	Planner  *planner.Service
	Schedule *schedule.Service
}

func New(c *catalog.Service, p *planner.Service, s storage.Store) *App {
	return &App{Catalog: c, Planner: p, Schedule: schedule.New(s)}
}
func (a *App) RegisterSite(ctx context.Context, v domain.Site) (domain.Site, error) {
	out, err := a.Catalog.RegisterSite(ctx, v)
	if err != nil {
		return domain.Site{}, err
	}
	return out.Clone(), nil
}
func (a *App) GetSite(ctx context.Context, id string) (domain.Site, error) {
	out, err := a.Catalog.Site(ctx, id)
	if err != nil {
		return domain.Site{}, err
	}
	return out.Clone(), nil
}
func (a *App) Sites(ctx context.Context) []domain.Site {
	in := a.Catalog.Sites(ctx)
	out := make([]domain.Site, len(in))
	for i, s := range in {
		out[i] = s.Clone()
	}
	return out
}
func (a *App) Capture(ctx context.Context, v domain.Observation) (domain.Observation, error) {
	out, err := a.Catalog.CaptureObservation(ctx, v)
	if err != nil {
		return domain.Observation{}, err
	}
	return out.Clone(), nil
}
func (a *App) Observations(ctx context.Context, f domain.ObservationFilter) []domain.Observation {
	in := a.Catalog.Observations(ctx, f)
	out := make([]domain.Observation, len(in))
	for i, o := range in {
		out[i] = o.Clone()
	}
	return out
}
func (a *App) AddWindow(ctx context.Context, v domain.Window) (domain.Window, error) {
	return a.Planner.AddWindow(ctx, v)
}
func (a *App) Plan(ctx context.Context, v domain.PlanRequest) (domain.Plan, error) {
	return a.Planner.PlanNight(ctx, v)
}
func (a *App) Summary(ctx context.Context) domain.Summary { return a.Schedule.Summary(ctx) }
