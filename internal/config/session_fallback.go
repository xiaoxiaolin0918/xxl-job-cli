package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	fallbackDirName     = ".xxljob"
	fallbackSessionName = "session.json"
	fallbackGitignore   = "*\n!.gitignore\n"
)

// getwdFn is the process working directory, overridable in tests.
var getwdFn = os.Getwd

// SessionPathInfo is the session path after the usual flag > env > default
// resolution, plus a deterministic Windows No-Write-Up fallback when needed.
type SessionPathInfo struct {
	Path          string
	RequestedPath string
	Redirected    bool
}

// ProcessCanWrite reports that both integrity levels are known and the
// current process is allowed to write path (not a No-Write-Up block).
// Unknown levels return false so callers do not redirect to an unverified directory.
func ProcessCanWrite(path string) bool {
	proc, ok := processIntegrityFn()
	if !ok {
		return false
	}
	obj, ok := objectIntegrityFn(path)
	if !ok {
		return false
	}
	return proc >= obj
}

// ApplySessionWriteUpFallback keeps requested when it is writable or when
// integrity cannot be determined. If WriteUpBlocked(requested) is true, it
// returns <writableRoot>/.xxljob/session.json, where writableRoot is the
// nearest existing ancestor the current process can write, or the process
// CWD if no ancestor qualifies. If no such root exists, requested is kept
// so the caller surfaces the usual integrity/ACL error instead of writing
// to a random directory.
func ApplySessionWriteUpFallback(requested string) SessionPathInfo {
	info := SessionPathInfo{Path: requested, RequestedPath: requested}
	if strings.TrimSpace(requested) == "" || !WriteUpBlocked(requested) {
		return info
	}
	root, ok := writableFallbackRoot(requested)
	if !ok {
		return info
	}
	info.Path = filepath.Join(root, fallbackDirName, fallbackSessionName)
	info.Redirected = true
	return info
}

// ApplyWriteUpDirFallback is the same rule for a directory (config dir or
// the folder that holds login.cred). The fallback directory is
// <writableRoot>/.xxljob so creds stay next to a redirected session.
func ApplyWriteUpDirFallback(dir string) (used string, redirected bool) {
	dir = strings.TrimSpace(dir)
	if dir == "" || !WriteUpBlocked(dir) {
		return dir, false
	}
	root, ok := writableFallbackRoot(dir)
	if !ok {
		return dir, false
	}
	return filepath.Join(root, fallbackDirName), true
}

func writableFallbackRoot(startPath string) (string, bool) {
	seen := map[string]struct{}{}
	consider := func(p string) (string, bool) {
		p = filepath.Clean(strings.TrimSpace(p))
		if p == "" || p == "." {
			return "", false
		}
		key := p
		if runtime.GOOS == "windows" {
			key = strings.ToLower(p)
		}
		if _, ok := seen[key]; ok {
			return "", false
		}
		seen[key] = struct{}{}
		st, err := os.Lstat(p)
		if err != nil || !st.IsDir() {
			return "", false
		}
		if ProcessCanWrite(p) {
			return p, true
		}
		return "", false
	}

	p := filepath.Clean(strings.TrimSpace(startPath))
	if p != "" && p != "." {
		if st, err := os.Lstat(p); err != nil || !st.IsDir() {
			p = filepath.Dir(p)
		}
		for {
			if root, ok := consider(p); ok {
				return root, true
			}
			next := filepath.Dir(p)
			if next == p {
				break
			}
			p = next
		}
	}
	if wd, err := getwdFn(); err == nil {
		if root, ok := consider(wd); ok {
			return root, true
		}
	}
	return "", false
}

// EnsureFallbackDir creates dir and writes a contents-only .gitignore when
// dir is a .xxljob fallback folder. Existing .gitignore files are left alone.
// For other directories this is a no-op.
func EnsureFallbackDir(dir string) error {
	dir = filepath.Clean(strings.TrimSpace(dir))
	if dir == "" || dir == "." || filepath.Base(dir) != fallbackDirName {
		return nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	gi := filepath.Join(dir, ".gitignore")
	if _, err := os.Lstat(gi); err == nil {
		return nil
	} else if err != nil && !os.IsNotExist(err) {
		return err
	}
	return os.WriteFile(gi, []byte(fallbackGitignore), 0o644)
}

// SessionFallbackUsedHint explains a successful redirect (en or zh).
func SessionFallbackUsedHint(requested, used, lang string) string {
	if lang == "zh" {
		return "原会话路径 " + requested + " 因当前进程完整性低于目标目录（Windows No-Write-Up）而不可写，常见于低完整性沙箱或 Agent 写入工作区 .tmp 或默认 %APPDATA%\\xxljob 等中完整性目录。会话已改写到 " + used + "。后续命令会解析到同一回退路径。这不是登录失败。请把工作区的 .xxljob/ 加入 .gitignore，以免会话被提交。"
	}
	return "The requested session path " + requested + " is not writable because the current process integrity is lower than that directory (Windows No-Write-Up), which is common for a Low-integrity sandbox or Agent writing a Medium-integrity folder such as a workspace .tmp or the default %APPDATA%\\xxljob. The session was saved to " + used + " instead. Later commands resolve the same fallback. This is not a login failure. Add .xxljob/ to the workspace .gitignore so the session is not committed."
}

// CredWriteUpErrorHint is used when login.cred cannot be written after a
// successful Admin login (and usually a successful session save).
func CredWriteUpErrorHint(path, lang string) string {
	if lang == "zh" {
		return "加密的 login.cred 因 Windows No-Write-Up 无法写入 " + path + "。Admin 登录和会话文件已保存，这不是登录失败。login.cred 不会写到随机目录。请改用可写的 --config（例如与会话回退相同的 .xxljob 目录）。"
	}
	return "encrypted login.cred could not be written to " + path + " because of Windows No-Write-Up. Admin login and the session file were saved; this is not a login failure. login.cred is not written to a random directory. Use a writable --config, for example under the same .xxljob directory used for the session fallback."
}

// ConfigWriteUpErrorHint explains a config.json write blocked by No-Write-Up.
// The CLI does not auto-relocate a user-supplied --config path.
func ConfigWriteUpErrorHint(path, lang string) string {
	if lang == "zh" {
		return "config.json 因 Windows No-Write-Up 无法写入 " + path + "。会话回退不会改写你明确指定且用于读取的 --config 路径。请把 --config 指到当前进程可写的目录。这不是登录失败。"
	}
	return "config.json could not be written to " + path + " because of Windows No-Write-Up. Session fallback does not relocate a --config path you gave for reading. Point --config at a directory the current process can write. This is not a login failure."
}
