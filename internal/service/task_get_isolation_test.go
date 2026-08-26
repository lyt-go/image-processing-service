package service

import (
	"imageprocessing/internal/config"
	"imageprocessing/internal/model"
	"imageprocessing/internal/store"
	"imageprocessing/pkg/logger"
	"testing"
)

func TestTaskGetDoesNotExposeStorePointer(t *testing.T) {
	s := New(store.NewMemoryStore(), logger.NewLevel(logger.LevelError), &config.Config{MaxPageSize: 100})
	img, _ := s.CreateImage(model.Image{Name: "photo", Format: "png"})
	task, _ := s.CreateTransformTask(model.TransformTask{ImageID: img.ID, Operation: model.OpResize})
	view, err := s.GetTransformTask(task.ID)
	if err != nil {
		panic(err)
	}
	view.Status = model.TaskSuccess
	stored, err := s.GetTransformTask(task.ID)
	if err != nil {
		panic(err)
	}
	if stored.Status != model.TaskPending {
		t.Fatalf("caller mutation changed task lifecycle: %+v", stored)
	}
}
