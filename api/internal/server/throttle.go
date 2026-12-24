package server

import (
	"context"
	"io"
	"time"

	"github.com/juju/ratelimit"
)

// throttle is one download speed that everyone using it shares; nil has no limit.
type throttle struct{ bucket *ratelimit.Bucket }

// newThrottle allows kbps KB (1000 bytes) a second in all, with a burst of up to a second's worth.
func newThrottle(kbps int64) *throttle {
	if kbps <= 0 {
		return nil
	}
	rate := kbps * 1000
	return &throttle{ratelimit.NewBucketWithRate(float64(rate), max(rate, 64<<10))}
}

// file reads f no faster than t allows, until ctx (the request) ends.
func (t *throttle) file(ctx context.Context, f io.ReadSeeker) io.ReadSeeker {
	if t == nil {
		return f
	}
	return &throttled{f, ctx, t.bucket}
}

type throttled struct {
	io.ReadSeeker
	ctx    context.Context
	bucket *ratelimit.Bucket
}

func (r *throttled) Read(p []byte) (int, error) {
	n, err := r.ReadSeeker.Read(p[:min(len(p), 64<<10)])
	if n == 0 {
		return n, err
	}
	if d := r.bucket.Take(int64(n)); d > 0 {
		wait := time.NewTimer(d)
		defer wait.Stop()
		select {
		case <-wait.C:
		case <-r.ctx.Done():
			return 0, r.ctx.Err()
		}
	}
	return n, err
}
