package service

import (
	"errors"
	"imageprocessing/internal/config"
	"imageprocessing/internal/model"
	"imageprocessing/internal/store"
	"imageprocessing/pkg/logger"
	"testing"
)

type failingAuditStore struct{ *store.MemoryStore }

func (f *failingAuditStore) CreateProcessRecord(*model.ProcessRecord) error {
	return errors.New("audit unavailable")
}
func (f *failingAuditStore) DeleteImageWithRecord(string, *model.ProcessRecord) error {
	return errors.New("audit unavailable")
}

func TestDeleteImageReportsAuditFailure(t *testing.T) {
	st := &failingAuditStore{MemoryStore: store.NewMemoryStore()}
	s := New(st, logger.NewLevel(logger.LevelError), &config.Config{MaxPageSize: 100})
	img, _ := s.CreateImage(model.Image{Name: "to-delete", Format: "png"})
	if err := s.DeleteImage(img.ID); err == nil {
		t.Fatalf("audit failure must be returned")
	}
}
