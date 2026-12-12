package coupons

import (
	"context"
	"errors"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
	"go.laravel.com/urls"
)

// QRPNG genera la imagen PNG del contenido público del cupón.
func QRPNG(content string, size int) ([]byte, error) {
	return qrcode.Encode(content, qrcode.Medium, size)
}

// QRURL arma la URL opaca del cupón que abre la validación en el comercio.
// No incluye datos personales ni el código secreto.
func QRURL(ctx context.Context, couponID string) (string, error) {
	if strings.TrimSpace(couponID) == "" {
		return "", errors.New("cupón sin identificador")
	}

	return urls.Route(ctx, "merchant.coupons.show", "coupon", couponID)
}
