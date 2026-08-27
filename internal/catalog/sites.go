package catalog

import (
	"context"
	"example.com/skyroute/internal/domain"
	"example.com/skyroute/internal/storage"
	"fmt"
)

type Service struct{ store storage.Store }

func New(s storage.Store) *Service { return &Service{store: s} }
func (s *Service) RegisterSite(ctx context.Context, site domain.Site) (domain.Site, error) {
	site = site.Normalized()
	if err := site.Validate(); err != nil {
		return domain.Site{}, fmt.Errorf("validate site: %w", err)
	}
	if err := s.store.SaveSite(ctx, site); err != nil {
		return domain.Site{}, fmt.Errorf("register site: %w", err)
	}
	return site, nil
}
func (s *Service) Site(ctx context.Context, id string) (domain.Site, error) {
	return s.store.GetSite(ctx, id)
}
func (s *Service) Sites(ctx context.Context) []domain.Site { return s.store.ListSites(ctx) }
