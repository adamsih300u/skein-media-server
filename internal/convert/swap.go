package convert

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// errClash means the new name is taken by another file.
func errClash(name string) error {
	return fmt.Errorf("a file named %s already exists: rename or remove it, then retry", name)
}

// place moves the verified file tmp to its final name next to src and returns
// the path of the result. Replace removes the original and renames its
// sidecars. Keep both leaves the original and copies the sidecars. It never
// overwrites a file other than the original.
func place(p Profile, src, tmp string) (string, error) {
	dir, base := filepath.Split(src)
	name := OutputName(base, p, false)
	dst := filepath.Join(dir, name)
	if dst != src {
		if _, err := os.Lstat(dst); err == nil {
			return "", errClash(name)
		}
	} else if p.Output == KeepBoth {
		return "", errClash(name)
	}
	if err := os.Rename(tmp, dst); err != nil {
		return "", fmt.Errorf("move the result into place: %w", err)
	}
	oldStem, newStem := strings.TrimSuffix(base, filepath.Ext(base)), strings.TrimSuffix(name, filepath.Ext(name))
	if p.Output == Replace {
		if dst != src {
			if err := os.Remove(src); err != nil {
				return dst, fmt.Errorf("the result is in place but the original could not be removed: %w", err)
			}
		}
		return dst, moveSidecars(dir, oldStem, newStem, false)
	}
	return dst, moveSidecars(dir, oldStem, newStem, true)
}

// moveSidecars renames (or, with keep, copies) the files that share the old
// stem. A sidecar whose new name exists stays where it is.
func moveSidecars(dir, oldStem, newStem string, keep bool) error {
	if oldStem == newStem {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	var errs []error
	for from, to := range Sidecars(oldStem, newStem, names) {
		if _, err := os.Lstat(filepath.Join(dir, to)); err == nil {
			continue
		}
		if keep {
			errs = append(errs, copyFile(filepath.Join(dir, from), filepath.Join(dir, to)))
		} else {
			errs = append(errs, os.Rename(filepath.Join(dir, from), filepath.Join(dir, to)))
		}
	}
	return errors.Join(errs...)
}

func copyFile(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
