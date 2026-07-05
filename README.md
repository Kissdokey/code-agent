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

- 用户级：`~/.config/code-agent/config.toml`（macOS/Linux）或 `%AppData%\code-agent\config.toml`（Windows）
- 项目级：`.code-agent/config.toml`（覆盖用户级）

API Key 任选其一（**勿写入 config.toml**）：

- 项目根 **`.env`** 文件（推荐本地开发，复制 `.env.example` → `.env`）
- 环境变量 `CODE_AGENT_API_KEY`（优先级高于 `.env`）

## 支持平台

本项目为**跨平台** Go 应用，可在 **macOS、Windows、Linux** 上编译与运行 TUI。

| 能力 | macOS / Linux | Windows |
|------|---------------|---------|
| 编译与 TUI | ✅ | ✅ |
| 文件类工具（`list_dir` / `read_file` / `grep` 等） | ✅ `filepath` 跨平台 | ✅ |
| `run_shell` | `sh -c` | `cmd /C` |
| 用户配置目录 | `~/.config/code-agent/`（或 `XDG_CONFIG_HOME`） | `%AppData%\code-agent\` |
| 推荐终端 | Terminal / iTerm2 等 | Windows Terminal |

**macOS / Linux**（仓库根目录）：

```bash
cp .env.example .env
go build -mod=vendor -o bin/code-agent ./cmd/code-agent
./bin/code-agent
```

**Windows**（PowerShell，仓库根目录）：

```powershell
Copy-Item .env.example .env
go build -mod=vendor -o bin/code-agent.exe ./cmd/code-agent
.\bin\code-agent.exe
```

说明：`make test` / `make build` / `make run` 在 macOS / Linux 最方便；Windows 未安装 `make` 时可直接用上述 `go` 命令。`run_shell` 在 Windows 与 Unix 系 shell 语义不同，复杂脚本需注意平台差异。

## 构建与运行

> 以下命令均在**仓库根目录**执行（clone 或解压后 `cd` 进入本项目即可）。

依赖已 **vendor 到 `vendor/`**，默认 `-mod=vendor` 可离线构建与测试。首次拉取新依赖时若网络较慢，可配置 Go 代理：

```bash
# Linux / macOS / Git Bash
export GOPROXY=https://goproxy.cn,direct   # 可选
go mod tidy && go mod vendor
```

```powershell
# Windows PowerShell（可选）
$env:GOPROXY = "https://goproxy.cn,direct"
go mod tidy; go mod vendor
```

推荐使用 Makefile（输出到 `bin/code-agent`）：

```bash
make test
make build
make run
```

或直接使用 `go`：

```bash
go test -mod=vendor ./...
go build -mod=vendor -o bin/code-agent ./cmd/code-agent
./bin/code-agent              # TUI（默认）
./bin/code-agent run "你的任务"  # 单条 CLI 任务
```

Windows 下将 `./bin/code-agent` 换为 `.\bin\code-agent.exe`；详见上文 [支持平台](#支持平台)。

### 配置 API Key 并启动

```bash
cp .env.example .env            # 编辑并填入 CODE_AGENT_API_KEY
go build -mod=vendor -o bin/code-agent ./cmd/code-agent
./bin/code-agent
```

macOS / Linux 与 Windows 的完整示例见 [支持平台](#支持平台)。

内置命令：`/help` `/clear` `/model` `/status` `/quit`  
快捷键：Enter 发送 · Ctrl+Enter 换行 · PgUp/PgDn 滚动 · Ctrl+O 展开工具

### 常见错误

| 报错 | 处理 |
|------|------|
| `missing go.sum entry` | 运行 `go mod tidy` |
| `proxy.golang.org ...` 超时 | 设置 `GOPROXY`（见上）后 `go mod download`，或继续用 `-mod=vendor` |

## 交付与文档

| 文档 | 说明 |
|------|------|
| [docs/REQUIREMENTS.md](docs/REQUIREMENTS.md) | 命题符合性对照 |
| [docs/TEST_MATRIX.md](docs/TEST_MATRIX.md) | 自动化 + 手动测试矩阵 |
| [docs/PROGRESS.md](docs/PROGRESS.md) | 分阶段开发进度 |
| [deliverables/](deliverables/) | 端到端验证（[贪吃蛇任务提示词](deliverables/snake-task-prompt.md) + 截图清单） |
| [.ai_history/logs/](.ai_history/logs/) | AI 协作记录（含用户决策） |

## 交付要求

- 源码仓库（本仓库）
- AI 协作记录：`.ai_history/logs/`（须体现**用户决策**，见 `.cursor/rules/` 与 `LOG_TEMPLATE.md`）
- 验证产物：`deliverables/`
