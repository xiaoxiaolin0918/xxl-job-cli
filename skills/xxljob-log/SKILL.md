---
name: xxljob-log
version: 0.3.1
description: "xxljob job log ops: list/cat/kill/clear. Aliases: joblog. kill/clear are high-risk and need --yes."
metadata:
  requires:
    bins: ["xxljob"]
  cliHelp: "xxljob log --help"
---

# log（调度日志）

开始前先读 [`../xxljob-shared/SKILL.md`](../xxljob-shared/SKILL.md)。

别名：`log` = `joblog`。

## Commands

| Command | Risk | Notes |
|---------|------|-------|
| `log list` | read | `--job-group` / `--job-id` / `--log-status` / `--filter-time` |
| `log cat` | read | `--log-id`；`--from-line` |
| `log kill` | high-risk-write | `--id`（日志 id） |
| `log clear` | high-risk-write | `--type` 1..9（同 Admin UI）；`--job-group` / `--job-id` |

```bash
xxljob log list --job-id 1 --length 20
xxljob log cat --log-id 1001
xxljob log kill --id 1001 --dry-run
xxljob log clear --job-group 1 --job-id 0 --type 1 --dry-run
```

## Failure strategy

| Case | Action |
|------|--------|
| exit 10 | 等用户确认后再 `--yes` |
| cat 空 | 核对 log-id；任务可能尚未写出日志 |