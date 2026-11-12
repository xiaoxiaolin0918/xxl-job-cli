package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateAndPaths(t *testing.T) {
	if err := ValidateProfileName(""); err == nil {
		t.Fatal("empty should fail")
	}
	if err := ValidateProfileName("../x"); err == nil {
		t.Fatal("path should fail")
	}
	if err := ValidateProfileName("dev"); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	cfg, sess, err := PathsForProfile(dir, DefaultProfile)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(cfg) != "config.json" || filepath.Dir(cfg) != dir {
		t.Fatalf("default cfg=%s", cfg)
	}
	if filepath.Base(sess) != "session.json" {
		t.Fatalf("sess=%s", sess)
	}
	cfg2, sess2, err := PathsForProfile(dir, "lab")
	if err != nil {
		t.Fatal(err)
	}
	wantSub := filepath.Join("profiles", "lab")
	if !strings.Contains(cfg2, wantSub) {
		t.Fatalf("named cfg=%s want sub=%s", cfg2, wantSub)
	}
	if filepath.Dir(cfg2) != filepath.Dir(sess2) {
		t.Fatalf("cfg/sess dirs differ: %s vs %s", cfg2, sess2)
	}
}

func TestMetaRoundTripAndList(t *testing.T) {
	dir := t.TempDir()
	if err := SetCurrent(dir, "staging"); err != nil {
		t.Fatal(err)
	}
	cur, err := CurrentProfile(dir)
	if err != nil || cur != "staging" {
		t.Fatalf("cur=%s err=%v", cur, err)
	}
	names, err := ListProfiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(names) < 2 || names[0] != DefaultProfile {
		t.Fatalf("names=%v", names)
	}
	found := false
	for _, n := range names {
		if n == "staging" {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing staging in %v", names)
	}
}

func TestResolveProfileName(t *testing.T) {
	dir := t.TempDir()
	_ = SetCurrent(dir, "frommeta")
	got, err := ResolveProfileName("flagged", "env", dir)
	if err != nil || got != "flagged" {
		t.Fatalf("got=%s err=%v", got, err)
	}
	got, err = ResolveProfileName("", "envprof", dir)
	if err != nil || got != "envprof" {
		t.Fatalf("got=%s err=%v", got, err)
	}
	got, err = ResolveProfileName("", "", dir)
	if err != nil || got != "frommeta" {
		t.Fatalf("got=%s err=%v", got, err)
	}
	empty := t.TempDir()
	got, err = ResolveProfileName("", "", empty)
	if err != nil || got != DefaultProfile {
		t.Fatalf("got=%s err=%v", got, err)
	}
	_ = os.WriteFile(filepath.Join(empty, "keep"), []byte("x"), 0o600)
}
