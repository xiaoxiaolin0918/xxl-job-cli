package cmd

import "testing"

func TestSessionPathIntegrityCheckSilentWhenNotBlocked(t *testing.T) {
	name, ok, detail, present := sessionPathIntegrityCheck(t.TempDir())
	if present {
		t.Fatalf("unexpected integrity check on unlabeled temp dir: name=%s ok=%v detail=%s", name, ok, detail)
	}
}
