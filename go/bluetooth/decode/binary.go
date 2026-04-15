package decode

import (
	"encoding/binary"
	"fmt"
	"math"

	"github.com/cjbrown822/neurosity-sdk-go/types"
)

// Binary layout, per src/api/bluetooth/utils/binaryBufferToEpoch.ts:
//
//	+-----------+--------+------------------+
//	| timestamp | marker | data (e1 ... eN) |
//	+-----------+--------+------------------+
//
// timestamp: 8 bytes big-endian uint64 (ms since epoch)
// marker:    2 bytes big-endian uint16 (classifier marker; not exposed yet)
// data:      channelCount × 8-byte big-endian float64
const (
	binTimestampSize = 8
	binMarkerSize    = 2
	binSampleFixed   = binTimestampSize + binMarkerSize
	binChannelSize   = 8
)

// Sample is one decoded BLE EEG sample.
type Sample struct {
	Timestamp int64
	Data      []float64
}

// SampleSize returns the byte size of one encoded sample for the given channel
// count.
func SampleSize(channels int) int { return binSampleFixed + channels*binChannelSize }

// Decode parses buf as channelCount-channel samples. Returns an error if buf
// length isn't a multiple of the sample size.
func Decode(buf []byte, channels int) ([]Sample, error) {
	sz := SampleSize(channels)
	if sz == 0 || len(buf)%sz != 0 {
		return nil, fmt.Errorf("binary decode: buffer %d not multiple of %d for %d channels", len(buf), sz, channels)
	}
	n := len(buf) / sz
	out := make([]Sample, n)
	for i := 0; i < n; i++ {
		off := i * sz
		ts := int64(binary.BigEndian.Uint64(buf[off : off+binTimestampSize]))
		off += binTimestampSize
		// Marker at off .. off+2 is currently discarded (see JS TODO).
		off += binMarkerSize
		data := make([]float64, channels)
		for ch := 0; ch < channels; ch++ {
			bits := binary.BigEndian.Uint64(buf[off : off+binChannelSize])
			data[ch] = math.Float64frombits(bits)
			off += binChannelSize
		}
		out[i] = Sample{Timestamp: ts, Data: data}
	}
	return out, nil
}

// SamplesToEpoch packs a fixed-size run of samples into an Epoch using the
// device's channel names / sampling rate. Used for the "raw" BLE stream.
func SamplesToEpoch(samples []Sample, info types.BaseInfo) types.Epoch {
	channels := len(info.ChannelNames)
	data := make(types.AmplitudeByChannel, channels)
	for ch := 0; ch < channels; ch++ {
		data[ch] = make([]float64, len(samples))
		for i, s := range samples {
			if ch < len(s.Data) {
				data[ch][i] = s.Data[ch]
			}
		}
	}
	if len(samples) > 0 {
		info.StartTime = float64(samples[0].Timestamp)
	}
	return types.Epoch{
		Data: data,
		Info: types.EpochInfo{BaseInfo: info},
	}
}
