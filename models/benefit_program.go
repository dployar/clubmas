package models

import "time"

const (
	ProgramEmployees = "employees"
	ProgramCustomers = "customers"
	ProgramPartners  = "partners"
)

type BenefitProgram struct {
	ID             int64     `json:"id"`
	OrganizationID int64     `json:"organization_id"`
	Kind           string    `json:"kind"`
	Name           string    `json:"name"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	Organization *Organization `json:"organization,omitzero" model:"belongs_to"`
}
