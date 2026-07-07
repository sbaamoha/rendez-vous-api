package documents

import "time"

type DocumentResponse struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	FileURL   string    `json:"file_url"`
	MimeType  string    `json:"mime_type"`
	SizeBytes int64     `json:"size_bytes"`
	CreatedAt time.Time `json:"created_at"`
}

func toResponse(d MedicalDocument, appURL string) DocumentResponse {
	return DocumentResponse{
		ID:        d.ID,
		Name:      d.Name,
		FileURL:   appURL + "/" + d.FilePath,
		MimeType:  d.MimeType,
		SizeBytes: d.SizeBytes,
		CreatedAt: d.CreatedAt,
	}
}

func toResponseList(docs []MedicalDocument, appURL string) []DocumentResponse {
	out := make([]DocumentResponse, len(docs))
	for i, d := range docs {
		out[i] = toResponse(d, appURL)
	}
	return out
}
