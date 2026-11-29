package config

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func stubReplace(t *testing.T, err error) {
	t.Helper()
	orig := replaceFileFunc
	replaceFileFunc = func(dest, source string) error { return err }
	t.Cleanup(func() { replaceFileFunc = orig })
}

func TestWriteFileAtomicTruncateFallbackEmptyOrMissing(t *testing.T) {
	replaceErr := errors.New("replace failed: simulated")
	stubReplace(t, replaceErr)

	t.Run("missing", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "session.json")
		payload := []byte("new-session\n")
		if err := writeFileAtomic(path, payload, 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, payload) {
			t.Fatalf("got %q want %q", got, payload)
		}
	})

	t.Run("empty", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "config.json")
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		payload := []byte("{\n  \"base_url\": \"http://example\"\n}\n")
		if err := writeFileAtomic(path, payload, 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, payload) {
			t.Fatalf("got %q want %q", got, payload)
		}
	})
}

func TestWriteFileAtomicDoesNotTruncateNonEmptyOnReplaceFailure(t *testing.T) {
	replaceErr := errors.New("replace failed: simulated")
	stubReplace(t, replaceErr)

	path := filepath.Join(t.TempDir(), "session.json")
	old := []byte("{\n  \"cookie_value\": \"keep-me\"\n}\n")
	if err := os.WriteFile(path, old, 0o600); err != nil {
		t.Fatal(err)
	}
	err := writeFileAtomic(path, []byte("should-not-be-written\n"), 0o600)
	if !errors.Is(err, replaceErr) {
		t.Fatalf("want replace error, got %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, old) {
		t.Fatalf("non-empty target was mutated: %q", got)
	}
}

func TestWriteFileAtomicTruncateWriteErrorNotReplaceError(t *testing.T) {
	replaceErr := errors.New("replace failed: simulated")
	writeErr := errors.New("write failed: simulated")
	stubReplace(t, replaceErr)
	origWrite := writeIfEmptyFunc
	writeIfEmptyFunc = func(path string, data []byte, perm os.FileMode) error {
		return writeErr
	}
	t.Cleanup(func() { writeIfEmptyFunc = origWrite })

	path := filepath.Join(t.TempDir(), "session.json")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	err := writeFileAtomic(path, []byte("new-data\n"), 0o600)
	if err == nil {
		t.Fatal("expected write error")
	}
	if errors.Is(err, replaceErr) {
		t.Fatalf("must return write error, not replace error: %v", err)
	}
	if !errors.Is(err, writeErr) {
		t.Fatalf("want write error, got %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("empty target should be unchanged when write fails: %q", got)
	}
}

func TestWriteFileIfEmptyLeavesNonEmptyUntouched(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.json")
	old := []byte("already-valid\n")
	if err := os.WriteFile(path, old, 0o600); err != nil {
		t.Fatal(err)
	}
	err := writeFileIfEmpty(path, []byte("nope\n"), 0o600)
	if !errors.Is(err, errNotEmptyTarget) {
		t.Fatalf("want errNotEmptyTarget, got %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, old) {
		t.Fatalf("non-empty target was mutated: %q", got)
	}
}
