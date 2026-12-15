package regionalhttp

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	regional "github.com/betacats/go-regional"
	"github.com/betacats/go-regional/money"
)

func TestMiddleware(t *testing.T) {
	shop := Settings{
		ShopLocale: "en",
		Timezone:   time.FixedZone("SGT", 8*3600),
		Currency:   money.Currency{Code: "SGD", Symbol: "S$", MinorUnitDigits: 2},
	}
	for _, tc := range []struct{ header, employee, want string }{
		{"ja-JP", "ko", "ja"}, {"fr-FR", "ko", "ko"}, {"", "", "en"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			t.Parallel()
			middleware := Middleware(func(_ *http.Request, requestLocale string) Settings {
				s := shop
				if requestLocale == "" {
					s.EmployeeLocale = tc.employee
				}
				return s
			})
			next := func(w http.ResponseWriter, r *http.Request) {
				got := regional.FromContext(r.Context())
				if got.Locale != tc.want || got.ShopLocale != shop.ShopLocale ||
					got.Timezone != shop.Timezone || got.Currency != shop.Currency {
					t.Errorf("unexpected region %+v", got)
				}
			}
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.Header.Add("Accept-Language", "de")
			r.Header.Add("Accept-Language", tc.header)
			r.Header.Set("Currency-Code", "JPY")
			r.Header.Set("Shop-Timezone", "Asia/Tokyo")
			w := httptest.NewRecorder()
			middleware(next)(w, r)
			if w.Header().Get("Vary") != "Accept-Language" {
				t.Error("missing Vary")
			}
		})
	}
}
