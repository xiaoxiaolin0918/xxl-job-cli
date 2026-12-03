# xxljob — XXL-JOB Admin ops CLI

Thin Go CLI around XXL-JOB Admin classic form OpenAPI.

## Install (Windows)

From this repo:

```powershell
cd D:\work\ops\xxl-job-cli
.\install.ps1
```

What it does:

1. `go build -o xxljob.exe .`
2. Copies `xxljob.exe` (+ `skills/xxljob-*`) to `%USERPROFILE%\.local\bin`
3. Ensures `.local\bin` (and optionally the repo root) are on the **user PATH**
4. Runs `xxljob skills install --force` → `%USERPROFILE%\.agents\skills\`

Manual:

```bat
cd D:\work\ops\xxl-job-cli
go build -o xxljob.exe .
xxljob skills install --force
```

Bin name: `xxljob` (see `cli.manifest.json`). Version **0.3.6**.

## Skills (agent companions)

Bundled Trae-style skills under `skills/`:

| Skill | Role |
|-------|------|
| `xxljob-shared` | config / profile / envelope / gates / doctor |
| `xxljob-auth` | login (`--web` / `--remember`) / status |
| `xxljob-job` | job list/add/update/remove/trigger/start/stop |
| `xxljob-executor` | executor (jobgroup) |
| `xxljob-log` | job log list/cat/kill/clear |
| `xxljob-ops` | glue / registry / chart / audit / update |

```powershell
xxljob skills list
xxljob skills list --check
xxljob skills read xxljob-shared
xxljob skills install
xxljob skills update
```

See `docs/skills.md`.

## Config layout

Windows default root: `%APPDATA%\xxljob\`

| Path | Purpose |
|------|---------|
| `config.json` | default profile (no password/token) |
| `session.json` | Admin cookie |
| `login.cred` | encrypted remembered password (DPAPI / aes-local) |
| `profiles.json` | `{ "current": "lab" }` |
| `profiles/<name>/` | named profile config/session/cred |
| `audit.jsonl` | local audit (secrets redacted) |

## Commands (0.3.6)

- `doctor`
- `auth login [--web] [--web-timeout] [--remember|--store-password]` / `logout` (session only; `--forget` also clears `login.cred`) / `status [--probe]`
- `config show|set` / `config profile …`
- `job list|add|update|remove|trigger|start|stop|next-trigger-time`
- `executor` (`group`) `list|get|save|update|remove`
- `log` (`joblog`) `list|cat|kill|clear`
- `chart info`
- `glue get|save`
- `registry list|remove`
- `audit path|tail`
- `skills list|read|path|install|update`
- `update [--check|--yes]`
- `--version` ok-json

Gates: `--dry-run` previews; high-risk writes need `--yes` or exit **10**.

See `docs/openapi.md` and `docs/commands.md`.

## Env

- `XXLJOB_BASE_URL` (aliases: `XXL_JOB_ADMIN_URL`, `XXL_JOB_ADMIN`)
- `XXLJOB_USERNAME` / `XXLJOB_PASSWORD`
- `XXLJOB_ACCESS_TOKEN`
- `XXLJOB_PROFILE` / `XXLJOB_AUTO_LOGIN` (or global `--auto-login` / `--auto-renew`; also on when `login.cred` has `auto_login`; **default off**)
- `XXLJOB_SESSION_PATH` (or global `--session-path`) to keep `session.json` off the config directory
- `XXLJOB_CLI_GITHUB_REPO` (update source override)

## Windows sandbox / integrity

A Low-integrity sandbox or Agent cannot write into a Medium-integrity directory (Windows No-Write-Up). That often happens when `--session-path` or `--config` points at a folder created by a normal process, such as a workspace `.tmp` directory, even if the workspace root itself is labeled Low. The default `%APPDATA%\xxljob` is typically Medium too.

This is not a failed Admin login. When the resolved session path is blocked, the CLI deterministically writes `<writable-root>/.xxljob/session.json` instead, where `<writable-root>` is the nearest ancestor directory the current process can write, or the process CWD (often the Low-integrity workspace root) if no ancestor qualifies. Later commands use the same rule, so a session saved this way can be read again. The success output (CLI and the web page) names the requested path and the path actually used. If no writable root is found, the existing integrity/ACL error is returned; the CLI does not write to a random directory. A session path that is already writable is left unchanged.

The fallback `.xxljob/` directory gets a `.gitignore` that ignores its contents (`*` and `!.gitignore`). Add `.xxljob/` to the workspace `.gitignore` as well so a session is not committed.

`config.json` and `login.cred` can hit the same restriction. `login.cred` follows the same fallback directory rule when the config directory is blocked, so `--remember` stays next to the redirected session when possible. A `--config` path you gave is still used for reading and is not auto-relocated; `config set` will fail clearly if that path is not writable. `doctor` may note a No-Write-Up mismatch or a successful fallback without failing the overall check.

Never commit passwords or tokens.