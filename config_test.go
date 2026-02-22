package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigSupportsLegacyKeysAndDefaults(t *testing.T) {
	t.Parallel()

	tempDir := t.TempDir()
	cfgPath := filepath.Join(tempDir, "data.yml")
raw := `contractor:
  name: Test Person
  ABN: 12 345 678 901
  email: test@example.com
  phone: +61 412 345 678
  address: 1 Test St, Sydney NSW 2000

recipient:
  company_name: Client Pty Ltd
  contact_name: Client Name
  abn: 10 987 654 321
  address: 2 Client St, Sydney NSW 2000

payment:
  account_name: Test Person
  bsb: 111-222
  account-number: 12345678

defaults:
  hourly_rate_ex_gst: 100.00
  issue_date_timezone: Australia/Sydney
  output_dir: invoices
`
	if err := os.WriteFile(cfgPath, []byte(raw), 0o644); err != nil {
		t.Fatalf("write data file: %v", err)
	}

	cfg, err := LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.Contractor.ABN != "12345678901" {
		t.Fatalf("unexpected contractor ABN: %s", cfg.Contractor.ABN)
	}
	if cfg.Payment.AccountNumber != "12345678" {
		t.Fatalf("unexpected account number: %s", cfg.Payment.AccountNumber)
	}
	if cfg.Defaults.PaymentTermsDays != 14 {
		t.Fatalf("expected default payment terms 14, got %d", cfg.Defaults.PaymentTermsDays)
	}
}
