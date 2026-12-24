//go:build !ios

package app

import (
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
)

func readDocumentFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

// Stage the entire file beside its destination. Never truncate the original.
func writeDocumentFile(path string, content []byte, mode os.FileMode) error {
	info, err := os.Lstat(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if info != nil {
		if info.Mode()&os.ModeSymlink != 0 {
			path, err = filepath.EvalSymlinks(path)
			if err != nil {
				return err
			}
			info, err = os.Stat(path)
			if err != nil {
				return err
			}
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("not a regular document: %s", path)
		}
		// A writable directory alone must not grant access to a read-only file.
		check, err := os.OpenFile(path, os.O_WRONLY, 0)
		if err != nil {
			return err
		}
		if err := check.Close(); err != nil {
			return err
		}
		mode = info.Mode().Perm()
	}

	tmp := filepath.Join(filepath.Dir(path), ".dkst-"+rand.Text()+".tmp")
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	defer os.Remove(tmp)
	if info != nil {
		err = f.Chmod(mode)
	}
	if err == nil {
		_, err = f.Write(content)
	}
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(tmp, path)
}
