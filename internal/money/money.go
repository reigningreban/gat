// Package money represents amounts of money as integer minor units
// and performs exact arithmetic on them.
package money

import (
	"errors"
	"math"
)

// Errors returned by this package.
var (
	// ErrCurrencyMismatch is returned when an operation combines
	// amounts in different currencies.
	ErrCurrencyMismatch = errors.New("mismatched currencies")

	// ErrOverflow is returned when a result falls outside the range
	// of an int64.
	ErrOverflow = errors.New("value overflowed")

	// ErrUnknownCurrency is returned when a currency code is not
	// recognised.
	ErrUnknownCurrency = errors.New("unknown currency")
)

type (
	// CurrencyCode is an ISO 4217 alphabetic code, such as "GBP".
	CurrencyCode string

	// Currency describes a currency. Exponent is the number of minor
	// units in one major unit, as a power of ten: 2 for GBP (100
	// pence), 0 for JPY.
	Currency struct {
		Code     CurrencyCode
		Symbol   string
		Exponent uint8
	}

	// Money is an amount in a single currency, held as a whole number
	// of minor units, so 1050 in GBP is £10.50. The zero value is not
	// valid; create one with NewMoney.
	Money struct {
		amount   int64
		currency CurrencyCode
	}
)

// currencyTable lists the supported currencies by code. It is a
// placeholder until currency data is loaded from ISO 4217 at startup.
var currencyTable = map[CurrencyCode]Currency{
	"GBP": {
		"GBP", "£", 2,
	},
	"USD": {
		"USD", "$", 2,
	},
	"EUR": {
		"EUR", "€", 2,
	},
	"JPY": {
		"JPY", "¥", 0,
	},
	"KWD": {
		"KWD", "KWD", 3,
	},
	"GHS": {
		"GHS", "GHS", 2,
	},
	"NGN": {
		"NGN", "₦", 2,
	},
}

// getCurrency returns the currency for code, or ErrUnknownCurrency if
// the code is not in the table.
func getCurrency(code CurrencyCode) (Currency, error) {
	currency, ok := currencyTable[code]
	if !ok {
		return Currency{}, ErrUnknownCurrency
	}

	return currency, nil
}

// NewMoney returns an amount of money in the given currency. The amount
// is in minor units. It returns ErrUnknownCurrency if the currency is
// not supported.
func NewMoney(amount int64, currency CurrencyCode) (Money, error) {
	c, err := getCurrency(currency)
	if err != nil {
		return Money{}, err
	}

	money := Money{amount, c.Code}

	return money, nil
}

// validateMoneyOperationParams returns ErrCurrencyMismatch if a and b
// are in different currencies.
func validateMoneyOperationParams(a, b Money) error {
	if a.currency != b.currency {
		return ErrCurrencyMismatch
	}

	return nil
}

// Add returns a + b. It returns ErrCurrencyMismatch if a and b are in
// different currencies, and ErrOverflow if the result does not fit in
// an int64.
func Add(a, b Money) (Money, error) {
	err := validateMoneyOperationParams(a, b)
	if err != nil {
		return Money{}, err
	}

	if b.amount > 0 && a.amount > math.MaxInt64-b.amount {
		return Money{}, ErrOverflow
	}

	if b.amount < 0 && a.amount < math.MinInt64-b.amount {
		return Money{}, ErrOverflow
	}

	return NewMoney(a.amount+b.amount, a.currency)
}

// Subtract returns a - b. It returns ErrCurrencyMismatch if a and b are
// in different currencies, and ErrOverflow if the result does not fit
// in an int64.
func Subtract(a, b Money) (Money, error) {
	err := validateMoneyOperationParams(a, b)
	if err != nil {
		return Money{}, err
	}

	if b.amount < 0 && a.amount > math.MaxInt64+b.amount {
		return Money{}, ErrOverflow
	}

	if b.amount > 0 && a.amount < math.MinInt64+b.amount {
		return Money{}, ErrOverflow
	}

	return NewMoney(a.amount-b.amount, a.currency)
}
