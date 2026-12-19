package money

import (
	"errors"
	"fmt"
	"math"
	"reflect"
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

func TestAdd(t *testing.T) {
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
				got, err := Add(c.a, c.b)
				if !errors.Is(err, c.wantErr) {
					t.Fatalf("Add(%v, %v) failed; unexpected error; want %v; got %v", c.a, c.b, c.wantErr, err)
				}

				if !reflect.DeepEqual(got, c.want) {
					t.Errorf("Add(%v, %v) failed. Want %v got %v", c.a, c.b, c.want, got)
				}
			})
	}
}

func TestSubtract(t *testing.T) {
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
				got, err := Subtract(c.a, c.b)
				if !errors.Is(err, c.wantErr) {
					t.Fatalf("Subtract(%v, %v) failed; unexpected error; want %v; got %v", c.a, c.b, c.wantErr, err)
				}

				if !reflect.DeepEqual(got, c.want) {
					t.Errorf("Subtract(%v, %v) failed. Want %v got %v", c.a, c.b, c.want, got)
				}
			})
	}
}
