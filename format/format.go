// Package format 只负责展示。时间布局和货币符号由调用方提供。
package format

import (
	"time"

	"github.com/AsanoRin/go-regional/money"
	"github.com/shopspring/decimal"
)

// Amount 按币种精度展示固定 1/100 存储值，不添加符号或千分位。
func Amount(centi decimal.Decimal, currency money.Currency) string {
	return money.Major(centi).StringFixed(currency.MinorUnitDigits)
}

// Money 沿用现有审计日志的符号前缀格式。
func Money(centi decimal.Decimal, currency money.Currency) string {
	return currency.Symbol + Amount(centi, currency)
}

// DateTime 只转换时间点。生日等纯日期字段无需时区转换。
func DateTime(at time.Time, loc *time.Location, layout string) string {
	return at.In(loc).Format(layout)
}
