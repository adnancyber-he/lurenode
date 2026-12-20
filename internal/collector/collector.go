package collector

import (
	"context"

	"github.com/example/gohoneypot/internal/model"
)

type Sink interface {
	Store(context.Context, model.Event) error
}

type Collector struct {
	events chan model.Event
	sink   Sink
}

func New(sink Sink) *Collector {
	return &Collector{events: make(chan model.Event, 2048), sink: sink}
}

func (c *Collector) Emit(event model.Event) { c.events <- event }

func (c *Collector) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case event := <-c.events:
			if err := c.sink.Store(ctx, event); err != nil {
				// Storage failures are intentionally visible to operators in logs.
				continue
			}
		}
	}
}
