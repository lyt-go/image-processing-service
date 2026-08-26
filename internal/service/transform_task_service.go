package service

import (
	"context"
	"sort"
	"time"

	"imageprocessing/internal/model"
	"imageprocessing/pkg/idgen"
)

// WaitForTask 等待处理任务进入终态。
// 当 ctx 被取消（例如客户端断开连接）时立即停止轮询并返回 ctx.Err()。
func (s *Service) WaitForTask(ctx context.Context, id string, pollInterval time.Duration) (*model.TransformTask, error) {
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for {
		task, err := s.store.GetTransformTask(id)
		if err != nil {
			return nil, err
		}
		if task.Status == model.TaskSuccess || task.Status == model.TaskFailed {
			return task, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ticker.C:
		}
	}
}

// CreateTransformTask 创建一个处理任务。
func (s *Service) CreateTransformTask(in model.TransformTask) (*model.TransformTask, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetImage(in.ImageID); err != nil {
		return nil, model.NewValidationError("image_id", "关联图片不存在")
	}
	now := time.Now()
	in.ID = idgen.Hex()
	in.Status = model.TaskPending
	in.ErrorMsg = ""
	in.CreatedAt = now
	in.UpdatedAt = now
	if err := s.store.CreateTransformTask(&in); err != nil {
		return nil, err
	}
	s.log.Infof("创建处理任务 %s (%s)", in.ID, in.Operation)
	return &in, nil
}

// GetTransformTask 获取任务详情。
func (s *Service) GetTransformTask(id string) (*model.TransformTask, error) {
	return s.store.GetTransformTask(id)
}

// ListTransformTasks 分页查询任务。
func (s *Service) ListTransformTasks(filter model.TaskFilter, page, size int) ([]*model.TransformTask, int, error) {
	all := s.store.ListTransformTasks()
	matched := make([]*model.TransformTask, 0, len(all))
	for _, t := range all {
		if filter.Match(t) {
			matched = append(matched, t)
		}
	}
	sort.Slice(matched, func(a, b int) bool {
		return matched[a].CreatedAt.After(matched[b].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.TransformTask{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// TransitionTask 推进任务状态机（pending -> running -> success/failed）。
func (s *Service) TransitionTask(id, to string, errMsg string) (*model.TransformTask, error) {
	t, err := s.store.GetTransformTask(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransition(t.Status, to) {
		return nil, model.NewValidationError("status", "非法的状态流转: "+t.Status+" -> "+to)
	}
	t.Status = to
	t.ErrorMsg = errMsg
	t.UpdatedAt = time.Now()
	if err := s.store.UpdateTransformTask(t); err != nil {
		return nil, err
	}
	s.log.Infof("任务 %s 流转到 %s", t.ID, to)
	return t, nil
}

// DeleteTransformTask 删除任务。
func (s *Service) DeleteTransformTask(id string) error {
	if _, err := s.store.GetTransformTask(id); err != nil {
		return err
	}
	return s.store.DeleteTransformTask(id)
}
