// Package regionalgrpc 负责可信内部一元和流式 RPC 的国际化信息传递。门店身份及授权由业务层处理。
package regionalgrpc

import (
	"context"
	"net/url"
	"strconv"
	"time"

	regional "github.com/betacats/go-regional"
	"github.com/betacats/go-regional/locale"
	"github.com/betacats/go-regional/money"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const (
	lang           = "lang"
	shopLocale     = "shop-locale"
	timezone       = "shop-timezone"
	currencyCode   = "currency-code"
	currencySymbol = "currency-symbol"
	currencyDigits = "currency-minor-units"
)

// UnaryClientInterceptor 保留调用方已显式指定的元数据。币种三项作为一组传递，避免混用。
func UnaryClientInterceptor(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoke grpc.UnaryInvoker, opts ...grpc.CallOption) error {
	return invoke(outgoingContext(ctx), method, req, reply, cc, opts...)
}

// StreamClientInterceptor 和一元调用使用同一套区域信息编码。
func StreamClientInterceptor(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, streamer grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
	return streamer(outgoingContext(ctx), desc, cc, method, opts...)
}

func outgoingContext(ctx context.Context) context.Context {
	r := regional.FromContext(ctx)
	md, _ := metadata.FromOutgoingContext(ctx)
	if md == nil {
		md = metadata.MD{}
	}
	if locale.IsSupported(r.Locale) && len(md.Get(lang)) == 0 {
		md.Set(lang, r.Locale)
	}
	if locale.IsSupported(r.ShopLocale) && len(md.Get(shopLocale)) == 0 {
		md.Set(shopLocale, r.ShopLocale)
	}
	if r.Timezone != nil && len(md.Get(timezone)) == 0 {
		md.Set(timezone, r.Timezone.String())
	}
	currencySet := len(md.Get(currencyCode)) > 0 || len(md.Get(currencySymbol)) > 0 || len(md.Get(currencyDigits)) > 0
	if r.Currency.Code != "" && !currencySet {
		md.Set(currencyCode, r.Currency.Code)
		md.Set(currencySymbol, url.PathEscape(r.Currency.Symbol))
		md.Set(currencyDigits, strconv.Itoa(int(r.Currency.MinorUnitDigits)))
	}
	return metadata.NewOutgoingContext(ctx, md)
}

// UnaryServerInterceptor 恢复本次调用环境。没有 lang 时保持原文模式，不做二次语言选择。
func UnaryServerInterceptor(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	return handler(incomingContext(ctx), req)
}

type regionalStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (s *regionalStream) Context() context.Context { return s.ctx }

// StreamServerInterceptor 仅替换本次流的上下文，保留原有消息收发和取消语义。
func StreamServerInterceptor(srv any, stream grpc.ServerStream, _ *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	return handler(srv, &regionalStream{ServerStream: stream, ctx: incomingContext(stream.Context())})
}

func incomingContext(ctx context.Context) context.Context {
	md, _ := metadata.FromIncomingContext(ctx)
	r := regional.Region{
		Locale:     languageValue(md, lang),
		ShopLocale: languageValue(md, shopLocale),
	}
	if zone := value(md, timezone); zone != "" && zone != "Local" {
		r.Timezone, _ = time.LoadLocation(zone)
	}
	code := value(md, currencyCode)
	digits, err := strconv.ParseInt(value(md, currencyDigits), 10, 32)
	if code != "" && err == nil && digits >= 0 && digits <= 9 {
		symbol, _ := url.PathUnescape(value(md, currencySymbol))
		r.Currency = money.Currency{Code: code, Symbol: symbol, MinorUnitDigits: int32(digits)}
	}
	return regional.WithContext(ctx, r)
}

func value(md metadata.MD, key string) string {
	if values := md.Get(key); len(values) == 1 {
		return values[0]
	}
	return ""
}

func languageValue(md metadata.MD, key string) string {
	if code := value(md, key); locale.IsSupported(code) {
		return code
	}
	return ""
}
