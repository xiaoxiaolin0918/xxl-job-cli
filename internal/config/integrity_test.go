package config

import (
	"strings"
	"testing"
)

func stubIntegrity(t *testing.T, proc uint32, procOK bool, obj uint32, objOK bool) {
	t.Helper()
	origP, origO := processIntegrityFn, objectIntegrityFn
	processIntegrityFn = func() (uint32, bool) { return proc, procOK }
	objectIntegrityFn = func(string) (uint32, bool) { return obj, objOK }
	t.Cleanup(func() {
		processIntegrityFn = origP
		objectIntegrityFn = origO
	})
}

func TestWriteUpBlocked(t *testing.T) {
	t.Run("low process medium dir", func(t *testing.T) {
		stubIntegrity(t, integrityLow, true, integrityMedium, true)
		if !WriteUpBlocked(`D:\work\project\.tmp\session.json`) {
			t.Fatal("expected write-up block")
		}
	})
	t.Run("same level", func(t *testing.T) {
		stubIntegrity(t, integrityMedium, true, integrityMedium, true)
		if WriteUpBlocked(`D:\tmp\session.json`) {
			t.Fatal("same level is not write-up")
		}
	})
	t.Run("write-down", func(t *testing.T) {
		stubIntegrity(t, integrityMedium, true, integrityLow, true)
		if WriteUpBlocked(`D:\tmp\session.json`) {
			t.Fatal("higher process writing to lower dir is allowed")
		}
	})
	t.Run("process unknown", func(t *testing.T) {
		stubIntegrity(t, 0, false, integrityMedium, true)
		if WriteUpBlocked(`D:\tmp\session.json`) {
			t.Fatal("must not report mismatch when process level is unknown")
		}
	})
	t.Run("object unknown", func(t *testing.T) {
		stubIntegrity(t, integrityLow, true, 0, false)
		if WriteUpBlocked(`D:\tmp\session.json`) {
			t.Fatal("must not report mismatch when object level is unknown")
		}
	})
}

func TestSessionPersistHintForIntegrityMismatch(t *testing.T) {
	stubIntegrity(t, integrityLow, true, integrityMedium, true)
	h := SessionPersistHintFor(`D:\work\project\.tmp\xxljob-sess\session.json`)
	for _, want := range []string{"Admin login succeeded", "No-Write-Up", "--session-path", "XXLJOB_SESSION_PATH", "not a login failure", "Low-integrity"} {
		if !strings.Contains(h, want) {
			t.Fatalf("hint missing %q: %s", want, h)
		}
	}
	if strings.Contains(h, "Fix the directory ACL") {
		t.Fatalf("integrity hint should not be the generic ACL hint: %s", h)
	}
	zh := SessionPersistHintForLang(`D:\work\project\.tmp\xxljob-sess\session.json`, "zh")
	for _, want := range []string{"No-Write-Up", "--session-path", "不是登录失败", "低完整性", "沙箱"} {
		if !strings.Contains(zh, want) {
			t.Fatalf("zh hint missing %q: %s", want, zh)
		}
	}
	if strings.Contains(zh, "请修复目录 ACL") {
		t.Fatalf("zh integrity hint should not be the generic ACL hint: %s", zh)
	}
	if strings.Contains(strings.ToLower(zh), "login failed") {
		t.Fatalf("must not look like a login failure: %s", zh)
	}
	if strings.Contains(zh, "登录失败") && !strings.Contains(zh, "不是登录失败") {
		t.Fatalf("must not look like a login failure: %s", zh)
	}
}

func TestSessionPersistHintUnchangedWhenUndetected(t *testing.T) {
	stubIntegrity(t, 0, false, 0, false)
	path := `D:\work\project\.tmp\session.json`
	if got := SessionPersistHintFor(path); got != SessionPersistHint() {
		t.Fatalf("want default hint, got %s", got)
	}
	if got := SessionPersistHintForLang(path, "zh"); got != sessionPersistHintACLZH {
		t.Fatalf("want default zh hint, got %s", got)
	}
	h := SessionPersistHint()
	for _, want := range []string{"Admin login succeeded", "session", "--session-path", "XXLJOB_SESSION_PATH", "ACL", "--config"} {
		if !strings.Contains(h, want) {
			t.Fatalf("default hint missing %q: %s", want, h)
		}
	}
}
