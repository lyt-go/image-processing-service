package store

import (
	"imageprocessing/internal/model"
)

func (s *MemoryStore) CreateWatermark(w *model.Watermark) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.watermarks {
		if exist.Name == w.Name {
			return ErrConflict
		}
	}
	s.watermarks[w.ID] = w
	return nil
}

func (s *MemoryStore) GetWatermark(id string) (*model.Watermark, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	w, ok := s.watermarks[id]
	if !ok {
		return nil, ErrNotFound
	}
	return w, nil
}

func (s *MemoryStore) ListWatermarks() []*model.Watermark {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Watermark, 0, len(s.watermarks))
	for _, w := range s.watermarks {
		list = append(list, w)
	}
	return list
}

func (s *MemoryStore) UpdateWatermark(w *model.Watermark) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.watermarks[w.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.watermarks {
		if exist.ID != w.ID && exist.Name == w.Name {
			return ErrConflict
		}
	}
	s.watermarks[w.ID] = w
	return nil
}

func (s *MemoryStore) DeleteWatermark(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.watermarks[id]; !ok {
		return ErrNotFound
	}
	delete(s.watermarks, id)
	return nil
}
