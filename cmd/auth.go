package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/client"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/config"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/credstore"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/output"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/risk"
)

func (a *App) newAuthCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Admin login, logout, and local session status",
		RunE:  helpOnly,
	}
	cmd.AddCommand(a.newLoginCmd(), a.newLogoutCmd(), a.newAuthStatusCmd())
	return cmd
}

func (a *App) newLoginCmd() *cobra.Command {
	var username, password string
	var web, remember bool
	var webTimeout time.Duration
	cmd := &cobra.Command{
		Use: "login",
		Long: `POST /login with form userName/password.
Password from --password, XXLJOB_PASSWORD, or --web form is never printed.
On success stores XXL_JOB_LOGIN_IDENTITY under the OS config dir (not the repo), or --session-path / XXLJOB_SESSION_PATH.
--web opens a loopback (127.0.0.1) HTML form; credentials never leave this machine.
--web-timeout sets the browser wait (default 2m, max 10m).
If Admin login succeeds but the local session file cannot be written, the error is a session-persist failure (not "Login failed") and includes session_path plus an ACL / path hint. On Windows, if the resolved session path is No-Write-Up for this process (common for a Low-integrity sandbox writing a Medium-integrity workspace .tmp or the default %APPDATA%\xxljob), the CLI deterministically writes <writable-ancestor-or-CWD>/.xxljob/session.json instead, tells you the new path, and later commands resolve the same fallback. If no writable root is found, it keeps the integrity/ACL error and does not write to a random directory. A writable --session-path / XXLJOB_SESSION_PATH is left unchanged.
--remember (opt-in, default off) encrypts password locally (DPAPI on Windows / aes-local elsewhere) for later --auto-login; never writes plaintext to config.json.`,
		Example: `  xxljob auth login --username admin
  xxljob auth login --web
  xxljob auth login --web --web-timeout 10m
  xxljob --session-path %USERPROFILE%\xxljob-session\session.json auth login --web
  xxljob auth login --username admin --password "$XXLJOB_PASSWORD" --remember`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if web {
				deps := webLoginDeps{}
				if cmd.Flags().Changed("web-timeout") {
					if err := validateWebTimeout(webTimeout); err != nil {
						return a.fail(cmd, risk.Write, err)
					}
					deps.Timeout = webTimeout
				}
				return a.runWebLogin(cmd, deps)
			}
			if err := a.requireBase(cmd); err != nil {
				return err
			}
			user := strings.TrimSpace(username)
			if user == "" {
				user = a.settings.Username
			}
			if user == "" {
				return a.fail(cmd, risk.Write, errors.New("username required (--username or XXLJOB_USERNAME); or use --web"))
			}
			pass := password
			if pass == "" {
				pass = a.settings.Password
			}
			if pass == "" {
				return a.fail(cmd, risk.Write, errors.New("password required (--password or XXLJOB_PASSWORD); or use --web"))
			}
			a.track(pass)
			form := url.Values{}
			form.Set("userName", user)
			form.Set("password", pass)
			req := client.Request{Method: "POST", Path: "/login", Form: form}
			if a.dryRun {
				env := output.Envelope{
					OK:     true,
					DryRun: true,
					Risk:   risk.Write,
					Method: "POST",
					URL:    a.settings.BaseURL + "/login",
					Would: map[string]any{
						"action":   "auth login",
						"userName": user,
						"form":     []string{"userName", "password"},
						"profile":  a.profile,
						"remember": remember,
					},
				}
				return a.write(cmd, env)
			}
			resp, err := a.client.Do(cmd.Context(), req)
			if err != nil {
				return a.fail(cmd, risk.Write, fmt.Errorf("login failed: %v", err))
			}
			if a.client.Session.CookieValue == "" {
				if code, msg, ok := parseReturnT(resp.Body); ok && code != 200 {
					return a.fail(cmd, risk.Write, fmt.Errorf("login rejected: %s", msg))
				}
				return a.fail(cmd, risk.Write, fmt.Errorf("login did not set XXL_JOB_LOGIN_IDENTITY (HTTP %d)", resp.Status))
			}
			if err := a.persistSession(); err != nil {
				return a.fail(cmd, risk.Write, err)
			}
			remErr := a.saveRemembered(user, pass, remember)
			a.cfg.BaseURL = a.settings.BaseURL
			a.cfg.Username = user
			out := map[string]any{
				"base_url":    a.settings.BaseURL,
				"username":    user,
				"has_session": true,
				"profile":     a.profile,
				"via":         "cli",
				"remembered":  remember && remErr == nil,
			}
			if remErr != nil {
				out["remember_error"] = remErr.Error()
			}
			if cfgErr := a.saveConfigAfterLogin(); cfgErr != "" {
				out["config_save_error"] = cfgErr
			}
			return a.okLogin(cmd, out)
		},
	}
	cmd.Flags().StringVar(&username, "username", "", "Admin username (env XXLJOB_USERNAME)")
	cmd.Flags().StringVar(&password, "password", "", "Admin password (env XXLJOB_PASSWORD); never printed")
	cmd.Flags().BoolVar(&web, "web", false, "open a local 127.0.0.1 browser form to enter credentials")
	cmd.Flags().DurationVar(&webTimeout, "web-timeout", webLoginTimeout, "browser login wait (default 2m, max 10m); used with --web")
	cmd.Flags().BoolVar(&remember, "remember", false, "opt-in: encrypt password locally for --auto-login (never plaintext in config; default off)")
	cmd.Flags().BoolVar(&remember, "store-password", false, "alias of --remember")
	mark(cmd, risk.Write, "Log in and persist the Admin session cookie")
	return cmd
}

func (a *App) newLogoutCmd() *cobra.Command {
	var forget, clearPassword bool
	cmd := &cobra.Command{
		Use: "logout",
		Long: `POST /logout when possible and always clear the local session file.
Encrypted login.cred is kept by default so --auto-login can mint a new session later.
Pass --forget (alias --clear-password) to also delete login.cred/login.key.
Default logout never double-clears; only --forget does (aligned with plumelog/nacos).`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			doForget := forget || clearPassword
			serverOK := false
			if a.settings.BaseURL != "" && !a.dryRun {
				resp, err := a.client.Do(cmd.Context(), client.Request{Method: "POST", Path: "/logout"})
				serverOK = err == nil && resp.Status < 400
			}
			if a.dryRun {
				return a.write(cmd, output.Envelope{
					OK: true, DryRun: true, Risk: risk.Write,
					Would: map[string]any{
						"action":              "auth logout",
						"clear_local_session": true,
						"clear_login_cred":    doForget,
						"profile":             a.profile,
					},
				})
			}
			cleared := true
			if err := config.ClearSession(a.sessionPath); err != nil {
				cleared = false
			}
			credCleared := false
			if doForget {
				if err := credstore.Clear(a.credDir()); err != nil {
					credCleared = false
				} else {
					credCleared = true
				}
				a.autoLogin = false
			}
			a.client.Session = config.Session{}
			result := map[string]any{
				"base_url":            a.settings.BaseURL,
				"local_session_clear": cleared,
				"cred_clear":          credCleared,
				"forgot_password":     doForget,
				"server_logout":       serverOK,
				"profile":             a.profile,
			}
			if cleared {
				return a.ok(cmd, result)
			}
			env := output.Envelope{OK: false, Error: output.ErrorBody{Type: "cli", Message: "failed to clear local session"}, Result: output.MustResult(result)}
			if err := a.write(cmd, env); err != nil {
				return err
			}
			return &PrintedError{Msg: "failed to clear local session"}
		},
	}
	cmd.Flags().BoolVar(&forget, "forget", false, "also delete encrypted login.cred (+login.key)")
	cmd.Flags().BoolVar(&clearPassword, "clear-password", false, "alias of --forget")
	mark(cmd, risk.Write, "Log out and clear local session; --forget also clears login.cred")
	return cmd
}

func (a *App) newAuthStatusCmd() *cobra.Command {
	var probe bool
	cmd := &cobra.Command{
		Use: "status",
		Long: `Show local session metadata without secrets.
--probe sends POST /jobinfo/pageList length=1 to see if the session is accepted.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			has := a.client != nil && a.client.Session.CookieValue != ""
			rem := a.rememberedStatus()
			result := a.attachSessionPath(map[string]any{
				"base_url":         a.settings.BaseURL,
				"username":         a.settings.Username,
				"has_session":      has,
				"has_access_token": a.settings.AccessToken != "",
				"config_path":      a.configPath,
				"profile":          a.profile,
				"has_remembered":   rem["password_stored"],
				"remember_user":    rem["username"],
				"auto_login":       a.autoLogin,
				"remembered":       rem,
				"can_auto_login":   rem["can_auto_login"],
			})
			if !probe {
				return a.ok(cmd, result)
			}
			if err := a.requireBase(cmd); err != nil {
				return err
			}
			form := mapForm(map[string]string{
				"start": "0", "length": "1", "jobGroup": "0", "triggerStatus": "-1",
				"jobDesc": "", "executorHandler": "", "author": "",
			})
			resp, err := a.client.Do(cmd.Context(), client.Request{Method: "POST", Path: "/jobinfo/pageList", Form: form})
			probeOut := map[string]any{"endpoint": "/jobinfo/pageList"}
			if err != nil {
				probeOut["ok"] = false
				probeOut["error"] = "request failed"
				result["probe"] = probeOut
				result["authenticated"] = false
				env := output.Envelope{OK: false, Error: output.ErrorBody{Type: "cli", Message: "probe failed"}, Result: output.MustResult(result)}
				if werr := a.write(cmd, env); werr != nil {
					return werr
				}
				return &PrintedError{Msg: "probe failed"}
			}
			authed := resp.Status < 400 && !looksLikeLoginHTML(resp.Body)
			probeOut["ok"] = true
			probeOut["http_status"] = resp.Status
			probeOut["authenticated"] = authed
			result["probe"] = probeOut
			result["authenticated"] = authed
			return a.ok(cmd, result)
		},
	}
	cmd.Flags().BoolVar(&probe, "probe", false, "POST /jobinfo/pageList to verify the session")
	mark(cmd, risk.Read, "Show session presence without printing secrets")
	return cmd
}

func parseReturnT(body []byte) (code int, msg string, ok bool) {
	var v struct {
		Code    int    `json:"code"`
		Msg     string `json:"msg"`
		Content any    `json:"content"`
	}
	if err := json.Unmarshal(body, &v); err != nil {
		return 0, "", false
	}
	return v.Code, v.Msg, true
}

// rememberedStatus reports encrypted-cred presence without decrypting the password.
func (a *App) rememberedStatus() map[string]any {
	dir := a.credDir()
	u, auto, ok := credstore.PeekUsernameAutoLogin(dir)
	stored := ok
	if !stored {
		if st, err := os.Stat(credstore.Path(dir)); err == nil && !st.IsDir() {
			stored = true
		}
	}
	envPair := strings.TrimSpace(os.Getenv("XXLJOB_USERNAME")) != "" && os.Getenv("XXLJOB_PASSWORD") != ""
	return map[string]any{
		"password_stored": stored,
		"auto_login_pref": auto,
		"username":        u,
		"auto_login":      a.autoLogin,
		"can_auto_login":  a.autoLogin && (stored || envPair),
		"login_cred_path": credstore.Path(dir),
	}
}
