package bus

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const (
	SubjectDocumentsRaw    = "documents.raw"
	SubjectEventsExtracted = "events.extracted"

	StreamDocuments   = "DOCUMENTS"
	StreamExtractions = "EXTRACTIONS"
)

const streamMaxAge = 7 * 24 * time.Hour

const dedupWindow = 5 * time.Minute

type Bus struct {
	conn *nats.Conn
	js   jetstream.JetStream
}

func Connect(ctx context.Context, url string) (*Bus, error) {
	if url == "" {
		url = nats.DefaultURL
	}

	conn, err := nats.Connect(url,
		nats.MaxReconnects(-1),
		nats.ReconnectWait(2*time.Second),
	)
	if err != nil {
		return nil, fmt.Errorf("connecting to nats at %s: %w", url, err)
	}

	js, err := jetstream.New(conn)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("opening jetstream: %w", err)
	}

	return &Bus{conn: conn, js: js}, nil
}

func (b *Bus) Close() {
	if b.conn != nil {
		_ = b.conn.Drain()
	}
}

func (b *Bus) EnsureStream(ctx context.Context, name string, subjects ...string) error {
	_, err := b.js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name:       name,
		Subjects:   subjects,
		Storage:    jetstream.FileStorage,
		Retention:  jetstream.LimitsPolicy,
		MaxAge:     streamMaxAge,
		Duplicates: dedupWindow,
	})
	if err != nil {
		return fmt.Errorf("ensuring stream %s: %w", name, err)
	}
	return nil
}

func (b *Bus) Publish(ctx context.Context, subject, id string, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encoding %s: %w", subject, err)
	}

	msg := &nats.Msg{Subject: subject, Data: data}
	if id != "" {
		msg.Header = nats.Header{jetstream.MsgIDHeader: []string{id}}
	}

	if _, err := b.js.PublishMsg(ctx, msg); err != nil {
		return fmt.Errorf("publishing to %s: %w", subject, err)
	}
	return nil
}

type Handler func(ctx context.Context, data []byte) error

type ConsumerOptions struct {
	Workers    int
	Prefetch   int
	AckWait    time.Duration
	MaxDeliver int
	BackOff    []time.Duration
}

func DefaultConsumerOptions() ConsumerOptions {
	return ConsumerOptions{
		Workers:    4,
		AckWait:    2 * time.Minute,
		MaxDeliver: 5,
		BackOff: []time.Duration{
			5 * time.Second,
			30 * time.Second,
			2 * time.Minute,
			10 * time.Minute,
		},
	}
}

func (b *Bus) Consume(ctx context.Context, stream, durable string, options ConsumerOptions, handler Handler) (func(), error) {
	if options.Workers < 1 {
		options.Workers = 1
	}
	if options.Prefetch < 1 {
		options.Prefetch = options.Workers * 2
	}

	s, err := b.js.Stream(ctx, stream)
	if err != nil {
		return nil, fmt.Errorf("opening stream %s: %w", stream, err)
	}

	consumer, err := s.CreateOrUpdateConsumer(ctx, jetstream.ConsumerConfig{
		Durable:    durable,
		AckPolicy:  jetstream.AckExplicitPolicy,
		MaxDeliver: options.MaxDeliver,
		BackOff:    options.BackOff,
		AckWait:    options.AckWait,
	})
	if err != nil {
		return nil, fmt.Errorf("creating consumer %s on %s: %w", durable, stream, err)
	}

	var (
		work    = make(chan jetstream.Msg)
		done    = make(chan struct{})
		workers sync.WaitGroup
	)

	for range options.Workers {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for {
				select {
				case <-done:
					return
				case msg := <-work:
					if err := handler(ctx, msg.Data()); err != nil {
						// Nak rather than terminate: the retry budget above
						// decides when to give up, so a broker blip and a
						// genuinely bad payload are not treated the same here.
						_ = msg.Nak()
						continue
					}
					_ = msg.Ack()
				}
			}
		}()
	}

	consumeCtx, err := consumer.Consume(func(msg jetstream.Msg) {
		select {
		case work <- msg:
		case <-done:
			// Shutting down. Leaving it unacked is correct - the broker
			// redelivers it to whoever is still running.
		}
	}, jetstream.PullMaxMessages(options.Prefetch))

	if err != nil {
		close(done)
		workers.Wait()
		return nil, fmt.Errorf("consuming %s: %w", durable, err)
	}

	return func() {
		consumeCtx.Stop()
		close(done)
		workers.Wait()
	}, nil
}
