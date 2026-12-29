package cachegroup

import (
	"context"
	"dingofs-test/internal/cachepath"
)

type ExpiryController interface {
	Controller
	ExpireCache(context.Context) (cachepath.CacheClearEvidence, error)
}

func (s *Session) ExpireCache(ctx context.Context) (cachepath.CacheClearEvidence, error) {
	r, err := s.diskObservation(ctx, "member1", "expire_cache", "")
	if r.Expiry == nil {
		return cachepath.CacheClearEvidence{}, err
	}
	return *r.Expiry, err
}

const RemoteFillThreshold = 10 << 20
