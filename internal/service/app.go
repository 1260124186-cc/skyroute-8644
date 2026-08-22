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
	return a.Catalog.RegisterSite(ctx, v)
}
func (a *App) GetSite(ctx context.Context, id string) (domain.Site, error) {
	return a.Catalog.Site(ctx, id)
}
func (a *App) Sites(ctx context.Context) []domain.Site { return a.Catalog.Sites(ctx) }
func (a *App) Capture(ctx context.Context, v domain.Observation) (domain.Observation, error) {
	// Propagate cancellation through to the storage layer so a cancelled
	// client request does not leave a partial observation behind.
	return a.Catalog.CaptureObservation(ctx, v)
}
func (a *App) Observations(ctx context.Context, f domain.ObservationFilter) []domain.Observation {
	return a.Catalog.Observations(ctx, f)
}
func (a *App) AddWindow(ctx context.Context, v domain.Window) (domain.Window, error) {
	return a.Planner.AddWindow(ctx, v)
}
func (a *App) Plan(ctx context.Context, v domain.PlanRequest) (domain.Plan, error) {
	return a.Planner.PlanNight(ctx, v)
}
func (a *App) Summary(ctx context.Context) domain.Summary { return a.Schedule.Summary(ctx) }
