package config

import (
	"fmt"
	"strings"
)

// PersistError is a local session-file write failure after Admin login already succeeded.
type PersistError struct {
	Path string
	Err  error
}

func (e *PersistError) Error() string {
	if e == nil {
		return "failed to save session"
	}
	if e.Path != "" {
		return fmt.Sprintf("failed to save session to %s: %v", e.Path, e.Err)
	}
	return fmt.Sprintf("failed to save session: %v", e.Err)
}

func (e *PersistError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// SessionPersistHint is the ok-json hint when local session persistence fails.
func SessionPersistHint() string {
	return "Admin login succeeded; only local session persistence failed. Fix the directory ACL, or write the session elsewhere with --session-path / XXLJOB_SESSION_PATH (or a writable --config dir)."
}

// ResolveSessionPath picks --session-path over XXLJOB_SESSION_PATH over the default (usually next to config).
func ResolveSessionPath(flagPath, envPath, defaultPath string) string {
	if s := strings.TrimSpace(flagPath); s != "" {
		return s
	}
	if s := strings.TrimSpace(envPath); s != "" {
		return s
	}
	return defaultPath
}
