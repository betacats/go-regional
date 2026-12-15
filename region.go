// Package regional 保存一次请求已确定的展示语言和门店经营属性。
package regional

import (
	"context"
	"time"

	"github.com/AsanoRin/go-regional/money"
)

// Region 按值传递。Locale 只用于展示，不决定门店日期或结算币种。
type Region struct {
	Locale     string
	ShopLocale string
	Timezone   *time.Location
	Currency   money.Currency
}

type regionKey struct{}

func WithContext(ctx context.Context, region Region) context.Context {
	return context.WithValue(ctx, regionKey{}, region)
}

// FromContext 在未注入时返回零值，不擅自指定门店、时区或币种。
func FromContext(ctx context.Context) Region {
	region, _ := ctx.Value(regionKey{}).(Region)
	return region
}
