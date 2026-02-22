package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
)

const (
	defaultDataPath  = "data.yml"
	defaultStatePath = ".invoice-state.yml"
)

func run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		printUsage(stderr)
		return errors.New("missing command")
	}

	switch args[0] {
	case "generate":
		return runGenerate(ctx, args[1:], stdin, stdout)
	case "help", "-h", "--help":
		printUsage(stdout)
		return nil
	default:
		printUsage(stderr)
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  invoice generate [--data data.yml] [--state .invoice-state.yml]")
}

func runGenerate(ctx context.Context, args []string, stdin io.Reader, stdout io.Writer) error {
	fs := flag.NewFlagSet("generate", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	dataPath := fs.String("data", defaultDataPath, "Path to YAML data file")
	statePath := fs.String("state", defaultStatePath, "Path to invoice state file")

	if err := fs.Parse(args); err != nil {
		return err
	}

	cfg, err := LoadConfig(*dataPath)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Loaded %s (Contractor: %s, Client: %s)\n\n", *dataPath, cfg.Contractor.Name, cfg.Recipient.CompanyName)

	state, err := LoadInvoiceState(*statePath)
	if err != nil {
		return err
	}

	nextInvoice := state.LastInvoiceNumber + 1
	inputs, err := PromptForInvoiceInputs(ctx, PromptOptions{
		In:            stdin,
		Out:           stdout,
		Config:        cfg,
		InvoiceNumber: formatInvoiceNumber(nextInvoice),
	})
	if err != nil {
		if errors.Is(err, ErrGenerationCancelled) {
			fmt.Fprintln(stdout, "Cancelled. No PDF generated.")
			return nil
		}
		return err
	}

	invoice, err := BuildInvoice(cfg, inputs)
	if err != nil {
		return err
	}

	fileName := buildOutputFilename(cfg.Contractor.Name, invoice.InvoiceNumber, invoice.IssueDate)
	fullOutputPath := filepath.Join(cfg.Defaults.OutputDir, fileName)

	if err := WriteInvoicePDF(invoice, fullOutputPath); err != nil {
		return err
	}

	invoiceNumInt := invoice.InvoiceNumberInt()
	if invoiceNumInt > state.LastInvoiceNumber {
		state.LastInvoiceNumber = invoiceNumInt
		if err := SaveInvoiceState(*statePath, state); err != nil {
			return err
		}
	}

	fmt.Fprintf(stdout, "Created %s\n", fullOutputPath)
	return nil
}
