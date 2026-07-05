# 命题符合性说明

> 本文档对照 L2 认证作业命题要求，说明本仓库 **code-agent** 的实现符合情况。  
> 详细开发进度见 [PROGRESS.md](PROGRESS.md)；测试覆盖见 [TEST_MATRIX.md](TEST_MATRIX.md)。

**结论（2026-07-05）**：命题 **二、三、四** 核心能力均已实现；**交付演示文档** 见 P9 与 `deliverables/`。

---

## 二、功能要求

### 2.1 TUI 与信息展示

| 命题要求 | 状态 | 实现位置 |
|----------|------|----------|
| 可运行本地程序，**必须以 TUI 呈现** | ✅ | `code-agent` / `code-agent tui` → `internal/tui/` |
| 展示用户输入 | ✅ | 底部 Composer（`❯` + textarea） |
| 展示模型回复 | ✅ | Turn 块 + 流式 `EventAssistantDelta` |
| 展示工具调用过程 | ✅ | 工具卡片 `▸ tool_name summary` |
| 展示工具执行结果 | ✅ | 卡片内结果，`Ctrl+O` 展开 |
| 展示权限确认信息 | ✅ | Permission 模态框 + 底栏提示 |
| 展示当前运行状态 | ✅ | 顶栏：`model · turn · phase · spinner` |

### 2.2 Agent Loop

| 命题要求 | 状态 | 实现位置 |
|----------|------|----------|
| 完整 **模型决策 → 工具调用 → 结果回传 → 继续推理** | ✅ | `internal/agent/agent.go` `Run()` |
| 主动读文件、搜索、执行命令并继续推理 | ✅ | 7 工具 + Loop；集成测 `TestRunReadFileScenario` 等 |

### 2.3 仓库工具

| 能力 | 工具名 | 状态 | 包 |
|------|--------|------|-----|
| 目录浏览 | `list_dir` | ✅ | `internal/tools/readonly` |
| 文件读取 | `read_file` | ✅ | 同上 |
| 文件匹配 | `glob` | ✅ | 同上 |
| 内容搜索 | `grep` | ✅ | 同上 |
| 文件写入 | `write_file` | ✅ | `internal/tools/guarded` |
| 文件编辑 | `edit_file` | ✅ | 同上 |
| Shell 执行 | `run_shell` | ✅ | 同上 |

- 结构化暴露：`Registry.Definitions()` → JSON Schema  
- 清晰 I/O/错误：统一 `Execute()` 返回字符串或 error  
- 测试：`internal/tools/registry_test.go`（11 项）

### 2.4 权限控制

| 命题要求 | 状态 | 实现位置 |
|----------|------|----------|
| 只读类操作自动执行 | ✅ | `permission.ReadOnlyTools` |
| 写入 / 编辑 / Shell 须用户确认 | ✅ | `permission.GuardedTools` + `PendingApprover` |
| 拒绝不执行 | ✅ | `Gate.CheckPermission` → false 时不 `Execute` |
| 拒绝结果进入会话 | ✅ | `Session.AppendPermissionDenied` → `ForProvider()` 映射为 user 文本 |
| 测试 | ✅ | `permission/*_test.go`；`agent.TestRunPartialDeny` 等 |

### 2.5 WPS CodingPlan

| 命题要求 | 状态 | 实现位置 |
|----------|------|----------|
| 接入 WPS CodingPlan | ✅ | OpenAI 兼容端点 `https://ai-kas.kso.net/codeplan/v1` |
| 工具调用解析 | ✅ | `internal/provider/openai/stream.go` SSE 增量合并 |
| 流式输出 | ✅ | `ChatStream` + TUI Observer |
| 超时控制 | ✅ | `config.Provider.TimeoutSecs` |
| 基础重试 | ✅ | 429/502/503/504 + 网络；401 不重试 |
| 测试 | ✅ | `openai/client_test.go`（httptest）；可选 integration（需 Key） |

**说明**：Anthropic 协议在配置中预留，`bootstrap` 返回「未实现」；首版以 CodingPlan **OpenAI 兼容路径** 为准（P6 设计决策）。

---

## 三、会话、配置与内置命令

### 3.1 多轮会话

| 命题要求 | 状态 | 实现位置 |
|----------|------|----------|
| 多轮会话上下文 | ✅ | `internal/session/`；TUI 同进程持续 |
| 用户输入进历史 | ✅ | `RoleUser` |
| 模型回复进历史 | ✅ | `RoleAssistant` |
| 工具调用 / 结果进历史 | ✅ | `RoleAssistant`（tool_calls）+ `RoleTool` |
| 权限拒绝进历史 | ✅ | `RolePermissionDenied` |
| 错误进历史 | ✅ | `RoleError` |

**范围说明（非命题要求）**：不支持多会话切换、磁盘持久化/恢复；`/clear` 清空当前会话消息（保留 system prompt）。

### 3.2 配置

| 命题要求 | 状态 | 实现位置 |
|----------|------|----------|
| 用户级 + 项目级配置 | ✅ | `%APPDATA%/code-agent/` + `.code-agent/config.toml` |
| **项目级优先于用户级** | ✅ | `config.Load()`；`TestProjectOverridesUser` |
| Provider / 模型 / API 地址 / 超时 / max_turns | ✅ | `configs/config.example.toml` |
| API Key 不暴露 | ✅ | 仅 `CODE_AGENT_API_KEY` 或 `.env`；`Redacted()` 脱敏 |

### 3.3 内置命令（TUI）

| 命令 | 状态 | 实现 |
|------|------|------|
| `/help` | ✅ | `internal/commands/` |
| `/clear` | ✅ | `Session.ClearNonSystem()` |
| `/model` 查看 / 切换 | ✅ | 列表 + 切换（当前会话） |
| `/status` | ✅ | session id、model、turn、phase、workspace |
| `/quit` | ✅ | 退出 TUI |

---

## 四、实现约束

| 约束 | 状态 | 说明 |
|------|------|------|
| 可用第三方库做 TUI / HTTP / 配置 / 测试等 | ✅ | bubbletea、lipgloss、go-toml；标准库 `net/http` |
| **不得**用第三方 Agent SDK 实现 Loop / 工具 / 权限 / 会话 | ✅ | 核心均在 `internal/agent`、`tools`、`permission`、`session` 自研 |
| 非 Fork/Clone 基底提交 | ✅ | 从零分阶段实现；见 `.cursor/rules/original-implementation.mdc` |
| AI 协作记录 `.ai_history/logs/` | ✅ | P0–P9 设计/实现/决策 log（含用户确认） |

---

## 五、运行与验证（摘要）

在**仓库根目录**执行：

```bash
cp .env.example .env   # 填入 CODE_AGENT_API_KEY
go test -mod=vendor ./...
go build -mod=vendor -o bin/code-agent ./cmd/code-agent
./bin/code-agent       # TUI
```

Windows：`.env` 用 `Copy-Item .env.example .env`；二进制为 `.\bin\code-agent.exe`。亦可用 `make test` / `make build` / `make run`。

端到端演示步骤见 [deliverables/README.md](../deliverables/README.md)。

---

## 六、已知边界（不影响命题核心）

| 项 | 说明 |
|----|------|
| Anthropic Provider | 未实现，可扩展 |
| 会话持久化 | 未实现，命题未要求 |
| 多会话切换 | 未实现，命题未要求 |
| `code-agent run` | 批处理 CLI，非 TUI；主入口为 TUI |

---

*文档随 P9 测试矩阵与 deliverables 同步维护。*
