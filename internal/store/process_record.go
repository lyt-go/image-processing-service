package store

import (
	"imageprocessing/internal/model"
)

func (s *MemoryStore) CreateProcessRecord(r *model.ProcessRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.processRecords[r.ID] = r
	return nil
}

func (s *MemoryStore) GetProcessRecord(id string) (*model.ProcessRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.processRecords[id]
	if !ok {
		return nil, ErrNotFound
	}
	return r, nil
}

func (s *MemoryStore) ListProcessRecords() []*model.ProcessRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.ProcessRecord, 0, len(s.processRecords))
	for _, r := range s.processRecords {
		list = append(list, r)
	}
	return list
}

func (s *MemoryStore) DeleteProcessRecord(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.processRecords[id]; !ok {
		return ErrNotFound
	}
	delete(s.processRecords, id)
	return nil
}
