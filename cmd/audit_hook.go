package cmd

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/audit"
)

func (a *App) ensureAuditStore() *audit.Store {
	if a.auditStore != nil {
		return a.auditStore
	}
	if testing.Testing() {
		return nil
	}
	if strings.TrimSpace(a.auditPath) == "" {
		return nil
	}
	a.auditStore = &audit.Store{Path: a.auditPath}
	return a.auditStore
}

func (a *App) recordOutcome(command, riskLevel string, argv []string, exit int, ok bool, errMsg string) {
	store := a.ensureAuditStore()
	if store == nil {
		return
	}
	msg := audit.RedactError(errMsg, a.secrets)
	redacted := audit.RedactArgv(argv, a.secrets)
	_ = store.Append(audit.Entry{
		Time:    time.Now().UTC().Format(time.RFC3339),
		Command: command,
		Risk:    riskLevel,
		Profile: a.profile,
		Argv:    redacted,
		Exit:    exit,
		OK:      ok,
		Error:   msg,
	})
}

func cmdRisk(cmd *cobra.Command) string {
	if cmd == nil {
		return ""
	}
	if cmd.Annotations != nil {
		if r := cmd.Annotations["risk"]; r != "" {
			return r
		}
	}
	return ""
}

func shouldSkipAudit(cmd *cobra.Command) bool {
	if cmd == nil {
		return true
	}
	name := cmd.Name()
	if name == "help" || name == "completion" {
		return true
	}
	path := cmd.CommandPath()
	if strings.Contains(path, " audit ") || strings.HasSuffix(path, " audit") {
		return true
	}
	return false
}

func osArgv() []string {
	return append([]string{}, os.Args...)
}
