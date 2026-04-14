package decode

import (
	"encoding/json"
)

// DecodeJSONChunks collects delimited-JSON frames from a Stitcher and emits
// each successfully-parsed object. Invalid JSON is skipped.
// Mirrors src/api/bluetooth/utils/decodeJSONChunks.ts.
func DecodeJSONChunks[T any](s *Stitcher, chunk []byte) []T {
	frames := s.Feed(string(chunk))
	out := make([]T, 0, len(frames))
	for _, f := range frames {
		var v T
		if err := json.Unmarshal([]byte(f), &v); err != nil {
			continue
		}
		out = append(out, v)
	}
	return out
}
