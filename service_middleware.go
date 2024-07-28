package main

import (
	"context"

	grpc "google.golang.org/grpc"
)

func (s *myService) aclUnaryInterceptor(
	ctx context.Context,
	req interface{},
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (interface{}, error) {
	consumer, err := s.parseConsumer(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.checkACL(consumer, info.FullMethod); err != nil {
		return nil, err
	}

	return handler(ctx, req)
}

func (s *myService) aclStreamInterceptor(
	srv interface{},
	ss grpc.ServerStream,
	info *grpc.StreamServerInfo,
	handler grpc.StreamHandler,
) error {
	consumer, err := s.parseConsumer(ss.Context())
	if err != nil {
		return err
	}
	if err := s.checkACL(consumer, info.FullMethod); err != nil {
		return err
	}

	return handler(srv, ss)
}
