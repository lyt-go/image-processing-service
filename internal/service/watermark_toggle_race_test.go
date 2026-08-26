package service

import (
	"imageprocessing/internal/config"
	"imageprocessing/internal/model"
	"imageprocessing/internal/store"
	"imageprocessing/pkg/logger"
	"sync"
	"testing"
)

func TestToggleParityAcrossWorkers(t *testing.T) {
	s := New(store.NewMemoryStore(), logger.NewLevel(logger.LevelError), &config.Config{MaxPageSize: 100})
	w, err := s.CreateWatermark(model.Watermark{Name: "brand", Text: "X", Position: model.PositionCenter, Enabled: true})
	if err != nil {
		panic(err)
	}
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if _, e := s.ToggleWatermark(w.ID); e != nil {
				panic(e)
			}
		}()
	}
	close(start)
	wg.Wait()
	got, err := s.GetWatermark(w.ID)
	if err != nil {
		panic(err)
	}
	if got.Enabled != true {
		t.Fatalf("even toggles must preserve enabled state: %+v", got)
	}
}
