// Package money represents amounts of money as integer minor units
// and performs exact arithmetic on them.
package money

import (
	"cmp"
	"errors"
	"math"
	"math/bits"
	"slices"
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

	// ErrInvalidMoney is returned when an operation is given the zero
	// value of [Money], which has no currency.
	ErrInvalidMoney = errors.New("invalid money")

	// ErrTooFewParts is returned when money is split into fewer than
	// one part.
	ErrTooFewParts = errors.New("fewer than one part")

	// ErrTooManyParts is returned when money is split into more parts
	// than [MaxParts].
	ErrTooManyParts = errors.New("too many parts")

	// ErrOverflowWeightSum is returned when the sum of weights is
	// outside the range of int64.
	ErrOverflowWeightSum = errors.New("weights sum overflowed")

	// ErrNegativeWeight is returned when a negative number is given as a weight.
	// Weights are fractions of a whole so they must always be non-negative integers.
	ErrNegativeWeight = errors.New("negative weight")

	// ErrZeroWeightSum is returned when the sum of weights is zero.
	ErrZeroWeightSum = errors.New("weights sum up to zero")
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
	// valid, and operations on it return [ErrInvalidMoney]; create one
	// with [NewMoney].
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

// validate returns [ErrInvalidMoney] if m has no currency. Outside this
// package only the zero value can lack one, since [NewMoney] rejects
// unknown codes.
func (m Money) validate() error {
	if m.currency == "" {
		return ErrInvalidMoney
	}

	return nil
}

// validateSameCurrency returns [ErrInvalidMoney] if m or o has no
// currency, and [ErrCurrencyMismatch] if they are in different currencies.
func validateSameCurrency(m, o Money) error {
	if err := m.validate(); err != nil {
		return err
	}

	if err := o.validate(); err != nil {
		return err
	}

	if m.currency != o.currency {
		return ErrCurrencyMismatch
	}

	return nil
}

// Add returns m + o. It returns [ErrCurrencyMismatch] if m and o are in
// different currencies, and [ErrOverflow] if the result does not fit in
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

	return Money{m.amount + o.amount, m.currency}, nil
}

// Subtract returns m - o. It returns [ErrCurrencyMismatch] if m and o are
// in different currencies, and [ErrOverflow] if the result does not fit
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

	return Money{m.amount - o.amount, m.currency}, nil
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
	if err := m.validate(); err != nil {
		return nil, err
	}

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

type moneyWithRem struct {
	mo  Money
	idx int
	w   int64
	rem int64
}

// ratioOf returns the quotient and remainder of t*f/o.
// It returns 0 when o, f or t is 0.
// f and o must not be negative, and f must not exceed o.
func ratioOf(t, f, o int64) (int64, int64) {
	if o == 0 || f == 0 || t == 0 {
		return 0, 0
	}

	sign := 1
	var ut uint64
	uf := uint64(f)
	uo := uint64(o)
	if t < 0 {
		// For math.MinInt64, -t overflows and wraps back to math.MinInt64,
		// whose uint64 conversion is 1<<63: the correct magnitude. The
		// signed result in the return relies on the same wraparound when
		// quot is 1<<63. Both are deliberate.
		ut = uint64(-t)
		sign = -1
	} else {
		ut = uint64(t)
	}

	hi, lo := bits.Mul64(ut, uf)
	quot, rem := bits.Div64(hi, lo, uo)

	return int64(quot) * int64(sign), int64(rem) * int64(sign)
}

func abs[T int | int64](x T) T {
	if x < 0 {
		return -x
	}

	return x
}

// WeightedSplit divides m into len(ws) parts in proportion to the
// weights ws. The parts sum to m exactly and are returned in the same
// order as ws.
//
// Each part first gets its share, rounded toward zero. The leftover r minor
// units are then given out one at a time, away from zero, to the r parts
// with the largest remainders by size. A tie goes to the larger weight, then
// to the earlier part. A zero weight always gets a zero part.
//
// It returns [ErrTooFewParts] when ws is empty, [ErrTooManyParts] when
// len(ws) > [MaxParts], [ErrNegativeWeight] when any weight is negative,
// [ErrOverflowWeightSum] when the sum of ws overflows int64, and
// [ErrZeroWeightSum] when the weights sum to zero.
func (m Money) WeightedSplit(ws []int64) ([]Money, error) {
	if err := m.validate(); err != nil {
		return nil, err
	}

	if len(ws) < 1 {
		return nil, ErrTooFewParts
	}

	if len(ws) > MaxParts {
		return nil, ErrTooManyParts
	}

	var summedWs int64
	for _, w := range ws {
		if w < 0 {
			return nil, ErrNegativeWeight
		}
		if summedWs > (math.MaxInt64 - w) {
			return nil, ErrOverflowWeightSum
		}
		summedWs += w
	}

	if summedWs == 0 {
		return nil, ErrZeroWeightSum
	}

	msWithRem := make([]moneyWithRem, 0, len(ws))

	var summedAmounts int64
	for i, w := range ws {
		amount, r := ratioOf(m.amount, w, summedWs)
		summedAmounts += amount
		nm := Money{amount, m.currency}
		mWithRem := moneyWithRem{
			mo: nm, idx: i, w: w, rem: r,
		}

		msWithRem = append(msWithRem, mWithRem)
	}

	rem := m.amount - summedAmounts

	slices.SortFunc(msWithRem, func(a, b moneyWithRem) int {
		if a.rem != b.rem {
			return cmp.Compare(abs(b.rem), abs(a.rem))
		}

		if a.w != b.w {
			return cmp.Compare(b.w, a.w)
		}

		return cmp.Compare(a.idx, b.idx)
	})

	i := 0
	for rem != 0 {
		if rem > 0 {
			msWithRem[i].mo.amount++
			rem--
		} else {
			msWithRem[i].mo.amount--
			rem++
		}

		i++
	}

	res := make([]Money, len(ws))
	for _, x := range msWithRem {
		res[x.idx] = x.mo
	}

	return res, nil
}
