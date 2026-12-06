package handlerutil

import "context"

type probeContextKey struct{}

var probeContextKeyVal = probeContextKey{}

// probeContext carries the two independent facts a model probe needs: that it
// is a probe (so routing may bypass breakers, affinity and availability), and
// whether the probe should be metered as usage. The health scheduler sets the
// first and not the second; a manual dashboard Test sets both, matching the
// Node dashboard where the Test button travels through the normal /v1 lane.
type probeContext struct {
	recordUsage bool
}

// WithProbeContext marks a context as belonging to a model test probe that is
// not metered. Automatic health probes use this.
func WithProbeContext(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, probeContextKeyVal, probeContext{})
}

// WithMeteredProbeContext marks a context as a probe whose real completion is
// operator-requested and must appear in usage. Manual Test / Test models use
// this; the routing gates still read IsProbeContext.
func WithMeteredProbeContext(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, probeContextKeyVal, probeContext{recordUsage: true})
}

// IsProbeContext reports whether the context belongs to a model test probe.
func IsProbeContext(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	_, ok := ctx.Value(probeContextKeyVal).(probeContext)
	return ok
}

// ProbeRecordsUsage reports whether this probe is a manual Test whose usage
// must be written. A context that is not a probe answers false.
func ProbeRecordsUsage(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	v, ok := ctx.Value(probeContextKeyVal).(probeContext)
	return ok && v.recordUsage
}
