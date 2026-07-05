# Code Agent 开发进度清单

> 协作模式：每阶段 **范围梳理 → 方案确认 → 实现 → 测试验证** 后再进入下一阶段。

## 已确认决策（2026-07-05）

| 项 | 决策 |
|----|------|
| 语言 | Go |
| TUI 形态 | A — 单屏滚动（对话 + 工具折叠/摘要） |
| 权限 UX | 模态确认 y/n |
| 工具 | 严格 6 个：list_dir / read_file / glob / grep / write_file / edit_file / shell（共 7？需 Phase 4 确认命名）→ 按题目：目录浏览、文件读取、文件匹配、内容搜索、文件写入、文件编辑、Shell 执行 |
| 项目命名 | 二进制 `code-agent`；Go module `codeagent.local/agent` |
| 配置格式 | TOML |
| API Key | 环境变量 `CODE_AGENT_API_KEY` |
| Provider 首版 | OpenAI 兼容 |
| 默认模型 | `ali/qwen3.7-max` |
| CodingPlan Base URL | OpenAI: `https://ai-kas.kso.net/codeplan/v1`；Anthropic: `https://ai-kas.kso.net/codeplan/anthropic` |
| 可用模型 | moonshot/kimi-k2.5, deepseek/deepseek-v4-pro, xiaomi/mimo-v2.5-pro, ali/qwen3.7-max, deepseek/deepseek-v4-flash, zhipu/glm-5, zhipu/glm-5.2 |

## 阶段总览

| 阶段 | 名称 | 状态 | 讨论 | 设计 | 实现 | 验证 |
|------|------|------|------|------|------|------|
| P0 | 脚手架与工程约定 | ✅ 完成 | ☑ | ☑ | ☑ | ☑ |
| P1 | 配置系统 | ✅ 完成 | ☑ | ☑ | ☑ | ☑ |
| P2 | 会话模型 + Provider 抽象 + Mock | ✅ 完成 | ☑ | ☑ | ☑ | ☑ |
| P3 | Agent Loop（Mock 驱动） | ✅ 完成 | ☑ | ☑ | ☑ | ☑ |
| P4 | 工具系统（仓库操作 6 类） | ✅ 完成 | ☑ | ☑ | ☑ | ☑ |
| P5 | 权限门控 | ✅ 完成 | ☑ | ☑ | ☑ | ☑ |
| P6 | CodingPlan Provider（真实 LLM） | ✅ 完成 | ☑ | ☑ | ☑ | ☑ |
| P7 | TUI 单屏界面 | ✅ 完成 | ☑ | ☑ | ☑ | ☑ |
| P8 | 内置命令 | ✅ 完成 | ☑ | ☑ | ☑ | ☑ |
| P9 | 测试矩阵 + 交付产物 | ✅ 完成 | ☑ | ☑ | ☑ | ☑ |

---

## P0 — 脚手架与工程约定

**目标**：可编译的空工程、目录约定、协作日志、交付目录就绪。

**本阶段讨论点**（已全部确认）：
- [x] Go module：`codeagent.local/agent`（本地模块，无 GitHub 依赖）
- [x] 配置格式：TOML（CLI 工具常用，段落清晰、无 YAML 缩进坑）
- [x] 用户级 / 项目级路径见 P1 设计
- [x] API Key：`CODE_AGENT_API_KEY`，不入库
- [x] Provider：OpenAI 兼容；默认模型 `ali/qwen3.7-max`

**验收**：✅ 目录齐全；`.ai_history/logs/` 有记录；`go build ./cmd/code-agent` 通过。

---

## P1 — 配置系统

**目标**：用户级 + 项目级配置加载，项目优先；覆盖 provider / model / base_url / timeout / max_turns；API Key 不暴露。

**讨论点（已全部确认并实现）**：
- [x] 配置 schema 与默认值
- [x] 环境变量 `CODE_AGENT_API_KEY`
- [x] 校验与错误提示
- [x] `Redacted()` 脱敏

**验收**：✅ `internal/config` 实现；9 项单测（含优先级、缺 Key、脱敏、子目录找项目配置）。

---

## P2 — 会话模型 + Provider 抽象 + Mock

**目标**：多轮消息历史（user / assistant / tool / error / permission_denied）；Provider interface；Mock 可模拟 tool_calls。

**讨论点**：
- [x] Message 类型：单一 Message + Role 枚举
- [x] 多轮上下文：Session + ForProvider()，P3 Loop 消费
- [x] Session ID：S2（时间戳 + 12 hex）
- [x] error/denied 默认送入 LLM（映射为 user 文本）
- [x] Mock 脚本序列 + ChatStream

**验收**：✅ session 9 项 + mock 6 项单测 PASS。

---

## P3 — Agent Loop（Mock 驱动）

**目标**：完整「模型决策 → 工具调用 → 结果回传 → 继续推理」；max_turns 终止；错误进会话。

**讨论点**：
- [x] 串行 tool_calls；Provider 调用计 turn
- [x] 错误/拒绝进 session 并继续 Loop
- [x] ChatStream + Observer
- [x] PermissionGate 只读自动 / guarded 走 Approver

**验收**：✅ `internal/agent` 10 项单测 PASS（含 read_file 闭环、拒绝、max_turns）。

---

## P4 — 工具系统

**目标**：结构化工具暴露给模型；清晰 input/output/error。

| 工具 | 权限 | 说明 |
|------|------|------|
| list_dir | 只读 | 目录浏览 |
| read_file | 只读 | 文件读取 |
| glob | 只读 | 文件匹配 |
| grep | 只读 | 内容搜索 |
| write_file | 需确认 | 文件写入 |
| edit_file | 需确认 | 文件编辑 |
| run_shell | 需确认 | Shell 命令（命名待确认） |

**讨论点**（用户确认「按草案实现」）：
- [x] workspace 路径 + 防逃逸（`toolutil`）
- [x] 7 工具 + Registry 实现 `agent.Executor`
- [x] edit_file search_replace；grep regexp Walk；glob filepath.Glob
- [x] 输出/超时上限

**验收**：✅ tools 11 项 + agent Registry 集成测 PASS。

---

## P5 — 权限门控

**目标**：只读自动执行；写/编辑/shell 必须 y/n；拒绝结果进入会话，Agent 可继续。

**讨论点**（用户确认后实现）：
- [x] `internal/permission` 包
- [x] 格式化提示 + CLI `[Y/n]` 默认允许
- [x] PendingApprover（P7 预留）
- [x] 部分拒绝集成测 `TestRunPartialDeny`

**验收**：✅ permission 9 项 + agent 11 项单测 PASS。

---

## P6 — CodingPlan Provider

**目标**：接入 WPS CodingPlan；流式输出；超时；基础重试；工具调用解析。

**讨论点**（已全部确认并实现）：
- [x] **首版协议**：OpenAI 兼容（Anthropic 延后）
- [x] 流式 delta 与 tool_call 增量解析（SSE + streamAccumulator）
- [x] 默认 model `ali/qwen3.7-max`
- [x] 重试条件（429/502/503/504 + 网络；401 不重试）
- [x] `internal/provider/openai/`：Client、Chat/ChatStream
- [x] `internal/bootstrap/`：NewProvider（避免 import cycle）
- [x] CLI：`code-agent run "<prompt>"`

**验收**：✅ httptest 6 项 + bootstrap 3 项；integration 有 Key 则跑；`go test -mod=vendor ./...` PASS；`go build ./cmd/code-agent` PASS。

---

## P7 — TUI 单屏界面

**目标**：bubbletea；展示输入、回复、工具过程、结果、权限确认、运行状态。

**讨论点**（已全部确认并实现）：
- [x] 布局：顶栏 + 对话 viewport + 底部分隔输入区
- [x] 空状态居中欢迎卡片
- [x] Turn 块 + 工具卡片（▸/▾，Ctrl+O 展开）
- [x] 流式渲染 + 智能跟滚（PgUp/PgDn、鼠标滚轮）
- [x] 权限 y/n 模态（PendingApprover，输入区禁用）
- [x] 同进程多轮 Session；IME 友好（状态栏置顶）

**启动**：`code-agent` 或 `code-agent tui`；`code-agent run` 保留 CLI。

**验收**：✅ 用户实机验证；`go test -mod=vendor ./...` PASS。

---

## P8 — 内置命令

**目标**：`/help` `/clear` `/model` `/status` `/quit`（及模型切换）。

**讨论点**（已全部确认并实现）：
- [x] 命令解析（输入以 `/` 开头，TUI submit 拦截）
- [x] `/model` 来自 `config.Models.Available`；切换仅当前会话
- [x] `/status`：session、model、turn、phase、workspace、messages
- [x] `/clear`：`session.ClearNonSystem()` 保留 system prompt
- [x] `internal/commands/` 单测 7 项

**验收**：✅ TUI 内命令可用；`go test -mod=vendor ./...` PASS。

---

## P9 — 测试矩阵 + 交付产物

**目标**：考核要求测试覆盖 + deliverables 演示任务。

**讨论点**（已全部完成）：
- [x] 命题符合性文档 `docs/REQUIREMENTS.md`
- [x] 测试矩阵 `docs/TEST_MATRIX.md`
- [x] `deliverables/README.md` 贪吃蛇端到端演示说明
- [x] `deliverables/snake-task-prompt.md` 可复制任务提示词
- [x] `deliverables/snake/` Agent 生成的贪吃蛇游戏
- [x] `deliverables/screenshots/` 演示截图（7 张，6/6 必拍）
- [x] README 跨平台构建 + 文档索引
- [x] TUI 粘贴长提示词（Ctrl+Enter 换行、Enter 发送）
- [x] 必测场景：Loop / 工具 / 权限 / 配置 / Mock（单测覆盖）

**验收**：✅ `go test -mod=vendor ./...` PASS；手动 TUI 走查清单见 TEST_MATRIX。

---

## 阶段调整说明（相对初版）

| 初版 | 现版 | 原因 |
|------|------|------|
| P0 含配置 | P0 仅脚手架，P1 独立配置 | 配置是考核点，需单独设计与测试 |
| Loop 与 Mock 合并 | P2 会话+Mock，P3 Loop | Loop 依赖会话与 Provider，分层更清晰 |
| 工具与权限同 Phase | P4 工具，P5 权限 | 工具可先 CLI 跑通，权限单独验证拒绝路径 |
| TUI 与命令合并 | P7 TUI，P8 命令 | 命令依赖 TUI 输入框，但逻辑可独立测 |
