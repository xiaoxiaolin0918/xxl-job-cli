//go:build windows

package config

import (
	"testing"
)

func TestParseMandatoryLabelRID(t *testing.T) {
	cases := []struct {
		sddl string
		rid  uint32
		ok   bool
	}{
		{`S:AI(ML;OICI;NW;;;LW)`, integrityLow, true},
		{`S:(ML;;NW;;;ME)`, integrityMedium, true},
		{`S:AI(ML;OICIID;NW;;;HI)`, integrityHigh, true},
		{`S:(ML;;NW;;;SI)`, integritySystem, true},
		{`S:AI(ML;OICIID;NW;;;S-1-16-8192)`, integrityMedium, true},
		{`S:AI(ML;OICI;NW;;;S-1-16-4096)`, integrityLow, true},
		{`O:LAD:AI(A;ID;FA;;;BA)`, 0, false},
		{``, 0, false},
	}
	for _, tc := range cases {
		rid, ok := parseMandatoryLabelRID(tc.sddl)
		if ok != tc.ok || rid != tc.rid {
			t.Fatalf("sddl=%q got rid=%x ok=%v want rid=%x ok=%v", tc.sddl, rid, ok, tc.rid, tc.ok)
		}
	}
}

func TestProcessIntegrityReadable(t *testing.T) {
	rid, ok := processIntegrityLevel()
	if !ok {
		t.Fatal("should read current process integrity")
	}
	switch rid {
	case integrityUntrusted, integrityLow, integrityMedium, integrityHigh, integritySystem:
	default:
		t.Fatalf("unexpected process integrity rid %x", rid)
	}
}

func TestUnlabeledTempDirIsMedium(t *testing.T) {
	dir := t.TempDir()
	rid, ok := objectIntegrityLevel(dir)
	if !ok {
		t.Fatal("should read object integrity of temp dir")
	}
	if rid != integrityMedium {
		t.Fatalf("unlabeled temp dir rid=%x want medium", rid)
	}
	// session.json does not exist; ancestor should be the temp dir.
	rid2, ok := objectIntegrityLevel(dir + `\session.json`)
	if !ok || rid2 != rid {
		t.Fatalf("ancestor of missing session.json: rid=%x ok=%v want %x", rid2, ok, rid)
	}
}
