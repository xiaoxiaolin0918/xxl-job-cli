# xxljob skills

Agent companion markdown (Trae / `.agents/skills` layout).

## Bundled

| Dir | Version | When |
|-----|---------|------|
| `xxljob-shared` | 0.3.1 | 任何 xxljob 操作前先读 |
| `xxljob-auth` | 0.3.1 | 登录 / 会话 / 记住密码 |
| `xxljob-job` | 0.3.1 | 任务管理与触发 |
| `xxljob-executor` | 0.3.1 | 执行器组 |
| `xxljob-log` | 0.3.1 | 调度日志 |
| `xxljob-ops` | 0.3.1 | GLUE / registry / chart / audit / update |

## Install targets

| Target | How |
|--------|-----|
| `%USERPROFILE%\.agents\skills\xxljob-*` | `xxljob skills install` / `skills update` |
| `%USERPROFILE%\.local\bin\skills\xxljob-*` | `install.ps1`（与二进制同旁，供 `skills list` 发现） |
| 仓内 `skills/` | 源码真相 |

```powershell
xxljob skills list --check
xxljob skills install --force
xxljob skills update
```

`cli.manifest.json` 字段：`"skills": "skills"`。