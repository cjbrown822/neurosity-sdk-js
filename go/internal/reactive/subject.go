// Package reactive provides tiny RxJS-inspired primitives (Subject and
// ReplaySubject) used internally to fan out values to multiple subscribers.
// Public API returns <-chan T; these primitives are the glue behind it.
package reactive

import (
	"context"
	"sync"
)

// Subject is a multi-subscriber value stream. Values pushed via Next are
// delivered to every live subscriber; slow subscribers are dropped rather than
// blocking the producer.
type Subject[T any] struct {
	mu       sync.Mutex
	subs     map[int]chan T
	nextID   int
	closed   bool
	buffer   int
}

// NewSubject returns a Subject with the given per-subscriber buffer depth.
func NewSubject[T any](buffer int) *Subject[T] {
	if buffer < 1 {
		buffer = 1
	}
	return &Subject[T]{subs: make(map[int]chan T), buffer: buffer}
}

// Subscribe returns a channel that receives every future value until ctx is
// cancelled or the subject is closed. The returned channel is closed by the
// subject when unsubscription happens.
func (s *Subject[T]) Subscribe(ctx context.Context) <-chan T {
	ch := make(chan T, s.buffer)
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		close(ch)
		return ch
	}
	id := s.nextID
	s.nextID++
	s.subs[id] = ch
	s.mu.Unlock()

	go func() {
		<-ctx.Done()
		s.mu.Lock()
		if c, ok := s.subs[id]; ok {
			delete(s.subs, id)
			close(c)
		}
		s.mu.Unlock()
	}()
	return ch
}

// Next pushes a value to every subscriber. Non-blocking: subscribers whose
// buffer is full miss this value.
func (s *Subject[T]) Next(v T) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	for _, ch := range s.subs {
		select {
		case ch <- v:
		default:
		}
	}
}

// Close terminates the subject and closes every subscriber channel.
func (s *Subject[T]) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	s.closed = true
	for id, ch := range s.subs {
		close(ch)
		delete(s.subs, id)
	}
}

// ReplaySubject remembers the most recent value and replays it to every new
// subscriber. Equivalent to RxJS ReplaySubject(1).
type ReplaySubject[T any] struct {
	mu      sync.Mutex
	latest  T
	hasVal  bool
	subject *Subject[T]
}

// NewReplaySubject returns a ReplaySubject with the given buffer depth.
func NewReplaySubject[T any](buffer int) *ReplaySubject[T] {
	return &ReplaySubject[T]{subject: NewSubject[T](buffer)}
}

// Subscribe returns a channel that first receives the cached latest value (if
// any) and then every subsequent Next.
func (r *ReplaySubject[T]) Subscribe(ctx context.Context) <-chan T {
	r.mu.Lock()
	latest, has := r.latest, r.hasVal
	r.mu.Unlock()

	ch := r.subject.Subscribe(ctx)
	if !has {
		return ch
	}

	// Prepend the cached value by tee-ing through a new channel.
	out := make(chan T, r.subject.buffer)
	go func() {
		defer close(out)
		select {
		case out <- latest:
		case <-ctx.Done():
			return
		}
		for v := range ch {
			select {
			case out <- v:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// Next updates the cached latest value and fans out.
func (r *ReplaySubject[T]) Next(v T) {
	r.mu.Lock()
	r.latest = v
	r.hasVal = true
	r.mu.Unlock()
	r.subject.Next(v)
}

// Latest returns the cached value and whether one has been published yet.
func (r *ReplaySubject[T]) Latest() (T, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.latest, r.hasVal
}

// Close terminates the underlying subject.
func (r *ReplaySubject[T]) Close() {
	r.subject.Close()
}
