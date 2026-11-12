package cmd

import (
	"github.com/spf13/cobra"

	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/audit"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/risk"
)

func (a *App) newAuditCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "audit",
		Short: "Local command audit log (no secrets)",
		RunE:  helpOnly,
	}
	cmd.AddCommand(a.newAuditPathCmd(), a.newAuditTailCmd())
	return cmd
}

func (a *App) newAuditPathCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "path",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return a.ok(cmd, map[string]any{
				"audit_path": a.auditPath,
				"profile":    a.profile,
			})
		},
	}
	mark(cmd, risk.Read, "Print local audit.jsonl path")
	return cmd
}

func (a *App) newAuditTailCmd() *cobra.Command {
	var n int
	var profile string
	cmd := &cobra.Command{
		Use:  "tail",
		Long: "Show the last N audit entries (argv already redacted). Does not print secrets.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if a.auditPath == "" {
				return a.fail(cmd, risk.Read, errAuditPathUnset())
			}
			store := &audit.Store{Path: a.auditPath}
			limit := n
			if limit <= 0 {
				limit = 20
			}
			entries, err := store.Query(audit.Filter{Limit: limit, Profile: profile})
			if err != nil {
				return a.fail(cmd, risk.Read, err)
			}
			return a.ok(cmd, map[string]any{
				"audit_path": a.auditPath,
				"count":      len(entries),
				"limit":      limit,
				"entries":    entries,
			})
		},
	}
	cmd.Flags().IntVarP(&n, "n", "n", 20, "number of trailing entries")
	cmd.Flags().StringVar(&profile, "profile-filter", "", "only entries for this profile name")
	mark(cmd, risk.Read, "Tail local audit.jsonl")
	return cmd
}

type auditPathErr struct{}

func (auditPathErr) Error() string { return "audit path unset" }

func errAuditPathUnset() error { return auditPathErr{} }
