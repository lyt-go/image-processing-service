package service

import (
	"imageprocessing/internal/config"
	"imageprocessing/internal/model"
	"imageprocessing/internal/store"
	"imageprocessing/pkg/logger"
	"testing"
)

func TestImagePageMutationIsolation(t *testing.T) {
	s := New(store.NewMemoryStore(), logger.NewLevel(logger.LevelError), &config.Config{MaxPageSize: 100})
	img, _ := s.CreateImage(model.Image{Name: "original", Format: "png"})
	items, _, err := s.ListImages(model.ImageFilter{}, 1, 10)
	if err != nil {
		panic(err)
	}
	if len(items) != 1 {
		panic("expected one listed image")
	}
	items[0].Name = "changed by caller"
	got, err := s.GetImage(img.ID)
	if err != nil {
		panic(err)
	}
	if got.Name != "original" {
		t.Fatalf("list mutation leaked into store: %+v", got)
	}
}
