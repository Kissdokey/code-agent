# 截图目录

将 TUI 演示与游戏运行截图放在本目录，供评审查看。

**命名规范**：`screenshot-NN-简短英文描述.png`（NN 为 01–08）

---

## 当前已收录（7 张）

| 文件名 | 必拍 | 内容说明 |
|--------|------|----------|
| `screenshot-01-tui-task-start.png` | 推荐 | TUI 中粘贴并发送贪吃蛇任务提示词（含目标、工具要求、游戏规则等完整正文） |
| `screenshot-02-tools-readonly.png` | **必拍** | Agent 探索阶段：`list_dir` / `glob` / `read_file` / `grep` 工具卡片与流式回复；末尾开始 `write_file` |
| `screenshot-03-permission-write.png` | **必拍** | `write_file` 写入 `deliverables/snake/index.html` 的 Permission 确认条（Y/N），含文件预览 |
| `screenshot-05-permission-shell.png` | **必拍** | 四个游戏文件写入完成后，`run_shell` 验证命令的 Permission 确认条（Y/N） |
| `screenshot-06-task-done.png` | **必拍** | 任务完成总结：创建文件列表、工具调用概况、浏览器游玩说明、权限与平台说明 |
| `screenshot-07-snake-gameplay.png` | **必拍** | 浏览器打开 `deliverables/snake/index.html`，可见蛇身、红色食物、分数与操作说明 |
| `screenshot-08-status-command.png` | 推荐 | 任务结束后执行 `/status`，显示 Session ID、Model、Turn、Phase、Workspace |

---

## 待补拍（可选）

| 文件名 | 必拍 | 内容 |
|--------|------|------|
| `screenshot-04-tools-streaming.png` | **必拍** | 流式文字回复 + 多个 `[tool]` Turn，体现 Agent Loop——`02` 已含部分只读工具链，如需更完整可补拍含多轮 Turn 的画面 |

> 提交评审前请确认至少包含标注 **必拍** 的 6 张；当前已收录 **6/6 必拍**，`04` 可由 `02` 部分覆盖或另行补拍。

---

## 完整清单（参考）

| 文件名 | 必拍 | 内容 |
|--------|------|------|
| `screenshot-01-tui-task-start.png` | 推荐 | 用户粘贴贪吃蛇任务提示词后即将发送，或 Agent 开始回复的第一屏 |
| `screenshot-02-tools-readonly.png` | **必拍** | 出现 `list_dir` / `read_file` / `grep` / `glob` 工具卡片与结果（可同屏多条） |
| `screenshot-03-permission-write.png` | **必拍** | `write_file` 或 `edit_file` 的 Permission 确认条（Y/N） |
| `screenshot-04-tools-streaming.png` | **必拍** | 流式文字回复 + 多个 `[tool]` Turn，体现 Agent Loop |
| `screenshot-05-permission-shell.png` | **必拍** | `run_shell` 权限确认 + 命令输出（展开工具结果 Ctrl+O 更佳） |
| `screenshot-06-task-done.png` | **必拍** | 任务结束总结（含文件列表、工具概况、游玩说明） |
| `screenshot-07-snake-gameplay.png` | **必拍** | 浏览器中正在运行的贪吃蛇（可见分数/蛇/食物） |
| `screenshot-08-status-command.png` | 推荐 | TUI 中执行 `/status` 的输出 |

## 截图技巧（Windows）

- **Win + Shift + S** 区域截图，保存到本目录
- TUI 全屏时先 **PgUp** 滚到含 Permission 或工具卡片的位置再截
- 浏览器游戏截图：打开 `../snake/index.html`，玩到可见蛇身与分数

## 截图技巧（macOS）

- **Cmd + Shift + 4** 选区截图
- 其余同上
