package main

import (
	"context"
	"net"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

func TestGrpcHealthAndInterceptors(t *testing.T) {
	lis := bufconn.Listen(1024 * 1024)
	srv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			timeoutServerInterceptor(500*time.Millisecond),
			panicServerInterceptor,
		),
	)

	healthSrv := health.NewServer()
	healthSrv.SetServingStatus("users.v1.Users", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(srv, healthSrv)

	go func() { _ = srv.Serve(lis) }()
	defer srv.GracefulStop()

	dialer := func(ctx context.Context, _ string) (net.Conn, error) {
		return lis.DialContext(ctx)
	}
	conn, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithContextDialer(dialer),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(metadataClientInterceptor),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	client := healthpb.NewHealthClient(conn)

	// 1. Проверка статуса SERVING для зарегистрированной службы
	resp, err := client.Check(context.Background(), &healthpb.HealthCheckRequest{Service: "users.v1.Users"})
	if err != nil || resp.Status != healthpb.HealthCheckResponse_SERVING {
		t.Fatalf("expected SERVING, got %v (err=%v)", resp, err)
	}

	// 2. Проверка статуса NotFound для неизвестной службы
	_, err = client.Check(context.Background(), &healthpb.HealthCheckRequest{Service: "unknown.Service"})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("expected NotFound code, got %v", status.Code(err))
	}
}

func TestPanicAndTimeoutInterceptorsIsolated(t *testing.T) {
	info := &grpc.UnaryServerInfo{FullMethod: "/users.v1.Users/GetUser"}

	// Проверка перехвата паники -> codes.Internal
	_, err := panicServerInterceptor(context.Background(), nil, info, func(ctx context.Context, req any) (any, error) {
		panic("boom")
	})
	if status.Code(err) != codes.Internal {
		t.Fatalf("expected Internal code after panic, got %v", status.Code(err))
	}

	// Проверка таймаута -> codes.DeadlineExceeded
	tInterceptor := timeoutServerInterceptor(30 * time.Millisecond)
	_, err = tInterceptor(context.Background(), nil, info, func(ctx context.Context, req any) (any, error) {
		time.Sleep(150 * time.Millisecond)
		return "ok", nil
	})
	if status.Code(err) != codes.DeadlineExceeded {
		t.Fatalf("expected DeadlineExceeded, got %v", status.Code(err))
	}
}
