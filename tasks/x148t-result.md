# X148t · Freeze-06 test 阶段复审

**阶段裁定：FAIL。** 原始 JSONL 有 10 个 FAIL，且 test-01 退出 1；这不是完整 test 通过。复审范围为只读；未改文件，未运行 Go。

## 1. 执行完整性：PASS（有一项记录一致性备注）

- X148s 原件、项目副本与归档逐字节一致，均为 4,412 B、SHA-256 `8a26fd63…da5a65`；`X148s`、`PREFLIGHT_PASS`、Freeze-06 内容门均通过。见 [归档核验](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-06/s456-evidence/archive-verification.json)。
- 启动前后各 **17,719/17,719 pins 匹配**，零差异；启动前后输入守卫均 `match=true`（17,350 文件、1,838 目录），运行期 12 份守卫也全部通过。见 [前 pin 汇总](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-06/s456-evidence/prelaunch-pin-summary.json) 与 [后 pin 汇总](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-06/s456-evidence/postlaunch-pin-summary.json)。
- 只启动 test-01；其退出 1 后按纪律停止，**27 条测试命令未运行**，无重试、无续跑。清理完成且 Go 槽已释放。`vet`、`build` 均未调用。
- 备注：run 目录内沿用的 `run.json`/`run-final.json` 仍写着旧 `S435b`、Freeze-01、X148e。当前授权、launcher invocation 和路径绑定则指向 S456 / Freeze-06 / X148t。该旧元数据不应当作本代身份依据；现有证据不足以推翻实际执行绑定，但记录值得后续清理。

test-01 的终态为 **1,594 PASS / 10 FAIL / 26 SKIP**。此外，审计器统计的是 **3,910 个预期测试身份 NOT_RUN**；这与 **27 个未启动的命令**是两个口径。

## 2. 十个 FAIL 逐项裁定

原始行号均指 [test-01/test.jsonl](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-06/runs/test-s455-01/commands/test-01/test.jsonl)。

| JSONL 身份与证据 | 裁定、机制与最小写域 |
|---|---|
| `TestReadonlyMindmapAtMinimumSizeKeepsTabModeAndCanvasUsable`，行 196–200 | **FAIL · 产品路径缺陷信号，根因待定位。** `Tester.Frame()` 后 5 秒仍未见受控 exporter 请求。场景请求须由只读 View 的绘制路径发起；目前证据说明该 760×480 场景未把请求送到 runner。测试 exporter 声明 `windows/amd64`，故不能据此归咎 Linux 平台差异。S454 加一帧未解决问题。建议先查 `native/app/view.go` 的 View 挂载与 `native/modules/graphview/scene_preview.go` 的场景启动；补充断言记录 View 是否挂载及错误状态。 |
| `TestA9AssetTargetAdmissionRejectsReadonlyUnsavedIMEAndDraft`，行 2172–2176 | **FAIL · 测试后置断言错误，不是已证实的产品回归。** 这是 A9 **批次③ R51 admission 优先级合同**身份。当前三次纯检查均返回 `ResourceDraftNotReady/source-mutation-readiness`；源快照、版本、历史、选择、dirty、IO 与 reservation 不变。失败落在后置 `AccessByRole(...).Value == "新草稿"`：该用例通过 `tester.Compose()` 输入仍在进行的 IME 组合；`Compose` 表示预编辑文本，`Value` 不是合适的未提交组合文本判据。见 [A9 测试断言](/home/hatch/workspace/projects/LevNote/native/app/markdown_image_reference_app_test.go:1239) 与 [Compose 语义](/home/hatch/workspace/projects/LevNote/native/vendor/github.com/egoist/mygo/ui/headless.go:1029)。最小写域是该测试：以 marked range / draft 状态验证组合文本保留，或明确先提交组合再查 `Value`。不要因此改回 `assets.go` 的 admission 顺序。 |
| `TestOpenDocumentsAdmissionAndReentrantIdentity`，父身份行 2753 | **FAIL · 产品缺陷。** 父身份因其子例失败。见下行同一根因。 |
| `TestOpenDocumentsAdmissionAndReentrantIdentity/same/fail`，行 2723–2727 | **FAIL · 产品缺陷。** 同一文档选择遇到 flush 错误后，`activateOpenDocument` 在 `flushSeamErrorReported` 分支直接返回，未关闭 picker；测试报 `closed action retained dialog`。最小产品写域为 [open_documents.go](/home/hatch/workspace/projects/LevNote/native/app/open_documents.go:301)：错误已报告、草稿仍保留时关闭选择器并恢复原编辑上下文。 |
| `TestOpenDocumentsRealMarkdownDraftBarriersAndFocus`，父身份行 2799 | **FAIL · 产品缺陷。** 父身份由 `failed-same` 子例失败导致；草稿仍保留，但选择器仍显示，焦点未回到编辑器。 |
| `TestOpenDocumentsRealMarkdownDraftBarriersAndFocus/failed-same`，行 2792–2797 | **FAIL · 产品缺陷。** 同为 picker 的 flush 错误早退路径；最小产品修复与前两项相同。一次产品修复应覆盖这 **4 个 JSONL 身份**。 |
| `TestBuiltinMarkdownPreviewFlushesDifferentDraftThenNavigatesWithoutModeChange`，行 2813–2817 | **FAIL · 产品预览呈现缺陷信号。** `Tester.Texts()` 中有目标标题，但没有正文目标“草稿段落”，所以组合动作尚未发生。Markdown 正文由 `markdownview` 的 RichText 行绘制；建议检查 [blocks.go](/home/hatch/workspace/projects/LevNote/native/modules/markdownview/blocks.go:30) 与预览行列表/可视区域，确认正文行在首帧可见。当前证据不足以断言是单纯测试查找错误。最小候选写域为 Markdown 预览列表/行绘制及该测试。 |
| `TestBuiltinMarkdownSplitNavigatesExistingViewAndRevealsUTF16Offset`，行 2818–2830 | **FAIL · 产品挂载/导航生命周期缺陷信号。** 分屏经过测试帧后捕获到的 `tab.View` 仍为 nil；outline 导航后才出现 `markdownview.View`，因此“保持已有 View”的断言失败。应查 [view.go 挂载路径](/home/hatch/workspace/projects/LevNote/native/app/view.go:640)；导航中的直接 `Adapter.Create` 路径也需核查是否绕过标准 Host attach。最小候选写域为 app 挂载/导航与本用例。 |
| `TestBuiltinMindmapReadonlyHiddenTargetRefusesWithoutMutation`，行 2839–2843 | **FAIL · 产品只读场景启动缺陷信号，根因待定位。** 5 秒内没有受控 exporter 请求，后续只读隐藏节点断言未执行。有效 UI 帧下应由 `sceneView` 触发 BeginScene；与前项及最小窗口失败一样，先核查只读 View 挂载、scene provider 绑定和错误记录，不能只再加一帧当作已修复。最小候选写域为 app/graphview 场景启动及该测试。 |
| `TestBuiltinMindmapSplitHiddenNavigationPreservesSourceSelectionAcrossUndoRedo`，行 2848–2852 | **FAIL · 产品分屏挂载缺陷信号。** outline 已列出 root/branch/hidden 三项，但分屏帧后 `tab.View==nil`，未能形成真实图形视图；这不是只读 exporter 场景，也没有证据支持“缺受控 exporter”解释。查 app 分屏挂载路径，最小候选写域为 `native/app/view.go` 与本测试。 |

### 与 S454 修复及既往观测的关系

当前 R51 优先级检查已越过 Freeze-05 的旧失败点：S445 原 JSONL 在同一 A9 身份报的是 `input-not-ready`，没有到达本轮的 IME/UI 后置断言。最小尺寸用例在 Freeze-05 已失败，本轮补帧后仍失败；应视为 S454 测试修复不完整，而非新产品回归。cleanup 孤儿与 retired-report 两项本轮均通过。

对“此前未到达”需按运行代次限定：S445 Freeze-05 JSONL 对本轮其余八个失败身份均无 `run`/终态事件；当时在 A9 retired-report 挂起后停跑。**这证明它们没在紧邻的 Freeze-05 运行中到达，不证明它们从未在任何旧环境执行。** 历史材料显示 mindmap readonly hidden/minimum-size 用例曾列入较早失败清单；open-docs 两项也有 11 月独立运行通过记录。因此不应把这些说成首次执行或全新库存问题。可确认本轮新到达的是 Markdown preview/split、Mindmap split 和 picker 失败身份；A9 admission 与 minimum-size 身份则已在 Freeze-05 观测过。

## 3. 阶段与账本

- 阶段维持 **FAIL**；不具备 Freeze-06 test 通过或进入后续阶段的依据。
- A9 33 身份账本 **15 PASS / 1 FAIL / 17 NOT_RUN 正确**。唯一 FAIL 是批次③ R51 的 A9 admission 测试身份；即使其 R51 核心断言通过，整项因末尾断言失败，仍须记 FAIL。
- A8 九行全部 `FAIL_OR_INCOMPLETE` **正确**。流集合未完整，零事件不能记成 `ZERO_EVENTS`。

## 4. 修复决策与下一轮

A9 本片内的最小处理是修正 A9 测试的 IME 观测方式。四个 picker 失败共享 `open_documents.go` 一个错误分支；现在修它能一次解除四个身份，但会扩大到非 A9 产品写域。其代价是增加 picker 行为审查、回归验证与本片冻结输入变化；若交 A17，A9 本片边界较干净，但当前 app 测试仍会失败，不能据此让完整 test 阶段通过。

Markdown 正文呈现、Markdown/Mindmap 分屏挂载、readonly scene 未启动均不属于 A9 合同范围。可以由 Root 决定纳入本片，或记入 A17 分别处置；纳入会扩大跨模块审查和回归面，转 A17 则保留当前失败，且下一轮完整 app 套件仍不能判 PASS。这里不替 Root 扩大写域。

建议下一轮先由 Root 裁定是否处理 picker 与视图/scene 挂载缺陷；并行修正 A9 IME 测试断言。针对决定纳入的产品路径和相关测试做有界验证后，建立**新的冻结代和全新 run 目录**再跑完整 test；不复用 `test-s455-01`。本复审未运行 Go。

报告未能写入 goals 或项目 `tasks/`：当前会话提供的文件系统为只读。上文为 X148t 完整复审报告。