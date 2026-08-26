package model

import (
	"strings"
	"time"
)

const (
	PositionTopLeft     = "top_left"
	PositionTopRight    = "top_right"
	PositionBottomLeft  = "bottom_left"
	PositionBottomRight = "bottom_right"
	PositionCenter      = "center"
)

var watermarkPositions = map[string]bool{
	PositionTopLeft: true, PositionTopRight: true,
	PositionBottomLeft: true, PositionBottomRight: true, PositionCenter: true,
}

// Watermark 表示一个水印模板。
type Watermark struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Text      string    `json:"text"`
	Position  string    `json:"position"`
	Opacity   float64   `json:"opacity"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (w *Watermark) Validate() error {
	w.Name = strings.TrimSpace(w.Name)
	w.Text = strings.TrimSpace(w.Text)
	w.Position = strings.TrimSpace(w.Position)
	if w.Name == "" {
		return NewValidationError("name", "水印名称不能为空")
	}
	if w.Text == "" {
		return NewValidationError("text", "水印文本不能为空")
	}
	if w.Position == "" {
		w.Position = PositionBottomRight
	}
	if !watermarkPositions[w.Position] {
		return NewValidationError("position", "水印位置不合法")
	}
	if w.Opacity < 0 || w.Opacity > 1 {
		return NewValidationError("opacity", "水印透明度必须在 0 到 1 之间")
	}
	if w.Opacity == 0 {
		w.Opacity = 0.5
	}
	return nil
}

type WatermarkFilter struct {
	Position string
	Enabled  *bool
}

func (f WatermarkFilter) Match(w *Watermark) bool {
	if f.Position != "" && w.Position != f.Position {
		return false
	}
	if f.Enabled != nil && w.Enabled != *f.Enabled {
		return false
	}
	return true
}
