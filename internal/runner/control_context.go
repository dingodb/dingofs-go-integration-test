package runner

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/control"
)

type controlContextKey struct{}

func withControlContext(ctx context.Context, c *control.Controller) context.Context {
	if c == nil {
		return ctx
	}
	return context.WithValue(ctx, controlContextKey{}, c)
}

func attachControlContext(ctx context.Context, c *cases.CaseContext) *cases.CaseContext {
	c.CacheControl, _ = ctx.Value(jointCacheContextKey{}).(cachegroup.Controller)
	controller, _ := ctx.Value(controlContextKey{}).(*control.Controller)
	if controller != nil {
		c.Quota, c.DirStat, c.Warmup, c.Trash = controller, controller, controller, controller
	}
	return c
}
