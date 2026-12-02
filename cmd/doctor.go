package cmd

import (
	"github.com/spf13/cobra"

	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/client"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/config"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/output"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/risk"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/version"
)

func (a *App) newDoctorCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "doctor",
		Long: `Check base URL, local session presence (never prints cookie values), remembered login, and Admin reachability.
Optional probe: POST /jobinfo/pageList with length=1 when a session or access token is present.
Reports can_auto_login (whether silent renew is possible with current --auto-login / env / login.cred).`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			type check struct {
				Name   string `json:"name"`
				OK     bool   `json:"ok"`
				Detail string `json:"detail,omitempty"`
			}
			checks := []check{}
			healthy := true
			hasSession := a.client != nil && a.client.Session.CookieValue != ""
			rem := a.rememberedStatus()
			report := map[string]any{
				"version":          version.Version,
				"base_url":         a.settings.BaseURL,
				"config_path":      a.configPath,
				"username":         a.settings.Username,
				"has_password_env": a.settings.Password != "",
				"has_access_token": a.settings.AccessToken != "",
				"has_session":      hasSession,
				"remembered":       rem,
				"auto_login":       a.autoLogin,
				"can_auto_login":   rem["can_auto_login"],
				"openapi_paths": []string{
					"POST /login",
					"POST /logout",
					"POST /jobinfo/pageList|add|update|remove|trigger|start|stop|nextTriggerTime",
					"POST /jobgroup/pageList|save|update|remove|loadById",
					"POST /joblog/pageList|logDetailCat|logKill|clearLog",
					"POST /jobcode/save",
					"POST /chartInfo",
					"POST /api/registryRemove",
				},
			}
			report = a.attachSessionPath(report)
			if a.settings.BaseURL == "" {
				healthy = false
				checks = append(checks, check{Name: "base_url", OK: false, Detail: "XXLJOB_BASE_URL / config not set"})
				report["checks"] = checks
				report["ok"] = false
				env := output.Envelope{OK: false, Result: output.MustResult(report), Error: output.ErrorBody{Type: "cli", Message: "base-url not set"}}
				if err := a.write(cmd, env); err != nil {
					return err
				}
				return &PrintedError{Msg: "base-url not set", Code: 2}
			}
			checks = append(checks, check{Name: "base_url", OK: true, Detail: a.settings.BaseURL})

			status, err := a.client.Ping(cmd.Context())
			if err != nil {
				healthy = false
				checks = append(checks, check{Name: "reachable", OK: false, Detail: "connection failed"})
			} else {
				checks = append(checks, check{Name: "reachable", OK: true, Detail: "HTTP " + itoa(status)})
			}

			checks = append(checks, check{Name: "session", OK: true, Detail: sessionDetail(hasSession, a.settings.AccessToken != "")})
			if name, ok, detail, present := sessionPathIntegrityCheck(a.sessionPath); present {
				// Advisory only: do not flip the overall doctor result.
				checks = append(checks, check{Name: name, OK: ok, Detail: detail})
			}
			if a.sessionRedirected {
				// Advisory only: a successful fallback is information, not a failure.
				checks = append(checks, check{
					Name:   "session_path_fallback",
					OK:     true,
					Detail: "requested session path is No-Write-Up; using " + a.sessionPath,
				})
			}
			canAuto, _ := rem["can_auto_login"].(bool)
			stored, _ := rem["password_stored"].(bool)
			autoDetail := "off"
			if canAuto {
				autoDetail = "ready"
			} else if a.autoLogin && !stored && a.settings.Password == "" {
				autoDetail = "auto-login on but no cred/env"
			} else if stored && !a.autoLogin {
				autoDetail = "cred present; pass --auto-login or XXLJOB_AUTO_LOGIN=1"
			}
			checks = append(checks, check{Name: "can_auto_login", OK: true, Detail: autoDetail})

			if healthy && (hasSession || a.settings.AccessToken != "") {
				form := mapForm(map[string]string{
					"start": "0", "length": "1", "jobGroup": "0", "triggerStatus": "-1",
					"jobDesc": "", "executorHandler": "", "author": "",
				})
				resp, err := a.client.Do(cmd.Context(), client.Request{Method: "POST", Path: "/jobinfo/pageList", Form: form})
				ok := err == nil && resp.Status < 400 && !looksLikeLoginHTML(resp.Body)
				detail := "ok"
				if err != nil {
					ok = false
					detail = "request failed"
					healthy = false
				} else if !ok {
					detail = "HTTP " + itoa(resp.Status) + " (login required?)"
				}
				checks = append(checks, check{Name: "jobinfo_pageList", OK: ok, Detail: detail})
				report["probe_status"] = resp.Status
			}

			report["checks"] = checks
			report["ok"] = healthy
			env := output.Envelope{OK: healthy, Result: output.MustResult(report)}
			if !healthy {
				env.Error = output.ErrorBody{Type: "cli", Message: "doctor found a failing check"}
				if err := a.write(cmd, env); err != nil {
					return err
				}
				return &PrintedError{Msg: "doctor found a failing check"}
			}
			return a.write(cmd, env)
		},
	}
	mark(cmd, risk.Read, "Check connectivity, session, and can_auto_login")
	return cmd
}

func sessionPathIntegrityCheck(path string) (name string, ok bool, detail string, present bool) {
	if !config.WriteUpBlocked(path) {
		return "", true, "", false
	}
	return "session_path_integrity", false, "process integrity is lower than the session directory (Windows No-Write-Up); use --session-path under a directory this process can write", true
}

func sessionDetail(hasCookie, hasToken bool) string {
	switch {
	case hasCookie && hasToken:
		return "cookie+token"
	case hasCookie:
		return "cookie present"
	case hasToken:
		return "access token env set"
	default:
		return "no session; run: xxljob auth login"
	}
}

func looksLikeLoginHTML(b []byte) bool {
	s := string(b)
	return len(b) > 0 && (containsFold(s, "toLogin") || containsFold(s, "loginForm") || containsFold(s, "<html"))
}

func containsFold(s, sub string) bool {
	return len(s) >= len(sub) && (indexFold(s, sub) >= 0)
}

func indexFold(s, sub string) int {
	ls, lsub := len(s), len(sub)
	if lsub == 0 {
		return 0
	}
	for i := 0; i+lsub <= ls; i++ {
		ok := true
		for j := 0; j < lsub; j++ {
			c1, c2 := s[i+j], sub[j]
			if c1 >= 'A' && c1 <= 'Z' {
				c1 += 'a' - 'A'
			}
			if c2 >= 'A' && c2 <= 'Z' {
				c2 += 'a' - 'A'
			}
			if c1 != c2 {
				ok = false
				break
			}
		}
		if ok {
			return i
		}
	}
	return -1
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [16]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
