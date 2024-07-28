package main

import (
	"context"
	"time"

	grpc "google.golang.org/grpc"
	peer "google.golang.org/grpc/peer"
)

func (s *myService) loggingUnaryInterceptor(
	ctx context.Context,
	req interface{},
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (interface{}, error) {
	consumer, err := s.parseConsumer(ctx)
	if err != nil {
		return nil, err
	}

	s.enqueueLogEvent(ctx, consumer, info.FullMethod)
	return handler(ctx, req)
}

func (s *myService) loggingStreamInterceptor(
	srv interface{},
	ss grpc.ServerStream,
	info *grpc.StreamServerInfo,
	handler grpc.StreamHandler,
) error {
	consumer, err := s.parseConsumer(ss.Context())
	if err != nil {
		return err
	}

	s.enqueueLogEvent(ss.Context(), consumer, info.FullMethod)
	return handler(srv, ss)
}

func (s *myService) enqueueLogEvent(ctx context.Context, consumer, method string) {
	evt := &Event{
		Timestamp: time.Now().Unix(),
		Consumer:  consumer,
		Method:    method,
	}

	if p, ok := peer.FromContext(ctx); ok && p.Addr != nil {
		evt.Host = p.Addr.String()
	}

	select {
	case s.logEvent <- evt:
	default:
		// Drop event if queue is full to avoid blocking RPC handlers.
	}
}
