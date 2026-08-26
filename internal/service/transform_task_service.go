package service

import (
	"sort"
	"time"

	"imageprocessing/internal/model"
	"imageprocessing/pkg/idgen"
)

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
// 状态机的"读-判-写"在 store 内以 compare-and-set 方式原子完成：store 在同一
// 临界区内读取当前状态、校验流转合法性、写回新状态。并发推进同一任务时，只有
// 第一个请求能成功推进，其余请求读到的当前状态已是推进后的值，无法再次合法
// 流转，从而返回冲突而不重复生效。
//
// 错误区分：
//   - to 不是状态机里的合法目标（结构性非法，如 pending -> success）：400；
//   - 任务已被并发抢先推进到 to（重放）或推进到不允许再到 to 的状态：409。
func (s *Service) TransitionTask(id, to string, errMsg string) (*model.TransformTask, error) {
	if to != model.TaskRunning && to != model.TaskSuccess && to != model.TaskFailed {
		return nil, model.NewValidationError("status", "不支持的目标状态: "+to)
	}
	updated, err := s.store.TransitionTransformTask(id, to, errMsg)
	if err != nil {
		return nil, err
	}
	s.log.Infof("任务 %s 流转到 %s", updated.ID, to)
	return updated, nil
}

// DeleteTransformTask 删除任务。
func (s *Service) DeleteTransformTask(id string) error {
	if _, err := s.store.GetTransformTask(id); err != nil {
		return err
	}
	return s.store.DeleteTransformTask(id)
}
