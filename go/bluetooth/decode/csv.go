package decode

import (
	"strconv"
	"strings"

	"github.com/cjbrown822/neurosity-sdk-go/types"
)

// CSVToEpoch parses the Crown's CSV epoch format — columns are channels,
// rows are samples, and each row ends with the chunk delimiter. Mirrors the
// structure of src/api/bluetooth/utils/csvBufferToEpoch.ts.
func CSVToEpoch(rows []string, info types.BaseInfo) types.Epoch {
	channels := len(info.ChannelNames)
	data := make(types.AmplitudeByChannel, channels)
	for ch := 0; ch < channels; ch++ {
		data[ch] = make([]float64, 0, len(rows))
	}
	for _, row := range rows {
		cols := strings.Split(row, ",")
		for ch := 0; ch < channels && ch < len(cols); ch++ {
			v, err := strconv.ParseFloat(strings.TrimSpace(cols[ch]), 64)
			if err != nil {
				v = 0
			}
			data[ch] = append(data[ch], v)
		}
	}
	return types.Epoch{Data: data, Info: types.EpochInfo{BaseInfo: info}}
}
