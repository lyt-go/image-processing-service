package model

import (
	"strings"
	"time"
)

const (
	RecordActionTransform = "transform"
	RecordActionWatermark = "watermark"
	RecordActionTag       = "tag"
	RecordActionDelete    = "delete"
)

// ProcessRecord 表示一次处理动作的审计记录。
type ProcessRecord struct {
	ID        string    `json:"id"`
	TaskID    string    `json:"task_id"`
	ImageID   string    `json:"image_id"`
	Action    string    `json:"action"`
	Result    string    `json:"result"`
	CreatedAt time.Time `json:"created_at"`
}

func (r *ProcessRecord) Validate() error {
	r.TaskID = strings.TrimSpace(r.TaskID)
	r.ImageID = strings.TrimSpace(r.ImageID)
	r.Action = strings.TrimSpace(r.Action)
	if r.ImageID == "" {
		return NewValidationError("image_id", "图片 ID 不能为空")
	}
	if r.Action == "" {
		r.Action = RecordActionTransform
	}
	switch r.Action {
	case RecordActionTransform, RecordActionWatermark, RecordActionTag, RecordActionDelete:
	default:
		return NewValidationError("action", "处理动作不合法")
	}
	return nil
}

type RecordFilter struct {
	ImageID string
	Action  string
	TaskID  string
}

func (f RecordFilter) Match(r *ProcessRecord) bool {
	if f.ImageID != "" && r.ImageID != f.ImageID {
		return false
	}
	if f.Action != "" && r.Action != f.Action {
		return false
	}
	if f.TaskID != "" && r.TaskID != f.TaskID {
		return false
	}
	return true
}
