package familymembers

import "testing"

// ── Mock store ────────────────────────────────────────────────────────────

type mockStore struct {
	members map[uint]*FamilyMember
	nextID  uint
}

func newMockStore() *mockStore {
	return &mockStore{members: make(map[uint]*FamilyMember), nextID: 1}
}

func (m *mockStore) Create(mem *FamilyMember) error {
	mem.ID = m.nextID
	m.nextID++
	cp := *mem
	m.members[mem.ID] = &cp
	return nil
}

func (m *mockStore) FindByPatientID(patientID uint) ([]FamilyMember, error) {
	out := []FamilyMember{}
	for _, mem := range m.members {
		if mem.PatientID == patientID {
			out = append(out, *mem)
		}
	}
	return out, nil
}

func (m *mockStore) FindByIDAndPatient(id, patientID uint) (*FamilyMember, error) {
	if mem, ok := m.members[id]; ok && mem.PatientID == patientID {
		cp := *mem
		return &cp, nil
	}
	return nil, ErrNotFound
}

func (m *mockStore) Delete(id, patientID uint) error {
	if mem, ok := m.members[id]; ok && mem.PatientID == patientID {
		delete(m.members, id)
		return nil
	}
	return ErrNotFound
}

// ── Helpers ───────────────────────────────────────────────────────────────

func strPtr(s string) *string { return &s }

// ── Tests ─────────────────────────────────────────────────────────────────

func TestList_Empty(t *testing.T) {
	svc := NewService(newMockStore())

	members, err := svc.List(1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if members == nil {
		t.Error("expected non-nil slice, got nil")
	}
	if len(members) != 0 {
		t.Errorf("expected empty list, got %d items", len(members))
	}
}

func TestList_ReturnsOnlyOwnPatient(t *testing.T) {
	svc := NewService(newMockStore())

	svc.Create(1, CreateReq{FullName: "Amina", Relation: "spouse"})
	svc.Create(1, CreateReq{FullName: "Younes", Relation: "child"})
	svc.Create(2, CreateReq{FullName: "Khaled", Relation: "parent"}) // different patient

	members, err := svc.List(1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(members) != 2 {
		t.Fatalf("expected 2 members for patient 1, got %d", len(members))
	}
	for _, m := range members {
		if m.PatientID != 1 {
			t.Errorf("member %d belongs to wrong patient %d", m.ID, m.PatientID)
		}
	}
}

func TestCreate_MinimalFields(t *testing.T) {
	svc := NewService(newMockStore())

	mem, err := svc.Create(10, CreateReq{FullName: "Salah", Relation: "sibling"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mem.ID == 0 {
		t.Error("expected non-zero ID after create")
	}
	if mem.FullName != "Salah" {
		t.Errorf("expected full_name=Salah, got %s", mem.FullName)
	}
	if mem.Relation != "sibling" {
		t.Errorf("expected relation=sibling, got %s", mem.Relation)
	}
	if mem.PatientID != 10 {
		t.Errorf("expected patient_id=10, got %d", mem.PatientID)
	}
	if mem.Gender != nil || mem.Notes != nil || mem.DateOfBirth != nil {
		t.Error("optional fields should be nil when not provided")
	}
}

func TestCreate_AllOptionalFields(t *testing.T) {
	svc := NewService(newMockStore())

	mem, err := svc.Create(10, CreateReq{
		FullName:    "Nour",
		Relation:    "child",
		DateOfBirth: strPtr("2015-03-10"),
		Gender:      strPtr("female"),
		Notes:       strPtr("nut allergy"),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mem.DateOfBirth == nil || *mem.DateOfBirth != "2015-03-10" {
		t.Errorf("expected date_of_birth=2015-03-10, got %v", mem.DateOfBirth)
	}
	if mem.Gender == nil || *mem.Gender != "female" {
		t.Errorf("expected gender=female, got %v", mem.Gender)
	}
	if mem.Notes == nil || *mem.Notes != "nut allergy" {
		t.Errorf("expected notes set, got %v", mem.Notes)
	}
}

func TestCreate_IDsAreUnique(t *testing.T) {
	svc := NewService(newMockStore())

	m1, _ := svc.Create(10, CreateReq{FullName: "A", Relation: "parent"})
	m2, _ := svc.Create(10, CreateReq{FullName: "B", Relation: "child"})

	if m1.ID == m2.ID {
		t.Errorf("expected unique IDs, both got %d", m1.ID)
	}
}

func TestDelete_Success(t *testing.T) {
	svc := NewService(newMockStore())

	mem, _ := svc.Create(10, CreateReq{FullName: "Tarek", Relation: "parent"})

	if err := svc.Delete(mem.ID, 10); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	members, _ := svc.List(10)
	if len(members) != 0 {
		t.Errorf("expected empty list after delete, got %d", len(members))
	}
}

func TestDelete_NotFound(t *testing.T) {
	svc := NewService(newMockStore())

	err := svc.Delete(999, 10)
	if err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestDelete_WrongPatient(t *testing.T) {
	svc := NewService(newMockStore())

	mem, _ := svc.Create(10, CreateReq{FullName: "Tarek", Relation: "parent"})

	// patient 99 tries to delete patient 10's member
	err := svc.Delete(mem.ID, 99)
	if err != ErrNotFound {
		t.Fatalf("expected ErrNotFound for wrong patient, got %v", err)
	}

	// original member should still exist
	members, _ := svc.List(10)
	if len(members) != 1 {
		t.Error("member should not be deleted when wrong patient tries to delete it")
	}
}

func TestDelete_DoesNotAffectOtherMembers(t *testing.T) {
	svc := NewService(newMockStore())

	m1, _ := svc.Create(10, CreateReq{FullName: "A", Relation: "parent"})
	m2, _ := svc.Create(10, CreateReq{FullName: "B", Relation: "child"})

	svc.Delete(m1.ID, 10)

	members, _ := svc.List(10)
	if len(members) != 1 {
		t.Fatalf("expected 1 remaining member, got %d", len(members))
	}
	if members[0].ID != m2.ID {
		t.Errorf("expected remaining member to be m2 (id=%d), got id=%d", m2.ID, members[0].ID)
	}
}

func TestList_MultipleCreates_AllReturned(t *testing.T) {
	svc := NewService(newMockStore())

	for i := 0; i < 5; i++ {
		svc.Create(1, CreateReq{FullName: "Member", Relation: "sibling"})
	}

	members, err := svc.List(1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(members) != 5 {
		t.Errorf("expected 5 members, got %d", len(members))
	}
}
