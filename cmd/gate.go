package cmd

import (
	"github.com/spf13/cobra"

	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/output"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/risk"
)

// gateWrite handles write-level dry-run (no --yes required). Returns (stop, err).
func (a *App) gateWrite(cmd *cobra.Command, action string, would map[string]any) (bool, error) {
	if !a.dryRun {
		return false, nil
	}
	if would == nil {
		would = map[string]any{}
	}
	if _, ok := would["action"]; !ok {
		would["action"] = action
	}
	env := output.Envelope{
		OK:     true,
		DryRun: true,
		Risk:   risk.Write,
		Would:  would,
	}
	if werr := a.write(cmd, env); werr != nil {
		return true, werr
	}
	return true, nil
}
