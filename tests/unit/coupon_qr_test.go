package unit_test

import (
	"strings"
	"testing"

	"app/services/coupons"
)

func TestCouponQRContainsOnlyTheCode(t *testing.T) {
	content := coupons.QRContent("ABCD-EFGH-JKLM-NPQR")

	if content != "CLUBMAS-1:ABCDEFGHJKLMNPQR" {
		t.Fatalf("contenido = %q", content)
	}
	if strings.Contains(content, "@") || strings.Contains(strings.ToLower(content), "user") || strings.Contains(content, "org") {
		t.Fatalf("el QR no debe incluir datos personales: %q", content)
	}
}
