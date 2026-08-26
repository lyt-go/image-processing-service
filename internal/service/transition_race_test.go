package service

import (
	"imageprocessing/internal/config"
	"imageprocessing/internal/model"
	"imageprocessing/internal/store"
	"imageprocessing/pkg/logger"
	"sync"
	"testing"
)

type transitionBarrierStore struct {
	*store.MemoryStore
	mu      sync.Mutex
	armed   bool
	waiting int
	total   int
	release chan struct{}
}

func (s *transitionBarrierStore) GetTransformTask(id string) (*model.TransformTask, error) {
	task, err := s.MemoryStore.GetTransformTask(id)
	if err != nil || !s.armed {
		return task, err
	}
	copy := *task
	s.mu.Lock()
	s.waiting++
	if s.waiting == s.total {
		close(s.release)
	}
	s.mu.Unlock()
	<-s.release
	return &copy, nil
}

func TestTaskTransitionSingleWinner(t *testing.T) {
	st := &transitionBarrierStore{MemoryStore: store.NewMemoryStore(), total: 24, release: make(chan struct{})}
	s := New(st, logger.NewLevel(logger.LevelError), &config.Config{MaxPageSize: 100})
	img, err := s.CreateImage(model.Image{Name: "batch", Format: "png"})
	if err != nil {
		panic(err)
	}
	st.armed = true
	task, err := s.CreateTransformTask(model.TransformTask{ImageID: img.ID, Operation: model.OpResize})
	if err != nil {
		panic(err)
	}
	start := make(chan struct{})
	var wg sync.WaitGroup
	var mu sync.Mutex
	successes := 0
	for i := 0; i < 24; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if _, e := s.TransitionTask(task.ID, model.TaskRunning, ""); e == nil {
				mu.Lock()
				successes++
				mu.Unlock()
			}
		}()
	}
	close(start)
	wg.Wait()
	st.armed = false
	got, err := s.GetTransformTask(task.ID)
	if err != nil {
		panic(err)
	}
	if successes != 1 || got.Status != model.TaskRunning {
		t.Fatalf("transition result: successes=%d task=%+v", successes, got)
	}
}
