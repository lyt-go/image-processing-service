package handler

import (
	"net/http"

	"imageprocessing/internal/model"
	"imageprocessing/pkg/httpx"
)

func (s *Server) registerPresetRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/presets", s.createPreset)
	mux.HandleFunc("GET /api/presets", s.listPresets)
	mux.HandleFunc("GET /api/presets/{id}", s.getPreset)
	mux.HandleFunc("PUT /api/presets/{id}", s.updatePreset)
	mux.HandleFunc("DELETE /api/presets/{id}", s.deletePreset)
}

type presetRequest struct {
	Name        string `json:"name"`
	Operation   string `json:"operation"`
	Params      string `json:"params"`
	Description string `json:"description"`
}

func (s *Server) createPreset(w http.ResponseWriter, r *http.Request) {
	var req presetRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.CreatePreset(model.Preset{
		Name: req.Name, Operation: req.Operation, Params: req.Params, Description: req.Description,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, p)
}

func (s *Server) listPresets(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.PresetFilter{
		Operation: r.URL.Query().Get("operation"),
		Keyword:   r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListPresets(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getPreset(w http.ResponseWriter, r *http.Request) {
	p, err := s.svc.GetPreset(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) updatePreset(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req presetRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.UpdatePreset(id, model.Preset{
		Name: req.Name, Operation: req.Operation, Params: req.Params, Description: req.Description,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) deletePreset(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeletePreset(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
