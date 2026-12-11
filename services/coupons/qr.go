package coupons

import qrcode "github.com/skip2/go-qrcode"

// QRPNG genera la imagen PNG del contenido público del cupón.
func QRPNG(code string, size int) ([]byte, error) {
	return qrcode.Encode(QRContent(code), qrcode.Medium, size)
}
