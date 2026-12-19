package money

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"testing"
)

func TestNewMoney(t *testing.T) {
	tests := []struct {
		amount   int64
		currency CurrencyCode
		want     Money
		wantErr  error
	}{
		{5, "USD", Money{5, "USD"}, nil},
		{2000, "GBP", Money{2000, "GBP"}, nil},
		{3000000, "NGN", Money{3000000, "NGN"}, nil},
		{-3000, "KWD", Money{-3000, "KWD"}, nil},
		{0, "GHS", Money{0, "GHS"}, nil},
		{20, "XXX", Money{}, ErrUnknownCurrency},
		{-7890, "XYZ", Money{}, ErrUnknownCurrency},
	}

	for _, c := range tests {
		t.Run(fmt.Sprintf("%d %s", c.amount, c.currency), func(t *testing.T) {

			got, err := NewMoney(c.amount, c.currency)

			if !errors.Is(err, c.wantErr) {
				t.Fatalf("NewMoney(%d, %q) has unexpected error: %v", c.amount, c.currency, err)
			}

			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("NewMoney(%d, %q) failed. Want %v got %v", c.amount, c.currency, c.want, got)
			}
		})
	}
}

func TestMoney_Add(t *testing.T) {
	tests := []struct {
		a       Money
		b       Money
		want    Money
		wantErr error
	}{
		{Money{300, "USD"}, Money{5000, "USD"}, Money{5300, "USD"}, nil},
		{Money{1234, "NGN"}, Money{4356, "NGN"}, Money{5590, "NGN"}, nil},
		{Money{1, "GBP"}, Money{-1, "GBP"}, Money{0, "GBP"}, nil},
		{Money{1, "NGN"}, Money{math.MaxInt64 - 1, "NGN"}, Money{math.MaxInt64, "NGN"}, nil},
		{Money{-1, "NGN"}, Money{math.MinInt64 + 1, "NGN"}, Money{math.MinInt64, "NGN"}, nil},
		{Money{10, "JPY"}, Money{4356, "GHS"}, Money{}, ErrCurrencyMismatch},
		{Money{1, "NGN"}, Money{math.MaxInt64, "NGN"}, Money{}, ErrOverflow},
		{Money{-1, "EUR"}, Money{math.MinInt64, "EUR"}, Money{}, ErrOverflow},
	}

	for _, c := range tests {
		t.Run(fmt.Sprintf("%d %s+%d %s", c.a.amount, c.a.currency, c.b.amount, c.b.currency),
			func(t *testing.T) {
				got, err := c.a.Add(c.b)
				if !errors.Is(err, c.wantErr) {
					t.Fatalf("%v.Add(%v) failed; unexpected error; want %v; got %v", c.a, c.b, c.wantErr, err)
				}

				if !reflect.DeepEqual(got, c.want) {
					t.Errorf("%v.Add(%v) failed. Want %v got %v", c.a, c.b, c.want, got)
				}
			})
	}
}

func TestMoney_Subtract(t *testing.T) {
	tests := []struct {
		a       Money
		b       Money
		want    Money
		wantErr error
	}{
		{Money{4300, "EUR"}, Money{7000, "EUR"}, Money{-2700, "EUR"}, nil},
		{Money{3456, "GHS"}, Money{874, "GHS"}, Money{2582, "GHS"}, nil},
		{Money{11, "USD"}, Money{12, "USD"}, Money{-1, "USD"}, nil},
		{Money{math.MaxInt64 - 1, "KWD"}, Money{-1, "KWD"}, Money{math.MaxInt64, "KWD"}, nil},
		{Money{math.MinInt64, "KWD"}, Money{0, "KWD"}, Money{math.MinInt64, "KWD"}, nil},
		{Money{10, "JPY"}, Money{4356, "GHS"}, Money{}, ErrCurrencyMismatch},
		{Money{math.MaxInt64, "KWD"}, Money{-1, "KWD"}, Money{}, ErrOverflow},
		{Money{math.MinInt64, "EUR"}, Money{1, "EUR"}, Money{}, ErrOverflow},
	}

	for _, c := range tests {
		t.Run(fmt.Sprintf("%d %s-%d %s", c.a.amount, c.a.currency, c.b.amount, c.b.currency),
			func(t *testing.T) {
				got, err := c.a.Subtract(c.b)
				if !errors.Is(err, c.wantErr) {
					t.Fatalf("%v.Subtract(%v) failed; unexpected error; want %v; got %v", c.a, c.b, c.wantErr, err)
				}

				if !reflect.DeepEqual(got, c.want) {
					t.Errorf("%v.Subtract(%v) failed. Want %v got %v", c.a, c.b, c.want, got)
				}
			})
	}
}

func TestMoney_Compare(t *testing.T) {
	tests := []struct {
		a               Money
		b               Money
		wantCompare     int
		wantEqual       bool
		wantGreaterThan bool
		wantLessThan    bool
		wantErr         error
	}{
		{Money{4300, "EUR"}, Money{7000, "EUR"}, -1, false, false, true, nil},
		{Money{10, "GBP"}, Money{10, "GBP"}, 0, true, false, false, nil},
		{Money{math.MaxInt64, "USD"}, Money{math.MinInt64, "USD"}, 1, false, true, false, nil},
		{Money{1, "NGN"}, Money{0, "GHS"}, 0, false, false, false, ErrCurrencyMismatch},
		{Money{-150, "KWD"}, Money{-20, "KWD"}, -1, false, false, true, nil},
	}

	for _, c := range tests {
		t.Run(fmt.Sprintf("compare %v to %v", c.a, c.b), func(t *testing.T) {
			// Compare
			gotCompare, errCompare := c.a.Compare(c.b)
			if !errors.Is(errCompare, c.wantErr) {
				t.Fatalf("%v.Compare(%v) failed with unexpected error %v. want %v", c.a, c.b, errCompare, c.wantErr)
			}

			if gotCompare != c.wantCompare {
				t.Errorf("%v.Compare(%v) failed, want %d, got %d", c.a, c.b, c.wantCompare, gotCompare)
			}

			// Equal
			gotEqual, errEqual := c.a.Equal(c.b)
			if !errors.Is(errEqual, c.wantErr) {
				t.Fatalf("%v.Equal(%v) failed with unexpected error %v. want %v", c.a, c.b, errEqual, c.wantErr)
			}

			if gotEqual != c.wantEqual {
				t.Errorf("%v.Equal(%v) failed, want %v, got %v", c.a, c.b, c.wantEqual, gotEqual)
			}

			// GreaterThan
			gotGreater, errGreater := c.a.GreaterThan(c.b)
			if !errors.Is(errGreater, c.wantErr) {
				t.Fatalf("%v.GreaterThan(%v) failed with unexpected error %v. want %v", c.a, c.b, errGreater, c.wantErr)
			}

			if gotGreater != c.wantGreaterThan {
				t.Errorf("%v.GreaterThan(%v) failed, want %v, got %v", c.a, c.b, c.wantGreaterThan, gotGreater)
			}

			// LessThan
			gotLessThan, errLessThan := c.a.LessThan(c.b)
			if !errors.Is(errLessThan, c.wantErr) {
				t.Fatalf("%v.LessThan(%v) failed with unexpected error %v. want %v", c.a, c.b, errLessThan, c.wantErr)
			}

			if gotLessThan != c.wantLessThan {
				t.Errorf("%v.LessThan(%v) failed, want %v, got %v", c.a, c.b, c.wantLessThan, gotLessThan)
			}
		})
	}
}

// isFairPart reports whether v is a fair part of a split whose truncated
// quotient is q: either q itself, or q plus one minor unit away from zero
// in the direction of the sign of a.
func isFairPart(a, v, q int64) bool {
	if a < 0 {
		return v == q || v == q-1
	}

	return v == q || v == q+1
}

func TestMoney_Split(t *testing.T) {
	tests := []struct {
		m       Money
		p       int
		want    []Money
		wantErr error
	}{
		{Money{100, "USD"}, 3, []Money{{34, "USD"}, {33, "USD"}, {33, "USD"}}, nil},
		{Money{-100, "USD"}, 3, []Money{{-34, "USD"}, {-33, "USD"}, {-33, "USD"}}, nil},
		{Money{200, "USD"}, 4, []Money{{50, "USD"}, {50, "USD"}, {50, "USD"}, {50, "USD"}}, nil},
		{Money{103, "USD"}, 5, []Money{{21, "USD"}, {21, "USD"}, {21, "USD"}, {20, "USD"}, {20, "USD"}}, nil},
		{Money{10, "NGN"}, 1, []Money{{10, "NGN"}}, nil},
		{Money{0, "GHS"}, 3, []Money{{0, "GHS"}, {0, "GHS"}, {0, "GHS"}}, nil},
		{Money{2, "GHS"}, 3, []Money{{1, "GHS"}, {1, "GHS"}, {0, "GHS"}}, nil},
		{Money{-3, "GHS"}, 4, []Money{{-1, "GHS"}, {-1, "GHS"}, {-1, "GHS"}, {0, "GHS"}}, nil},
		{Money{100, "GBP"}, 0, nil, ErrTooFewParts},
		{Money{10000, "GBP"}, 1001, nil, ErrTooManyParts},
	}

	for _, c := range tests {
		t.Run(fmt.Sprintf("%v.Split(%d)", c.m, c.p), func(t *testing.T) {
			got, err := c.m.Split(c.p)
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("%v.Split(%d) failed with unexpected error %v, want %v", c.m, c.p, err, c.wantErr)
			}

			if err != nil {
				return
			}

			if len(got) != c.p {
				t.Errorf("%v.Split(%d) failed, got %d parts, want %d", c.m, c.p, len(got), c.p)
			}

			total := Money{0, c.m.currency}
			quot := c.m.amount / int64(c.p)
			for _, p := range got {
				if !isFairPart(c.m.amount, p.amount, quot) {
					t.Errorf("%v.Split(%d) failed, %v is not a fair part", c.m, c.p, p)
				}
				total, _ = total.Add(p)
			}

			if total.amount != c.m.amount {
				t.Fatalf("%v.Split(%d) failed, sum of parts got %d, want %d", c.m, c.p, total.amount, c.m.amount)
			}

			if !slices.Equal(c.want, got) {
				t.Errorf("%v.Split(%d) failed, got %v, want %v", c.m, c.p, got, c.want)
			}
		})
	}
}
