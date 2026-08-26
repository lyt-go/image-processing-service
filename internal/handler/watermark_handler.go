package handler

import (
	"net/http"

	"imageprocessing/internal/model"
	"imageprocessing/pkg/httpx"
)

func (s *Server) registerWatermarkRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/watermarks", s.createWatermark)
	mux.HandleFunc("GET /api/watermarks", s.listWatermarks)
	mux.HandleFunc("GET /api/watermarks/{id}", s.getWatermark)
	mux.HandleFunc("PUT /api/watermarks/{id}", s.updateWatermark)
	mux.HandleFunc("POST /api/watermarks/{id}/toggle", s.toggleWatermark)
	mux.HandleFunc("DELETE /api/watermarks/{id}", s.deleteWatermark)
}

type watermarkRequest struct {
	Name     string  `json:"name"`
	Text     string  `json:"text"`
	Position string  `json:"position"`
	Opacity  float64 `json:"opacity"`
	Enabled  bool    `json:"enabled"`
}

func (s *Server) createWatermark(w http.ResponseWriter, r *http.Request) {
	var req watermarkRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	wm, err := s.svc.CreateWatermark(model.Watermark{
		Name: req.Name, Text: req.Text, Position: req.Position, Opacity: req.Opacity, Enabled: req.Enabled,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, wm)
}

func (s *Server) listWatermarks(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.WatermarkFilter{Position: r.URL.Query().Get("position")}
	if v := r.URL.Query().Get("enabled"); v != "" {
		b := v == "true" || v == "1"
		filter.Enabled = &b
	}
	items, total, err := s.svc.ListWatermarks(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getWatermark(w http.ResponseWriter, r *http.Request) {
	wm, err := s.svc.GetWatermark(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, wm)
}

func (s *Server) updateWatermark(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req watermarkRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	wm, err := s.svc.UpdateWatermark(id, model.Watermark{
		Name: req.Name, Text: req.Text, Position: req.Position, Opacity: req.Opacity, Enabled: req.Enabled,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, wm)
}

func (s *Server) toggleWatermark(w http.ResponseWriter, r *http.Request) {
	wm, err := s.svc.ToggleWatermark(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, wm)
}

func (s *Server) deleteWatermark(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteWatermark(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
