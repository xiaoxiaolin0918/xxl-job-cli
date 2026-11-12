package cmd

import (
	"net/url"

	"github.com/spf13/cobra"

	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/client"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/output"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/risk"
)

func (a *App) newChartCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "chart",
		Aliases: []string{"dashboard", "report"},
		Short:   "Dashboard chartInfo (read-only)",
		RunE:    helpOnly,
	}
	cmd.AddCommand(a.newChartInfoCmd())
	return cmd
}

func (a *App) newChartInfoCmd() *cobra.Command {
	var startDate, endDate string
	cmd := &cobra.Command{
		Use:  "info",
		Long: "POST /chartInfo (form: startDate, endDate as yyyy-MM-dd HH:mm:ss).",
		Example: `  xxljob chart info --start-date "2026-11-01 00:00:00" --end-date "2026-11-05 23:59:59"`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireBase(cmd); err != nil {
				return err
			}
			form := url.Values{}
			form.Set("startDate", startDate)
			form.Set("endDate", endDate)
			if a.dryRun {
				return a.write(cmd, output.Envelope{
					OK: true, DryRun: true, Risk: risk.Read,
					Would: map[string]any{"action": "chart info", "path": "/chartInfo", "form": formToMap(form)},
				})
			}
			resp, err := a.doAuthed(cmd, client.Request{Method: "POST", Path: "/chartInfo", Form: form})
			if err != nil {
				return a.fail(cmd, risk.Read, err)
			}
			return a.finishAdmin(cmd, resp)
		},
	}
	cmd.Flags().StringVar(&startDate, "start-date", "", "startDate (yyyy-MM-dd HH:mm:ss)")
	cmd.Flags().StringVar(&endDate, "end-date", "", "endDate (yyyy-MM-dd HH:mm:ss)")
	_ = cmd.MarkFlagRequired("start-date")
	_ = cmd.MarkFlagRequired("end-date")
	mark(cmd, risk.Read, "Fetch trigger chart statistics")
	return cmd
}
