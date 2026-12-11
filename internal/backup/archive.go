package backup

import (
	"archive/tar"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/klauspost/compress/zstd"
)

// maxManifest bounds the manifest read, so a hostile upload cannot fill memory.
const maxManifest = 8 << 20

// writeArchive writes the dump, the config tree under dataDir and then the
// manifest to w. skip lists top-level folders of dataDir to leave out.
func writeArchive(w io.Writer, dumpPath, dataDir string, skip []string, m Manifest) (Manifest, error) {
	zw, err := zstd.NewWriter(w)
	if err != nil {
		return m, err
	}
	tw := tar.NewWriter(zw)
	m.Files = map[string]string{}
	if err := addFile(tw, m.Files, dumpEntry, dumpPath); err != nil {
		return m, err
	}
	walk := func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dataDir, p)
		if d.IsDir() {
			if rel != "." && skipped(rel, skip) {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		return addFile(tw, m.Files, configPrefix+filepath.ToSlash(rel), p)
	}
	if err := filepath.WalkDir(dataDir, walk); err != nil {
		return m, fmt.Errorf("config: %w", err)
	}
	body, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return m, err
	}
	if err := tw.WriteHeader(&tar.Header{Name: manifestEntry, Mode: 0o644, Size: int64(len(body))}); err != nil {
		return m, err
	}
	if _, err := tw.Write(body); err != nil {
		return m, err
	}
	if err := tw.Close(); err != nil {
		return m, err
	}
	return m, zw.Close()
}

func skipped(rel string, skip []string) bool {
	for _, s := range skip {
		if rel == s {
			return true
		}
	}
	return false
}

// addFile copies one file into the archive and records its checksum.
func addFile(tw *tar.Writer, sums map[string]string, name, src string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	if err := tw.WriteHeader(&tar.Header{Name: name, Mode: int64(st.Mode().Perm()), Size: st.Size(), ModTime: st.ModTime()}); err != nil {
		return err
	}
	h := sha256.New()
	if _, err := io.CopyN(io.MultiWriter(tw, h), f, st.Size()); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	sums[name] = hex.EncodeToString(h.Sum(nil))
	return nil
}

// eachEntry calls fn for every file entry and decodes the archive as it goes.
func eachEntry(r io.Reader, fn func(*tar.Header, io.Reader) error) error {
	zr, err := zstd.NewReader(r)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrCorrupt, err)
	}
	defer zr.Close()
	tr := tar.NewReader(zr)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("%w: %v", ErrCorrupt, err)
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		if err := fn(hdr, tr); err != nil {
			return err
		}
	}
}

// Verify reads the whole archive, checks every checksum and returns the
// manifest. It fails when a file is missing, extra or changed.
func Verify(r io.Reader) (Manifest, error) {
	var m Manifest
	have := map[string]string{}
	seenManifest := false
	err := eachEntry(r, func(h *tar.Header, body io.Reader) error {
		if h.Name == manifestEntry {
			seenManifest = true
			raw, err := io.ReadAll(io.LimitReader(body, maxManifest))
			if err != nil {
				return fmt.Errorf("%w: %v", ErrCorrupt, err)
			}
			if err := json.Unmarshal(raw, &m); err != nil {
				return fmt.Errorf("%w: manifest: %v", ErrCorrupt, err)
			}
			return nil
		}
		sum := sha256.New()
		if _, err := io.Copy(sum, body); err != nil {
			return fmt.Errorf("%w: %v", ErrCorrupt, err)
		}
		have[h.Name] = hex.EncodeToString(sum.Sum(nil))
		return nil
	})
	if err != nil {
		return Manifest{}, err
	}
	if !seenManifest || m.Format != formatVersion || m.Files[dumpEntry] == "" {
		return Manifest{}, fmt.Errorf("%w: no manifest or no database dump", ErrCorrupt)
	}
	if len(have) != len(m.Files) {
		return Manifest{}, fmt.Errorf("%w: the file list differs from the manifest", ErrCorrupt)
	}
	for name, want := range m.Files {
		if have[name] != want {
			return Manifest{}, fmt.Errorf("%w: %s fails its checksum", ErrCorrupt, name)
		}
	}
	return m, nil
}

// extract writes the dump to dumpTo and the config tree under configTo.
// Entry names that leave configTo are refused.
func extract(r io.Reader, dumpTo, configTo string) error {
	return eachEntry(r, func(h *tar.Header, body io.Reader) error {
		switch {
		case h.Name == dumpEntry:
			return writeTo(dumpTo, body, 0o600)
		case strings.HasPrefix(h.Name, configPrefix):
			rel := path.Clean(strings.TrimPrefix(h.Name, configPrefix))
			if !fs.ValidPath(rel) || rel == "." {
				return fmt.Errorf("%w: unsafe path %q", ErrCorrupt, h.Name)
			}
			return writeTo(filepath.Join(configTo, filepath.FromSlash(rel)), body, fs.FileMode(h.Mode).Perm())
		}
		return nil
	})
}

func writeTo(dst string, body io.Reader, mode fs.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, body); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
