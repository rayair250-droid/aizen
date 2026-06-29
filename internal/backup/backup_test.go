package backup

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func TestTarRoundTrip(t *testing.T) {
	src := t.TempDir()
	os.MkdirAll(filepath.Join(src, "packs"), 0o755)
	os.WriteFile(filepath.Join(src, "packs", "example.md"), []byte("hello pack"), 0o644)

	archive := filepath.Join(t.TempDir(), "out.tar.gz")
	if err := Create([]string{filepath.Join(src, "packs")}, archive); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(archive); err != nil || fi.Size() == 0 {
		t.Fatalf("archive missing/empty: %v", err)
	}

	dst := t.TempDir()
	if err := Extract(archive, dst); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dst, "packs", "example.md"))
	if err != nil || string(got) != "hello pack" {
		t.Fatalf("restored content = %q, err %v", got, err)
	}
}

func TestExtractRejectsTraversal(t *testing.T) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	tw.WriteHeader(&tar.Header{Typeflag: tar.TypeReg, Name: "../evil.txt", Size: 5, Mode: 0o644})
	tw.Write([]byte("oops!"))
	tw.Close()
	gz.Close()
	archive := filepath.Join(t.TempDir(), "evil.tar.gz")
	os.WriteFile(archive, buf.Bytes(), 0o644)
	if err := Extract(archive, t.TempDir()); err == nil {
		t.Fatal("Extract should have rejected a ../ path")
	}
}
