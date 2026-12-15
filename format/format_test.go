package format

import (
	"testing"
	"time"

	"github.com/AsanoRin/go-regional/money"
	"github.com/shopspring/decimal"
)

func TestMoney(t *testing.T) {
	sgd := money.Currency{Code: "SGD", Symbol: "S$", MinorUnitDigits: 2}
	jpy := money.Currency{Code: "JPY", Symbol: "¥", MinorUnitDigits: 0}
	if got := Money(decimal.NewFromInt(1050), sgd); got != "S$10.50" {
		t.Errorf("SGD = %s", got)
	}
	if got := Money(decimal.NewFromInt(10000), jpy); got != "¥100" {
		t.Errorf("JPY = %s", got)
	}
	if got := Amount(decimal.RequireFromString("123.5"), sgd); got != "1.24" {
		t.Errorf("fractional centi = %s", got)
	}
}

func TestAmountMatchesSettlement(t *testing.T) {
	for _, c := range []money.Currency{
		{Code: "JPY"}, {Code: "TEST", MinorUnitDigits: 1}, {Code: "SGD", MinorUnitDigits: 2},
	} {
		for _, raw := range []string{"0", "49.9999", "50", "-50", "-1234.5", "9007199254740993"} {
			centi := decimal.RequireFromString(raw)
			rounded, err := c.RoundSettlement(centi)
			if err != nil {
				t.Fatal(err)
			}
			display := Amount(centi, c)
			got, err := c.ExactSettlement(money.Centi(decimal.RequireFromString(display)))
			if err != nil || got != rounded {
				t.Errorf("%s %s displayed as %s, got %d, %v, want %d", c.Code, raw, display, got, err, rounded)
			}
		}
	}
}

func TestDateTime(t *testing.T) {
	at := time.Date(2026, 12, 31, 16, 0, 0, 0, time.UTC)
	if got := DateTime(at, time.FixedZone("SGT", 8*3600), time.DateOnly); got != "2027-01-01" {
		t.Errorf("SGT = %s", got)
	}
}
