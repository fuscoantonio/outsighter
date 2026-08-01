package bus

import (
	"context"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"
)

// countInvocations drains a freshly published stream with the given options
// and reports how many times the handler ran. More than the number published
// means messages were redelivered while queued.
func countInvocations(t *testing.T, options ConsumerOptions, messages int, handlerDuration, observe time.Duration) int {
	t.Helper()

	b := testBus(t)
	ctx, cancel := context.WithTimeout(context.Background(), observe+60*time.Second)
	defer cancel()

	stream := fmt.Sprintf("PROBE_%d", time.Now().UnixNano())
	subject := fmt.Sprintf("probe.%d", time.Now().UnixNano())

	if err := b.EnsureStream(ctx, stream, subject); err != nil {
		t.Fatalf("ensuring stream: %v", err)
	}
	t.Cleanup(func() { _ = b.js.DeleteStream(context.Background(), stream) })

	for i := range messages {
		if err := b.Publish(ctx, subject, fmt.Sprintf("id-%d", i), map[string]int{"n": i}); err != nil {
			t.Fatalf("publish %d: %v", i, err)
		}
	}

	var (
		mu          sync.Mutex
		invocations int
	)

	stop, err := b.Consume(ctx, stream, "probe", options, func(_ context.Context, _ []byte) error {
		mu.Lock()
		invocations++
		mu.Unlock()
		time.Sleep(handlerDuration)
		return nil
	})
	if err != nil {
		t.Fatalf("consuming: %v", err)
	}
	defer stop()

	time.Sleep(observe)

	mu.Lock()
	defer mu.Unlock()
	return invocations
}

// Regression test for the duplicate-work bug, run as an A/B against the same
// workload: only the prefetch differs.
//
// A message's ack clock starts when the broker delivers it, not when a worker
// picks it up. So a message sitting at the back of a long prefetch queue waits
// for everything ahead of it and then still has to run itself - and if that
// total exceeds AckWait, the broker concludes the consumer died and gives the
// message to someone else. The work happens twice. For the analysis stage,
// where each message is a paid model call, that is money.
//
// Bounding prefetch to Workers*2 keeps the queue short enough that this cannot
// happen. JetStream's own default is 500.
//
// Gated because it deliberately sleeps: run with ACKWAIT_PROBE=1.
func TestPrefetchBoundPreventsRedelivery(t *testing.T) {
	if os.Getenv("ACKWAIT_PROBE") == "" {
		t.Skip("set ACKWAIT_PROBE=1 to run the redelivery probe")
	}

	const (
		messages        = 12
		handlerDuration = 1500 * time.Millisecond
		observe         = 25 * time.Second
	)

	// AckWait comfortably clears handlerDuration * (Prefetch/Workers) = 3s.
	bounded := ConsumerOptions{Workers: 2, Prefetch: 4, AckWait: 6 * time.Second, MaxDeliver: 5}

	// Same work, same AckWait, but every message is delivered up front - so
	// the last ones wait ~9s for their turn and time out at 6s.
	unbounded := ConsumerOptions{Workers: 2, Prefetch: 100, AckWait: 6 * time.Second, MaxDeliver: 5}

	withBound := countInvocations(t, bounded, messages, handlerDuration, observe)
	t.Logf("prefetch=4  (workers*2): %d invocations for %d messages", withBound, messages)

	withoutBound := countInvocations(t, unbounded, messages, handlerDuration, observe)
	t.Logf("prefetch=100 (unbounded): %d invocations for %d messages", withoutBound, messages)

	if withBound > messages {
		t.Errorf("bounded prefetch still redelivered: %d invocations for %d messages", withBound, messages)
	}
	if withoutBound <= messages {
		t.Errorf("unbounded prefetch did not reproduce the bug (%d invocations) - "+
			"the timings no longer demonstrate what this test is guarding against", withoutBound)
	}
}
