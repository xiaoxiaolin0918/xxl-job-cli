package cmd

import (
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

func (a *App) newJobCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "job",
		Short: "Admin job CRUD / trigger / start / stop",
		RunE:  helpOnly,
	}
	cmd.AddCommand(
		a.newJobListCmd(),
		a.newJobAddCmd(),
		a.newJobUpdateCmd(),
		a.newJobRemoveCmd(),
		a.newJobTriggerCmd(),
		a.newJobStartCmd(),
		a.newJobStopCmd(),
		a.newJobNextTriggerCmd(),
	)
	return cmd
}

func (a *App) newJobListCmd() *cobra.Command {
	var start, length, jobGroup, triggerStatus int
	var jobDesc, handler, author string
	cmd := &cobra.Command{
		Use:  "list",
		Long: "POST /jobinfo/pageList (form). triggerStatus: -1 all, 0 stopped, 1 running.",
		Example: `  xxljob job list
  xxljob job list --job-group 1 --trigger-status 1 --length 50`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireBase(cmd); err != nil {
				return err
			}
			form := url.Values{}
			form.Set("start", strconv.Itoa(start))
			form.Set("length", strconv.Itoa(length))
			form.Set("jobGroup", strconv.Itoa(jobGroup))
			form.Set("triggerStatus", strconv.Itoa(triggerStatus))
			form.Set("jobDesc", jobDesc)
			form.Set("executorHandler", handler)
			form.Set("author", author)
			req := client.Request{Method: "POST", Path: "/jobinfo/pageList", Form: form}
			if a.dryRun {
				return a.write(cmd, output.Envelope{
					OK: true, DryRun: true, Risk: risk.Read, Method: "POST",
					URL: a.settings.BaseURL + "/jobinfo/pageList",
					Would: map[string]any{"action": "job list", "form": formToMap(form)},
				})
			}
			resp, err := a.doAuthed(cmd, req)
			if err != nil {
				return a.fail(cmd, risk.Read, err)
			}
			return a.finishAdmin(cmd, resp)
		},
	}
	cmd.Flags().IntVar(&start, "start", 0, "page offset")
	cmd.Flags().IntVar(&length, "length", 20, "page size")
	cmd.Flags().IntVar(&jobGroup, "job-group", 0, "executor group id (0 = all / default filter)")
	cmd.Flags().IntVar(&triggerStatus, "trigger-status", -1, "-1 all, 0 stopped, 1 running")
	cmd.Flags().StringVar(&jobDesc, "job-desc", "", "filter by job description")
	cmd.Flags().StringVar(&handler, "handler", "", "filter by executorHandler")
	cmd.Flags().StringVar(&author, "author", "", "filter by author")
	mark(cmd, risk.Read, "List jobs via /jobinfo/pageList")
	return cmd
}

func (a *App) newJobAddCmd() *cobra.Command {
	f := newJobInfoFlags()
	cmd := &cobra.Command{
		Use:  "add",
		Long: "POST /jobinfo/add (form fields matching XxlJobInfo).",
		RunE: func(cmd *cobra.Command, _ []string) error {
			form, err := f.toForm(false)
			if err != nil {
				return a.fail(cmd, risk.Write, err)
			}
			return a.runJobForm(cmd, "job add", "/jobinfo/add", form, risk.Write)
		},
	}
	f.bind(cmd)
	mark(cmd, risk.Write, "Create a job via /jobinfo/add")
	return cmd
}

func (a *App) newJobUpdateCmd() *cobra.Command {
	f := newJobInfoFlags()
	cmd := &cobra.Command{
		Use:  "update",
		Long: "POST /jobinfo/update (form fields matching XxlJobInfo; --id required).",
		RunE: func(cmd *cobra.Command, _ []string) error {
			form, err := f.toForm(true)
			if err != nil {
				return a.fail(cmd, risk.Write, err)
			}
			return a.runJobForm(cmd, "job update", "/jobinfo/update", form, risk.Write)
		},
	}
	f.bind(cmd)
	_ = cmd.MarkFlagRequired("id")
	mark(cmd, risk.Write, "Update a job via /jobinfo/update")
	return cmd
}

func (a *App) newJobRemoveCmd() *cobra.Command {
	var id int
	cmd := &cobra.Command{
		Use:  "remove",
		Long: "POST /jobinfo/remove (form: id). High-risk; requires --yes.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return a.runJobMutate(cmd, "job remove", "/jobinfo/remove", id, nil)
		},
	}
	cmd.Flags().IntVar(&id, "id", 0, "job id (required)")
	_ = cmd.MarkFlagRequired("id")
	mark(cmd, risk.High, "Remove a job")
	return cmd
}

func (a *App) newJobTriggerCmd() *cobra.Command {
	var id int
	var executorParam, addressList string
	cmd := &cobra.Command{
		Use:  "trigger",
		Long: "POST /jobinfo/trigger (form: id, executorParam, addressList).",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return a.runJobMutate(cmd, "job trigger", "/jobinfo/trigger", id, map[string]string{
				"executorParam": executorParam,
				"addressList":   addressList,
			})
		},
	}
	cmd.Flags().IntVar(&id, "id", 0, "job id (required)")
	cmd.Flags().StringVar(&executorParam, "executor-param", "", "override executorParam for this run")
	cmd.Flags().StringVar(&addressList, "address-list", "", "optional addressList")
	_ = cmd.MarkFlagRequired("id")
	mark(cmd, risk.High, "Trigger a job once")
	return cmd
}

func (a *App) newJobStartCmd() *cobra.Command {
	var id int
	cmd := &cobra.Command{
		Use:  "start",
		Long: "POST /jobinfo/start (form: id).",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return a.runJobMutate(cmd, "job start", "/jobinfo/start", id, nil)
		},
	}
	cmd.Flags().IntVar(&id, "id", 0, "job id (required)")
	_ = cmd.MarkFlagRequired("id")
	mark(cmd, risk.High, "Start a job schedule")
	return cmd
}

func (a *App) newJobStopCmd() *cobra.Command {
	var id int
	cmd := &cobra.Command{
		Use:  "stop",
		Long: "POST /jobinfo/stop (form: id).",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return a.runJobMutate(cmd, "job stop", "/jobinfo/stop", id, nil)
		},
	}
	cmd.Flags().IntVar(&id, "id", 0, "job id (required)")
	_ = cmd.MarkFlagRequired("id")
	mark(cmd, risk.High, "Stop a job schedule")
	return cmd
}

func (a *App) newJobNextTriggerCmd() *cobra.Command {
	var scheduleType, scheduleConf string
	cmd := &cobra.Command{
		Use:  "next-trigger-time",
		Long: "POST /jobinfo/nextTriggerTime (form: scheduleType, scheduleConf).",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.requireBase(cmd); err != nil {
				return err
			}
			form := url.Values{}
			form.Set("scheduleType", scheduleType)
			form.Set("scheduleConf", scheduleConf)
			would := map[string]any{"action": "job next-trigger-time", "form": formToMap(form)}
			if a.dryRun {
				return a.write(cmd, output.Envelope{OK: true, DryRun: true, Risk: risk.Read, Would: would})
			}
			resp, err := a.doAuthed(cmd, client.Request{Method: "POST", Path: "/jobinfo/nextTriggerTime", Form: form})
			if err != nil {
				return a.fail(cmd, risk.Read, err)
			}
			return a.finishAdmin(cmd, resp)
		},
	}
	cmd.Flags().StringVar(&scheduleType, "schedule-type", "CRON", "CRON | FIX_RATE | FIX_DELAY | NONE")
	cmd.Flags().StringVar(&scheduleConf, "schedule-conf", "", "cron or interval (required)")
	_ = cmd.MarkFlagRequired("schedule-conf")
	mark(cmd, risk.Read, "Preview next trigger times")
	return cmd
}

func (a *App) runJobMutate(cmd *cobra.Command, action, path string, id int, extra map[string]string) error {
	if err := a.requireBase(cmd); err != nil {
		return err
	}
	if id <= 0 {
		return a.fail(cmd, risk.High, fmt.Errorf("--id is required"))
	}
	form := url.Values{}
	form.Set("id", strconv.Itoa(id))
	for k, v := range extra {
		form.Set(k, v)
	}
	would := map[string]any{
		"action": action,
		"method": "POST",
		"path":   path,
		"form":   formToMap(form),
		"url":    a.settings.BaseURL + path,
	}
	stop, err := a.gateHigh(cmd, action, would)
	if stop || err != nil {
		return err
	}
	resp, err := a.doAuthed(cmd, client.Request{Method: "POST", Path: path, Form: form})
	if err != nil {
		return a.fail(cmd, risk.High, err)
	}
	return a.finishAdmin(cmd, resp)
}

func (a *App) runJobForm(cmd *cobra.Command, action, path string, form url.Values, level string) error {
	if err := a.requireBase(cmd); err != nil {
		return err
	}
	would := map[string]any{
		"action": action,
		"method": "POST",
		"path":   path,
		"form":   formToMap(form),
		"url":    a.settings.BaseURL + path,
	}
	if level == risk.High {
		stop, err := a.gateHigh(cmd, action, would)
		if stop || err != nil {
			return err
		}
	} else {
		stop, err := a.gateWrite(cmd, action, would)
		if stop || err != nil {
			return err
		}
	}
	resp, err := a.doAuthed(cmd, client.Request{Method: "POST", Path: path, Form: form})
	if err != nil {
		return a.fail(cmd, level, err)
	}
	return a.finishAdmin(cmd, resp)
}

func (a *App) finishAdmin(cmd *cobra.Command, resp client.Response) error {
	if looksLikeLoginHTML(resp.Body) || resp.Status == 401 || resp.Status == 302 {
		env := output.Envelope{
			OK: false,
			Error: output.ErrorBody{
				Type:    "api",
				Message: "unauthenticated or redirected to login",
				Hint:    "run: xxljob auth login --web  (or auth login --username USER)",
			},
			URL: client.RedactURL(resp.FinalURL),
			Result: output.MustResult(map[string]any{
				"http_status": resp.Status,
				"login_page":  true,
			}),
		}
		if err := a.write(cmd, env); err != nil {
			return err
		}
		return &PrintedError{Msg: "unauthenticated"}
	}
	if code, msg, ok := parseReturnT(resp.Body); ok && code != 200 {
		env := output.Envelope{
			OK: false,
			Error: output.ErrorBody{
				Type:    "api",
				Message: fmt.Sprintf("admin code %d: %s", code, msg),
			},
			URL:    client.RedactURL(resp.FinalURL),
			Result: output.RawResult(resp.Body),
		}
		if err := a.write(cmd, env); err != nil {
			return err
		}
		return &PrintedError{Msg: output.ErrorMessage(env.Error)}
	}
	if resp.Status >= 400 {
		return a.fail(cmd, "", fmt.Errorf("HTTP %d from %s", resp.Status, client.RedactURL(resp.FinalURL)))
	}
	env := output.Envelope{
		OK:     true,
		URL:    client.RedactURL(resp.FinalURL),
		Result: output.RawResult(resp.Body),
	}
	if env.Result == nil {
		env.Result = output.MustResult(map[string]any{"http_status": resp.Status})
	}
	return a.write(cmd, env)
}

type jobInfoFlags struct {
	id                      int
	jobGroup                int
	jobDesc                 string
	author                  string
	alarmEmail              string
	scheduleType            string
	scheduleConf            string
	misfireStrategy         string
	executorRouteStrategy   string
	executorHandler         string
	executorParam           string
	executorBlockStrategy   string
	executorTimeout         int
	executorFailRetryCount  int
	glueType                string
	glueSource              string
	glueSourceFile          string
	glueRemark              string
	childJobId              string
}

func newJobInfoFlags() *jobInfoFlags { return &jobInfoFlags{} }

func (f *jobInfoFlags) bind(cmd *cobra.Command) {
	cmd.Flags().IntVar(&f.id, "id", 0, "job id (required for update)")
	cmd.Flags().IntVar(&f.jobGroup, "job-group", 0, "executor group id")
	cmd.Flags().StringVar(&f.jobDesc, "job-desc", "", "job description")
	cmd.Flags().StringVar(&f.author, "author", "", "author / owner")
	cmd.Flags().StringVar(&f.alarmEmail, "alarm-email", "", "alarm email(s)")
	cmd.Flags().StringVar(&f.scheduleType, "schedule-type", "CRON", "CRON | FIX_RATE | FIX_DELAY | NONE")
	cmd.Flags().StringVar(&f.scheduleConf, "schedule-conf", "", "cron expression or interval seconds")
	cmd.Flags().StringVar(&f.misfireStrategy, "misfire-strategy", "DO_NOTHING", "DO_NOTHING | FIRE_ONCE_NOW")
	cmd.Flags().StringVar(&f.executorRouteStrategy, "route-strategy", "FIRST", "FIRST|LAST|ROUND|RANDOM|CONSISTENT_HASH|LEAST_FREQUENTLY_USED|LEAST_RECENTLY_USED|FAILOVER|BUSYOVER|SHARDING_BROADCAST")
	cmd.Flags().StringVar(&f.executorHandler, "handler", "", "executorHandler (BEAN)")
	cmd.Flags().StringVar(&f.executorParam, "executor-param", "", "executorParam")
	cmd.Flags().StringVar(&f.executorBlockStrategy, "block-strategy", "SERIAL_EXECUTION", "SERIAL_EXECUTION|DISCARD_LATER|COVER_EARLY")
	cmd.Flags().IntVar(&f.executorTimeout, "timeout", 0, "executorTimeout seconds")
	cmd.Flags().IntVar(&f.executorFailRetryCount, "fail-retry", 0, "executorFailRetryCount")
	cmd.Flags().StringVar(&f.glueType, "glue-type", "BEAN", "BEAN|GLUE_GROOVY|GLUE_SHELL|GLUE_PYTHON|GLUE_PHP|GLUE_NODEJS|GLUE_POWERSHELL")
	cmd.Flags().StringVar(&f.glueSource, "glue-source", "", "GLUE source (inline)")
	cmd.Flags().StringVar(&f.glueSourceFile, "glue-source-file", "", "read GLUE source from file")
	cmd.Flags().StringVar(&f.glueRemark, "glue-remark", "GLUE code init", "GLUE remark")
	cmd.Flags().StringVar(&f.childJobId, "child-job-id", "", "child job ids, comma-separated")
}

func (f *jobInfoFlags) toForm(requireID bool) (url.Values, error) {
	if requireID && f.id <= 0 {
		return nil, fmt.Errorf("--id is required")
	}
	if f.jobGroup <= 0 {
		return nil, fmt.Errorf("--job-group is required")
	}
	if strings.TrimSpace(f.jobDesc) == "" {
		return nil, fmt.Errorf("--job-desc is required")
	}
	if strings.TrimSpace(f.author) == "" {
		return nil, fmt.Errorf("--author is required")
	}
	src := f.glueSource
	if f.glueSourceFile != "" {
		b, err := os.ReadFile(f.glueSourceFile)
		if err != nil {
			return nil, fmt.Errorf("read --glue-source-file: %w", err)
		}
		src = string(b)
	}
	form := url.Values{}
	if f.id > 0 {
		form.Set("id", strconv.Itoa(f.id))
	}
	form.Set("jobGroup", strconv.Itoa(f.jobGroup))
	form.Set("jobDesc", f.jobDesc)
	form.Set("author", f.author)
	form.Set("alarmEmail", f.alarmEmail)
	form.Set("scheduleType", f.scheduleType)
	form.Set("scheduleConf", f.scheduleConf)
	form.Set("misfireStrategy", f.misfireStrategy)
	form.Set("executorRouteStrategy", f.executorRouteStrategy)
	form.Set("executorHandler", f.executorHandler)
	form.Set("executorParam", f.executorParam)
	form.Set("executorBlockStrategy", f.executorBlockStrategy)
	form.Set("executorTimeout", strconv.Itoa(f.executorTimeout))
	form.Set("executorFailRetryCount", strconv.Itoa(f.executorFailRetryCount))
	form.Set("glueType", f.glueType)
	form.Set("glueSource", src)
	form.Set("glueRemark", f.glueRemark)
	form.Set("childJobId", f.childJobId)
	return form, nil
}

func mapForm(m map[string]string) url.Values {
	f := url.Values{}
	for k, v := range m {
		f.Set(k, v)
	}
	return f
}

func formToMap(v url.Values) map[string]string {
	out := map[string]string{}
	for k := range v {
		out[k] = v.Get(k)
	}
	return out
}

func envelopeDryWrite(action string, would map[string]any) output.Envelope {
	if would == nil {
		would = map[string]any{}
	}
	would["action"] = action
	return output.Envelope{OK: true, DryRun: true, Risk: risk.Write, Would: would}
}
