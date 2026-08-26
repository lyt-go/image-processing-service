package service

// StatsOverview 汇总图片处理平台的统计指标。
type StatsOverview struct {
	TotalImages     int            `json:"total_images"`
	TotalTasks      int            `json:"total_tasks"`
	TasksByStatus   map[string]int `json:"tasks_by_status"`
	ImagesByFormat  map[string]int `json:"images_by_format"`
	TotalRecords    int            `json:"total_records"`
	TotalPresets    int            `json:"total_presets"`
	TotalWatermarks int            `json:"total_watermarks"`
	TotalTags       int            `json:"total_tags"`
}

// Stats 计算全局统计指标。
func (s *Service) Stats() *StatsOverview {
	images := s.store.ListImages()
	tasks := s.store.ListTransformTasks()
	records := s.store.ListProcessRecords()
	presets := s.store.ListPresets()
	watermarks := s.store.ListWatermarks()
	tags := s.store.ListTags()

	ov := &StatsOverview{
		TotalImages:     len(images),
		TotalTasks:      len(tasks),
		TasksByStatus:   make(map[string]int),
		ImagesByFormat:  make(map[string]int),
		TotalRecords:    len(records),
		TotalPresets:    len(presets),
		TotalWatermarks: len(watermarks),
		TotalTags:       len(tags),
	}
	for _, t := range tasks {
		ov.TasksByStatus[t.Status]++
	}
	for _, i := range images {
		ov.ImagesByFormat[i.Format]++
	}
	return ov
}

// TaskStatusCount 按状态统计任务数量，供测试断言使用。
func (s *Service) TaskStatusCount(status string) int {
	n := 0
	for _, t := range s.store.ListTransformTasks() {
		if t.Status == status {
			n++
		}
	}
	return n
}
