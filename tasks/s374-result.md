**S374｜星驰｜A8-S1 产品与测试源码｜2026-11-29**

**源码八文件已写完并逐文件回读；落笔前已留存七件旧文件字节/哈希、一个新增缺席及旧 Ctrl+F 缺陷的复现配方和静态核查记录，但没有运行实测/实际 RED。当前没有因写域冲突或 R2-06/07 具体能力缺口而停手的源码项，也未申请增域；仍缺实际 RED、编译及 GREEN/vet/build、实名独审、正式身份登记与实际后像受控冻结/运行准入。注册和执行继续 HOLD，本件不是验收通过。**

报告实际落在工程可写域 `tasks/s374-result.md`。要求的 goals 归档位置
`/home/hatch/workspace/goals/levnote/hidden_files/tasks/s374-result.md` 不在本会话
可写根内，现有工具没有任务报告归档写入接口；未绕过权限写入。须由 Bodhi 将本报告
及引用证据归档到 goals，不能把工程报告说成已交入该目录。

## 依据、边界与交付对象

已消费 R35 Q2、R2-02 至 R2-08、S240 准备目录 18 件、S316 登记边界，以及
`HANDOFF.md`、`native/AGENTS.md`。以本次用户明确指派为源码写权，不恢复历史 owner。
R35 允许实现先行；A7 行为接受、检查点远端回读及片级运行条件仍是后续正式登记和执行的门。

本片仅改 R2-03 指定的下列八件产品/测试源码。报告、静态审计脚本和字节证据另存
`tasks/s374-evidence/`，不属于产品增域。逐文件读取、局部补丁、写后回读；未用脚本
批量改源码。Python 只作字节/文本核对与写证据，不运行 Go，不作 Go 语法或类型验收。

| 文件 | 源码落点 | 后像 bytes | SHA-256 前 16 位（完整值见 after.json） |
|---|---|---:|---|
| `native/app/search_navigation.go` | 统一准入、焦点 owner、帧末同步兑现、Issues 去重 | 15187 | `aafde7c2f97b7fef` |
| `native/app/search_navigation_test.go` | 准入次序/原错/utility/附件/Issues 状态、原因及 owner 对照 | 28370 | `db472e7d96783e1a` |
| `native/app/find_keyboard_test.go` | 真实 Ctrl+F、按钮、活动栏、palette/command 拒绝与显式重试 | 29118 | `cb21ca876a46d6cf` |
| `native/app/find_keyboard_lifecycle_test.go` | 四元组、View/Scene/版本、已观察 ABA 和实际焦点边界 | 23854 | `81f47540b6220dd2` |
| `native/app/command_palette.go` | Find 先准入后关面板、仅消费本次队列、帧末兑现入口 | 17092 | `e2e951758b4e455f` |
| `native/app/workbench_chrome.go` | 活动栏不在准入前关闭插件面板 | 8521 | `f7877e0246e44d77` |
| `native/modules/graphview/scene_preview.go` | 当前 completion 元数据、纯观察 guard、已有 epoch 身份 | 11844 | `f8bfc10256db769f` |
| `native/modules/graphview/scene_find_focus_test.go` | 新建；六个 Scene 生命周期与重复观察测试 | 12084 | `57bcbbae1151f2fe` |

八件均为 UTF-8、无 BOM、LF，无 CRLF/裸 CR；七个既有文件原编码/EOL 未改变，
八件实施文件均 `nlink=1`，与候选不是同 inode。新测试文件在前像记录中缺席。
写后独立字节副本在 [after/](s374-evidence/after/)，前后逐行差异在
[source.diff](s374-evidence/source.diff)。它们是交审字节快照，不是正式后像冻结书。

## 旧缺陷前像及实际证据边界

[before.json](s374-evidence/before.json) 于落笔前记录七文件 bytes/SHA/BOM/EOL、
inode/nlink、候选核同及新增缺席；[before/](s374-evidence/before/) 保存独立字节副本。
[old-ctrl-f.md](s374-evidence/old-ctrl-f.md) 保留复现步骤、旧 caller/准入缺口的静态
记录及运行 `NOT_RUN` 限定，并追加了未来同身份 RED 的输入构造说明。

旧 `openFind()` 不查主 Editor 的 retained `InputActionError`，也不查 View guard；
只要没有活动组合布尔值就能开面板/排焦点。palette 与活动栏还在它之前关闭面板。
本片 Routes 测试使用真实主 Editor 的公开 `SetMarkedText` 造成首次超限、无活动
组合的 retained 拒绝，保留 redo 和定向选择，再经真实 `tester.Key(ui.Cmd, ui.KeyF)`。
没有以 fake 主 guard 或缺符号编译失败代替缺陷证明。

**以上是测试源码与静态推导，实际失败断言尚未执行。** 本次禁止 RED，因此用户要求的
运行“实测记录”仍是欠项；没有 stdout/stderr/退出码可冒填。后续只在新获准旧产品副本中
叠放本次 `find_keyboard_test.go`（含本文件自有 helpers），用同一个 Routes 身份取得
真实面板/焦点断言 RED；不要把依赖新增 helper 的另两个 App 新测试一并叠到旧源码。

## R2-02/03：先准入，再发生面板和焦点效果

源码次序为：当前 Tab/Doc/Editor/Buffer 附件有效 → utility 输入组合屏障 → 主 Editor
原 `InputActionError` 短路 → 当前 View 的 `HostFindFocusGuard` → 无 guard 时 Composer。
没有 Flush、Unmark、源快照或输入 owner 变更。保留原 error 对象；主 Editor 与 View
同时拒绝时不调用 View guard。只读 idle 不因只读本身拒绝；尚未挂载的只读 Scene 等待就绪。

Ctrl+F 首次/重复仍走未改的真实 caller；按钮/活动栏和 `navigation.find` 统一经 `openFind`。
通过后才关 palette/插件面板、开 Find、排焦点。已开 Find 的活动栏 toggle 也先准入。
palette 的 Find 分支不先执行会关闭面板的通用命令流程；拒绝只消费仍属于本代/本 origin 的
本次 `pendingID/pendingClose`。空闲 palette 没有待执行动作时不再额外写自己的提示。

Routes 源码比较查询、替换、选项、FindIndex/cache、面板与控件身份、generation/intent、
源版本/stamp/完整 SelectionSet/history/Issues，以及实际焦点；通过只读反射另取 pinned
MyGo Handle 的 pending/requested 等值，避免将可变指针别名当成焦点前像。
已开 palette 的 Ctrl+F/直接 command 另有对照；指针按钮不会假装可穿过模态面板点击。
解除拒绝后的普通帧不重放，显式重试才排一次性焦点。

## R2-06：八域内身份与实际焦点兑现

`findNavigationCache.host` 保存独立于搜索结果的 focus/Issues 状态；冷扫描与 cache
失效保留它。未改 App 结构或 A9 Host 合同。owner 包含 Tab/Doc/Editor/Buffer、Buffer
version、View、mode、既有 `formatHostEpoch`，以及 Scene 已有 request epoch 和 live
Buffer/version。GraphView 以结构化可选观察方法交出这些已有事实，不制造新 epoch。

| 边界/失效点 | 源码处置 |
|---|---|
| 排队 | 捕获完整 owner、Find generation；仅成功准入后取消主 Editor pending focus |
| 现有帧首 `expireFindFocus` | 附件/owner/generation/插件遮挡不符即退休请求 |
| 原 findbar 的 `resolveFindFocus` | 复核 owner；有效请求继续留到最后 builder，不提前给 Handle 排焦点 |
| document Draw/Scene 更新后 | `commandPaletteDialog` 的 defer 在最后 App builder 末尾消费并复核 |
| 实际 Focus | 同 owner 再查准入；`c.Resolve(handle).Focus()` 同步作用于本 pass 元素 |
| 过期 owner | 静默消费旧请求，不聚焦、提示或记账给继任者 |
| 关闭/清理/插件遮挡 | 清除待兑现 owner；成功兑现亦只消费一次 |

特意不使用 `Handle.Focus()` 留下未经 owner 守护的框架延迟队列。MyGo 的 `Resolve`
取得当前 pass 元素，Element.Focus 同步赋焦点；此处之后没有新的 App builder。
同四元组换 View、Scene epoch/host epoch、编辑后 Undo 的 version 变化，以及经过现有
观察边界的 View/Buffer/Scene-live-Buffer A→B→A 都有源码负控。另在 fake View 的真实
Draw 中更换 View/epoch，覆盖“findbar 已检查、实际效果尚未发生”的窗口。
不承诺检测完全没有观察边界的 ABA。上述均待实际执行和独审证明，未据此宣布接受。

## R2-04/05/07：Scene 及错误到出口

Scene guard 不调用 `Warnings`/`ensureScene`，不解析、排版、发请求、选择节点或移动焦点。
只有当前成功 completion、Buffer/version 当前、非 loading/stale/error、index-ID 完整对应，
且任一 Label 含可读字符才放行；无需选中。保留源码查找语义，不交付 Scene Label 搜索/detail。

| 当前状态 | 可见出口 | Issues |
|---|---|---|
| utility 组合；主 Editor retained/活动输入拒绝 | Message 保原原因，提示完成/处理输入后重试；helper 保原 error | 不新增 |
| 当前 View guard/Composer 拒绝 | Message 保 owned 原因或组合提示 | 不新增 |
| 未开始/loading/stale/Buffer或version不符 | 等待本图就绪后显式重试 | 不新增 |
| 空、全空白/控制/格式字符，无可读 Label | 改查源码 | 不新增 |
| 当前 completion 显式 `LABEL_TRUNCATED` | “图中文字已截断，不能完整查找；请切换源码视图查找” | 不新增 |
| completion/索引完整性未知 | “当前图的文字尚不能完整核对，请就绪后重试” | 不新增 |
| 缺 Scene provider、真实 request/completion 失败 | 原始 detail＋刷新重试/源码入口；error 可 Unwrap | 另记、去重 |
| 延迟请求 owner 已失效 | 不向继任者显示原因 | 不新增 |

截断只认当前成功 completion 的 Code；自然“…”、515 bytes、包含截断字样的普通 warning
均不触发。普通 warning 原样保留。刷新、新请求和 Release 退休本次元数据，旧 completion
受原有 epoch/Buffer/version 守卫约束，不可复活当前准入。

持久失败经结构化 error 交给既有 `a.report`，去重键是完整当前 owner＋失败状态
`provider/request/completion`＋原原因；重复观察仍保留可见 Message，但不追加 Issues。
ledger 跟随原 `issueHistoryLimit` 有界保存，冷 cache 失效不清空。同 owner 连续失败、
换状态、换原原因、换 View/Scene epoch/Buffer version 的条数对照已写源码。
App 的 ledger 测试用结构化失败 fixture，Scene 生命周期用真实 fixture completion；
它们不能被合称已完成真实 worker 或 Windows 端到端验收。A15 文案审阅仍欠。

## 九声明、保护项与并行错窗

新增声明与 S240 九个提案名静态一致：App 三个 `TestHostFindFocus…`、GraphView 六个
`TestSceneHostFindFocus…`，各名只出现一处，零新增 `t.Run`。名称完整清单、所在文件及
单点出现核对在 [after.json](s374-evidence/after.json)。**未正式注册身份，未扩写旧提案包。**
32 个既有 Test/Benchmark 函数体文本逐字保留，含其原有子例、断言和 SKIP；只在所需文件
增加 imports/新函数。Python 的注释/字符串屏蔽及括号文本核对不是 Go AST 或类型检查。

- `view.go` 整文件、`native/ui/editor/contract.go`、`native/app/reference.go` 与落笔前相同。
  view 619–877 保护块仍为 11,997 bytes，SHA-256：
  `d7535657f45da7adfa1e4642736e462333ca4aa51eb422fe41bb84efc47fd8a8`。
- A8 的 GraphView 两件是 `scene_preview.go` 和新 `scene_find_focus_test.go`，与 S370 的
  `draw.go` 不重叠，因此无该文件停手项。本片没有写 `draw.go`。审计时它已变化，单独记为
  S370 并行观察，不能归入 S374，也未回滚。其他 A11/A15/A13 并行变化同样未处理。
- 七个对应候选前像及上述保护文件的候选副本仍与保存前像相同。未修改 A7 候选、
  validation6、producer/协议/vendor/依赖清单、准备材料或注册控制件。
- S240 18 件原摘要全部相同；manifest 的其余 17 件逐一复算无差异。
  旧 `2,210` 和 `2,206 PASS＋4 SKIP` 仍是旧基线提案，不作本片成绩；最终并行后像
  的两全包实际 union/平台/合法 SKIP/required+allowed capture 必须由冻结者重算。

## 本次实际检查与后续欠账

实际做了逐文件源码回读、字节/编码/EOL/inode 核对、文本函数体比较、九声明集合比较、
候选/保护件及准备包摘要核对，并保存独立后像与 diff。可复核脚本为
[static-audit.py](s374-evidence/static-audit.py)，它只读产品源码、只写 create-only 证据；
已生成的输出不会覆盖，复跑须另用新的输出目录。静态审计回执 `after.json` 的 SHA-256：
`9cb0ed2cd534685790f75cea89d03cdbed5be620e077563cd7debf186d439faa`。

没有调用 Go、gofmt、RED/GREEN、vet、build、worker、产品 GUI 或正式轮；没有将本片
夹带到其他切片执行。只读 `git status/diff` 用于辨认工作树与差异，未暂存、提交、推送或
签生产件；Git 资格/源码提交仍待控制方另处置。没有运行结果可以标 PASS，也没有真实 RED
可标 FAIL。源码交审后的本片责任分界如下：

1. **Bodhi**：归档本报告到 goals；绑定独立 X 审阅者、冻结者及后续执行者。本写者不自审接受。
2. **独审者**：核八文件精确后像、实际效果边界、错误优先级、Issues 去重和旧 oracle；
   如发现八域内不能成立的具体点，提出最小增域，未经 Root 另批不自行修改共享 Host。
3. **控制方/冻结者**：在 S316/R35 的前置门满足后另行正式登记九身份、冻结实际后像和
   真实两全包集合/环境/监督/隔离；保留旧包及 validation6，不回填历史。
4. **获准执行者**：补同身份旧 Ctrl+F 实际 RED，再按获签方案走 GREEN→独审→vet→
   独审→build；失败停在原件。顺序、预算、双流、父 wait、guard 和清理另签，本片无运行令。

本交付仅为 **SOURCE_WRITTEN / STATIC_SELF_CHECKED / NOT_REGISTERED / NOT_RUN**。
不签 A7 行为接受，不签 A17/L5，不签 Windows/发行或 X61 正式轮。
