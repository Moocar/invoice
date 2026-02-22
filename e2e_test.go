package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ledongthuc/pdf"
)

func TestGenerateInvoiceE2E(t *testing.T) {
	tempDir := t.TempDir()
	outputDir := filepath.Join(tempDir, "out")
	dataPath := filepath.Join(tempDir, "data.yml")
	statePath := filepath.Join(tempDir, ".invoice-state.yml")

data := `contractor:
  name: Test Contractor
  abn: 12345678901
  email: test@example.com
  phone: +61 400 000 000
  address: 1 Test St, Sydney NSW 2000

recipient:
  company_name: Client Pty Ltd
  contact_name: Client Contact
  abn: 10987654321
  address: 99 Client Rd, Sydney NSW 2000

payment:
  account_name: Test Contractor
  bsb: 111-222
  account_number: 12345678
  reference_prefix: INV

defaults:
  hourly_rate_ex_gst: 100.00
  issue_date_timezone: Australia/Sydney
  output_dir: ` + outputDir + `
  payment_terms_days: 14
`
	if err := os.WriteFile(dataPath, []byte(data), 0o644); err != nil {
		t.Fatalf("write data file: %v", err)
	}
	if err := os.WriteFile(statePath, []byte("last_invoice_number: 1\n"), 0o644); err != nil {
		t.Fatalf("write state file: %v", err)
	}

	inputLines := []string{
		"00002",      // invoice number
		"2026-02-21", // issue date
		"Jan 2026",   // period
		"40",         // hours
		"100.00",     // rate
		"123456",     // payment reference
		"y",          // confirm yes
	}

	var combined bytes.Buffer
	t.Setenv("INVOICE_ACCESSIBLE", "1")
	if err := run(
		context.Background(),
		[]string{"generate", "--data", dataPath, "--state", statePath},
		newLineReader(inputLines),
		&combined,
		&combined,
	); err != nil {
		t.Fatalf("run failed: %v\noutput:\n%s", err, combined.String())
	}

	expectedName := filepath.Join(outputDir, "test-contractor-INV-00002-2026-02-21.pdf")
	if _, err := os.Stat(expectedName); err != nil {
		t.Fatalf("expected pdf not found at %s: %v\noutput:\n%s", expectedName, err, combined.String())
	}

	text, err := extractPDFText(expectedName)
	if err != nil {
		t.Fatalf("extract pdf text: %v", err)
	}

	normalized := normalizeText(text)
	expectedContains := []string{
		"Tax Invoice",
		"Invoice #: 00002",
		"Issue Date: 2026-02-21",
		"Due Date: 2026-03-07",
		"Test Contractor",
		"ABN: 12 345 678 901",
		"Client Pty Ltd",
		"Contact: Client Contact",
		"ABN: 10 987 654 321",
		"Software engineering services - Jan 2026",
		"40",
		"$100.00",
		"$4,000.00",
		"GST (10%)",
		"$400.00",
		"$4,400.00",
		"BSB: 111-222",
		"Account number: 12345678",
		"Reference: 123456",
	}
	for _, want := range expectedContains {
		if !strings.Contains(normalized, normalizeText(want)) {
			t.Fatalf("pdf text missing %q\ntext:\n%s", want, normalized)
		}
	}

	stateRaw, err := os.ReadFile(statePath)
	if err != nil {
		t.Fatalf("read state file: %v", err)
	}
	if !strings.Contains(string(stateRaw), "last_invoice_number: 2") {
		t.Fatalf("state file was not incremented, got:\n%s", stateRaw)
	}
}

func extractPDFText(path string) (string, error) {
	f, r, err := pdf.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	plain, err := r.GetPlainText()
	if err != nil {
		return "", err
	}

	b, err := io.ReadAll(plain)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func normalizeText(s string) string {
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\t", " ")
	return strings.Join(strings.Fields(s), " ")
}

type lineReader struct {
	lines   []string
	current []byte
}

func newLineReader(lines []string) *lineReader {
	cloned := make([]string, len(lines))
	copy(cloned, lines)
	return &lineReader{lines: cloned}
}

func (r *lineReader) Read(p []byte) (int, error) {
	if len(r.current) == 0 {
		if len(r.lines) == 0 {
			return 0, io.EOF
		}
		r.current = []byte(r.lines[0] + "\n")
		r.lines = r.lines[1:]
	}

	n := copy(p, r.current)
	r.current = r.current[n:]
	return n, nil
}
