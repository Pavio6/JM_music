package media

import (
	"bytes"
	"context"
	"github.com/Pavio6/JM_music/server/internal/platform"
	"golang.org/x/image/draw"
	"image"
	"image/jpeg"
)

// Re-encoding drops metadata and bounds the stored image independently of upload size.
func Picture(data []byte, limit int) ([]byte, error) {
	cfg, _, e := image.DecodeConfig(bytes.NewReader(data))
	if e != nil || cfg.Width < 1 || cfg.Height < 1 || int64(cfg.Width)*int64(cfg.Height) > 8_000_000 {
		return nil, platform.ErrInvalid
	}
	src, _, e := image.Decode(bytes.NewReader(data))
	if e != nil {
		return nil, platform.ErrInvalid
	}
	if longest := max(cfg.Width, cfg.Height); longest > limit {
		dst := image.NewRGBA(image.Rect(0, 0, max(1, cfg.Width*limit/longest), max(1, cfg.Height*limit/longest)))
		draw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
		src = dst
	}
	var b bytes.Buffer
	if e = jpeg.Encode(&b, src, &jpeg.Options{Quality: 88}); e != nil {
		return nil, e
	}
	return b.Bytes(), nil
}
func (s Service) SetAvatar(ctx context.Context, user string, data []byte) error {
	img, e := Picture(data, 256)
	if e != nil {
		return e
	}
	key := "avatars/" + platform.ID()
	if e = s.Objects.Put(ctx, key, "image/jpeg", img); e != nil {
		return e
	}
	_, e = s.DB.ExecContext(ctx, "UPDATE accounts SET avatar_key=?,avatar_bytes=? WHERE id=? AND enabled", key, len(img), user)
	return e
}
func (s Service) Avatar(ctx context.Context, user, id string) ([]byte, error) {
	var key string
	var size int64
	e := s.DB.QueryRowContext(ctx, "SELECT avatar_key,avatar_bytes FROM accounts WHERE id=? AND enabled AND role='listener' AND avatar_key IS NOT NULL AND (id=? OR discoverable)", id, user).Scan(&key, &size)
	if e != nil {
		return nil, e
	}
	return s.Objects.Read(ctx, key, size)
}
