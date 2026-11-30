package config

import (
	"errors"
	"os"
	"path/filepath"
)

// errNotEmptyTarget means the destination was not a missing/empty regular
// file, so the truncate fallback must not write it.
var errNotEmptyTarget = errors.New("destination is not an empty file")

// replaceFileFunc and writeIfEmptyFunc are the production implementations,
// overridable in tests to exercise fallback paths.
var (
	replaceFileFunc  = replaceFile
	writeIfEmptyFunc = writeFileIfEmpty
)

func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmpName := f.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	_ = f.Chmod(perm)
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := replaceFileFunc(path, tmpName); err != nil {
		// Only write in place when the destination is missing or a 0-byte
		// regular file (for example an empty session.json created by another
		// process). Never truncate a non-empty target. Open without O_TRUNC
		// and re-check size before writing so a file that became non-empty
		// is left untouched.
		if !destMissingOrEmpty(path) {
			return err
		}
		if werr := writeIfEmptyFunc(path, data, perm); werr != nil {
			if errors.Is(werr, errNotEmptyTarget) {
				return err
			}
			return werr
		}
		_ = os.Chmod(path, perm)
		return nil
	}
	cleanup = false
	_ = os.Chmod(path, perm)
	return nil
}

func destMissingOrEmpty(path string) bool {
	st, err := os.Lstat(path)
	if err != nil {
		return errors.Is(err, os.ErrNotExist)
	}
	return st.Mode().IsRegular() && st.Size() == 0
}

// writeFileIfEmpty creates or overwrites path only if it is missing or a
// 0-byte regular file. It does not use O_TRUNC, so a non-empty file that
// appears after the initial check is not cleared.
func writeFileIfEmpty(path string, data []byte, perm os.FileMode) (err error) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE, perm)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); err == nil && cerr != nil {
			err = cerr
		}
	}()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() || st.Size() != 0 {
		return errNotEmptyTarget
	}
	if _, err = f.Write(data); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	return nil
}
