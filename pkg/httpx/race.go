package httpx

import (
	"context"
	"net/netip"
)

type happyEyeballsResult[T any] struct {
	val T
	err error
}

type HappyEyeballsCallback[T any] func(context.Context, netip.Addr) (T, error)

func HappyEyeballs[T any](ctx context.Context, ipAddrs []netip.Addr, cb HappyEyeballsCallback[T]) (T, error) {
	_ = "STUB: not implemented"
	return *new(T), nil
}

// Sort addresses with priotiry for IP6.

// Cancelable context per race.

// Race every address.

// Delay in between dials.

// TODO: Add jitter to request firing.

// Wait for first result.

// Return error when all failed.

func sortIPAddrs(ipAddrs []netip.Addr) []netip.Addr { _ = "STUB: not implemented"; return nil }
