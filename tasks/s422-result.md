# S422｜A15 Tab 冻结-04 测试预期修复结果

- 执行者：星驰，S422；日期：2026-11-29（UTC）。
- 预先具名源码复审者：**X134**。本报告状态：**修复已写入并静态核对，待 X134 源码复审**；不宣告复审通过、冻结代成立、测试通过或片级接受。
- 已先通读 goals 任务目录 `x134j-result.md`，再核对 R39/R41 原文及实际 Editor/面板错误路径。沿用其“乙：测试预期缺陷”的定性；历史 Freeze-04 的 FAIL 不改签，A15-K12-TAB-001 保持 OPEN。
- **报告回退：** `/home/hatch/workspace/goals/levnote/hidden_files/tasks/` 不在本轮工具允许写入的根目录中。依派工授权，将报告写到项目 `tasks/s422-result.md`；没有尝试越权写 goals，也未申请额外权限。

## 唯一工程改动

文件：`native/app/source_language_rename_tab_a15_test.go`。
函数：`TestA15TabfixForeignInputsBlockTraversal`。

在公共 `sourceRenameInputError()` 非空检查之后，仅新增 `kind == "name-group"` 分支，取 `d.field.InputActionError()` 作为完整披露原因，并要求该错误非 nil。名称 Editor 对自身未结束的 group 先行拒绝 Tab，不经过 App 导航回调，因此不会产生后者“请先完成或取消名称输入：<原因>”包装。修复只使该场景预期对准实际准入出口；其余四场景继续使用完整应用包装错误。

面板原因断言本身、每键焦点/源/名称/屏障检查以及全部 cleanup/retired 检查逐字保留。仍使用本场景 API 返回的完整 `Error()` 文本；不是仅核对通用“名称”“未完成”等短子串，不接受空原因，也没有放宽为任意一个错误即可通过。

## 前像／后像字节与 SHA-256

| 对象 | bytes | SHA-256 |
|---|---:|---|
| 前像 | 25,304 | `7811d1f91b12e1176c6768d4b4563611b285b66e6805b67a51d783d16711cb7d` |
| 后像 | 25,529 | `0587e46750f9e3698133c1d886c0c1b3698315fdb56b3a47f06388777514aa4a` |

前像 420 个 LF，后像 425 个 LF；均无 CRLF。净增 225 bytes、5 行，删除 0 行。保留原有格式，没有运行 gofmt。前像/后像实存于：

- `tasks/s422-evidence/source_language_rename_tab_a15_test.go.before`
- `tasks/s422-evidence/source_language_rename_tab_a15_test.go.after`

目标文件在开工前已经是 Git 未跟踪文件，因此不能把普通 `git diff` 为空当成未修改证据。本报告的完整 diff 直接由本轮保存的精确前像与实际后像生成，未 git add，未重置既有工作。

## 完整 diff

```diff
--- a/native/app/source_language_rename_tab_a15_test.go
+++ b/native/app/source_language_rename_tab_a15_test.go
@@ -307,6 +307,11 @@
 		}
 		want := a.sourceRenameInputError()
 		if want == nil { t.Fatal("foreign input fixture has no gate error") }
+		if kind == "name-group" {
+			// The field rejects its own open group before the App navigation callback.
+			want = d.field.InputActionError()
+			if want == nil { t.Fatal("name-group fixture has no field input error") }
+		}
 		before := languageState(tab); value, history, stamp := d.buffer.String(), d.buffer.History(), d.buffer.ChangeStamp()
 		for _, mods := range []ui.Modifiers{0, ui.Shift} {
 			tester.Key(mods, ui.KeyTab)
```

独立 diff 文件：`tasks/s422-evidence/authorized-only.diff`。

## 逐项断言对照表

括号内行号均为当前后像的源码行号，仅供定位。标记“保持”的条件、调用、顺序与原始失败消息均未改字。

| 断言／隔离项 | 本次处理 | 理由与保留内容 |
|---|---|---|
| 公共 fixture 的屏障错误非空（309） | 保持 | 仍先调用 sourceRenameInputError() 并拒绝 nil；name-group 也必须通过该门。 |
| name-group 的预期错误来源（310–314） | 唯一语义修正；新增字段非空检查 | 仅 kind == "name-group" 时，把 want 改为 d.field.InputActionError()；字段自身先行拒绝发生在 App 导航回调之前。原字段原因当前为 an edit transaction is already open，且必须非 nil。 |
| 其余四场景的预期错误来源（308–314） | 保持 | source-preedit/source-retained/find/goto 均继续使用 sourceRenameInputError() 的完整包装错误；不匹配 name-group 分支。 |
| 面板披露完整预期原因（320） | 断言表达式逐字保持；仅 name-group 的 want 来源修正 | 仍为 !strings.Contains(a.sourceLanguage.message, want.Error()) 即失败；使用本场景门禁返回的完整 Error() 文本，没有替换为通用短词、空串、仅非空或多选 OR。 |
| Tab 与 Shift+Tab 逐键执行（316–321） | 保持 | 仍分别一次 Tab、一次 Shift+Tab，每次执行下列全部焦点、源、名称和屏障断言。 |
| 名称字段焦点（318） | 保持 | 每键后 a15Focus(t, tester, "本文件符号新名称")。 |
| 源状态（319） | 保持 | 每键后 languageUnchanged(t, tab, before)，仍使用同一 before 快照。 |
| 名称文本（315、320） | 保持 | 每键后 d.buffer.String() == value。 |
| 名称历史（315、320） | 保持 | 每键后 d.buffer.History() == history。 |
| 名称 ChangeStamp（315、320） | 保持 | 每键后 d.buffer.ChangeStamp() == stamp。 |
| 屏障仍在／不得代取消（320） | 保持 | 每键后 a.sourceRenameInputError() 仍须非 nil；name-group 的 BeginGroup 与清理 CancelGroup 原样保留，导航不得替它取消 foreign group。 |
| 五场景独立 fixture 与 setup（223–307） | 保持 | 场景集合、每轮新建 fixture 及所有 switch 分支逐字未动。没有合并 source-preedit/source-retained 的退休合同和 name-group/find/goto 的保留合同。 |
| name-group BeginGroup 成功检查与专属 cleanup（304） | 保持 | BeginGroup 出错仍立即 Fatal；仅本场景 cleanup 调用 d.buffer.CancelGroup()。 |
| find、goto 专属 cleanup（305–306） | 保持 | find 只清 FindQueryComposing；goto 只清 GoToLineComposing，未交叉清理。 |
| source-preedit 清理后输入清除且旧目标失效（242–243） | 保持 | 原源 Editor Escape 与 InputActionError/CheckSourceTarget 联合检查逐字不变。 |
| source-preedit 旧面板/owner/可见性/presentation/字段/回调释放（247–248） | 保持 | 原完整多条件退休检查保留，没有删条件。 |
| source-preedit 名称节点不存在（250） | 保持 | tester.Access("本文件符号新名称") 必须不可访问。 |
| source-preedit 精确重开提示（251） | 保持 | 仍与“重命名原目标已变化；请重新打开重命名”逐字相等。 |
| source-preedit 回滚与代际（255–256） | 保持 | 版本与选区代际必须改变，changes 必须恰好为 1；未误当重命名提交。 |
| source-preedit 其他源状态与磁盘（258–260） | 保持 | 归一化允许的两项代际后仍 DeepEqual(original)，磁盘仍为 renameLifecycleSource。 |
| source-preedit 名称/分析/队列零副作用（262–263） | 保持 | nameBuffer == next、started 为空、maximum/outstanding 为零、task/pending/action 为 nil。 |
| source-retained 原目标有效的 fixture 检查（274） | 保持 | 拒绝前 CheckSourceTarget(target, true) 仍须为 nil。 |
| source-retained 清理后屏障先清（284） | 保持 | 原源 Editor Escape 后字段 InputActionError 与 sourceRenameInputError 均为 nil。 |
| source-retained 保存的旧目标失效（287） | 保持 | 屏障清除之后再核对旧 target；未用屏障错误代替陈旧目标证据。 |
| source-retained 旧面板及所有 seal/preview/callback 退休（290–291） | 保持 | 原完整条件包括 request/patch/previewRows 与三个字段回调，逐字不变。 |
| source-retained 名称节点不存在（293） | 保持 | tester.Access("本文件符号新名称") 必须不可访问。 |
| source-retained 精确重开提示（294） | 保持 | 仍与“重命名原目标已变化；请重新打开重命名”逐字相等。 |
| source-retained 源状态（297） | 保持 | 仍调用 languageUnchanged(t, tab, original)，不套用 source-preedit 的代际归一化。 |
| source-retained 零回滚/提交及磁盘（298） | 保持 | ChangeStamp 不变、changes == 0、盘上内容等于 disk。 |
| source-retained 全名称状态与分析/队列（299–300） | 保持 | 原 nameState 的文本、版本、ChangeStamp、SelectionSet、SelectionGeneration、History、CanUndo、CanRedo、InGroup 全部 DeepEqual；分析与队列零副作用检查全保留。 |
| source-retained 第二帧及旧动作不重放（323–329） | 保持 | 两次 retired() 与 request/activation 不变检查、continue 全保留。 |
| source-preedit 第二帧及旧动作不重放（331–337） | 保持 | 两次 retired() 与 request/activation 不变检查、continue 全保留。 |
| name-group/find/goto 恢复后同字段焦点（340） | 保持 | cleanup(); tester.Frame() 后仍核对同名称字段焦点；未重放旧键或改成退休断言。 |
| 同文件其他测试与所有公共 helper | 逐字保持 | 删除新增的唯一 5 行后，整个后像与前像字节完全相等；不是仅核对测试名或 Git 状态。 |

## 其余文件未动核对

本次工程写域只有上述一个测试文件。新增交付物仅为本报告与 `tasks/s422-evidence/` 内证据。未写产品代码、vendor、其他测试、封存设计、旧证据、Git 索引/历史/配置；也未创建新冻结代或重启旧运行目录。

写入前和工程停写后，分别枚举并流式 SHA-256 核对 **Git 已跟踪 + 未忽略的未跟踪** 文件；每项记录路径、类型、bytes、权限模式、SHA-256。排除本次新报告和本次新证据目录，既有条目均保留：

- 前后均 **10,255** 项，成员新增 **0**、删除 **0**。
- 唯一差异：`native/app/source_language_rename_tab_a15_test.go`。
- 其余 **10,254** 项的字节数、SHA-256、类型与权限模式全部相同。
- Git porcelain 前后状态去除本任务交付物后完全一致；既有脏工作区保留。此状态核对只是补充，内容结论来自逐文件哈希。
- 精确局部核对：从后像去掉新增的唯一 5 行，得到与保存前像完全相等的 bytes，因此同文件其他函数、所有既有断言均未改动。

范围限制明确：上述完整清单不含 `.git` 内部文件及被 Git 忽略的路径；不把该范围外文件宣称为已做全量哈希核验。本轮实际写入操作均限定于目标测试、报告及本次证据。

核对产物：`workspace.before.json`、`workspace.after.json`、`git-status.before.z`、`git-status.after.z`、`verification.json`，均位于 `tasks/s422-evidence/`。

## 未运行声明与静态核对记录

**本次没有运行任何 Go、gofmt、Go test/vet/build/list，未编译、未打包、未启动应用、未运行 GUI 或产品测试。** 不导入旧 PASS，不宣称本次动态行为已通过。新的运行安排、冻结代与片级接受不在本次交付范围；后续仍须依流程由 X134 核对实际源码后像。

本次已执行的核对仅为源码/合同阅读、字节前后像、局部差异、静态断言保留检查、文件哈希清单与 Git 只读状态/差异检查。

`git diff --no-index --check <before> <after>` 实际返回 **1**，stdout/stderr 均为空（no-index 的文件有差异状态），没有空白错误诊断；新增行另做了尾空格/尾 Tab 静态检查，均无。一次证据整理脚本把该命令误设为必须返回 0，因而在输出报告前触发 Python AssertionError 并退出 1；该次不是 Go/测试运行。前后像及前后清单此前已完整落盘，后续只读取这些已完成产物继续核对并记录实际返回值，未重复改源码、未重复哈希阶段、未把脚本中止报成测试失败或通过。

## 阅读依据

- `/home/hatch/workspace/goals/levnote/hidden_files/tasks/x134j-result.md`：5,762 bytes，SHA-256 `dcdc0268bf36b48dd28736e55e6030ac638635c9cdd691fcc394c3087f6ebddd`。
- `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s422-brief.txt`：1,732 bytes，SHA-256 `6f2b5624473671b128f994cd010c19ec61417f21291c033e88e5a82aacc7fb02`。
- `/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/root-ruling-r39-20261129.md`：3,423 bytes，SHA-256 `a925d3c90fd7838768d4eeeab29df4bd5089ef8e629d4cda1f415f3137b5d1a2`。
- `/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/root-ruling-r41-20261129.md`：4,216 bytes，SHA-256 `ebec6e45978e28fa3231f140906598918926c3da720db845e15795c7d5688df2`。

`artifact-manifest.json` 记录本报告及本次证据文件的 bytes/SHA-256（清单不自哈希）。
