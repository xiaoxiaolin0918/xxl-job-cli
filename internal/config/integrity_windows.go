//go:build windows

package config

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

func processIntegrityLevel() (uint32, bool) {
	var tok windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_QUERY, &tok); err != nil {
		return 0, false
	}
	defer tok.Close()

	var needed uint32
	_ = windows.GetTokenInformation(tok, windows.TokenIntegrityLevel, nil, 0, &needed)
	if needed == 0 {
		return 0, false
	}
	buf := make([]byte, needed)
	if err := windows.GetTokenInformation(tok, windows.TokenIntegrityLevel, &buf[0], uint32(len(buf)), &needed); err != nil {
		return 0, false
	}
	if uintptr(len(buf)) < unsafe.Sizeof(windows.SIDAndAttributes{}) {
		return 0, false
	}
	saa := (*windows.SIDAndAttributes)(unsafe.Pointer(&buf[0]))
	return integrityRID(saa.Sid)
}

func objectIntegrityLevel(path string) (uint32, bool) {
	p := existingAncestor(path)
	if p == "" {
		return 0, false
	}
	sd, err := windows.GetNamedSecurityInfo(p, windows.SE_FILE_OBJECT, windows.LABEL_SECURITY_INFORMATION)
	if err != nil || sd == nil {
		return 0, false
	}
	sddl := sd.String()
	if rid, found := parseMandatoryLabelRID(sddl); found {
		return rid, true
	}
	// Query succeeded but no mandatory label ACE: Windows treats this as Medium.
	return integrityMedium, true
}

func existingAncestor(path string) string {
	p := filepath.Clean(strings.TrimSpace(path))
	if p == "" || p == "." {
		return ""
	}
	for {
		if _, err := os.Lstat(p); err == nil {
			return p
		}
		next := filepath.Dir(p)
		if next == p {
			return ""
		}
		p = next
	}
}

func integrityRID(sid *windows.SID) (uint32, bool) {
	if sid == nil {
		return 0, false
	}
	if sid.IdentifierAuthority() != windows.SECURITY_MANDATORY_LABEL_AUTHORITY {
		return 0, false
	}
	n := sid.SubAuthorityCount()
	if n < 1 {
		return 0, false
	}
	return sid.SubAuthority(uint32(n - 1)), true
}

var mandatoryLabelACE = regexp.MustCompile(`(?i)\(ML;[^;]*;[^;]*;[^;]*;[^;]*;([^)]+)\)`)

func parseMandatoryLabelRID(sddl string) (uint32, bool) {
	m := mandatoryLabelACE.FindStringSubmatch(sddl)
	if len(m) < 2 {
		return 0, false
	}
	tok := strings.TrimSpace(m[1])
	switch strings.ToUpper(tok) {
	case "LW":
		return integrityLow, true
	case "ME":
		return integrityMedium, true
	case "HI":
		return integrityHigh, true
	case "SI":
		return integritySystem, true
	}
	if rid, ok := parseIntegritySID(tok); ok {
		return rid, true
	}
	return 0, false
}

func parseIntegritySID(s string) (uint32, bool) {
	const prefix = "S-1-16-"
	if len(s) <= len(prefix) || !strings.EqualFold(s[:len(prefix)], prefix) {
		return 0, false
	}
	n, err := strconv.ParseUint(s[len(prefix):], 10, 32)
	if err != nil {
		return 0, false
	}
	return uint32(n), true
}
