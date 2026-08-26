package store

import (
	"imageprocessing/internal/model"
)

// CreateTransformTask 存入传入任务的副本，调用方后续修改原对象不会影响 store 内部状态。
func (s *MemoryStore) CreateTransformTask(t *model.TransformTask) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := *t
	s.transformTasks[cp.ID] = &cp
	return nil
}

// GetTransformTask 返回任务的副本，调用方修改返回值不会改变 store 内部状态。
func (s *MemoryStore) GetTransformTask(id string) (*model.TransformTask, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.transformTasks[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *t
	return &cp, nil
}

func (s *MemoryStore) ListTransformTasks() []*model.TransformTask {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.TransformTask, 0, len(s.transformTasks))
	for _, t := range s.transformTasks {
		cp := *t
		list = append(list, &cp)
	}
	return list
}

func (s *MemoryStore) UpdateTransformTask(t *model.TransformTask) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.transformTasks[t.ID]; !ok {
		return ErrNotFound
	}
	cp := *t
	s.transformTasks[cp.ID] = &cp
	return nil
}

func (s *MemoryStore) DeleteTransformTask(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.transformTasks[id]; !ok {
		return ErrNotFound
	}
	delete(s.transformTasks, id)
	return nil
}
