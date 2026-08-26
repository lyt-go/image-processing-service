package service

import (
	"sort"
	"time"

	"imageprocessing/internal/model"
	"imageprocessing/pkg/idgen"
)

func (s *Service) CreatePreset(in model.Preset) (*model.Preset, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	in.ID = idgen.Hex()
	in.CreatedAt = now
	in.UpdatedAt = now
	if err := s.store.CreatePreset(&in); err != nil {
		return nil, err
	}
	return &in, nil
}

func (s *Service) GetPreset(id string) (*model.Preset, error) {
	return s.store.GetPreset(id)
}

func (s *Service) ListPresets(filter model.PresetFilter, page, size int) ([]*model.Preset, int, error) {
	all := s.store.ListPresets()
	matched := make([]*model.Preset, 0, len(all))
	for _, p := range all {
		if filter.Match(p) {
			matched = append(matched, p)
		}
	}
	sort.Slice(matched, func(a, b int) bool {
		return matched[a].Name < matched[b].Name
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Preset{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdatePreset(id string, in model.Preset) (*model.Preset, error) {
	exist, err := s.store.GetPreset(id)
	if err != nil {
		return nil, err
	}
	// 在副本上改动，确保 store 因冲突/校验失败拒绝写入时，原记录保持不变。
	updated := *exist
	updated.Name = in.Name
	updated.Operation = in.Operation
	updated.Params = in.Params
	updated.Description = in.Description
	if err := updated.Validate(); err != nil {
		return nil, err
	}
	updated.UpdatedAt = time.Now()
	if err := s.store.UpdatePreset(&updated); err != nil {
		return nil, err
	}
	return &updated, nil
}

func (s *Service) DeletePreset(id string) error {
	if _, err := s.store.GetPreset(id); err != nil {
		return err
	}
	return s.store.DeletePreset(id)
}
