package handler

import (
	"net/http"

	"imageprocessing/internal/model"
	"imageprocessing/pkg/httpx"
)

func (s *Server) registerImageRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/images", s.createImage)
	mux.HandleFunc("GET /api/images", s.listImages)
	mux.HandleFunc("GET /api/images/{id}", s.getImage)
	mux.HandleFunc("PUT /api/images/{id}", s.updateImage)
	mux.HandleFunc("POST /api/images/{id}/archive", s.archiveImage)
	mux.HandleFunc("DELETE /api/images/{id}", s.deleteImage)
}

type createImageRequest struct {
	Name      string `json:"name"`
	Format    string `json:"format"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	SizeBytes int64  `json:"size_bytes"`
}

func (s *Server) createImage(w http.ResponseWriter, r *http.Request) {
	var req createImageRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	img, err := s.svc.CreateImage(model.Image{
		Name: req.Name, Format: req.Format, Width: req.Width, Height: req.Height, SizeBytes: req.SizeBytes,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, img)
}

func (s *Server) listImages(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ImageFilter{
		Format:  r.URL.Query().Get("format"),
		Status:  r.URL.Query().Get("status"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListImages(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getImage(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	img, err := s.svc.GetImage(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, img)
}

func (s *Server) updateImage(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req createImageRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	img, err := s.svc.UpdateImage(id, model.Image{
		Name: req.Name, Format: req.Format, Width: req.Width, Height: req.Height, SizeBytes: req.SizeBytes,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, img)
}

func (s *Server) archiveImage(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	img, err := s.svc.ArchiveImage(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, img)
}

func (s *Server) deleteImage(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteImage(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
