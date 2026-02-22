# Invoice CLI

Simple Go CLI to generate Australian contractor tax invoices as PDFs.

## Features

- Interactive `invoice generate` flow.
- Loads static data from `data.yml`.
- Auto-increments invoice number via `.invoice-state.yml`.
- Calculates GST (10%) and totals from hours and rate.
- Outputs PDF with filename including your name.
- Includes E2E test that extracts PDF text and verifies required fields.

## Requirements

- Go 1.25+

## Setup

```bash
go mod download
cp data.example.yml data.yml
```

## Run

```bash
go run . generate
```

Optional flags:

```bash
go run . generate --data data.yml --state .invoice-state.yml
```

You can also build a binary:

```bash
go build -o invoice .
./invoice generate
```

## Data File (`data.yml`)

Start by copying the example:

```bash
cp data.example.yml data.yml
```

```yaml
contractor:
  name: Example Contractor
  abn: 12 345 678 901
  email: contractor@example.com
  phone: +61 400 000 000
  address: 1 Example St, Sydney NSW 2000

recipient:
  company_name: Example Client Pty Ltd
  contact_name: Example Contact
  abn: 10 987 654 321
  address: 99 Client Rd, Sydney NSW 2000

payment:
  account_name: Example Contractor
  bsb: 111-222
  account_number: 12345678
  reference_prefix: INV

defaults:
  hourly_rate_ex_gst: 100.00
  issue_date_timezone: Australia/Sydney
  output_dir: invoices
  payment_terms_days: 14
```

Validation is strict: unknown keys fail, and required fields must be present.

## Invoice Number State

State is stored in `.invoice-state.yml`:

```yaml
last_invoice_number: 1
```

If the file does not exist, it starts at `1`.
Next generated invoice uses `last_invoice_number + 1` (for example, `00002`), and state is updated after successful PDF generation.

## Output File

Output filename format:

```text
invoices/<your-name>-INV-<invoice-number>-<issue-date>.pdf
```

Example:

```text
invoices/example-contractor-INV-00002-2026-02-21.pdf
```

## Test

Run all tests:

```bash
go test ./...
```

E2E test coverage includes:

- Running the interactive generation path.
- Creating a PDF from mock data.
- Reading PDF text and asserting key invoice fields are present.
- Verifying invoice state increment.
