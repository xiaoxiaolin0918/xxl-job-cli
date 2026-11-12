package cmd

import "testing"

func TestCompareSemver(t *testing.T) {
	if CompareSemver("0.2.0", "0.3.0") != RelOutdated {
		t.Fatal("expected outdated")
	}
	if CompareSemver("0.3.0", "v0.3.0") != RelEqual {
		t.Fatal("expected equal")
	}
	if CompareSemver("0.4.0", "0.3.0") != RelAhead {
		t.Fatal("expected ahead")
	}
}
