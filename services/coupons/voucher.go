package coupons

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"

	"app/models"
)

// Voucher agrupa los datos que se imprimen en el comprobante.
type Voucher struct {
	Coupon       models.Coupon
	BenefitTitle string
	MerchantName string
	Organization string
	Price        int64
	Savings      int64
	ExpiresAt    time.Time
	Status       string
	QRContent    string
	Conditions   string
	EmployeeName string
}

// VoucherPDF genera un ticket de 80 mm con el QR y el código del cupón.
func VoucherPDF(ctx context.Context, voucher Voucher) ([]byte, error) {
	png, err := QRPNG(voucher.QRContent, 512)
	if err != nil {
		return nil, err
	}

	pdf := fpdf.NewCustom(&fpdf.InitType{
		OrientationStr: "P",
		UnitStr:        "mm",
		Size:           fpdf.SizeType{Wd: 80, Ht: 200},
	})
	pdf.SetMargins(6, 6, 6)
	pdf.SetAutoPageBreak(true, 8)
	pdf.AddPage()

	line := func(text string, size float64, style string) {
		pdf.SetFont("Helvetica", style, size)
		pdf.MultiCell(0, 5, text, "", "L", false)
	}

	// Cabecera con el violeta de marca; el resto del comprobante sigue en negro.
	pdf.SetTextColor(112, 71, 199)
	line("nonify", 16, "B")
	pdf.SetTextColor(0, 0, 0)
	line("by dployar · Voucher de beneficio", 9, "")

	if voucher.Status != "" && voucher.Status != models.CouponGenerated {
		pdf.Ln(1)
		line(strings.ToUpper(statusLabel(voucher.Status)), 12, "B")
	}

	pdf.Ln(2)
	line(voucher.BenefitTitle, 13, "B")
	line(voucher.MerchantName, 10, "")
	if voucher.Organization != "" {
		line("Empresa: "+voucher.Organization, 9, "")
	}

	pdf.Ln(2)
	pdf.SetFont("Helvetica", "B", 12)
	pdf.CellFormat(0, 6, fmt.Sprintf("Precio final: %s", formatGs(voucher.Price)), "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 10)
	pdf.CellFormat(0, 6, fmt.Sprintf("Ahorro: %s", formatGs(voucher.Savings)), "", 1, "L", false, 0, "")

	pdf.Ln(2)
	imageOpts := fpdf.ImageOptions{ImageType: "PNG", ReadDpi: false}
	pdf.RegisterImageOptionsReader("qr", imageOpts, bytes.NewReader(png))
	pdf.ImageOptions("qr", 20, pdf.GetY(), 40, 40, false, imageOpts, 0, "")

	pdf.Ln(44)
	line("Codigo", 9, "")
	pdf.SetFont("Courier", "B", 13)
	pdf.CellFormat(0, 7, voucher.Coupon.Code(), "", 1, "L", false, 0, "")

	pdf.Ln(1)
	line("Vence: "+voucher.ExpiresAt.In(asuncionLocation()).Format("02/01/2006 15:04"), 9, "")

	if strings.TrimSpace(voucher.Conditions) != "" {
		pdf.Ln(2)
		line("Condiciones", 9, "B")
		line(voucher.Conditions, 8, "")
	}

	pdf.Ln(3)
	line("Mostra este voucher o el codigo al comercio.", 8, "")

	var out bytes.Buffer
	if err := pdf.Output(&out); err != nil {
		return nil, err
	}

	return out.Bytes(), nil
}

func statusLabel(status string) string {
	switch status {
	case models.CouponUsed:
		return "Cupón utilizado"
	case models.CouponCancelled:
		return "Cupón cancelado"
	case models.CouponExpired:
		return "Cupón vencido"
	default:
		return "Cupón válido"
	}
}

func formatGs(value int64) string {
	digits := fmt.Sprintf("%d", value)
	parts := make([]string, 0, len(digits)/3+1)
	for len(digits) > 3 {
		parts = append([]string{digits[len(digits)-3:]}, parts...)
		digits = digits[:len(digits)-3]
	}
	parts = append([]string{digits}, parts...)

	return "Gs. " + strings.Join(parts, ".")
}

func asuncionLocation() *time.Location {
	location, err := time.LoadLocation("America/Asuncion")
	if err != nil {
		return time.UTC
	}

	return location
}
