package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/client"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/config"
)

func TestWebSessionPersistFailHTMLIsNotLoginFailed(t *testing.T) {
	err := &config.PersistError{Path: `D:\hostile\session.json`, Err: errors.New("Access is denied.")}
	html := webSessionPersistFailHTML(err, err.Path, "en")
	if strings.Contains(html, "Login failed") || strings.Contains(html, "登录失败") {
		t.Fatalf("must not say Login failed: %s", html)
	}
	if !strings.Contains(html, "Session not saved") {
		t.Fatalf("missing distinct title: %s", html)
	}
	if !strings.Contains(html, `D:\hostile\session.json`) {
		t.Fatal("missing session_path")
	}
	if !strings.Contains(html, "Access is denied.") {
		t.Fatal("missing write error")
	}
	if !strings.Contains(html, "--session-path") || !strings.Contains(html, "ACL") {
		t.Fatalf("missing hint: %s", html)
	}

	zh := webSessionPersistFailHTML(err, err.Path, "zh")
	if strings.Contains(zh, "登录失败") || strings.Contains(zh, "Login failed") {
		t.Fatalf("zh must not say 登录失败: %s", zh)
	}
	if !strings.Contains(zh, "会话未能保存") {
		t.Fatalf("missing zh title: %s", zh)
	}
}

func TestRunWebLoginSessionPersistFailureIsDistinct(t *testing.T) {
	admin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/login" {
			http.NotFound(w, r)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "XXL_JOB_LOGIN_IDENTITY", Value: "cookie-value-xyz"})
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"code":200,"msg":null}`)
	}))
	defer admin.Close()

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.json")
	blocker := filepath.Join(dir, "not-a-dir")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	sessPath := filepath.Join(blocker, "session.json")
	_ = config.Save(cfgPath, config.File{BaseURL: admin.URL, Username: "admin"})

	a := &App{
		settings:    config.Settings{BaseURL: admin.URL, Username: "admin"},
		configPath:  cfgPath,
		sessionPath: sessPath,
		cfg:         config.File{BaseURL: admin.URL, Username: "admin"},
		format:      "json",
		profile:     "default",
		client:      client.New(admin.URL, "", config.Session{}),
	}
	cmd := a.newLoginCmd()
	var out, errOut strings.Builder
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetContext(context.Background())

	ready := make(chan string, 1)
	go func() {
		u := <-ready
		resp, err := http.PostForm(u, url.Values{"username": {"admin"}, "password": {"pass-word-1"}})
		if err != nil {
			t.Errorf("post: %v", err)
			return
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		bodyStr := string(body)
		if strings.Contains(bodyStr, "Login failed") || strings.Contains(bodyStr, "登录失败") {
			t.Errorf("page labeled login failure: %s", bodyStr)
		}
		if !strings.Contains(bodyStr, "Session not saved") && !strings.Contains(bodyStr, "会话未能保存") {
			t.Errorf("missing distinct persist title: %s", bodyStr)
		}
		if !strings.Contains(bodyStr, sessPath) {
			t.Errorf("missing session path in page: %s", bodyStr)
		}
	}()

	err := a.runWebLogin(cmd, webLoginDeps{
		Timeout:     10 * time.Second,
		OpenBrowser: func(string) error { return nil },
		OnReady:     func(u string) { ready <- u },
	})
	if err == nil {
		t.Fatal("expected session persist error")
	}
	var pe *config.PersistError
	if !errors.As(err, &pe) && !strings.Contains(err.Error(), "failed to save session") {
		t.Fatalf("want persist error, got %T %v", err, err)
	}
	raw := errOut.String()
	if raw == "" {
		raw = out.String()
	}
	if strings.Contains(raw, "pass-word-1") || strings.Contains(raw, "cookie-value-xyz") {
		t.Fatalf("secret leaked: %s", raw)
	}
	if strings.Contains(strings.ToLower(raw), "login failed") {
		t.Fatalf("envelope must not say login failed: %s", raw)
	}
	jsonStart := strings.Index(raw, "{")
	if jsonStart < 0 {
		t.Fatalf("no json in output: %s", raw)
	}
	raw = raw[jsonStart:]
	var env map[string]any
	if err := json.Unmarshal([]byte(raw), &env); err != nil {
		t.Fatalf("json: %v raw=%s", err, raw)
	}
	if env["ok"] != false {
		t.Fatalf("ok should be false: %v", env)
	}
	if hint, _ := env["hint"].(string); !strings.Contains(hint, "--session-path") {
		t.Fatalf("missing hint: %v", env)
	}
	errBody, _ := env["error"].(map[string]any)
	if errBody["subtype"] != "session_persist" {
		t.Fatalf("subtype=%v", errBody)
	}
	if msg, _ := errBody["message"].(string); !strings.Contains(msg, "failed to save session to") || !strings.Contains(msg, sessPath) {
		t.Fatalf("message=%v", errBody["message"])
	}
	res, _ := env["result"].(map[string]any)
	if res["session_path"] != sessPath {
		t.Fatalf("result.session_path=%v", res)
	}
	if res["admin_login"] != true {
		t.Fatalf("result.admin_login=%v", res)
	}
}

func TestWebLoginOKHTMLFallbackHint(t *testing.T) {
	req := `D:\work\project\.tmp\xxljob-sess\session.json`
	used := `D:\work\project\.xxljob\session.json`
	en := webLoginOKHTML("http://admin.example", used, "en", false, nil, req, true)
	if !strings.Contains(en, "Login saved") {
		t.Fatalf("must stay a success page: %s", en)
	}
	if strings.Contains(strings.ToLower(en), "login failed") {
		t.Fatalf("must not look like login failed: %s", en)
	}
	for _, want := range []string{"No-Write-Up", req, used, "not a login failure"} {
		if !strings.Contains(en, want) {
			t.Fatalf("en missing %q: %s", want, en)
		}
	}
	zh := webLoginOKHTML("http://admin.example", used, "zh", false, nil, req, true)
	if !strings.Contains(zh, "登录已保存") {
		t.Fatalf("zh must stay a success page: %s", zh)
	}
	if strings.Contains(zh, "登录失败") && !strings.Contains(zh, "不是登录失败") {
		t.Fatalf("zh must not look like login failed: %s", zh)
	}
	for _, want := range []string{"No-Write-Up", req, used, "不是登录失败"} {
		if !strings.Contains(zh, want) {
			t.Fatalf("zh missing %q: %s", want, zh)
		}
	}
}
