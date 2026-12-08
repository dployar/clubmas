package benefits

import (
	"time"

	"app/models"
)

// Savings calcula el ahorro visible en guaraníes según el tipo de beneficio.
func Savings(benefit models.Benefit) int64 {
	switch benefit.Type {
	case models.BenefitPercentage:
		if benefit.RegularPrice == nil || benefit.DiscountValue == nil {
			return 0
		}

		return *benefit.RegularPrice * *benefit.DiscountValue / 100
	case models.BenefitFixedAmount, models.BenefitPromotion:
		if benefit.DiscountValue == nil {
			return 0
		}

		return *benefit.DiscountValue
	case models.BenefitPreferredPrice:
		if benefit.RegularPrice == nil || benefit.PreferredPrice == nil {
			return 0
		}

		if saving := *benefit.RegularPrice - *benefit.PreferredPrice; saving > 0 {
			return saving
		}

		return 0
	case models.BenefitFree, models.BenefitCourtesy:
		if benefit.RegularPrice == nil {
			return 0
		}

		return *benefit.RegularPrice
	default:
		return 0
	}
}

// IsAvailable indica si el beneficio aparece como disponible en el catálogo.
func IsAvailable(benefit *models.Benefit, merchantActive bool, now time.Time) bool {
	return benefit.IsAvailable(merchantActive, now)
}
