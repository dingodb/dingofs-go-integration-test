package posix

import (
	"context"
	"dingofs-test/internal/cachepath"
	"net"
)

func ClearLocalCacheViaAPI(ctx context.Context, port int) (cachepath.CacheClearEvidence, error) {
	return cachepath.ExpireDiskCache(ctx, net.IPv4(127, 0, 0, 1), port, func() error { return nil })
}
