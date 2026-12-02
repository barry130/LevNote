# S456 · A9 基础片 Freeze-06 test 阶段结果

执行者：星驰 / S456。阶段结果复审者：**X148 / X148t（待复审）**。冻结代：`S455-A9-Base-Freeze-06`。

**结论：test 未通过；AUDIT_FAILED。** test-01 exited 1。依冻结计划从 test-01 启动，真实失败后未重试、未续跑后续命令、未修改源码。计数全部来自原始 JSONL 的终态事件，退出码只作为进程控制证据。

goals 任务目录实测 ST_RDONLY=true、W_OK=false；报告按授权回退到项目 `tasks/s456-result.md`。证据域为 `.localtools/bodhi-continuation/a9-smallchain-20261130-06/`，运行目录 `runs/test-s455-01/`，补充证据在 `s456-evidence/`。

## 预检归档与具名授权

- X148s 报告原件与归档：`.localtools/bodhi-continuation/a9-smallchain-20261130-06/preflight/x148s-result.md`；**4,412 B**，SHA-256 `8a26fd63b7373430f2fad98af12891efa7d7d1d8a65b66ff8460fc7f25da5a65`。
- 归档回执：`.localtools/bodhi-continuation/a9-smallchain-20261130-06/preflight/report-pins.json`；**1,630 B**，SHA-256 `c1e64b9a79f04936ee6601a1e5204c59f70be61ffc80bc1f260f5c18d8c5517a`。
- 用户具名授权回执：`.localtools/bodhi-continuation/a9-smallchain-20261130-06/s456-evidence/authorization.json`；**1,016 B**，SHA-256 `ee2e89383e04f335407f8c6b8930748f1d262e673c3f45805025f7f39707f88d`。

goals 原件、项目副本和归档逐字节相同；内容门 `X148s`、`PREFLIGHT_PASS`、`S455-A9-Base-Freeze-06` 三字面串全部通过。授权绑定 manifest/plan/delivery SHA、预检回执 SHA、controller/executor 与准确 run_dir；启动调用原件见 `s456-evidence/launcher-invocation.json`。

## 守卫、停止与槽位

启动前全量 pin：17,719 检查 / 17,719 通过 / 0 不符；启动后独立重算：17,719 检查 / 17,719 通过 / 0 不符。均比较 bytes、SHA-256、device、inode、mode、nlink、mtime_ns、ctime_ns，逐项见 prelaunch/postlaunch-pin-checks.jsonl。

独立最终冻结输入守卫 match=True：17,350 文件、1,838 目录，errors=0；前后结果见 s456-evidence/input-before.json、input-after.json。S437 的运行期、每命令前后和最终守卫原件均保留。
已索引监督器冻结输入守卫 12 份，通过 12 份；详见 runtime-guard-index.json。

Go 槽启动前空闲；S437 独占锁与独立竞争者证明见 runs/test-s455-01/lock-proof.json。S437 释放回执 lock_released=True；S456 再次非阻塞取锁成功并立即释放 available=True、released=True。最终进程扫描 relevant_go=0、failures=0。槽位证据为 slot-release-receipt.json、s456-evidence/slot-after.json、process-after.json。

S437 原始兼容元数据中的 S433/S435b/X148d 等历史标签保持原件；本次有效绑定以本代 launcher、已钉存授权、计划路径和报告为准，未改写监督器。

## 逐命令 JSONL 终态汇总

身份列包含顶层与所有深度子例；NOT_RUN 指该预期身份没有任何事件，INCOMPLETE 指已出现事件但终态缺失或不唯一。未运行命令不以退出码推定结果。

| 命令 | 包 | 包终态 | PASS | FAIL | SKIP | NOT_RUN | INCOMPLETE |
|---|---|---|---:|---:|---:|---:|---:|
| test-01 | `levnote.local/native/app` | FAIL | 1594 | 10 | 26 | 20 | 0 |
| test-02 | `levnote.local/native/cmd/levnote` | NOT_RUN | 0 | 0 | 0 | 0 | 0 |
| test-03 | `levnote.local/native/cmd/levnote-drawio-svg` | NOT_RUN | 0 | 0 | 0 | 19 | 0 |
| test-04 | `levnote.local/native/cmd/levnote-markdown-export` | NOT_RUN | 0 | 0 | 0 | 12 | 0 |
| test-05 | `levnote.local/native/cmd/levnote-mindmap-preview` | NOT_RUN | 0 | 0 | 0 | 52 | 0 |
| test-06 | `levnote.local/native/cmd/levnote-mindmap-svg` | NOT_RUN | 0 | 0 | 0 | 9 | 0 |
| test-07 | `levnote.local/native/core/document` | NOT_RUN | 0 | 0 | 0 | 122 | 0 |
| test-08 | `levnote.local/native/core/enginecatalog` | NOT_RUN | 0 | 0 | 0 | 2 | 0 |
| test-09 | `levnote.local/native/core/engineipc` | NOT_RUN | 0 | 0 | 0 | 103 | 0 |
| test-10 | `levnote.local/native/core/engineruntime` | NOT_RUN | 0 | 0 | 0 | 0 | 0 |
| test-11 | `levnote.local/native/core/enginescene` | NOT_RUN | 0 | 0 | 0 | 97 | 0 |
| test-12 | `levnote.local/native/core/i18n` | NOT_RUN | 0 | 0 | 0 | 85 | 0 |
| test-13 | `levnote.local/native/core/plugins` | NOT_RUN | 0 | 0 | 0 | 154 | 0 |
| test-14 | `levnote.local/native/core/search` | NOT_RUN | 0 | 0 | 0 | 39 | 0 |
| test-15 | `levnote.local/native/core/session` | NOT_RUN | 0 | 0 | 0 | 84 | 0 |
| test-16 | `levnote.local/native/core/text` | NOT_RUN | 0 | 0 | 0 | 337 | 0 |
| test-17 | `levnote.local/native/formats/code` | NOT_RUN | 0 | 0 | 0 | 194 | 0 |
| test-18 | `levnote.local/native/formats/drawio` | NOT_RUN | 0 | 0 | 0 | 219 | 0 |
| test-19 | `levnote.local/native/formats/markdown` | NOT_RUN | 0 | 0 | 0 | 334 | 0 |
| test-20 | `levnote.local/native/formats/mindmap` | NOT_RUN | 0 | 0 | 0 | 59 | 0 |
| test-21 | `levnote.local/native/formats/raster` | NOT_RUN | 0 | 0 | 0 | 95 | 0 |
| test-22 | `levnote.local/native/formats/sourceoutline` | NOT_RUN | 0 | 0 | 0 | 15 | 0 |
| test-23 | `levnote.local/native/modules` | NOT_RUN | 0 | 0 | 0 | 12 | 0 |
| test-24 | `levnote.local/native/modules/graphview` | NOT_RUN | 0 | 0 | 0 | 592 | 0 |
| test-25 | `levnote.local/native/modules/imageview` | NOT_RUN | 0 | 0 | 0 | 24 | 0 |
| test-26 | `levnote.local/native/modules/markdownview` | NOT_RUN | 0 | 0 | 0 | 680 | 0 |
| test-27 | `levnote.local/native/modules/sourceview` | NOT_RUN | 0 | 0 | 0 | 14 | 0 |
| test-28 | `levnote.local/native/ui/editor` | NOT_RUN | 0 | 0 | 0 | 537 | 0 |

命令包终态总计：`{'FAIL': 1, 'NOT_RUN': 27}`。预期身份终态总计：PASS **1594** / FAIL **10** / SKIP **26** / NOT_RUN **3910** / INCOMPLETE **0**，合计 **5,540**。

## 真实失败原件摘录

- `levnote.local/native/app::TestA9AssetTargetAdmissionRejectsReadonlyUnsavedIMEAndDraft`：markdown_image_reference_app_test.go:1239: pure stacked admission consumed the independent draft: {Role:11 Name:编辑单元格 · 数据 · 第 2 行 · 第 1 列 Value: Description: Placeholder: RoleDescription: Bounds:{X:303 Y:229 W:858 H:48} Checked:false Mixed:false Expanded:false Expandable:false Selected:false Selectable:false Multiselectable:false Busy:false Disabled:false Invalid:false Focusable:true Focused:true ReadOnly:false Multiline:false Password:false Search:false Sort:0 HasPopup:0 Controls:[] DescribedBy:[] ErrorMessage:[] Vertical:false Horizontal:false Segment:false Offscreen:false Current:0 AutoComplete:0 KeyShortcuts: Level:0 PosInSet:0 SetSize:0 RowCount:0 ColumnCount:0 RowIndex:0 ColumnIndex:0 RowSpan:0 ColumnSpan:0 Min:0 Max:0 Now:0 Step:0}
- `levnote.local/native/app::TestBuiltinMarkdownPreviewFlushesDifferentDraftThenNavigatesWithoutModeChange`：outline_builtin_test.go:158: Markdown draft target "草稿段落" did not render: []string{"轻笺", "新建", "新建", "打开", "打开", "最近关闭的文件", "文件夹", "文件夹", "保存", "保存", "搜索已打开的文档", "搜索已打开的文档", "Ctrl+P", "打开命令面板", "命令", "LevNote", "文件树", "查找", "文档大纲", "插件", "设置", "文档大纲", "切换文件树与文档大纲", "文件", "目标章", "目标章", "后章", "后章", "新建文档", "Markdown", "Markdown", "纯文本", "纯文本", "思维导图", "思维导图", "图纸", "图纸", "preview.md", "关闭 preview.md", "×", "已打开文档", "Markdown", "阅读 / 编辑", "源码", "分屏", "导出", "导出", "已打开 preview.md", "转到源码行；当前第 1 行，第 1 列", "第 1 行，第 1 列", "UTF-8", "已保存", "问题 1"}
- `levnote.local/native/app::TestBuiltinMarkdownSplitNavigatesExistingViewAndRevealsUTF16Offset`：outline_builtin_test.go:207: split navigation changed or replaced its view: mode="split" view=&markdownview.View{host:editor.Host{Buffer:(*text.Buffer)(0x1f4f61ab7008), ReadOnly:false, Path:"/home/hatch/workspace/projects/LevNote/.localtools/linux-cache/tmp/TestBuiltinMarkdownSplitNavigatesExistingViewAndRevealsUTF16Offs1378470971/001/split.md", Changed:(func())(0xc6eb80), Report:(func(error))(0xd5b080), OpenReference:(func(string))(0xc6eb20), RecoverDraft:(func(string, string) error)(0xc6eaa0), DraftRecoveryChanged:(func(editor.View))(0xc6e9c0), SourceMutationError:(func(editor.View) error)(0xc6eec0), BeginResource:(func(editor.View, editor.ResourceRequest, func(*editor.ResourceResult, error)) (func(), error))(nil), SceneEngine:(*editor.SceneCapability)(nil), BeginScene:(func(editor.View, editor.SceneRequest, func(editor.SceneResult, error)) (func(), error))(0xc6e8e0), BeginImage:(func(editor.View, editor.ImageRequest, func(editor.ImageResult, error)) (func(), error))(nil), ShowSource:(func(editor.View)；bool)(0xc6e7e0)}, doc:markdown.Document{source:"# 🙂首章\r\n\r\n正文\r\n\r\n## 后章\r\n", Blocks:[]markdown.Block{markdown.Block{Kind:"heading", Range:markdown.SourceRange{Start:0, End:14}, TextRange:markdown.SourceRange{Start:2, End:12}, Text:"🙂首章", Inline:[]markdown.InlineSpan{}, Level:1, Language:"", Ordered:false, Start:0, Items:[]markdown.ListItem(nil), DocBlock:markdown.DocBlockRef{Attrs:markdown.DocBlockAttrs{ID:"", Kind:"", Mode:"", Src:"", Title:"", Extra:map[string]string(nil)}, HeaderRange:markdown.SourceRange{Start:0, End:0}, Payload:"", FenceLength:0, PayloadRange:markdown.SourceRange{Start:0, End:0}, ReferenceProblem:""}, Table:markdown.TableRef{Rows:[]markdown.TableRowRef(nil), DelimiterRange:markdown.SourceRange{Start:0, End:0}, Alignments:[]markdown.TableAlignment(nil), Problem:""}, Raw:"# 🙂首章\r\n"}, markdown.Block{Kind:"paragraph", Range:markdown.SourceRange{Start:16, End:22}, TextRange:markdown.SourceRange{Start:16, End:22}, Text:"正文", Inline:[]markdown.InlineSpan；{}, Level:0, Language:"", Ordered:false, Start:0, Items:[]markdown.ListItem(nil), DocBlock:markdown.DocBlockRef{Attrs:markdown.DocBlockAttrs{ID:"", Kind:"", Mode:"", Src:"", Title:"", Extra:map[string]string(nil)}, HeaderRange:markdown.SourceRange{Start:0, End:0}, Payload:"", FenceLength:0, PayloadRange:markdown.SourceRange{Start:0, End:0}, ReferenceProblem:""}, Table:markdown.TableRef{Rows:[]markdown.TableRowRef(nil), DelimiterRange:markdown.SourceRange{Start:0, End:0}, Alignments:[]markdown.TableAlignment(nil), Problem:""}, Raw:"正文"}, markdown.Block{Kind:"heading", Range:markdown.SourceRange{Start:26, End:37}, TextRange:markdown.SourceRange{Start:29, End:35}, Text:"后章", Inline:[]markdown.InlineSpan{}, Level:2, Language:"", Ordered:false, Start:0, Items:[]markdown.ListItem(nil), DocBlock:markdown.DocBlockRef{Attrs:markdown.DocBlockAttrs{ID:"", Kind:"", Mode:"", Src:"", Title:"", Extra:map[string]string(nil)}, HeaderRange:markdown.SourceRange{Start:0, End:0}, Payload:"", FenceLength:0, PayloadRange:ma；rkdown.SourceRange{Start:0, End:0}, ReferenceProblem:""}, Table:markdown.TableRef{Rows:[]markdown.TableRowRef(nil), DelimiterRange:markdown.SourceRange{Start:0, End:0}, Alignments:[]markdown.TableAlignment(nil), Problem:""}, Raw:"## 后章\r\n"}}, Warnings:[]markdown.Warning(nil), Partial:false}, version:0x0, docBuffer:(*text.Buffer)(0x1f4f61ab7008), loaded:true, previewError:error(nil), historyError:error(nil), historyReleased:0x0, historyControls:ui.Handle{state:(*ui.handleState)(nil)}, editing:-1, draft:(*editor.Editor)(nil), editBuffer:(*text.Buffer)(nil), editVersion:0x0, editSpan:text.Range{Anchor:0, Head:0}, editGuard:text.Range{Anchor:0, Head:0}, editBase:"", fencedDraft:(*markdownview.fencedDraft)(nil), editPanelHeight:0, cellEdit:(*markdownview.tableCellEdit)(nil), draftError:error(nil), recoverySnapshot:text.Snapshot{pieces:[]text.piece(nil), units:0, bytes:0, lines:0, selection:text.Range{Anchor:0, Head:0}, selections:text.selectionExtra{secondary:[]text.Range(nil), primary:0}, hash:0x0}, recovery；SnapshotBytes:0, recoverySnapshotSet:false, recoveryObservedSelection:text.Range{Anchor:0, Head:0}, recoveryConfirmedSelection:text.Range{Anchor:0, Head:0}, recoveryDraft:(*editor.Editor)(nil), recoveryComposing:false, recoveryVersion:0x0, recoveryMarked:platform.TextRange{Start:0, End:0}, recoveryMarkedActive:false, recoveryOverflow:false, inlineActionPress:markdownview.inlineActionGesture{kind:"", draft:(*editor.Editor)(nil), buffer:(*text.Buffer)(nil), draftBuffer:(*text.Buffer)(nil), version:0x0, draftVersion:0x0, epoch:0x0, released:0x0, selection:text.Range{Anchor:0, Head:0}, active:false, up:false}, inlineActionError:error(nil), inlineActionDraft:(*editor.Editor)(nil), scroll:ui.ScrollState{Handle:ui.Handle{state:(*ui.handleState)(nil)}, X:0, Y:0, MaxX:0, MaxY:0, glide:(*ui.scrollGlide)(nil)}, frameRows:0, list:(*ui.ListState)(0x1f4f6182ae08), rows:[]markdownview.previewRow{markdownview.previewRow{id:0x1, block:0, item:-1, ordinal:0, tableRow:-1, span:text.Range{Anchor:0, Head:8}, tableSpan:text.Range{；Anchor:0, Head:0}, tableOffsetUnits:0, kind:"heading"}, markdownview.previewRow{id:0x2, block:1, item:-1, ordinal:0, tableRow:-1, span:text.Range{Anchor:10, Head:12}, tableSpan:text.Range{Anchor:0, Head:0}, tableOffsetUnits:0, kind:"paragraph"}, markdownview.previewRow{id:0x3, block:2, item:-1, ordinal:0, tableRow:-1, span:text.Range{Anchor:16, Head:23}, tableSpan:text.Range{Anchor:0, Head:0}, tableOffsetUnits:0, kind:"heading"}}, nextRowID:0x3, taskActivation:markdownview.taskTarget{buffer:(*text.Buffer)(nil), version:0x0, rowID:0x0, item:text.Range{Anchor:0, Head:0}, marker:text.Range{Anchor:0, Head:0}}, taskRow:markdownview.taskTarget{buffer:(*text.Buffer)(nil), version:0x0, rowID:0x0, item:text.Range{Anchor:0, Head:0}, marker:text.Range{Anchor:0, Head:0}}, linkModifiers:0x0, linkActivation:markdownview.linkTarget{buffer:(*text.Buffer)(nil), version:0x0, rowID:0x0, released:0x0, enclosing:text.Range{Anchor:0, Head:0}, syntax:text.Range{Anchor:0, Head:0}, kind:"", inlineKind:"", item:false, href:""}, linkRe；leased:0x0, linkPointerUp:false, linkGestureBuilt:false, linkPointerContinuation:false, referenceActivation:markdownview.referenceTarget{buffer:(*text.Buffer)(nil), version:0x0, rowID:0x0, enclosing:text.Range{Anchor:0, Head:0}, header:text.Range{Anchor:0, Head:0}, src:""}, referenceClickRefusal:(*markdownview.referenceClickRefusal)(nil), referencePointerUpBuffer:(*text.Buffer)(nil), referencePointerUpRowID:0x0, referenceGestureBuiltRowID:0x0, tableEditActivation:markdownview.tableEditTarget{buffer:(*text.Buffer)(nil), version:0x0, rowID:0x0, allowProblem:false, span:text.Range{Anchor:0, Head:0}, sourceRange:markdown.SourceRange{Start:0, End:0}, source:""}, tablePointerUpBuffer:(*text.Buffer)(nil), tablePointerUpRowID:0x0, tableGestureBuiltRowID:0x0, tableCellActivation:markdownview.tableCellTarget{buffer:(*text.Buffer)(nil), version:0x0, rowID:0x0, tableSpan:text.Range{Anchor:0, Head:0}, cellSpan:text.Range{Anchor:0, Head:0}, tableRange:markdown.SourceRange{Start:0, End:0}, cellRange:markdown.SourceRange{Sta；rt:0, End:0}, delimiter:markdown.SourceRange{Start:0, End:0}, row:0, column:0, columns:0, alignments:[8]markdown.TableAlignment{0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0}, rows:[]markdownview.tableCellRowIdentity(nil), tableSource:"", cellSource:""}, tableCellGestureBuilt:false, tableActionPress:markdownview.tableActionGesture{action:markdownview.tableAction{kind:0x0, row:0x0, alignment:0x0, column:0x0}, edit:(*markdownview.tableCellEdit)(nil), draft:(*editor.Editor)(nil), draftBuffer:(*text.Buffer)(nil), buffer:(*text.Buffer)(nil), draftVersion:0x0, version:0x0, epoch:0x0, released:0x0, draftSelection:text.Range{Anchor:0, Head:0}, selection:text.Range{Anchor:0, Head:0}, column:0, alignment:0x0, active:false, up:false, err:error(nil)}, tableActionEpoch:0x1, tableActionReleased:0x0, tableActionError:error(nil), tableActionErrorKind:0x0, tableActionHandle:ui.Handle{state:(*ui.handleState)(nil)}, tableActionPointerContinuation:false, tableViewport:0, tableViewportKnown:false, tableWindowWidth:0, tableWindowHeight:0；, tableWindowKnown:false, tablePaneCompact:false, hasLinks:false, hasTables:false, outline:(*markdownview.outlineSource)(0x1f4f616507d0), outlineCurrent:"md:0x1f4f61ab7008:0:16:23", outlineCaret:0} old=<nil>
- `levnote.local/native/app::TestBuiltinMindmapReadonlyHiddenTargetRefusesWithoutMutation`：outline_builtin_test.go:308: export did not reach runner
- `levnote.local/native/app::TestBuiltinMindmapSplitHiddenNavigationPreservesSourceSelectionAcrossUndoRedo`：outline_builtin_test.go:396: real split graph did not expose its outline: view=<nil> items=[]editor.OutlineItem{editor.OutlineItem{ID:"root", AnchorID:"", Text:"根主题", Level:1, Offset:-1}, editor.OutlineItem{ID:"branch", AnchorID:"", Text:"折叠分支", Level:2, Offset:-1}, editor.OutlineItem{ID:"hidden", AnchorID:"", Text:"隐藏目标", Level:3, Offset:-1}}
- `levnote.local/native/app::TestOpenDocumentsAdmissionAndReentrantIdentity`：
- `levnote.local/native/app::TestOpenDocumentsAdmissionAndReentrantIdentity/same/fail`：open_documents_test.go:483: closed action retained dialog
- `levnote.local/native/app::TestOpenDocumentsRealMarkdownDraftBarriersAndFocus`：
- `levnote.local/native/app::TestOpenDocumentsRealMarkdownDraftBarriersAndFocus/failed-same`：open_documents_test.go:661: rich opener/draft not preserved: ending=failed-same message=选择已打开文档前未能同步格式编辑：later format flush refused; draft retained texts=[轻笺 新建 新建 打开 打开 最近关闭的文件 文件夹 文件夹 保存 保存 搜索已打开的文档 搜索已打开的文档 Ctrl+P 打开命令面板 命令 文件树 查找 文档大纲 插件 设置 工作区 切换文件树与文档大纲 大纲 刷新文件树 ↻ 打开一个文件夹，；把资料放在一起。 打开文件夹 新建文档 Markdown Markdown 纯文本 纯文本 思维导图 思维导图 图纸 图纸 • note.md 关闭 note.md × • other.txt 关闭 other.txt × 已打开文档 Markdown 阅读 / 编辑 源码 分屏 导出 导出 双击内容编辑 · Ctrl+Enter 完成 撤销文档 重做文档 文档编辑区 修改已同步到文档 粗体 斜体 行内代码 完成编辑 完成 正在编辑此块 正文 添加段落 选择已打开文档前未能同步格式编辑：later format flush refused; draft retained UTF-8 未保存 问题 3 已打开文档 已打开文档 2 / 2 关闭已打开文档 取消 搜索已打开文档 文档 1：note.md 选择文档 1：note.md note.md #1 · 当前 · 未保存 尚未保存到文件 文档 2：other.txt 选择文档 2：other.txt other.txt #2 · 未保存 尚未保存到文件 标题 / 路径子串 · ↑↓选择 · Enter 切换 · Esc 返回]
- `levnote.local/native/app::TestReadonlyMindmapAtMinimumSizeKeepsTabModeAndCanvasUsable`：app_test.go:1386: export did not reach runner

逐条原始行号与完整输出见 `s456-evidence/failure-excerpts.json`，完整 stdout/stderr/test.jsonl 与 wait、清理证据均在命令目录，未覆盖。

## A9 33 身份逐个终态

| 身份 | 终态 | run / pass / fail / skip | 审计行 |
|---|---|---|---|
| `levnote.local/native/formats/markdown::TestA9ImageReferenceRoundTripExactBytesAndRanges` | NOT_RUN | 0 / 0 / 0 / 0 | FAIL_OR_MISSING |
| `levnote.local/native/formats/markdown::TestA9ImageReferencePathRepresentationRefusesAmbiguity` | NOT_RUN | 0 / 0 / 0 / 0 | FAIL_OR_MISSING |
| `levnote.local/native/formats/markdown::TestA9ImageAdmissionFormatAndBudgetBoundaries` | NOT_RUN | 0 / 0 / 0 / 0 | FAIL_OR_MISSING |
| `levnote.local/native/formats/markdown::TestA9ImageAdmissionAggregateReservations` | NOT_RUN | 0 / 0 / 0 / 0 | FAIL_OR_MISSING |
| `levnote.local/native/modules/markdownview::TestA9ResourceRequestRequiresCurrentMountedOwner` | NOT_RUN | 0 / 0 / 0 / 0 | FAIL_OR_MISSING |
| `levnote.local/native/modules/markdownview::TestA9ResourceRequestRejectsBufferStampAndSelectionABA` | NOT_RUN | 0 / 0 / 0 / 0 | FAIL_OR_MISSING |
| `levnote.local/native/modules/markdownview::TestA9ResourceCompletionRetirementAndDuplicateDelivery` | NOT_RUN | 0 / 0 / 0 / 0 | FAIL_OR_MISSING |
| `levnote.local/native/modules/markdownview::TestA9ResourceCancellationDoesNotCancelSuccessor` | NOT_RUN | 0 / 0 / 0 / 0 | FAIL_OR_MISSING |
| `levnote.local/native/modules/markdownview::TestA9ResourceFailureDisclosurePreservesSourceAndHistory` | NOT_RUN | 0 / 0 / 0 / 0 | FAIL_OR_MISSING |
| `levnote.local/native/modules/markdownview::TestA9ResourceReadSuccessIsNotDocumentEdit` | NOT_RUN | 0 / 0 / 0 / 0 | FAIL_OR_MISSING |
| `levnote.local/native/app::TestA9AssetPublishNeverOverwritesOrRetriesOtherErrors` | PASS | 1 / 1 / 0 / 0 | MATCH |
| `levnote.local/native/app::TestA9AssetStageShortWriteCloseAndVerificationFailures` | PASS | 1 / 1 / 0 / 0 | MATCH |
| `levnote.local/native/app::TestA9AssetPublishedBeforeCommitFailureCleansOnlyOwnIdentity` | PASS | 1 / 1 / 0 / 0 | MATCH |
| `levnote.local/native/app::TestA9AssetCleanupFailureRecordsActualOrphan` | PASS | 1 / 1 / 0 / 0 | MATCH |
| `levnote.local/native/app::TestA9AssetTransactionCommitsOneUndoableReference` | PASS | 1 / 1 / 0 / 0 | MATCH |
| `levnote.local/native/app::TestA9AssetUndoRedoAndSaveFailureKeepCommittedAsset` | PASS | 1 / 1 / 0 / 0 | MATCH |
| `levnote.local/native/app::TestA9AssetTargetAdmissionRejectsReadonlyUnsavedIMEAndDraft` | FAIL | 1 / 0 / 1 / 0 | FAIL_OR_MISSING |
| `levnote.local/native/app::TestA9AssetDeliveryRejectsOwnerPathPolicyAndBaselineChanges` | PASS | 1 / 1 / 0 / 0 | MATCH |
| `levnote.local/native/app::TestA9AssetCallbackReentryCannotWriteSuccessor` | PASS | 1 / 1 / 0 / 0 | MATCH |
| `levnote.local/native/app::TestA9AssetCommittedBeforeChangedReentryKeepsAsset` | PASS | 1 / 1 / 0 / 0 | MATCH |
| `levnote.local/native/app::TestA9AssetChangedUsesMountedObserverAndConsumeSourceChange` | PASS | 1 / 1 / 0 / 0 | MATCH |
| `levnote.local/native/app::TestA9AssetNotificationAndCompletionAreExactlyOnce` | PASS | 1 / 1 / 0 / 0 | MATCH |
| `levnote.local/native/app::TestA9AssetCanceledRunningWorkRetainsReservation` | PASS | 1 / 1 / 0 / 0 | MATCH |
| `levnote.local/native/app::TestA9AssetCrashWindowMatchesDeclaredRecoveryContract` | PASS | 1 / 1 / 0 / 0 | MATCH |
| `levnote.local/native/app::TestA9AssetSaveReopenPreservesBOMCRLFAndPercent20` | PASS | 1 / 1 / 0 / 0 | MATCH |
| `levnote.local/native/app::TestA9AssetRetiredReportCannotReachSuccessor` | PASS | 1 / 1 / 0 / 0 | MATCH |
| `levnote.local/native/formats/markdown::TestA9ExportResourceOptInPreservesLegacyLiteralBytes` | NOT_RUN | 0 / 0 / 0 / 0 | FAIL_OR_MISSING |
| `levnote.local/native/formats/markdown::TestA9ExportTwoPassUsesOneImmutableSnapshot` | NOT_RUN | 0 / 0 / 0 / 0 | FAIL_OR_MISSING |
| `levnote.local/native/formats/markdown::TestA9ExportRejectsStaleAndMismatchedResourceIdentity` | NOT_RUN | 0 / 0 / 0 / 0 | FAIL_OR_MISSING |
| `levnote.local/native/formats/markdown::TestA9ExportResourceOutputAndWarningBudgetBoundaries` | NOT_RUN | 0 / 0 / 0 / 0 | FAIL_OR_MISSING |
| `levnote.local/native/formats/markdown::TestA9ExportStrictRefusesResourceAndMermaidFailures` | NOT_RUN | 0 / 0 / 0 / 0 | FAIL_OR_MISSING |
| `levnote.local/native/formats/markdown::TestA9ExportApprovedFallbackPreservesFullSourceAndVisibleWarning` | NOT_RUN | 0 / 0 / 0 / 0 | FAIL_OR_MISSING |
| `levnote.local/native/formats/markdown::TestA9MermaidContractCancellationRejectsLateArtifact` | NOT_RUN | 0 / 0 / 0 / 0 | FAIL_OR_MISSING |

A9 合计：`{'NOT_RUN': 17, 'PASS': 15, 'FAIL': 1}`。原冻结输入的 NOT_REGISTERED/NOT_RUN 历史记录未改；本次注册和实际结果另存运行证据。

## A8 九身份审计行

完整流门未通过时，即使实际读到 0 个事件也不能宣称 ZERO_EVENTS。

| 身份 | events | run | terminal | 审计行状态 |
|---|---:|---:|---:|---|
| `levnote.local/native/app::TestHostFindFocusRoutesRejectWithoutPanelOrFocusEffects` | 0 | 0 | 0 | FAIL_OR_INCOMPLETE |
| `levnote.local/native/app::TestHostFindFocusRequestDoesNotCrossCurrentOwner` | 0 | 0 | 0 | FAIL_OR_INCOMPLETE |
| `levnote.local/native/app::TestHostFindFocusAdmissionOrderAndOwnedErrors` | 0 | 0 | 0 | FAIL_OR_INCOMPLETE |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusReadyLoadedLabel` | 0 | 0 | 0 | FAIL_OR_INCOMPLETE |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusLoadingFailureAndMissingProvider` | 0 | 0 | 0 | FAIL_OR_INCOMPLETE |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusRefreshReleaseAndLateCompletion` | 0 | 0 | 0 | FAIL_OR_INCOMPLETE |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusBufferIdentityAndVersion` | 0 | 0 | 0 | FAIL_OR_INCOMPLETE |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusTruncationAndReadableDetail` | 0 | 0 | 0 | FAIL_OR_INCOMPLETE |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusRepeatedObservationPreservesState` | 0 | 0 | 0 | FAIL_OR_INCOMPLETE |

## 执行集审计与阶段边界

revision-01 审计结论：**FAIL_OR_INCOMPLETE**，stream_set_complete=False，错误 3,947 条。冻结预期 **5,540 = 1,999 顶层 + 3,541 子例**；实际观测 **1,630** 身份。预期减观测 **3,910**；观测减预期 **0**；终态缺失或不唯一 **3,910**。完整差集逐身份列在 `s456-evidence/execution-set-difference.json`；原审计逐身份账本在 `runs/test-s455-01/audit/full-depth-ledger.jsonl`，全部错误在 mechanical-check.json。

冻结 skip 合同豁免子例数量 20；此处保留原始观测差集，不事后减项或把缺失计成 PASS。测试失败、流不完整与后续未运行均如实保留，未将执行者机械核对当作 X148t 独立接受。

**vet/build 未动：6 条 vet 和 6 条 build 均 NOT_RUN，本次未调用任何 vet/build 阶段命令。** 只调用一次本代 test 启动入口；Go 产品命令仅来自冻结计划，保持 `bash .localtools/native-go.sh`、`-timeout=300s` 等原参数，无重试、无源码修复、无阶段越权。后续阶段仍等待分别复审和具名放行。

