package handler

import (
	"net/http"

	"contracts/internal/model"
	"contracts/pkg/httpx"
)

// registerApprovalRoutes 注册审批路由。
func (s *Server) registerApprovalRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/approvals", s.createApproval)
	mux.HandleFunc("GET /api/approvals", s.listApprovals)
	mux.HandleFunc("GET /api/approvals/{id}", s.getApproval)
	mux.HandleFunc("PUT /api/approvals/{id}", s.updateApproval)
	mux.HandleFunc("DELETE /api/approvals/{id}", s.deleteApproval)

}

type createApprovalRequest struct {
	ContractID string `json:"contract_id"`
	Approver   string `json:"approver"`
	Comment    string `json:"comment"`
	Action     string `json:"action"`
}

func (s *Server) createApproval(w http.ResponseWriter, r *http.Request) {
	var req createApprovalRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreateApproval(model.Approval{
		ContractID: req.ContractID,
		Approver:   req.Approver,
		Comment:    req.Comment,
		Action:     req.Action,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listApprovals(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ApprovalFilter{
		ContractID: r.URL.Query().Get("contract_id"),
	}
	items, total, err := s.svc.ListApprovals(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getApproval(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetApproval(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updateApprovalRequest struct {
	ContractID string `json:"contract_id"`
	Approver   string `json:"approver"`
	Comment    string `json:"comment"`
	Action     string `json:"action"`
}

func (s *Server) updateApproval(w http.ResponseWriter, r *http.Request) {
	var req updateApprovalRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdateApproval(r.PathValue("id"), model.Approval{
		ContractID: req.ContractID,
		Approver:   req.Approver,
		Comment:    req.Comment,
		Action:     req.Action,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteApproval(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteApproval(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
