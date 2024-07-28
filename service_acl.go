package main

import (
	"encoding/json"
	"fmt"
	"strings"

	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)



func (s *myService) parseACL(aclData string) error {
	err := json.Unmarshal([]byte(aclData), &s.Roles)
	if err != nil {
		return err
	}

	return nil
}

func (s *myService) checkACL(consumer, fullMethod string) error {
	if consumer == "" {
		return status.Error(codes.Unauthenticated, "consumer is required")
	}

	allowed, ok := s.Roles[consumer]
	if !ok {
		return status.Error(codes.Unauthenticated, "unknown consumer")
	}

	for _, rule := range allowed {
		if rule == fullMethod {
			return nil
		}

		// wildcard: /service/*
		if strings.HasSuffix(rule, "/*") {
			servicePrefix := strings.TrimSuffix(rule, "*") // e.g. "/main.Biz/"
			if strings.HasPrefix(fullMethod, servicePrefix) {
				return nil
			}
		}
	}

	return status.Error(
		codes.Unauthenticated,
		fmt.Sprintf("access denied: consumer=%s method=%s", consumer, fullMethod),
	)
}
