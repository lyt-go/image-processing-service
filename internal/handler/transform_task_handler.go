package handler

import (
	"net/http"

	"imageprocessing/internal/model"
	"imageprocessing/pkg/httpx"
)

func (s *Server) registerTransformTaskRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/tasks", s.createTask)
	mux.HandleFunc("GET /api/tasks", s.listTasks)
	mux.HandleFunc("GET /api/tasks/{id}", s.getTask)
	mux.HandleFunc("POST /api/tasks/{id}/transition", s.transitionTask)
	mux.HandleFunc("DELETE /api/tasks/{id}", s.deleteTask)
}

type createTaskRequest struct {
	ImageID   string `json:"image_id"`
	Operation string `json:"operation"`
	Params    string `json:"params"`
}

func (s *Server) createTask(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	t, err := s.svc.CreateTransformTask(model.TransformTask{
		ImageID: req.ImageID, Operation: req.Operation, Params: req.Params,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, t)
}

func (s *Server) listTasks(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.TaskFilter{
		ImageID:   r.URL.Query().Get("image_id"),
		Status:    r.URL.Query().Get("status"),
		Operation: r.URL.Query().Get("operation"),
	}
	items, total, err := s.svc.ListTransformTasks(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getTask(w http.ResponseWriter, r *http.Request) {
	t, err := s.svc.GetTransformTask(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, t)
}

type transitionTaskRequest struct {
	To       string `json:"to"`
	ErrorMsg string `json:"error_msg"`
}

func (s *Server) transitionTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transitionTaskRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	t, err := s.svc.TransitionTask(id, req.To, req.ErrorMsg)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, t)
}

func (s *Server) deleteTask(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteTransformTask(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
