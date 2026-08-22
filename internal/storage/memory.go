package storage

import (
	"context"
	"example.com/skyroute/internal/domain"
	"sync"
)

type Memory struct {
	// stored values are deep-copied on Save and on read so callers cannot
	// mutate the persisted state through shared slice headers.

	mu           sync.RWMutex
	sites        map[string]domain.Site
	observations map[string]domain.Observation
	windows      map[string]domain.Window
}

func NewMemory() *Memory {
	return &Memory{sites: map[string]domain.Site{}, observations: map[string]domain.Observation{}, windows: map[string]domain.Window{}}
}
func (m *Memory) SaveSite(ctx context.Context, s domain.Site) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.sites[s.ID]; ok {
		return domain.ErrConflict
	}
	m.sites[s.ID] = s.Clone()
	return nil
}
func (m *Memory) GetSite(ctx context.Context, id string) (domain.Site, error) {
	if err := ctx.Err(); err != nil {
		return domain.Site{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.sites[id]
	if !ok {
		return domain.Site{}, domain.ErrNotFound
	}
	return s.Clone(), nil
}
func (m *Memory) ListSites(ctx context.Context) []domain.Site {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]domain.Site, 0, len(m.sites))
	for _, s := range m.sites {
		out = append(out, s.Clone())
	}
	return out
}
func (m *Memory) SaveObservation(ctx context.Context, o domain.Observation) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.observations[o.ID]; ok {
		return domain.ErrConflict
	}
	m.observations[o.ID] = o.Clone()
	return nil
}
func (m *Memory) ListObservations(ctx context.Context, f domain.ObservationFilter) []domain.Observation {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]domain.Observation, 0, len(m.observations))
	for _, o := range m.observations {
		if f.Match(o) {
			out = append(out, o.Clone())
		}
	}
	return out
}
func (m *Memory) SaveWindow(ctx context.Context, w domain.Window) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.windows[w.ID]; ok {
		return domain.ErrConflict
	}
	m.windows[w.ID] = w
	return nil
}
func (m *Memory) ListWindows(ctx context.Context) []domain.Window {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]domain.Window, 0, len(m.windows))
	for _, w := range m.windows {
		out = append(out, w)
	}
	return out
}
