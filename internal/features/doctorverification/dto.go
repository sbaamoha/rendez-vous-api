package doctorverification

import "time"

type VerificationDocResponse struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	DocType   string    `json:"doc_type"`
	FileURL   string    `json:"file_url"`
	MimeType  string    `json:"mime_type"`
	SizeBytes int64     `json:"size_bytes"`
	CreatedAt time.Time `json:"created_at"`
}

func toResponse(d DoctorVerificationDocument, appURL string) VerificationDocResponse {
	return VerificationDocResponse{
		ID:        d.ID,
		Name:      d.Name,
		DocType:   d.DocType,
		FileURL:   appURL + "/" + d.FilePath,
		MimeType:  d.MimeType,
		SizeBytes: d.SizeBytes,
		CreatedAt: d.CreatedAt,
	}
}
