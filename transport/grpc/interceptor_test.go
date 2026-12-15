package regionalgrpc

import (
	"context"
	"testing"
	"time"

	regional "github.com/betacats/go-regional"
	"github.com/betacats/go-regional/money"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// 模拟每一跳只通过 Metadata 传递信息，避免上游 context 的值掩盖问题。
func hop(t *testing.T, ctx context.Context) context.Context {
	t.Helper()
	var result context.Context
	err := UnaryClientInterceptor(ctx, "/test/List", nil, nil, nil, func(out context.Context, _ string, _, _ any, _ *grpc.ClientConn, _ ...grpc.CallOption) error {
		md, _ := metadata.FromOutgoingContext(out)
		in := metadata.NewIncomingContext(context.Background(), md)
		_, err := UnaryServerInterceptor(in, nil, nil, func(ctx context.Context, _ any) (any, error) {
			result = ctx
			return nil, nil
		})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestMultiHop(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Singapore")
	if err != nil {
		t.Fatal(err)
	}
	r := regional.Region{Locale: "ja", ShopLocale: "en", Timezone: loc,
		Currency: money.Currency{Code: "KRW", Symbol: "₩", MinorUnitDigits: 0}}
	ctx := regional.WithContext(context.Background(), r)
	ctx = metadata.AppendToOutgoingContext(ctx, "shopNo", "001", "trace", "abc")
	first := hop(t, ctx)
	md, _ := metadata.FromIncomingContext(first)
	for key, want := range map[string]string{
		"shopno": "001", "trace": "abc", "lang": "ja", "shop-timezone": "Asia/Singapore",
		"currency-code": "KRW", "currency-minor-units": "0", "currency-symbol": "%E2%82%A9",
	} {
		if got := value(md, key); got != want {
			t.Errorf("metadata %s = %q, want %q", key, got, want)
		}
	}
	second := hop(t, first)
	got := regional.FromContext(second)
	if got.Locale != r.Locale || got.ShopLocale != r.ShopLocale || got.Timezone.String() != loc.String() || got.Currency != r.Currency {
		t.Errorf("second hop = %+v", got)
	}
	if len(metadata.ValueFromIncomingContext(second, "shopno")) != 0 {
		t.Error("shop identity must not be forwarded automatically")
	}
}

func TestRawAndExplicitOverrides(t *testing.T) {
	ctx := regional.WithContext(context.Background(), regional.Region{
		Locale: "ja", ShopLocale: "en", Timezone: time.UTC,
		Currency: money.Currency{Code: "SGD", Symbol: "S$", MinorUnitDigits: 2},
	})
	ctx = metadata.AppendToOutgoingContext(ctx, "lang", "ko", "currency-code", "JPY",
		"currency-symbol", "%C2%A5", "currency-minor-units", "0")
	raw := regional.FromContext(hop(t, hop(t, WithoutLanguage(ctx))))
	if raw.Locale != "" || raw.ShopLocale != "en" || raw.Timezone != time.UTC || raw.Currency.Code != "JPY" {
		t.Errorf("raw read = %+v", raw)
	}
	display := regional.FromContext(hop(t, ctx))
	if display.Locale != "ko" || display.Currency != (money.Currency{Code: "JPY", Symbol: "¥"}) {
		t.Errorf("explicit overrides lost: %+v", display)
	}
	if regional.FromContext(ctx).Locale != "ja" {
		t.Error("parent region changed")
	}
}

func TestUnknownMetadata(t *testing.T) {
	ctx := metadata.AppendToOutgoingContext(context.Background(),
		"lang", "ja", "lang", "en", "shop-timezone", "Local", "currency-code", "SGD", "currency-minor-units", "invalid")
	if got := regional.FromContext(hop(t, ctx)); got != (regional.Region{}) {
		t.Errorf("unexpected inferred settings %+v", got)
	}
}
