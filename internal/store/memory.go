package store

import (
	"sync"

	"imageprocessing/internal/model"
)

type MemoryStore struct {
	mu             sync.RWMutex
	images         map[string]*model.Image
	transformTasks map[string]*model.TransformTask
	presets        map[string]*model.Preset
	watermarks     map[string]*model.Watermark
	processRecords map[string]*model.ProcessRecord
	tags           map[string]*model.Tag
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		images:         make(map[string]*model.Image),
		transformTasks: make(map[string]*model.TransformTask),
		presets:        make(map[string]*model.Preset),
		watermarks:     make(map[string]*model.Watermark),
		processRecords: make(map[string]*model.ProcessRecord),
		tags:           make(map[string]*model.Tag),
	}
}

var _ Store = (*MemoryStore)(nil)
