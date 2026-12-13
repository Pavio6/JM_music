package media

import (
	"bytes"
	"image"
	"image/png"
	"testing"
)

func TestVerifyByContent(t *testing.T) {
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 10, 10))); err != nil {
		t.Fatal(err)
	}
	out, mime, _, err := validate("cover", b.Bytes())
	if err != nil || mime != "image/jpeg" || bytes.Equal(out, b.Bytes()) {
		t.Fatal("cover not re-encoded")
	}
	for kind, data := range map[string][]byte{"audio": b.Bytes(), "cover": []byte("not a picture"), "lyrics": {0, 1, 2}} {
		if _, _, _, err = validate(kind, data); err == nil {
			t.Errorf("accepted invalid %s", kind)
		}
	}
}
