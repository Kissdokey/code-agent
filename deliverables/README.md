# 验证产物（deliverables）

本目录存放 Code Agent **端到端演示**的说明、提示词、截图与 Agent 生成的贪吃蛇游戏。

评审关注点：Agent 能否在真实环境中**读文件、搜代码、写文件、跑命令**，并在 TUI 中完成权限确认与多轮 Loop，最终产出**可交互的贪吃蛇**。

---

## 一、推荐演示流程（贪吃蛇任务）

### 1. 启动 Agent

在**仓库根目录**：

```bash
cp .env.example .env    # 已配置则跳过
go build -mod=vendor -o bin/code-agent ./cmd/code-agent
./bin/code-agent
```

Windows 见根目录 [README.md](../README.md)「支持平台」。

### 2. 发送任务提示词

打开 **[snake-task-prompt.md](snake-task-prompt.md)**，复制其中 **「提示词正文」** 整段，粘贴到 TUI 输入框发送。

### 3. 权限与交互

| 操作 | 你的动作 |
|------|----------|
| `write_file` / `edit_file` / `run_shell` | TUI 底栏 Permission 提示时按 **Y** 允许（演示拒绝可另开一轮按 **N**） |
| 查看工具详情 | **Ctrl+O** 展开/折叠工具结果 |
| 滚动历史 | **PgUp / PgDn** |
| 查看状态 | 任务完成后输入 **`/status`** |

### 4. 验证游戏

Agent 完成后，用浏览器打开：

```
deliverables/snake/index.html
```

应能：方向键/WASD 移动、吃食物加分、撞墙/撞身 Game Over、可重新开始。

### 5. 保存截图

按 [screenshots/README.md](screenshots/README.md) 清单截图，保存到 **`deliverables/screenshots/`**。

> **说明**：Agent 运行在终端 TUI 中，AI 无法替你截取 TUI 画面；**截图需你在本机手动完成**（约 6–8 张，见下表）。

---

## 二、关键截图清单

当前 `deliverables/screenshots/` 已收录 **7 张**：

| # | 文件名 | 状态 | 内容 |
|---|--------|------|------|
| 1 | `screenshot-01-tui-task-start.png` | ✅ 已收录 | 贪吃蛇任务提示词完整正文（TUI 输入区） |
| 2 | `screenshot-02-tools-readonly.png` | ✅ 已收录 | `list_dir` / `glob` / `read_file` / `grep` 探索工具链 |
| 3 | `screenshot-03-permission-write.png` | ✅ 已收录 | `write_file` 写入 `index.html` 的 Permission（Y/N） |
| 4 | `screenshot-04-tools-streaming.png` | ⬜ 可选补拍 | 流式回复 + 多轮工具调用（`02` 已部分覆盖） |
| 5 | `screenshot-05-permission-shell.png` | ✅ 已收录 | `run_shell` 验证命令的 Permission 确认 |
| 6 | `screenshot-06-task-done.png` | ✅ 已收录 | 完成总结：文件列表、工具概况、游玩说明 |
| 7 | `screenshot-07-snake-gameplay.png` | ✅ 已收录 | 浏览器中贪吃蛇实机（分数/蛇/食物可见） |
| 8 | `screenshot-08-status-command.png` | ✅ 已收录 | `/status` 输出 Session / Model / Turn |

详细说明见 [screenshots/README.md](screenshots/README.md)。

---

## 三、预期目录结构（Agent 完成后）

```
deliverables/
  README.md                 # 本文件
  snake-task-prompt.md      # 可复制提示词
  verify-agent.txt          # 早期工具链冒烟（可选）
  screenshots/              # 演示截图（已命名）
    README.md
    screenshot-01-tui-task-start.png
    screenshot-02-tools-readonly.png
    screenshot-03-permission-write.png
    screenshot-05-permission-shell.png
    screenshot-06-task-done.png
    screenshot-07-snake-gameplay.png
    screenshot-08-status-command.png
  snake/                    # Agent 生成
    index.html
    README.md
    （可选 game.js / style.css）
```

---

## 四、命题能力覆盖（本演示）

| 命题要求 | 本任务如何体现 |
|----------|----------------|
| TUI 展示输入/回复/工具/权限/状态 | 全程在 TUI 完成；截图 02–06、08 |
| Agent Loop | 多轮工具 → 结果回传 → 继续写码/验证 |
| 读文件、搜索代码 | read_file、grep、glob、list_dir |
| 修改文件 | write_file、edit_file |
| 执行测试/命令 | run_shell 验证 snake 目录与 HTML |
| 权限确认 | 写入与 Shell 时的 Y/N（截图 03、05） |
| 可运行验证产物 | 浏览器贪吃蛇（截图 07） |
| 自动化测试（仓库级） | `go test -mod=vendor ./...`（见 [TEST_MATRIX.md](../docs/TEST_MATRIX.md)） |

---

## 五、补充：轻量冒烟任务（可选）

若需快速验证工具链（不含贪吃蛇），可用：

```
请按顺序完成：
1) list_dir 查看 deliverables 目录
2) read_file 读取 deliverables/README.md
3) grep 在 internal/session 搜索 Session ID 格式
4) write_file 创建 deliverables/verify-agent.txt（三行说明）
每步完成后简短说明。
```

产出：`verify-agent.txt`（本地生成，可选提交）。

---

## 六、相关文档

- 构建与平台：[README.md](../README.md)
- 命题符合性：[docs/REQUIREMENTS.md](../docs/REQUIREMENTS.md)
- 测试矩阵：[docs/TEST_MATRIX.md](../docs/TEST_MATRIX.md)
