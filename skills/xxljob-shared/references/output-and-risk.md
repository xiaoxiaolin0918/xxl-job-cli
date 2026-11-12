# xxljob 输出与风险门禁

## 成功信封（stdout，exit 0）

```json
{ "ok": true, "result": { } }
```

dry-run：

```json
{ "ok": true, "dry_run": true, "risk": "high-risk-write", "would": { "action": "..." }, "would_require": ["--yes"] }
```

## 失败信封（stderr，exit ≠ 0）

```json
{ "ok": false, "error": { "type": "cli|confirmation", "message": "...", "subtype": "confirmation_required", "hint": "...", "risk": "high-risk-write", "action": "..." } }
```

`error` **始终是对象**，不是 string。

## 风险

| Risk | 行为 |
|------|------|
| `read` | 直接执行 |
| `write` | 可执行；建议先 `--dry-run` |
| `high-risk-write` | 必须用户同意后加 `--yes`；禁止静默加 `--yes` |

缺 `--yes`：

- 进程 **exit 10**
- `error.subtype == "confirmation_required"`

Agent：识别 confirmation_required → 向用户展示 action/风险 → 同意后再带 `--yes` 重试。

## 脱敏

禁止打印/写入报告：密码、Access-Token、Cookie 值、`login.cred` 明文。只用 `has_session` / `cookie_path` / `remembered` 等元数据。