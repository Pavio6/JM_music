// Command import-legacy rehearses normalized, de-identified exports in an offline staging directory.
package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type record struct {
	Key      string      `json:"key"`
	ID       string      `json:"id"`
	State    string      `json:"state"`
	Refs     []string    `json:"refs,omitempty"`
	Digest   string      `json:"sha256,omitempty"`
	Size     int64       `json:"bytes,omitempty"`
	Duration string      `json:"duration,omitempty"`
	Plays    json.Number `json:"plays,omitempty"`
	Current  *int        `json:"current,omitempty"`
}
type mapped struct {
	record
	Targets    []string `json:"targets,omitempty"`
	DurationMS int64    `json:"durationMs,omitempty"`
}

var sourceKey = regexp.MustCompile(`^(account|asset|artist|album|song|video|playlist|queue|follow|comment|feedback|thread|message|listen):[A-Za-z0-9_-]{1,64}$`)
var targetID = regexp.MustCompile(`^[0-9a-f]{32}$`)
var status = regexp.MustCompile(`^[a-z_]{1,32}$`)
var digest = regexp.MustCompile(`^[0-9a-f]{64}$`)
var clock = regexp.MustCompile(`^[0-9]{2,3}:[0-5][0-9]:[0-5][0-9]$`)

func normalize(raw []byte) ([]mapped, error) {
	var records []record
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&records) != nil || len(records) == 0 || d.Decode(new(any)) != io.EOF {
		return nil, errors.New("invalid manifest")
	}
	ids := map[string]string{}
	used := map[string]bool{}
	for i, r := range records {
		if !sourceKey.MatchString(r.Key) || !targetID.MatchString(r.ID) || !status.MatchString(r.State) || ids[r.Key] != "" || used[r.ID] {
			return nil, fmt.Errorf("row %d: invalid or duplicate mapping", i+1)
		}
		ids[r.Key] = r.ID
		used[r.ID] = true
	}
	out := make([]mapped, len(records))
	for i, r := range records {
		row := mapped{record: r}
		for _, ref := range r.Refs {
			if ids[ref] == "" {
				return nil, fmt.Errorf("row %d: dangling reference", i+1)
			}
			row.Targets = append(row.Targets, ids[ref])
		}
		kind, _, _ := strings.Cut(r.Key, ":")
		if kind == "asset" {
			if !digest.MatchString(r.Digest) || r.Size <= 0 {
				return nil, fmt.Errorf("row %d: incomplete object", i+1)
			}
		} else if r.Digest != "" || r.Size != 0 {
			return nil, fmt.Errorf("row %d: unexpected object", i+1)
		}
		if r.Plays != "" {
			// Parse decimal counts without a binary float round-trip.
			whole, fraction, _ := strings.Cut(string(r.Plays), ".")
			n, e := strconv.ParseInt(whole, 10, 64)
			if e != nil || n < 0 || strings.Trim(fraction, "0") != "" {
				return nil, fmt.Errorf("row %d: invalid count", i+1)
			}
			row.Plays = json.Number(strconv.FormatInt(n, 10))
		}
		if kind == "song" || r.Duration != "" {
			if !clock.MatchString(r.Duration) {
				return nil, fmt.Errorf("row %d: invalid duration", i+1)
			}
			for _, s := range strings.Split(r.Duration, ":") {
				n, _ := strconv.ParseInt(s, 10, 64)
				row.DurationMS = row.DurationMS*60 + n*1000
			}
			if row.DurationMS < 1 || row.DurationMS > 2147483647 {
				return nil, fmt.Errorf("row %d: unsupported duration", i+1)
			}
		}
		if kind == "queue" || r.Current != nil {
			if kind != "queue" || r.Current == nil || *r.Current < 0 || *r.Current >= max(1, len(r.Refs)) || len(r.Refs) > 100 || slices.ContainsFunc(r.Refs, func(ref string) bool { return !strings.HasPrefix(ref, "song:") }) {
				return nil, fmt.Errorf("row %d: invalid queue", i+1)
			}
		}
		out[i] = row
	}
	return out, nil
}

func checkObject(root *os.Root, r record, w io.Writer) error {
	f, e := root.Open(r.Digest)
	if e != nil {
		return errors.New("missing object")
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil || !info.Mode().IsRegular() || info.Size() != r.Size {
		return errors.New("invalid object size")
	}
	hash := sha256.New()
	n, e := io.Copy(io.MultiWriter(hash, w), f)
	if e != nil || n != r.Size || hex.EncodeToString(hash.Sum(nil)) != r.Digest {
		return errors.New("object verification failed")
	}
	return nil
}

// Publish only completed files. Existing checkpoints are evidence, never overwrite them.
func stage(root *os.Root, name string, write func(io.Writer) error) error {
	temp := ".partial-" + rand.Text()
	f, e := root.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return errors.New("cannot create checkpoint")
	}
	defer root.Remove(temp)
	if e = write(f); e == nil {
		e = f.Sync()
	}
	if closeErr := f.Close(); e == nil {
		e = closeErr
	}
	if e != nil {
		return e
	}
	if e = root.Link(temp, name); e != nil {
		return errors.New("cannot commit checkpoint")
	}
	return nil
}
func checkpoint(root *os.Root, name string, expected []byte, verify bool) error {
	b, e := root.ReadFile(name)
	if e == nil && bytes.Equal(b, expected) {
		return nil
	}
	if verify || !errors.Is(e, os.ErrNotExist) {
		return errors.New("missing or inconsistent checkpoint")
	}
	return stage(root, name, func(w io.Writer) error { _, e := w.Write(expected); return e })
}
func run(mode, source, destination string) error {
	if !slices.Contains([]string{"preflight", "import", "resume", "verify"}, mode) {
		return errors.New("invalid mode")
	}
	src, e := os.OpenRoot(source)
	if e != nil {
		return errors.New("cannot open export")
	}
	defer src.Close()
	raw, e := src.ReadFile("manifest.json")
	if e != nil {
		return errors.New("missing manifest")
	}
	rows, e := normalize(raw)
	if e != nil {
		return e
	}
	for i, r := range rows {
		if r.Digest != "" {
			if e = checkObject(src, r.record, io.Discard); e != nil {
				return fmt.Errorf("row %d: %w", i+1, e)
			}
		}
	}
	snapshot := fmt.Sprintf("%x", sha256.Sum256(raw))
	fmt.Printf("snapshot=%s rows=%d mode=%s\n", snapshot, len(rows), mode)
	if mode == "preflight" {
		return nil
	}
	if mode == "import" {
		if e = os.Mkdir(destination, 0700); e != nil {
			return errors.New("import requires a new staging directory")
		}
	}
	dst, e := os.OpenRoot(destination)
	if e != nil {
		return errors.New("cannot open staging directory")
	}
	defer dst.Close()
	if e = checkpoint(dst, "snapshot", []byte(snapshot), mode != "import"); e != nil {
		return e
	}
	verify := mode == "verify"
	allowed := map[string]bool{"snapshot": true, "complete": true}
	for i, r := range rows {
		if r.Digest != "" {
			allowed[r.Digest] = true
		}
		allowed[fmt.Sprintf("batch-%08d.json", i/100)] = true
	}
	entries, e := os.ReadDir(destination)
	if e != nil {
		return errors.New("cannot inspect staging")
	}
	for _, entry := range entries {
		if !entry.Type().IsRegular() || (!allowed[entry.Name()] && !strings.HasPrefix(entry.Name(), ".partial-")) {
			return errors.New("unexpected staging entry")
		}
	}
	for i, r := range rows {
		if r.Digest == "" {
			continue
		}
		if _, e = dst.Lstat(r.Digest); !verify && errors.Is(e, os.ErrNotExist) {
			e = stage(dst, r.Digest, func(w io.Writer) error { return checkObject(src, r.record, w) })
			if e != nil {
				return e
			}
		}
		if e = checkObject(dst, r.record, io.Discard); e != nil {
			return fmt.Errorf("staging row %d: %w", i+1, e)
		}
	}
	for i := 0; i < len(rows); i += 100 {
		end := min(i+100, len(rows))
		b, e := json.Marshal(rows[i:end])
		if e != nil {
			return errors.New("invalid normalized batch")
		}
		if e = checkpoint(dst, fmt.Sprintf("batch-%08d.json", i/100), b, verify); e != nil {
			return fmt.Errorf("row %d: %w", i+1, e)
		}
		fmt.Printf("first=%d last=%d verified=%d\n", i+1, end, end-i)
	}
	return checkpoint(dst, "complete", []byte(snapshot), verify)
}
func main() {
	mode := flag.String("mode", "preflight", "preflight, import, resume or verify")
	source := flag.String("source", "", "read-only normalized export")
	dst := flag.String("stage", "", "private offline staging path")
	flag.Parse()
	if e := run(*mode, *source, *dst); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
