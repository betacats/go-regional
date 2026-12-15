package money

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestScale(t *testing.T) {
	for _, tc := range []struct{ stored, major string }{
		{"1050", "10.50"}, {"10000", "100"}, {"-123.456", "-1.23456"}, {"9007199254740993", "90071992547409.93"},
	} {
		stored := decimal.RequireFromString(tc.stored)
		if got := Major(stored); !got.Equal(decimal.RequireFromString(tc.major)) || !Centi(got).Equal(stored) {
			t.Errorf("Major(%s) = %s, want %s", stored, got, tc.major)
		}
	}
}

func TestSettlementStep(t *testing.T) {
	for _, tc := range []struct {
		c    Currency
		step int64
	}{
		{Currency{"SGD", "S$", 2}, 1}, {Currency{"JPY", "¥", 0}, 100},
		{Currency{"KRW", "₩", 0}, 100}, {Currency{"TEST", "", 1}, 10},
	} {
		if tc.c.SettlementStep() != tc.step || !tc.c.ValidSettlementAmount(-2*tc.step) ||
			(tc.step > 1 && tc.c.ValidSettlementAmount(tc.step-1)) {
			t.Errorf("wrong settlement step for %s", tc.c.Code)
		}
	}
	if (Currency{}).ValidSettlementAmount(100) {
		t.Error("missing currency accepted")
	}
}
