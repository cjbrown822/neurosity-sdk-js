package reactive

import (
	"context"
	"testing"
	"time"
)

func TestSubjectFanOut(t *testing.T) {
	s := NewSubject[int](4)
	defer s.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	a := s.Subscribe(ctx)
	b := s.Subscribe(ctx)

	go func() {
		for i := 0; i < 3; i++ {
			s.Next(i)
		}
	}()

	want := []int{0, 1, 2}
	for _, w := range want {
		select {
		case got := <-a:
			if got != w {
				t.Fatalf("subscriber a: got %d want %d", got, w)
			}
		case <-time.After(time.Second):
			t.Fatal("subscriber a: timeout")
		}
		select {
		case got := <-b:
			if got != w {
				t.Fatalf("subscriber b: got %d want %d", got, w)
			}
		case <-time.After(time.Second):
			t.Fatal("subscriber b: timeout")
		}
	}
}

func TestSubjectUnsubscribeOnContextCancel(t *testing.T) {
	s := NewSubject[int](1)
	defer s.Close()

	ctx, cancel := context.WithCancel(context.Background())
	ch := s.Subscribe(ctx)
	cancel()

	// Drain; the channel should be closed soon.
	deadline := time.After(time.Second)
	for {
		select {
		case _, ok := <-ch:
			if !ok {
				return
			}
		case <-deadline:
			t.Fatal("channel never closed after ctx cancellation")
		}
	}
}

func TestReplaySubjectReplaysLatest(t *testing.T) {
	r := NewReplaySubject[string](2)
	defer r.Close()

	r.Next("first")
	r.Next("second")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch := r.Subscribe(ctx)
	select {
	case got := <-ch:
		if got != "second" {
			t.Fatalf("got %q want %q", got, "second")
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for replayed value")
	}
}
