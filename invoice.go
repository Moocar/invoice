package main

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

type InvoiceInput struct {
	InvoiceNumber string
	IssueDate     time.Time
	Period        string
	Hours         decimal.Decimal
	RateExGST     decimal.Decimal
	Reference     string
}

type Invoice struct {
	Title         string
	Contractor    ContractorConfig
	Recipient     RecipientConfig
	Payment       PaymentConfig
	InvoiceNumber string
	IssueDate     time.Time
	DueDate       time.Time
	PaymentTerms  int
	Period        string
	Hours         decimal.Decimal
	RateExGST     decimal.Decimal
	SubtotalExGST decimal.Decimal
	GST           decimal.Decimal
	TotalIncGST   decimal.Decimal
	PaymentRef    string
}

var reReference = regexp.MustCompile(`^[0-9]{6}$`)

func BuildInvoice(cfg Config, input InvoiceInput) (Invoice, error) {
	if !reInvoiceNumber.MatchString(input.InvoiceNumber) {
		return Invoice{}, fmt.Errorf("invoice number must contain digits only")
	}
	if strings.TrimSpace(input.Period) == "" {
		return Invoice{}, fmt.Errorf("period is required")
	}
	if input.Hours.Cmp(decimal.Zero) <= 0 {
		return Invoice{}, fmt.Errorf("hours must be > 0")
	}
	if input.RateExGST.Cmp(decimal.Zero) < 0 {
		return Invoice{}, fmt.Errorf("rate must be >= 0")
	}
	if !reReference.MatchString(input.Reference) {
		return Invoice{}, fmt.Errorf("reference must be exactly 6 digits")
	}

	subtotal := input.Hours.Mul(input.RateExGST).Round(2)
	gst := subtotal.Mul(decimal.NewFromFloat(0.10)).Round(2)
	total := subtotal.Add(gst).Round(2)

	invoice := Invoice{
		Title:         "Tax Invoice",
		Contractor:    cfg.Contractor,
		Recipient:     cfg.Recipient,
		Payment:       cfg.Payment,
		InvoiceNumber: input.InvoiceNumber,
		IssueDate:     input.IssueDate,
		DueDate:       input.IssueDate.AddDate(0, 0, cfg.Defaults.PaymentTermsDays),
		PaymentTerms:  cfg.Defaults.PaymentTermsDays,
		Period:        strings.TrimSpace(input.Period),
		Hours:         input.Hours,
		RateExGST:     input.RateExGST.Round(2),
		SubtotalExGST: subtotal,
		GST:           gst,
		TotalIncGST:   total,
		PaymentRef:    input.Reference,
	}

	return invoice, nil
}

func (i Invoice) InvoiceNumberInt() int {
	n, err := strconv.Atoi(i.InvoiceNumber)
	if err != nil {
		return 0
	}
	return n
}

func formatInvoiceNumber(n int) string {
	if n < 0 {
		n = 0
	}
	return fmt.Sprintf("%05d", n)
}

func defaultIssueDate(now time.Time, loc *time.Location) time.Time {
	local := now.In(loc)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
}

func defaultPeriod(issueDate time.Time) string {
	firstOfMonth := time.Date(issueDate.Year(), issueDate.Month(), 1, 0, 0, 0, 0, issueDate.Location())
	prevMonth := firstOfMonth.AddDate(0, 0, -1)
	return prevMonth.Format("Jan 2006")
}

func randomReference() (string, error) {
	max := big.NewInt(900000)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", fmt.Errorf("generate payment reference: %w", err)
	}
	return fmt.Sprintf("%06d", n.Int64()+100000), nil
}

func buildOutputFilename(name, invoiceNumber string, issueDate time.Time) string {
	safeName := slugify(name)
	return fmt.Sprintf("%s-INV-%s-%s.pdf", safeName, invoiceNumber, issueDate.Format("2006-01-02"))
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	lastDash := false
	for _, r := range s {
		isAlphaNum := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if isAlphaNum {
			b.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "invoice"
	}
	return out
}

func parseIssueDate(value string, loc *time.Location) (time.Time, error) {
	t, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(value), loc)
	if err != nil {
		return time.Time{}, fmt.Errorf("date must use YYYY-MM-DD")
	}
	return t, nil
}

func parseDecimal(value string) (decimal.Decimal, error) {
	v := strings.TrimSpace(value)
	if v == "" {
		return decimal.Decimal{}, fmt.Errorf("value is required")
	}
	d, err := decimal.NewFromString(v)
	if err != nil {
		return decimal.Decimal{}, fmt.Errorf("must be a valid decimal")
	}
	return d, nil
}

func normalizeDigits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func formatABN(abn string) string {
	d := normalizeDigits(abn)
	if len(d) != 11 {
		return abn
	}
	return fmt.Sprintf("%s %s %s %s", d[0:2], d[2:5], d[5:8], d[8:11])
}

func formatBSB(bsb string) string {
	d := normalizeDigits(bsb)
	if len(d) != 6 {
		return bsb
	}
	return fmt.Sprintf("%s-%s", d[:3], d[3:])
}

func formatCurrencyAUD(amount decimal.Decimal) string {
	rounded := amount.Round(2)
	sign := ""
	if rounded.IsNegative() {
		sign = "-"
		rounded = rounded.Abs()
	}
	parts := strings.Split(rounded.StringFixed(2), ".")
	intPart := addThousands(parts[0])
	return fmt.Sprintf("%s$%s.%s", sign, intPart, parts[1])
}

func addThousands(s string) string {
	if len(s) <= 3 {
		return s
	}
	var out []byte
	pre := len(s) % 3
	if pre == 0 {
		pre = 3
	}
	out = append(out, s[:pre]...)
	for i := pre; i < len(s); i += 3 {
		out = append(out, ',')
		out = append(out, s[i:i+3]...)
	}
	return string(out)
}

func formatHours(hours decimal.Decimal) string {
	return hours.String()
}
