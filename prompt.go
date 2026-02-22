package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/huh"
	"golang.org/x/term"
)

var ErrGenerationCancelled = errors.New("generation cancelled")

type PromptOptions struct {
	In            io.Reader
	Out           io.Writer
	Config        Config
	InvoiceNumber string
}

func PromptForInvoiceInputs(ctx context.Context, opts PromptOptions) (InvoiceInput, error) {
	_ = ctx

	loc, err := timeLocation(opts.Config.Defaults.IssueDateTimeZone)
	if err != nil {
		return InvoiceInput{}, err
	}

	issueDefault := defaultIssueDate(nowFunc(), loc)
	periodDefault := defaultPeriod(issueDefault)
	rateDefault := opts.Config.Defaults.HourlyRateExGST.String()
	referenceDefault, err := randomReference()
	if err != nil {
		return InvoiceInput{}, err
	}

	invoiceNumber := opts.InvoiceNumber
	issueDateText := issueDefault.Format("2006-01-02")
	period := periodDefault
	hoursText := ""
	rateText := rateDefault
	reference := referenceDefault

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Invoice number").
				Description("Digits only, e.g. 00002").
				Value(&invoiceNumber).
				Validate(func(s string) error {
					s = strings.TrimSpace(s)
					if s == "" {
						return fmt.Errorf("invoice number is required")
					}
					if !reInvoiceNumber.MatchString(s) {
						return fmt.Errorf("invoice number must contain digits only")
					}
					return nil
				}),
			huh.NewInput().
				Title("Issue date").
				Description("YYYY-MM-DD").
				Value(&issueDateText).
				Validate(func(s string) error {
					_, err := parseIssueDate(s, loc)
					return err
				}),
			huh.NewInput().
				Title("Period").
				Description("Defaults to previous calendar month").
				Value(&period).
				Validate(func(s string) error {
					if strings.TrimSpace(s) == "" {
						return fmt.Errorf("period is required")
					}
					return nil
				}),
			huh.NewInput().
				Title("Hours worked").
				Description("Decimal allowed, e.g. 40 or 37.5").
				Value(&hoursText).
				Validate(func(s string) error {
					hours, err := parseDecimal(s)
					if err != nil {
						return err
					}
					if hours.Cmp(decimalZero()) <= 0 {
						return fmt.Errorf("hours must be > 0")
					}
					return nil
				}),
			huh.NewInput().
				Title("Rate (ex GST)").
				Description("Default loaded from data.yml").
				Value(&rateText).
				Validate(func(s string) error {
					rate, err := parseDecimal(s)
					if err != nil {
						return err
					}
					if rate.Cmp(decimalZero()) < 0 {
						return fmt.Errorf("rate must be >= 0")
					}
					return nil
				}),
			huh.NewInput().
				Title("Payment reference").
				Description("6-digit code").
				Value(&reference).
				Validate(func(s string) error {
					s = strings.TrimSpace(s)
					if !reReference.MatchString(s) {
						return fmt.Errorf("reference must be exactly 6 digits")
					}
					return nil
				}),
		),
	)

	accessible := shouldUseAccessibleMode(opts.In)
	promptIn := opts.In
	if accessible {
		promptIn = newScannerSafeReader(opts.In)
	}
	form.WithAccessible(accessible).WithInput(promptIn).WithOutput(opts.Out)

	if err := form.Run(); err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return InvoiceInput{}, ErrGenerationCancelled
		}
		return InvoiceInput{}, err
	}

	issueDate, err := parseIssueDate(issueDateText, loc)
	if err != nil {
		return InvoiceInput{}, err
	}
	hours, err := parseDecimal(hoursText)
	if err != nil {
		return InvoiceInput{}, err
	}
	rate, err := parseDecimal(rateText)
	if err != nil {
		return InvoiceInput{}, err
	}

	input := InvoiceInput{
		InvoiceNumber: strings.TrimSpace(invoiceNumber),
		IssueDate:     issueDate,
		Period:        strings.TrimSpace(period),
		Hours:         hours,
		RateExGST:     rate,
		Reference:     strings.TrimSpace(reference),
	}

	invoice, err := BuildInvoice(opts.Config, input)
	if err != nil {
		return InvoiceInput{}, err
	}

	fmt.Fprintln(opts.Out)
	fmt.Fprintln(opts.Out, "Summary")
	fmt.Fprintf(opts.Out, "Subtotal: %s\n", formatCurrencyAUD(invoice.SubtotalExGST))
	fmt.Fprintf(opts.Out, "GST (10%%): %s\n", formatCurrencyAUD(invoice.GST))
	fmt.Fprintf(opts.Out, "Total: %s\n", formatCurrencyAUD(invoice.TotalIncGST))
	fmt.Fprintf(opts.Out, "Due Date: %s\n", invoice.DueDate.Format("2006-01-02"))

	confirm := true
	confirmForm := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title("Generate PDF?").
				Value(&confirm),
		),
	)
	confirmForm.WithAccessible(accessible).WithInput(promptIn).WithOutput(opts.Out)
	if err := confirmForm.Run(); err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return InvoiceInput{}, ErrGenerationCancelled
		}
		return InvoiceInput{}, err
	}

	if !confirm {
		return InvoiceInput{}, ErrGenerationCancelled
	}

	return input, nil
}

func shouldUseAccessibleMode(in io.Reader) bool {
	if os.Getenv("INVOICE_ACCESSIBLE") == "1" {
		return true
	}
	if f, ok := in.(*os.File); ok {
		return !term.IsTerminal(int(f.Fd()))
	}
	return true
}

type scannerSafeReader struct {
	reader  *bufio.Reader
	pending []byte
}

func newScannerSafeReader(in io.Reader) *scannerSafeReader {
	return &scannerSafeReader{reader: bufio.NewReader(in)}
}

func (r *scannerSafeReader) Read(p []byte) (int, error) {
	if len(r.pending) == 0 {
		line, err := r.reader.ReadBytes('\n')
		if len(line) == 0 {
			return 0, err
		}
		r.pending = line
	}

	n := copy(p, r.pending)
	r.pending = r.pending[n:]
	return n, nil
}
