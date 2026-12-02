package cmd

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cobra"

	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/client"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/config"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/credstore"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/output"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/risk"
)

const (
	webLoginTimeout    = 120 * time.Second
	webLoginTimeoutMax = 10 * time.Minute
)

func validateWebTimeout(d time.Duration) error {
	if d <= 0 {
		return errors.New("--web-timeout must be greater than 0")
	}
	if d > webLoginTimeoutMax {
		return fmt.Errorf("--web-timeout must be at most %s", webLoginTimeoutMax)
	}
	return nil
}

type webLoginDeps struct {
	Timeout     time.Duration
	OpenBrowser func(u string) error
	OnReady     func(u string)
}

func (a *App) runWebLogin(cmd *cobra.Command, deps webLoginDeps) error {
	if err := a.requireBase(cmd); err != nil {
		return err
	}
	timeout := deps.Timeout
	if timeout <= 0 {
		timeout = webLoginTimeout
	}
	if a.dryRun {
		return a.write(cmd, output.Envelope{
			OK: true, DryRun: true, Risk: risk.Write,
			Would: map[string]any{
				"action":       "auth login --web",
				"bind":         "127.0.0.1",
				"timeout_s":    int(timeout.Seconds()),
				"session_path": a.sessionPath,
				"base_url":     a.settings.BaseURL,
				"note":         "would open a local browser form; password never printed; optional remember checkbox",
			},
		})
	}
	open := deps.OpenBrowser
	if open == nil {
		open = openSystemBrowser
	}

	token, err := randomToken(16)
	if err != nil {
		return a.fail(cmd, risk.Write, err)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return a.fail(cmd, risk.Write, fmt.Errorf("bind 127.0.0.1: %w", err))
	}
	addr := ln.Addr().String()
	if host, _, splitErr := net.SplitHostPort(addr); splitErr == nil {
		if host != "127.0.0.1" && host != "::1" {
			_ = ln.Close()
			return a.fail(cmd, risk.Write, fmt.Errorf("refusing non-loopback bind %s", host))
		}
	}

	formPath := "/cli-login/" + token + "/"
	formURL := "http://" + addr + formPath

	ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
	defer cancel()

	type outcome struct {
		user string
		err  error
	}
	done := make(chan outcome, 1)
	var once sync.Once
	finish := func(o outcome) {
		once.Do(func() { done <- o })
	}

	mux := http.NewServeMux()
	mux.HandleFunc(formPath, func(w http.ResponseWriter, r *http.Request) {
		lang := webLang(r.Header.Get("Accept-Language"))
		switch r.Method {
		case http.MethodGet:
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			preUser, remPref := a.webLoginPrefill()
			_, _ = io.WriteString(w, webLoginFormHTML(a.settings.BaseURL, preUser, "", lang, remPref))
		case http.MethodPost:
			if err := r.ParseForm(); err != nil {
				http.Error(w, "bad form", http.StatusBadRequest)
				return
			}
			user := strings.TrimSpace(r.Form.Get("username"))
			pass := r.Form.Get("password")
			remember := r.Form.Get("remember") == "1" || strings.EqualFold(r.Form.Get("remember"), "on")
			a.track(pass)
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			loginErr := a.persistLoginFromWeb(cmd, user, pass)
			if loginErr != nil {
				var pe *config.PersistError
				if errors.As(loginErr, &pe) {
					_, _ = io.WriteString(w, webSessionPersistFailHTML(loginErr, a.sessionPath, lang))
				} else {
					_, _ = io.WriteString(w, webLoginFailHTML(loginErr, lang))
				}
				finish(outcome{err: loginErr})
				return
			}
			remErr := a.saveRemembered(user, pass, remember)
			_, _ = io.WriteString(w, webLoginOKHTML(a.settings.BaseURL, a.sessionPath, lang, remember && remErr == nil, remErr, a.sessionRequested, a.sessionRedirected))
			finish(outcome{user: user})
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})

	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}
	go func() { _ = srv.Serve(ln) }()
	defer func() {
		shutdownCtx, c := context.WithTimeout(context.Background(), 3*time.Second)
		defer c()
		_ = srv.Shutdown(shutdownCtx)
		_ = ln.Close()
	}()

	fmt.Fprintf(cmd.ErrOrStderr(), "web login: open %s (timeout %s)\n", formURL, timeout)
	if deps.OnReady != nil {
		deps.OnReady(formURL)
	}
	if err := open(formURL); err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "note: could not open browser automatically: %v\n", err)
	}

	select {
	case o := <-done:
		if o.err != nil {
			return a.fail(cmd, risk.Write, o.err)
		}
		out := map[string]any{
			"base_url":    a.settings.BaseURL,
			"username":    o.user,
			"has_session": a.client != nil && a.client.Session.CookieValue != "",
			"profile":     a.profile,
			"via":         "web",
		}
		return a.okLogin(cmd, out)
	case <-ctx.Done():
		return a.fail(cmd, risk.Write, errors.New("web login timed out; local listener closed"))
	}
}

func (a *App) persistLoginFromWeb(cmd *cobra.Command, user, pass string) error {
	if strings.TrimSpace(user) == "" {
		return errors.New("username required")
	}
	if pass == "" {
		return errors.New("password required")
	}
	form := url.Values{}
	form.Set("userName", user)
	form.Set("password", pass)
	resp, err := a.client.Do(cmd.Context(), client.Request{Method: "POST", Path: "/login", Form: form})
	if err != nil {
		return fmt.Errorf("login failed: %v", err)
	}
	if a.client.Session.CookieValue == "" {
		if code, msg, ok := parseReturnT(resp.Body); ok && code != 200 {
			return fmt.Errorf("login rejected: %s", msg)
		}
		return fmt.Errorf("login did not set XXL_JOB_LOGIN_IDENTITY (HTTP %d)", resp.Status)
	}
	if err := a.persistSession(); err != nil {
		return err
	}
	a.cfg.BaseURL = a.settings.BaseURL
	a.cfg.Username = user
	a.settings.Username = user
	// Config write is best-effort; a No-Write-Up failure is reported on the
	// success envelope / page, not as a login failure.
	_ = a.saveConfigAfterLogin()
	return nil
}

func webLang(acceptLanguage string) string {
	low := strings.ToLower(acceptLanguage)
	if strings.Contains(low, "zh") {
		return "zh"
	}
	return "en"
}

func randomToken(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func openSystemBrowser(u string) error {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	case "darwin":
		c = exec.Command("open", u)
	default:
		c = exec.Command("xdg-open", u)
	}
	return c.Start()
}

const webLoginCSS = `
*{box-sizing:border-box}
body{margin:0;min-height:100vh;display:flex;align-items:center;justify-content:center;
background:#f5f7fa;font-family:system-ui,-apple-system,"Segoe UI","PingFang SC","Microsoft YaHei",sans-serif;color:#1f1f1f}
.card{background:#fff;border-radius:12px;box-shadow:0 8px 24px rgba(15,23,42,.08);
padding:28px 28px 24px;width:100%;max-width:420px;margin:24px}
h1{font-size:1.35rem;margin:0 0 12px;font-weight:600}
.hint{color:#64748b;font-size:13px;margin:0 0 8px;line-height:1.45}
label{display:block;margin:14px 0 6px;font-size:14px;font-weight:500}
input{width:100%;padding:10px 12px;border:1px solid #d9d9d9;border-radius:8px;font-size:14px}
input:focus{outline:none;border-color:#1677ff;box-shadow:0 0 0 2px rgba(22,119,255,.15)}
button.primary{margin-top:20px;width:100%;padding:11px 16px;border:0;border-radius:8px;
background:#1677ff;color:#fff;font-size:15px;font-weight:600;cursor:pointer}
button.primary:hover{background:#4096ff}
.err{color:#b00020;background:#fff2f0;border:1px solid #ffccc7;border-radius:8px;
padding:10px 12px;margin:12px 0;font-size:13px}
code{font-size:12px;word-break:break-all}
`

func (a *App) webLoginPrefill() (username string, remember bool) {
	username = a.settings.Username
	if u, auto, ok := credstore.PeekUsernameAutoLogin(a.credDir()); ok {
		if username == "" {
			username = u
		}
		remember = auto
	}
	return username, remember
}

func webLoginFormHTML(baseURL, username, errMsg, lang string, remember bool) string {
	title, target, passHint, userLabel, passLabel, submit, remLabel := "xxljob Login", "Admin", "Password stays on this machine (127.0.0.1 only).", "Username", "Password", "Sign in", "Remember and auto-login (encrypted locally)"
	if lang == "zh" {
		title, target, passHint, userLabel, passLabel, submit, remLabel = "xxljob 登录", "Admin", "凭据仅提交到本机 127.0.0.1，不会离开此电脑；密码不会打印也不会写入审计明文。", "用户名", "密码", "登录", "记住并自动登录（本机加密存储，不写 config）"
	}
	errBlock := ""
	if errMsg != "" {
		errBlock = `<p class="err">` + html.EscapeString(errMsg) + `</p>`
	}
	rememberAttr := ""
	if remember {
		rememberAttr = " checked"
	}
	return `<!doctype html>
<html lang="` + html.EscapeString(lang) + `"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>` + html.EscapeString(title) + `</title>
<style>` + webLoginCSS + `</style></head><body>
<div class="card">
<h1>` + html.EscapeString(title) + `</h1>
<p class="hint">` + html.EscapeString(target) + `: <code>` + html.EscapeString(baseURL) + `</code></p>
<p class="hint">` + html.EscapeString(passHint) + `</p>
` + errBlock + `
<form method="POST" autocomplete="off">
<label>` + html.EscapeString(userLabel) + `</label>
<input name="username" value="` + html.EscapeString(username) + `" autocomplete="username" required autofocus>
<label>` + html.EscapeString(passLabel) + `</label>
<input name="password" type="password" autocomplete="current-password">
<label style="display:flex;align-items:center;gap:8px;font-weight:400;margin-top:14px">
<input type="checkbox" name="remember" value="1" style="width:auto"` + rememberAttr + `>
<span>` + html.EscapeString(remLabel) + `</span>
</label>
<button class="primary" type="submit">` + html.EscapeString(submit) + `</button>
</form>
</div>
</body></html>`
}

func webLoginOKHTML(baseURL, sessionPath, lang string, remembered bool, rememberErr error, requested string, redirected bool) string {
	title, serverL, sessL, closeHint := "Login saved", "Admin", "Session path", "You can close this tab."
	if lang == "zh" {
		title, serverL, sessL, closeHint = "登录已保存", "Admin", "会话路径", "可关闭此标签页，回到终端继续使用。"
	}
	extra := ""
	if redirected {
		hint := config.SessionFallbackUsedHint(requested, sessionPath, lang)
		origL := "Requested path"
		if lang == "zh" {
			origL = "原会话路径"
		}
		extra += `<p class="hint">` + html.EscapeString(origL) + `: <code>` + html.EscapeString(requested) + `</code></p>`
		extra += `<p class="hint">` + html.EscapeString(hint) + `</p>`
	}
	if rememberErr != nil {
		extra += `<p class="err">remember failed (session OK): ` + html.EscapeString(rememberErr.Error()) + `</p>`
	} else if remembered {
		msg := "Remembered for auto-login (encrypted)."
		if lang == "zh" {
			msg = "已记住并开启自动登录（本机加密）。"
		}
		extra += `<p class="hint">` + html.EscapeString(msg) + `</p>`
	}
	return `<!doctype html>
<html lang="` + html.EscapeString(lang) + `"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>` + html.EscapeString(title) + `</title>
<style>` + webLoginCSS + `</style></head><body>
<div class="card">
<h1>` + html.EscapeString(title) + `</h1>
<p class="hint">` + html.EscapeString(serverL) + `: <code>` + html.EscapeString(baseURL) + `</code></p>
<p class="hint">` + html.EscapeString(sessL) + `: <code>` + html.EscapeString(sessionPath) + `</code></p>
` + extra + `
<p class="hint">` + html.EscapeString(closeHint) + `</p>
</div>
</body></html>`
}

func webSessionPersistFailHTML(err error, sessionPath, lang string) string {
	path := sessionPath
	var pe *config.PersistError
	if errors.As(err, &pe) && pe.Path != "" {
		path = pe.Path
	}
	title, lead, sessL, hint := "Session not saved",
		"Admin login succeeded, but the local session file could not be written.",
		"Session path",
		config.SessionPersistHintForLang(path, "en")
	if lang == "zh" {
		title, lead, sessL, hint = "会话未能保存",
			"Admin 登录已成功，但本地会话文件写入失败。",
			"会话路径",
			config.SessionPersistHintForLang(path, "zh")
	}
	msg := "unknown error"
	if err != nil {
		msg = err.Error()
	}
	return `<!doctype html>
<html lang="` + html.EscapeString(lang) + `"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>` + html.EscapeString(title) + `</title>
<style>` + webLoginCSS + `</style></head><body>
<div class="card">
<h1>` + html.EscapeString(title) + `</h1>
<p class="hint">` + html.EscapeString(lead) + `</p>
<p class="hint">` + html.EscapeString(sessL) + `: <code>` + html.EscapeString(path) + `</code></p>
<p class="err">` + html.EscapeString(msg) + `</p>
<p class="hint">` + html.EscapeString(hint) + `</p>
</div>
</body></html>`
}

func webLoginFailHTML(err error, lang string) string {
	title := "Login failed"
	if lang == "zh" {
		title = "登录失败"
	}
	msg := "unknown error"
	if err != nil {
		msg = err.Error()
	}
	return `<!doctype html>
<html lang="` + html.EscapeString(lang) + `"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>` + html.EscapeString(title) + `</title>
<style>` + webLoginCSS + `</style></head><body>
<div class="card">
<h1>` + html.EscapeString(title) + `</h1>
<p class="err">` + html.EscapeString(msg) + `</p>
</div>
</body></html>`
}
