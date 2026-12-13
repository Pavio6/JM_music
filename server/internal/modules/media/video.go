package media

import (
	"bytes"
	"github.com/abema/go-mp4"
)

// Inspect only the required MP4 headers, not a sample array sized by untrusted metadata.
// This local AVC profile validates the container, not every decoded video frame.
func videoDuration(data []byte) int {
	if len(data) < 32 || string(data[4:8]) != "ftyp" {
		return 0
	}
	r := bytes.NewReader(data)
	payload, e := mp4.ExtractBox(r, nil, mp4.BoxPath{mp4.BoxTypeMdat()})
	if e != nil || len(payload) != 1 || payload[0].Size <= payload[0].HeaderSize || payload[0].Offset > uint64(len(data)) || payload[0].Size > uint64(len(data))-payload[0].Offset {
		return 0
	}
	movies, e := mp4.ExtractBoxWithPayload(r, nil, mp4.BoxPath{mp4.BoxTypeMoov(), mp4.BoxTypeMvhd()})
	if e != nil || len(movies) != 1 {
		return 0
	}
	m, ok := movies[0].Payload.(*mp4.Mvhd)
	if !ok || m.Timescale == 0 || m.GetDuration() > uint64(m.Timescale)*7200 {
		return 0
	}
	path := mp4.BoxPath{mp4.BoxTypeMoov(), mp4.BoxTypeTrak(), mp4.BoxTypeMdia(), mp4.BoxTypeMinf(), mp4.BoxTypeStbl(), mp4.BoxTypeStsd(), mp4.BoxTypeAvc1()}
	tracks, e := mp4.ExtractBoxWithPayload(r, nil, path)
	if e != nil || len(tracks) != 1 {
		return 0
	}
	v, ok := tracks[0].Payload.(*mp4.VisualSampleEntry)
	if !ok || v.Width == 0 || v.Height == 0 || v.Width > 4096 || v.Height > 4096 {
		return 0
	}
	config, e := mp4.ExtractBox(r, nil, append(path, mp4.BoxTypeAvcC()))
	if e != nil || len(config) != 1 {
		return 0
	}
	return int(m.GetDuration() * 1000 / uint64(m.Timescale))
}
