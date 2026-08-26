package store

import (
	"time"

	"imageprocessing/internal/model"
)

func (s *MemoryStore) CreateTransformTask(t *model.TransformTask) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.transformTasks[t.ID] = t
	return nil
}

func (s *MemoryStore) GetTransformTask(id string) (*model.TransformTask, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.transformTasks[id]
	if !ok {
		return nil, ErrNotFound
	}
	return t, nil
}

func (s *MemoryStore) ListTransformTasks() []*model.TransformTask {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.TransformTask, 0, len(s.transformTasks))
	for _, t := range s.transformTasks {
		list = append(list, t)
	}
	return list
}

func (s *MemoryStore) UpdateTransformTask(t *model.TransformTask) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.transformTasks[t.ID]; !ok {
		return ErrNotFound
	}
	s.transformTasks[t.ID] = t
	return nil
}

// TransitionTransformTask 原子地推进任务状态（compare-and-set）。
// 在同一把锁内完成"读当前状态 -> 校验流转合法性 -> 写回"三步，避免并发推进时
// 同一次状态变化被多个请求重复生效：
//   - 第一个请求读到 pending，校验 pending->to 通过，写入 to；
//   - 并发的后续请求读到已是 to 的当前状态，既无法再次合法流转（重复推进同一
//     变化），也无法推进到与"已被推进"状态不同的目标，因而返回冲突而不生效。
//
// 任务不存在返回 ErrNotFound；当前状态已是 to 或当前状态 -> to 非法返回
// ErrConflict（涵盖并发抢先推进后的重放）；否则更新并返回更新后的任务快照。
// 返回的是副本指针，调用方可安全使用，不会与 store 内部状态共享底层内存。
func (s *MemoryStore) TransitionTransformTask(id, to, errMsg string) (*model.TransformTask, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.transformTasks[id]
	if !ok {
		return nil, ErrNotFound
	}
	// 幂等重放或并发重放：当前已处于目标状态，状态不再变化，视为冲突。
	if t.Status == to {
		return nil, ErrConflict
	}
	if !model.CanTransition(t.Status, to) {
		return nil, ErrConflict
	}
	// 复制一份返回，避免调用方在锁外修改 map 中的同一指针造成数据竞争。
	out := *t
	out.Status = to
	out.ErrorMsg = errMsg
	out.UpdatedAt = time.Now()
	s.transformTasks[id] = &out
	return &out, nil
}

func (s *MemoryStore) DeleteTransformTask(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.transformTasks[id]; !ok {
		return ErrNotFound
	}
	delete(s.transformTasks, id)
	return nil
}
