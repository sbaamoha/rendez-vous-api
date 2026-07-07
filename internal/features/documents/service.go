package documents

import (
	"errors"
	"os"
)

var (
	ErrNotFound  = errors.New("document not found")
	ErrForbidden = errors.New("access denied")
)

// consentChecker verifies that a doctor has at least one consent grant from a patient.
type consentChecker interface {
	HasConsentGrant(doctorID, patientID uint) (bool, error)
}

type Service struct {
	repo Store
}

func NewService(repo Store) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListForPatient(patientID uint) ([]MedicalDocument, error) {
	return s.repo.FindByPatientID(patientID)
}

func (s *Service) Create(d *MedicalDocument) error {
	return s.repo.Create(d)
}

// Delete removes the document record and the underlying file.
func (s *Service) Delete(patientID, docID uint) error {
	doc, err := s.repo.FindByID(docID)
	if err != nil {
		return ErrNotFound
	}
	if doc.PatientID != patientID {
		return ErrForbidden
	}
	_ = os.Remove(doc.FilePath)
	return s.repo.Delete(docID)
}

// ListForDoctor returns a patient's documents after verifying consent.
func (s *Service) ListForDoctor(doctorID, patientID uint, checker consentChecker) ([]MedicalDocument, error) {
	ok, err := checker.HasConsentGrant(doctorID, patientID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrForbidden
	}
	return s.repo.FindByPatientID(patientID)
}
