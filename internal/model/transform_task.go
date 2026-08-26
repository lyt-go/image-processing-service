package model

import (
	"strings"
	"time"
)

const (
	TaskPending = "pending"
	TaskRunning = "running"
	TaskSuccess = "success"
	TaskFailed  = "failed"
)

const (
	OpResize  = "resize"
	OpRotate  = "rotate"
	OpCrop    = "crop"
	OpConvert = "convert"
)

var taskTransitions = map[string]map[string]bool{
	TaskPending: {TaskRunning: true, TaskFailed: true},
	TaskRunning: {TaskSuccess: true, TaskFailed: true},
	TaskSuccess: {},
	TaskFailed:  {},
}

// TransformTask 表示对图片的一次处理任务。
type TransformTask struct {
	ID        string    `json:"id"`
	ImageID   string    `json:"image_id"`
	Operation string    `json:"operation"`
	Params    string    `json:"params"`
	Status    string    `json:"status"`
	ErrorMsg  string    `json:"error_msg"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func CanTransition(from, to string) bool {
	if m, ok := taskTransitions[from]; ok {
		return m[to]
	}
	return false
}

func (t *TransformTask) Validate() error {
	t.Operation = strings.ToLower(strings.TrimSpace(t.Operation))
	t.Params = strings.TrimSpace(t.Params)
	t.ImageID = strings.TrimSpace(t.ImageID)
	if t.ImageID == "" {
		return NewValidationError("image_id", "图片 ID 不能为空")
	}
	switch t.Operation {
	case OpResize, OpRotate, OpCrop, OpConvert:
	default:
		return NewValidationError("operation", "不支持的处理操作")
	}
	if t.Status == "" {
		t.Status = TaskPending
	}
	if t.Status != TaskPending && t.Status != TaskRunning && t.Status != TaskSuccess && t.Status != TaskFailed {
		return NewValidationError("status", "任务状态不合法")
	}
	return nil
}

type TaskFilter struct {
	ImageID   string
	Status    string
	Operation string
}

func (f TaskFilter) Match(t *TransformTask) bool {
	if f.ImageID != "" && t.ImageID != f.ImageID {
		return false
	}
	if f.Status != "" && t.Status != f.Status {
		return false
	}
	if f.Operation != "" && t.Operation != strings.ToLower(strings.TrimSpace(f.Operation)) {
		return false
	}
	return true
}
