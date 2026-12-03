# Profiles and audit (xxljob 0.2)

## Profiles

- Default profile: `%APPDATA%\xxljob\config.json` + `session.json` (v0.1 flat layout).
- Named: `%APPDATA%\xxljob\profiles\<name>\config.json` + `session.json`.
- Override session only: `--session-path` / `XXLJOB_SESSION_PATH` (does not move config or `login.cred`).
- On Windows, a Low-integrity sandbox cannot write a Medium-integrity folder (No-Write-Up), including a `.tmp` created by a normal process and usually `%APPDATA%\xxljob`. The CLI then writes `<writable-ancestor-or-CWD>/.xxljob/session.json`, reports the new path, and later commands resolve the same fallback. A writable `--session-path` is unchanged. Add `.xxljob/` to the workspace `.gitignore`. `login.cred` uses the same fallback directory when the config dir is blocked; a `--config` path you supplied is not auto-relocated.
- Pointer: `%APPDATA%\xxljob\profiles.json` → `{ "current": "lab" }`.
- Select: `--profile` > `XXLJOB_PROFILE` > `profiles.json` current > `default`.

Commands: `config profile list|show|use|set`.

## Audit

- File: `%APPDATA%\xxljob\audit.jsonl` (shared across profiles).
- Fields: time, profile, risk, argv (redacted), exit, ok, command, error (redacted).
- Never stores password / cookie / token plaintext.
- Read: `xxljob audit path`, `xxljob audit tail -n 20`.

## Web login

`xxljob auth login --web` — loopback HTTP form on 127.0.0.1 only; Accept-Language zh/en.
