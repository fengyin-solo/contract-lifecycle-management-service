package handler

import (
	"net/http"

	"contracts/internal/model"
	"contracts/pkg/httpx"
)

// registerPartyRoutes 注册签约方路由。
func (s *Server) registerPartyRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/parties", s.createParty)
	mux.HandleFunc("GET /api/parties", s.listPartys)
	mux.HandleFunc("GET /api/parties/{id}", s.getParty)
	mux.HandleFunc("PUT /api/parties/{id}", s.updateParty)
	mux.HandleFunc("DELETE /api/parties/{id}", s.deleteParty)

}

type createPartyRequest struct {
	Name       string `json:"name"`
	Type       string `json:"type"`
	CreditCode string `json:"credit_code"`
	Contact    string `json:"contact"`
	Phone      string `json:"phone"`
}

func (s *Server) createParty(w http.ResponseWriter, r *http.Request) {
	var req createPartyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreateParty(model.Party{
		Name:       req.Name,
		Type:       req.Type,
		CreditCode: req.CreditCode,
		Contact:    req.Contact,
		Phone:      req.Phone,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listPartys(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.PartyFilter{
		Name: r.URL.Query().Get("name"),
		Type: r.URL.Query().Get("type"),
	}
	items, total, err := s.svc.ListPartys(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getParty(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetParty(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updatePartyRequest struct {
	Name       string `json:"name"`
	Type       string `json:"type"`
	CreditCode string `json:"credit_code"`
	Contact    string `json:"contact"`
	Phone      string `json:"phone"`
}

func (s *Server) updateParty(w http.ResponseWriter, r *http.Request) {
	var req updatePartyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdateParty(r.PathValue("id"), model.Party{
		Name:       req.Name,
		Type:       req.Type,
		CreditCode: req.CreditCode,
		Contact:    req.Contact,
		Phone:      req.Phone,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteParty(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteParty(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
