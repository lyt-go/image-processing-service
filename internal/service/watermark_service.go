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
	// 在副本上改动，确保 store 因冲突/校验失败拒绝写入时，原记录保持不变。
	updated := *exist
	updated.Name = in.Name
	updated.Text = in.Text
	updated.Position = in.Position
	updated.Opacity = in.Opacity
	updated.Enabled = in.Enabled
	if err := updated.Validate(); err != nil {
		return nil, err
	}
	updated.UpdatedAt = time.Now()
	if err := s.store.UpdateWatermark(&updated); err != nil {
		return nil, err
	}
	return &updated, nil
}

func (s *Service) ToggleWatermark(id string) (*model.Watermark, error) {
	w, err := s.store.GetWatermark(id)
	if err != nil {
		return nil, err
	}
	w.Enabled = !w.Enabled
	w.UpdatedAt = time.Now()
	if err := s.store.UpdateWatermark(w); err != nil {
		return nil, err
	}
	return w, nil
}

func (s *Service) DeleteWatermark(id string) error {
	if _, err := s.store.GetWatermark(id); err != nil {
		return err
	}
	return s.store.DeleteWatermark(id)
}
