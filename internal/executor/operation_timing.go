package executor

import (
	"context"
	"slices"
	"time"
)

// HelperTiming measures mount validation and the operation body with the
// helper's monotonic clock. Wall timestamps only correlate logs on that host.
// Duration excludes frame decoding and reply encoding/transport.
type HelperTiming struct {
	StartedUnixNano            int64         `json:"started_unix_nano"`
	CompletedUnixNano          int64         `json:"completed_unix_nano"`
	Duration                   time.Duration `json:"duration"`
	ValidationDuration         time.Duration `json:"validation_duration"`
	OperationStartedUnixNano   int64         `json:"operation_started_unix_nano,omitempty"`
	OperationCompletedUnixNano int64         `json:"operation_completed_unix_nano,omitempty"`
	OperationDuration          time.Duration `json:"operation_duration"`
	OperationExecuted          bool          `json:"operation_executed"`
}

// OperationTiming starts after the Supervisor mutex has been acquired. Its
// duration includes encoding, scheduling, transport, helper work and decoding.
// Relative elapsed values use the parent's monotonic phase origin; subtracting
// wall timestamps from different processes is not required for SLA analysis.
type OperationTiming struct {
	StartedUnixNano     int64         `json:"started_unix_nano"`
	CompletedUnixNano   int64         `json:"completed_unix_nano"`
	Duration            time.Duration `json:"duration"`
	PhaseOriginUnixNano int64         `json:"phase_origin_unix_nano,omitempty"`
	StartedElapsed      time.Duration `json:"started_elapsed,omitempty"`
	CompletedElapsed    time.Duration `json:"completed_elapsed,omitempty"`
	Helper              *HelperTiming `json:"helper,omitempty"`
}

func cloneEvent(event Event) Event {
	if event.Final != nil {
		final := *event.Final
		event.Final = &final
	}
	if event.Publication != nil {
		v := *event.Publication
		event.Publication = &v
	}
	event.Names = slices.Clone(event.Names)
	if event.Metadata != nil {
		value := *event.Metadata
		event.Metadata = &value
	}
	if event.Exists != nil {
		value := *event.Exists
		event.Exists = &value
	}
	if event.Timing != nil {
		value := *event.Timing
		if value.Helper != nil {
			helper := *value.Helper
			value.Helper = &helper
		}
		event.Timing = &value
	}
	return event
}

type operationTraceKey struct{}

type operationTrace struct {
	phase   string
	attempt int
	origin  time.Time
}

// WithOperationTrace associates requests in one observation round with its
// phase origin. Request outcomes and timeout budgets are unchanged.
func WithOperationTrace(ctx context.Context, phase string, attempt int, origin time.Time) context.Context {
	if phase == "" || attempt < 1 || origin.IsZero() {
		return ctx
	}
	return context.WithValue(ctx, operationTraceKey{}, operationTrace{phase: phase, attempt: attempt, origin: origin})
}

func attachOperationTrace(event *Event, ctx context.Context, started, completed time.Time) {
	trace, ok := ctx.Value(operationTraceKey{}).(operationTrace)
	if !ok {
		return
	}
	event.Phase, event.Attempt = trace.phase, trace.attempt
	event.Timing.PhaseOriginUnixNano = trace.origin.UnixNano()
	event.Timing.StartedElapsed = started.Sub(trace.origin)
	event.Timing.CompletedElapsed = completed.Sub(trace.origin)
}
