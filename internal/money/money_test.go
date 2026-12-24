package money

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"math/big"
	"reflect"
	"slices"
	"testing"

	"pgregory.net/rapid"
)

// currencies is a list of all the available currency codes
var currencies = slices.Sorted(maps.Keys(currencyTable))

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
		a, b, want Money
		wantErr    error
	}{
		{Money{300, "USD"}, Money{5000, "USD"}, Money{5300, "USD"}, nil},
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

// binaryOps lists every method that takes a second Money.
var binaryOps = []struct {
	name string
	run  func(a, b Money) error
}{
	{
		name: "Add",
		run: func(a, b Money) error {
			_, err := a.Add(b)
			return err
		},
	},
	{
		name: "Subtract",
		run: func(a, b Money) error {
			_, err := a.Subtract(b)
			return err
		},
	},
	{
		name: "Compare",
		run: func(a, b Money) error {
			_, err := a.Compare(b)
			return err
		},
	},
	{
		name: "Equal",
		run: func(a, b Money) error {
			_, err := a.Equal(b)
			return err
		},
	},
	{
		name: "GreaterThan",
		run: func(a, b Money) error {
			_, err := a.GreaterThan(b)
			return err
		},
	},
	{
		name: "LessThan",
		run: func(a, b Money) error {
			_, err := a.LessThan(b)
			return err
		},
	},
}

func TestMoney_CurrencyMismatch(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		a := Money{rapid.Int64().Draw(t, "amount a"), rapid.SampledFrom(currencies).Draw(t, "currency a")}
		rest := slices.DeleteFunc(slices.Clone(currencies), func(s CurrencyCode) bool {
			return s == a.currency
		})
		b := Money{rapid.Int64().Draw(t, "amount b"), rapid.SampledFrom(rest).Draw(t, "currency b")}

		for _, op := range binaryOps {
			err := op.run(a, b)
			if !errors.Is(err, ErrCurrencyMismatch) {
				t.Fatalf("%v.%s(%v) failed, want %v, got %v", a, op.name, b, ErrCurrencyMismatch, err)
			}
		}
	})
}

func TestMoney_ZeroValue(t *testing.T) {
	valid := Money{10, "USD"}
	tests := []struct {
		name string
		a, b Money
	}{
		{"left", Money{}, valid},
		{"right", valid, Money{}},
		{"both", Money{}, Money{}},
	}

	for _, op := range binaryOps {
		for _, c := range tests {
			t.Run(op.name+" "+c.name, func(t *testing.T) {
				if err := op.run(c.a, c.b); !errors.Is(err, ErrInvalidMoney) {
					t.Errorf("%v.%s(%v) failed, want %v, got %v", c.a, op.name, c.b, ErrInvalidMoney, err)
				}
			})
		}
	}
}

func TestMoney_Add_Commutative(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		curr := rapid.SampledFrom(currencies).Draw(t, "currency")

		a := Money{rapid.Int64().Draw(t, "amount a"), curr}
		b := Money{rapid.Int64().Draw(t, "amount b"), curr}
		aAddB, aAddBErr := a.Add(b)
		bAddA, bAddAErr := b.Add(a)
		if !errors.Is(aAddBErr, bAddAErr) {
			t.Fatalf("%v.Add(%v) and %v.Add(%v) have different errors: %v and %v respectively", a, b, b, a, aAddBErr, bAddAErr)
		}

		if aAddBErr != nil {
			return
		}

		if aAddB.amount != bAddA.amount {
			t.Fatalf("%v.Add(%v) and %v.Add(%v) are not equal: %v and %v respectively", a, b, b, a, aAddB, bAddA)
		}
	})
}

func TestMoney_Add_Oracle(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		curr := rapid.SampledFrom(currencies).Draw(t, "currency")
		a := Money{rapid.Int64().Draw(t, "amount a"), curr}
		b := Money{rapid.Int64().Draw(t, "amount b"), curr}

		bigA := big.NewInt(a.amount)
		bigB := big.NewInt(b.amount)
		oracleRes := new(big.Int).Add(bigA, bigB)

		sum, err := a.Add(b)
		if !oracleRes.IsInt64() {
			if !errors.Is(err, ErrOverflow) {
				t.Fatalf("%v.Add(%v) failed, want %v, got %v", a, b, ErrOverflow, err)
			}

			return
		}

		if err != nil {
			t.Fatalf("%v.Add(%v) failed, want %v, got %v", a, b, oracleRes.Int64(), err)
		}

		if sum.amount != oracleRes.Int64() {
			t.Fatalf("%v.Add(%v) failed, want %v, got %v", a, b, oracleRes.Int64(), sum.amount)
		}

		if sum.currency != curr {
			t.Fatalf("%v.Add(%v) failed with wrong currency, want %v, got %v", a, b, curr, sum.currency)
		}
	})
}

func TestMoney_Subtract(t *testing.T) {
	tests := []struct {
		a, b, want Money
		wantErr    error
	}{
		{Money{4300, "EUR"}, Money{7000, "EUR"}, Money{-2700, "EUR"}, nil},
		{Money{3456, "GHS"}, Money{874, "GHS"}, Money{2582, "GHS"}, nil},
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

func TestMoney_Subtract_Oracle(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		curr := rapid.SampledFrom(currencies).Draw(t, "currency")
		a := Money{rapid.Int64().Draw(t, "a amount"), curr}
		b := Money{rapid.Int64().Draw(t, "b amount"), curr}

		bigA := big.NewInt(a.amount)
		bigB := big.NewInt(b.amount)
		oracleRes := new(big.Int).Sub(bigA, bigB)

		res, err := a.Subtract(b)

		if !oracleRes.IsInt64() {
			if !errors.Is(err, ErrOverflow) {
				t.Fatalf("%v.Subtract(%v) failed, want %v, got %v", a, b, ErrOverflow, err)
			}

			return
		}

		if err != nil {
			t.Fatalf("%v.Subtract(%v) failed, want %v got %v", a, b, oracleRes.Int64(), err)
		}

		if res.amount != oracleRes.Int64() {
			t.Fatalf("%v.Subtract(%v) failed, want %v got %v", a, b, oracleRes.Int64(), res.amount)
		}

		if res.currency != curr {
			t.Fatalf("%v.Subtract(%v) failed with wrong currency, want %v got %v", a, b, curr, res.currency)
		}
	})
}

func TestMoney_Compare(t *testing.T) {
	tests := []struct {
		a, b                                     Money
		wantCompare                              int
		wantEqual, wantGreaterThan, wantLessThan bool
		wantErr                                  error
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
		{Money{1000, "KWD"}, 1000, slices.Repeat([]Money{{1, "KWD"}}, 1000), nil},
		{Money{100, "USD"}, 3, []Money{{34, "USD"}, {33, "USD"}, {33, "USD"}}, nil},
		{Money{-100, "USD"}, 3, []Money{{-34, "USD"}, {-33, "USD"}, {-33, "USD"}}, nil},
		{Money{200, "USD"}, 4, []Money{{50, "USD"}, {50, "USD"}, {50, "USD"}, {50, "USD"}}, nil},
		{Money{103, "USD"}, 5, []Money{{21, "USD"}, {21, "USD"}, {21, "USD"}, {20, "USD"}, {20, "USD"}}, nil},
		{Money{10, "NGN"}, 1, []Money{{10, "NGN"}}, nil},
		{Money{0, "GHS"}, 3, []Money{{0, "GHS"}, {0, "GHS"}, {0, "GHS"}}, nil},
		{Money{2, "GHS"}, 3, []Money{{1, "GHS"}, {1, "GHS"}, {0, "GHS"}}, nil},
		{Money{-3, "GHS"}, 4, []Money{{-1, "GHS"}, {-1, "GHS"}, {-1, "GHS"}, {0, "GHS"}}, nil},
		{Money{}, 3, nil, ErrInvalidMoney},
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

func TestMoney_Split_Properties(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		m := Money{
			rapid.Int64().Draw(t, "amount"),
			rapid.SampledFrom(currencies).Draw(t, "currency"),
		}
		p := rapid.IntRange(1, MaxParts).Draw(t, "p")

		ms, err := m.Split(p)

		if err != nil {
			t.Fatalf("%v.Split(%d) failed with unexpected error %v", m, p, err)
		}

		if len(ms) != p {
			t.Fatalf("%v.Split(%d) failed, want %d parts, got %d", m, p, p, len(ms))
		}

		truncSplit := m.amount / int64(p)

		var sum int64

		for i, mo := range ms {
			if mo.currency != m.currency {
				t.Fatalf("%v.Split(%d) failed, found part with wrong currency, want %s got %s", m, p, m.currency, mo.currency)
			}

			if i > 0 && (abs(mo.amount) > abs(ms[i-1].amount)) {
				t.Fatalf("%v.Split(%d) failed, found part with greater split than previous part, want less than or equal to %d, got %d", m, p, ms[i-1].amount, mo.amount)
			}

			if !isFairPart(m.amount, mo.amount, truncSplit) {
				t.Fatalf("%v.Split(%d) failed, found part that is not fair split, got %d", m, p, mo.amount)
			}

			sum += mo.amount
		}

		if sum != m.amount {
			t.Fatalf("%v.Split(%d) failed, wrong sum of parts, want %d, got %d", m, p, m.amount, sum)
		}
	})
}

func TestMoney_WeightedSplit(t *testing.T) {
	tests := []struct {
		m       Money
		ws      []int64
		want    []Money
		wantErr error
	}{
		// Exact shares, no leftover.
		{Money{10, "USD"}, []int64{1, 2, 2}, []Money{{2, "USD"}, {4, "USD"}, {4, "USD"}}, nil},
		{Money{1000, "GBP"}, []int64{50, 30, 20}, []Money{{500, "GBP"}, {300, "GBP"}, {200, "GBP"}}, nil},

		// Leftover goes to the largest remainder.
		{Money{10, "EUR"}, []int64{0, 1, 2}, []Money{{0, "EUR"}, {3, "EUR"}, {7, "EUR"}}, nil},

		// Ties: equal remainder goes to the larger weight, then the earlier part.
		{Money{2, "EUR"}, []int64{1, 3}, []Money{{0, "EUR"}, {2, "EUR"}}, nil},
		{Money{100, "USD"}, []int64{1, 1, 1}, []Money{{34, "USD"}, {33, "USD"}, {33, "USD"}}, nil},

		// Negative amounts: leftover goes away from zero.
		{Money{-100, "USD"}, []int64{1, 1, 1}, []Money{{-34, "USD"}, {-33, "USD"}, {-33, "USD"}}, nil},
		{Money{-7, "NGN"}, []int64{3, 0, 5, 1}, []Money{{-2, "NGN"}, {0, "NGN"}, {-4, "NGN"}, {-1, "NGN"}}, nil},

		// Small and degenerate amounts.
		{Money{7, "GHS"}, []int64{5}, []Money{{7, "GHS"}}, nil},
		{Money{0, "GHS"}, []int64{1, 2}, []Money{{0, "GHS"}, {0, "GHS"}}, nil},
		{Money{1, "GHS"}, []int64{1, 1, 1}, []Money{{1, "GHS"}, {0, "GHS"}, {0, "GHS"}}, nil},

		// Extremes: t*w overflows int64 without the 128-bit intermediate.
		{Money{math.MinInt64, "KWD"}, []int64{1}, []Money{{math.MinInt64, "KWD"}}, nil},
		{Money{math.MinInt64, "KWD"}, []int64{1, 1}, []Money{{math.MinInt64 / 2, "KWD"}, {math.MinInt64 / 2, "KWD"}}, nil},
		{Money{math.MaxInt64, "JPY"}, []int64{2, 3, 7}, []Money{{1537228672809129301, "JPY"}, {2305843009213693952, "JPY"}, {5380300354831952554, "JPY"}}, nil},
		{Money{10, "JPY"}, []int64{math.MaxInt64 - 1, 1}, []Money{{10, "JPY"}, {0, "JPY"}}, nil},

		// Errors.
		{Money{}, []int64{1, 2}, nil, ErrInvalidMoney},
		{Money{10, "USD"}, nil, nil, ErrTooFewParts},
		{Money{10, "USD"}, []int64{}, nil, ErrTooFewParts},
		{Money{10, "USD"}, make([]int64, MaxParts+1), nil, ErrTooManyParts},

		// Boundary: exactly MaxParts weights is allowed.
		{Money{MaxParts, "USD"}, slices.Repeat([]int64{1}, MaxParts), slices.Repeat([]Money{{1, "USD"}}, MaxParts), nil},
		{Money{10, "USD"}, []int64{1, -1}, nil, ErrNegativeWeight},
		{Money{10, "USD"}, []int64{math.MaxInt64, 1}, nil, ErrOverflowWeightSum},
		{Money{10, "USD"}, []int64{0, 0}, nil, ErrZeroWeightSum},
	}

	for _, c := range tests {
		t.Run(fmt.Sprintf("%v.WeightedSplit(%v)", c.m, c.ws), func(t *testing.T) {
			got, err := c.m.WeightedSplit(c.ws)
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("%v.WeightedSplit(%v) failed with unexpected error %v, want %v", c.m, c.ws, err, c.wantErr)
			}

			if err != nil {
				return
			}

			if len(got) != len(c.ws) {
				t.Fatalf("%v.WeightedSplit(%v) failed, got %d parts, it should have %d parts", c.m, c.ws, len(got), len(c.ws))
			}

			var totalWeight int64
			for _, w := range c.ws {
				totalWeight += w
			}

			total := Money{0, c.m.currency}
			for i, p := range got {
				q, _ := ratioOf(c.m.amount, c.ws[i], totalWeight)
				if !isFairPart(c.m.amount, p.amount, q) {
					t.Errorf("%v.WeightedSplit(%v) failed, %v is not a fair part", c.m, c.ws, p)
				}

				var addErr error
				total, addErr = total.Add(p)
				if addErr != nil {
					t.Fatalf("%v.WeightedSplit(%v) failed with unexpected error: %v", c.m, c.ws, addErr)
				}
			}

			if total.amount != c.m.amount {
				t.Fatalf("%v.WeightedSplit(%v) failed, sum of parts got %d, want %d", c.m, c.ws, total.amount, c.m.amount)
			}

			if !slices.Equal(c.want, got) {
				t.Errorf("%v.WeightedSplit(%v) failed, got %v, want %v", c.m, c.ws, got, c.want)
			}
		})
	}
}

func TestMoney_WeightedSplit_Properties(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		m := Money{
			rapid.Int64().Draw(t, "amount"),
			rapid.SampledFrom(currencies).Draw(t, "currency"),
		}
		// Capping each weight keeps the sum of weights within int64.
		ws := rapid.SliceOfN(rapid.Int64Range(0, math.MaxInt64/MaxParts), 1, MaxParts).
			Filter(func(ws []int64) bool {
				return slices.Max(ws) > 0
			}).Draw(t, "ws")

		ms, err := m.WeightedSplit(ws)

		if err != nil {
			t.Fatalf("%v.WeightedSplit(%v) failed with unexpected error %v", m, ws, err)
		}

		if len(ms) != len(ws) {
			t.Fatalf("%v.WeightedSplit(%v) failed, want %d parts, got %d", m, ws, len(ws), len(ms))
		}

		var sum int64

		var totalWeight int64
		for _, w := range ws {
			totalWeight += w
		}

		for i, mo := range ms {
			if mo.currency != m.currency {
				t.Fatalf("%v.WeightedSplit(%v) failed, found part with wrong currency, want %s got %s", m, ws, m.currency, mo.currency)
			}

			product := new(big.Int).Mul(big.NewInt(ws[i]), big.NewInt(m.amount))
			truncSplit := new(big.Int).Quo(product, big.NewInt(totalWeight))

			if !isFairPart(m.amount, mo.amount, truncSplit.Int64()) {
				t.Fatalf("%v.WeightedSplit(%v) failed, found part that is not a fair split, got %d", m, ws, mo.amount)
			}

			sum += mo.amount
		}

		if sum != m.amount {
			t.Fatalf("%v.WeightedSplit(%v) failed, wrong sum of parts, want %d, got %d", m, ws, m.amount, sum)
		}
	})
}
