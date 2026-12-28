package models

import "time"

// Tipos de evento jurídico, mutuamente diferenciados.
const (
	EventContractualTerms          = "contractual_terms"
	EventSubscriptionContract      = "subscription_contract_acceptance"
	EventMerchantAgreement         = "merchant_agreement_acceptance"
	EventPrivacyNotice             = "privacy_notice_acknowledgement"
	EventSpecificProcessingConsent = "specific_processing_consent"
	EventMarketingConsent          = "marketing_consent"
	EventCookieConsent             = "cookie_consent"
	EventConsentWithdrawal         = "consent_withdrawal"
	EventContractualReacceptance   = "contractual_reacceptance"

	CapacityAuthorizedRepresentative = "authorized_representative"
	CapacityNone                     = "none"

	MethodExplicitCheckbox = "explicit_checkbox"
	MethodSignedDocument   = "signed_document"
	MethodDocumentedEmail  = "documented_email"
	MethodWithdrawalAction = "withdrawal_action"

	ConsentMarketing = "marketing"
	ConsentCookies   = "cookies"
)

// ContractualEvents son los eventos que requieren capacidad de representación.
var ContractualEvents = []string{
	EventContractualTerms,
	EventSubscriptionContract,
	EventMerchantAgreement,
	EventContractualReacceptance,
}

// ConsentEvents son los eventos que otorgan un consentimiento independiente.
var ConsentEvents = []string{
	EventSpecificProcessingConsent,
	EventMarketingConsent,
	EventCookieConsent,
}

// LegalAcceptanceEvent registra evidencia verificable sin bloquear ciclos
// legítimos de otorgamiento, retiro y reaceptación.
type LegalAcceptanceEvent struct {
	ID                     int64      `json:"id"`
	EventType              string     `json:"event_type"`
	DocumentVersionID      int64      `json:"document_version_id"`
	ActorUserID            *int64     `json:"actor_user_id,omitempty"`
	AnonymousRef           *string    `json:"anonymous_ref,omitempty"`
	OrganizationID         *int64     `json:"organization_id,omitempty"`
	MerchantID             *int64     `json:"merchant_id,omitempty"`
	RoleAtEvent            *string    `json:"role_at_event,omitempty"`
	RepresentationCapacity *string    `json:"representation_capacity,omitempty"`
	OccurredAt             time.Time  `json:"occurred_at"`
	PresentedTextSHA256    string     `json:"presented_text_sha256"`
	IdempotencyKey         *string    `json:"idempotency_key,omitempty"`
	ConsentScope           *string    `json:"consent_scope,omitempty"`
	AcceptanceMethod       string     `json:"acceptance_method"`
	EvidenceRef            string     `json:"evidence_ref"`
	SupersedesID           *int64     `json:"supersedes_id,omitempty"`
	IPTruncated            *string    `json:"ip_truncated,omitempty"`
	UAFamily               *string    `json:"ua_family,omitempty"`
	IntegrityHash          string     `json:"integrity_hash"`
	RetentionUntil         *time.Time `json:"retention_until,omitempty"`
	AnonymizedAt           *time.Time `json:"anonymized_at,omitempty"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
}

// IsContractual indica si el evento exige capacidad de representación.
func (e *LegalAcceptanceEvent) IsContractual() bool {
	for _, t := range ContractualEvents {
		if e.EventType == t {
			return true
		}
	}
	return false
}

// EvidenceExport representa una exportación autorizada y auditada.
type EvidenceExport struct {
	ID             int64      `json:"id"`
	RequestedBy    int64      `json:"requested_by"`
	OrganizationID *int64     `json:"organization_id,omitempty"`
	MerchantID     *int64     `json:"merchant_id,omitempty"`
	Filters        JSON       `json:"filters"`
	SHA256         string     `json:"sha256"`
	RowCount       int        `json:"row_count"`
	DownloadToken  string     `json:"-"`
	ExpiresAt      time.Time  `json:"expires_at"`
	DownloadedAt   *time.Time `json:"downloaded_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}
