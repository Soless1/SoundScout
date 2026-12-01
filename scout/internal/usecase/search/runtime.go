package search

import (
	"context"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"go.uber.org/zap"
)

type eventPublisher interface {
	Publish(ctx context.Context, event entity.Event) error
}

//go:generate mockgen -source=runtime.go -destination=mocks/runtime_mock.go -package=mocks

type Runtime struct {
	slots     chan uint8
	publisher eventPublisher
	logger    *zap.Logger
}

func NewRuntime(publisher eventPublisher, logger *zap.Logger, workers int) *Runtime {
	runtime := &Runtime{
		slots:     make(chan uint8, workers),
		publisher: publisher,
		logger:    logger,
	}
	for i := 0; i < workers; i++ {
		runtime.slots <- uint8(i + 1)
	}
	return runtime
}

func (r *Runtime) Workers() int {
	return cap(r.slots)
}

func (r *Runtime) Acquire(ctx context.Context) (uint8, error) {
	select {
	case worker := <-r.slots:
		return worker, nil
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}

func (r *Runtime) Release(worker uint8) {
	r.slots <- worker
}
