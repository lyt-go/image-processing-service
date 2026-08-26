package handler

import (
	"net/http"

	"imageprocessing/internal/model"
	"imageprocessing/pkg/httpx"
)

func (s *Server) registerProcessRecordRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/records", s.createRecord)
	mux.HandleFunc("GET /api/records", s.listRecords)
	mux.HandleFunc("GET /api/records/{id}", s.getRecord)
	mux.HandleFunc("DELETE /api/records/{id}", s.deleteRecord)
}

type recordRequest struct {
	TaskID  string `json:"task_id"`
	ImageID string `json:"image_id"`
	Action  string `json:"action"`
	Result  string `json:"result"`
}

func (s *Server) createRecord(w http.ResponseWriter, r *http.Request) {
	var req recordRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	rec, err := s.svc.CreateProcessRecord(model.ProcessRecord{
		TaskID: req.TaskID, ImageID: req.ImageID, Action: req.Action, Result: req.Result,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, rec)
}

func (s *Server) listRecords(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.RecordFilter{
		ImageID: r.URL.Query().Get("image_id"),
		Action:  r.URL.Query().Get("action"),
		TaskID:  r.URL.Query().Get("task_id"),
	}
	items, total, err := s.svc.ListProcessRecords(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getRecord(w http.ResponseWriter, r *http.Request) {
	rec, err := s.svc.GetProcessRecord(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, rec)
}

func (s *Server) deleteRecord(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteProcessRecord(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
