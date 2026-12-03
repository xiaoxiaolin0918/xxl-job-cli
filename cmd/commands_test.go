package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVersionEnvelope(t *testing.T) {
	root := NewRoot()
	buf := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(errBuf)
	root.SetArgs([]string{"--version"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	var env map[string]any
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatalf("json: %v body=%s", err, buf.String())
	}
	if env["ok"] != true {
		t.Fatalf("ok: %v", env)
	}
	res := env["result"].(map[string]any)
	if res["version"] != "0.3.6" || res["name"] != "xxljob" {
		t.Fatalf("result: %v", res)
	}
}

func writeCfg(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config.json")
	if err := os.WriteFile(cfg, []byte("{\"base_url\":\"http://127.0.0.1:9/xxl-job-admin\"}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestJobTriggerRequiresYes(t *testing.T) {
	cfg := writeCfg(t)
	root := NewRoot()
	buf := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(errBuf)
	root.SetArgs([]string{"--config", cfg, "job", "trigger", "--id", "1"})
	err := root.Execute()
	if err == nil {
		t.Fatal("expected confirmation error")
	}
	pe, ok := err.(*PrintedError)
	if !ok || pe.ExitCode() != 10 {
		t.Fatalf("want exit 10 PrintedError, got %T %v stderr=%s stdout=%s", err, err, errBuf.String(), buf.String())
	}
}

func TestJobRemoveRequiresYes(t *testing.T) {
	cfg := writeCfg(t)
	root := NewRoot()
	errBuf := new(bytes.Buffer)
	root.SetOut(new(bytes.Buffer))
	root.SetErr(errBuf)
	root.SetArgs([]string{"--config", cfg, "job", "remove", "--id", "1"})
	err := root.Execute()
	pe, ok := err.(*PrintedError)
	if !ok || pe.ExitCode() != 10 {
		t.Fatalf("want exit 10, got %T %v %s", err, err, errBuf.String())
	}
}

func TestJobAddDryRun(t *testing.T) {
	cfg := writeCfg(t)
	root := NewRoot()
	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(new(bytes.Buffer))
	root.SetArgs([]string{
		"--config", cfg, "--dry-run",
		"job", "add",
		"--job-group", "1",
		"--job-desc", "demo",
		"--author", "cli",
		"--schedule-conf", "0 0 * * * ?",
		"--handler", "demoHandler",
	})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	var env map[string]any
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env["ok"] != true || env["dry_run"] != true {
		t.Fatalf("%v", env)
	}
}

func TestCommandTreeHasNewSurface(t *testing.T) {
	root := NewRoot()
	names := map[string]bool{}
	for _, c := range root.Commands() {
		names[c.Name()] = true
	}
	for _, want := range []string{"job", "executor", "log", "chart", "glue", "registry", "update", "auth", "doctor"} {
		if !names[want] {
			t.Fatalf("missing command %s in %v", want, names)
		}
	}
	job, _, err := root.Find([]string{"job"})
	if err != nil {
		t.Fatal(err)
	}
	subs := map[string]bool{}
	for _, c := range job.Commands() {
		subs[c.Name()] = true
	}
	for _, want := range []string{"list", "add", "update", "remove", "trigger", "start", "stop", "next-trigger-time"} {
		if !subs[want] {
			t.Fatalf("job missing %s", want)
		}
	}
}

func TestWebLoginFormIncludesRemember(t *testing.T) {
	html := webLoginFormHTML("http://example/xxl-job-admin", "admin", "", "zh", true)
	if !strings.Contains(html, `name="remember"`) {
		t.Fatal("missing remember checkbox")
	}
	if !strings.Contains(html, "checked") {
		t.Fatal("remember should be checked when pref true")
	}
}

func TestRootHasAutoLoginFlag(t *testing.T) {
	root := NewRoot()
	f := root.PersistentFlags().Lookup("auto-login")
	if f == nil {
		t.Fatal("missing persistent --auto-login flag")
	}
	if f.DefValue != "false" {
		t.Fatalf("def=%q", f.DefValue)
	}
}

func TestLogoutHelpMentionsForget(t *testing.T) {
	root := NewRoot()
	logout, _, err := root.Find([]string{"auth", "logout"})
	if err != nil || logout == nil || logout.Name() != "logout" {
		t.Fatalf("find logout: %v %v", err, logout)
	}
	blob := logout.Long + "\n" + logout.Short
	if !strings.Contains(blob, "login.cred") || !strings.Contains(blob, "--forget") {
		t.Fatalf("logout help should mention --forget + login.cred: %s", blob)
	}
	if logout.Flags().Lookup("forget") == nil {
		t.Fatal("missing --forget flag")
	}
	if logout.Flags().Lookup("clear-password") == nil {
		t.Fatal("missing --clear-password alias")
	}
}

func TestLogoutDryRunKeepsCredByDefault(t *testing.T) {
	cfg := writeCfg(t)
	root := NewRoot()
	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(new(bytes.Buffer))
	root.SetArgs([]string{"--config", cfg, "--dry-run", "auth", "logout"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	var env map[string]any
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatalf("json: %v body=%s", err, buf.String())
	}
	would, _ := env["would"].(map[string]any)
	if would == nil || would["clear_local_session"] != true {
		t.Fatalf("would=%v", would)
	}
	if would["clear_login_cred"] != false {
		t.Fatalf("default logout must NOT clear login.cred; would=%v", would)
	}
}

func TestLogoutDryRunForgetClearsCred(t *testing.T) {
	cfg := writeCfg(t)
	root := NewRoot()
	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(new(bytes.Buffer))
	root.SetArgs([]string{"--config", cfg, "--dry-run", "auth", "logout", "--forget"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	var env map[string]any
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatalf("json: %v body=%s", err, buf.String())
	}
	would, _ := env["would"].(map[string]any)
	if would == nil || would["clear_login_cred"] != true || would["clear_local_session"] != true {
		t.Fatalf("would=%v", would)
	}
}

func TestDoctorReportsCanAutoLogin(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config.json")
	if err := os.WriteFile(cfg, []byte("{}" + "\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	root := NewRoot()
	buf := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(errBuf)
	root.SetArgs([]string{"--config", cfg, "doctor"})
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
	if _, ok := res["can_auto_login"]; !ok {
		t.Fatalf("doctor missing can_auto_login: %v", res)
	}
	if _, ok := res["remembered"]; !ok {
		t.Fatalf("doctor missing remembered: %v", res)
	}
}


