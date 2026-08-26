package service

import (
	"imageprocessing/internal/config"
	"imageprocessing/internal/model"
	"imageprocessing/internal/store"
	"imageprocessing/pkg/logger"
	"testing"
)

func TestRejectedFormatLeavesImageIntact(t *testing.T) {
	s := New(store.NewMemoryStore(), logger.NewLevel(logger.LevelError), &config.Config{MaxPageSize: 100})
	img, err := s.CreateImage(model.Image{Name: "cover", Format: "png"})
	if err != nil {
		panic(err)
	}
	if _, err = s.UpdateImage(img.ID, model.Image{Name: "broken", Format: "tiff"}); err == nil {
		panic("invalid format should fail")
	}
	got, err := s.GetImage(img.ID)
	if err != nil {
		panic(err)
	}
	if got.Name != "cover" || got.Format != "png" {
		t.Fatalf("failed update changed image: %+v", got)
	}
}
