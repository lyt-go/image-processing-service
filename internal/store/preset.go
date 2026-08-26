package store

import (
	"imageprocessing/internal/model"
)

func (s *MemoryStore) CreatePreset(p *model.Preset) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.presets {
		if exist.Name == p.Name {
			return ErrConflict
		}
	}
	s.presets[p.ID] = p
	return nil
}

func (s *MemoryStore) GetPreset(id string) (*model.Preset, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.presets[id]
	if !ok {
		return nil, ErrNotFound
	}
	return p, nil
}

func (s *MemoryStore) ListPresets() []*model.Preset {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Preset, 0, len(s.presets))
	for _, p := range s.presets {
		list = append(list, p)
	}
	return list
}

func (s *MemoryStore) UpdatePreset(p *model.Preset) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.presets[p.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.presets {
		if exist.ID != p.ID && exist.Name == p.Name {
			return ErrConflict
		}
	}
	s.presets[p.ID] = p
	return nil
}

func (s *MemoryStore) DeletePreset(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.presets[id]; !ok {
		return ErrNotFound
	}
	delete(s.presets, id)
	return nil
}
