package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"imageprocessing/internal/config"
	"imageprocessing/internal/model"
	"imageprocessing/internal/store"
	"imageprocessing/pkg/logger"
)

func TestCanceledTaskWaitStopsPromptly(t *testing.T) {
	s := New(store.NewMemoryStore(), logger.NewLevel(logger.LevelError), &config.Config{MaxPageSize: 100})
	img, _ := s.CreateImage(model.Image{Name: "photo", Format: "png"})
	task, _ := s.CreateTransformTask(model.TransformTask{ImageID: img.ID, Operation: model.OpResize})
	done := make(chan struct{})
	go func() {
		defer close(done)
		time.Sleep(150 * time.Millisecond)
		_, _ = s.TransitionTask(task.ID, model.TaskRunning, "")
		_, _ = s.TransitionTask(task.ID, model.TaskSuccess, "")
	}()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	started := time.Now()
	_, err := s.WaitForTask(ctx, task.ID, 500*time.Millisecond)
	elapsed := time.Since(started)
	<-done
	if !errors.Is(err, context.Canceled) || elapsed > 100*time.Millisecond {
		t.Fatalf("canceled wait kept polling: err=%v elapsed=%s", err, elapsed)
	}
}
