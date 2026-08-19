package handler

import (
	"net/http"

	"contracts/internal/model"
	"contracts/pkg/httpx"
)

// registerMilestoneRoutes 注册履约节点路由。
func (s *Server) registerMilestoneRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/milestones", s.createMilestone)
	mux.HandleFunc("GET /api/milestones", s.listMilestones)
	mux.HandleFunc("GET /api/milestones/{id}", s.getMilestone)
	mux.HandleFunc("PUT /api/milestones/{id}", s.updateMilestone)
	mux.HandleFunc("DELETE /api/milestones/{id}", s.deleteMilestone)

}

type createMilestoneRequest struct {
	ContractID string `json:"contract_id"`
	Title      string `json:"title"`
	DueDate    string `json:"due_date"`
	Amount     int64  `json:"amount"`
	Status     string `json:"status"`
}

func (s *Server) createMilestone(w http.ResponseWriter, r *http.Request) {
	var req createMilestoneRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreateMilestone(model.Milestone{
		ContractID: req.ContractID,
		Title:      req.Title,
		DueDate:    req.DueDate,
		Amount:     req.Amount,
		Status:     req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listMilestones(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.MilestoneFilter{
		ContractID: r.URL.Query().Get("contract_id"),
		Status:     r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListMilestones(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getMilestone(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetMilestone(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updateMilestoneRequest struct {
	ContractID string `json:"contract_id"`
	Title      string `json:"title"`
	DueDate    string `json:"due_date"`
	Amount     int64  `json:"amount"`
	Status     string `json:"status"`
}

func (s *Server) updateMilestone(w http.ResponseWriter, r *http.Request) {
	var req updateMilestoneRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdateMilestone(r.PathValue("id"), model.Milestone{
		ContractID: req.ContractID,
		Title:      req.Title,
		DueDate:    req.DueDate,
		Amount:     req.Amount,
		Status:     req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteMilestone(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteMilestone(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
