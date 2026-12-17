package regional_test

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	regional "github.com/betacats/go-regional"
	"github.com/betacats/go-regional/money"
	"github.com/betacats/go-regional/transport/grpc"
	"github.com/betacats/go-regional/transport/http"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	pb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/test/bufconn"
)

// 复用 gRPC 自带的测试载体，验证真实传输后业务 handler 读到的环境。
type probe struct {
	pb.UnimplementedHealthServer
	seen chan regional.Region
}

func (p *probe) Check(ctx context.Context, _ *pb.HealthCheckRequest) (*pb.HealthCheckResponse, error) {
	p.seen <- regional.FromContext(ctx)
	return &pb.HealthCheckResponse{}, nil
}

func (p *probe) Watch(_ *pb.HealthCheckRequest, stream pb.Health_WatchServer) error {
	p.seen <- regional.FromContext(stream.Context())
	return stream.Send(&pb.HealthCheckResponse{})
}

func TestHTTPToGRPC(t *testing.T) {
	listener := bufconn.Listen(1024 * 1024)
	server := grpc.NewServer(grpc.StreamInterceptor(regionalgrpc.StreamServerInterceptor), grpc.UnaryInterceptor(regionalgrpc.UnaryServerInterceptor))
	service := &probe{seen: make(chan regional.Region, 2)}
	pb.RegisterHealthServer(server, service)
	go server.Serve(listener)
	defer server.Stop()

	conn, err := grpc.NewClient("passthrough:///regional",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStreamInterceptor(regionalgrpc.StreamClientInterceptor),
		grpc.WithUnaryInterceptor(regionalgrpc.UnaryClientInterceptor))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	client := pb.NewHealthClient(conn)

	loc, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		t.Fatal(err)
	}
	settings := regionalhttp.Settings{
		ShopLocale: "ja", EmployeeLocale: "ko", Timezone: loc,
		Currency: money.Currency{Code: "JPY", Symbol: "¥", MinorUnitDigits: 0},
	}
	middleware := regionalhttp.Middleware(func(*http.Request, string) regionalhttp.Settings { return settings })
	handler := middleware(func(_ http.ResponseWriter, r *http.Request) {
		if _, err := client.Check(r.Context(), &pb.HealthCheckRequest{}); err != nil {
			t.Fatal(err)
		}
		stream, err := client.Watch(r.Context(), &pb.HealthCheckRequest{})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := stream.Recv(); err != nil {
			t.Fatal(err)
		}
	})
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/", nil)
	req.Header.Set("Accept-Language", "zh-TW")
	handler(httptest.NewRecorder(), req)

	for range 2 {
		const want = "zh-Hant"
		got := <-service.seen
		if got.Locale != want || got.ShopLocale != "ja" || got.Timezone.String() != "Asia/Tokyo" || got.Currency != settings.Currency {
			t.Fatalf("RPC got %+v, want locale %q and shop settings %+v", got, want, settings)
		}
	}
	if regional.FromContext(req.Context()) != (regional.Region{}) {
		t.Error("request context mutated")
	}
}
