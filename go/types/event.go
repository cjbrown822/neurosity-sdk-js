package types

// Event pairs a stream value with an optional error so a single channel can
// signal both cases. Errors are terminal for a subscription.
type Event[T any] struct {
	Value T
	Err   error
}
