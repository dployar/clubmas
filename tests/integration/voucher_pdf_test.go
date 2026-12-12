package unit_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"go.laravel.com/crypt"

	"app/models"
	"app/services/coupons"
	"app/tests"
)

func TestVoucherPDFIsAReadableTicket(t *testing.T) {
	client := tests.New(t)

	code, err := coupons.GenerateCode()
	if err != nil {
		t.Fatal(err)
	}

	coupon := models.Coupon{
		CodeEncrypted: crypt.NewEncrypted(code),
		CodeHash:      coupons.Hash(code),
		Status:        models.CouponGenerated,
		ExpiresAt:     time.Now().Add(24 * time.Hour),
	}

	pdf, err := coupons.VoucherPDF(client.Context(), coupons.Voucher{
		Coupon:       coupon,
		BenefitTitle: "Ducha y aspirado",
		MerchantName: "SERINSMAQ LAVADERO",
		Organization: "Tech Paraguay SA",
		Price:        72000,
		Savings:      8000,
		ExpiresAt:    coupon.ExpiresAt,
		Status:       models.CouponGenerated,
		QRContent:    "https://clubmas.test/merchant/coupons/abc",
		Conditions:   "Presentar el cupón antes de pagar.",
	})
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.HasPrefix(pdf, []byte("%PDF")) {
		t.Fatal("el voucher no es un PDF válido")
	}
	if len(pdf) < 1500 {
		t.Fatalf("el voucher es demasiado chico: %d bytes", len(pdf))
	}
	if bytes.Contains(pdf, []byte("+595")) {
		t.Fatal("el voucher no debe contener el WhatsApp")
	}
	if !strings.Contains(string(pdf[:min(len(pdf), 64)]), "%PDF") {
		t.Fatal("cabecera PDF ausente")
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}

	return b
}
