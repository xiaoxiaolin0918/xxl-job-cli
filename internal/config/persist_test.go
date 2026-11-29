package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveSessionPath(t *testing.T) {
	def := filepath.Join("def", "session.json")
	flag := filepath.Join("flag", "session.json")
	env := filepath.Join("env", "session.json")
	if got := ResolveSessionPath(flag, env, def); got != flag {
		t.Fatalf("flag should win: %s", got)
	}
	if got := ResolveSessionPath("", env, def); got != env {
		t.Fatalf("env should win over default: %s", got)
	}
	if got := ResolveSessionPath("  ", "", def); got != def {
		t.Fatalf("blank flag/env should use default: %s", got)
	}
	if got := ResolveSessionPath("", "", def); got != def {
		t.Fatalf("default: %s", got)
	}
}

func TestSaveSessionOverwritesEmptyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "session.json")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := SaveSession(path, Session{CookieValue: "cookie-aaa"}); err != nil {
		t.Fatal(err)
	}
	s, ok, err := LoadSession(path)
	if err != nil || !ok || s.CookieValue != "cookie-aaa" {
		t.Fatalf("session=%+v ok=%v err=%v", s, ok, err)
	}
	// overwrite again (existing non-empty dest)
	if err := SaveSession(path, Session{CookieName: "XXL_JOB_LOGIN_IDENTITY", CookieValue: "cookie-bbb"}); err != nil {
		t.Fatal(err)
	}
	s, ok, err = LoadSession(path)
	if err != nil || !ok || s.CookieValue != "cookie-bbb" {
		t.Fatalf("session=%+v ok=%v err=%v", s, ok, err)
	}
}

func TestSaveSessionPersistErrorIncludesPath(t *testing.T) {
	dir := t.TempDir()
	blocker := filepath.Join(dir, "not-a-dir")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(blocker, "session.json")
	err := SaveSession(path, Session{CookieValue: "cookie-ccc"})
	if err == nil {
		t.Fatal("expected persist error")
	}
	var pe *PersistError
	if !errors.As(err, &pe) {
		t.Fatalf("want PersistError, got %T %v", err, err)
	}
	if pe.Path != path {
		t.Fatalf("path=%q want %q", pe.Path, path)
	}
	msg := err.Error()
	if !strings.Contains(msg, "failed to save session to") || !strings.Contains(msg, path) {
		t.Fatalf("message should include path: %s", msg)
	}
	if strings.Contains(strings.ToLower(msg), "login failed") {
		t.Fatalf("must not look like a login failure: %s", msg)
	}
}

func TestSessionPersistHintMentionsOverride(t *testing.T) {
	h := SessionPersistHint()
	for _, want := range []string{"Admin login succeeded", "session", "--session-path", "XXLJOB_SESSION_PATH", "ACL", "--config"} {
		if !strings.Contains(h, want) {
			t.Fatalf("hint missing %q: %s", want, h)
		}
	}
}
