package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/shopspring/decimal"
	"github.com/signintech/gopdf"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
)

const (
	fontRegular = "GoRegular"
	fontBold    = "GoBold"
)

func WriteInvoicePDF(invoice Invoice, outputPath string) error {
	pdfBytes, err := RenderInvoicePDF(invoice)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	if err := os.WriteFile(outputPath, pdfBytes, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", outputPath, err)
	}
	return nil
}

func RenderInvoicePDF(invoice Invoice) ([]byte, error) {
	pdf := gopdf.GoPdf{}
	pdf.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4})
	pdf.AddPage()

	if err := pdf.AddTTFFontData(fontRegular, goregular.TTF); err != nil {
		return nil, fmt.Errorf("register regular font: %w", err)
	}
	if err := pdf.AddTTFFontData(fontBold, gobold.TTF); err != nil {
		return nil, fmt.Errorf("register bold font: %w", err)
	}
	if err := pdf.SetFont(fontRegular, "", 12); err != nil {
		return nil, fmt.Errorf("set font: %w", err)
	}

	left := 44.0
	right := 551.0
	pageWidth := right - left
	y := 44.0

	if err := pdf.SetFont(fontBold, "", 34); err != nil {
		return nil, err
	}
	if err := textAt(&pdf, left, y, invoice.Title); err != nil {
		return nil, err
	}

	if err := pdf.SetFont(fontBold, "", 10); err != nil {
		return nil, err
	}
	if err := rightTextAt(&pdf, right, y-4, fmt.Sprintf("Invoice #: %s", invoice.InvoiceNumber)); err != nil {
		return nil, err
	}
	if err := pdf.SetFont(fontRegular, "", 10); err != nil {
		return nil, err
	}
	if err := rightTextAt(&pdf, right, y+12, fmt.Sprintf("Issue Date: %s", invoice.IssueDate.Format("2006-01-02"))); err != nil {
		return nil, err
	}
	if err := rightTextAt(&pdf, right, y+28, fmt.Sprintf("Due Date: %s", invoice.DueDate.Format("2006-01-02"))); err != nil {
		return nil, err
	}

	y = 98
	pdf.SetStrokeColor(110, 110, 110)
	pdf.SetLineWidth(0.35)
	pdf.Line(left, y, right, y)
	pdf.SetStrokeColor(0, 0, 0)
	y += 16

	columnGap := 30.0
	columnWidth := (pageWidth - columnGap) / 2
	billToX := left + columnWidth + columnGap

	if err := sectionHeader(&pdf, left, y, "From"); err != nil {
		return nil, err
	}
	if err := sectionHeader(&pdf, billToX, y, "Bill To"); err != nil {
		return nil, err
	}
	y += 20

	if err := pdf.SetFont(fontRegular, "", 11); err != nil {
		return nil, err
	}
	lineHeight := 17.0

	fromLines, err := wrapLines(
		&pdf,
		columnWidth,
		[]string{
			invoice.Contractor.Name,
			fmt.Sprintf("ABN: %s", formatABN(invoice.Contractor.ABN)),
			invoice.Contractor.Email,
			invoice.Contractor.Phone,
			invoice.Contractor.Address,
		},
	)
	if err != nil {
		return nil, err
	}
	billToLines, err := wrapLines(
		&pdf,
		columnWidth,
		[]string{
			invoice.Recipient.CompanyName,
			invoice.Recipient.ContactName,
			fmt.Sprintf("ABN: %s", formatABN(invoice.Recipient.ABN)),
			invoice.Recipient.Address,
		},
	)
	if err != nil {
		return nil, err
	}

	fromEndY, err := drawLineBlock(&pdf, left, y, lineHeight, fromLines)
	if err != nil {
		return nil, err
	}
	billEndY, err := drawLineBlock(&pdf, billToX, y, lineHeight, billToLines)
	if err != nil {
		return nil, err
	}
	y = maxFloat(fromEndY, billEndY) + 24

	colDescW := 233.0
	colHoursW := 70.0
	colRateW := 100.0
	colAmountW := pageWidth - (colDescW + colHoursW + colRateW)

	colDescX := left
	colHoursX := colDescX + colDescW
	colRateX := colHoursX + colHoursW
	colAmountX := colRateX + colRateW
	headerRowH := 30.0
	dataRowH := 34.0

	pdf.SetFillColor(244, 246, 248)
	pdf.SetStrokeColor(120, 120, 120)
	pdf.SetLineWidth(0.35)
	pdf.RectFromUpperLeftWithStyle(left, y, pageWidth, headerRowH, "F")

	if err := tableCellPadded(&pdf, colDescX, y, colDescW, headerRowH, "Description", gopdf.Left, 8, 6, true, false); err != nil {
		return nil, err
	}
	if err := tableCellPadded(&pdf, colHoursX, y, colHoursW, headerRowH, "Hours", gopdf.Center, 8, 6, true, false); err != nil {
		return nil, err
	}
	if err := tableCellPadded(&pdf, colRateX, y, colRateW, headerRowH, "Rate (ex GST)", gopdf.Center, 8, 6, true, false); err != nil {
		return nil, err
	}
	if err := tableCellPadded(&pdf, colAmountX, y, colAmountW, headerRowH, "Amount", gopdf.Center, 8, 6, true, false); err != nil {
		return nil, err
	}

	y += headerRowH
	pdf.SetStrokeColor(165, 165, 165)
	pdf.SetLineWidth(0.45)
	pdf.Line(left, y, right, y)
	pdf.SetStrokeColor(0, 0, 0)
	desc := fmt.Sprintf("Software engineering services - %s", invoice.Period)
	if err := tableCellPadded(&pdf, colDescX, y, colDescW, dataRowH, desc, gopdf.Left, 8, 6, false, false); err != nil {
		return nil, err
	}
	if err := tableCellPadded(&pdf, colHoursX, y, colHoursW, dataRowH, formatHours(invoice.Hours), gopdf.Center, 8, 6, false, false); err != nil {
		return nil, err
	}
	if err := tableCellPadded(&pdf, colRateX, y, colRateW, dataRowH, formatCurrencyAUD(invoice.RateExGST), gopdf.Right, 8, 6, false, false); err != nil {
		return nil, err
	}
	if err := tableCellPadded(&pdf, colAmountX, y, colAmountW, dataRowH, formatCurrencyAUD(invoice.SubtotalExGST), gopdf.Right, 8, 6, false, false); err != nil {
		return nil, err
	}

	y += dataRowH + 30
	totalsLabelRightX := colAmountX - 14
	totalsAmountRightX := right - 8

	if err := totalsLine(&pdf, totalsLabelRightX, totalsAmountRightX, y, "Subtotal (ex GST)", invoice.SubtotalExGST, false); err != nil {
		return nil, err
	}
	y += 18
	if err := totalsLine(&pdf, totalsLabelRightX, totalsAmountRightX, y, "GST (10%)", invoice.GST, false); err != nil {
		return nil, err
	}
	y += 24
	if err := totalsLine(&pdf, totalsLabelRightX, totalsAmountRightX, y, "Total (inc GST)", invoice.TotalIncGST, true); err != nil {
		return nil, err
	}

	y += 40
	if err := sectionHeader(&pdf, left, y, "Payment Details"); err != nil {
		return nil, err
	}
	y += 20
	if err := pdf.SetFont(fontRegular, "", 11); err != nil {
		return nil, err
	}

	paymentRows := []struct {
		Label string
		Value string
	}{
		{Label: "Account name", Value: invoice.Payment.AccountName},
		{Label: "BSB", Value: formatBSB(invoice.Payment.BSB)},
		{Label: "Account number", Value: invoice.Payment.AccountNumber},
		{Label: "Reference", Value: invoice.PaymentRef},
		{Label: "Payment terms", Value: fmt.Sprintf("%d days", invoice.PaymentTerms)},
	}

	labelWidth := 112.0
	for _, row := range paymentRows {
		if err := drawLabeledValueRow(&pdf, left, y, labelWidth, row.Label, row.Value); err != nil {
			return nil, err
		}
		y += 18
	}

	var out bytes.Buffer
	if _, err := pdf.WriteTo(&out); err != nil {
		return nil, fmt.Errorf("render pdf bytes: %w", err)
	}
	return out.Bytes(), nil
}

func textAt(pdf *gopdf.GoPdf, x, y float64, text string) error {
	pdf.SetXY(x, y)
	return pdf.Text(text)
}

func rightTextAt(pdf *gopdf.GoPdf, rightX, y float64, text string) error {
	w, err := pdf.MeasureTextWidth(text)
	if err != nil {
		return err
	}
	pdf.SetXY(rightX-w, y)
	return pdf.Text(text)
}

func sectionHeader(pdf *gopdf.GoPdf, x, y float64, title string) error {
	if err := pdf.SetFont(fontBold, "", 13); err != nil {
		return err
	}
	pdf.SetTextColor(24, 24, 24)
	if err := textAt(pdf, x, y, title); err != nil {
		return err
	}
	pdf.SetTextColor(0, 0, 0)
	return nil
}

func tableCellPadded(
	pdf *gopdf.GoPdf,
	x, y, w, h float64,
	text string,
	align int,
	padX, padY float64,
	bold bool,
	border bool,
) error {
	fontName := fontRegular
	fontSize := 10
	if bold {
		fontName = fontBold
	}
	if err := pdf.SetFont(fontName, "", fontSize); err != nil {
		return err
	}

	opt := gopdf.CellOption{Align: align | gopdf.Middle}
	if border {
		opt.Border = gopdf.AllBorders
	}
	pdf.SetXY(x+padX, y+padY)
	innerW := w - (2 * padX)
	innerH := h - (2 * padY)
	if innerW < 1 {
		innerW = 1
	}
	if innerH < 1 {
		innerH = 1
	}
	return pdf.CellWithOption(&gopdf.Rect{W: innerW, H: innerH}, text, opt)
}

func totalsLine(
	pdf *gopdf.GoPdf,
	labelRightX, amountRightX, y float64,
	label string,
	amount decimal.Decimal,
	emphasize bool,
) error {
	fontName := fontRegular
	fontSize := 11
	if emphasize {
		fontName = fontBold
		fontSize = 13
	}
	if err := pdf.SetFont(fontName, "", fontSize); err != nil {
		return err
	}
	if err := rightTextAt(pdf, labelRightX, y, label); err != nil {
		return err
	}
	return rightTextAt(pdf, amountRightX, y, formatCurrencyAUD(amount))
}

func drawLabeledValueRow(pdf *gopdf.GoPdf, x, y, labelWidth float64, label, value string) error {
	if err := pdf.SetFont(fontBold, "", 10); err != nil {
		return err
	}
	if err := textAt(pdf, x, y, label+":"); err != nil {
		return err
	}
	if err := pdf.SetFont(fontRegular, "", 11); err != nil {
		return err
	}
	return textAt(pdf, x+labelWidth, y, value)
}

func wrapLines(pdf *gopdf.GoPdf, width float64, lines []string) ([]string, error) {
	var out []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			out = append(out, "")
			continue
		}
		parts, err := pdf.SplitTextWithWordWrap(line, width)
		if err != nil {
			return nil, err
		}
		if len(parts) == 0 {
			out = append(out, "")
			continue
		}
		out = append(out, parts...)
	}
	return out, nil
}

func drawLineBlock(pdf *gopdf.GoPdf, x, y, lineHeight float64, lines []string) (float64, error) {
	currentY := y
	for _, line := range lines {
		if strings.TrimSpace(line) != "" {
			if err := textAt(pdf, x, currentY, line); err != nil {
				return currentY, err
			}
		}
		currentY += lineHeight
	}
	return currentY, nil
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
