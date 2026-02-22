package main

import (
	"fmt"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v3"
)

type InvoiceState struct {
	LastInvoiceNumber int `yaml:"last_invoice_number"`
}

func LoadInvoiceState(path string) (InvoiceState, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return InvoiceState{LastInvoiceNumber: 1}, nil
		}
		return InvoiceState{}, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	dec := yaml.NewDecoder(f)
	dec.KnownFields(true)

	var state InvoiceState
	if err := dec.Decode(&state); err != nil {
		return InvoiceState{}, fmt.Errorf("decode %s: %w", path, err)
	}
	if state.LastInvoiceNumber < 1 {
		return InvoiceState{}, fmt.Errorf("%s: last_invoice_number must be >= 1", path)
	}

	return state, nil
}

func SaveInvoiceState(path string, state InvoiceState) error {
	if state.LastInvoiceNumber < 1 {
		return fmt.Errorf("last_invoice_number must be >= 1")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create state directory: %w", err)
	}

	b, err := yaml.Marshal(state)
	if err != nil {
		return fmt.Errorf("marshal state: %w", err)
	}

	if err := os.WriteFile(path, b, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}

	return nil
}
