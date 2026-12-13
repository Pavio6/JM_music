package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOfflineRehearsal(t *testing.T) {
	src := t.TempDir()
	dst := filepath.Join(t.TempDir(), "stage")
	write := func(path, data string) {
		t.Helper()
		if e := os.WriteFile(path, []byte(data), 0600); e != nil {
			t.Fatal(e)
		}
	}
	check := func(mode string, ok bool) {
		t.Helper()
		if e := run(mode, src, dst); (e == nil) != ok {
			t.Fatalf("%s expected success=%v, got %v", mode, ok, e)
		}
	}
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte("abc")))
	rows := []string{fmt.Sprintf(`{"key":"asset:1","id":"%032x","state":"private","bytes":3,"sha256":"%s"}`, 1, hash), `{"key":"song:1","id":"00000000000000000000000000000002","state":"hidden","refs":["asset:1"],"plays":7.0,"duration":"00:01:03"}`, `{"key":"queue:1","id":"00000000000000000000000000000003","state":"private","refs":["song:1","song:1"],"current":1}`}
	for i := 4; i <= 101; i++ {
		rows = append(rows, fmt.Sprintf(`{"key":"account:%d","id":"%032x","state":"disabled"}`, i, i))
	}
	text := "[" + strings.Join(rows, ",") + "]"
	manifest := filepath.Join(src, "manifest.json")
	write(manifest, text)
	check("import", false)
	write(filepath.Join(src, hash), "abc")
	check("preflight", true)
	check("import", true)
	check("import", false)
	check("verify", true)
	data, e := normalize([]byte(text))
	if e != nil || data[1].DurationMS != 63000 || data[1].Plays != "7" || len(data[2].Targets) != 2 || data[2].Targets[1] != data[1].ID {
		t.Fatal("normalization mismatch", e)
	}
	for _, change := range [][2]string{{"7.0", "7.5"}, {`"current":1`, `"current":2`}, {`["asset:1"]`, `["asset:2"]`}, {"account:4", "account:5"}, {`"state":"private"`, `"session":"token"`}, {"00:01:03", "00:61:03"}} {
		if _, e = normalize([]byte(strings.Replace(text, change[0], change[1], 1))); e == nil {
			t.Fatal("accepted invalid input", change[0])
		}
	}
	for _, name := range []string{"complete", "batch-00000001.json", hash} {
		if e = os.Remove(filepath.Join(dst, name)); e != nil {
			t.Fatal(e)
		}
	}
	check("verify", false)
	check("resume", true)
	check("resume", true)
	check("verify", true)
	write(manifest, text+"\n")
	check("resume", false)
	write(manifest, text)
	write(filepath.Join(dst, hash), "bad")
	check("verify", false)
	check("resume", false)
}
