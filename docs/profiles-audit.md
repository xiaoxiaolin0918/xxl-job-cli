# Profiles and audit (xxljob 0.2)

## Profiles

- Default profile: `%APPDATA%\xxljob\config.json` + `session.json` (v0.1 flat layout).
- Named: `%APPDATA%\xxljob\profiles\<name>\config.json` + `session.json`.
- Override session only: `--session-path` / `XXLJOB_SESSION_PATH` (does not move config or `login.cred`).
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
