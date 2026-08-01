package bus

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"
)

func testBus(t *testing.T) *Bus {
	t.Helper()

	url := os.Getenv("NATS_URL")
	if url == "" {
		url = "nats://localhost:4222"
	}

	ctx := context.Background()
	b, err := Connect(ctx, url)
	if err != nil {
		t.Skipf("no nats available (%v)", err)
	}
	t.Cleanup(b.Close)
	return b
}

type payload struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

// Publish and consume are the only two operations the stages use, so the thing
// worth proving is that a durable consumer actually receives what was published.
func TestPublishConsumeRoundTrip(t *testing.T) {
	b := testBus(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	stream := fmt.Sprintf("TEST_ROUNDTRIP_%d", time.Now().UnixNano())
	subject := fmt.Sprintf("test.roundtrip.%d", time.Now().UnixNano())

	if err := b.EnsureStream(ctx, stream, subject); err != nil {
		t.Fatalf("ensuring stream: %v", err)
	}
	t.Cleanup(func() { _ = b.js.DeleteStream(context.Background(), stream) })

	received := make(chan payload, 1)
	stop, err := b.Consume(ctx, stream, "test-durable", DefaultConsumerOptions(), func(_ context.Context, data []byte) error {
		var p payload
		if err := json.Unmarshal(data, &p); err != nil {
			return err
		}
		received <- p
		return nil
	})
	if err != nil {
		t.Fatalf("consuming: %v", err)
	}
	defer stop()

	want := payload{ID: "abc", Text: "ciao"}
	if err := b.Publish(ctx, subject, "abc", want); err != nil {
		t.Fatalf("publishing: %v", err)
	}

	select {
	case got := <-received:
		if got != want {
			t.Errorf("received %+v, want %+v", got, want)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("timed out waiting for the message")
	}
}

// The collector re-publishes an unacked document on every run, so the dedup
// window is what keeps that from costing an extraction each time.
func TestPublishDeduplicatesByID(t *testing.T) {
	b := testBus(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	stream := fmt.Sprintf("TEST_DEDUP_%d", time.Now().UnixNano())
	subject := fmt.Sprintf("test.dedup.%d", time.Now().UnixNano())

	if err := b.EnsureStream(ctx, stream, subject); err != nil {
		t.Fatalf("ensuring stream: %v", err)
	}
	t.Cleanup(func() { _ = b.js.DeleteStream(context.Background(), stream) })

	const id = "sha256:same"
	for i := range 3 {
		if err := b.Publish(ctx, subject, id, payload{ID: id, Text: fmt.Sprint(i)}); err != nil {
			t.Fatalf("publish %d: %v", i, err)
		}
	}

	var (
		mu    sync.Mutex
		count int
	)
	stop, err := b.Consume(ctx, stream, "test-dedup-durable", DefaultConsumerOptions(), func(_ context.Context, _ []byte) error {
		mu.Lock()
		count++
		mu.Unlock()
		return nil
	})
	if err != nil {
		t.Fatalf("consuming: %v", err)
	}
	defer stop()

	// Give the consumer time to deliver anything that was stored.
	time.Sleep(3 * time.Second)

	mu.Lock()
	got := count
	mu.Unlock()

	if got != 1 {
		t.Errorf("received %d messages, want 1 - the dedup window should collapse republishes", got)
	}
}
