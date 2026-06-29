package store

import (
	"path/filepath"
	"testing"
)

func TestUpsertAndAll(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	c := Chunk{Source: "a.go:1", SourceType: "repo", Trust: "high", Text: "hello world"}
	if err := db.Upsert(c); err != nil {
		t.Fatal(err)
	}
	// Upsert again with same Source must not duplicate.
	if err := db.Upsert(c); err != nil {
		t.Fatal(err)
	}
	all, err := db.All()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 {
		t.Fatalf("got %d chunks, want 1 (upsert dedupes on source)", len(all))
	}
	if all[0].Text != "hello world" || all[0].Trust != "high" {
		t.Fatalf("roundtrip mismatch: %+v", all[0])
	}
}

func TestVectorRoundTrip(t *testing.T) {
	db, _ := Open(filepath.Join(t.TempDir(), "t.db"))
	defer db.Close()
	db.Upsert(Chunk{Source: "x", SourceType: "repo", Trust: "high", Text: "t"})
	if err := db.SetVector("x", []float64{0.5, -0.5, 1}); err != nil {
		t.Fatal(err)
	}
	all, _ := db.All()
	if len(all[0].Vector) != 3 || all[0].Vector[0] != 0.5 {
		t.Fatalf("vector = %v", all[0].Vector)
	}
}

func TestVectorFloat32AndLegacy(t *testing.T) {
	v := []float64{0.25, -0.75, 3.5}
	got := decodeVec(encodeVec(v))
	if len(got) != 3 || got[0] != 0.25 || got[1] != -0.75 || got[2] != 3.5 {
		t.Fatalf("float32 binary roundtrip = %v", got)
	}
	if legacy := decodeVec([]byte("[0.5,-0.5,1]")); len(legacy) != 3 || legacy[0] != 0.5 {
		t.Fatalf("legacy JSON decode = %v", legacy)
	}
	if bin, js := len(encodeVec(v)), len("[0.25,-0.75,3.5]"); bin >= js {
		t.Fatalf("expected binary (%d) smaller than json (%d)", bin, js)
	}
}
