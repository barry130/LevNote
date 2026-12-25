# LevNote

LevNote 是一款用 Go 和 MyGo Surface 开发的本地桌面编辑器。可以在同一工作区编写
Markdown、编辑代码、整理思维导图和绘制 draw.io 图纸。搜索、预览与导出均在本机完成。
下列命令适用于 Windows PowerShell，Go 模块和源码位于 `native/`。

## 启动与构建

工作区当前提供项目内 Go 工具 `native/tools/go/bin/go.exe` 和封装脚本
`native/scripts/go.ps1`。推荐通过脚本运行；它从 `native/` 模块目录调用 Go，
并在执行构建和测试前校验仓库内 MyGo 补丁。脚本将 Go 缓存和临时文件隔离在
`.localtools/levnote-go/` 中。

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

- `Ctrl+P` 快速打开文件。未打开文件夹时，可在现有文档间切换。
- `Ctrl+F` 在当前文档查找或替换，`Ctrl+Shift+F` 搜索工作区和未保存的修改。
- `Ctrl+Shift+P` 或 `F1` 打开命令面板。试试“汇总待办”“关系图谱”或“返回上一笔记”。
- 鼠标停在工具栏图标上可查看操作说明和快捷键。在设置的“字体”页可分别选择中英文正文与等宽字体，也可导入本地字体。

## 关联笔记与线索

在 Markdown 里写下 `[[还款检查#状态|入账状态]]`，阅读时点击“入账状态”即可跳转到目标笔记的“状态”标题。
用 `Ctrl+Shift+F` 打开“关系”，可切换列表与图谱，查看谁引用了当前笔记、它链接到哪里，或哪些笔记使用了相同标签。
在“标签”中输入 `#贷款/还款` 可精确查找这个层级标签。

在线索面板中可以按标题、待办、正文、导图节点或图纸文字筛选。用书签图标为当前文件夹固定至多 4 组查询，用摘录图标把当前结果按来源整理成独立可编辑的 Markdown 草稿。索引仅保留在内存中，刷新图标会重新读取磁盘内容。

## 写作与绘图

- 双击 Markdown 普通段落，在行首输入 `/公式`、`/流程` 或 `/时序图`，按 Enter 插入模板，按 Ctrl+Enter 返回预览。常用数学公式、带回路的流程图和时序图可随 HTML 导出为离线 SVG。
- 在正文里写 `利息按日计提[^利息]`，另起一行写 `[^利息]: 年利率按合同约定折算成日利率。`。悬停编号可预览脚注，点击跳转，点 ↩ 回到首次引用。
- 代码块支持语法高亮和一键复制。可写 Markdown 文件可插入本地 PNG 和 JPEG，附件保存到旁边的同名 `.assets` 目录。
- 思维导图可切换布局、主题与节点自由定位。draw.io 提供形状库、连线、吸附、对齐和等距分布。操作步骤和格式范围见[原生版使用说明](native/portable/README.md)。

## 草稿恢复

编辑或偏好变更后，应用会延迟保存恢复状态。启动时会尝试恢复会话和已打开的标签，未保存内容以新副本打开。

恢复版本 2 先将文档草稿写入独立的本地文件，再原子更新记录大小和 SHA-256 的清单。旧版内嵌草稿仍可读取。单份和全部草稿均受 16 MiB 限制，写入或校验失败时会显示原因。启动时若草稿或清单被占用，后续保存会保留未能打开的草稿。解除占用后重新启动即可重试。

## 能力边界

原生版的格式编辑能力按当前 Go 实现逐步建设，不代表覆盖其他版本的全部功能。Markdown、思维导图和 draw.io 的可编辑范围有限；PNG/JPEG 当前为只读查看。导出、复杂格式操作及其他平台能力以应用内实际提供的功能为准。

## 开发说明

开发环境、测试命令和代码布局见 [DEVELOPMENT.md](DEVELOPMENT.md)；贡献约定见
[CONTRIBUTING.md](CONTRIBUTING.md)。
