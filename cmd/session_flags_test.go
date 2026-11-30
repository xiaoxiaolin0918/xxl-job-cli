package cmd

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSessionPathFlagOverridesConfigDir(t *testing.T) {
	cfg := writeCfg(t)
	sess := filepath.Join(t.TempDir(), "custom", "session.json")
	root := NewRoot()
	buf := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(errBuf)
	root.SetArgs([]string{"--config", cfg, "--session-path", sess, "auth", "status"})
	if err := root.Execute(); err != nil {
		t.Fatalf("status: %v stderr=%s", err, errBuf.String())
	}
	var env map[string]any
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatalf("json: %v body=%s", err, buf.String())
	}
	res, _ := env["result"].(map[string]any)
	if res == nil {
		t.Fatalf("no result: %v", env)
	}
	got, _ := res["session_path"].(string)
	if got != sess {
		t.Fatalf("session_path=%q want %q", got, sess)
	}
}

func TestSessionPathEnvOverridesConfigDir(t *testing.T) {
	cfg := writeCfg(t)
	sess := filepath.Join(t.TempDir(), "from-env", "session.json")
	t.Setenv("XXLJOB_SESSION_PATH", sess)
	root := NewRoot()
	buf := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(errBuf)
	root.SetArgs([]string{"--config", cfg, "auth", "status"})
	if err := root.Execute(); err != nil {
		t.Fatalf("status: %v stderr=%s", err, errBuf.String())
	}
	var env map[string]any
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatalf("json: %v body=%s", err, buf.String())
	}
	res, _ := env["result"].(map[string]any)
	got, _ := res["session_path"].(string)
	if got != sess {
		t.Fatalf("session_path=%q want %q", got, sess)
	}
}

func TestSessionPathFlagWinsOverEnv(t *testing.T) {
	cfg := writeCfg(t)
	flagPath := filepath.Join(t.TempDir(), "flag", "session.json")
	envPath := filepath.Join(t.TempDir(), "env", "session.json")
	t.Setenv("XXLJOB_SESSION_PATH", envPath)
	root := NewRoot()
	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(new(bytes.Buffer))
	root.SetArgs([]string{"--config", cfg, "--session-path", flagPath, "auth", "status"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	var env map[string]any
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	res, _ := env["result"].(map[string]any)
	got, _ := res["session_path"].(string)
	if got != flagPath {
		t.Fatalf("session_path=%q want %q", got, flagPath)
	}
}

func TestDoctorReportsSessionPathOverride(t *testing.T) {
	cfg := writeCfg(t)
	sess := filepath.Join(t.TempDir(), "doc-session.json")
	root := NewRoot()
	buf := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(errBuf)
	root.SetArgs([]string{"--config", cfg, "--session-path", sess, "doctor"})
	_ = root.Execute()
	body := buf.String()
	if body == "" {
		body = errBuf.String()
	}
	var env map[string]any
	if err := json.Unmarshal([]byte(body), &env); err != nil {
		t.Fatalf("json: %v body=%q", err, body)
	}
	res, _ := env["result"].(map[string]any)
	if res == nil {
		t.Fatalf("no result: %v", env)
	}
	got, _ := res["session_path"].(string)
	if got != sess {
		t.Fatalf("session_path=%q want %q", got, sess)
	}
}

func TestWebLoginDryRunTimeoutDefaultAndFlag(t *testing.T) {
	cfg := writeCfg(t)

	run := func(args ...string) map[string]any {
		t.Helper()
		root := NewRoot()
		buf := new(bytes.Buffer)
		root.SetOut(buf)
		root.SetErr(new(bytes.Buffer))
		root.SetArgs(args)
		if err := root.Execute(); err != nil {
			t.Fatalf("args=%v err=%v body=%s", args, err, buf.String())
		}
		var env map[string]any
		if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
			t.Fatalf("json: %v body=%s", err, buf.String())
		}
		return env
	}

	defEnv := run("--config", cfg, "--dry-run", "auth", "login", "--web")
	if defEnv["ok"] != true || defEnv["dry_run"] != true {
		t.Fatalf("default dry-run: %v", defEnv)
	}
	would, _ := defEnv["would"].(map[string]any)
	if would["timeout_s"] != float64(int(webLoginTimeout.Seconds())) {
		t.Fatalf("default timeout_s=%v want %v", would["timeout_s"], webLoginTimeout.Seconds())
	}

	custom := run("--config", cfg, "--dry-run", "auth", "login", "--web", "--web-timeout", "10m")
	would, _ = custom["would"].(map[string]any)
	if would["timeout_s"] != float64((10 * time.Minute).Seconds()) {
		t.Fatalf("custom timeout_s=%v", would["timeout_s"])
	}
}

func TestWebTimeoutRejectedWhenTooLongOrZero(t *testing.T) {
	cfg := writeCfg(t)
	for _, to := range []string{"11m", "0s"} {
		root := NewRoot()
		buf := new(bytes.Buffer)
		errBuf := new(bytes.Buffer)
		root.SetOut(buf)
		root.SetErr(errBuf)
		root.SetArgs([]string{"--config", cfg, "auth", "login", "--web", "--web-timeout", to})
		err := root.Execute()
		if err == nil {
			t.Fatalf("timeout %s should fail", to)
		}
		body := errBuf.String()
		if body == "" {
			body = buf.String()
		}
		if !strings.Contains(body, "--web-timeout") {
			t.Fatalf("timeout %s body=%s err=%v", to, body, err)
		}
		if strings.Contains(strings.ToLower(body), "login failed") {
			t.Fatalf("must not be labeled login failed: %s", body)
		}
	}
}

func TestRootHasSessionPathFlag(t *testing.T) {
	root := NewRoot()
	if root.PersistentFlags().Lookup("session-path") == nil {
		t.Fatal("missing persistent --session-path")
	}
	login, _, err := root.Find([]string{"auth", "login"})
	if err != nil {
		t.Fatal(err)
	}
	if login.Flags().Lookup("web-timeout") == nil {
		t.Fatal("missing --web-timeout")
	}
}
