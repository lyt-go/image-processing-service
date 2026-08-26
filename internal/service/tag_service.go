package service

import (
	"sort"
	"time"

	"imageprocessing/internal/model"
	"imageprocessing/pkg/idgen"
)

func (s *Service) CreateTag(in model.Tag) (*model.Tag, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	in.ID = idgen.Hex()
	in.CreatedAt = now
	in.UpdatedAt = now
	if err := s.store.CreateTag(&in); err != nil {
		return nil, err
	}
	return &in, nil
}

func (s *Service) GetTag(id string) (*model.Tag, error) {
	return s.store.GetTag(id)
}

func (s *Service) ListTags(filter model.TagFilter, page, size int) ([]*model.Tag, int, error) {
	all := s.store.ListTags()
	matched := make([]*model.Tag, 0, len(all))
	for _, t := range all {
		if filter.Match(t) {
			matched = append(matched, t)
		}
	}
	sort.Slice(matched, func(a, b int) bool {
		return matched[a].Name < matched[b].Name
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Tag{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateTag(id string, in model.Tag) (*model.Tag, error) {
	exist, err := s.store.GetTag(id)
	if err != nil {
		return nil, err
	}
	// 在副本上改动，确保 store 因冲突/校验失败拒绝写入时，原记录保持不变。
	updated := *exist
	updated.Name = in.Name
	updated.Color = in.Color
	if err := updated.Validate(); err != nil {
		return nil, err
	}
	updated.UpdatedAt = time.Now()
	if err := s.store.UpdateTag(&updated); err != nil {
		return nil, err
	}
	return &updated, nil
}

func (s *Service) DeleteTag(id string) error {
	if _, err := s.store.GetTag(id); err != nil {
		return err
	}
	return s.store.DeleteTag(id)
}
