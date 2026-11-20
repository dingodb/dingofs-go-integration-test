package cachegroup

import (
	"context"
	"dingofs-test/internal/metrics"
)

type MetricsEvidence = metrics.MetricsEvidence

func CollectDiskMetrics(ctx context.Context, e MetricsEvidence) MetricsEvidence {
	return metrics.CollectDiskMetrics(ctx, e)
}
