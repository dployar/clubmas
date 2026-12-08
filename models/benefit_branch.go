package models

type BenefitBranch struct {
	ID        int64 `json:"id"`
	BenefitID int64 `json:"benefit_id"`
	BranchID  int64 `json:"branch_id"`

	Branch *MerchantBranch `json:"branch,omitzero" model:"belongs_to"`
}

func (BenefitBranch) TableName() string {
	return "benefit_branch"
}
