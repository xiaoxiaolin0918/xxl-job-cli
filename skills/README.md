# xxljob skills

Trae-style agent skills for **xxljob** (XXL-JOB Admin ops CLI).

| Skill | Role |
|-------|------|
| `xxljob-shared` | 配置 / profile / 信封 / 门禁 / skills / doctor |
| `xxljob-auth` | 登录（含 `--web`）/ 会话 / 记住登录 |
| `xxljob-job` | 任务 CRUD / 触发 / 启停 |
| `xxljob-executor` | 执行器（jobgroup） |
| `xxljob-log` | 调度日志 list/cat/kill/clear |
| `xxljob-ops` | GLUE / registry / chart / audit / update |

```powershell
xxljob skills list
xxljob skills read xxljob-shared
xxljob skills install
xxljob skills install --force
xxljob skills update
```

安装目标默认：`%USERPROFILE%\.agents\skills\`。