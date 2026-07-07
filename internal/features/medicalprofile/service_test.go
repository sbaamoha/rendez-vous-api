package medicalprofile

import (
	"testing"

	"gorm.io/gorm"
)

// ── Mock store ────────────────────────────────────────────────────────────

type mockStore struct {
	profiles map[uint]*MedicalProfile
}

func newMockStore() *mockStore {
	return &mockStore{profiles: make(map[uint]*MedicalProfile)}
}

func (m *mockStore) Upsert(p *MedicalProfile) error {
	cp := *p
	m.profiles[p.PatientID] = &cp
	return nil
}

func (m *mockStore) FindByPatientID(patientID uint) (*MedicalProfile, error) {
	if p, ok := m.profiles[patientID]; ok {
		cp := *p
		return &cp, nil
	}
	return nil, gorm.ErrRecordNotFound
}

// ── Helpers ───────────────────────────────────────────────────────────────

func strPtr(s string) *string { return &s }

// ── Tests ─────────────────────────────────────────────────────────────────

func TestGet_NewPatient_ReturnsEmptyProfile(t *testing.T) {
	svc := NewService(newMockStore())

	profile, err := svc.Get(42)
	if err != nil {
		t.Fatalf("expected no error for new patient, got %v", err)
	}
	if profile == nil {
		t.Fatal("expected non-nil profile")
	}
	if profile.PatientID != 42 {
		t.Errorf("expected patient_id=42, got %d", profile.PatientID)
	}
	if profile.BloodType != nil {
		t.Error("expected nil blood_type for new patient")
	}
}

func TestGet_ExistingProfile(t *testing.T) {
	store := newMockStore()
	svc := NewService(store)

	svc.Update(5, UpdateReq{
		BloodType: strPtr("A+"),
		Allergies: strPtr("pollen"),
	})

	profile, err := svc.Get(5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if profile.BloodType == nil || *profile.BloodType != "A+" {
		t.Errorf("expected blood_type=A+, got %v", profile.BloodType)
	}
	if profile.Allergies == nil || *profile.Allergies != "pollen" {
		t.Errorf("expected allergies=pollen, got %v", profile.Allergies)
	}
}

func TestUpdate_SetsAllFields(t *testing.T) {
	svc := NewService(newMockStore())

	profile, err := svc.Update(7, UpdateReq{
		BloodType:             strPtr("O-"),
		Allergies:             strPtr("penicillin"),
		ChronicConditions:     strPtr("diabetes"),
		CurrentMedications:    strPtr("metformin"),
		EmergencyContactName:  strPtr("Fatima"),
		EmergencyContactPhone: strPtr("+213555000111"),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if profile.PatientID != 7 {
		t.Errorf("expected patient_id=7, got %d", profile.PatientID)
	}
	if profile.BloodType == nil || *profile.BloodType != "O-" {
		t.Errorf("expected blood_type=O-, got %v", profile.BloodType)
	}
	if profile.ChronicConditions == nil || *profile.ChronicConditions != "diabetes" {
		t.Errorf("expected chronic_conditions=diabetes, got %v", profile.ChronicConditions)
	}
	if profile.EmergencyContactName == nil || *profile.EmergencyContactName != "Fatima" {
		t.Errorf("expected emergency_contact_name=Fatima, got %v", profile.EmergencyContactName)
	}
}

func TestUpdate_NilFieldsAreAllowed(t *testing.T) {
	svc := NewService(newMockStore())

	// Only blood type provided; all others nil.
	profile, err := svc.Update(8, UpdateReq{BloodType: strPtr("B+")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if profile.Allergies != nil {
		t.Error("expected nil allergies when not provided")
	}
	if profile.ChronicConditions != nil {
		t.Error("expected nil chronic_conditions when not provided")
	}
}

func TestUpdate_Idempotent(t *testing.T) {
	svc := NewService(newMockStore())

	svc.Update(9, UpdateReq{BloodType: strPtr("AB+")})
	profile, err := svc.Update(9, UpdateReq{BloodType: strPtr("AB-")})
	if err != nil {
		t.Fatalf("unexpected error on second upsert: %v", err)
	}
	if profile.BloodType == nil || *profile.BloodType != "AB-" {
		t.Errorf("expected updated blood_type=AB-, got %v", profile.BloodType)
	}
}

func TestGet_IsolatedByPatient(t *testing.T) {
	svc := NewService(newMockStore())

	svc.Update(1, UpdateReq{BloodType: strPtr("A+")})
	svc.Update(2, UpdateReq{BloodType: strPtr("B+")})

	p1, _ := svc.Get(1)
	p2, _ := svc.Get(2)

	if p1.BloodType == nil || *p1.BloodType != "A+" {
		t.Errorf("patient 1 blood_type wrong: %v", p1.BloodType)
	}
	if p2.BloodType == nil || *p2.BloodType != "B+" {
		t.Errorf("patient 2 blood_type wrong: %v", p2.BloodType)
	}
}
