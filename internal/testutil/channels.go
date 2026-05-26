package testutil

import (
	"testing"
)

func RequireChannelReceive[T any](t *testing.T, ch <-chan T) { _ = "STUB: not implemented"; return }

func RequireChannelOpen[T any](t *testing.T, ch <-chan T) { _ = "STUB: not implemented"; return }

func RequireChannelClosed[T any](t *testing.T, ch <-chan T) { _ = "STUB: not implemented"; return }
