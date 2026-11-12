package cmd

import (
	"fmt"
	"net/url"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/client"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/output"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/risk"
)

func (a *App) newLogCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "log",
		Aliases: []string{"joblog"},
		Short:   "Job run logs: list / cat / kill / clear",
		RunE:    helpOnly,
	}
	cmd.AddCommand(
		a.newLogListCmd(),
		a.newLogCatCmd(),
		a.newLogKillCmd(),
		a.newLogClearCmd(),
	)
	return cmd
}

func (a *App) newLogListCmd() *cobra.Command {
	var start, length, jobGroup, jobId, logStatus int
	var filterTime string
	cmd := &cobra.Command{
		Use:  "list",
		Long: "POST /joblog/pageList. filterTime format: \"yyyy-MM-dd HH:mm:ss - yyyy-MM-dd HH:mm:ss\".",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireBase(cmd); err != nil {
				return err
			}
			form := url.Values{}
			form.Set("start", strconv.Itoa(start))
			form.Set("length", strconv.Itoa(length))
			form.Set("jobGroup", strconv.Itoa(jobGroup))
			form.Set("jobId", strconv.Itoa(jobId))
			form.Set("logStatus", strconv.Itoa(logStatus))
			form.Set("filterTime", filterTime)
			if a.dryRun {
				return a.write(cmd, output.Envelope{
					OK: true, DryRun: true, Risk: risk.Read,
					Would: map[string]any{"action": "log list", "path": "/joblog/pageList", "form": formToMap(form)},
				})
			}
			resp, err := a.doAuthed(cmd, client.Request{Method: "POST", Path: "/joblog/pageList", Form: form})
			if err != nil {
				return a.fail(cmd, risk.Read, err)
			}
			return a.finishAdmin(cmd, resp)
		},
	}
	cmd.Flags().IntVar(&start, "start", 0, "page offset")
	cmd.Flags().IntVar(&length, "length", 20, "page size")
	cmd.Flags().IntVar(&jobGroup, "job-group", 0, "executor group id (0 = all when permitted)")
	cmd.Flags().IntVar(&jobId, "job-id", 0, "job id (0 = all in group)")
	cmd.Flags().IntVar(&logStatus, "log-status", -1, "-1 all, 1 success, 2 fail, 3 running")
	cmd.Flags().StringVar(&filterTime, "filter-time", "", "trigger time range")
	mark(cmd, risk.Read, "List job run logs")
	return cmd
}

func (a *App) newLogCatCmd() *cobra.Command {
	var logId int64
	var fromLine int
	cmd := &cobra.Command{
		Use:  "cat",
		Long: "POST /joblog/logDetailCat (form: logId, fromLineNum).",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireBase(cmd); err != nil {
				return err
			}
			if logId <= 0 {
				return a.fail(cmd, risk.Read, fmt.Errorf("--log-id is required"))
			}
			form := url.Values{}
			form.Set("logId", strconv.FormatInt(logId, 10))
			form.Set("fromLineNum", strconv.Itoa(fromLine))
			if a.dryRun {
				return a.write(cmd, output.Envelope{
					OK: true, DryRun: true, Risk: risk.Read,
					Would: map[string]any{"action": "log cat", "path": "/joblog/logDetailCat", "form": formToMap(form)},
				})
			}
			resp, err := a.doAuthed(cmd, client.Request{Method: "POST", Path: "/joblog/logDetailCat", Form: form})
			if err != nil {
				return a.fail(cmd, risk.Read, err)
			}
			return a.finishAdmin(cmd, resp)
		},
	}
	cmd.Flags().Int64Var(&logId, "log-id", 0, "log id (required)")
	cmd.Flags().IntVar(&fromLine, "from-line", 1, "fromLineNum")
	_ = cmd.MarkFlagRequired("log-id")
	mark(cmd, risk.Read, "Fetch executor log content")
	return cmd
}

func (a *App) newLogKillCmd() *cobra.Command {
	var id int
	cmd := &cobra.Command{
		Use:  "kill",
		Long: "POST /joblog/logKill (form: id). High-risk; requires --yes.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if id <= 0 {
				return a.fail(cmd, risk.High, fmt.Errorf("--id is required"))
			}
			form := url.Values{}
			form.Set("id", strconv.Itoa(id))
			return a.runFormMut(cmd, "log kill", "/joblog/logKill", form, risk.High)
		},
	}
	cmd.Flags().IntVar(&id, "id", 0, "log id (required)")
	_ = cmd.MarkFlagRequired("id")
	mark(cmd, risk.High, "Kill a running job log")
	return cmd
}

func (a *App) newLogClearCmd() *cobra.Command {
	var jobGroup, jobId, typ int
	cmd := &cobra.Command{
		Use:  "clear",
		Long: "POST /joblog/clearLog (form: jobGroup, jobId, type). type 1..9 (see Admin UI). High-risk.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if typ < 1 || typ > 9 {
				return a.fail(cmd, risk.High, fmt.Errorf("--type must be 1..9"))
			}
			form := url.Values{}
			form.Set("jobGroup", strconv.Itoa(jobGroup))
			form.Set("jobId", strconv.Itoa(jobId))
			form.Set("type", strconv.Itoa(typ))
			return a.runFormMut(cmd, "log clear", "/joblog/clearLog", form, risk.High)
		},
	}
	cmd.Flags().IntVar(&jobGroup, "job-group", 0, "executor group id")
	cmd.Flags().IntVar(&jobId, "job-id", 0, "job id (0 = all in group)")
	cmd.Flags().IntVar(&typ, "type", 0, "clear type 1..9 (required)")
	_ = cmd.MarkFlagRequired("type")
	mark(cmd, risk.High, "Clear historical job logs")
	return cmd
}
