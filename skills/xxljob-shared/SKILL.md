---
name: xxljob-shared
version: 0.3.6
description: "Use for xxljob CLI setup: config/profile, doctor, JSON ok/result envelope, --dry-run/--yes (exit 10), audit, skills install/update, XXLJOB_* env, no-secret rules. Read before any xxljob-* domain skill."
metadata:
  requires:
    bins: ["xxljob"]
  cliHelp: "xxljob --help"
---

# xxljob 共享规则

所有 `xxljob-*` skill 的底座：配置与 profile、JSON 信封、风险门禁、审计与脱敏。

开始任何域操作前先读本文件。细项见 [`references/output-and-risk.md`](references/output-and-risk.md)。

## 通用准则

1. 调用前读对应域 skill，或 `xxljob <cmd> --help`（帮助标 Risk：`read` | `write` | `high-risk-write`）。
2. 成功看 **`ok == true`** 与 exit 0；负载在 **`result`**（不是 yunxiao 的 `data`）。
3. 失败在 **stderr**；缺 `--yes` → `confirmation_required` + **exit 10**。
4. **禁止**把密码、Token、Cookie 写入终端、回复、报告或 skill 示例。

## 配置优先级

`flags > environment > profile config.json > defaults`

```bash
xxljob config show
xxljob config set --base-url http://192.168.100.41:8788/xxl-job-admin
xxljob config profile list
xxljob config profile set lab --base-url http://192.168.100.41:8788/xxl-job-admin
xxljob config profile use lab
xxljob --profile lab doctor
```

| 项 | 约定 |
|----|------|
| 选择顺序 | `--profile` > `XXLJOB_PROFILE` > `profiles.json` 的 `current` > `default` |
| `default` | 扁平 `%APPDATA%\xxljob\config.json` + `session.json` |
| 其它名字 | `profiles/<name>/config.json`、`session.json`、可选 `login.cred` |
| 密码 | 禁止写入任何 profile 的 `config.json` |

Windows 配置根：`%APPDATA%\xxljob\`；共享 `audit.jsonl`。

## 环境变量

- `XXLJOB_BASE_URL`（别名 `XXL_JOB_ADMIN_URL` / `XXL_JOB_ADMIN`）
- `XXLJOB_USERNAME` / `XXLJOB_PASSWORD`
- `XXLJOB_ACCESS_TOKEN`
- `XXLJOB_PROFILE` / `XXLJOB_AUTO_LOGIN` / global `--auto-login`/`--auto-renew` (**默认关**) `--auto-login`（`login.cred.auto_login` 也会开启）
- `XXLJOB_SESSION_PATH` / global `--session-path`（session 不必与 config 同目录；Windows 沙箱若目标为中完整性 `.tmp` 或默认 AppData，CLI 会回退到可写祖先或 CWD 下的 `.xxljob/session.json`）
- `XXLJOB_CLI_GITHUB_REPO`（自更新源覆盖）

## doctor / 审计 / skills / 自更新

```bash
xxljob doctor   # 含 can_auto_login / remembered
xxljob audit path
xxljob audit tail --n 20
xxljob skills list
xxljob skills list --check
xxljob skills read xxljob-shared
xxljob skills install
xxljob skills install --force
xxljob skills update
xxljob update --check
```

安装默认目标：`%USERPROFILE%\.agents\skills`（Unix：`~/.agents/skills`）。

## 认证入口

详见 [`../xxljob-auth/SKILL.md`](../xxljob-auth/SKILL.md)。快捷：

```bash
xxljob auth login --web
xxljob auth status --probe
```