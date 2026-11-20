package observation

import (
	"context"
	"time"
)

type Collector func(context.Context, string, string)
type key struct{}

func WithCollector(ctx context.Context, c Collector) context.Context {
	return context.WithValue(ctx, key{}, c)
}
func Capture(ctx context.Context, phase, role string) {
	if c, ok := ctx.Value(key{}).(Collector); ok {
		c(ctx, phase, role)
	}
}

// During samples immediately and periodically until the caller joins the sampler.
func During(ctx context.Context, phase, role string) func() {
	c, ok := ctx.Value(key{}).(Collector)
	if !ok {
		return func() {}
	}
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		for {
			c(ctx, phase, role)
			select {
			case <-ctx.Done():
				return
			case <-stop:
				return
			case <-time.After(100 * time.Millisecond):
			}
		}
	}()
	return func() { close(stop); <-done }
}
