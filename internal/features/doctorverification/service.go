package doctorverification

import (
	"errors"
	"os"
)

var (
	ErrNotFound  = errors.New("document not found")
	ErrForbidden = errors.New("forbidden")
)

type Service struct {
	repo   Store
	appURL string
}

func NewService(repo Store, appURL string) *Service {
	return &Service{repo: repo, appURL: appURL}
}

func (s *Service) List(doctorID uint) ([]VerificationDocResponse, error) {
	docs, err := s.repo.FindByDoctorID(doctorID)
	if err != nil {
		return nil, err
	}
	out := make([]VerificationDocResponse, len(docs))
	for i, d := range docs {
		out[i] = toResponse(d, s.appURL)
	}
	return out, nil
}

func (s *Service) Upload(doctorID uint, name, docType, filePath, mimeType string, size int64) (*VerificationDocResponse, error) {
	doc := &DoctorVerificationDocument{
		DoctorID:  doctorID,
		Name:      name,
		DocType:   docType,
		FilePath:  filePath,
		MimeType:  mimeType,
		SizeBytes: size,
	}
	if err := s.repo.Create(doc); err != nil {
		return nil, err
	}
	resp := toResponse(*doc, s.appURL)
	return &resp, nil
}

func (s *Service) Delete(doctorID, docID uint) error {
	doc, err := s.repo.FindByID(docID)
	if err != nil {
		return ErrNotFound
	}
	if doc.DoctorID != doctorID {
		return ErrForbidden
	}
	_ = os.Remove(doc.FilePath)
	return s.repo.Delete(docID)
}
