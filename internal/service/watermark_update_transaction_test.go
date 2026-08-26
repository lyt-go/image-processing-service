package service

import (
	"imageprocessing/internal/config"
	"imageprocessing/internal/model"
	"imageprocessing/internal/store"
	"imageprocessing/pkg/logger"
	"testing"
)

func TestWatermarkValidationIsAtomic(t *testing.T) {
	s := New(store.NewMemoryStore(), logger.NewLevel(logger.LevelError), &config.Config{MaxPageSize: 100})
	w, _ := s.CreateWatermark(model.Watermark{Name: "brand", Text: "X", Position: model.PositionCenter, Opacity: 0.8, Enabled: true})
	if _, err := s.UpdateWatermark(w.ID, model.Watermark{Name: "broken", Text: "Y", Position: model.PositionCenter, Opacity: 2}); err == nil {
		panic("invalid opacity should fail")
	}
	got, err := s.GetWatermark(w.ID)
	if err != nil {
		panic(err)
	}
	if got.Name != "brand" || got.Opacity != 0.8 {
		t.Fatalf("failed update changed watermark: %+v", got)
	}
}
