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
	exist.Name = in.Name
	exist.Format = in.Format
	exist.Width = in.Width
	exist.Height = in.Height
	exist.SizeBytes = in.SizeBytes
	exist.Status = in.Status
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateImage(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

// ArchiveImage 归档一张图片。
func (s *Service) ArchiveImage(id string) (*model.Image, error) {
	img, err := s.store.GetImage(id)
	if err != nil {
		return nil, err
	}
	img.Status = model.ImageStatusArchived
	img.UpdatedAt = time.Now()
	if err := s.store.UpdateImage(img); err != nil {
		return nil, err
	}
	return img, nil
}

// DeleteImage 删除图片，并追加删除记录。
// 顺序为「先写删除记录、后删图片」：删除为不可逆操作，必须保证审计记录落库成功后再执行，
// 否则一旦记录写入失败而图片已被删除，将留下无法追溯的删除操作。任何一步失败都直接返回错误，
// 让调用方明确感知审计未完成并可重试。
func (s *Service) DeleteImage(id string) error {
	if _, err := s.store.GetImage(id); err != nil {
		return err
	}
	rec := &model.ProcessRecord{
		ID:        idgen.Hex(),
		ImageID:   id,
		Action:    model.RecordActionDelete,
		Result:    "deleted",
		CreatedAt: time.Now(),
	}
	if err := s.store.CreateProcessRecord(rec); err != nil {
		return err
	}
	if err := s.store.DeleteImage(id); err != nil {
		// 图片删除失败时回滚刚写入的审计记录，避免悬挂记录。
		if delErr := s.store.DeleteProcessRecord(rec.ID); delErr != nil {
			s.log.Errorf("删除图片 %s 失败后回滚审计记录 %s 失败: %v", id, rec.ID, delErr)
		}
		return err
	}
	s.log.Infof("删除图片 %s，审计记录 %s", id, rec.ID)
	return nil
}
