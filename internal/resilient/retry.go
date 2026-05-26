package resilient

import (
	"context"
	"time"

	"github.com/spegel-org/spegel/internal/option"
)

type unrecoverableError struct {
	error
}

func Unrecoverable(err error) error { _ = "STUB: not implemented"; return nil }

type DelayFunc func(attempt int, err error) time.Duration

func NoDelay() DelayFunc { _ = "STUB: not implemented"; return *new(DelayFunc) }

func FixedDelay(delay time.Duration) DelayFunc { _ = "STUB: not implemented"; return *new(DelayFunc) }

func BackoffDelay(start, limit time.Duration) DelayFunc {
	_ = "STUB: not implemented"
	return *new(DelayFunc)
}

type OnRetryFunc func(attempt int, err error)

type RetryConfig struct {
	OnRetry       OnRetryFunc
	LastErrorOnly bool
}

type RetryOption = option.Option[RetryConfig]

func WithOnRetry(onRetry OnRetryFunc) RetryOption {
	_ = "STUB: not implemented"
	return *new(RetryOption)
}

func WithLastErrorOnly() RetryOption { _ = "STUB: not implemented"; return *new(RetryOption) }

func Retry(ctx context.Context, attempts int, delay DelayFunc, fn func(ctx context.Context) error, opts ...RetryOption) error {
	_ = "STUB: not implemented"
	return nil
}

func RetryValue[T any](ctx context.Context, attempts int, delay DelayFunc, fn func(ctx context.Context) (T, error), opts ...RetryOption) (T, error) {
	_ = "STUB: not implemented"
	return *new(T), nil
}
