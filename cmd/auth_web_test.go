package cmd

import (
	"context"
	"encoding/json"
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

func TestWebLang(t *testing.T) {
	if webLang("zh-CN,zh;q=0.9") != "zh" {
		t.Fatal("zh")
	}
	if webLang("en-US,en;q=0.9") != "en" {
		t.Fatal("en")
	}
}

func TestWebLoginFormHTMLHasNoPasswordEcho(t *testing.T) {
	html := webLoginFormHTML("http://example/xxl-job-admin", "admin", "", "zh", false)
	if strings.Contains(html, `type="password"`) == false {
		t.Fatal("missing password input")
	}
	if strings.Contains(html, "s3cret") {
		t.Fatal("unexpected secret")
	}
	if !strings.Contains(html, "127.0.0.1") {
		t.Fatal("zh hint should mention loopback")
	}
}

func TestRunWebLoginSuccess(t *testing.T) {
	admin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/login" {
			http.NotFound(w, r)
			return
		}
		_ = r.ParseForm()
		if r.Form.Get("userName") != "admin" || r.Form.Get("password") != "pass-word-1" {
			http.Error(w, "bad", 401)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "XXL_JOB_LOGIN_IDENTITY", Value: "cookie-value-xyz"})
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"code":200,"msg":null}`)
	}))
	defer admin.Close()

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.json")
	sessPath := filepath.Join(dir, "session.json")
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
	root := NewRoot()
	// find login command context
	login := root.Commands()
	_ = login

	cmd := a.newLoginCmd()
	var out strings.Builder
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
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
		if resp.StatusCode != 200 || (!strings.Contains(bodyStr, "登录已保存") && !strings.Contains(bodyStr, "Login saved")) {
			t.Errorf("status=%d body=%s", resp.StatusCode, bodyStr)
		}
	}()

	err := a.runWebLogin(cmd, webLoginDeps{
		Timeout:     10 * time.Second,
		OpenBrowser: func(string) error { return nil },
		OnReady:     func(u string) { ready <- u },
	})
	if err != nil {
		t.Fatalf("runWebLogin: %v", err)
	}
	sess, ok, err := config.LoadSession(sessPath)
	if err != nil || !ok || sess.CookieValue != "cookie-value-xyz" {
		t.Fatalf("session=%+v ok=%v err=%v", sess, ok, err)
	}
	raw := out.String()
	if strings.Contains(raw, "pass-word-1") || strings.Contains(raw, "cookie-value-xyz") {
		t.Fatalf("secret leaked in stdout: %s", raw)
	}
	var env map[string]any
	if err := json.Unmarshal([]byte(raw), &env); err != nil {
		t.Fatalf("json: %v raw=%s", err, raw)
	}
	if env["ok"] != true {
		t.Fatalf("env=%v", env)
	}
	_ = os.Remove(sessPath)
}

func TestRunWebLoginDryRun(t *testing.T) {
	a := &App{
		settings: config.Settings{BaseURL: "http://example/xxl-job-admin"},
		format:   "json",
		dryRun:   true,
		client:   client.New("http://example/xxl-job-admin", "", config.Session{}),
	}
	cmd := a.newLoginCmd()
	var out strings.Builder
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
	if err := a.runWebLogin(cmd, webLoginDeps{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"dry_run":true`) {
		t.Fatalf("%s", out.String())
	}
}
