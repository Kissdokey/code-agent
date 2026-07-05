# Code Agent

从零实现的 TUI 终端编码 Agent（Go）。

## 状态

当前：**P9 已完成**；项目可提交评审。

| 约定 | 值 |
|------|-----|
| Go module | `codeagent.local/agent` |
| 配置格式 | TOML |
| API Key | 环境变量 `CODE_AGENT_API_KEY` |
| Provider | OpenAI 兼容（WPS CodingPlan） |
| 默认模型 | `ali/qwen3.7-max` |

详细进度见 [docs/PROGRESS.md](docs/PROGRESS.md)。  
**命题符合性**见 [docs/REQUIREMENTS.md](docs/REQUIREMENTS.md)；**测试矩阵**见 [docs/TEST_MATRIX.md](docs/TEST_MATRIX.md)。

## 目录结构

```
cmd/code-agent/          # 程序入口
internal/
  agent/                 # Agent Loop
  session/               # 会话历史
  permission/            # 权限门控
  tools/                 # 工具注册与执行
  provider/              # LLM Provider（CodingPlan / Mock）
  config/                # 配置加载与合并
  tui/                   # TUI 界面（bubbletea）
  commands/              # 内置 /command
configs/                 # 配置模板
test/                    # 集成测试
deliverables/            # 验证产物（截图等）
.ai_history/             # LOG_TEMPLATE.md + logs/ 协作记录
.cursor/rules/           # 项目规则（协作记录、原创约束）
```

## 配置

复制 `configs/config.example.toml` 到：

- 用户级：`~/.config/code-agent/config.toml`
- 项目级：`.code-agent/config.toml`（覆盖用户级）

API Key 任选其一（**勿写入 config.toml**）：

- 项目根 **`.env`** 文件（推荐本地开发，复制 `.env.example` → `.env`）
- 环境变量 `CODE_AGENT_API_KEY`（优先级高于 `.env`）

## 构建（P0 之后各阶段逐步可用）

依赖已 **vendor 到 `vendor/`**，默认离线可测。首次拉取新依赖时需配置 Go 代理：

```powershell
# Windows PowerShell（国内网络推荐）
$env:GOPROXY = "https://goproxy.cn,direct"
go mod tidy
go mod vendor
```

```bash
make test    # 使用 vendor 模式
make build
make run    # 使用 vendor 模式
```

### 运行

```powershell
cd C:\Users\27796\code-agent
go build -mod=vendor -o code-agent.exe .\cmd\code-agent\

# 交互 TUI（默认）
.\code-agent.exe

# 或单条 CLI 任务
.\code-agent.exe run "你的任务"
```

### 测试 P1 配置模块

```powershell
cd C:\Users\27796\code-agent
go test -mod=vendor ./internal/config/... -v -count=1
```

### 常见错误

| 报错 | 处理 |
|------|------|
| `missing go.sum entry` | 运行 `go mod tidy` |
| `proxy.golang.org ... connectex` 超时 | 设置 `$env:GOPROXY="https://goproxy.cn,direct"` 后 `go mod download`，或直接用 `-mod=vendor` 测试 |

## 交付与文档

| 文档 | 说明 |
|------|------|
| [docs/REQUIREMENTS.md](docs/REQUIREMENTS.md) | 命题符合性对照 |
| [docs/TEST_MATRIX.md](docs/TEST_MATRIX.md) | 自动化 + 手动测试矩阵 |
| [docs/PROGRESS.md](docs/PROGRESS.md) | 分阶段开发进度 |
| [deliverables/](deliverables/) | 端到端验证说明 |
| [.ai_history/logs/](.ai_history/logs/) | AI 协作记录（含用户决策） |

## 快速开始（Windows）

```powershell
cd C:\Users\27796\code-agent
copy .env.example .env          # 填入 CODE_AGENT_API_KEY
go build -mod=vendor -o code-agent.exe .\cmd\code-agent\
.\code-agent.exe                # TUI
```

内置命令：`/help` `/clear` `/model` `/status` `/quit`  
快捷键：Enter 发送 · Ctrl+J 换行 · PgUp/PgDn 滚动 · Ctrl+O 展开工具

## 交付要求

- 源码仓库（本仓库）
- AI 协作记录：`.ai_history/logs/`（须体现**用户决策**，见 `.cursor/rules/` 与 `LOG_TEMPLATE.md`）
- 验证产物：`deliverables/`
