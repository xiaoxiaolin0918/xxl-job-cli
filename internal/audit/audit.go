package audit

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Entry is one JSONL audit record. Never store password/cookie/token values.
type Entry struct {
	Time    string   `json:"time"`
	Profile string   `json:"profile,omitempty"`
	Risk    string   `json:"risk,omitempty"`
	Argv    []string `json:"argv,omitempty"`
	Exit    int      `json:"exit"`
	OK      bool     `json:"ok"`
	Command string   `json:"command,omitempty"`
	Error   string   `json:"error,omitempty"`
}

// Filter selects audit rows.
type Filter struct {
	CommandContains string
	Profile         string
	Since           *time.Time
	Limit           int
}

// Store appends/queries a JSONL audit file.
type Store struct {
	Path string
	mu   sync.Mutex
}

// PathUnder returns <configDir>/audit.jsonl (shared across profiles).
func PathUnder(configDir string) string {
	return filepath.Join(configDir, "audit.jsonl")
}

// Append writes one JSON line. Creates parent dirs as needed.
func (s *Store) Append(e Entry) error {
	if s == nil || strings.TrimSpace(s.Path) == "" {
		return errors.New("audit store path empty")
	}
	if strings.TrimSpace(e.Time) == "" {
		e.Time = time.Now().UTC().Format(time.RFC3339)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(s.Path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	if _, err := f.Write(append(b, '\n')); err != nil {
		return err
	}
	_ = os.Chmod(s.Path, 0o600)
	return nil
}

// Query returns matching entries in file order. Limit<=0 means no limit (keep last N when set).
func (s *Store) Query(f Filter) ([]Entry, error) {
	if s == nil || strings.TrimSpace(s.Path) == "" {
		return nil, errors.New("audit store path empty")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	file, err := os.Open(s.Path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []Entry{}, nil
		}
		return nil, err
	}
	defer file.Close()

	cmdSub := strings.ToLower(strings.TrimSpace(f.CommandContains))
	prof := strings.TrimSpace(f.Profile)
	out := []Entry{}
	sc := bufio.NewScanner(file)
	buf := make([]byte, 0, 64*1024)
	sc.Buffer(buf, 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var e Entry
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			continue
		}
		hay := strings.ToLower(e.Command + " " + strings.Join(e.Argv, " "))
		if cmdSub != "" && !strings.Contains(hay, cmdSub) {
			continue
		}
		if prof != "" && e.Profile != prof {
			continue
		}
		if f.Since != nil {
			ts, err := time.Parse(time.RFC3339, e.Time)
			if err != nil {
				continue
			}
			if ts.Before(*f.Since) {
				continue
			}
		}
		out = append(out, e)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if f.Limit > 0 && len(out) > f.Limit {
		out = out[len(out)-f.Limit:]
	}
	return out, nil
}

// Tail returns the last n entries (newest last). n<=0 defaults to 20.
func (s *Store) Tail(n int) ([]Entry, error) {
	if n <= 0 {
		n = 20
	}
	return s.Query(Filter{Limit: n})
}

// RedactError masks known secrets in an error message.
func RedactError(msg string, secrets []string) string {
	s := msg
	for _, sec := range secrets {
		if len(sec) < 4 {
			continue
		}
		s = strings.ReplaceAll(s, sec, "***")
	}
	return s
}

// RedactArgv returns a copy of argv with secret flag values and known secrets masked.
func RedactArgv(argv []string, secrets []string) []string {
	if len(argv) == 0 {
		return nil
	}
	out := make([]string, len(argv))
	copy(out, argv)
	for i := 0; i < len(out); i++ {
		arg := out[i]
		lower := strings.ToLower(arg)
		masked := false
		for _, prefix := range []string{"--password=", "--access-token=", "--token="} {
			if strings.HasPrefix(lower, prefix) {
				out[i] = arg[:len(prefix)] + "***"
				masked = true
				break
			}
		}
		if masked {
			continue
		}
		if strings.EqualFold(arg, "--password") || strings.EqualFold(arg, "--access-token") {
			if i+1 < len(out) {
				out[i+1] = "***"
				i++
			}
		}
	}
	joined := strings.Join(out, "\x00")
	for _, sec := range secrets {
		if len(sec) < 4 {
			continue
		}
		joined = strings.ReplaceAll(joined, sec, "***")
	}
	return strings.Split(joined, "\x00")
}
