export type LegalDocumentVersion = {
    id: number
    document_id: string
    version: string
    sha256: string
    presented_text: string
    language: string
    effective_from: string
    effective_until?: string | null
    change_classification: 'material' | 'editorial'
    approved: boolean
}

export type LegalAcceptanceEvent = {
    id: number
    event_type: string
    document_version_id: number
    occurred_at: string
    evidence_ref: string
    integrity_hash: string
    supersedes_id?: number | null
}

export type ConsentOption = {
    scope: string
    label: string
    required: boolean
}

export type ConsentCenterProps = {
    events: LegalAcceptanceEvent[]
    consents: ConsentOption[]
}

export type AcceptPageProps = {
    document: LegalDocumentVersion
}
