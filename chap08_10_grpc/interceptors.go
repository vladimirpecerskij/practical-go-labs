package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func metadataClientInterceptor(
	ctx context.Context, method string, req, reply any,
	cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption,
) error {
	ctxWithMD := metadata.AppendToOutgoingContext(ctx, "request-id", "req-grpc-001")
	return invoker(ctxWithMD, method, req, reply, cc, opts...)
}

func panicServerInterceptor(
	ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler,
) (resp any, err error) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[PANIC RECOVERED] method=%s err=%v", info.FullMethod, r)
			err = status.Error(codes.Internal, "internal server error")
		}
	}()
	return handler(ctx, req)
}

func timeoutServerInterceptor(timeout time.Duration) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		ctxT, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()

		type res struct {
			r any
			e error
		}
		ch := make(chan res, 1)
		go func() {
			r, e := handler(ctxT, req)
			ch <- res{r, e}
		}()

		select {
		case <-ctxT.Done():
			return nil, status.Errorf(codes.DeadlineExceeded, "%s: deadline exceeded", info.FullMethod)
		case out := <-ch:
			return out.r, out.e
		}
	}
}
