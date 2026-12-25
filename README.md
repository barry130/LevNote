# LevNote

LevNote 当前的桌面主入口是 Go + MyGo Surface 原生应用。窗口和工作区由
MyGo Surface 绘制，不依赖浏览器页面作为应用入口。本文的命令面向 Windows
PowerShell；Go 模块和源码位于 `native/`。

## 启动与构建

工作区当前提供项目内 Go 工具 `native/tools/go/bin/go.exe` 和封装脚本
`native/scripts/go.ps1`。推荐通过脚本运行；它从 `native/` 模块目录调用 Go，
并在执行构建和测试前校验仓库内 MyGo 补丁。

```powershell
$env:CGO_ENABLED = "0"
$env:GOFLAGS = "-mod=vendor"
$env:GOPROXY = "off"

# 启动桌面应用
& .\native\scripts\go.ps1 run ./cmd/levnote

# 构建开发用 Windows 可执行文件
New-Item -ItemType Directory -Force .\native\build | Out-Null
& .\native\scripts\go.ps1 -GoArguments @('build', '-o', 'build/LevNote.exe', './cmd/levnote')
```

依赖使用 `native/vendor/`，在工具链和 vendor 文件已准备好的环境中可离线构建。
不要直接运行 `go mod vendor` 覆盖带补丁的 MyGo 依赖。

## 快捷操作

- `Ctrl+Shift+F`：打开工作区线索搜索。搜索同时包含已打开文档的当前缓冲区和工作区文件；已打开文件以未保存的编辑内容为准。
- `Ctrl+P`：快速打开文件；未打开文件夹但存在标签时，会转到文档选择器。
- `Ctrl+F`：查找或替换当前文本文档。
- `Ctrl+Shift+P`：打开命令面板，输入“汇总待办”查看所有未完成任务。
- 在 Markdown 阅读视图底部点 `/`，或双击普通段落并在行首输入 `/`，快速插入标题、待办、表格、代码块或 Mermaid 流程图。输入 `/流程` 后按 Enter 即可试用，按 Ctrl+Enter 返回预览。

代码块支持语法高亮和一键复制。Mermaid 的常用无环流程图可以直接预览、切换源码并随 HTML 离线导出。支持范围和操作见[原生版使用说明](native/portable/README.md)。

在线索面板中可以按标题、待办、正文、导图节点或图纸文字筛选。用书签图标为当前文件夹固定至多 4 组查询；用摘录图标把当前结果按来源整理成独立可编辑的 Markdown 草稿。汇总不会回写原文件。磁盘索引仅保留在内存中，刷新图标会强制重读内容。

设置中的“字体”页可分别选择中英文正文与等宽字体，支持导入本地字体。可写 Markdown 文件可插入本地 PNG 和 JPEG，附件保存到旁边的同名 `.assets` 目录。

## 草稿恢复

编辑或偏好变更后，应用会延迟保存恢复状态；启动时会尝试恢复会话、打开的标签和未保存草稿。未保存内容按新副本恢复，不会直接取得原文件的保存权限。

恢复版本 2 将未保存草稿写入独立的本地文件，以大小与 SHA-256 引用，并在原子发布清单前先完成草稿写入。旧版内嵌草稿仍可读取；单份和全部草稿均受 16 MiB 限制。写入、校验或恢复遇到问题会报告，不保证超限或损坏的数据可恢复，也不会把失败伪装成成功。

## 能力边界

原生版的格式编辑能力按当前 Go 实现逐步建设，不代表覆盖其他版本的全部功能。Markdown、思维导图和 draw.io 的可编辑范围有限；PNG/JPEG 当前为只读查看。导出、复杂格式操作及其他平台能力以应用内实际提供的功能为准。

## 开发说明

开发环境、测试命令和代码布局见 [DEVELOPMENT.md](DEVELOPMENT.md)；贡献约定见
[CONTRIBUTING.md](CONTRIBUTING.md)。
