package cmd

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/client"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/output"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/risk"
)

func (a *App) newGlueCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "glue",
		Aliases: []string{"jobcode"},
		Short:   "GLUE source get / save (via pageList + /jobcode/save)",
		RunE:    helpOnly,
	}
	cmd.AddCommand(a.newGlueGetCmd(), a.newGlueSaveCmd())
	return cmd
}

func (a *App) newGlueGetCmd() *cobra.Command {
	var id int
	cmd := &cobra.Command{
		Use:  "get",
		Long: "Read glueSource/glueType/glueRemark for a job by scanning /jobinfo/pageList (Admin has no JSON loadById for GLUE).",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireBase(cmd); err != nil {
				return err
			}
			if id <= 0 {
				return a.fail(cmd, risk.Read, fmt.Errorf("--id is required"))
			}
			if a.dryRun {
				return a.write(cmd, output.Envelope{
					OK: true, DryRun: true, Risk: risk.Read,
					Would: map[string]any{"action": "glue get", "id": id, "via": "/jobinfo/pageList"},
				})
			}
			job, err := a.findJobByID(cmd, id)
			if err != nil {
				return a.fail(cmd, risk.Read, err)
			}
			return a.ok(cmd, map[string]any{
				"id":          id,
				"glueType":    job["glueType"],
				"glueRemark":  job["glueRemark"],
				"glueSource":  job["glueSource"],
				"jobDesc":     job["jobDesc"],
				"jobGroup":    job["jobGroup"],
				"glueUpdatetime": job["glueUpdatetime"],
			})
		},
	}
	cmd.Flags().IntVar(&id, "id", 0, "job id (required)")
	_ = cmd.MarkFlagRequired("id")
	mark(cmd, risk.Read, "Get GLUE source for a job")
	return cmd
}

func (a *App) newGlueSaveCmd() *cobra.Command {
	var id int
	var source, sourceFile, remark string
	cmd := &cobra.Command{
		Use:  "save",
		Long: "POST /jobcode/save (form: id, glueSource, glueRemark).",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if id <= 0 {
				return a.fail(cmd, risk.Write, fmt.Errorf("--id is required"))
			}
			src := source
			if sourceFile != "" {
				b, err := os.ReadFile(sourceFile)
				if err != nil {
					return a.fail(cmd, risk.Write, fmt.Errorf("read --source-file: %w", err))
				}
				src = string(b)
			}
			if strings.TrimSpace(remark) == "" {
				return a.fail(cmd, risk.Write, fmt.Errorf("--remark is required (4-100 chars on Admin)"))
			}
			form := url.Values{}
			form.Set("id", strconv.Itoa(id))
			form.Set("glueSource", src)
			form.Set("glueRemark", remark)
			return a.runFormMut(cmd, "glue save", "/jobcode/save", form, risk.Write)
		},
	}
	cmd.Flags().IntVar(&id, "id", 0, "job id (required)")
	cmd.Flags().StringVar(&source, "source", "", "GLUE source inline")
	cmd.Flags().StringVar(&sourceFile, "source-file", "", "read GLUE source from file")
	cmd.Flags().StringVar(&remark, "remark", "", "glueRemark (required)")
	_ = cmd.MarkFlagRequired("id")
	_ = cmd.MarkFlagRequired("remark")
	mark(cmd, risk.Write, "Save GLUE source")
	return cmd
}

func (a *App) findJobByID(cmd *cobra.Command, id int) (map[string]any, error) {
	// Scan pages until found (Admin classic has no /jobinfo/loadById).
	for start := 0; start < 5000; start += 50 {
		form := url.Values{}
		form.Set("start", strconv.Itoa(start))
		form.Set("length", "50")
		form.Set("jobGroup", "0")
		form.Set("triggerStatus", "-1")
		form.Set("jobDesc", "")
		form.Set("executorHandler", "")
		form.Set("author", "")
		resp, err := a.doAuthed(cmd, client.Request{Method: "POST", Path: "/jobinfo/pageList", Form: form})
		if err != nil {
			return nil, err
		}
		var page struct {
			Data []map[string]any `json:"data"`
		}
		if err := json.Unmarshal(resp.Body, &page); err != nil {
			return nil, fmt.Errorf("parse pageList: %w", err)
		}
		if len(page.Data) == 0 {
			break
		}
		for _, row := range page.Data {
			if jobIDEquals(row["id"], id) {
				return row, nil
			}
		}
		if len(page.Data) < 50 {
			break
		}
	}
	return nil, fmt.Errorf("job id %d not found in pageList", id)
}

func jobIDEquals(v any, id int) bool {
	switch t := v.(type) {
	case float64:
		return int(t) == id
	case json.Number:
		n, _ := t.Int64()
		return int(n) == id
	case string:
		n, err := strconv.Atoi(t)
		return err == nil && n == id
	case int:
		return t == id
	case int64:
		return int(t) == id
	default:
		return fmt.Sprint(v) == strconv.Itoa(id)
	}
}
