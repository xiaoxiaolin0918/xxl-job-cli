---
name: xxljob-executor
version: 0.3.1
description: "xxljob executor (jobgroup) ops: list/get/save/update/remove. Aliases: group, jobgroup. Mutations need --yes or --dry-run."
metadata:
  requires:
    bins: ["xxljob"]
  cliHelp: "xxljob executor --help"
---

# executor（执行器 / 任务组）

开始前先读 [`../xxljob-shared/SKILL.md`](../xxljob-shared/SKILL.md)。

别名：`executor` = `group` = `jobgroup`。

## Commands

| Command | Risk | Notes |
|---------|------|-------|
| `executor list` | read | `--appname` / `--title` |
| `executor get` | read | `--id` |
| `executor save` | high-risk-write | 新建；`--appname` `--title`；`--address-type` 0=自动 1=手动 |
| `executor update` | high-risk-write | `--id` + 字段 |
| `executor remove` | high-risk-write | `--id`；确认无关联任务 |

```bash
xxljob executor list
xxljob executor get --id 1
xxljob executor save --appname demo-app --title "Demo" --address-type 0 --dry-run
xxljob executor update --id 1 --appname demo-app --title "Demo2" --yes
xxljob executor remove --id 1 --dry-run
```

注册节点见 [`../xxljob-ops/SKILL.md`](../xxljob-ops/SKILL.md) 的 `registry`。