package service

import (
	"testing"

	"contracts/internal/model"
)

func TestService_Contract_Flow(t *testing.T) {
	s := newTestService()
	c, err := s.CreateContract(model.Contract{Code: "C001", Name: "采购合同", PartyAID: "A", PartyBID: "B", Amount: 100000, StartDate: "2026-01-01", EndDate: "2026-12-31"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := s.ReviewContract(c.ID, "boss", "", true); err == nil {
		t.Fatal("expect review fail on draft")
	}
	if _, err := s.SubmitContract(c.ID); err != nil {
		t.Fatalf("submit: %v", err)
	}
	if _, err := s.ReviewContract(c.ID, "boss", "同意", true); err != nil {
		t.Fatalf("review approve: %v", err)
	}
	got, _ := s.GetContract(c.ID)
	if got.Status != "active" {
		t.Fatalf("want active, got %s", got.Status)
	}
	if _, err := s.TerminateContract(c.ID); err != nil {
		t.Fatalf("terminate: %v", err)
	}
}

func TestService_MilestoneProgress(t *testing.T) {
	s := newTestService()
	c, err := s.CreateContract(model.Contract{Code: "C002", Name: "框架协议", PartyAID: "A", PartyBID: "B", Amount: 100, StartDate: "2026-01-01", EndDate: "2026-12-31"})
	if err != nil {
		t.Fatalf("create contract: %v", err)
	}
	if _, err := s.CreateMilestone(model.Milestone{ContractID: c.ID, Title: "M1", DueDate: "2026-03-31", Amount: 60, Status: "done"}); err != nil {
		t.Fatalf("create milestone 1: %v", err)
	}
	if _, err := s.CreateMilestone(model.Milestone{ContractID: c.ID, Title: "M2", DueDate: "2026-06-30", Amount: 40, Status: "pending"}); err != nil {
		t.Fatalf("create milestone 2: %v", err)
	}
	p, err := s.MilestoneProgress(c.ID)
	if err != nil {
		t.Fatalf("progress: %v", err)
	}
	if p.Total != 2 || p.Done != 1 || p.DoneAmount != 60 || p.Percent != 50 {
		t.Fatalf("unexpected progress: %+v", p)
	}
}
