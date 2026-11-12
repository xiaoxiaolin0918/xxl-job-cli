package config

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// File is the on-disk config. Never store password or accessToken here.
type File struct {
	BaseURL  string `json:"base_url,omitempty"`
	Username string `json:"username,omitempty"`
	Format   string `json:"format,omitempty"`
}

type Settings struct {
	BaseURL     string
	Username    string
	Password    string
	AccessToken string
	Format      string
}

func Dir() (string, error) {
	return dirFor(runtime.GOOS, os.Getenv("APPDATA"), os.Getenv("XDG_CONFIG_HOME"), userHome())
}

func userHome() string {
	h, _ := os.UserHomeDir()
	return h
}

func dirFor(goos, appdata, xdg, home string) (string, error) {
	if goos == "windows" && appdata != "" {
		return filepath.Join(appdata, "xxljob"), nil
	}
	if xdg != "" {
		return filepath.Join(xdg, "xxljob"), nil
	}
	if home == "" {
		return "", errors.New("home directory is unknown")
	}
	return filepath.Join(home, ".config", "xxljob"), nil
}

func ConfigPath() (string, error) {
	d, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "config.json"), nil
}

func SessionPath() (string, error) {
	d, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "session.json"), nil
}

// secretConfigKeys must never persist in config.json (use auth login --remember).
var secretConfigKeys = []string{
	"password", "Password", "login_password", "secret", "token",
	"access_token", "accessToken", "AccessToken",
}

func stripSecretKeys(m map[string]any) bool {
	changed := false
	for _, k := range secretConfigKeys {
		if _, ok := m[k]; ok {
			delete(m, k)
			changed = true
		}
	}
	return changed
}

func Load(path string) (File, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return File{}, nil
		}
		return File{}, err
	}
	var raw map[string]any
	if err := json.Unmarshal(b, &raw); err == nil && stripSecretKeys(raw) {
		// Rewrite file without plaintext secrets (legacy cleanup).
		_ = writeJSONFile(path, raw)
		b, _ = json.Marshal(raw)
	}
	var f File
	if err := json.Unmarshal(b, &f); err != nil {
		return File{}, err
	}
	return f, nil
}

func Save(path string, f File) error {
	// File has no password/token fields; marshal only allowlisted keys.
	return writeJSONFile(path, f)
}

func writeJSONFile(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	if err := os.WriteFile(path, b, 0o600); err != nil {
		return err
	}
	return os.Chmod(path, 0o600)
}

type Session struct {
	CookieName  string `json:"cookie_name,omitempty"`
	CookieValue string `json:"cookie_value,omitempty"`
}

func LoadSession(path string) (Session, bool, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Session{}, false, nil
		}
		return Session{}, false, err
	}
	var s Session
	if err := json.Unmarshal(b, &s); err != nil {
		return Session{}, false, err
	}
	if strings.TrimSpace(s.CookieValue) == "" {
		return Session{}, false, nil
	}
	if s.CookieName == "" {
		s.CookieName = "XXL_JOB_LOGIN_IDENTITY"
	}
	return s, true, nil
}

func SaveSession(path string, s Session) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	if s.CookieName == "" {
		s.CookieName = "XXL_JOB_LOGIN_IDENTITY"
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return os.WriteFile(path, b, 0o600)
}

func ClearSession(path string) error {
	err := os.Remove(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func LoadDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") || !strings.Contains(line, "=") {
			continue
		}
		key, val, _ := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		val = strings.Trim(val, `"'`)
		if key == "" {
			continue
		}
		if _, ok := os.LookupEnv(key); !ok {
			_ = os.Setenv(key, val)
		}
	}
	return sc.Err()
}

func FindDotEnv() string {
	candidates := []string{".env"}
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, filepath.Join(wd, ".env"))
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	return ".env"
}

func FromEnv() Settings {
	base := first(
		os.Getenv("XXLJOB_BASE_URL"),
		os.Getenv("XXL_JOB_ADMIN_URL"),
		os.Getenv("XXL_JOB_ADMIN"),
	)
	return Settings{
		BaseURL:     strings.TrimRight(strings.TrimSpace(base), "/"),
		Username:    strings.TrimSpace(os.Getenv("XXLJOB_USERNAME")),
		Password:    os.Getenv("XXLJOB_PASSWORD"),
		AccessToken: os.Getenv("XXLJOB_ACCESS_TOKEN"),
		Format:      "json",
	}
}

func MergeFile(s Settings, f File) Settings {
	if s.BaseURL == "" && f.BaseURL != "" {
		s.BaseURL = strings.TrimRight(strings.TrimSpace(f.BaseURL), "/")
	}
	if s.Username == "" && f.Username != "" {
		s.Username = f.Username
	}
	if f.Format != "" {
		s.Format = f.Format
	}
	return s
}

func first(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
