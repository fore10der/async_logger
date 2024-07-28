package main

import (
	"context"

	codes "google.golang.org/grpc/codes"
	metadata "google.golang.org/grpc/metadata"
	status "google.golang.org/grpc/status"
)

func (s *myService) init(ctx context.Context, aclData string) error {
	s.logEvent = make(chan *Event, 128)

	err := s.parseACL(aclData)
	if err != nil {
		return err
	}

	s.subscribersMutex.Lock()
	s.subscribers = make(map[string]Admin_LoggingServer)
	s.subscribersMutex.Unlock()

	s.statMu.Lock()
	s.statSubscribers = make(map[string]*statSnapshot)
	s.statMu.Unlock()

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case event := <-s.logEvent:
				s.subscribersMutex.RLock()
				for consumer, subscriber := range s.subscribers {
					if event.Method == "/main.Admin/Logging" && event.Consumer == consumer {
						continue
					}

					subscriber.Send(event)
				}
				s.subscribersMutex.RUnlock()
			}
		}
	}()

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
