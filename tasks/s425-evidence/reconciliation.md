# S425 · batch-04 逐项结转与证据核对

星驰 S425；2026-11-29（UTC）。本件与 [batch-04.md](batch-04.md) 同为 S416 batch-03 的只增后继；仅消费 R50 Q1/Q2 的 D05 变化。旧账及旧签原样保留，其他片不追入 batch-03 之后的新结果。本件不是新的产品测试、独审结论、最终集成冻结或发行接受。

## 原债算术与逐片结转

batch-03 历史总明细 72 项，已清偿 10，未清偿 62。仅 D05-02、03、05 各解除 1；新增 0，重新开启 0，删除 0，重编号 0。D05-01 已销不重复销。D05-04/06 只记子项，债 ID 仍各计 1；D05-07 仍计 1。

| 片账 | 期初未偿 | 新增 | 解除 | 期末未偿 |
|---|---:|---:|---:|---:|
| D01 A13 | 5 | 0 | 0 | 5 |
| D02 A16 | 9 | 0 | 0 | 9 |
| D03 A14 | 6 | 0 | 0 | 6 |
| D04 A11-S1 | 3 | 0 | 0 | 3 |
| D05 A15-Tab | 6 | 0 | 3 | 3 |
| D06 A15-S1 | 2 | 0 | 0 | 2 |
| D07 A8-S1 | 5 | 0 | 0 | 5 |
| D08 A12 | 12 | 0 | 0 | 12 |
| D09 X61/A7整链及A17/L5后置门 | 8 | 0 | 0 | 8 |
| D10 A9-S1 | 6 | 0 | 0 | 6 |
| 合计 | 62 | 0 | 3 | 59 |

所以 62＋0－1（D05-02）－1（D05-03）－1（D05-05）＝59。历史累计 72＋0＝72＝已清偿（10＋3＝13）＋未清偿 59。D05 七项＝沿用已销 1＋本批新销 3＋仍欠 3；不将整条 D05 或 A15 整项记为完成。

| 原债 | 期初→期末 | 本批证据／增减 | 当前责任与解除条件 |
|---|---|---|---|
| D05-01 按R37重新签发新证据代/28输入/独占窗 | CLOSED_SCOPED → CLOSED_SCOPED | 沿用 batch-03 已销，0 次新销 | Bodhi 冻结／具名 X／唯一执行者；旧项已满足；本代关联不追认历史任命 |
| D05-02 失败helper后像及剩余九项 | OPEN_PARTIAL → CLOSED_SCOPED | 22/22 PASS；ReadyButtons 和原八项均完成；X134m、R50；解除 1 | S424 唯一执行席位、X134 独审、Root R50；本项已满足 |
| D05-03 完整22身份同轮验证 | OPEN → CLOSED_SCOPED | 同一 Freeze-05 完整 22；无旧成绩拼接；X134m、R50；解除 1 | S424 输入／测试执行，X134 独审；同冻完整验证已满足 |
| D05-04 R37当前白名单回归与app全包延期债分列 | OPEN → OPEN_PARTIAL | 只解除白名单子项：168 PASS、editor 524 PASS＋1 SKIP；原债解除 0 | 测试／主题／输入 owner，后续具名者待 Bodhi 绑定；app 全包 DEFERRED，A8 执行获准后另冻足额旧新 union、原 SKIP/capture 并独审；视觉／截图未代验 |
| D05-05 同源独立源码复审 | OPEN → CLOSED_SCOPED | 实际产品 e3ad985e…、断言 0587e467…；X134h/k 源码独审、R50；解除 1 | 独审 X134，由 Bodhi 绑定；本片四实际后像及导航／输入门所有权独审已满足 |
| D05-06 片级分阶段验证及检查点 | OPEN → OPEN_PARTIAL | 本次 test／源码与结果复审已完成；vet/build NOT_RUN、Git 检查点未交；原债解除 0 | Bodhi 阶段执行／独审及 Git 工具 owner；按后继授权补 vet→review→build 与独审，精确 Git 调用链另获 Root 放行后逐片提交／快进推送并完整远端 SHA 相等回读；当前 NOT_DETERMINED／commit HOLD／push HOLD |
| D05-07 真实键盘/IME/UIA/读屏/DPI | OPEN → OPEN | Windows 实机无新证据，原债解除 0；缺陷自 R50 起 CLOSED | Windows B4/B6 操作者和记录人仍 NOT_DETERMINED，Bodhi 须具名；同包实机正反键盘路线、IME、UIA／读屏、最低窗／DPI 取证并经相应独审／Root 接受；不以缺陷关闭抵债 |

三栏不可合并：X134h/k 为源码独审 PASS；Freeze-05 三阶段与 X134m 为同代定向验证／结果独审 PASS；R50 为 Root 片级接受及缺陷 CLOSED。A7 行为、A17/L5、Windows 和 Git 各门继续挂账。X134m 等历史复审件在 R50 前建议缺陷 OPEN 的措辞保持原文，当前状态由 R50 后继更新。

## 身份增量与执行计数分别核对

| 口径 | batch-03 | 本批增加 | 删除／改名 | batch-04 |
|---|---:|---:|---|---:|
| 累计测试身份增量 | 179 | 0 | 0／0 | 179 |
| 顶层身份 | 99 | 0 | 0／0 | 99 |
| 子例身份 | 80 | 0 | 0／0 | 80 |
| 已实施集合 | 151 | 0 | 0／0 | 151 |
| A12 提案集合 | 28 | 0 | 0／0 | 28 |
| validation6 G1 独立基线 | 73 | 0 | 不改基线 | 73 |
| validation6 G2 独立基线 | 5,369 | 0 | 不改基线 | 5,369 |

batch-03 为 175＋A9 批①已交 4＝179。本批两个修复均未新增身份：179＋0＝179，99＋80＝179，151＋28＝179。原 179 个唯一身份及各自注册／结果／接受地位仍由原 identity-delta.json 解引用；本批不重写这些旧字段，不因 Tab 实跑而增加名字或把 A12 提案转为已实施。

Freeze-05 执行身份 715＝22＋168＋525；终态 714 PASS＋1 SKIP＝715。715 是这次白名单运行集合的大小，不是新增身份，不与 179 或 G1/G2 相加。A9 其余 29 预测以及 A10 的 52／可选 8 依旧排除于本账截面增量，不消费 R50 Q3 的后续派工；最终 L5/G2 总数仍待最终真实对象独立冻结。

## 原始流机械读回

S425 使用 Python3 只读解析既有 JSONL 和 JSON；没有运行 Go、gofmt、test、vet、build、应用或旧验证器，没有执行 Git。此机械复算不替代已具名 X134m 的独立结果复审。

| 阶段 | 原始行数 | 根／全深度 | PASS | FAIL | SKIP | NOT_RUN | 包终态 |
|---|---:|---|---:|---:|---:|---:|---|
| 01-full-twenty-two | 481 | 22／22 | 22 | 0 | 0 | 0 | 2 PASS |
| 02-app-related-t02-color | 686 | 55／168 | 168 | 0 | 0 | 0 | 1 PASS |
| 03-editor-existing | 2,141 | 166／525 | 524 | 0 | 1 | 0 | 1 PASS |
| 合计 | 3,308 | 715 个不同全深度身份 | 714 | 0 | 1 | 0 | 4 PASS，另计 |

对每一阶段重建 Package::Test 的 run／pass／fail／skip，核事前 expected 集合双向相等、无额外或缺失；715 个身份各 run=1、terminal=1 且顺序正确，阶段集合互不重复。与 execution-result 的逐名状态和计数交叉相等；九项 excluded_identities 零交集。实际 argv 与各阶段 planned_argv_only 逐字相等，三阶段收据 exit=0、wait_complete=true、无 timeout。各 stdout.raw 与 JSONL 字节相等、stderr.raw 为 0 B；包终态独立计，不混入身份总数。没有把测试过程的编译充作独立 build 或 vet。

唯一 SKIP 是 levnote.local/native/ui/editor::TestRenderAcceptance，与计划 allowed_skips 集合完全相等；源码在未设 LEVNOTE_EDITOR_SCREENSHOT_DIR 时跳过 PNG 输出。此项没有截图验收成绩。app 全包继续 DEFERRED。

### A15 22 个身份逐名结转

下表只列 Freeze-05 成功目录，不并入 Freeze-03/04 或更早 PASS。完整 168／525 全深度明细由原 execution-result、机器计划与三份原流解引用，均在证据 pins 中绑定。

| Freeze-05 Package::Test | run | terminal | 本代状态 |
|---|---:|---:|---|
| levnote.local/native/ui/editor::TestA15TabfixIdleForwardAndBackward | 1 | 1 | PASS |
| levnote.local/native/ui/editor::TestA15TabfixSelectionDoesNotIndent | 1 | 1 | PASS |
| levnote.local/native/ui/editor::TestA15TabfixDefaultEditorStillIndents | 1 | 1 | PASS |
| levnote.local/native/ui/editor::TestA15TabfixModifiedTabDoesNotNavigate | 1 | 1 | PASS |
| levnote.local/native/ui/editor::TestA15TabfixMarkedInputRetainsOwner | 1 | 1 | PASS |
| levnote.local/native/ui/editor::TestA15TabfixMarklessRefusalRetainsOwner | 1 | 1 | PASS |
| levnote.local/native/ui/editor::TestA15TabfixForeignGroupRetainsOwner | 1 | 1 | PASS |
| levnote.local/native/ui/editor::TestA15TabfixPendingMultiRetainsOwner | 1 | 1 | PASS |
| levnote.local/native/ui/editor::TestA15TabfixNativeClientReplacementRejectsOldTab | 1 | 1 | PASS |
| levnote.local/native/ui/editor::TestA15TabfixNavigationGuardRejectsWithoutReplay | 1 | 1 | PASS |
| levnote.local/native/ui/editor::TestA15TabfixReadOnlyAndNoSuccessor | 1 | 1 | PASS |
| levnote.local/native/ui/editor::TestA15TabfixRepeatAndKeyUpDoNotEdit | 1 | 1 | PASS |
| levnote.local/native/app::TestA15TabfixPaletteToGenerateAndBack | 1 | 1 | PASS |
| levnote.local/native/app::TestA15TabfixReadyButtonsAndListSequence | 1 | 1 | PASS |
| levnote.local/native/app::TestA15TabfixKeyboardConfirmExactlyOnce | 1 | 1 | PASS |
| levnote.local/native/app::TestA15TabfixKeyboardCancelWithoutSourceEdits | 1 | 1 | PASS |
| levnote.local/native/app::TestA15TabfixEscapeOwnershipUnchanged | 1 | 1 | PASS |
| levnote.local/native/app::TestA15TabfixForeignInputsBlockTraversal | 1 | 1 | PASS |
| levnote.local/native/app::TestA15TabfixStalePresentationCannotNavigate | 1 | 1 | PASS |
| levnote.local/native/app::TestA15TabfixPendingPreviewAndDisabledStops | 1 | 1 | PASS |
| levnote.local/native/app::TestA15TabfixFocusVisibilityLightDark760 | 1 | 1 | PASS |
| levnote.local/native/app::TestA15TabfixNameBudgetAndPreviewSealUnchanged | 1 | 1 | PASS |

### 失败及未启动原件

| 代／原件目录 | 原签／观测 | 独审与本批结转 |
|---|---|---|
| Freeze-03：tasks/s409-evidence/run-01 | 172 行原流；13 PASS / 1 FAIL / 8 NOT_RUN；后两阶段 168／525 NOT_RUN；Go exit -15，supervisor exit 1 | X134f 定性甲：产品集成缺口；ReadyButtonsAndListSequence 原 FAIL 保留。不是环境假象，也不从日志推断未记录的焦点落点 |
| Freeze-04：tasks/s419-evidence/run-01 | 373 行原流；17 PASS / 1 FAIL / 4 NOT_RUN；后两阶段未运行 | X134j 定性乙：name-group 错误包装断言过窄；ForeignInputsBlockTraversal 原 FAIL 保留。Find/GoTo 等未执行不倒填 |
| Freeze-05 run-01 | 启动前 gate 计数缺陷停止，715 NOT_RUN | 原 prelaunch-stop 保留，非测试 FAIL、不并入成绩 |
| Freeze-05 run-02 根目录 | 启动前 X134 文本门控停止，715 NOT_RUN | 原 execution-result 与 seal 保留；成功另存 recovery-01，不覆盖根目录停点 |
| Freeze-05 run-02/recovery-01 | 714 PASS / 1 SKIP / 0 FAIL / 0 NOT_RUN | X134m RESULT_REVIEW_PASS，Root R50 接受本片；旧成绩导入 0 |

Freeze-03/04 的两项 FAIL 均在新代取得 PASS，只关闭后继债，不改原运行签名与原件。S368 等更早沿革、原 RED／GREEN、构建失败及任命缺口仍由 batch-03 和原 evidence-index 保留。

X134m 对本代纪律的独审事实按原范围记：120 次独立同命名空间试抢被拒，119 轮全量守卫零漂移；1,541 文件／137 目录、23 消费原件、21 artifact、2 门禁原件及代际 pin 匹配；两监视线程 join 后最终守卫完成，33 件运行文件封存。辅助 /proc 不可读项与未达 250ms 目标照原件保留；不扩称全系统无重叠，不造固定一秒承诺。S425 没有重新取得 Go 槽、启动守卫或执行其 supervisor。

## 其余 56 项未清偿：责任与解除条件原文继承

以下从 S416 debt-ledger.json 的 records[].debts[] 逐 ID 继承；全部期初＝期末、增加 0、解除 0。共 56 项，加 D05-04/06/07 三项即 59。它们是 batch-03 截面的继续挂账，不是对后续并发交付的新裁定；具名尚待绑定的角色仍待 Bodhi 排程，不自行虚填。

| 原债／原状态 | 责任人或待绑定角色（原文） | 解除条件（原文） |
|---|---|---|
| D01-01 · 当前 live 联合 oracle 与足额回归 · OPEN | Bodhi；A13 冻结/执行者，A11/A9 实际后像提供者，具名待排 | 消费独审及 Root 选定 A11 几何和所需 A9 Host，重钉 fixture、实际源码/工具/union/独立 want，在新证据代完成受控复验及阶段独审。 |
| D01-02 · 片级分阶段 Go 验证 · OPEN | Bodhi 绑定执行者及阶段独审 | 停写/独审/实际输入冻结后，按 test→review→vet→review→build，失败即停，双流/wait/guard/包终态齐；本开发定向 PASS 不充任全链。 |
| D01-03 · 待验源码检查点及远端确认 · OPEN | Git 工具 owner/Bodhi；Root 准入 | 先解除 R2-23 精确 Git 对象资格 HOLD，再仅清单路径形成片级提交，含 R35 免责声明，正常快进并回读完整 SHA；当前不得执行。 |
| D01-04 · A7 与最终集成行为接受 · OPEN | Bodhi 负责排程和绑定具名人员；未来实际执行者 NOT_DETERMINED；独审/Root 各自按职责判定 | 分别依 D09 的原冻结 X61→Root A7 链；后来 A13 字节仍须最终集成 A17/L5，不能以 A7 自动接受。 |
| D01-05 · 真实 Windows worker 和同包平台门 · OPEN | Windows 协调者/真实操作者与记录人；具名 NOT_DETERMINED | W1/B1 同包库存后按 B2 实际请求/取消/超时/退出/Job 清零，相关 B3/B7 等分门实测并由 Root 接受；REAL_WORKER_WINDOWS 仍 NOT_RUN。 |
| D02-01 · A16-01 最终权威入口与权限 · OPEN | Root chooses authoritative entry; Bodhi assigns document writer | Actual selected source with dated authoritative entry, scoped links, readback and independent review |
| D02-02 · A16-02 最终能力声明一致性 · OPEN | Bodhi assigns document writer; Root accepts exact result | Selected-source documentation delta matches accepted subcapabilities and immutable history; links and affected text read back |
| D02-03 · A16-03 各片实际后像与当前能力映射 · OPEN | Product slice owners supply exact accepted postimages; document writer consumes them; Root adjudicates | Selected source/dependency delta and exact acceptance mapping for confirmed-cell capture, lists, folding, SelectionSet, language stages, topic/note, Tag.Text, Scene and draw.io subscopes |
| D02-04 · A16-04 三补丁/双manifest及分发消费者 · OPEN | Root decides local attribution and manifest distribution; Bodhi assigns packaging/provenance writer | Third-patch notice/README/copy/link/required checks and worker-import consumers synchronized with selected exact asset set; independent missing/extra/bad/duplicate checks |
| D02-05 · A16-05 派生数据版本/生成链/适用许可 · OPEN | Bodhi appoints provenance/license reviewer; Root dispositions require source-based reasoning; assigned reviewer supplies originals and member matrix; Root-authorized document/packaging writer consumes decision; independent reviewer verifies exact results | Exact selected Unicode/Bidi/CLDR/PSL and Go-derived member provenance; necessary license/notice materials and documented reviewer disposition, without inferring sufficiency from module LICENSE alone; separately close MyGo CLDR 48.2.0 M09-01 through M09-05: exact upstream release/data, pinned generation/modification chain, applicable original license/attribution texts, source versus compile/link/final-package membership, assigned reviewer and dated per-member disposition, Root decision and independent readback |
| D02-06 · A16-06 逐图标/Flowix/fixture素材来源 · OPEN | Bodhi appoints provenance writer; Root accepts scope and new-asset admission | Per-icon author/source attestation, exact Flowix token origin and necessary attribution, fixture/example provenance; any approved font/stencil/Mermaid/backend exact members and licenses |
| D02-07 · A16-07 原生CI配置/信任/激活决定 · OPEN | Root decides legacy/events/runner/security policy; CI writer submits exact successor for independent review | Reviewed native configuration, action/runner trust, provisioning, credentials, artifact retention and cleanup, exact scope and explicit activation decision; actual run remains separately required |
| D02-08 · A16-08 唯一入口/环境/实际CI运行链 · OPEN | A14 controller/entry owners and CI writer; Root qualifies exact tools and scope | Accepted coherent tool/entry/env/33-member contract, exact stable-vs-mutable inputs, clean checkout and actual same-source platform chain with early-failure receipts and full identity/capture oracles |
| D02-09 · A16-09 最终源码→构建→签后包/归档与声明 · OPEN | Root selects source/package/archive; packaging/Windows/Git owners provide actual receipts | Final actual source and archive members; signed-or-explicitly-unsigned final package/version/member hashes; release manifest excluding itself; source-to-build-to-signing mapping; updated license and capability declarations; required L5/W1-W3/D1 evidence |
| D03-01 · 精确Git来源/许可/资格 · OPEN_PARTIAL | Bodhi绑定工具来源写者，独审及Root | 补认证发行→字节绑定、包装器及底层来源许可、链接链/权限；Root对精确对象另签。相同git.real字节不自动放行/切换。 |
| D03-02 · runtime/argv/config/消费者闭包 · OPEN_PARTIAL | 工具owner及最终消费者owner；具名待Bodhi绑定 | 完整loader/解释器/helper、固定argv、hooks/filters/属性EOL、include及环境覆盖、实际消费者重绑，独审离线闭包与Root范围接受。 |
| D03-03 · 最终平台独立身份结构oracle · OPEN | A14冻结者/结构独审者 | 从最终源码/tags/env及动态case双向展开真实父子、转义去重、no-test/精确SKIP，逐处置533=8反例+525待证；80 Windows测试候选与TestMain分列。 |
| D03-04 · capture required及allowed全集/内容资格 · OPEN | capture生产者/冻结者/独审者 | 冻结实际阶段生产者→键→目录/文件全集，完整有界解码、预算、独立语义及文件系统缺多坏重负例；40键151只为旧最低集。 |
| D03-05 · JSONL双流守恒/失败出口校验器资格 · OPEN | A14校验器owner/独审及Root | 对最终精确输入验证漏/重/多/未终态/包终态/双流、早退与清理负例；不能用正式输出倒填oracle。 |
| D03-06 · Windows工具/结构/跨卷资格 · OPEN | Windows工具owner/设备操作者；具名待排 | AST/C#/x64 ABI/ACL/H1-H9、真实跨卷及同根Windows入口等分别取证，Root对精确平台准入；Linux静态整理不顶替。 |
| D04-03 · 四全包回归与足额union · OPEN | A11测试冻结/执行者；具名待排 | formats/drawio、modules/graphview、cmd/levnote-drawio-svg、app 的旧新身份/原SKIP/capture完整展开，不以14定向或无匹配包顶替。 |
| D04-05 · A13消费获审几何后像 · OPEN | A11后像提供者/A13冻结者 | S378已提供候选修复后像，但未获新独审/Root选择；A13须消费最终获审parse/svg/draw及独立want，重钉联合oracle，不从任何14项定向绿推定获审。 |
| D04-06 · 检查点/A7/最终L5及平台分门 · OPEN | Bodhi/Git owner/Windows协调者/Root | 分别满足D03资格、D09 A7链、最终A17/L5及受影响B1/B2/B7等门；不以显示三形状接受创建/移动/分组/图片/stencil或历史clone-delete。 |
| D06-04 · 分阶段vet/build与检查点 · OPEN_PARTIAL | Bodhi阶段独审/执行者，Gitowner | 遵test→review→vet→review→build及失败即停；资格前Git HOLD，不据资源静态完成关闭A7/A17。 |
| D06-05 · UI消费和真实无障碍后片 · OPEN | Bodhi另派UI消费者/Windows B6角色，具名待定 | 接App文案及错误披露、字号名称K02、tabs/活动role、Details及opener、语言持久化等，实际UI及B6真AT/DPI另验；英文资源不等en-US UI。 |
| D07-02 · 源码独审与待验检查点 · OPEN | Bodhi绑定独审，Git资格方 | 先独审实际停写源码；Git工具资格成立后再片级提交/远端精确回读，不以源码独审代运行。 |
| D07-03 · 九拟议身份正式注册HOLD · OPEN | Bodhi/实际身份冻结者/独审 | A7行为接受、检查点远端回读及片级运行条件齐后，从实选后像重新展开并新后继正式登记，保validation6不变。 |
| D07-04 · 同名真实行为RED及GREEN执行HOLD · OPEN | 独立运行者，具名NOT_DETERMINED | 获得后续执行许可后，用RoutesRejectWithoutPanelOrFocusEffects证明旧实现实际打开/聚焦及新行为；保存双流/exit，不以编译失败或helper代RED。 |
| D07-05 · 实际两全包union与分阶段链HOLD · OPEN | Bodhi冻结/阶段执行及独审 | 实际后像双向展开旧新两全包、capture/预算/隔离，按test→review→vet→review→build；2210/2206+4只是旧基线提案，不照搬成绩。 |
| D07-06 · 完整Label/截断/失效路由及后续平台验收 · OPEN | A8 Scene/可读性owner，Windows B6角色 | 取实际provider/owner证据核截断与未知完整性不同提示、可读Label及失败Issues去重；范围按R2，A7不自动接受后来A8，最终L5/相关Windows另验。 |
| D08-01 · U01 中性 artifact 与共享生命周期未实施，S1 HOLD。 尚缺具体 DTO/API/ABI、payload/warning 所有权、完整 request/page/source/font-set/policy 身份、预算 ledger、主/清理次因 Is/As、settle/释放点及 A9 生产映射。概念名字不是已落地接口。 · OPEN | 详见继承U项末列；职责角色尚未具名者由Bodhi绑定 | artifact/宿主合同写者补具体实施方案和 policy 实值，A9 唯一合同 owner 对齐；独审实际范围，Root 另签产品写域。当前无源码写权，不以合同冻结或 R35 实现排序解除 HOLD。 |
| D08-02 · U02 真实 SVG 发布/receipt 十文件路线未交付、实施 HOLD。 缺真实 published/verified/durability/temp-cleanup 回执；现有 committed 丢弃、Remove 错误未观测；发布失败仍须保留原 warning。 · OPEN | 详见继承U项末列；职责角色尚未具名者由Bodhi绑定 | document/artifact 写者交真实 IO seam、发布前/后故障、目标替换/未知归属、清理次因、同步 cutoff 与 HTML/旧 wrapper 兼容证据；App 消费真实 receipt，独审核实并由 Root 另签。假回执只证披露层，不满足真实发布路线。 |
| D08-03 · U03 28 个拟议身份未正式注册/落地/执行；执行准备未齐。 无正式展开的 registry、最终 affected union、实际后像冻结、wrapper/env 配对、工具资格、独占 Go 窗及独审签发。 · OPEN | 详见继承U项末列；职责角色尚未具名者由Bodhi绑定 | S1 测试/执行准备方在**新后继**登记精确身份和独立 oracle，保留旧身份，重推新增包、足额 union 与 capture；Root 另批运行顺序，唯一 Go 槽按新冻结执行。不能将预计 28 加进 validation6、不能把本轮静态检索写为测试 PASS。 |
| D08-04 · U04 生产 PNG 光栅后端、路由及请求 policy 未交付，继续后置。 无 PNGArtifact/DPI 参数/ceil 分配/alpha 合成/资源及字体策略；当前 raster/png.go 是读入准入，不是导出。 · OPEN | 详见继承U项末列；职责角色尚未具名者由Bodhi绑定 | 后端写者另片申请具体版本、离线封装、工具链、资源与字体许可、policy 集合及输出/像素/workspace/聚合预算。resvg 仅优先候选；Root 分签依赖和产品接入前不得解除 ErrPNGUnsupported，不默认批准新依赖、第五 worker、协议/包成员或开关。 |
| D08-05 · U05 生产 PNG F1–F7 保真准入未取得。 固定 canvas POC 02 14/14 内容失败；已有尺寸修正和本轮解码不等于内容通过；没有获准新候选的同批重跑。 · OPEN | 详见继承U项末列；职责角色尚未具名者由Bodhi绑定 | 测试及后端写者在全新输出根按**原七 SVG、原 warning、原字体/参考**重跑 14 组；完整解码、逐段/字/箭头与 alpha/几何/精确尺寸全部通过才交 Root。任一强制项失败即拒绝；不重建参考以迎合候选、不将旧 POC 的未执行/失败改为通过。 |
| D08-06 · U06 后端许可、真实 worker/Windows、退出释放与真实体积证据未准入。 旧 canvas 模块/字体/许可盘点是候选材料，不是产品批准；旧独立程序差值不是 LevNote 实际包增量。 · OPEN | 详见继承U项末列；职责角色尚未具名者由Bodhi绑定 | 后端/来源/Windows 角色交实际依赖及字体闭包、授权资源、取消/timeout/join/poison/stale/真实发布、host/worker/字体/压缩包实测；Root 分签依赖、产品和平台。若改变协议、引擎数或包成员，A13/A16/Windows 重冻。不能据本轮静态已有 barrier 称真机接受。 |
| D08-07 · U07 PDF 直出未交付，HOLD。 缺独立产品范围、源序/多页、字体嵌入、预算及完整解码 oracle。 · OPEN | 详见继承U项末列；职责角色尚未具名者由Bodhi绑定 | PDF 合同/后端角色另片交范围、页面/方向/边距/fit、缺字和失败保草稿策略及真实输出；经独审/Root 另准。系统“另存为PDF”不等于原生直出，不用 PNG 延期替 PDF 定案。 |
| D08-08 · U08 系统打印未交付，HOLD。 缺打印输入 PDF/HTML 的批准合同、spooler/job/驱动和实物 oracle；无 B7 完成。 · OPEN | 详见继承U项末列；职责角色尚未具名者由Bodhi绑定 | 系统打印/Windows 角色分别交打印页序、全件或明确拒绝、Flush失败保草稿、取消与真实 job/实际设备输出。打开对话框不是打印成功，legacy Tauri 不作原生 fallback。 |
| D08-09 · U09 多页 all-pages PNG 与生产者后像消费未交付。 当前 draw.io 仍是显式所选单页；A11 变更后新 producer 不自动继承旧 POC 同源/几何结论。 · OPEN | 详见继承U项末列；职责角色尚未具名者由Bodhi绑定 | 页面/导出 owner 另定容器/序列/拼接与原子失败合同；几何/测试 owner 在独审及 Root 选定 A11 后像后重钉消费 pin，补独立 oracle 和兼容覆盖。原七 SVG 保持冻结，不用新 producer 输出替换旧保真基准。 |
| D08-10 · U10 Markdown/代码全文 PNG/SVG 布局 producer 未交付。 既有 Markdown HTML 不等于整页布局/分页；legacy 清理未开展。 · OPEN | 详见继承U项末列；职责角色尚未具名者由Bodhi绑定 | 文档布局角色另片交获准 producer、资源/字体与整页/分页策略；本轮不承诺、不接后端以掩盖 producer 缺失。不以旧 Tauri 导出/打印路径替代原生实现。 |
| D08-11 · U11 历史证据沿革仍有未闭合记录。 POC 01 go.mod 摘要例外延续；旧 audit 顶层 CANVAS_NOT_EXECUTED/REVIEW_REQUIRED 与旧依赖聚合错误只能结合02及 corrected 件阅读。 · OPEN | 详见继承U项末列；职责角色尚未具名者由Bodhi绑定 | POC 证据维护角色在新后继交具名沿革及消费索引；保留旧文件，不写旧 manifest、不重跑已消费目录、不把历史例外伪装为本轮改动。02 的819/819和139/139不使01的67项变成全部相符。 |
| D08-12 · U12 本后继材料独审、Root 接受和 goals 报告具名副本仍缺。 本轮为执行者自检；未形成 Git 提交/远端回读，也未获得发行接受。 · OPEN | 详见继承U项末列；职责角色尚未具名者由Bodhi绑定 | Bodhi 绑定独立 X 审阅者，按本件实际后像审查；有 goals 目录写权的控制方将报告 create-only 交接到 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s375-result.md` 并回读。该目录不在本轮可写根，未尝试越权；不能把仓库副本说成 goals 已落盘。Git 若另行排程，须按 R2-23 资格和实际远端回读，不在本任务暗做。 |
| D09-01 · R34真实fsync慢后返回样本 · OPEN | Bodhi提供可恢复故障存储/健康持久域，执行者待具名 | 沿冻结最终写路径关联writer/目标/fs请求进入和真实迟返回；O/outer心跳/双流/wait与九字段pin齐；不能SIGSTOP代测。 |
| D09-02 · R34真实fsync至原界未返回样本 · OPEN | 同D09-01，独立外层需健康持久化域 | 关联未完成请求；B=min(D,Dclose,实际采用Dp)，无Dp不填；终点为write+file/dir fsync+稳定回读严格早于B；无终件记NO_TERMINAL_FACT，清理/迟到另账。 |
| D09-03 · X120独立复审 · OPEN | Bodhi送审；独立X120或新具名后继 | 两真实样本及版本/接线/负载/异机差异完整后独审，不用本机无条件推断豁免。 |
| D09-04 · Root能力及确切对象确认 · OPEN | 具名LevNote Root角色 | X120通过后先报Root确认；新源码/Runtime外层版本不擅自继承R32例外；不得以正式轮补能力测量。 |
| D09-05 · 本机现场门及既定生产签署 · OPEN | 现场控制者/Bodhi与Root各自签署 | 落实本机权限/namespace/keeper/余量/ACK；Root签root-release，Bodhi fresh current-control及既定同调用核对，未实签不预填。 |
| D09-06 · X61原冻结正式链 · OPEN | 唯一具名执行者；当前NOT_DETERMINED | 现场门及签署齐后仅按X61原冻对象与单Go槽正式运行，保双流/退出/父wait/guard/产物；不可改用届时main。 |
| D09-07 · Root A7有界行为裁定 · OPEN | 具名LevNote Root角色 | 同一原冻结完整证据交Root裁定；G1=73、G2=5369是历史期待不是本次通过；后来字节不得顺带接受。 |
| D09-08 · 最终集成A17/L5及Windows/D1后置 · OPEN | Bodhi收齐片账/选源与资源；Root签各门 | 先补A8等欠验，最终集成Git SHA另冻产品/工具/依赖/精确身份/SKIP/capture，L5六根同冻链；后同包W1→W2→W3及CI/D1。此任务只挂账，不冻结不运行不签。 |
| D10-01 · A9 批次②③④完整实施 · OPEN | A9唯一实现者；Bodhi逐批派工 | 按S381既定顺序交批②两件/6名、③三件/16名、④两件/7名，与批①累计十件/33名逐项对照；偏离停报，不据S413派工当交付。 |
| D10-02 · A9 十件整片源码独立复审与Root后像接受 · OPEN | 预先具名X141；Root另判 | 各批及最终十件实际后像全部提交X141独立片级复审；获审精确后像另待Root接受。当前仅批①三件及S408最小修正静审PASS。 |
| D10-03 · A9 实际后像/旧新union/工具环境/capture冻结及33身份正式登记 · OPEN | Bodhi绑定冻结者/登记者/运行者 | 全片停写后另冻实际后像、足额旧新身份与A8禁运行集、工具环境和capture，核双向身份集合，按许可登记33名；增量总账不替代正式registry。 |
| D10-04 · A9 分阶段受控Go验证 · OPEN | 唯一Go槽执行者及各阶段独审者待派 | 按新冻结完整test→review→vet→review→build并保双流、退出、wait和守卫；O01–O33当前NOT_RUN。S408单包build不顶替整片链，S407失败及其12个Tab PASS不并入。 |
| D10-05 · A9 合格检查点与完整远端SHA回读 · OPEN | Bodhi/Git owner；Root按消费者授权 | D03精确Git资格和消费者授权齐后仅批准清单提交，保R35免责声明，正常快进并回读完整远端SHA相同；不明记PUSH_UNCONFIRMED，当前GIT_HOLD。 |
| D10-06 · A9共享合同租约释放及下游独立消费验收 · OPEN | A9-SHARED-HOST唯一写者；A10/A13/A12 owner；Bodhi/Root | 完成A9复审/验证/Root后像接受后显式交接并释放共享合同租约；A10/A13/A12按获审真实合同/生产者重冻独立want及各自范围证据，后续A7/A17/L5/Windows分别按D09既定门验收。字段存在不等于消费获准。本项记A9交接条件，不重复新增D01/D08/D09平台债。 |

旧已清偿集合共 10 项原样保留：D04-01、D04-02、D04-04、D05-01、D06-01、D06-02、D06-03、D06-06、D06-07、D07-01。其中 D05-01 不再销一次，其余九项也不重复扣减。再加本批 D05-02/03/05，累计已清偿 13 项。

## 原件实际 bytes／SHA-256

下列 45 件为 S425 只读取证时实际读取的内容摘要，用于后继定位与交付复读；不会改写其 manifest、计划、结果或历史字段。绝对路径与项目相对路径都指向真实原件。validation6 两份原清单与旧索引所钉 bytes/SHA-256 一致；本轮未改原清单。

| 原件路径 | bytes | SHA-256 |
|---|---:|---|
| [.localtools/bodhi-continuation/a7-candidate/root-ruling-r50-20261129.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/root-ruling-r50-20261129.md) | 5359 | c543505451dd30935e209eaebd8d22fe320d12cc04c928bf4c730d75349467c3 |
| [tasks/s416-evidence/batch-03.md](/home/hatch/workspace/projects/LevNote/tasks/s416-evidence/batch-03.md) | 75484 | d49825f27be9990408cf05f3c58a48c9aff228f88f5134e4ddfd318dfbf613a0 |
| [tasks/s416-evidence/reconciliation.md](/home/hatch/workspace/projects/LevNote/tasks/s416-evidence/reconciliation.md) | 3268 | 9591aa9c3657d75f6241f41f732ec173fa149524263c205e6b44592f598e55ab |
| [tasks/s416-evidence/debt-ledger.json](/home/hatch/workspace/projects/LevNote/tasks/s416-evidence/debt-ledger.json) | 149600 | 68e2f131b82b6a7b14ba102506ab3a6713c018b867ff3f626a5b3bdea5f09ce0 |
| [tasks/s416-evidence/identity-delta.json](/home/hatch/workspace/projects/LevNote/tasks/s416-evidence/identity-delta.json) | 141306 | 0d7adcb4f8157d45c56530f3945ef98589de0f26bf1bea2ffc585b0c881a725f |
| [tasks/s416-evidence/evidence-index.json](/home/hatch/workspace/projects/LevNote/tasks/s416-evidence/evidence-index.json) | 89611 | 24d892a0e85ff510fc0a2f37afaa5dc5dd619ffd7aeacd071f0fec91e4d168e6 |
| [tasks/s416-result.md](/home/hatch/workspace/projects/LevNote/tasks/s416-result.md) | 2316 | d435cfb43f8bc2c3376a1ddc8889dd23d5d8d19f03c10a3b1e9469075b2ca6f1 |
| [native/app/source_language_rename.go](/home/hatch/workspace/projects/LevNote/native/app/source_language_rename.go) | 31463 | e3ad985e02ce8495f33d6ab0e4ab340d015990cc62bb42e80b1ff9dbee754323 |
| [native/app/source_language_rename_tab_a15_test.go](/home/hatch/workspace/projects/LevNote/native/app/source_language_rename_tab_a15_test.go) | 25529 | 0587e46750f9e3698133c1d886c0c1b3698315fdb56b3a47f06388777514aa4a |
| [native/ui/editor/editor.go](/home/hatch/workspace/projects/LevNote/native/ui/editor/editor.go) | 41493 | 10e3cf316da4f9fd876c60b1312a9c346f7ffaf212e219f3ad8097ffb2000bbb |
| [native/ui/editor/tab_navigation_a15_test.go](/home/hatch/workspace/projects/LevNote/native/ui/editor/tab_navigation_a15_test.go) | 11908 | 18d0e607da2ac0f72e72426c3927239116c0d705efdf2dc81a2e08c1882a6c01 |
| [tasks/s422-result.md](/home/hatch/workspace/projects/LevNote/tasks/s422-result.md) | 12671 | dcefbaee1b3bb256e1abd73587a41bc1b660a4eed2cf77b8c44d97bfcd8feb00 |
| [tasks/s423-evidence/frozen-inputs.json](/home/hatch/workspace/projects/LevNote/tasks/s423-evidence/frozen-inputs.json) | 531261 | 41bce6d8a9b659d2f1b6b4f2a35cac281d9f4ea11eef6f1c17ea1ba68270bd17 |
| [tasks/s423-evidence/execution-plan-frozen.json](/home/hatch/workspace/projects/LevNote/tasks/s423-evidence/execution-plan-frozen.json) | 141804 | 36b73972511d6fe116af1c28af78ec5c5e819299e0068bf072dc06b7873a547f |
| [tasks/s423-evidence/artifact-manifest.json](/home/hatch/workspace/projects/LevNote/tasks/s423-evidence/artifact-manifest.json) | 6807 | 71f28ab1c920636a8f63a2306ec36969900ebb4895423e3be51a1b78dc5fe46c |
| [tasks/s423-evidence/run-02/recovery-01/execution-result.json](/home/hatch/workspace/projects/LevNote/tasks/s423-evidence/run-02/recovery-01/execution-result.json) | 327435 | e46e712c26243687ae117f5f0a76fcc0facc16ff3a865103e4b516ee10d1ebeb |
| [tasks/s423-evidence/run-02/recovery-01/evidence-seal.json](/home/hatch/workspace/projects/LevNote/tasks/s423-evidence/run-02/recovery-01/evidence-seal.json) | 11127 | 2015f6acad02cf173e1136f6a3c71e3ce111f2f45306bf280b2010d137972410 |
| [tasks/s423-evidence/run-02/recovery-01/input-monitor.jsonl](/home/hatch/workspace/projects/LevNote/tasks/s423-evidence/run-02/recovery-01/input-monitor.jsonl) | 315947 | 8cd7f3e98e8f3d3d0a73bb150ae823261ac0de6c2682d28727789d99baa88860 |
| [tasks/s423-evidence/run-02/recovery-01/lock-probes.jsonl](/home/hatch/workspace/projects/LevNote/tasks/s423-evidence/run-02/recovery-01/lock-probes.jsonl) | 58214 | 5b79f1c8b63a0973c522553445dd8aa1f44a5fbb218d6e3bb0ef92d7a23eb17a |
| [tasks/s423-evidence/run-01/prelaunch-stop.json](/home/hatch/workspace/projects/LevNote/tasks/s423-evidence/run-01/prelaunch-stop.json) | 164616 | c2c05c92cc46b9d79c5222c6f859d55b4d09edec533e893fae22dbfbd92638bd |
| [tasks/s423-evidence/run-02/execution-result.json](/home/hatch/workspace/projects/LevNote/tasks/s423-evidence/run-02/execution-result.json) | 178036 | e42dbd37d2da28a4fedbc14628a2eab8a33aa1df7a244a17c77c68c732a113eb |
| [tasks/s423-evidence/run-02/evidence-seal.json](/home/hatch/workspace/projects/LevNote/tasks/s423-evidence/run-02/evidence-seal.json) | 2773 | 30eb10fec0aef10ddc1918c6170abe4758bd5f63c84b4e87bc48d6ddab086de0 |
| [tasks/s409-evidence/run-01/execution-result.json](/home/hatch/workspace/projects/LevNote/tasks/s409-evidence/run-01/execution-result.json) | 260921 | 802302e47a69a4b92eef947b04e8e575ba31dcfbcc2ff743af9bd2ac34754656 |
| [tasks/s409-evidence/run-01/01-full-twenty-two.jsonl](/home/hatch/workspace/projects/LevNote/tasks/s409-evidence/run-01/01-full-twenty-two.jsonl) | 85242 | 8619273998c98f2d116225ce3867a5a9252693f60cfe04a0d7c3cf4d9f6a31a3 |
| [tasks/s419-evidence/run-01/execution-result.json](/home/hatch/workspace/projects/LevNote/tasks/s419-evidence/run-01/execution-result.json) | 12798 | b18196acdd83330f69abdaece237cdcecc249ee68c03e970ea1cfa1d90884d57 |
| [tasks/s419-evidence/run-01/01-01-full-twenty-two.jsonl](/home/hatch/workspace/projects/LevNote/tasks/s419-evidence/run-01/01-01-full-twenty-two.jsonl) | 200469 | b440e467c463ee09c75aa95844581fd24ed8046574131470c0c53ea498519e39 |
| [tasks/s419-evidence/run-01/evidence-seal.json](/home/hatch/workspace/projects/LevNote/tasks/s419-evidence/run-01/evidence-seal.json) | 6226 | 57a40d819359517f7d3cd7b1835adc864ae0056521e977559ac2d4d1a9ecac1b |
| [/home/hatch/workspace/goals/levnote/hidden_files/tasks/x134f-result.md](/home/hatch/workspace/goals/levnote/hidden_files/tasks/x134f-result.md) | 8140 | 426310cccaf91f3f0e57b4274d9403dc34ff9efea9a724f74051ac9aed2a8c90 |
| [/home/hatch/workspace/goals/levnote/hidden_files/tasks/x134g-result.md](/home/hatch/workspace/goals/levnote/hidden_files/tasks/x134g-result.md) | 9718 | 90802a4097e4f89a8e72e86a8d860c733fa375034a0f56379c23fd636adda67b |
| [/home/hatch/workspace/goals/levnote/hidden_files/tasks/x134h-result.md](/home/hatch/workspace/goals/levnote/hidden_files/tasks/x134h-result.md) | 2500 | b473565fbfb8090816d690deebc0b043d3d0755722dfb8b3b6cb6b1a40f17360 |
| [/home/hatch/workspace/goals/levnote/hidden_files/tasks/x134j-result.md](/home/hatch/workspace/goals/levnote/hidden_files/tasks/x134j-result.md) | 5762 | dcdc0268bf36b48dd28736e55e6030ac638635c9cdd691fcc394c3087f6ebddd |
| [/home/hatch/workspace/goals/levnote/hidden_files/tasks/x134k-result.md](/home/hatch/workspace/goals/levnote/hidden_files/tasks/x134k-result.md) | 8806 | 969e0d45767ce2c267b7b425a9b52f33ecc8b2fa4c7bf98f1a39cf4ca1f9a10e |
| [/home/hatch/workspace/goals/levnote/hidden_files/tasks/x134l-result.md](/home/hatch/workspace/goals/levnote/hidden_files/tasks/x134l-result.md) | 1658 | 4e37ae276f475cf5edb849f1f429e6ef97f792ec4a6c6d2a8380f188620a63a5 |
| [/home/hatch/workspace/goals/levnote/hidden_files/tasks/x134m-result.md](/home/hatch/workspace/goals/levnote/hidden_files/tasks/x134m-result.md) | 8763 | 515c897d28ff5883d7a994849494d9a3b0cccaa71efef32cce42f47cb07ac3ec |
| [/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-validation6-fix6-20261125-02/inputs/expected/g1-73-expected-list.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-validation6-fix6-20261125-02/inputs/expected/g1-73-expected-list.json) | 9158 | 41d14e99965f8bd0dd457b2898d602a283c48997ad4498b9aceda508f643ff15 |
| [/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-validation6-fix6-20261125-02/inputs/expected/g2-5369-expected-list.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-validation6-fix6-20261125-02/inputs/expected/g2-5369-expected-list.json) | 713006 | 96e6ea631965ebc0de555b68ad0dc9461519dd2aa290a90b2d5a182893ff5c8c |
| [tasks/s423-evidence/run-02/recovery-01/01-01-full-twenty-two.jsonl](/home/hatch/workspace/projects/LevNote/tasks/s423-evidence/run-02/recovery-01/01-01-full-twenty-two.jsonl) | 261600 | 8b6409bd7238ea1b11a437de046218694ceeb846d1bdedcca838d4446c8f62f1 |
| [tasks/s423-evidence/run-02/recovery-01/01-01-full-twenty-two.stdout.raw](/home/hatch/workspace/projects/LevNote/tasks/s423-evidence/run-02/recovery-01/01-01-full-twenty-two.stdout.raw) | 261600 | 8b6409bd7238ea1b11a437de046218694ceeb846d1bdedcca838d4446c8f62f1 |
| [tasks/s423-evidence/run-02/recovery-01/01-01-full-twenty-two.stderr.raw](/home/hatch/workspace/projects/LevNote/tasks/s423-evidence/run-02/recovery-01/01-01-full-twenty-two.stderr.raw) | 0 | e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855 |
| [tasks/s423-evidence/run-02/recovery-01/02-02-app-related-t02-color.jsonl](/home/hatch/workspace/projects/LevNote/tasks/s423-evidence/run-02/recovery-01/02-02-app-related-t02-color.jsonl) | 153905 | 7f70b8c9726d77a4fb7e50d5c9cf2f2c1caa33a3ed5661f361e62022abf4aab9 |
| [tasks/s423-evidence/run-02/recovery-01/02-02-app-related-t02-color.stdout.raw](/home/hatch/workspace/projects/LevNote/tasks/s423-evidence/run-02/recovery-01/02-02-app-related-t02-color.stdout.raw) | 153905 | 7f70b8c9726d77a4fb7e50d5c9cf2f2c1caa33a3ed5661f361e62022abf4aab9 |
| [tasks/s423-evidence/run-02/recovery-01/02-02-app-related-t02-color.stderr.raw](/home/hatch/workspace/projects/LevNote/tasks/s423-evidence/run-02/recovery-01/02-02-app-related-t02-color.stderr.raw) | 0 | e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855 |
| [tasks/s423-evidence/run-02/recovery-01/03-03-editor-existing.jsonl](/home/hatch/workspace/projects/LevNote/tasks/s423-evidence/run-02/recovery-01/03-03-editor-existing.jsonl) | 495213 | 742a75916634772e55848cf9dd4aa66b6e6f291bd5ec673ef4950e744a81a1d2 |
| [tasks/s423-evidence/run-02/recovery-01/03-03-editor-existing.stdout.raw](/home/hatch/workspace/projects/LevNote/tasks/s423-evidence/run-02/recovery-01/03-03-editor-existing.stdout.raw) | 495213 | 742a75916634772e55848cf9dd4aa66b6e6f291bd5ec673ef4950e744a81a1d2 |
| [tasks/s423-evidence/run-02/recovery-01/03-03-editor-existing.stderr.raw](/home/hatch/workspace/projects/LevNote/tasks/s423-evidence/run-02/recovery-01/03-03-editor-existing.stderr.raw) | 0 | e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855 |

本批两份交付文件的最终 bytes/SHA-256 见 [s425-result.md](../s425-result.md)，不在文件内部自哈希。旧账、产品四后像、原流、失败及停止记录按以上原始摘要保全；本批仅写三份新记账文档。报告因 goals 不在可写根而依用户回退授权存项目 tasks，未尝试越权，不能称 goals 归档已完成；该位置限制不新增产品债。

本账完成记账与机械对账，不自签新的独立复审。Git 调用链资格仍 NOT_DETERMINED，commit/push 均 HOLD；vet/build 本次 NOT_RUN、Git 检查点未交；A7 与最终 A17/L5、Windows／CI／D1 仍各按原债后置门。R50 接受本片与关闭缺陷的事实不扩张为上述门全部完成。

