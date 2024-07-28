package main

import (
	"context"

	codes "google.golang.org/grpc/codes"
	metadata "google.golang.org/grpc/metadata"
	status "google.golang.org/grpc/status"
)

func (s *myService) init(aclData string) error {
	err := s.parseACL(aclData)
	if err != nil {
		return err
	}

	return nil
}

func (s *myService) parseConsumer(ctx context.Context) (string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", status.Error(codes.Unauthenticated, "consumer is required")
	}

	consumers := md.Get("consumer")
	if len(consumers) == 0 || consumers[0] == "" {
		return "", status.Error(codes.Unauthenticated, "consumer is required")
	}

	return consumers[0], nil
}