package models

import "time"

const (
	ChangeMaterial  = "material"
	ChangeEditorial = "editorial"
)

// LegalDocumentVersion conserva el snapshot exacto e inmutable del contenido
// legal presentado al usuario, junto con su hash verificable.
type LegalDocumentVersion struct {
	ID                   int64      `json:"id"`
	DocumentID           string     `json:"document_id"`
	Slug                 string     `json:"slug"`
	Version              string     `json:"version"`
	SHA256               string     `json:"sha256"`
	PresentedText        string     `json:"presented_text"`
	Language             string     `json:"language"`
	ContractualContext   *JSON      `json:"contractual_context,omitempty"`
	SourceFile           *string    `json:"source_file,omitempty"`
	PublishedAt          *time.Time `json:"published_at,omitempty"`
	EffectiveFrom        time.Time  `json:"effective_from"`
	EffectiveUntil       *time.Time `json:"effective_until,omitempty"`
	ChangeClassification string     `json:"change_classification"`
	Approved             bool       `json:"approved"`
	ApprovedBy           *string    `json:"approved_by,omitempty"`
	ApprovedAt           *time.Time `json:"approved_at,omitempty"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

// IsEffective indica si la versión está aprobada y vigente en el instante dado.
func (v *LegalDocumentVersion) IsEffective(at time.Time) bool {
	if !v.Approved {
		return false
	}
	if at.Before(v.EffectiveFrom) {
		return false
	}
	if v.EffectiveUntil != nil && !at.Before(*v.EffectiveUntil) {
		return false
	}
	return true
}
