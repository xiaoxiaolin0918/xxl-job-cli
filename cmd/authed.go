package cmd

import (
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/client"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/credstore"
)

func envTruthy(name string) bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv(name)))
	return v == "1" || v == "true" || v == "yes" || v == "on"
}

func (a *App) credDir() string {
	return credstore.DirFromConfigPath(a.configPath)
}

// doAuthed performs a request; on login-page/401 with auto-login enabled, silent-login once and replay.
func (a *App) doAuthed(cmd *cobra.Command, req client.Request) (client.Response, error) {
	resp, err := a.client.Do(cmd.Context(), req)
	if err != nil {
		return resp, err
	}
	if a.autoLogin && !a.dryRun && !isLoginRequest(req) && isUnauthed(resp) {
		if loginErr := a.silentLoginFromStore(cmd); loginErr != nil {
			return resp, fmt.Errorf("auto-login failed: %w", loginErr)
		}
		resp, err = a.client.Do(cmd.Context(), req)
	}
	return resp, err
}

func isLoginRequest(req client.Request) bool {
	return strings.TrimSuffix(req.Path, "/") == "/login"
}

func isUnauthed(resp client.Response) bool {
	if resp.Status == 401 || resp.Status == 302 {
		return true
	}
	return looksLikeLoginHTML(resp.Body)
}

func (a *App) silentLoginFromStore(cmd *cobra.Command) error {
	user := strings.TrimSpace(a.settings.Username)
	pass := a.settings.Password
	if pass == "" {
		if c, ok, err := credstore.Load(a.credDir()); err == nil && ok {
			if user == "" {
				user = c.Username
			}
			pass = c.Password
			a.track(pass)
		}
	}
	if user == "" || pass == "" {
		return fmt.Errorf("no remembered credentials; run: xxljob auth login --web")
	}
	form := url.Values{}
	form.Set("userName", user)
	form.Set("password", pass)
	resp, err := a.client.Do(cmd.Context(), client.Request{Method: "POST", Path: "/login", Form: form})
	if err != nil {
		return err
	}
	if a.client.Session.CookieValue == "" {
		if code, msg, ok := parseReturnT(resp.Body); ok && code != 200 {
			a.disableRememberedAutoLogin()
			return fmt.Errorf("login rejected: %s", msg)
		}
		return fmt.Errorf("login did not set session cookie")
	}
	return a.persistSession()
}

func (a *App) disableRememberedAutoLogin() {
	a.autoLogin = false
	_ = credstore.Clear(a.credDir())
}

func (a *App) saveRemembered(user, pass string, remember bool) error {
	dir := a.credDir()
	if !remember {
		return credstore.Clear(dir)
	}
	return credstore.Save(dir, credstore.Cred{
		Username:  user,
		Password:  pass,
		AutoLogin: true,
	})
}
