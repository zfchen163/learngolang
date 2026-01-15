package middleware

import (
	"context"
	"fmt"
	"time"

	"github.com/sony/gobreaker"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// UnaryClientBreakerInterceptor 客户端熔断拦截器
// Java 对比：类似 Hystrix 或 Resilience4j 的熔断器
// Go 优势：轻量级实现，无需依赖 Spring Cloud
//
// 熔断器状态：
// - Closed（关闭）：正常请求
// - Open（打开）：快速失败，不发送请求
// - Half-Open（半开）：尝试恢复，允许少量请求
func UnaryClientBreakerInterceptor() grpc.UnaryClientInterceptor {
	// 为每个方法创建独立的熔断器
	breakers := make(map[string]*gobreaker.CircuitBreaker)

	return func(
		ctx context.Context,
		method string,
		req, reply interface{},
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		// 获取或创建熔断器
		cb, ok := breakers[method]
		if !ok {
			cb = gobreaker.NewCircuitBreaker(gobreaker.Settings{
				Name:        method,
				MaxRequests: 3,                // 半开状态允许的最大请求数
				Interval:    10 * time.Second, // 统计周期
				Timeout:     30 * time.Second, // 打开状态持续时间
				ReadyToTrip: func(counts gobreaker.Counts) bool {
					// 失败率超过 50% 或连续失败 5 次，触发熔断
					failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
					return counts.Requests >= 3 && (failureRatio >= 0.5 || counts.ConsecutiveFailures >= 5)
				},
				OnStateChange: func(name string, from gobreaker.State, to gobreaker.State) {
					fmt.Printf("[BREAKER] %s state changed: %s -> %s\n", name, from, to)
				},
			})
			breakers[method] = cb
		}

		// 通过熔断器执行请求
		_, err := cb.Execute(func() (interface{}, error) {
			return nil, invoker(ctx, method, req, reply, cc, opts...)
		})

		// 如果熔断器打开，返回特定错误
		if err == gobreaker.ErrOpenState {
			return status.Error(codes.Unavailable, "circuit breaker is open")
		}

		return err
	}
}

// 熔断器配置示例
type BreakerConfig struct {
	MaxRequests         uint32        // 半开状态最大请求数
	Interval            time.Duration // 统计周期
	Timeout             time.Duration // 打开状态持续时间
	FailureRatioTrigger float64       // 失败率触发阈值
	ConsecutiveFailures uint32        // 连续失败次数触发阈值
}

// NewBreakerWithConfig 使用自定义配置创建熔断器
func NewBreakerWithConfig(name string, config BreakerConfig) *gobreaker.CircuitBreaker {
	return gobreaker.NewCircuitBreaker(gobreaker.Settings{
		Name:        name,
		MaxRequests: config.MaxRequests,
		Interval:    config.Interval,
		Timeout:     config.Timeout,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			if counts.Requests < 3 {
				return false
			}
			failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
			return failureRatio >= config.FailureRatioTrigger ||
				counts.ConsecutiveFailures >= config.ConsecutiveFailures
		},
		OnStateChange: func(name string, from gobreaker.State, to gobreaker.State) {
			fmt.Printf("[BREAKER] %s: %s -> %s (Requests: %d, Failures: %d)\n",
				name, from, to, counts.Requests, counts.TotalFailures)
		},
	})
}
