// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"imageprocessing/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	// image 图片
	CreateImage(i *model.Image) error
	GetImage(id string) (*model.Image, error)
	ListImages() []*model.Image
	UpdateImage(i *model.Image) error
	DeleteImage(id string) error

	// transform_task 处理任务
	CreateTransformTask(t *model.TransformTask) error
	GetTransformTask(id string) (*model.TransformTask, error)
	ListTransformTasks() []*model.TransformTask
	UpdateTransformTask(t *model.TransformTask) error
	// TransitionTransformTask 原子地推进任务状态（compare-and-set）。
	// 在同一临界区内完成读当前状态 -> 校验流转合法性 -> 写回，确保并发推进时
	// 同一次状态变化只生效一次。
	// 任务不存在返回 ErrNotFound；当前状态已是 to 或当前状态 -> to 非法
	// 返回 ErrConflict；否则更新并返回更新后的任务快照。
	TransitionTransformTask(id, to, errMsg string) (*model.TransformTask, error)
	DeleteTransformTask(id string) error

	// preset 处理预设
	CreatePreset(p *model.Preset) error
	GetPreset(id string) (*model.Preset, error)
	ListPresets() []*model.Preset
	UpdatePreset(p *model.Preset) error
	DeletePreset(id string) error

	// watermark 水印模板
	CreateWatermark(w *model.Watermark) error
	GetWatermark(id string) (*model.Watermark, error)
	ListWatermarks() []*model.Watermark
	UpdateWatermark(w *model.Watermark) error
	DeleteWatermark(id string) error

	// process_record 处理记录
	CreateProcessRecord(r *model.ProcessRecord) error
	GetProcessRecord(id string) (*model.ProcessRecord, error)
	ListProcessRecords() []*model.ProcessRecord
	DeleteProcessRecord(id string) error

	// tag 图片标签
	CreateTag(t *model.Tag) error
	GetTag(id string) (*model.Tag, error)
	GetTagByName(name string) (*model.Tag, error)
	ListTags() []*model.Tag
	UpdateTag(t *model.Tag) error
	DeleteTag(id string) error
}
