package model

import (
	"strings"
	"time"
)

// Preset 表示一组可复用的处理参数预设。
type Preset struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Operation   string    `json:"operation"`
	Params      string    `json:"params"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (p *Preset) Validate() error {
	p.Name = strings.TrimSpace(p.Name)
	p.Operation = strings.ToLower(strings.TrimSpace(p.Operation))
	p.Description = strings.TrimSpace(p.Description)
	if p.Name == "" {
		return NewValidationError("name", "预设名称不能为空")
	}
	switch p.Operation {
	case OpResize, OpRotate, OpCrop, OpConvert:
	default:
		return NewValidationError("operation", "不支持的处理操作")
	}
	return nil
}

type PresetFilter struct {
	Operation string
	Keyword   string
}

func (f PresetFilter) Match(p *Preset) bool {
	if f.Operation != "" && p.Operation != strings.ToLower(strings.TrimSpace(f.Operation)) {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(p.Name), k) &&
			!strings.Contains(strings.ToLower(p.Description), k) {
			return false
		}
	}
	return true
}
