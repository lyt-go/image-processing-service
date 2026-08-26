package model

import (
	"strings"
	"time"
)

const (
	ImageStatusActive   = "active"
	ImageStatusArchived = "archived"
)

var imageFormats = map[string]bool{
	"png": true, "jpg": true, "jpeg": true, "gif": true, "webp": true, "bmp": true,
}

// Image 表示一张待处理或已处理的图片。
type Image struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Format    string    `json:"format"`
	Width     int       `json:"width"`
	Height    int       `json:"height"`
	SizeBytes int64     `json:"size_bytes"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (i *Image) Validate() error {
	i.Name = strings.TrimSpace(i.Name)
	i.Format = strings.ToLower(strings.TrimSpace(i.Format))
	if i.Name == "" {
		return NewValidationError("name", "图片名称不能为空")
	}
	if i.Format == "" {
		i.Format = "png"
	}
	if !imageFormats[i.Format] {
		return NewValidationError("format", "不支持的图片格式")
	}
	if i.Width < 0 {
		return NewValidationError("width", "图片宽度不能为负")
	}
	if i.Height < 0 {
		return NewValidationError("height", "图片高度不能为负")
	}
	if i.SizeBytes < 0 {
		return NewValidationError("size_bytes", "图片大小不能为负")
	}
	if i.Status == "" {
		i.Status = ImageStatusActive
	}
	if i.Status != ImageStatusActive && i.Status != ImageStatusArchived {
		return NewValidationError("status", "图片状态不合法")
	}
	return nil
}

type ImageFilter struct {
	Format  string
	Status  string
	Keyword string
}

func (f ImageFilter) Match(i *Image) bool {
	if f.Format != "" && i.Format != strings.ToLower(strings.TrimSpace(f.Format)) {
		return false
	}
	if f.Status != "" && i.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(i.Name), k) {
			return false
		}
	}
	return true
}
