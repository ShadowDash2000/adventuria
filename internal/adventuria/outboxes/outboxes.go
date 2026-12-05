package outboxes

import (
	"adventuria/internal/adventuria/errs"
	"adventuria/internal/adventuria/model"
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"
)

type repository interface {
	Create(ctx context.Context, outbox *model.OutboxInfo) (*model.OutboxInfo, error)
	Update(ctx context.Context, outbox *model.OutboxInfo) (*model.OutboxInfo, error)
	GetAndLockNextPending(ctx context.Context) (*model.OutboxInfo, error)
	UpdateStatus(ctx context.Context, id string, status model.OutboxStatus) error
}

type Outboxes struct {
	logger     *slog.Logger
	repository repository

	stop     chan struct{}
	stopOnce sync.Once
	wg       sync.WaitGroup
}

func NewOutboxes(logger *slog.Logger, repository repository) *Outboxes {
	return &Outboxes{
		logger:     logger,
		repository: repository,
		stop:       make(chan struct{}),
	}
}

func (o *Outboxes) Start(ctx context.Context) {
	o.wg.Go(func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-o.stop:
				return
			case <-ticker.C:
				o.processAllPending(ctx)
			}
		}
	})
}

func (o *Outboxes) Stop() {
	o.stopOnce.Do(func() {
		close(o.stop)
	})

	o.wg.Wait()
}

func (o *Outboxes) processAllPending(ctx context.Context) {
	for {
		outbox, err := o.repository.GetAndLockNextPending(ctx)
		if err != nil {
			if errors.Is(err, errs.ErrNoPendingOutbox) {
				break
			}
			break
		}

		err = o.process(ctx, outbox)
		if err != nil {
			o.logger.Error("Failed to process outbox", "outbox_id", outbox.ID(), "error", err)
		}
	}
}

func (o *Outboxes) process(ctx context.Context, outbox *model.OutboxInfo) error {
	outboxDef, ok := Get(outbox.Type())
	if !ok {
		return o.repository.UpdateStatus(ctx, outbox.ID(), model.OutboxStatusFailed)
	}

	err := outboxDef.Process(ctx, outbox.Payload())
	if err != nil {
		return o.repository.UpdateStatus(ctx, outbox.ID(), model.OutboxStatusFailed)
	}

	return o.repository.UpdateStatus(ctx, outbox.ID(), model.OutboxStatusCompleted)
}

func (o *Outboxes) Save(ctx context.Context, outbox *model.OutboxInfo) (*model.OutboxInfo, error) {
	if outbox.IsNew() {
		return o.repository.Create(ctx, outbox)
	}

	return o.repository.Update(ctx, outbox)
}
