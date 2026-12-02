# xxljob 命令面（0.3.5）

## 全局

- `--base-url` / `XXLJOB_BASE_URL`
- `--profile` / `XXLJOB_PROFILE`
- `--config` 覆盖 config.json（默认 session 同目录）
- `--session-path` / `XXLJOB_SESSION_PATH` 覆盖 session.json（可与 config 分开放）
- `--format json|pretty`
- `--dry-run` / `--yes`（高风险写缺 `--yes` → exit **10**）
- `--auto-login` / `--auto-renew` / `XXLJOB_AUTO_LOGIN=1`（**默认关**；或 `login.cred` 的 `auto_login` 偏好为真时开启）

## 命令树

```
xxljob
  doctor
  auth login [--web] [--web-timeout 2m] [--remember|--store-password] | logout [--forget|--clear-password] | status [--probe]
  config show|set | config profile list|show|use|set
  job list|add|update|remove|trigger|start|stop|next-trigger-time
  executor|group|jobgroup list|get|save|update|remove
  log|joblog list|cat|kill|clear
  chart|dashboard|report info
  glue|jobcode get|save
  registry list|remove
  audit path|tail
  skills list|read|path|install|update
  update [--check|--yes]
  version / --version
```

## 记住登录 / 续期（基线 §3）

- `auth login --remember`（别名 `--store-password`）或 web 表单勾选「记住」→ `%APPDATA%\xxljob\login.cred`（Windows=DPAPI；其它=AES-GCM + `login.key`）。**默认关**。
- `auth login --web` 可用 `--web-timeout`（默认 120s，最长 10m）。Admin `/login` 成功但本地 `session.json` 写失败时，按 **session 持久化失败** 报错（不是 “Login failed”），信封含 `session_path` 与 ACL / `--session-path` 提示。
- Windows 沙箱 / 低完整性进程（Agent）若把 session 写到由普通进程创建的中完整性目录（例如工作区里的 `.tmp`，或默认 `%APPDATA%\xxljob`），会因 No-Write-Up 在创建 `.session.json.*.tmp` 时得到 `Access is denied`。这不是登录失败。此时 CLI 会确定性地改写到「最近一个当前进程可写的祖先目录，或进程 CWD」下的 `.xxljob/session.json`，成功时（CLI 与网页）会说明原路径和实际路径；后续命令用同一规则解析，以便读到刚写入的 session。目标路径本身可写则不改。若找不到可写根目录，仍返回完整性/ACL 错误，不会写到随机目录。回退目录会写入只忽略内容的 `.gitignore`（`*` 与 `!.gitignore`）；建议工作区也忽略 `.xxljob/`。`login.cred` 在配置目录同样被挡住时走同一回退目录；明确给出的 `--config` 仍用于读取，不会自动改写，写失败会单独说明（不是登录失败）。`doctor` 可能提示完整性不匹配或已回退，但不会因此把整体检查判失败。
- **禁止**明文写入 `config.json` / profile；加载旧明文会剥离并写回干净文件。
- `auth logout`：**默认只清 session**；`--forget`（别名 `--clear-password`）才双清 session + `login.cred`（及 `login.key`）。
- 写路径遇登录页/401：若已开 `--auto-login` / 环境变量 / `login.cred.auto_login`，**只静默重登一次**后重放；失败 exit 1（勿占 exit 10）。
- `doctor` 输出含 **`can_auto_login`**（以及 `remembered` 对象）。

## 自更新

```
xxljob update --check
xxljob update --yes
```

来源：GitHub Releases `xiaoxiaolin0918/xxl-job-cli`（可用 `XXLJOB_CLI_GITHUB_REPO` 覆盖）。尚无 Release 时 `--check` 会报 HTTP 错误——属预期，直到发布资产。
