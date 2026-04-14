package decode

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
)

func TestDecodeRoundTrip(t *testing.T) {
	channels := 3
	want := []Sample{
		{Timestamp: 1_700_000_000_000, Data: []float64{1.0, -2.5, 3.14159}},
		{Timestamp: 1_700_000_000_001, Data: []float64{4.0, 5.0, 6.0}},
	}

	var buf bytes.Buffer
	for _, s := range want {
		_ = binary.Write(&buf, binary.BigEndian, uint64(s.Timestamp))
		_ = binary.Write(&buf, binary.BigEndian, uint16(0))
		for _, v := range s.Data {
			_ = binary.Write(&buf, binary.BigEndian, math.Float64bits(v))
		}
	}

	got, err := Decode(buf.Bytes(), channels)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("got %d samples want %d", len(got), len(want))
	}
	for i := range got {
		if got[i].Timestamp != want[i].Timestamp {
			t.Errorf("sample %d ts: got %d want %d", i, got[i].Timestamp, want[i].Timestamp)
		}
		for j := range got[i].Data {
			if got[i].Data[j] != want[i].Data[j] {
				t.Errorf("sample %d ch %d: got %v want %v", i, j, got[i].Data[j], want[i].Data[j])
			}
		}
	}
}

func TestDecodeRejectsPartial(t *testing.T) {
	if _, err := Decode([]byte{0x01, 0x02, 0x03}, 2); err == nil {
		t.Fatal("expected error on misaligned buffer")
	}
}
