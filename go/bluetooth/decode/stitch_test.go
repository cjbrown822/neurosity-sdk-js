package decode

import (
	"reflect"
	"testing"
)

func TestStitcherBuffersIncompleteTail(t *testing.T) {
	s := NewStitcher(";")

	if got := s.Feed("abc"); len(got) != 0 {
		t.Fatalf("expected no frames, got %v", got)
	}
	got := s.Feed("def;ghi")
	want := []string{"abcdef"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	// Next call starts from "ghi" remainder.
	got = s.Feed(";more;tail")
	want = []string{"ghi", "more"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}
