# Profiles and audit (xxljob 0.2)

## Profiles

- Default profile: `%APPDATA%\xxljob\config.json` + `session.json` (v0.1 flat layout).
- Named: `%APPDATA%\xxljob\profiles\<name>\config.json` + `session.json`.
- Override session only: `--session-path` / `XXLJOB_SESSION_PATH` (does not move config or `login.cred`).
- On Windows, a Low-integrity sandbox cannot write a Medium-integrity folder (No-Write-Up). Do not place `session.json` under a `.tmp` (or similar) directory created by a normal process when running inside a sandbox; use a directory created by that sandbox under a Low-integrity workspace root. `%APPDATA%\xxljob` is usually Medium as well.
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
