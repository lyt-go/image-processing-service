package service

import (
	"imageprocessing/internal/config"
	"imageprocessing/internal/model"
	"imageprocessing/internal/store"
	"imageprocessing/pkg/logger"
	"testing"
)

func TestRecordRejectsUnknownTask(t *testing.T) {
	s := New(store.NewMemoryStore(), logger.NewLevel(logger.LevelError), &config.Config{MaxPageSize: 100})
	img, _ := s.CreateImage(model.Image{Name: "photo", Format: "png"})
	_, err := s.CreateProcessRecord(model.ProcessRecord{ImageID: img.ID, TaskID: "missing-task", Action: model.RecordActionTransform})
	got := s.Stats().TotalRecords
	if err == nil || got != 0 {
		t.Fatalf("unknown task was accepted or changed record count: err=%v count=%d", err, got)
	}
}
