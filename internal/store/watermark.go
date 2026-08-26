package store

import (
	"time"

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
	// 返回副本，避免调用方在锁外修改到 map 内的共享指针。
	cp := *w
	return &cp, nil
}

func (s *MemoryStore) ListWatermarks() []*model.Watermark {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Watermark, 0, len(s.watermarks))
	for _, w := range s.watermarks {
		cp := *w
		list = append(list, &cp)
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
	// 存入副本，隔离入参指针，防止外部后续修改回灌到 store。
	cp := *w
	s.watermarks[w.ID] = &cp
	return nil
}

// ToggleWatermark 在单把写锁内完成读取-翻转-写回，保证并发切换时每次都算数：
// 不会出现偶数次切换后状态错乱，也不会有对共享 Watermark 的数据竞争。
func (s *MemoryStore) ToggleWatermark(id string) (*model.Watermark, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w, ok := s.watermarks[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *w
	cp.Enabled = !cp.Enabled
	cp.UpdatedAt = time.Now()
	s.watermarks[id] = &cp
	return &cp, nil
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
