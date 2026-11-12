# AGENTS — xxljob

- Envelope: ok-json on stdout/stderr; high-risk missing `--yes` → exit 10.
- Never commit or print passwords, tokens, or cookie values; audit redacts secrets.
- Remembered login uses `internal/credstore` (Windows=DPAPI; other=AES-GCM + `login.key`); never plaintext in config.json. Opt-in via `--remember` / `--store-password` / web checkbox (**default off**). Auto-renew via `--auto-login` / `--auto-renew` / `XXLJOB_AUTO_LOGIN` / `login.cred.auto_login` (**default off**). `auth logout` clears session only; `--forget` also clears `login.cred`. `doctor` exposes `can_auto_login`.
- OpenAPI mapping: `docs/openapi.md` (Admin 2.4.x form controllers).
- Do not edit `cli-manager` registry.json; self-report via `cli.manifest.json`.
- Do not push/PR unless the user asks.
- Skills: skills/xxljob-*; install with xxljob skills install → %USERPROFILE%\.agents\skills\.
