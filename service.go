package main

import (
	"context"
	"net"
	sync "sync"
	"time"

	grpc "google.golang.org/grpc"
)

// Step 1: minimal skeleton only (no business logic yet).

// myService will later hold all state (ACL, subscribers, counters, etc.).
// Keeping state in a struct helps satisfy the "no global variables" rule.
type myService struct {
	UnimplementedBizServer
	UnimplementedAdminServer
	Roles            map[string][]string
	logEvent         chan *Event
	subscribers      map[string]Admin_LoggingServer
	subscribersMutex sync.RWMutex
	statSubscribers  map[string]*statSnapshot
	statMu           sync.Mutex
}

// StartMyMicroservice currently does nothing except satisfy the required signature.
// We will extend it step by step.
func StartMyMicroservice(ctx context.Context, listenAddr string, ACLData string) error {
	svc := &myService{}
	if err := svc.init(ctx, ACLData); err != nil {
		return err
	}
	server := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			svc.aclUnaryInterceptor,
			svc.loggingUnaryInterceptor,
			svc.statisticsUnaryInterceptor,
		),
		grpc.ChainStreamInterceptor(
			svc.aclStreamInterceptor,
			svc.loggingStreamInterceptor,
			svc.statisticsStreamInterceptor,
		),
	)
	RegisterBizServer(server, svc)
	RegisterAdminServer(server, svc)

	listener, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return err
	}

	go func() {
		<-ctx.Done()
		server.Stop()
		_ = listener.Close()
	}()

	go func() {
		_ = server.Serve(listener)
	}()

	return nil
}

// Biz methods: placeholders for now.
func (s *myService) Check(ctx context.Context, in *Nothing) (*Nothing, error) {
	_ = ctx
	_ = in
	return &Nothing{}, nil
}

func (s *myService) Add(ctx context.Context, in *Nothing) (*Nothing, error) {
	_ = ctx
	_ = in
	return &Nothing{}, nil
}

func (s *myService) Test(ctx context.Context, in *Nothing) (*Nothing, error) {
	_ = ctx
	_ = in
	return &Nothing{}, nil
}

// Admin stream methods: placeholders for now.
func (s *myService) Logging(in *Nothing, out Admin_LoggingServer) error {
	_ = in
	_ = out
	ctx := out.Context()
	consumer, err := s.parseConsumer(ctx)
	if err != nil {
		return err
	}

	s.subscribersMutex.Lock()
	s.subscribers[consumer] = out
	s.subscribersMutex.Unlock()

	<-ctx.Done()
	s.subscribersMutex.Lock()
	delete(s.subscribers, consumer)
	s.subscribersMutex.Unlock()

	return nil
}

func (s *myService) Statistics(in *StatInterval, out Admin_StatisticsServer) error {
	_ = in
	ctx := out.Context()
	consumer, err := s.parseConsumer(ctx)
	if err != nil {
		return err
	}

	interval := in.IntervalSeconds

	s.subscribeStatsConsumer(consumer)
	defer s.unsubscribeStatsConsumer(consumer)

	ticker := time.NewTicker(time.Duration(interval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			byMethod, byConsumer := s.popStatsForConsumer(consumer)
			stat := &Stat{
				Timestamp:  time.Now().Unix(),
				ByMethod:   byMethod,
				ByConsumer: byConsumer,
			}
			if err := out.Send(stat); err != nil {
				return err
			}
		}
	}
}
