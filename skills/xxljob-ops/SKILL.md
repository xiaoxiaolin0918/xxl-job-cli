---
name: xxljob-ops
version: 0.3.1
description: "xxljob glue/registry/chart/audit/update: GLUE get/save, registry list/remove, dashboard chart info, audit tail, self-update. High-risk writes need --yes."
metadata:
  requires:
    bins: ["xxljob"]
  cliHelp: "xxljob --help"
---

# ops（GLUE / 注册 / 报表 / 审计 / 更新）

开始前先读 [`../xxljob-shared/SKILL.md`](../xxljob-shared/SKILL.md)。

## glue

| Command | Risk |
|---------|------|
| `glue get` | read |
| `glue save` | high-risk-write |

别名：`glue` = `jobcode`。

## registry

| Command | Risk |
|---------|------|
| `registry list` | read |
| `registry remove` | high-risk-write |

## chart

别名：`chart` = `dashboard` = `report`。

```bash
xxljob chart info
```

## audit / update

```bash
xxljob audit path
xxljob audit tail --n 50
xxljob update --check
xxljob update --yes
```

尚无 GitHub Release 时 `update --check` 可能 404——属预期。