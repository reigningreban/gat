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

	// ErrTooFewParts is returned when money is split into fewer than
	// one part.
	ErrTooFewParts = errors.New("fewer than one part")

	// ErrTooManyParts is returned when money is split into more parts
	// than [MaxParts].
	ErrTooManyParts = errors.New("too many parts")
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
// placeholder until currency data is loaded from [ISO 4217] at startup.
//
// [ISO 4217]: https://www.iso.org/iso-4217-currency-codes.html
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

// getCurrency returns the currency for code, or [ErrUnknownCurrency] if
// the code is not in the table.
func getCurrency(code CurrencyCode) (Currency, error) {
	currency, ok := currencyTable[code]
	if !ok {
		return Currency{}, ErrUnknownCurrency
	}

	return currency, nil
}

// NewMoney returns an amount of money in the given currency. The amount
// is in minor units. It returns [ErrUnknownCurrency] if the currency is
// not supported.
func NewMoney(amount int64, currency CurrencyCode) (Money, error) {
	c, err := getCurrency(currency)
	if err != nil {
		return Money{}, err
	}

	money := Money{amount, c.Code}

	return money, nil
}

// Amount returns m's amount in minor units, 1050 is £10.50 in GBP.
func (m Money) Amount() int64 {
	return m.amount
}

// Currency returns the currency code of m.
func (m Money) Currency() CurrencyCode {
	return m.currency
}

// validateSameCurrency returns [ErrCurrencyMismatch] if m and o
// are in different currencies.
func validateSameCurrency(m, o Money) error {
	if m.currency != o.currency {
		return ErrCurrencyMismatch
	}

	return nil
}

// Add returns m + o. It returns [ErrCurrencyMismatch] if m and o are in
// different currencies, and ErrOverflow if the result does not fit in
// an int64.
func (m Money) Add(o Money) (Money, error) {
	err := validateSameCurrency(m, o)
	if err != nil {
		return Money{}, err
	}

	if o.amount > 0 && m.amount > math.MaxInt64-o.amount {
		return Money{}, ErrOverflow
	}

	if o.amount < 0 && m.amount < math.MinInt64-o.amount {
		return Money{}, ErrOverflow
	}

	return NewMoney(m.amount+o.amount, m.currency)
}

// Subtract returns m - o. It returns [ErrCurrencyMismatch] if m and o are
// in different currencies, and ErrOverflow if the result does not fit
// in an int64.
func (m Money) Subtract(o Money) (Money, error) {
	err := validateSameCurrency(m, o)
	if err != nil {
		return Money{}, err
	}

	if o.amount < 0 && m.amount > math.MaxInt64+o.amount {
		return Money{}, ErrOverflow
	}

	if o.amount > 0 && m.amount < math.MinInt64+o.amount {
		return Money{}, ErrOverflow
	}

	return NewMoney(m.amount-o.amount, m.currency)
}

// Compare returns -1 if m < o, 0 if m == o, and 1 if m > o.
// It returns [ErrCurrencyMismatch] if m and o are in different currencies.
func (m Money) Compare(o Money) (int, error) {
	err := validateSameCurrency(m, o)
	if err != nil {
		return 0, err
	}

	switch {
	case m.amount < o.amount:
		return -1, nil
	case m.amount > o.amount:
		return 1, nil
	}

	return 0, nil
}

// Equal returns true if m == o, false otherwise. It returns [ErrCurrencyMismatch]
// if m and o are in different currencies.
func (m Money) Equal(o Money) (bool, error) {
	r, err := m.Compare(o)
	if err != nil {
		return false, err
	}

	return r == 0, nil
}

// LessThan returns true if m < o, false otherwise. It returns [ErrCurrencyMismatch]
// if m and o are in different currencies.
func (m Money) LessThan(o Money) (bool, error) {
	r, err := m.Compare(o)
	if err != nil {
		return false, err
	}

	return r < 0, nil
}

// GreaterThan returns true if m > o, false otherwise. It returns [ErrCurrencyMismatch]
// if m and o are in different currencies.
func (m Money) GreaterThan(o Money) (bool, error) {
	r, err := m.Compare(o)
	if err != nil {
		return false, err
	}

	return r > 0, nil
}

// MaxParts is the maximum number of parts Money can be split into.
const MaxParts = 1000

// Split divides m into p fairly. It returns p parts that sum up to m exactly.
// Given a remainder r, the first r parts get one extra minor unit away from zero.
// It returns [ErrTooFewParts] when p < 1 and [ErrTooManyParts] when p > [MaxParts].
func (m Money) Split(p int) ([]Money, error) {
	if p < 1 {
		return nil, ErrTooFewParts
	}

	if p > MaxParts {
		return nil, ErrTooManyParts
	}

	res := make([]Money, 0, p)
	p64 := int64(p)
	rem := m.amount % p64
	quot := m.amount / p64

	for i := 0; i < p; i++ {
		amount := quot
		if rem < 0 {
			amount--
			rem++
		} else if rem > 0 {
			amount++
			rem--
		}

		res = append(res, Money{amount, m.currency})
	}

	return res, nil
}
