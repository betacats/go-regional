package money

import (
	"math"
	"testing"

	"github.com/shopspring/decimal"
)

func TestSettlement(t *testing.T) {
	sgd := Currency{Code: "SGD", MinorUnitDigits: 2}
	jpy := Currency{Code: "JPY", MinorUnitDigits: 0}
	one := Currency{Code: "TEST", MinorUnitDigits: 1}
	for _, tc := range []struct {
		c        Currency
		major    string
		exact    bool
		round    int64
		truncate int64
	}{
		{sgd, "0", true, 0, 0},
		{sgd, "12.3400", true, 1234, 1234},
		{sgd, "12.344999999999999999", false, 1234, 1234},
		{sgd, "12.345", false, 1235, 1234},
		{sgd, "0.00001", false, 0, 0},
		{sgd, "90071992547409.93", true, 9007199254740993, 9007199254740993},
		{one, "12.3", true, 1230, 1230},
		{one, "12.35", false, 1240, 1230},
		{jpy, "1234", true, 123400, 123400},
		{jpy, "12.4999", false, 1200, 1200},
		{jpy, "12.50", false, 1300, 1200},
		{jpy, "0.99", false, 100, 0},
	} {
		for _, sign := range []int64{1, -1} {
			x := Centi(decimal.RequireFromString(tc.major)).Mul(decimal.NewFromInt(sign))
			got, err := tc.c.ExactSettlement(x)
			if tc.exact && (err != nil || got != sign*tc.round) || !tc.exact && err != ErrInvalidPrecision {
				t.Errorf("%s exact(%s) = %d, %v", tc.c.Code, x, got, err)
			}
			if got, err := tc.c.RoundSettlement(x); err != nil || got != sign*tc.round {
				t.Errorf("%s round(%s) = %d, %v", tc.c.Code, x, got, err)
			}
			if got, err := tc.c.TruncateSettlement(x); err != nil || got != sign*tc.truncate {
				t.Errorf("%s truncate(%s) = %d, %v", tc.c.Code, x, got, err)
			}
		}
	}
}

func TestUnsupportedSettlement(t *testing.T) {
	for _, c := range []Currency{{}, {Code: "BHD", MinorUnitDigits: 3}, {Code: "TEST", MinorUnitDigits: -1}} {
		if c.SettlementStep() != 0 || c.ValidSettlementAmount(0) {
			t.Errorf("unexpected settlement support for %+v", c)
		}
		for _, settle := range []func(decimal.Decimal) (int64, error){c.ExactSettlement, c.RoundSettlement, c.TruncateSettlement} {
			if _, err := settle(decimal.Zero); err != ErrUnsupportedCurrency {
				t.Errorf("settlement for %+v returned %v", c, err)
			}
		}
	}
}

func TestSettlementLimits(t *testing.T) {
	c := Currency{Code: "SGD", MinorUnitDigits: 2}
	for _, n := range []int64{math.MinInt64, math.MaxInt64} {
		if got, err := c.ExactSettlement(decimal.NewFromInt(n)); err != nil || got != n {
			t.Errorf("exact(%d) = %d, %v", n, got, err)
		}
	}
	for _, raw := range []string{"9223372036854775808", "-9223372036854775809", "1e1000000000"} {
		x := decimal.RequireFromString(raw)
		for _, settle := range []func(decimal.Decimal) (int64, error){c.ExactSettlement, c.RoundSettlement, c.TruncateSettlement} {
			if _, err := settle(x); err != ErrAmountOverflow {
				t.Errorf("overflow %s returned %v", raw, err)
			}
		}
	}
	for _, raw := range []string{"9223372036854775807.5", "-9223372036854775808.5"} {
		if _, err := c.RoundSettlement(decimal.RequireFromString(raw)); err != ErrAmountOverflow {
			t.Errorf("round(%s) returned %v", raw, err)
		}
	}
}

// 用整数商和余数独立验证三个结算入口。n 表示内部金额的百分之一。
func FuzzSettlement(f *testing.F) {
	for _, n := range []int64{0, 1, -50, 4999, 5000, -5001, math.MinInt64, math.MaxInt64} {
		f.Add(n)
	}
	f.Fuzz(func(t *testing.T, n int64) {
		x := decimal.New(n, -2)
		for digits, step := range []int64{100, 10, 1} {
			c := Currency{Code: "TEST", MinorUnitDigits: int32(digits)}
			unit := step * 100
			q, r := n/unit, n%unit
			truncated, err := c.TruncateSettlement(x)
			if err != nil || truncated != q*step {
				t.Fatalf("truncate(%d, %d) = %d, %v", n, step, truncated, err)
			}
			if r >= unit/2 {
				q++
			} else if r <= -unit/2 {
				q--
			}
			rounded, err := c.RoundSettlement(x)
			if err != nil || rounded != q*step || !c.ValidSettlementAmount(rounded) {
				t.Fatalf("round(%d, %d) = %d, %v", n, step, rounded, err)
			}
			exact, err := c.ExactSettlement(x)
			if r == 0 && (err != nil || exact != rounded) || r != 0 && err != ErrInvalidPrecision {
				t.Fatalf("exact(%d, %d) = %d, %v", n, step, exact, err)
			}
			back, err := c.ExactSettlement(Centi(Major(decimal.NewFromInt(rounded))))
			if err != nil || back != rounded {
				t.Fatalf("round trip(%d, %d) = %d, %v", rounded, step, back, err)
			}
		}
	})
}
