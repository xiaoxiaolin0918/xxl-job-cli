---
name: xxljob-job
version: 0.3.1
description: "xxljob job ops: list/add/update/remove/trigger/start/stop/next-trigger-time. High-risk writes need --yes (exit 10). Prefer --dry-run first."
metadata:
  requires:
    bins: ["xxljob"]
  cliHelp: "xxljob job --help"
---

# job（任务）

开始前先读 [`../xxljob-shared/SKILL.md`](../xxljob-shared/SKILL.md)。鉴权见 [`../xxljob-auth/SKILL.md`](../xxljob-auth/SKILL.md)。

## Use when

- 查任务、手动触发、启停调度
- 增删改任务定义（用户明确要求时）

## Do NOT

- 对生产任务静默 `--yes`
- 未经确认 `remove` / `trigger` / `stop`

## Commands

| Command | Risk | Notes |
|---------|------|-------|
| `job list` | read | `--job-group` / `--trigger-status` / `--job-desc` / `--handler` / `--author` |
| `job next-trigger-time` | read | 预览下次触发 |
| `job add` / `job update` | high-risk-write | 需 `--yes` 或 `--dry-run` |
| `job remove` | high-risk-write | `--id` |
| `job trigger` | high-risk-write | `--id`；可选 `--executor-param` / `--address-list` |
| `job start` / `job stop` | high-risk-write | `--id` |

```bash
xxljob job list --length 50
xxljob job list --job-group 1 --trigger-status 1
xxljob job trigger --id 1 --dry-run
xxljob job trigger --id 1 --yes
xxljob job start --id 1 --dry-run
xxljob job stop --id 1 --yes
xxljob job add --job-group 1 --job-desc demo --author cli --schedule-conf "0 0 * * * ?" --handler demoHandler --dry-run
xxljob job remove --id 1 --dry-run
```

## Failure strategy

| Case | Action |
|------|--------|
| exit 10 | 展示 dry-run / action；等用户同意后加 `--yes` |
| 未登录 | 走 auth skill |
| Admin 业务 code≠200 | 读 `result`/`error` 原文；勿盲目重试写操作 |