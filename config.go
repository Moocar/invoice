package main

import (
	"fmt"
	"net/mail"
	"os"
	"regexp"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

var (
	reInvoiceNumber = regexp.MustCompile(`^[0-9]+$`)
	reDigitsOnly    = regexp.MustCompile(`^[0-9]+$`)
)

type Config struct {
	Contractor ContractorConfig `yaml:"contractor"`
	Recipient  RecipientConfig  `yaml:"recipient"`
	Payment    PaymentConfig    `yaml:"payment"`
	Defaults   DefaultsConfig   `yaml:"defaults"`
}

type ContractorConfig struct {
	Name      string `yaml:"name"`
	ABN       string `yaml:"abn"`
	ABNLegacy string `yaml:"ABN"`
	Email     string `yaml:"email"`
	Phone     string `yaml:"phone"`
	Address   string `yaml:"address"`
}

type RecipientConfig struct {
	CompanyName string `yaml:"company_name"`
	ContactName string `yaml:"contact_name"`
	ABN         string `yaml:"abn"`
	ABNLegacy   string `yaml:"ABN"`
	Address     string `yaml:"address"`
}

type PaymentConfig struct {
	AccountName         string `yaml:"account_name"`
	BSB                 string `yaml:"bsb"`
	AccountNumber       string `yaml:"account_number"`
	AccountNumberLegacy string `yaml:"account-number"`
	ReferencePrefix     string `yaml:"reference_prefix"`
}

type DefaultsConfig struct {
	HourlyRateExGST   YAMLScalarString `yaml:"hourly_rate_ex_gst"`
	IssueDateTimeZone string           `yaml:"issue_date_timezone"`
	OutputDir         string           `yaml:"output_dir"`
	PaymentTermsDays  int              `yaml:"payment_terms_days"`
}

type YAMLScalarString string

func (s *YAMLScalarString) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.ScalarNode {
		return fmt.Errorf("expected scalar, got kind %d", node.Kind)
	}
	*s = YAMLScalarString(strings.TrimSpace(node.Value))
	return nil
}

func (s YAMLScalarString) String() string {
	return string(s)
}

func LoadConfig(path string) (Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	dec := yaml.NewDecoder(f)
	dec.KnownFields(true)

	var cfg Config
	if err := dec.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("decode %s: %w", path, err)
	}

	cfg.normalize()
	cfg.applyDefaults()

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c *Config) normalize() {
	if c.Contractor.ABN == "" {
		c.Contractor.ABN = c.Contractor.ABNLegacy
	}
	if c.Recipient.ABN == "" {
		c.Recipient.ABN = c.Recipient.ABNLegacy
	}
	if c.Payment.AccountNumber == "" {
		c.Payment.AccountNumber = c.Payment.AccountNumberLegacy
	}

	c.Contractor.Name = strings.TrimSpace(c.Contractor.Name)
	c.Contractor.ABN = normalizeDigits(c.Contractor.ABN)
	c.Contractor.Email = strings.TrimSpace(c.Contractor.Email)
	c.Contractor.Phone = strings.TrimSpace(c.Contractor.Phone)
	c.Contractor.Address = strings.TrimSpace(c.Contractor.Address)

	c.Recipient.CompanyName = strings.TrimSpace(c.Recipient.CompanyName)
	c.Recipient.ContactName = strings.TrimSpace(c.Recipient.ContactName)
	c.Recipient.ABN = normalizeDigits(c.Recipient.ABN)
	c.Recipient.Address = strings.TrimSpace(c.Recipient.Address)

	c.Payment.AccountName = strings.TrimSpace(c.Payment.AccountName)
	c.Payment.BSB = normalizeDigits(c.Payment.BSB)
	c.Payment.AccountNumber = normalizeDigits(c.Payment.AccountNumber)
	c.Payment.ReferencePrefix = strings.TrimSpace(c.Payment.ReferencePrefix)

	c.Defaults.HourlyRateExGST = YAMLScalarString(strings.TrimSpace(c.Defaults.HourlyRateExGST.String()))
	c.Defaults.IssueDateTimeZone = strings.TrimSpace(c.Defaults.IssueDateTimeZone)
	c.Defaults.OutputDir = strings.TrimSpace(c.Defaults.OutputDir)
}

func (c *Config) applyDefaults() {
	if c.Defaults.HourlyRateExGST == "" {
		c.Defaults.HourlyRateExGST = "150.00"
	}
	if c.Defaults.IssueDateTimeZone == "" {
		c.Defaults.IssueDateTimeZone = "Australia/Sydney"
	}
	if c.Defaults.OutputDir == "" {
		c.Defaults.OutputDir = "invoices"
	}
	if c.Defaults.PaymentTermsDays == 0 {
		c.Defaults.PaymentTermsDays = 14
	}
}

func (c Config) Validate() error {
	var errs []string

	require := func(field, value string) {
		if strings.TrimSpace(value) == "" {
			errs = append(errs, fmt.Sprintf("%s is required", field))
		}
	}

	require("contractor.name", c.Contractor.Name)
	require("contractor.abn", c.Contractor.ABN)
	require("contractor.email", c.Contractor.Email)
	require("contractor.phone", c.Contractor.Phone)
	require("contractor.address", c.Contractor.Address)

	require("recipient.company_name", c.Recipient.CompanyName)
	require("recipient.contact_name", c.Recipient.ContactName)
	require("recipient.abn", c.Recipient.ABN)
	require("recipient.address", c.Recipient.Address)

	require("payment.account_name", c.Payment.AccountName)
	require("payment.bsb", c.Payment.BSB)
	require("payment.account_number", c.Payment.AccountNumber)

	if _, err := mail.ParseAddress(c.Contractor.Email); err != nil {
		errs = append(errs, "contractor.email must be a valid email")
	}
	if len(c.Contractor.ABN) != 11 || !reDigitsOnly.MatchString(c.Contractor.ABN) {
		errs = append(errs, "contractor.abn must contain exactly 11 digits")
	}
	if len(c.Recipient.ABN) != 11 || !reDigitsOnly.MatchString(c.Recipient.ABN) {
		errs = append(errs, "recipient.abn must contain exactly 11 digits")
	}
	if len(c.Payment.BSB) != 6 || !reDigitsOnly.MatchString(c.Payment.BSB) {
		errs = append(errs, "payment.bsb must contain exactly 6 digits")
	}
	if l := len(c.Payment.AccountNumber); l < 6 || l > 10 || !reDigitsOnly.MatchString(c.Payment.AccountNumber) {
		errs = append(errs, "payment.account_number must contain 6 to 10 digits")
	}
	if _, err := parseDecimal(c.Defaults.HourlyRateExGST.String()); err != nil {
		errs = append(errs, "defaults.hourly_rate_ex_gst must be a valid decimal")
	}
	if c.Defaults.PaymentTermsDays < 0 {
		errs = append(errs, "defaults.payment_terms_days must be >= 0")
	}
	if _, err := time.LoadLocation(c.Defaults.IssueDateTimeZone); err != nil {
		errs = append(errs, "defaults.issue_date_timezone must be a valid timezone")
	}

	if len(errs) > 0 {
		return fmt.Errorf("data.yml validation failed:\n- %s", strings.Join(errs, "\n- "))
	}

	return nil
}
