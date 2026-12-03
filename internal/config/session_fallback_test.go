package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func stubProcess(t *testing.T, proc uint32, procOK bool) {
	t.Helper()
	orig := processIntegrityFn
	processIntegrityFn = func() (uint32, bool) { return proc, procOK }
	t.Cleanup(func() { processIntegrityFn = orig })
}

func stubObjects(t *testing.T, classify func(path string) (uint32, bool)) {
	t.Helper()
	orig := objectIntegrityFn
	objectIntegrityFn = classify
	t.Cleanup(func() { objectIntegrityFn = orig })
}

func stubWd(t *testing.T, wd string, err error) {
	t.Helper()
	orig := getwdFn
	getwdFn = func() (string, error) { return wd, err }
	t.Cleanup(func() { getwdFn = orig })
}

func under(root, p string) bool {
	root = filepath.Clean(root)
	p = filepath.Clean(p)
	if p == root {
		return true
	}
	pref := root + string(os.PathSeparator)
	return strings.HasPrefix(p, pref)
}

func TestApplySessionWriteUpFallbackRedirectsToWritableAncestor(t *testing.T) {
	ws := t.TempDir()
	blocked := filepath.Join(ws, ".tmp", "xxljob-sess")
	if err := os.MkdirAll(blocked, 0o700); err != nil {
		t.Fatal(err)
	}
	requested := filepath.Join(blocked, "session.json")
	stubProcess(t, integrityLow, true)
	stubObjects(t, func(path string) (uint32, bool) {
		if under(blocked, path) || under(filepath.Join(ws, ".tmp"), path) {
			return integrityMedium, true
		}
		if under(ws, path) || path == filepath.Clean(ws) {
			return integrityLow, true
		}
		return integrityMedium, true
	})
	stubWd(t, filepath.Join(ws, "other-cwd"), nil)

	info := ApplySessionWriteUpFallback(requested)
	if !info.Redirected {
		t.Fatalf("expected redirect, got %+v", info)
	}
	if info.RequestedPath != requested {
		t.Fatalf("requested=%q", info.RequestedPath)
	}
	want := filepath.Join(ws, ".xxljob", "session.json")
	if info.Path != want {
		t.Fatalf("path=%q want %q", info.Path, want)
	}
	again := ApplySessionWriteUpFallback(requested)
	if again != info {
		t.Fatalf("fallback must be deterministic: first=%+v second=%+v", info, again)
	}
}

func TestApplySessionWriteUpFallbackUsesCWDWhenAncestorsBlocked(t *testing.T) {
	appdata := t.TempDir()
	cwd := t.TempDir()
	requested := filepath.Join(appdata, "session.json")
	stubProcess(t, integrityLow, true)
	stubObjects(t, func(path string) (uint32, bool) {
		if under(cwd, path) {
			return integrityLow, true
		}
		return integrityMedium, true
	})
	stubWd(t, cwd, nil)

	info := ApplySessionWriteUpFallback(requested)
	want := filepath.Join(cwd, ".xxljob", "session.json")
	if !info.Redirected || info.Path != want {
		t.Fatalf("got %+v want path %q", info, want)
	}
}

func TestApplySessionWriteUpFallbackUnchangedWhenWritable(t *testing.T) {
	dir := t.TempDir()
	requested := filepath.Join(dir, "session.json")
	stubProcess(t, integrityMedium, true)
	stubObjects(t, func(string) (uint32, bool) { return integrityMedium, true })
	info := ApplySessionWriteUpFallback(requested)
	if info.Redirected || info.Path != requested {
		t.Fatalf("should keep requested: %+v", info)
	}
}

func TestApplySessionWriteUpFallbackUnchangedWhenIntegrityUnknown(t *testing.T) {
	dir := t.TempDir()
	requested := filepath.Join(dir, "session.json")
	stubProcess(t, 0, false)
	stubObjects(t, func(string) (uint32, bool) { return integrityMedium, true })
	info := ApplySessionWriteUpFallback(requested)
	if info.Redirected || info.Path != requested {
		t.Fatalf("must not redirect when process integrity is unknown: %+v", info)
	}

	stubProcess(t, integrityLow, true)
	stubObjects(t, func(string) (uint32, bool) { return 0, false })
	info = ApplySessionWriteUpFallback(requested)
	if info.Redirected {
		t.Fatalf("must not redirect when object integrity is unknown: %+v", info)
	}
}

func TestApplySessionWriteUpFallbackUnchangedWhenNoWritableRoot(t *testing.T) {
	dir := t.TempDir()
	cwd := t.TempDir()
	requested := filepath.Join(dir, "session.json")
	stubProcess(t, integrityLow, true)
	stubObjects(t, func(string) (uint32, bool) { return integrityMedium, true })
	stubWd(t, cwd, nil)
	info := ApplySessionWriteUpFallback(requested)
	if info.Redirected || info.Path != requested {
		t.Fatalf("must keep requested when nothing is writable: %+v", info)
	}
}

func TestApplyWriteUpDirFallbackSharesRule(t *testing.T) {
	ws := t.TempDir()
	blocked := filepath.Join(ws, ".tmp", "xxljob-sess")
	if err := os.MkdirAll(blocked, 0o700); err != nil {
		t.Fatal(err)
	}
	stubProcess(t, integrityLow, true)
	stubObjects(t, func(path string) (uint32, bool) {
		if under(filepath.Join(ws, ".tmp"), path) {
			return integrityMedium, true
		}
		if under(ws, path) {
			return integrityLow, true
		}
		return integrityMedium, true
	})
	used, redirected := ApplyWriteUpDirFallback(blocked)
	want := filepath.Join(ws, ".xxljob")
	if !redirected || used != want {
		t.Fatalf("dir fallback used=%q redirected=%v want %q", used, redirected, want)
	}
	sess := ApplySessionWriteUpFallback(filepath.Join(blocked, "session.json"))
	if filepath.Dir(sess.Path) != used {
		t.Fatalf("cred and session fallback dirs must match: sess=%q cred=%q", sess.Path, used)
	}
}

func TestEnsureFallbackDirWritesGitignore(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".xxljob")
	if err := EnsureFallbackDir(dir); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	if !strings.Contains(got, "*") || !strings.Contains(got, "!.gitignore") {
		t.Fatalf("gitignore contents: %q", got)
	}
	// do not overwrite
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("# keep\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := EnsureFallbackDir(dir); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(filepath.Join(dir, ".gitignore"))
	if string(b) != "# keep\n" {
		t.Fatalf("should not overwrite existing gitignore: %q", b)
	}
	other := filepath.Join(root, "not-fallback")
	if err := EnsureFallbackDir(other); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(other, ".gitignore")); !os.IsNotExist(err) {
		t.Fatalf("must not write gitignore outside .xxljob: %v", err)
	}
}

func TestSessionFallbackHintText(t *testing.T) {
	req := filepath.Join("D:", "work", "project", ".tmp", "session.json")
	used := filepath.Join("D:", "work", "project", ".xxljob", "session.json")
	en := SessionFallbackUsedHint(req, used, "en")
	for _, want := range []string{"No-Write-Up", req, used, "not a login failure", ".xxljob", "gitignore"} {
		if !strings.Contains(en, want) {
			t.Fatalf("en missing %q: %s", want, en)
		}
	}
	zh := SessionFallbackUsedHint(req, used, "zh")
	for _, want := range []string{"No-Write-Up", req, used, "不是登录失败", ".xxljob", "gitignore"} {
		if !strings.Contains(zh, want) {
			t.Fatalf("zh missing %q: %s", want, zh)
		}
	}
	if strings.Contains(strings.ToLower(zh), "login failed") {
		t.Fatalf("must not look like login failed: %s", zh)
	}
	if strings.Contains(zh, "登录失败") && !strings.Contains(zh, "不是登录失败") {
		t.Fatalf("must not look like login failed: %s", zh)
	}
}
