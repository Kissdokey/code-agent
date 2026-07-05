# 测试矩阵

> 对照命题与 [REQUIREMENTS.md](REQUIREMENTS.md) 的自动化/手动验证清单。  
> 最后更新：2026-07-05 · `go test -mod=vendor ./...` 全绿。

## 自动化测试（`go test -mod=vendor ./...`）

| 包 | 覆盖命题点 | 代表用例 |
|----|------------|----------|
| `internal/agent` | Agent Loop、工具回传、权限拒绝、max_turns | `TestRunToolThenDone`、`TestRunPartialDeny`、`TestRunMaxTurns` |
| `internal/session` | 多轮历史、error/denied 进会话 | `TestForProviderMapsError`、`TestSessionClearNonSystem` |
| `internal/tools` | 7 工具 I/O、路径防逃逸 | `registry_test.go`（11 项） |
| `internal/permission` | 只读/ guarded、格式化提示 | `permission_test.go`（9 项） |
| `internal/config` | 配置优先级、Key 脱敏、`.env` | `TestProjectOverridesUser`、`TestRedacted` |
| `internal/provider/mock` | Mock LLM、tool_calls 序列 | `TestMockToolCalls`、`TestMockScriptSequence` |
| `internal/provider/openai` | 流式、tool 增量、重试 | `TestChatStreamToolCalls`、`TestRetryOn503` |
| `internal/commands` | 内置命令 | `TestClearKeepsSystem`、`TestModelSwitch` |
| `internal/tui` | Turn/权限键/欢迎页/粘贴换行 | `turns_test.go`、`app_test.go`、`paste_test.go` |

## 命题必测场景

| 场景 | 方式 | 状态 | 证据 |
|------|------|------|------|
| Agent 主循环 | 单测 + TUI | ✅ | `agent_test.go`；TUI 多轮对话 |
| 工具调用与结果回传 | 单测 + 集成 | ✅ | `TestRunReadFileScenario`；`registry_integration_test` |
| 权限确认与拒绝 | 单测 + TUI | ✅ | `TestRunPartialDeny`；TUI Y/N |
| 配置优先级 | 单测 | ✅ | `config_test.go` |
| Mock LLM Provider | 单测 | ✅ | `mock_test.go` |
| 真实 CodingPlan API | 集成（可选） | ✅ | `integration_test.go`（无 Key Skip） |

## 手动走查（TUI）

| 步骤 | 操作 | 预期 |
|------|------|------|
| 1 | 启动 `code-agent` | 欢迎页 + 顶栏状态 + 输入框 |
| 2 | 发送普通消息 | 流式回复、Turn 块 |
| 3 | 触发工具任务 | 工具卡片、结果可展开 |
| 4 | 触发 `write_file` | Permission 框；Y 执行 / N 拒绝并进会话 |
| 5 | `/help` `/status` `/model` `/clear` `/quit` | 各命令正常 |

详细演示任务见 [deliverables/README.md](../deliverables/README.md)。
