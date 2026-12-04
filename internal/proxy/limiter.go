package proxy

import (
	"context"
	"errors"
	"io"
	"syscall"
	"time"
)

type limiter chan struct{}

func (l limiter) acquire(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case l <- struct{}{}:
		if err := ctx.Err(); err != nil {
			l.release()
			return err
		}
		return nil
	}
}

func (l limiter) release() { <-l }

var retryDelays = [...]time.Duration{800 * time.Millisecond, 1600 * time.Millisecond}

func waitRetry(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return ctx.Err()
	}
}

func retryStatus(status int) bool {
	return status == 429 || status == 502 || status == 503
}

func retryConnection(err error) bool {
	return errors.Is(err, syscall.ECONNRESET) || errors.Is(err, syscall.EPIPE) ||
		errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)
}
