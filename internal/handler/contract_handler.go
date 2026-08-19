package handler

import (
	"net/http"

	"contracts/internal/model"
	"contracts/pkg/httpx"
)

// registerContractRoutes 注册合同路由。
func (s *Server) registerContractRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/contracts", s.createContract)
	mux.HandleFunc("GET /api/contracts", s.listContracts)
	mux.HandleFunc("GET /api/contracts/{id}", s.getContract)
	mux.HandleFunc("PUT /api/contracts/{id}", s.updateContract)
	mux.HandleFunc("DELETE /api/contracts/{id}", s.deleteContract)

}

type createContractRequest struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	PartyAID  string `json:"party_a_id"`
	PartyBID  string `json:"party_b_id"`
	Amount    int64  `json:"amount"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	Status    string `json:"status"`
}

func (s *Server) createContract(w http.ResponseWriter, r *http.Request) {
	var req createContractRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreateContract(model.Contract{
		Code:      req.Code,
		Name:      req.Name,
		PartyAID:  req.PartyAID,
		PartyBID:  req.PartyBID,
		Amount:    req.Amount,
		StartDate: req.StartDate,
		EndDate:   req.EndDate,
		Status:    req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listContracts(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ContractFilter{
		Code:   r.URL.Query().Get("code"),
		Name:   r.URL.Query().Get("name"),
		Status: r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListContracts(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getContract(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetContract(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updateContractRequest struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	PartyAID  string `json:"party_a_id"`
	PartyBID  string `json:"party_b_id"`
	Amount    int64  `json:"amount"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	Status    string `json:"status"`
}

func (s *Server) updateContract(w http.ResponseWriter, r *http.Request) {
	var req updateContractRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdateContract(r.PathValue("id"), model.Contract{
		Code:      req.Code,
		Name:      req.Name,
		PartyAID:  req.PartyAID,
		PartyBID:  req.PartyBID,
		Amount:    req.Amount,
		StartDate: req.StartDate,
		EndDate:   req.EndDate,
		Status:    req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteContract(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteContract(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
