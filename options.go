package options

// Option is a functional options for type T.
type Option[T any] func(*T)

// Apply creates a new object of type T and applies options to it.
func Apply[T any](options ...Option[T]) T {
	var cfg T
	ApplyTo(&cfg, options...)
	return cfg
}

// ApplyTo applies a list of options to an existing object.
func ApplyTo[T any](cfg *T, options ...Option[T]) {
	for _, opt := range options {
		if opt != nil {
			opt(cfg)
		}
	}
}

// ApplyWithDefault applies options to a provided default value.
func ApplyWithDefault[T any](def T, options ...Option[T]) T {
	ApplyTo(&def, options...)
	return def
}

// Combine merges multiple options into a single Option.
func Combine[T any](options ...Option[T]) Option[T] {
	return func(cfg *T) {
		ApplyTo(cfg, options...)
	}
}

// Make creates a constructor for Option[T] given a setter function.
func Make[T, V any](fn func(*T, V)) func(V) Option[T] {
	return func(value V) Option[T] {
		return func(cfg *T) {
			fn(cfg, value)
		}
	}
}
