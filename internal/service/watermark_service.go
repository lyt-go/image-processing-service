package service

import (
	"sort"
	"time"

	"imageprocessing/internal/model"
	"imageprocessing/pkg/idgen"
)

func (s *Service) CreateWatermark(in model.Watermark) (*model.Watermark, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	in.ID = idgen.Hex()
	in.CreatedAt = now
	in.UpdatedAt = now
	if err := s.store.CreateWatermark(&in); err != nil {
		return nil, err
	}
	return &in, nil
}

func (s *Service) GetWatermark(id string) (*model.Watermark, error) {
	return s.store.GetWatermark(id)
}

func (s *Service) ListWatermarks(filter model.WatermarkFilter, page, size int) ([]*model.Watermark, int, error) {
	all := s.store.ListWatermarks()
	matched := make([]*model.Watermark, 0, len(all))
	for _, w := range all {
		if filter.Match(w) {
			matched = append(matched, w)
		}
	}
	sort.Slice(matched, func(a, b int) bool {
		return matched[a].Name < matched[b].Name
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Watermark{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateWatermark(id string, in model.Watermark) (*model.Watermark, error) {
	exist, err := s.store.GetWatermark(id)
	if err != nil {
		return nil, err
	}
	exist.Name = in.Name
	exist.Text = in.Text
	exist.Position = in.Position
	exist.Opacity = in.Opacity
	exist.Enabled = in.Enabled
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateWatermark(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

func (s *Service) ToggleWatermark(id string) (*model.Watermark, error) {
	// 委托给 store 在单把写锁内原子地完成读取-翻转-写回，
	// 避免并发切换时多个 worker 读到同一旧值导致"偶数次切换变停用"
	// 或对共享 Watermark 的数据竞争。
	return s.store.ToggleWatermark(id)
}

func (s *Service) DeleteWatermark(id string) error {
	if _, err := s.store.GetWatermark(id); err != nil {
		return err
	}
	return s.store.DeleteWatermark(id)
}
