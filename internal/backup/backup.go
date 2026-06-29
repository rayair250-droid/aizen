package backup

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Create writes a tar.gz of the given source dirs/files into archive.
// Paths inside the archive are relative to each source's parent, so a
// source ".../packs" restores as "packs/...".
func Create(sources []string, archive string) error {
	out, err := os.Create(archive)
	if err != nil {
		return err
	}
	cleanup := func() { out.Close(); os.Remove(archive) }
	gz := gzip.NewWriter(out)
	tw := tar.NewWriter(gz)
	for _, src := range sources {
		base := filepath.Dir(src)
		err := filepath.Walk(src, func(p string, fi os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(base, p)
			if err != nil {
				return err
			}
			hdr, err := tar.FileInfoHeader(fi, "")
			if err != nil {
				return err
			}
			hdr.Name = rel
			if err := tw.WriteHeader(hdr); err != nil {
				return err
			}
			if fi.IsDir() {
				return nil
			}
			f, err := os.Open(p)
			if err != nil {
				return err
			}
			defer f.Close()
			_, err = io.Copy(tw, f)
			return err
		})
		if err != nil {
			cleanup()
			return err
		}
	}
	if err := tw.Close(); err != nil {
		cleanup()
		return fmt.Errorf("backup: finalising tar: %w", err)
	}
	if err := gz.Close(); err != nil {
		cleanup()
		return fmt.Errorf("backup: finalising gzip: %w", err)
	}
	return out.Close()
}

// Extract unpacks a tar.gz into dstDir.
func Extract(archive, dstDir string) error {
	dstDir = filepath.Clean(dstDir)
	in, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer in.Close()
	gz, err := gzip.NewReader(in)
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		target := filepath.Join(dstDir, hdr.Name)
		if target != dstDir && !strings.HasPrefix(target, dstDir+string(filepath.Separator)) {
			return fmt.Errorf("backup: unsafe path in archive: %q", hdr.Name)
		}
		if hdr.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		f, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, os.FileMode(hdr.Mode))
		if err != nil {
			return err
		}
		if _, err := io.Copy(f, tr); err != nil {
			f.Close()
			return err
		}
		f.Close()
	}
}
