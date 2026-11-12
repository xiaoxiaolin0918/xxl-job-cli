package cmd

import "testing"

func TestReleaseAssetName(t *testing.T) {
	n, err := releaseAssetName("windows", "amd64")
	if err != nil || n != "xxljob_windows_amd64.exe" {
		t.Fatalf("got %q %v", n, err)
	}
}

func TestParseChecksums(t *testing.T) {
	m := parseChecksums("abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789  xxljob_windows_amd64.exe\n")
	if m["xxljob_windows_amd64.exe"] == "" {
		t.Fatal("missing checksum")
	}
}

func TestStatusVsLatest(t *testing.T) {
	if statusVsLatest("0.2.0", "v0.3.0") != "outdated" {
		t.Fatal("expected outdated")
	}
}
