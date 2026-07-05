# 验证产物

本目录存放 Agent **端到端验证**的说明与产出物。

## 演示任务：工具 + Loop + 权限（已执行）

在 TUI 或 CLI 中运行以下任务，验证完整 Agent 能力：

```
请按顺序完成：
1) list_dir 查看 deliverables 目录
2) read_file 读取 deliverables/README.md
3) grep 在 internal/session 搜索 Session ID 格式
4) write_file 创建 deliverables/verify-agent.txt（三行内容）
每步完成后简短说明。
```

### 预期结果

- [x] 多次 `[tool]` 调用与 `[tool result]`
- [x] `--- done (N turns) ---` 且 N ≥ 2
- [x] `write_file` 出现权限确认（TUI：Y/N）
- [x] 生成 `verify-agent.txt`

### 产出

| 文件 | 说明 |
|------|------|
| `verify-agent.txt` | Agent 写入的验证文件（本地生成，可不提交） |

### 截图（评审时可附）

建议在 TUI 中截取：

1. 工具卡片与流式回复
2. Permission 确认框
3. `/status` 输出

将截图命名为 `screenshot-*.png` 置于本目录（可选）。

## 构建与运行

见项目根 [README.md](../README.md) 与 [docs/REQUIREMENTS.md](../docs/REQUIREMENTS.md)。
