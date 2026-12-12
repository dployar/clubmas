package coupons

import "app/models"

// Prices es el precio final y el ahorro que ve el empleado y el comercio.
type Prices struct {
	// FinalPrice es lo que paga el empleado; nil si el beneficio no define precio.
	FinalPrice *int64 `json:"final_price"`
	// Savings es el ahorro respecto del precio regular; nunca negativo.
	Savings int64 `json:"savings"`
	// RegularPrice es el precio de lista, cuando existe.
	RegularPrice *int64 `json:"regular_price"`
}

// PricesFor calcula el precio final y el ahorro a partir del tipo de beneficio.
func PricesFor(benefit models.Benefit) Prices {
	prices := Prices{RegularPrice: benefit.RegularPrice}

	switch benefit.Type {
	case models.BenefitPercentage, models.BenefitFixedAmount, models.BenefitPromotion:
		prices.Savings = savingsFor(benefit)
		if benefit.RegularPrice != nil {
			final := *benefit.RegularPrice - prices.Savings
			if final < 0 {
				final = 0
			}
			prices.FinalPrice = &final
		}
	case models.BenefitPreferredPrice:
		prices.FinalPrice = benefit.PreferredPrice
		if prices.FinalPrice == nil {
			prices.FinalPrice = benefit.RegularPrice
		}
		if benefit.RegularPrice != nil && prices.FinalPrice != nil {
			prices.Savings = *benefit.RegularPrice - *prices.FinalPrice
			if prices.Savings < 0 {
				prices.Savings = 0
			}
		}
	case models.BenefitFree, models.BenefitCourtesy:
		zero := int64(0)
		prices.FinalPrice = &zero
		if benefit.RegularPrice != nil {
			prices.Savings = *benefit.RegularPrice
		}
	}

	return prices
}

// savingsFor devuelve el ahorro según el tipo de descuento del beneficio.
func savingsFor(benefit models.Benefit) int64 {
	if benefit.RegularPrice == nil || benefit.DiscountValue == nil {
		return 0
	}

	value := *benefit.DiscountValue
	if value < 0 {
		return 0
	}

	var saved int64
	switch benefit.Type {
	case models.BenefitPercentage:
		saved = *benefit.RegularPrice * value / 100
	case models.BenefitFixedAmount, models.BenefitPromotion:
		saved = value
	}

	if saved > *benefit.RegularPrice {
		saved = *benefit.RegularPrice
	}

	return saved
}
