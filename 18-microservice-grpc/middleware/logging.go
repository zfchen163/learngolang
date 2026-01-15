package middleware

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
)

// UnaryServerLoggingInterceptor 一元 RPC 日志拦截器
// Java 对比：类似 Spring AOP 的 @Around 注解
func UnaryServerLoggingInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		start := time.Now()

		// 调用实际的 RPC 方法
		resp, err := handler(ctx, req)

		// 记录日志
		duration := time.Since(start)
		if err != nil {
			log.Printf("[ERROR] method=%s duration=%v error=%v",
				info.FullMethod, duration, err)
		} else {
			log.Printf("[INFO] method=%s duration=%v",
				info.FullMethod, duration)
		}

		return resp, err
	}
}

// UnaryClientLoggingInterceptor 客户端日志拦截器
func UnaryClientLoggingInterceptor() grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req, reply interface{},
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		start := time.Now()

		// 调用远程方法
		err := invoker(ctx, method, req, reply, cc, opts...)

		duration := time.Since(start)
		if err != nil {
			log.Printf("[CLIENT ERROR] method=%s duration=%v error=%v",
				method, duration, err)
		} else {
			log.Printf("[CLIENT] method=%s duration=%v", method, duration)
		}

		return err
	}
}
