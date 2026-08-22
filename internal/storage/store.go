package storage

import (
	"context"
	"example.com/skyroute/internal/domain"
)

type Store interface {
	SaveSite(context.Context, domain.Site) error
	GetSite(context.Context, string) (domain.Site, error)
	ListSites(context.Context) []domain.Site
	SaveObservation(context.Context, domain.Observation) error
	ListObservations(context.Context, domain.ObservationFilter) []domain.Observation
	SaveWindow(context.Context, domain.Window) error
	ListWindows(context.Context) []domain.Window
}
