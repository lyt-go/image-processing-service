package service

import (
	"imageprocessing/internal/config"
	"imageprocessing/internal/model"
	"imageprocessing/internal/store"
	"imageprocessing/pkg/logger"
	"testing"
)

func TestPresetNameConflictIsAtomic(t *testing.T) {
	s := New(store.NewMemoryStore(), logger.NewLevel(logger.LevelError), &config.Config{MaxPageSize: 100})
	a, _ := s.CreatePreset(model.Preset{Name: "thumbnail", Operation: model.OpResize})
	b, _ := s.CreatePreset(model.Preset{Name: "avatar", Operation: model.OpResize})
	if _, err := s.UpdatePreset(b.ID, model.Preset{Name: a.Name, Operation: model.OpResize}); err == nil {
		panic("duplicate preset should fail")
	}
	got, err := s.GetPreset(b.ID)
	if err != nil {
		panic(err)
	}
	if got.Name != "avatar" {
		t.Fatalf("failed conflict changed preset: %+v", got)
	}
}
