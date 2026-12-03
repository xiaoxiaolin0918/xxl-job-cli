package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/audit"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/client"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/config"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/credstore"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/output"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/risk"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/version"
)

type App struct {
	flagBaseURL     string
	flagFormat      string
	flagDryRun      bool
	flagYes         bool
	flagConfig      string
	flagProfile     string
	flagSessionPath string

	settings          config.Settings
	format            string
	dryRun            bool
	yes               bool
	client            *client.Client
	configPath        string
	sessionPath       string
	sessionRequested  string
	sessionRedirected bool
	configDir         string
	profile           string
	auditPath         string
	auditStore        *audit.Store
	cfg               config.File
	secrets           []string
	lastCmd           *cobra.Command

	flagAutoLogin bool
	autoLogin     bool
}

func Main() int {
	a := &App{}
	root := a.newRoot()
	err := root.Execute()
	code := 0
	errMsg := ""
	ok := true
	if err != nil {
		ok = false
		var pe *PrintedError
		if errors.As(err, &pe) {
			code = pe.ExitCode()
			errMsg = pe.Error()
		} else {
			fmt.Fprintln(os.Stderr, "Error:", err)
			code = 1
			errMsg = err.Error()
		}
	}
	if a.lastCmd != nil && !shouldSkipAudit(a.lastCmd) {
		a.recordOutcome(a.lastCmd.CommandPath(), cmdRisk(a.lastCmd), osArgv(), code, ok, errMsg)
	}
	return code
}

// NewRoot builds the CLI tree (used by tests).
func NewRoot() *cobra.Command {
	return (&App{}).newRoot()
}

func (a *App) newRoot() *cobra.Command {
	root := &cobra.Command{
		Use:   "xxljob",
		Short: "XXL-JOB Admin ops CLI (jobs, executors, logs, glue, registry, skills, update)",
		Long: `xxljob talks to an XXL-JOB Admin over the classic form OpenAPI.

Auth: POST /login -> cookie XXL_JOB_LOGIN_IDENTITY (stored under the OS config dir, or --session-path / XXLJOB_SESSION_PATH).
Optional header XXL-JOB-ACCESS-TOKEN from env XXLJOB_ACCESS_TOKEN (never committed).

Config precedence: flags > env (.env) > profile config.json.
Named profiles: --profile / XXLJOB_PROFILE / config profile use
  (default profile keeps legacy flat %APPDATA%\xxljob\config.json + session.json).

Risk:
  read             runs immediately
  write            --dry-run previews
  high-risk-write  requires --yes; missing --yes -> exit 10 confirmation_required

Quick start:
  xxljob config set --base-url http://host:8788/xxl-job-admin
  xxljob auth login --web
  xxljob doctor
  xxljob job list
  xxljob job trigger --id 1 --dry-run`,
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       version.Version,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			a.lastCmd = cmd
			return a.resolve(cmd, args)
		},
	}
	root.SetVersionTemplate("{\"ok\":true,\"result\":{\"name\":\"xxljob\",\"version\":\"{{.Version}}\"}}\n")
	root.CompletionOptions.DisableDefaultCmd = true

	p := root.PersistentFlags()
	p.StringVar(&a.flagBaseURL, "base-url", "", "Admin base URL including context path (env XXLJOB_BASE_URL)")
	p.StringVar(&a.flagFormat, "format", "json", "output format: json or pretty")
	p.BoolVar(&a.flagDryRun, "dry-run", false, "print the would-be action and do not call Admin")
	p.BoolVarP(&a.flagYes, "yes", "y", false, "confirm a high-risk write")
	p.StringVar(&a.flagConfig, "config", "", "override config.json path")
	p.StringVar(&a.flagSessionPath, "session-path", "", "override session.json path (env XXLJOB_SESSION_PATH)")
	p.StringVar(&a.flagProfile, "profile", "", "named profile (env XXLJOB_PROFILE; default from profiles.json)")
	p.BoolVar(&a.flagAutoLogin, "auto-login", false, "on login-page/401, silent login once from XXLJOB_* env or encrypted login.cred (--remember) and replay (env XXLJOB_AUTO_LOGIN=1; also on when login.cred auto_login; default off)")
	p.BoolVar(&a.flagAutoLogin, "auto-renew", false, "alias of --auto-login")

	root.AddCommand(
		a.newDoctorCmd(),
		a.newAuthCmd(),
		a.newConfigCmd(),
		a.newJobCmd(),
		a.newExecutorCmd(),
		a.newLogCmd(),
		a.newChartCmd(),
		a.newGlueCmd(),
		a.newRegistryCmd(),
		a.newAuditCmd(),
		a.newUpdateCmd(),
		a.newSkillsCmd(),
		a.newVersionCmd(),
	)
	silence(root)
	return root
}

func silence(cmd *cobra.Command) {
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true
	for _, c := range cmd.Commands() {
		silence(c)
	}
}

func helpOnly(cmd *cobra.Command, _ []string) error {
	return cmd.Help()
}

func mark(cmd *cobra.Command, level, short string) {
	cmd.Short = short + " (Risk: " + level + ")"
	if cmd.Annotations == nil {
		cmd.Annotations = map[string]string{}
	}
	cmd.Annotations["risk"] = level
	note := "Risk: " + level + "."
	switch level {
	case risk.High:
		note += "\nExecution requires --yes. --dry-run prints the action and does not send it, even when --yes is set."
	case risk.Write:
		note += "\n--dry-run prints the action and does not send it."
	}
	if strings.TrimSpace(cmd.Long) == "" {
		cmd.Long = note
	} else {
		cmd.Long = strings.TrimRight(cmd.Long, "\n") + "\n\n" + note
	}
}

func (a *App) resolve(cmd *cobra.Command, _ []string) error {
	a.dryRun = a.flagDryRun
	a.yes = a.flagYes
	_ = config.LoadDotEnv(config.FindDotEnv())

	configDir, err := config.Dir()
	if err != nil {
		return a.fail(cmd, "", err)
	}
	a.configDir = configDir

	flagProfile := ""
	if changed(cmd, "profile") {
		flagProfile = a.flagProfile
	}
	profile, err := config.ResolveProfileName(flagProfile, os.Getenv("XXLJOB_PROFILE"), configDir)
	if err != nil {
		return a.fail(cmd, "", err)
	}
	a.profile = profile

	cfgPath, sessPath, err := config.PathsForProfile(configDir, profile)
	if err != nil {
		return a.fail(cmd, "", err)
	}
	if strings.TrimSpace(a.flagConfig) != "" {
		cfgPath = a.flagConfig
		sessPath = filepath.Join(filepath.Dir(cfgPath), "session.json")
	}
	a.configPath = cfgPath
	sessInfo := config.ApplySessionWriteUpFallback(config.ResolveSessionPath(a.flagSessionPath, os.Getenv("XXLJOB_SESSION_PATH"), sessPath))
	a.sessionRequested = sessInfo.RequestedPath
	a.sessionPath = sessInfo.Path
	a.sessionRedirected = sessInfo.Redirected
	a.auditPath = audit.PathUnder(configDir)

	file, err := config.Load(a.configPath)
	if err != nil {
		return a.fail(cmd, "", err)
	}
	a.cfg = file

	s := config.FromEnv()
	s = config.MergeFile(s, file)
	if changed(cmd, "base-url") && strings.TrimSpace(a.flagBaseURL) != "" {
		s.BaseURL = strings.TrimRight(strings.TrimSpace(a.flagBaseURL), "/")
	}
	format := a.flagFormat
	if format == "" {
		format = "json"
	}
	if file.Format != "" && !changed(cmd, "format") && a.flagFormat == "json" {
		// keep flag default; env/file format only when explicitly stored and flag unchanged at default
	}
	if format != "json" && format != "pretty" {
		return a.fail(cmd, "", fmt.Errorf("--format must be json or pretty"))
	}
	a.format = format
	a.settings = s

	sess, _, _ := config.LoadSession(a.sessionPath)
	if s.Password != "" {
		a.track(s.Password)
	}
	if s.AccessToken != "" {
		a.track(s.AccessToken)
	}
	if sess.CookieValue != "" {
		a.track(sess.CookieValue)
	}
	a.client = client.New(s.BaseURL, s.AccessToken, sess)

	a.autoLogin = a.flagAutoLogin || envTruthy("XXLJOB_AUTO_LOGIN")
	if !a.autoLogin {
		if _, prefer, ok := credstore.PeekUsernameAutoLogin(a.credDir()); ok && prefer {
			a.autoLogin = true
		}
	}
	return nil
}

func changed(cmd *cobra.Command, name string) bool {
	if cmd.Flags().Changed(name) {
		return true
	}
	if cmd.Root() != nil && cmd.Root().PersistentFlags().Changed(name) {
		return true
	}
	return false
}

func (a *App) track(secret string) {
	if secret != "" {
		a.secrets = append(a.secrets, secret)
	}
}

func (a *App) write(cmd *cobra.Command, env output.Envelope) error {
	w := cmd.OutOrStdout()
	if !env.OK {
		w = cmd.ErrOrStderr()
	}
	return output.Write(w, a.format, env, a.secrets)
}

func (a *App) ok(cmd *cobra.Command, v any) error {
	return a.write(cmd, output.Envelope{OK: true, Result: output.MustResult(v)})
}

func (a *App) fail(cmd *cobra.Command, level string, err error) error {
	body := output.ErrorBody{Type: "cli", Message: err.Error()}
	if level != "" {
		body.Risk = level
	}
	env := output.Envelope{OK: false, Error: body, Risk: level}
	var pe *config.PersistError
	if errors.As(err, &pe) {
		path := pe.Path
		if path == "" {
			path = a.sessionPath
		}
		hint := config.SessionPersistHintFor(path)
		body.Subtype = "session_persist"
		body.Hint = hint
		body.Message = pe.Error()
		env.Error = body
		env.Hint = hint
		env.Result = output.MustResult(map[string]any{
			"session_path": path,
			"admin_login":  true,
		})
	}
	if werr := a.write(cmd, env); werr != nil {
		return werr
	}
	return &PrintedError{Msg: body.Message}
}

func (a *App) failConfirmation(cmd *cobra.Command, g risk.GateResult) error {
	body := output.ErrorBody{
		Type:    "confirmation",
		Subtype: "confirmation_required",
		Message: g.Error(),
		Hint:    g.Hint,
		Risk:    g.Risk,
		Action:  g.Action,
	}
	env := output.Envelope{OK: false, Error: body, Risk: g.Risk, Hint: g.Hint}
	if werr := a.write(cmd, env); werr != nil {
		return werr
	}
	return &PrintedError{Msg: body.Message, Code: risk.ExitConfirmationRequired}
}

func (a *App) requireBase(cmd *cobra.Command) error {
	if strings.TrimSpace(a.settings.BaseURL) == "" {
		return a.fail(cmd, "", errors.New("base-url not set; use --base-url, XXLJOB_BASE_URL, or: xxljob config set --base-url URL"))
	}
	return nil
}

func (a *App) gateHigh(cmd *cobra.Command, action string, would map[string]any) (bool, error) {
	if a.dryRun {
		if would == nil {
			would = map[string]any{}
		}
		if _, ok := would["action"]; !ok {
			would["action"] = action
		}
		env := output.Envelope{
			OK:           true,
			DryRun:       true,
			Risk:         risk.High,
			Would:        would,
			WouldRequire: []string{"--yes"},
		}
		if werr := a.write(cmd, env); werr != nil {
			return true, werr
		}
		return true, nil
	}
	if err := risk.HighRisk().Check(a.yes, action); err != nil {
		if g, ok := err.(risk.GateResult); ok {
			return true, a.failConfirmation(cmd, g)
		}
		return true, a.fail(cmd, risk.High, err)
	}
	return false, nil
}

func (a *App) persistSession() error {
	if a.client == nil {
		return nil
	}
	if a.sessionRedirected {
		if err := config.EnsureFallbackDir(filepath.Dir(a.sessionPath)); err != nil {
			return &config.PersistError{Path: a.sessionPath, Err: err}
		}
	}
	return config.SaveSession(a.sessionPath, a.client.Session)
}

func (a *App) attachSessionPath(out map[string]any) map[string]any {
	if out == nil {
		out = map[string]any{}
	}
	out["session_path"] = a.sessionPath
	if a.sessionRedirected {
		out["session_path_requested"] = a.sessionRequested
		out["session_path_fallback"] = true
	}
	return out
}

func (a *App) sessionFallbackHint() string {
	if !a.sessionRedirected {
		return ""
	}
	return config.SessionFallbackUsedHint(a.sessionRequested, a.sessionPath, "en")
}

func (a *App) okLogin(cmd *cobra.Command, out map[string]any) error {
	out = a.attachSessionPath(out)
	hint := a.sessionFallbackHint()
	if hint == "" {
		return a.ok(cmd, out)
	}
	return a.write(cmd, output.Envelope{OK: true, Result: output.MustResult(out), Hint: hint})
}

func (a *App) saveConfigAfterLogin() string {
	if err := config.Save(a.configPath, a.cfg); err != nil {
		if config.WriteUpBlocked(a.configPath) {
			return config.ConfigWriteUpErrorHint(a.configPath, "en")
		}
		return err.Error()
	}
	return ""
}

func commandAction(cmd *cobra.Command) string {
	path := strings.TrimSpace(cmd.CommandPath())
	return strings.TrimSpace(strings.TrimPrefix(path, "xxljob"))
}
