package main

import (
	"fmt"
	"time"

	"github.com/shopspring/decimal"
)

var nowFunc = time.Now

func timeLocation(name string) (*time.Location, error) {
	loc, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf("load timezone %q: %w", name, err)
	}
	return loc, nil
}

func decimalZero() decimal.Decimal {
	return decimal.Zero
}
