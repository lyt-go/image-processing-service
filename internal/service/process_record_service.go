package service

import (
	"sort"
	"time"

	"imageprocessing/internal/model"
	"imageprocessing/pkg/idgen"
)

// CreateProcessRecord 追加一条处理记录。
func (s *Service) CreateProcessRecord(in model.ProcessRecord) (*model.ProcessRecord, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetImage(in.ImageID); err != nil {
		return nil, model.NewValidationError("image_id", "关联图片不存在")
	}
	// 任务编号如果填写了，就必须对应一个现存的处理任务，否则会产生游离记录。
	if in.TaskID != "" {
		if _, err := s.store.GetTransformTask(in.TaskID); err != nil {
			return nil, model.NewValidationError("task_id", "关联处理任务不存在")
		}
	}
	in.ID = idgen.Hex()
	in.CreatedAt = time.Now()
	if err := s.store.CreateProcessRecord(&in); err != nil {
		return nil, err
	}
	return &in, nil
}

func (s *Service) GetProcessRecord(id string) (*model.ProcessRecord, error) {
	return s.store.GetProcessRecord(id)
}

func (s *Service) ListProcessRecords(filter model.RecordFilter, page, size int) ([]*model.ProcessRecord, int, error) {
	all := s.store.ListProcessRecords()
	matched := make([]*model.ProcessRecord, 0, len(all))
	for _, r := range all {
		if filter.Match(r) {
			matched = append(matched, r)
		}
	}
	sort.Slice(matched, func(a, b int) bool {
		return matched[a].CreatedAt.After(matched[b].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.ProcessRecord{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeleteProcessRecord(id string) error {
	if _, err := s.store.GetProcessRecord(id); err != nil {
		return err
	}
	return s.store.DeleteProcessRecord(id)
}
