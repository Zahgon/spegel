package option

type Option[T any] func(*T) error

func Apply[T any](cfg *T, opts ...Option[T]) error { _ = "STUB: not implemented"; return nil }
