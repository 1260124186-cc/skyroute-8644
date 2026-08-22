package catalog

import (
	"context"
	"example.com/skyroute/internal/domain"
	"example.com/skyroute/internal/storage"
)

type Service struct{ store storage.Store }

func New(s storage.Store) *Service { return &Service{store: s} }
func (s *Service) RegisterSite(ctx context.Context, site domain.Site) (domain.Site, error) {
	site = site.Normalized()
	if err := site.Validate(); err != nil {
		return domain.Site{}, err
	}
	if err := s.store.SaveSite(ctx, site.Clone()); err != nil {
		return domain.Site{}, err
	}
	return site.Clone(), nil

}
func (s *Service) Site(ctx context.Context, id string) (domain.Site, error) {
	out, err := s.store.GetSite(ctx, id)
	if err != nil {
		return domain.Site{}, err
	}
	return out.Clone(), nil
}
func (s *Service) Sites(ctx context.Context) []domain.Site {
	in := s.store.ListSites(ctx)
	out := make([]domain.Site, len(in))
	for i, v := range in {
		out[i] = v.Clone()
	}
	return out
}
