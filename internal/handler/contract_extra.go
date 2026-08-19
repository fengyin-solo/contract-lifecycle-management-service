package handler

import (
	"net/http"

	"contracts/pkg/httpx"
)

func (s *Server) registerContractExtraRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/contracts/{id}/submit", s.submitContract)
	mux.HandleFunc("POST /api/contracts/{id}/review", s.reviewContract)
	mux.HandleFunc("POST /api/contracts/{id}/terminate", s.terminateContract)
	mux.HandleFunc("GET /api/contracts/{id}/progress", s.contractProgress)
}

type reviewContractRequest struct {
	Approver string `json:"approver"`
	Comment  string `json:"comment"`
	Approve  bool   `json:"approve"`
}

func (s *Server) submitContract(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.SubmitContract(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) reviewContract(w http.ResponseWriter, r *http.Request) {
	var req reviewContractRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.ReviewContract(r.PathValue("id"), req.Approver, req.Comment, req.Approve)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) terminateContract(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.TerminateContract(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) contractProgress(w http.ResponseWriter, r *http.Request) {
	p, err := s.svc.MilestoneProgress(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}
