# 贪吃蛇演示任务 — 复制用提示词

将下方 **「提示词正文」** 复制到 TUI（**Enter** 发送；需换行用 **Ctrl+Enter**）。  
也可只发一行：`read_file 读取 deliverables/snake-task-prompt.md，按文件中「提示词正文」完整执行贪吃蛇任务。`

权限弹窗（`write_file` / `edit_file` / `run_shell`）请选择 **Y** 允许执行。

---

## 提示词正文（从这里开始复制）

```
请在本仓库内完成一个可玩的「贪吃蛇」小游戏，作为 Code Agent 端到端能力演示。你必须主动使用工具完成任务，不要只给代码让我自己粘贴。

## 目标

在 `deliverables/snake/` 目录下实现一个**可在浏览器中运行**的贪吃蛇游戏（HTML5 Canvas + JavaScript，单页或少量静态文件，不要 npm/webpack 构建链）。完成后我能双击或用浏览器打开 `deliverables/snake/index.html` 直接玩。

## 必须使用的工具（逐项覆盖命题能力）

请按合理顺序自主规划，但确保以下工具都被实际调用至少一次：

1. **list_dir** — 查看仓库根目录或 `deliverables/` 现状
2. **read_file** — 阅读 `README.md` 或 `deliverables/README.md`，了解项目约定
3. **glob** — 查找是否已有 `deliverables/snake/**` 或 `*.html` 文件
4. **grep** — 在 `internal/tools` 或文档中搜索与工具/权限相关的说明（证明会搜代码）
5. **write_file** — 创建游戏文件（至少 `index.html`；可增加 `style.css`、`game.js`、`README.md`）
6. **edit_file** — 若自测发现问题，用 edit_file 修复（至少尝试一次；若一次写对可微调 README）
7. **run_shell** — 运行验证命令，确认文件存在且内容合理（见下方「验证命令」）

## 游戏功能要求

- 画布内显示蛇、食物、当前分数
- 方向键或 WASD 控制移动；撞墙或撞自身游戏结束
- 吃到食物变长、分数 +1、食物随机重生
- 游戏结束后按 R 或点击按钮可重新开始
- 页面标题与简短操作说明（中文即可）
- 代码整洁，注释适量；在 `deliverables/snake/README.md` 写玩法与文件说明

## 验证命令（run_shell，按当前 OS 选一种）

执行前说明你要跑哪条命令。工作目录为仓库根目录。

- Windows: `dir deliverables\snake` 并检查 `index.html` 存在；可选 `findstr /i "<html" deliverables\snake\index.html`
- macOS/Linux: `ls -la deliverables/snake` 并 `head -n 5 deliverables/snake/index.html`

若命令报错，根据输出用 edit_file 修复后重试。

## 输出要求

全部完成后，用简短中文总结：

1. 创建了哪些文件（路径列表）
2. 各工具调用概况（list_dir / read_file / grep / write_file / edit_file / run_shell）
3. 如何在浏览器打开并游玩
4. 若某步权限被拒绝请说明影响

不要修改 `internal/` 下 Agent 核心代码；仅改动 `deliverables/snake/` 及必要时 `deliverables/` 下的说明文件。
```

---

## 提示词正文（复制到这里结束）

---

## 发送后建议操作

1. 权限弹窗：写入/Shell 类操作选 **Y**
2. 多轮工具执行时可用 **PgUp/PgDn** 查看历史 Turn
3. 任务结束后输入 **`/status`** 查看 session / turn
4. 用浏览器打开 `deliverables/snake/index.html` 试玩
5. 按 [screenshots/README.md](screenshots/README.md) 截图清单保存 PNG 到 `deliverables/screenshots/`（当前已收录 7 张，6/6 必拍）

## 预期产出

```
deliverables/snake/
  index.html      # 主页面（必需）
  game.js         # 可选拆分
  style.css       # 可选拆分
  README.md       # 玩法说明
```

## 与命题的对应关系

| 命题能力 | 本任务如何体现 |
|----------|----------------|
| Agent Loop 多轮推理 | 读目录 → 写代码 → Shell 验证 → 修复 |
| 读文件 / 搜代码 | read_file、grep、glob |
| 改文件 | write_file、edit_file |
| 执行命令 | run_shell 验证产物 |
| 权限确认 | write_file / edit_file / run_shell 均会弹窗 |
| TUI 展示 | 工具卡片、流式回复、Permission、done 行 |
| 可运行验证产物 | 浏览器可玩的 snake |
