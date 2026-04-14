package cloud

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestParseSSE(t *testing.T) {
	stream := strings.Join([]string{
		"event: put",
		`data: {"path":"/","data":{"battery":42}}`,
		"",
		"event: patch",
		`data: {"path":"/","data":{"battery":43}}`,
		"",
		"event: keep-alive",
		"data: null",
		"",
	}, "\n") + "\n"

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	ch := make(chan SSEResult, 8)
	errCh := make(chan error, 1)
	go func() {
		errCh <- parseSSE(ctx, strings.NewReader(stream), ch)
		close(ch)
	}()

	var events []SSEEvent
	for r := range ch {
		if r.Err != nil {
			t.Fatalf("unexpected error: %v", r.Err)
		}
		events = append(events, r.Event)
	}
	if err := <-errCh; err != nil {
		t.Fatalf("parseSSE err: %v", err)
	}
	if len(events) != 3 {
		t.Fatalf("got %d events, want 3: %+v", len(events), events)
	}
	if events[0].Event != "put" || events[0].Path != "/" {
		t.Errorf("event 0: %+v", events[0])
	}
	if events[1].Event != "patch" {
		t.Errorf("event 1: %+v", events[1])
	}
	if events[2].Event != "keep-alive" {
		t.Errorf("event 2: %+v", events[2])
	}
}

func TestParseSSEMultilineData(t *testing.T) {
	// Two 'data:' lines should be joined with \n per spec.
	stream := "event: put\ndata: {\"path\":\"/x\",\ndata: \"data\":{\"v\":1}}\n\n"

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	ch := make(chan SSEResult, 4)
	errCh := make(chan error, 1)
	go func() {
		errCh <- parseSSE(ctx, strings.NewReader(stream), ch)
		close(ch)
	}()

	got := <-ch
	if got.Err != nil {
		t.Fatalf("err: %v", got.Err)
	}
	if got.Event.Event != "put" || got.Event.Path != "/x" {
		t.Fatalf("unexpected event: %+v", got.Event)
	}
}
