package service

import (
	"testing"

	"contracts/internal/config"
	"contracts/internal/model"
	"contracts/internal/store"
	"contracts/pkg/logger"
)

func newTestService() *Service {
	cfg := &config.Config{MaxPageSize: 100}
	log := logger.NewLevel(logger.LevelError)
	return New(store.NewMemoryStore(), log, cfg)
}

func TestService_Party(t *testing.T) {
	s := newTestService()
	created, err := s.CreateParty(model.Party{Name: "test", Type: "individual", CreditCode: "test", Contact: "test", Phone: "test",})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expect id")
	}
	if _, err := s.GetParty(created.ID); err != nil {
		t.Fatalf("get: %v", err)
	}
	items, total, err := s.ListPartys(model.PartyFilter{}, 1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("list: items=%d total=%d err=%v", len(items), total, err)
	}
	updated, err := s.UpdateParty(created.ID, model.Party{Name: "test", Type: "individual", CreditCode: "test", Contact: "test", Phone: "test",})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	_ = updated
	if err := s.DeleteParty(created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetParty(created.ID); err != store.ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
func TestService_Contract(t *testing.T) {
	s := newTestService()
	created, err := s.CreateContract(model.Contract{Code: "test", Name: "test", PartyAID: "test", PartyBID: "test", Amount: 1000, StartDate: "test", EndDate: "test", Status: "draft",})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expect id")
	}
	if _, err := s.GetContract(created.ID); err != nil {
		t.Fatalf("get: %v", err)
	}
	items, total, err := s.ListContracts(model.ContractFilter{}, 1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("list: items=%d total=%d err=%v", len(items), total, err)
	}
	updated, err := s.UpdateContract(created.ID, model.Contract{Code: "test", Name: "test", PartyAID: "test", PartyBID: "test", Amount: 1000, StartDate: "test", EndDate: "test", Status: "draft",})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	_ = updated
	if err := s.DeleteContract(created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetContract(created.ID); err != store.ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
func TestService_Contract_Transition(t *testing.T) {
	s := newTestService()
	created, err := s.CreateContract(model.Contract{Code: "test", Name: "test", PartyAID: "test", PartyBID: "test", Amount: 1000, StartDate: "test", EndDate: "test", Status: "draft",})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := s.TransitionContract(created.ID, "pending"); err != nil {
		t.Fatalf("valid transition: %v", err)
	}
	got, _ := s.GetContract(created.ID)
	if got.Status != "pending" {
		t.Fatalf("want pending, got %s", got.Status)
	}
	if _, err := s.TransitionContract(created.ID, "invalid"); err == nil {
		t.Fatal("expect invalid transition error")
	}
}
func TestService_Attachment(t *testing.T) {
	s := newTestService()
	created, err := s.CreateAttachment(model.Attachment{ContractID: "test", Name: "test", FileType: "pdf", Size: 1000, URL: "test",})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expect id")
	}
	if _, err := s.GetAttachment(created.ID); err != nil {
		t.Fatalf("get: %v", err)
	}
	items, total, err := s.ListAttachments(model.AttachmentFilter{}, 1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("list: items=%d total=%d err=%v", len(items), total, err)
	}
	updated, err := s.UpdateAttachment(created.ID, model.Attachment{ContractID: "test", Name: "test", FileType: "pdf", Size: 1000, URL: "test",})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	_ = updated
	if err := s.DeleteAttachment(created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetAttachment(created.ID); err != store.ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
func TestService_Approval(t *testing.T) {
	s := newTestService()
	created, err := s.CreateApproval(model.Approval{ContractID: "test", Approver: "test", Comment: "test", Action: "approve",})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expect id")
	}
	if _, err := s.GetApproval(created.ID); err != nil {
		t.Fatalf("get: %v", err)
	}
	items, total, err := s.ListApprovals(model.ApprovalFilter{}, 1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("list: items=%d total=%d err=%v", len(items), total, err)
	}
	updated, err := s.UpdateApproval(created.ID, model.Approval{ContractID: "test", Approver: "test", Comment: "test", Action: "approve",})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	_ = updated
	if err := s.DeleteApproval(created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetApproval(created.ID); err != store.ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
func TestService_Milestone(t *testing.T) {
	s := newTestService()
	created, err := s.CreateMilestone(model.Milestone{ContractID: "test", Title: "test", DueDate: "test", Amount: 1000, Status: "pending",})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expect id")
	}
	if _, err := s.GetMilestone(created.ID); err != nil {
		t.Fatalf("get: %v", err)
	}
	items, total, err := s.ListMilestones(model.MilestoneFilter{}, 1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("list: items=%d total=%d err=%v", len(items), total, err)
	}
	updated, err := s.UpdateMilestone(created.ID, model.Milestone{ContractID: "test", Title: "test", DueDate: "test", Amount: 1000, Status: "pending",})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	_ = updated
	if err := s.DeleteMilestone(created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetMilestone(created.ID); err != store.ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
