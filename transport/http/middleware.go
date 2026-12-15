// Package regionalhttp 在身份认证后为 HTTP 请求设置国际化环境。
package regionalhttp

import (
	"net/http"
	"strings"
	"time"

	regional "github.com/betacats/go-regional"
	"github.com/betacats/go-regional/locale"
	"github.com/betacats/go-regional/money"
)

// Settings 由业务入口从可信的员工和门店数据中提供。
type Settings struct {
	EmployeeLocale string
	ShopLocale     string
	Timezone       *time.Location
	Currency       money.Currency
}

// Middleware 适配 go-zero 的 rest.Middleware。requestLocale 非空时可省略员工偏好查询。
func Middleware(load func(r *http.Request, requestLocale string) Settings) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			request := locale.RequestLanguage(strings.Join(r.Header.Values("Accept-Language"), ","))
			s := load(r, request)
			region := regional.Region{
				Locale:     locale.Resolve(request, s.EmployeeLocale, s.ShopLocale),
				ShopLocale: s.ShopLocale,
				Timezone:   s.Timezone,
				Currency:   s.Currency,
			}
			w.Header().Add("Vary", "Accept-Language")
			next(w, r.WithContext(regional.WithContext(r.Context(), region)))
		}
	}
}
