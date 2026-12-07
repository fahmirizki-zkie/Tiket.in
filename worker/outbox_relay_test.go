package worker

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"tiket-in-backend/app/repository"
)

func TestOutboxRelay_StartStopsOnNilDeps(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	relay := NewOutboxRelay(nil, nil, logger)

	done := make(chan struct{})
	go func() {
		relay.Start(context.Background())
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("OutboxRelay.Start tidak langsung berhenti saat dependency nil")
	}
}

func TestOutboxRelay_StartStopsOnCancelledContext(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	rdb := redis.NewClient(&redis.Options{Addr: "127.0.0.1:0"})
	defer rdb.Close()

	relay := NewOutboxRelay(&repository.OutboxRepository{}, rdb, logger)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	done := make(chan struct{})
	go func() {
		relay.Start(ctx)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("OutboxRelay.Start tidak berhenti saat context dibatalkan")
	}
}
