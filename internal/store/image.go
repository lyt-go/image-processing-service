package store

import (
	"imageprocessing/internal/model"
)

func (s *MemoryStore) CreateImage(i *model.Image) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.images[i.ID] = i
	return nil
}

func (s *MemoryStore) GetImage(id string) (*model.Image, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	i, ok := s.images[id]
	if !ok {
		return nil, ErrNotFound
	}
	return i, nil
}

func (s *MemoryStore) ListImages() []*model.Image {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Image, 0, len(s.images))
	for _, i := range s.images {
		list = append(list, i)
	}
	return list
}

func (s *MemoryStore) UpdateImage(i *model.Image) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.images[i.ID]; !ok {
		return ErrNotFound
	}
	s.images[i.ID] = i
	return nil
}

func (s *MemoryStore) DeleteImage(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.images[id]; !ok {
		return ErrNotFound
	}
	delete(s.images, id)
	return nil
}
