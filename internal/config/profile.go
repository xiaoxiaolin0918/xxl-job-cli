package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const (
	DefaultProfile   = "default"
	profilesMetaFile = "profiles.json"
	profilesDirName  = "profiles"
)

var profileNameRE = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,63}$`)

// Meta is the on-disk profiles.json (current profile pointer only).
type Meta struct {
	Current string `json:"current"`
}

func ValidateProfileName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("profile name is empty")
	}
	if strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("invalid profile name %q", name)
	}
	if name == "." || name == ".." {
		return fmt.Errorf("invalid profile name %q", name)
	}
	if !profileNameRE.MatchString(name) {
		return fmt.Errorf("invalid profile name %q (want letters, digits, _ or -, max 64)", name)
	}
	return nil
}

func MetaPath(configDir string) string {
	return filepath.Join(configDir, profilesMetaFile)
}

func LoadMeta(configDir string) (Meta, error) {
	b, err := os.ReadFile(MetaPath(configDir))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Meta{Current: DefaultProfile}, nil
		}
		return Meta{}, err
	}
	var m Meta
	if err := json.Unmarshal(b, &m); err != nil {
		return Meta{}, fmt.Errorf("parse %s: %w", MetaPath(configDir), err)
	}
	if strings.TrimSpace(m.Current) == "" {
		m.Current = DefaultProfile
	}
	if err := ValidateProfileName(m.Current); err != nil {
		return Meta{}, fmt.Errorf("profiles.json current: %w", err)
	}
	return m, nil
}

func SaveMeta(configDir string, m Meta) error {
	if strings.TrimSpace(m.Current) == "" {
		m.Current = DefaultProfile
	}
	if err := ValidateProfileName(m.Current); err != nil {
		return err
	}
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	path := MetaPath(configDir)
	if err := os.WriteFile(path, b, 0o600); err != nil {
		return err
	}
	return os.Chmod(path, 0o600)
}

func CurrentProfile(configDir string) (string, error) {
	m, err := LoadMeta(configDir)
	if err != nil {
		return "", err
	}
	return m.Current, nil
}

func SetCurrent(configDir, name string) error {
	if err := ValidateProfileName(name); err != nil {
		return err
	}
	if err := EnsureProfile(configDir, name); err != nil {
		return err
	}
	return SaveMeta(configDir, Meta{Current: name})
}

// PathsForProfile returns config.json and session.json for a profile.
// The default profile keeps the legacy flat layout for v0.1 compatibility.
func PathsForProfile(configDir, name string) (configPath, sessionPath string, err error) {
	if err := ValidateProfileName(name); err != nil {
		return "", "", err
	}
	if name == DefaultProfile {
		return filepath.Join(configDir, "config.json"), filepath.Join(configDir, "session.json"), nil
	}
	dir := filepath.Join(configDir, profilesDirName, name)
	return filepath.Join(dir, "config.json"), filepath.Join(dir, "session.json"), nil
}

func ProfileDir(configDir, name string) (string, error) {
	cfg, _, err := PathsForProfile(configDir, name)
	if err != nil {
		return "", err
	}
	return filepath.Dir(cfg), nil
}

func EnsureProfile(configDir, name string) error {
	dir, err := ProfileDir(configDir, name)
	if err != nil {
		return err
	}
	return os.MkdirAll(dir, 0o700)
}

func ListProfiles(configDir string) ([]string, error) {
	set := map[string]struct{}{DefaultProfile: {}}
	m, err := LoadMeta(configDir)
	if err != nil {
		return nil, err
	}
	set[m.Current] = struct{}{}

	entries, err := os.ReadDir(filepath.Join(configDir, profilesDirName))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		if ValidateProfileName(name) != nil || name == DefaultProfile {
			continue
		}
		set[name] = struct{}{}
	}
	out := make([]string, 0, len(set))
	for name := range set {
		out = append(out, name)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i] == DefaultProfile {
			return true
		}
		if out[j] == DefaultProfile {
			return false
		}
		return out[i] < out[j]
	})
	return out, nil
}

// ResolveProfileName picks flag > env > profiles.json current > default.
func ResolveProfileName(flagProfile, envProfile, configDir string) (string, error) {
	for _, c := range []string{strings.TrimSpace(flagProfile), strings.TrimSpace(envProfile)} {
		if c == "" {
			continue
		}
		if err := ValidateProfileName(c); err != nil {
			return "", err
		}
		return c, nil
	}
	return CurrentProfile(configDir)
}
