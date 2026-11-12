package audit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAppendAndQuery(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "audit.jsonl")
	s := Store{Path: path}
	e1 := Entry{
		Time:    time.Date(2026, 10, 29, 1, 0, 0, 0, time.UTC).Format(time.RFC3339),
		Command: "xxljob job list",
		Risk:    "read",
		Profile: "lab",
		Argv:    []string{"xxljob", "job", "list"},
		Exit:    0,
		OK:      true,
	}
	e2 := Entry{
		Time:    time.Date(2026, 10, 29, 2, 0, 0, 0, time.UTC).Format(time.RFC3339),
		Command: "xxljob job trigger",
		Risk:    "high-risk-write",
		Profile: "prod",
		Argv:    []string{"xxljob", "job", "trigger", "--id", "1"},
		Exit:    10,
		OK:      false,
		Error:   "confirmation_required",
	}
	if err := s.Append(e1); err != nil {
		t.Fatal(err)
	}
	if err := s.Append(e2); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 2 {
		t.Fatalf("lines=%d body=%s", len(lines), raw)
	}
	all, err := s.Query(Filter{})
	if err != nil || len(all) != 2 {
		t.Fatalf("all=%d err=%v", len(all), err)
	}
	byCmd, err := s.Query(Filter{CommandContains: "job list"})
	if err != nil || len(byCmd) != 1 || byCmd[0].Command != e1.Command {
		t.Fatalf("%+v err=%v", byCmd, err)
	}
	byProf, err := s.Query(Filter{Profile: "prod"})
	if err != nil || len(byProf) != 1 {
		t.Fatalf("%+v", byProf)
	}
	tail, err := s.Tail(1)
	if err != nil || len(tail) != 1 || tail[0].Exit != 10 {
		t.Fatalf("%+v err=%v", tail, err)
	}
}

func TestRedactArgv(t *testing.T) {
	argv := []string{"xxljob", "auth", "login", "--username", "admin", "--password", "s3cret-pass", "--base-url", "http://x"}
	got := RedactArgv(argv, []string{"s3cret-pass"})
	joined := strings.Join(got, " ")
	if strings.Contains(joined, "s3cret-pass") {
		t.Fatalf("password leaked: %v", got)
	}
	found := false
	for i, a := range got {
		if a == "--password" && i+1 < len(got) && got[i+1] == "***" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected masked password value: %v", got)
	}
	eq := RedactArgv([]string{"xxljob", "auth", "login", "--password=s3cret-pass"}, nil)
	last := eq[len(eq)-1]
	if !strings.HasPrefix(last, "--password=") || !strings.HasSuffix(last, "***") {
		t.Fatalf("eq form: %v", eq)
	}
}

func TestRedactErrorMessage(t *testing.T) {
	msg := RedactError("login failed token=abc12345 password=secretXX", []string{"abc12345", "secretXX"})
	if strings.Contains(msg, "abc12345") || strings.Contains(msg, "secretXX") {
		t.Fatalf("not redacted: %s", msg)
	}
}

func TestQueryMissingFile(t *testing.T) {
	s := Store{Path: filepath.Join(t.TempDir(), "missing.jsonl")}
	got, err := s.Query(Filter{})
	if err != nil || len(got) != 0 {
		t.Fatalf("got=%v err=%v", got, err)
	}
}

func TestPathUnder(t *testing.T) {
	p := PathUnder(filepath.Join("tmp", "xxljob"))
	if !strings.HasSuffix(p, "audit.jsonl") {
		t.Fatalf("%s", p)
	}
}
