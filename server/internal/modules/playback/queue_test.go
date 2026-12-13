package playback

import "testing"

func TestQueueValidation(t *testing.T) {
	valid := Queue{IDs: []string{"a", "a"}, Current: 1, Mode: "sequence"}
	if !valid.valid() {
		t.Fatal("duplicates must retain their own positions")
	}
	valid.Version = 1<<31 - 1
	if valid.valid() {
		t.Fatal("accepted an overflowing next version")
	}
	for _, q := range []Queue{{IDs: valid.IDs, Current: 2, Mode: "sequence"}, {IDs: []string{}, Current: 1, Mode: "single"}, {IDs: valid.IDs, Current: -1, Mode: "shuffle"}, {IDs: valid.IDs, Mode: "loop"}, {IDs: make([]string, 101), Mode: "sequence"}} {
		if q.valid() {
			t.Fatalf("accepted invalid queue: %+v", q)
		}
	}
}
