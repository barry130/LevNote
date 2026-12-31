# 开发指南

本文记录当前 Go + MyGo Surface 原生应用的 Windows 开发方式。Go 模块目录为
`native/`，桌面入口为 `native/cmd/levnote`。

## 工具与依赖

- 使用 Go 1.27.3；当前工作区可用 `native/tools/go/bin/go.exe`。
- 推荐从仓库根目录调用 `native/scripts/go.ps1`。脚本切换到 `native/` 模块目录，使用项目内工具链，并在构建、运行和测试前检查 MyGo vendor 补丁。
- 依赖源码位于 `native/vendor/`。设置 `GOFLAGS=-mod=vendor`、`GOPROXY=off` 可明确要求离线 vendor 模式；`CGO_ENABLED=0` 用于本项目的测试和构建命令。
- 不要用普通 `go mod vendor` 覆盖现有的 MyGo 补丁。

### 全新仓库准备 Go

在 Windows x64 上，从仓库根目录显式运行 PowerShell 7 下载脚本。只有这一步会访问 Go 官方发布清单和下载站；脚本核验清单中的归档大小和 SHA256，并拒绝覆盖已有的 `native/tools/go`、归档或验证记录。脚本不解压，也不需要 Node.js。

```powershell
pwsh -NoProfile -File .\native\scripts\bootstrap.ps1
if ($LASTEXITCODE -ne 0) { throw "Go 工具链下载或校验失败，请勿解压。" }
if (Test-Path -LiteralPath .\native\tools\go) { throw "本地 Go 工具链已存在，请勿覆盖。" }
Expand-Archive -LiteralPath .\native\tools\go1.27.3.windows-amd64.zip -DestinationPath .\native\tools
& .\native\scripts\go.ps1 version
```

如果 `native/tools/go/bin/go.exe` 已是所需版本，跳过下载与解压。之后构建和测试使用本地工具链及 `native/vendor/`，不需要联网。

### 离线准备

无法联网时，从可信的离线缓存取得 `go1.27.3.windows-amd64.zip`，放入 `native/tools/`（目录不存在时先创建）。核对下列官方 SHA256 后再解压，无需运行下载脚本：

```powershell
if (Test-Path -LiteralPath .\native\tools\go) { throw "本地 Go 工具链已存在，请勿覆盖。" }
$archive = ".\native\tools\go1.27.3.windows-amd64.zip"
$expected = "f26081f438319757f8a1b46d7d0b2c5ec7583d4038e485e0aa725cfde7885fff"
$actual = (Get-FileHash -LiteralPath $archive -Algorithm SHA256 -ErrorAction Stop).Hash
if ($actual -ine $expected) { throw "Go 归档 SHA256 不匹配：$actual" }
if (-not (Test-Path -LiteralPath .\native\tools\go.mod)) {
    New-Item -ItemType File -Path .\native\tools\go.mod -Value "module levnote.local/toolchain-cache`n`ngo 1.27.3`n" | Out-Null
}
Expand-Archive -LiteralPath $archive -DestinationPath .\native\tools
& .\native\scripts\go.ps1 version
```

## 常用命令

以下命令均从仓库根目录的 PowerShell 运行：

```powershell
$env:CGO_ENABLED = "0"
$env:GOFLAGS = "-mod=vendor"
$env:GOPROXY = "off"

# 构建并启动
New-Item -ItemType Directory -Force .\native\build | Out-Null
& .\native\scripts\go.ps1 -GoArguments @('build', '-o', 'build/LevNote.exe', './cmd/levnote')
& .\native\build\LevNote.exe

# 运行全部产品根下的测试
& .\native\scripts\go.ps1 test -count=1 ./app ./cmd/... ./core/... ./formats/... ./modules/... ./ui/...
```

只验证某个包时，将完整测试命令中的产品根替换为目标包路径。测试通过仅说明该命令覆盖的代码和平台情形，不替代 Windows 桌面实机验收。

## 产品代码布局

产品源码根目录：

```text
native/
├── app/       # 应用、工作区、会话与界面编排
├── cmd/       # 桌面程序和工具入口
├── core/      # 文档、文本、搜索、会话等基础逻辑
├── formats/   # 文档格式解析与序列化
├── modules/   # 格式视图与交互实现
└── ui/        # 原生编辑控件与界面基础设施
```

日常改动应落在对应 Go 包内，并为行为变化补充相邻测试。会话恢复、编辑器输入和格式往返涉及内容可靠性；不要因当前平台测试失败而删除或放宽已有断言。

## 离线与工具链约定

构建和测试前检查 vendor 补丁状态；使用仓库提供的脚本而不是绕过补丁校验。变更依赖时，先检查 `native/dependency-patches/` 中的维护说明和脚本，避免直接生成一份覆盖本地补丁的 vendor。

### Go 缓存和临时目录

`native/scripts/go.ps1` 在仓库根的 `.localtools/levnote-go/` 下使用 `build/`（`GOCACHE`）、`mod/`（`GOMODCACHE`）、`path/`（`GOPATH`）和 `telemetry/`（遥测关闭）。`GOTMPDIR`、`TEMP`、`TMP` 和 `TMPDIR` 共用短路径 `t/`，由 Go 为并发构建和测试分配各自的工作目录。构建命令的相对 `-o` 路径仍从 `native/` 解析。旧的 `native/build-cache/` 保留在原处。

通过封装执行 `build`、`test`、`vet`、`install` 或 `run` 成功后，脚本最多每 30 分钟检查一次本项目的 `build/`。普通 Go 缓存文件合计超过 2 GiB 时，按修改时间从旧到新清理，目标为 1 GiB。Go 对同一条目的使用时间最多每小时更新一次。脚本保留最近两小时内更新的条目，密集构建时缓存可能暂时超过目标。

并发命令共用 `build-cache.lock`，清理需要独占访问。如需手动清空构建缓存，等构建结束后运行 `& .\native\scripts\go.ps1 clean -cache`。

封装固定使用本地工具链、离线代理设置和仓库的 vendor 补丁检查，命令结束后恢复调用方的环境与工作目录。脚本不声明 PowerShell 的通用参数，直接写在脚本名后的 Go 参数会原样转发。显式缓存维护使用 `-GoArguments @('mod', ...) -RefreshModuleCache <path>`，仅在已审查的临时检出中运行 `native/dependency-patches/refresh.ps1` 时使用。模块预检和 `mod vendor` 使用指定的离线缓存，最后的补丁测试使用临时检出自己的仓库缓存。
