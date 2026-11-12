package client

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/config"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/version"
)

const AccessTokenHeader = "XXL-JOB-ACCESS-TOKEN"

type Client struct {
	BaseURL     string
	AccessToken string
	Session     config.Session
	HTTP        *http.Client
}

type Request struct {
	Method string
	Path   string
	Form   url.Values
	Body   []byte
	Header http.Header
}

type Response struct {
	Status   int
	Header   http.Header
	Body     []byte
	FinalURL string
}

func New(baseURL, accessToken string, sess config.Session) *Client {
	return &Client{
		BaseURL:     strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		AccessToken: accessToken,
		Session:     sess,
		HTTP:        &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) Ping(ctx context.Context) (int, error) {
	if c == nil || c.BaseURL == "" {
		return 0, fmt.Errorf("base url empty")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/", nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", version.UserAgent())
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode, nil
}

func (c *Client) Do(ctx context.Context, r Request) (Response, error) {
	if c == nil || c.BaseURL == "" {
		return Response{}, fmt.Errorf("base url empty")
	}
	path := r.Path
	if path == "" {
		path = "/"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	u := c.BaseURL + path
	var bodyReader io.Reader
	method := r.Method
	if method == "" {
		method = http.MethodPost
	}
	hdr := http.Header{}
	for k, vals := range r.Header {
		for _, v := range vals {
			hdr.Add(k, v)
		}
	}
	if r.Form != nil {
		bodyReader = strings.NewReader(r.Form.Encode())
		if hdr.Get("Content-Type") == "" {
			hdr.Set("Content-Type", "application/x-www-form-urlencoded")
		}
	} else if len(r.Body) > 0 {
		bodyReader = strings.NewReader(string(r.Body))
		if hdr.Get("Content-Type") == "" {
			hdr.Set("Content-Type", "application/json;charset=UTF-8")
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, u, bodyReader)
	if err != nil {
		return Response{}, err
	}
	req.Header = hdr
	req.Header.Set("User-Agent", version.UserAgent())
	req.Header.Set("Accept", "application/json, text/plain, */*")
	if c.AccessToken != "" {
		req.Header.Set(AccessTokenHeader, c.AccessToken)
	}
	if c.Session.CookieValue != "" {
		name := c.Session.CookieName
		if name == "" {
			name = "XXL_JOB_LOGIN_IDENTITY"
		}
		req.Header.Set("Cookie", name+"="+c.Session.CookieValue)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return Response{}, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return Response{}, err
	}
	out := Response{Status: resp.StatusCode, Header: resp.Header.Clone(), Body: b, FinalURL: resp.Request.URL.String()}
	for _, ck := range resp.Cookies() {
		if ck.Name == "XXL_JOB_LOGIN_IDENTITY" && ck.Value != "" {
			c.Session.CookieName = ck.Name
			c.Session.CookieValue = ck.Value
		}
	}
	if c.Session.CookieValue == "" {
		if v := extractCookie(resp.Header, "XXL_JOB_LOGIN_IDENTITY"); v != "" {
			c.Session.CookieName = "XXL_JOB_LOGIN_IDENTITY"
			c.Session.CookieValue = v
		}
	}
	return out, nil
}

func extractCookie(h http.Header, name string) string {
	for _, line := range h.Values("Set-Cookie") {
		parts := strings.Split(line, ";")
		if len(parts) == 0 {
			continue
		}
		kv := strings.TrimSpace(parts[0])
		if strings.HasPrefix(kv, name+"=") {
			return strings.TrimPrefix(kv, name+"=")
		}
	}
	return ""
}

func RedactURL(u string) string {
	parsed, err := url.Parse(u)
	if err != nil {
		return u
	}
	parsed.User = nil
	q := parsed.Query()
	for _, k := range []string{"password", "token", "accessToken", "userName"} {
		if q.Has(k) {
			q.Set(k, "***")
		}
	}
	parsed.RawQuery = q.Encode()
	return parsed.String()
}
