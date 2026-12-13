package media

import (
	"os"
	"testing"
)

func TestVideo(t *testing.T) {
	data, e := os.ReadFile("testdata/orbit.mp4")
	if e != nil {
		t.Fatal(e)
	}
	if _, mime, ms, e := validate("video", data); e != nil || mime != "video/mp4" || ms < 3000 || ms > 3100 {
		t.Fatalf("unexpected video: %s %d %v", mime, ms, e)
	}
	for _, size := range []int{0, 16, 256, len(data) - 100} {
		if _, _, _, e := validate("video", data[:size]); e == nil {
			t.Fatalf("accepted truncated file: %d", size)
		}
	}
}
