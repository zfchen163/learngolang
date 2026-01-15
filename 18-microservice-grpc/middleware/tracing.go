package middleware

import (
	"context"
	"fmt"
	"io"
	"log"

	"github.com/opentracing/opentracing-go"
	"github.com/opentracing/opentracing-go/ext"
	"github.com/uber/jaeger-client-go"
	jaegercfg "github.com/uber/jaeger-client-go/config"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// InitJaeger 初始化 Jaeger 追踪
// Java 对比：类似 Spring Cloud Sleuth + Zipkin
// Go 优势：轻量级集成，无需复杂的 Spring Boot Starter
func InitJaeger(serviceName string) (opentracing.Tracer, io.Closer, error) {
	cfg := jaegercfg.Configuration{
		ServiceName: serviceName,
		Sampler: &jaegercfg.SamplerConfig{
			Type:  jaeger.SamplerTypeConst,
			Param: 1, // 采样率 100%
		},
		Reporter: &jaegercfg.ReporterConfig{
			LogSpans:           true,
			LocalAgentHostPort: "localhost:6831", // Jaeger Agent 地址
		},
	}

	tracer, closer, err := cfg.NewTracer()
	if err != nil {
		return nil, nil, fmt.Errorf("cannot init Jaeger: %v", err)
	}

	opentracing.SetGlobalTracer(tracer)
	return tracer, closer, nil
}

// UnaryServerTracingInterceptor 服务端追踪拦截器
func UnaryServerTracingInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		// 从 metadata 中提取 span context
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			md = metadata.New(nil)
		}

		tracer := opentracing.GlobalTracer()
		var span opentracing.Span

		// 尝试从上游提取 span context
		spanContext, err := tracer.Extract(
			opentracing.TextMap,
			metadataTextMap(md),
		)

		if err != nil && err != opentracing.ErrSpanContextNotFound {
			log.Printf("extract span context error: %v", err)
		}

		if spanContext != nil {
			// 如果有上游 span，创建子 span
			span = tracer.StartSpan(
				info.FullMethod,
				ext.RPCServerOption(spanContext),
			)
		} else {
			// 否则创建新的 root span
			span = tracer.StartSpan(info.FullMethod)
		}
		defer span.Finish()

		// 设置 span 标签
		ext.SpanKindRPCServer.Set(span)
		ext.Component.Set(span, "grpc-server")

		// 将 span 放入 context
		ctx = opentracing.ContextWithSpan(ctx, span)

		// 调用实际的 handler
		resp, err := handler(ctx, req)

		if err != nil {
			ext.Error.Set(span, true)
			span.SetTag("error.message", err.Error())
		}

		return resp, err
	}
}

// UnaryClientTracingInterceptor 客户端追踪拦截器
func UnaryClientTracingInterceptor() grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req, reply interface{},
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		tracer := opentracing.GlobalTracer()

		// 从 context 中获取父 span
		var parentSpan opentracing.Span
		if parent := opentracing.SpanFromContext(ctx); parent != nil {
			parentSpan = parent
		}

		// 创建客户端 span
		var span opentracing.Span
		if parentSpan != nil {
			span = tracer.StartSpan(
				method,
				opentracing.ChildOf(parentSpan.Context()),
			)
		} else {
			span = tracer.StartSpan(method)
		}
		defer span.Finish()

		// 设置 span 标签
		ext.SpanKindRPCClient.Set(span)
		ext.Component.Set(span, "grpc-client")

		// 将 span context 注入到 metadata
		md, ok := metadata.FromOutgoingContext(ctx)
		if !ok {
			md = metadata.New(nil)
		} else {
			md = md.Copy()
		}

		err := tracer.Inject(
			span.Context(),
			opentracing.TextMap,
			metadataTextMap(md),
		)
		if err != nil {
			log.Printf("inject span context error: %v", err)
		}

		ctx = metadata.NewOutgoingContext(ctx, md)

		// 调用远程方法
		err = invoker(ctx, method, req, reply, cc, opts...)

		if err != nil {
			ext.Error.Set(span, true)
			span.SetTag("error.message", err.Error())
		}

		return err
	}
}

// metadataTextMap 实现 opentracing.TextMapReader 和 TextMapWriter
type metadataTextMap metadata.MD

func (m metadataTextMap) Set(key, val string) {
	metadata.MD(m).Set(key, val)
}

func (m metadataTextMap) ForeachKey(handler func(key, val string) error) error {
	for k, vals := range metadata.MD(m) {
		for _, v := range vals {
			if err := handler(k, v); err != nil {
				return err
			}
		}
	}
	return nil
}
