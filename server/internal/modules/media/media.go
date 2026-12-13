// Package media owns staging, validation and promotion of uploaded objects.
package media

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"io"
	"unicode/utf8"

	"github.com/Pavio6/JM_music/server/internal/platform"
	"github.com/Pavio6/JM_music/server/internal/platform/storage"
	"github.com/hajimehoshi/go-mp3"
)

// Service uses each asset row as its own durable processing job.
type Service struct {
	DB      *sql.DB
	Objects *storage.Bucket
}

// Begin limits each file by purpose. Only the staging prefix is browser-writable.
func (s Service) Begin(ctx context.Context, owner, kind string, size int64) (string, string, error) {
	limit := map[string]int64{"audio": 32 << 20, "cover": 5 << 20, "lyrics": 256 << 10, "video": 64 << 20}[kind]
	if size <= 0 || size > limit {
		return "", "", platform.ErrInvalid
	}
	id := platform.ID()
	url, e := s.Objects.UploadURL(ctx, "incoming/"+id, size)
	if e != nil {
		return "", "", e
	}
	_, e = s.DB.ExecContext(ctx, "INSERT INTO assets (id,owner_id,kind,size_bytes) VALUES (?,?,?,?)", id, owner, kind, size)
	return id, url, e
}

// Status never exposes another uploader's asset.
func (s Service) Status(ctx context.Context, owner, id string) (string, error) {
	var status string
	e := s.DB.QueryRowContext(ctx, "SELECT status FROM assets WHERE id=? AND owner_id=?", id, owner).Scan(&status)
	return status, e
}

// Complete is idempotent: a retry cannot enqueue a second job.
func (s Service) Complete(ctx context.Context, owner, id string) error {
	_, e := s.DB.ExecContext(ctx, "UPDATE assets SET status='queued' WHERE id=? AND owner_id=? AND status='pending'", id, owner)
	if e != nil {
		return e
	}
	_, e = s.Status(ctx, owner, id)
	return e
}

// Process claims at most one asset. A crashed worker's lease expires after two minutes.
func (s Service) Process(ctx context.Context) error {
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var id, kind string
	var size int64
	var attempt, retryFrom int
	e = tx.QueryRowContext(ctx, `SELECT id,kind,size_bytes,attempt,retry_from FROM assets WHERE status IN ('queued','processing') AND available_at<=NOW(6) ORDER BY available_at LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&id, &kind, &size, &attempt, &retryFrom)
	if e != nil {
		return e
	}
	// A timed-out or crashed worker may never persist its final failure.
	const maxAttempts = 3
	// Never reset the fencing token when an operator issues a retry.
	if attempt-retryFrom >= maxAttempts {
		if _, e = tx.ExecContext(ctx, `UPDATE assets SET status='failed' WHERE id=?`, id); e != nil {
			return e
		}
		return tx.Commit()
	}
	_, e = tx.ExecContext(ctx, `UPDATE assets SET status='processing',attempt=attempt+1,available_at=NOW()+INTERVAL 2 MINUTE WHERE id=?`, id)
	if e != nil {
		return e
	}
	if e = tx.Commit(); e != nil {
		return e
	}
	// Each attempt writes a different key. A stale worker cannot overwrite verified media.
	key := fmt.Sprintf("verified/%s/%d", id, attempt+1)
	status := "ready"
	var mime string
	var ms int
	data, err := s.Objects.Read(ctx, "incoming/"+id, size)
	if err == nil {
		data, mime, ms, err = validate(kind, data)
	}
	if err == nil {
		err = s.Objects.Put(ctx, key, mime, data)
	}
	if err != nil {
		status = "queued"
		if errors.Is(err, platform.ErrInvalid) || attempt+1-retryFrom >= maxAttempts {
			status = "failed"
		}
	}
	_, e = s.DB.ExecContext(ctx, `UPDATE assets SET status=?,object_key=?,mime=?,duration_ms=?,available_at=NOW()+INTERVAL 5 SECOND WHERE id=? AND attempt=? AND status='processing'`, status, key, mime, ms, id, attempt+1)
	return errors.Join(e, err)
}

func validate(kind string, data []byte) ([]byte, string, int, error) {
	invalid := platform.ErrInvalid
	switch kind {
	case "video":
		if ms := videoDuration(data); ms > 0 {
			return data, "video/mp4", ms, nil
		}
	case "lyrics":
		if utf8.Valid(data) && !bytes.ContainsRune(data, 0) {
			return data, "text/plain; charset=utf-8", 0, nil
		}
	case "cover":
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil || int64(cfg.Width)*int64(cfg.Height) > 16000000 {
			return nil, "", 0, invalid
		}
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, "", 0, invalid
		}
		var out bytes.Buffer
		if err = jpeg.Encode(&out, img, &jpeg.Options{Quality: 90}); err != nil {
			return nil, "", 0, err
		}
		return out.Bytes(), "image/jpeg", 0, nil
	case "audio":
		if len(data) > 44 && string(data[:4]) == "RIFF" && string(data[8:16]) == "WAVEfmt " && string(data[36:40]) == "data" {
			// Only canonical 16-bit PCM WAV is accepted; do not infer duration from untrusted metadata.
			le := binary.LittleEndian
			channels := int(le.Uint16(data[22:]))
			rate := int(le.Uint32(data[24:]))
			stride := channels * 2
			if le.Uint32(data[4:]) == uint32(len(data)-8) && le.Uint32(data[16:]) == 16 && le.Uint16(data[20:]) == 1 && (channels == 1 || channels == 2) && rate >= 8000 && rate <= 192000 && int(le.Uint32(data[28:])) == rate*stride && int(le.Uint16(data[32:])) == stride && le.Uint16(data[34:]) == 16 && int(le.Uint32(data[40:])) == len(data)-44 && (len(data)-44)%stride == 0 && len(data)-44 >= rate*stride/10 {
				return data, "audio/wav", (len(data) - 44) * 1000 / (rate * stride), nil
			}
			return nil, "", 0, invalid
		}
		d, e := mp3.NewDecoder(bytes.NewBuffer(data))
		if e != nil || d.SampleRate() <= 0 {
			return nil, "", 0, invalid
		}
		// The decoder emits signed 16-bit stereo samples. Bound decoded work as well as upload size.
		const maxPCM = 512 << 20
		n, e := io.Copy(io.Discard, io.LimitReader(d, maxPCM+1))
		if e == nil && n > 0 && n <= maxPCM {
			return data, "audio/mpeg", int(n*1000) / 4 / d.SampleRate(), nil
		}
	}
	return nil, "", 0, invalid
}
