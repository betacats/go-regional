// Package money 处理固定 1/100 存储刻度与货币主单位之间的转换。
package money

import (
	"errors"

	"github.com/shopspring/decimal"
)

var (
	ErrUnsupportedCurrency = errors.New("money: settlement requires a currency code and 0 to 2 minor unit digits")
	ErrInvalidPrecision    = errors.New("money: amount is not a multiple of the settlement step")
	ErrAmountOverflow      = errors.New("money: settlement amount exceeds int64 range")
)

// Currency 来自门店或订单配置。零位精度是有效值，例如 JPY。
type Currency struct {
	Code            string
	Symbol          string
	MinorUnitDigits int32
}

// Major 将内部金额转换为主单位，保留中间精度。何时舍入由调用方决定。
func Major(centi decimal.Decimal) decimal.Decimal {
	return centi.Shift(-2)
}

// Centi 将主单位转换为内部金额，不强制取整。
func Centi(major decimal.Decimal) decimal.Decimal {
	return major.Shift(2)
}

// SettlementStep 返回以 1/100 主单位计的结算步长。币种缺失或精度不支持时返回 0。
func (c Currency) SettlementStep() int64 {
	if c.Code == "" {
		return 0
	}
	switch c.MinorUnitDigits {
	case 0:
		return 100
	case 1:
		return 10
	case 2:
		return 1
	default:
		return 0
	}
}

// ValidSettlementAmount 校验整数存储值，不对折扣或分摊中间值取整。
func (c Currency) ValidSettlementAmount(centi int64) bool {
	step := c.SettlementStep()
	return step != 0 && centi%step == 0
}

// ExactSettlement 严格校验外部提交的金额，输入和返回值均以 1/100 主单位计。
// 不做舍入。收款、退款的正负号及额度限制由业务层校验。
func (c Currency) ExactSettlement(centi decimal.Decimal) (int64, error) {
	return c.settle(centi, nil)
}

// RoundSettlement 将内部计算结果按币种步长四舍五入，恰好一半时远离零。
// 输入和返回值均以 1/100 主单位计。
func (c Currency) RoundSettlement(centi decimal.Decimal) (int64, error) {
	return c.settle(centi, decimal.Decimal.Round)
}

// TruncateSettlement 按币种步长向零截断，仅用于明确要求截断的业务。
// 输入和返回值均以 1/100 主单位计。
func (c Currency) TruncateSettlement(centi decimal.Decimal) (int64, error) {
	return c.settle(centi, decimal.Decimal.Truncate)
}

func (c Currency) settle(centi decimal.Decimal, adjust func(decimal.Decimal, int32) decimal.Decimal) (int64, error) {
	step := c.SettlementStep()
	if step == 0 {
		return 0, ErrUnsupportedCurrency
	}
	if centi.IsZero() {
		return 0, nil
	}
	// 先排除极端指数，避免把科学计数法的大指数展开为巨型整数。
	if centi.Exponent() >= 19 {
		return 0, ErrAmountOverflow
	}
	if centi.Exponent() < -1 && int64(centi.Exponent())+int64(centi.NumDigits()) < 0 {
		// 非零且绝对值小于 0.1 个内部单位，任何支持的步长都只能舍入到零。
		if adjust == nil {
			return 0, ErrInvalidPrecision
		}
		return 0, nil
	}
	if adjust != nil {
		// 直接在目标精度处理一次，避免先取整再按币种舍入产生双重舍入。
		centi = Centi(adjust(Major(centi), c.MinorUnitDigits))
	}
	if !centi.IsInteger() {
		return 0, ErrInvalidPrecision
	}
	n := centi.BigInt()
	if !n.IsInt64() {
		return 0, ErrAmountOverflow
	}
	amount := n.Int64()
	if amount%step != 0 {
		return 0, ErrInvalidPrecision
	}
	return amount, nil
}
