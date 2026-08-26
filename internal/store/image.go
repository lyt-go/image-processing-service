package store

import (
	"imageprocessing/internal/model"
)

// cloneImage 返回 img 的值拷贝。
// store 对外返回的指针与其内部保存的对象互不影响：调用方修改返回值
// 不会污染 store 数据，store 内部变更也不会反映到已返回的引用上。
// Image 全部字段为值类型，浅拷贝即可实现完整隔离。
func cloneImage(img *model.Image) *model.Image {
	if img == nil {
		return nil
	}
	c := *img
	return &c
}

func (s *MemoryStore) CreateImage(i *model.Image) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.images[i.ID] = cloneImage(i)
	return nil
}

func (s *MemoryStore) GetImage(id string) (*model.Image, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	i, ok := s.images[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneImage(i), nil
}

func (s *MemoryStore) ListImages() []*model.Image {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Image, 0, len(s.images))
	for _, i := range s.images {
		list = append(list, cloneImage(i))
	}
	return list
}

func (s *MemoryStore) UpdateImage(i *model.Image) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.images[i.ID]; !ok {
		return ErrNotFound
	}
	s.images[i.ID] = cloneImage(i)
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
