---
name: xxljob-auth
version: 0.3.5
description: "xxljob auth: login (--web/--remember/--store-password), logout [--forget], status --probe, cookie session + DPAPI remembered password, --auto-login/--auto-renew. Risk: read (status) | write (login/logout)."
metadata:
  requires:
    bins: ["xxljob"]
  cliHelp: "xxljob auth --help"
---

# auth（登录 / 会话）

开始前先读 [`../xxljob-shared/SKILL.md`](../xxljob-shared/SKILL.md)。

## Use when

- 首次对接 Admin / 换环境
- Session 失效需重新登录
- 检查是否已登录（勿打印 Cookie）

## Do NOT

- 把真实密码写进聊天、Issue、config.json 或 skill 示例
- 静默保存明文密码；记住登录只用 `--remember` / `--store-password` / web 勾选（DPAPI / aes-local → `login.cred`；**默认关**）

## Commands

| Command | Risk | Notes |
|---------|------|-------|
| `auth login` | write | `--username`/`--password` 或 env；或 `--web` |
| `auth login --web` | write | 仅本机 `127.0.0.1` 表单；可 `--remember`；`--web-timeout` 默认 120s、最长 10m |
| `auth login --remember` | write | 别名 `--store-password`；加密存 `login.cred`（opt-in） |
| `auth logout` | write | **默认只清 session** |
| `auth logout --forget` | write | 别名 `--clear-password`；双清 session + `login.cred` |
| `auth status [--probe]` | read | 只报元数据（含 `can_auto_login`）；`--probe` 打只读 OpenAPI |

```bash
xxljob auth login --web
xxljob auth login --web --remember
xxljob auth login --web --web-timeout 10m
xxljob --session-path "$HOME/xxljob-session/session.json" auth login --web
xxljob auth login --username "$XXLJOB_USERNAME" --password "$XXLJOB_PASSWORD" --remember
xxljob --auto-login job list
xxljob auth status
xxljob auth status --probe
xxljob auth logout
xxljob auth logout --forget
```

## Failure strategy

| Case | Action |
|------|--------|
| base-url 未设 | `xxljob config set --base-url ...` |
| 登录 4xx | 核对账号；勿盲重试 |
| web 超时 / 浏览器拦 loopback | 加大 `--web-timeout`（最长 10m）后重跑 `--web`，或改用 env 密码 |
| Admin 已登录但 session 写入失败（Access is denied） | 不是账号错误。对 Windows No-Write-Up（沙箱写普通进程创建的 `.tmp` 或默认 `%APPDATA%\xxljob`），CLI 会自动改用可写祖先或进程 CWD 下的 `.xxljob/session.json`，并在成功页/信封里写明实际路径；后续命令同样解析该回退路径。若仍失败，表示找不到可写回退位置，再指定可写的 `--session-path` / `XXLJOB_SESSION_PATH`。`--remember` 的 `login.cred` 在配置目录被挡住时走同一 `.xxljob` 目录；不要把记住密码失败当成登录失败。明确给出且仅用于读取的 `--config` 不会被自动改写。建议工作区忽略 `.xxljob/`。其它情况再修 ACL。 |
| probe 失败 / 像登录页 | 重新 login；可开 `--auto-login` / `--auto-renew` / `XXLJOB_AUTO_LOGIN=1` 或已 `--remember` |
| 要清掉记住的密码 | `xxljob auth logout --forget` |
