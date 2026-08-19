package handler

import (
	"net/http"

	"contracts/internal/model"
	"contracts/pkg/httpx"
)

// registerAttachmentRoutes 注册附件路由。
func (s *Server) registerAttachmentRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/attachments", s.createAttachment)
	mux.HandleFunc("GET /api/attachments", s.listAttachments)
	mux.HandleFunc("GET /api/attachments/{id}", s.getAttachment)
	mux.HandleFunc("PUT /api/attachments/{id}", s.updateAttachment)
	mux.HandleFunc("DELETE /api/attachments/{id}", s.deleteAttachment)

}

type createAttachmentRequest struct {
	ContractID string `json:"contract_id"`
	Name       string `json:"name"`
	FileType   string `json:"file_type"`
	Size       int64  `json:"size"`
	URL        string `json:"url"`
}

func (s *Server) createAttachment(w http.ResponseWriter, r *http.Request) {
	var req createAttachmentRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreateAttachment(model.Attachment{
		ContractID: req.ContractID,
		Name:       req.Name,
		FileType:   req.FileType,
		Size:       req.Size,
		URL:        req.URL,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listAttachments(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.AttachmentFilter{
		ContractID: r.URL.Query().Get("contract_id"),
	}
	items, total, err := s.svc.ListAttachments(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getAttachment(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetAttachment(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updateAttachmentRequest struct {
	ContractID string `json:"contract_id"`
	Name       string `json:"name"`
	FileType   string `json:"file_type"`
	Size       int64  `json:"size"`
	URL        string `json:"url"`
}

func (s *Server) updateAttachment(w http.ResponseWriter, r *http.Request) {
	var req updateAttachmentRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdateAttachment(r.PathValue("id"), model.Attachment{
		ContractID: req.ContractID,
		Name:       req.Name,
		FileType:   req.FileType,
		Size:       req.Size,
		URL:        req.URL,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteAttachment(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteAttachment(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
