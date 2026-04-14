// Package decode contains framing and codec helpers for Neurosity Bluetooth
// payloads. Each characteristic uses one of three payload flavors — binary
// (for raw brainwaves), CSV (for legacy metrics), or delimited JSON (for
// status/focus/calm).
package decode

import "strings"

// Stitcher reassembles BLUETOOTH_CHUNK_DELIMITER-separated frames across BLE
// notifications. It is stateful — one Stitcher per characteristic subscription.
// Ported from src/api/bluetooth/utils/stitch.ts.
type Stitcher struct {
	delimiter string
	remainder string
}

// NewStitcher returns a Stitcher for the given delimiter.
func NewStitcher(delimiter string) *Stitcher { return &Stitcher{delimiter: delimiter} }

// Feed returns zero or more complete frames (delimiter-stripped) from the new
// chunk. Incomplete tails are buffered for the next call.
func (s *Stitcher) Feed(chunk string) []string {
	buf := s.remainder + chunk
	if !strings.Contains(buf, s.delimiter) {
		s.remainder = buf
		return nil
	}
	// Find the last delimiter so an incomplete tail becomes the next remainder.
	lastIdx := strings.LastIndex(buf, s.delimiter)
	head := buf[:lastIdx]
	tail := buf[lastIdx+len(s.delimiter):]
	s.remainder = tail
	// Head may contain multiple delimiter-separated frames.
	var out []string
	for _, frame := range strings.Split(head, s.delimiter) {
		if frame != "" {
			out = append(out, frame)
		}
	}
	return out
}
