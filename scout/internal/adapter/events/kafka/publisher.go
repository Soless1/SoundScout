package kafka

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

const (
	queueCapacity = 2000
	retryDelay    = 500 * time.Millisecond
	flushTimeout  = 5 * time.Second
	batchTimeout  = 100 * time.Millisecond
	maxBatchSize  = 100
)

type publisher struct {
	writer *kafka.Writer
	queue  chan entity.Event
	logger *zap.Logger
}

func NewPublisher(brokers []string, topic string, logger *zap.Logger) *publisher {
	return &publisher{
		writer: &kafka.Writer{
			Addr:         kafka.TCP(brokers...),
			Topic:        topic,
			Balancer:     &kafka.Hash{},
			RequiredAcks: kafka.RequireAll,
			BatchTimeout: batchTimeout,
			ReadTimeout:  flushTimeout,
			WriteTimeout: flushTimeout,
		},
		queue:  make(chan entity.Event, queueCapacity),
		logger: logger,
	}
}

func (p *publisher) Publish(ctx context.Context, event entity.Event) error {
	select {
	case p.queue <- event:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (p *publisher) Run(ctx context.Context) error {
	for {
		select {
		case event := <-p.queue:
			batch := p.collect(event)
			if err := p.deliver(ctx, batch); err != nil {
				p.flush(batch)
				return nil
			}
		case <-ctx.Done():
			p.flush(nil)
			return nil
		}
	}
}

func (p *publisher) collect(first entity.Event) []entity.Event {
	batch := make([]entity.Event, 0, maxBatchSize)
	batch = append(batch, first)
	for len(batch) < maxBatchSize {
		select {
		case event := <-p.queue:
			batch = append(batch, event)
		default:
			return batch
		}
	}
	return batch
}

func (p *publisher) deliver(ctx context.Context, batch []entity.Event) error {
	messages := make([]kafka.Message, 0, len(batch))
	for _, event := range batch {
		raw, err := json.Marshal(event)
		if err != nil {
			return err
		}
		messages = append(messages, kafka.Message{
			Key:   []byte(strconv.FormatUint(event.JobID, 10)),
			Value: raw,
		})
	}
	for {
		err := p.writer.WriteMessages(ctx, messages...)
		if err == nil {
			return nil
		} else if ctx.Err() != nil {
			return ctx.Err()
		}
		p.logger.Warn("publish crawler events; retrying", zap.Int("events", len(batch)), zap.Error(err))
		timer := time.NewTimer(retryDelay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func (p *publisher) flush(pending []entity.Event) {
	ctx, cancel := context.WithTimeout(context.Background(), flushTimeout)
	defer cancel()
	if len(pending) > 0 {
		if err := p.deliver(ctx, pending); err != nil {
			p.logger.Error("events remain unpublished at shutdown", zap.Int("events", len(pending)), zap.Error(err))
			return
		}
	}
	for {
		select {
		case event := <-p.queue:
			if err := p.deliver(ctx, p.collect(event)); err != nil {
				p.logger.Error("flush event queue", zap.Error(err))
				return
			}
		default:
			return
		}
	}
}

func (p *publisher) Close() error {
	return p.writer.Close()
}
