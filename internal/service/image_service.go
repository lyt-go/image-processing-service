package service

import (
	"sort"
	"time"

	"imageprocessing/internal/model"
	"imageprocessing/pkg/idgen"
)

// CreateImage 登记一张图片。
func (s *Service) CreateImage(in model.Image) (*model.Image, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	in.ID = idgen.Hex()
	in.CreatedAt = now
	in.UpdatedAt = now
	if err := s.store.CreateImage(&in); err != nil {
		return nil, err
	}
	s.log.Infof("创建图片 %s (%s)", in.ID, in.Name)
	return &in, nil
}

// GetImage 获取图片详情。
func (s *Service) GetImage(id string) (*model.Image, error) {
	return s.store.GetImage(id)
}

// ListImages 分页查询图片。
func (s *Service) ListImages(filter model.ImageFilter, page, size int) ([]*model.Image, int, error) {
	all := s.store.ListImages()
	matched := make([]*model.Image, 0, len(all))
	for _, i := range all {
		if filter.Match(i) {
			matched = append(matched, i)
		}
	}
	sort.Slice(matched, func(a, b int) bool {
		return matched[a].CreatedAt.After(matched[b].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Image{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateImage 更新图片基础信息。
func (s *Service) UpdateImage(id string, in model.Image) (*model.Image, error) {
	exist, err := s.store.GetImage(id)
	if err != nil {
		return nil, err
	}
	// 在副本上改动，确保 store 因校验失败拒绝写入时，原记录保持不变。
	updated := *exist
	updated.Name = in.Name
	updated.Format = in.Format
	updated.Width = in.Width
	updated.Height = in.Height
	updated.SizeBytes = in.SizeBytes
	updated.Status = in.Status
	if err := updated.Validate(); err != nil {
		return nil, err
	}
	updated.UpdatedAt = time.Now()
	if err := s.store.UpdateImage(&updated); err != nil {
		return nil, err
	}
	return &updated, nil
}

// ArchiveImage 归档一张图片。
func (s *Service) ArchiveImage(id string) (*model.Image, error) {
	img, err := s.store.GetImage(id)
	if err != nil {
		return nil, err
	}
	updated := *img
	updated.Status = model.ImageStatusArchived
	updated.UpdatedAt = time.Now()
	if err := s.store.UpdateImage(&updated); err != nil {
		return nil, err
	}
	return &updated, nil
}

// DeleteImage 删除图片，并追加删除记录。
func (s *Service) DeleteImage(id string) error {
	if _, err := s.store.GetImage(id); err != nil {
		return err
	}
	if err := s.store.DeleteImage(id); err != nil {
		return err
	}
	rec := &model.ProcessRecord{
		ID:        idgen.Hex(),
		ImageID:   id,
		Action:    model.RecordActionDelete,
		Result:    "deleted",
		CreatedAt: time.Now(),
	}
	_ = s.store.CreateProcessRecord(rec)
	return nil
}
