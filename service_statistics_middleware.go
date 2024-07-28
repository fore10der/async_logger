package main

import (
	"context"

	grpc "google.golang.org/grpc"
)

type statSnapshot struct {
	ByMethod   map[string]uint64
	ByConsumer map[string]uint64
}

func (s *myService) statisticsUnaryInterceptor(
	ctx context.Context,
	req interface{},
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (interface{}, error) {
	consumer, err := s.parseConsumer(ctx)
	if err != nil {
		return nil, err
	}

	s.recordStatForSubscribers(consumer, info.FullMethod)
	return handler(ctx, req)
}

func (s *myService) statisticsStreamInterceptor(
	srv interface{},
	ss grpc.ServerStream,
	info *grpc.StreamServerInfo,
	handler grpc.StreamHandler,
) error {
	consumer, err := s.parseConsumer(ss.Context())
	if err != nil {
		return err
	}

	s.recordStatForSubscribers(consumer, info.FullMethod)
	return handler(srv, ss)
}

func (s *myService) recordStatForSubscribers(consumer, method string) {
	s.statMu.Lock()
	defer s.statMu.Unlock()

	for statsConsumer, snap := range s.statSubscribers {
		// Match test expectations: a statistics caller should not see
		// its own /main.Admin/Statistics subscription event.
		if method == "/main.Admin/Statistics" && consumer == statsConsumer {
			continue
		}
		snap.ByMethod[method]++
		snap.ByConsumer[consumer]++
	}
}

func (s *myService) subscribeStatsConsumer(consumer string) {
	s.statMu.Lock()
	defer s.statMu.Unlock()

	if _, exists := s.statSubscribers[consumer]; exists {
		return
	}

	s.statSubscribers[consumer] = &statSnapshot{
		ByMethod:   make(map[string]uint64),
		ByConsumer: make(map[string]uint64),
	}
}

func (s *myService) unsubscribeStatsConsumer(consumer string) {
	s.statMu.Lock()
	delete(s.statSubscribers, consumer)
	s.statMu.Unlock()
}

// popStatsForConsumer returns current counters for one statistics subscriber
// and resets only that subscriber's counters.
func (s *myService) popStatsForConsumer(consumer string) (map[string]uint64, map[string]uint64) {
	s.statMu.Lock()
	defer s.statMu.Unlock()

	snap, exists := s.statSubscribers[consumer]
	if !exists {
		return map[string]uint64{}, map[string]uint64{}
	}

	byMethod := make(map[string]uint64, len(snap.ByMethod))
	for k, v := range snap.ByMethod {
		byMethod[k] = v
	}
	byConsumer := make(map[string]uint64, len(snap.ByConsumer))
	for k, v := range snap.ByConsumer {
		byConsumer[k] = v
	}

	snap.ByMethod = make(map[string]uint64)
	snap.ByConsumer = make(map[string]uint64)

	return byMethod, byConsumer
}
