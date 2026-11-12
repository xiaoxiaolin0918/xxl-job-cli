package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadStripsLegacyPlaintextPassword(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	raw := "{\n  \"base_url\": \"http://example.local\",\n  \"username\": \"admin\",\n  \"password\": \"should-not-persist\",\n  \"accessToken\": \"tok-secret\"\n}\n"
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if f.BaseURL != "http://example.local" || f.Username != "admin" {
		t.Fatalf("got %+v", f)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if strings.Contains(s, "should-not-persist") || strings.Contains(s, "tok-secret") || strings.Contains(s, `"password"`) {
		t.Fatalf("plaintext secret still on disk: %s", s)
	}
}

func TestSaveNeverWritesPasswordField(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := Save(path, File{BaseURL: "http://x", Username: "u"}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "password") || strings.Contains(string(b), "token") {
		t.Fatalf("unexpected secret key: %s", b)
	}
}
