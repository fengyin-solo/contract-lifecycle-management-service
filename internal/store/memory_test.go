package store

import (
	"testing"

	"contracts/internal/model"
)

func TestMemoryStore_Party(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Party{ID: "id1", Name: "test", Type: "individual", CreditCode: "test", Contact: "test", Phone: "test",}

	t.Run("CreateAndGet", func(t *testing.T) {
		if err := s.CreateParty(e); err != nil {
			t.Fatalf("create: %v", err)
		}
		got, err := s.GetParty("id1")
		if err != nil || got.ID != "id1" {
			t.Fatalf("get: got=%v err=%v", got, err)
		}
	})
	t.Run("GetMissing", func(t *testing.T) {
		if _, err := s.GetParty("nope"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("List", func(t *testing.T) {
		if n := len(s.ListPartys()); n != 1 {
			t.Fatalf("want 1, got %d", n)
		}
	})
	t.Run("Update", func(t *testing.T) {
		got, _ := s.GetParty("id1")
		got.UpdatedAt = got.UpdatedAt.Add(1)
		if err := s.UpdateParty(got); err != nil {
			t.Fatalf("update: %v", err)
		}
	})
	t.Run("UpdateMissing", func(t *testing.T) {
		if err := s.UpdateParty(&model.Party{ID: "nope"}); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("Delete", func(t *testing.T) {
		if err := s.DeleteParty("id1"); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := s.GetParty("id1"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound after delete, got %v", err)
		}
	})
}
func TestMemoryStore_Party_Unique(t *testing.T) {
	s := NewMemoryStore()
	a := &model.Party{ID: "a", Name: "test", Type: "individual", CreditCode: "test", Contact: "test", Phone: "test",}
	b := &model.Party{ID: "b", Name: "test", Type: "individual", CreditCode: "test", Contact: "test", Phone: "test",}
	if err := s.CreateParty(a); err != nil {
		t.Fatalf("create a: %v", err)
	}
	if err := s.CreateParty(b); err != ErrConflict {
		t.Fatalf("want ErrConflict, got %v", err)
	}
}
func TestMemoryStore_Contract(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Contract{ID: "id1", Code: "test", Name: "test", PartyAID: "test", PartyBID: "test", Amount: 1000, StartDate: "test", EndDate: "test", Status: "draft",}

	t.Run("CreateAndGet", func(t *testing.T) {
		if err := s.CreateContract(e); err != nil {
			t.Fatalf("create: %v", err)
		}
		got, err := s.GetContract("id1")
		if err != nil || got.ID != "id1" {
			t.Fatalf("get: got=%v err=%v", got, err)
		}
	})
	t.Run("GetMissing", func(t *testing.T) {
		if _, err := s.GetContract("nope"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("List", func(t *testing.T) {
		if n := len(s.ListContracts()); n != 1 {
			t.Fatalf("want 1, got %d", n)
		}
	})
	t.Run("Update", func(t *testing.T) {
		got, _ := s.GetContract("id1")
		got.UpdatedAt = got.UpdatedAt.Add(1)
		if err := s.UpdateContract(got); err != nil {
			t.Fatalf("update: %v", err)
		}
	})
	t.Run("UpdateMissing", func(t *testing.T) {
		if err := s.UpdateContract(&model.Contract{ID: "nope"}); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("Delete", func(t *testing.T) {
		if err := s.DeleteContract("id1"); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := s.GetContract("id1"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound after delete, got %v", err)
		}
	})
}
func TestMemoryStore_Contract_Unique(t *testing.T) {
	s := NewMemoryStore()
	a := &model.Contract{ID: "a", Code: "test", Name: "test", PartyAID: "test", PartyBID: "test", Amount: 1000, StartDate: "test", EndDate: "test", Status: "draft",}
	b := &model.Contract{ID: "b", Code: "test", Name: "test", PartyAID: "test", PartyBID: "test", Amount: 1000, StartDate: "test", EndDate: "test", Status: "draft",}
	if err := s.CreateContract(a); err != nil {
		t.Fatalf("create a: %v", err)
	}
	if err := s.CreateContract(b); err != ErrConflict {
		t.Fatalf("want ErrConflict, got %v", err)
	}
}
func TestMemoryStore_Attachment(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Attachment{ID: "id1", ContractID: "test", Name: "test", FileType: "pdf", Size: 1000, URL: "test",}

	t.Run("CreateAndGet", func(t *testing.T) {
		if err := s.CreateAttachment(e); err != nil {
			t.Fatalf("create: %v", err)
		}
		got, err := s.GetAttachment("id1")
		if err != nil || got.ID != "id1" {
			t.Fatalf("get: got=%v err=%v", got, err)
		}
	})
	t.Run("GetMissing", func(t *testing.T) {
		if _, err := s.GetAttachment("nope"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("List", func(t *testing.T) {
		if n := len(s.ListAttachments()); n != 1 {
			t.Fatalf("want 1, got %d", n)
		}
	})
	t.Run("Update", func(t *testing.T) {
		got, _ := s.GetAttachment("id1")
		got.UpdatedAt = got.UpdatedAt.Add(1)
		if err := s.UpdateAttachment(got); err != nil {
			t.Fatalf("update: %v", err)
		}
	})
	t.Run("UpdateMissing", func(t *testing.T) {
		if err := s.UpdateAttachment(&model.Attachment{ID: "nope"}); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("Delete", func(t *testing.T) {
		if err := s.DeleteAttachment("id1"); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := s.GetAttachment("id1"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound after delete, got %v", err)
		}
	})
}
func TestMemoryStore_Approval(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Approval{ID: "id1", ContractID: "test", Approver: "test", Comment: "test", Action: "approve",}

	t.Run("CreateAndGet", func(t *testing.T) {
		if err := s.CreateApproval(e); err != nil {
			t.Fatalf("create: %v", err)
		}
		got, err := s.GetApproval("id1")
		if err != nil || got.ID != "id1" {
			t.Fatalf("get: got=%v err=%v", got, err)
		}
	})
	t.Run("GetMissing", func(t *testing.T) {
		if _, err := s.GetApproval("nope"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("List", func(t *testing.T) {
		if n := len(s.ListApprovals()); n != 1 {
			t.Fatalf("want 1, got %d", n)
		}
	})
	t.Run("Update", func(t *testing.T) {
		got, _ := s.GetApproval("id1")
		got.UpdatedAt = got.UpdatedAt.Add(1)
		if err := s.UpdateApproval(got); err != nil {
			t.Fatalf("update: %v", err)
		}
	})
	t.Run("UpdateMissing", func(t *testing.T) {
		if err := s.UpdateApproval(&model.Approval{ID: "nope"}); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("Delete", func(t *testing.T) {
		if err := s.DeleteApproval("id1"); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := s.GetApproval("id1"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound after delete, got %v", err)
		}
	})
}
func TestMemoryStore_Milestone(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Milestone{ID: "id1", ContractID: "test", Title: "test", DueDate: "test", Amount: 1000, Status: "pending",}

	t.Run("CreateAndGet", func(t *testing.T) {
		if err := s.CreateMilestone(e); err != nil {
			t.Fatalf("create: %v", err)
		}
		got, err := s.GetMilestone("id1")
		if err != nil || got.ID != "id1" {
			t.Fatalf("get: got=%v err=%v", got, err)
		}
	})
	t.Run("GetMissing", func(t *testing.T) {
		if _, err := s.GetMilestone("nope"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("List", func(t *testing.T) {
		if n := len(s.ListMilestones()); n != 1 {
			t.Fatalf("want 1, got %d", n)
		}
	})
	t.Run("Update", func(t *testing.T) {
		got, _ := s.GetMilestone("id1")
		got.UpdatedAt = got.UpdatedAt.Add(1)
		if err := s.UpdateMilestone(got); err != nil {
			t.Fatalf("update: %v", err)
		}
	})
	t.Run("UpdateMissing", func(t *testing.T) {
		if err := s.UpdateMilestone(&model.Milestone{ID: "nope"}); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("Delete", func(t *testing.T) {
		if err := s.DeleteMilestone("id1"); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := s.GetMilestone("id1"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound after delete, got %v", err)
		}
	})
}
