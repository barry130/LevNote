**刷新已完成（材料态，开工仍 HOLD）。** S381 已按当前 live 重钉四批 3＋2＋3＋2、累计 10 文件及 33 个顶层／零子例身份；相对 S328，10 个写目标内容/缺席未变，直接只读输入 `editor.go` 已换为 S368 后像，六产品根回归闭包另有 27 件波次一差额，需消费 A11/S378、A8/S374、Tab/S368 及并发资源后像。仍缺 S382 的阶段闭合、Bodhi 实名派工/单写窗口/实施副本、实际产品独审及运行冻结/唯一 Go 令；X128 PASS 已读但不代签 A11 整片或 A9 开工。另有 brief 中历史编号与现场账本不符，已按实件路径消歧，待 Bodhi 核认。

# S381 · A9 基础片开工准备刷新

编制：星驰，2026-11-29；实施观察根 `/home/hatch/workspace/projects/LevNote`。本次只创建下列材料，不写产品/旧计划/A7候选/validation6，不调用 Go、gofmt、Tester、vet、build、worker，不提交或推送。

材料目录：[tasks/s381-a9-refresh-20261129](/home/hatch/workspace/projects/LevNote/tasks/s381-a9-refresh-20261129)。本报告位于仓库 `tasks/s381-result.md`；用户指定的 goals 任务目录在本会话文件系统权限中只读，**宿主向 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s381-result.md` 的归档仍待完成**，本报告没有冒称已归档该路径。

## 交付入口

| 文件 | 用途 |
|---|---|
| [tasks/s381-a9-refresh-20261129/batches.json](/home/hatch/workspace/projects/LevNote/tasks/s381-a9-refresh-20261129/batches.json) | 逐批精确路径/操作/旧观察与新live pin、完整33身份/独立want引用及fixture；保留未注册未运行状态 |
| [tasks/s381-a9-refresh-20261129/live-pins.json](/home/hatch/workspace/projects/LevNote/tasks/s381-a9-refresh-20261129/live-pins.json) | 563件六产品根现场pin、27件历史差额、26件只读依赖、工具pair与A8九禁集；不是执行freeze |
| [tasks/s381-a9-refresh-20261129/inputs.json](/home/hatch/workspace/projects/LevNote/tasks/s381-a9-refresh-20261129/inputs.json) | 具名已读来源完整bytes/SHA-256、R35/R2/S328/A9 P2/ready03/X128及编号消歧 |
| [tasks/s381-a9-refresh-20261129/shared-host.md](/home/hatch/workspace/projects/LevNote/tasks/s381-a9-refresh-20261129/shared-host.md) | 唯一Host写者事件窗口、Tab/A8错窗、停写与释放/A10交接 |
| [tasks/s381-a9-refresh-20261129/execution-and-review.md](/home/hatch/workspace/projects/LevNote/tasks/s381-a9-refresh-20261129/execution-and-review.md) | 四批逐名定向命令草案、六根/白名单/Go唯一槽纪律、完整片独审与后续阶段 |
| [tasks/s381-a9-refresh-20261129/conflicts.md](/home/hatch/workspace/projects/LevNote/tasks/s381-a9-refresh-20261129/conflicts.md) | 10目标精确pin表及27项改动者/消费后像/冲突和未闭条件 |
| [tasks/s381-a9-refresh-20261129/verify.py](/home/hatch/workspace/projects/LevNote/tasks/s381-a9-refresh-20261129/verify.py) | 只读材料与源保护核验器；不调用Go/不写输入 |
| [tasks/s381-a9-refresh-20261129/verification.json](/home/hatch/workspace/projects/LevNote/tasks/s381-a9-refresh-20261129/verification.json) | 本次真实静态核验结果与末次回读；未生成任何产品PASS |
| [tasks/s381-a9-refresh-20261129/manifest.json](/home/hatch/workspace/projects/LevNote/tasks/s381-a9-refresh-20261129/manifest.json) | 本包自有文件和报告摘要索引（不包含自身） |

## 四批开工清单

以下为本次实际重读摘要；完整 dev/ino/nlink/编码/历史比较见 JSON。7件现存目标均普通文件、非symlink、nlink=1；3目标以 lstat 判缺席，不把缺席写成0字节文件。

| 批 | 路径 | 前像/操作 | bytes | SHA-256 |
|---|---|---|---:|---|
| 1 | `native/ui/editor/contract.go` | 现存/modify | 5877 | `643fe9e379a99cc1e064acee1f6e7e7101d5f1bfed8d033270c30b803e1d0da6` |
| 1 | `native/formats/markdown/image.go` | ABSENT/create-only | — | `None` |
| 1 | `native/formats/markdown/image_test.go` | 现存/modify | 11686 | `ce11258b0a1e71bb2b7ea15ebdea26d298558ed63a9ff43bd492578e8b6a90f5` |
| 2 | `native/modules/markdownview/image_reference.go` | ABSENT/create-only | — | `None` |
| 2 | `native/modules/markdownview/image_reference_test.go` | 现存/modify | 16963 | `9ef851fa5a414e0f0f26512822cc4e63ad62f128c9cc9e271a1c6c44e57000bc` |
| 3 | `native/app/assets.go` | ABSENT/create-only | — | `None` |
| 3 | `native/app/reference.go` | 现存/modify | 11307 | `4ff2a6907089623fd3efb65cb11fee780d74e87fdf2567222a7a0ca06572f8f5` |
| 3 | `native/app/markdown_image_reference_app_test.go` | 现存/modify | 7929 | `a5cba2e870aebbdfd3cd4f9f0c41e1d60962278bcc542de8c6973c944abbb0ac` |
| 4 | `native/formats/markdown/export.go` | 现存/modify | 14618 | `a22641f39d99de7daaf67e3b9ba4a20fe145172d56ba400a9f47b0f77b4622eb` |
| 4 | `native/formats/markdown/export_bytes_test.go` | 现存/modify | 10059 | `f39f5dd0a3b6053b9ed048f532b273814e7988e764aa3c47e79bcbcb36d2cfa5` |

批间依赖为 **①合同/纯函数 → ②View生命周期 → ③App事务及Host接线 → ④opt-in HTML**。每批逐文件读/改/回读后有内部停点，四批累计10件作为**同一基础片**停写、独审、受控验证与Root接受；四个小批不是四次接受，H9-10两测试/八身份不混入。

## 33 身份逐批归属

以下包名前缀均为 `levnote.local/native/`，完整机器键及源码文件/独立want/未来预期在 batches.json。此刻全部 **REFRESHED_RESERVED / NOT_REGISTERED / NOT_IMPLEMENTED / NOT_RUN**，不是33 PASS。

| 批 | oracle | 包 | 顶层Test名 |
|---|---|---|---|
| 1 | O01 | `formats/markdown` | `TestA9ImageReferenceRoundTripExactBytesAndRanges` |
| 1 | O02 | `formats/markdown` | `TestA9ImageReferencePathRepresentationRefusesAmbiguity` |
| 1 | O03 | `formats/markdown` | `TestA9ImageAdmissionFormatAndBudgetBoundaries` |
| 1 | O04 | `formats/markdown` | `TestA9ImageAdmissionAggregateReservations` |
| 2 | O05 | `modules/markdownview` | `TestA9ResourceRequestRequiresCurrentMountedOwner` |
| 2 | O06 | `modules/markdownview` | `TestA9ResourceRequestRejectsBufferStampAndSelectionABA` |
| 2 | O07 | `modules/markdownview` | `TestA9ResourceCompletionRetirementAndDuplicateDelivery` |
| 2 | O08 | `modules/markdownview` | `TestA9ResourceCancellationDoesNotCancelSuccessor` |
| 2 | O09 | `modules/markdownview` | `TestA9ResourceFailureDisclosurePreservesSourceAndHistory` |
| 2 | O10 | `modules/markdownview` | `TestA9ResourceReadSuccessIsNotDocumentEdit` |
| 3 | O11 | `app` | `TestA9AssetPublishNeverOverwritesOrRetriesOtherErrors` |
| 3 | O12 | `app` | `TestA9AssetStageShortWriteCloseAndVerificationFailures` |
| 3 | O13 | `app` | `TestA9AssetPublishedBeforeCommitFailureCleansOnlyOwnIdentity` |
| 3 | O14 | `app` | `TestA9AssetCleanupFailureRecordsActualOrphan` |
| 3 | O15 | `app` | `TestA9AssetTransactionCommitsOneUndoableReference` |
| 3 | O16 | `app` | `TestA9AssetUndoRedoAndSaveFailureKeepCommittedAsset` |
| 3 | O17 | `app` | `TestA9AssetTargetAdmissionRejectsReadonlyUnsavedIMEAndDraft` |
| 3 | O18 | `app` | `TestA9AssetDeliveryRejectsOwnerPathPolicyAndBaselineChanges` |
| 3 | O19 | `app` | `TestA9AssetCallbackReentryCannotWriteSuccessor` |
| 3 | O20 | `app` | `TestA9AssetCommittedBeforeChangedReentryKeepsAsset` |
| 3 | O21 | `app` | `TestA9AssetChangedUsesMountedObserverAndConsumeSourceChange` |
| 3 | O22 | `app` | `TestA9AssetNotificationAndCompletionAreExactlyOnce` |
| 3 | O23 | `app` | `TestA9AssetCanceledRunningWorkRetainsReservation` |
| 3 | O24 | `app` | `TestA9AssetCrashWindowMatchesDeclaredRecoveryContract` |
| 3 | O25 | `app` | `TestA9AssetSaveReopenPreservesBOMCRLFAndPercent20` |
| 3 | O26 | `app` | `TestA9AssetRetiredReportCannotReachSuccessor` |
| 4 | O27 | `formats/markdown` | `TestA9ExportResourceOptInPreservesLegacyLiteralBytes` |
| 4 | O28 | `formats/markdown` | `TestA9ExportTwoPassUsesOneImmutableSnapshot` |
| 4 | O29 | `formats/markdown` | `TestA9ExportRejectsStaleAndMismatchedResourceIdentity` |
| 4 | O30 | `formats/markdown` | `TestA9ExportResourceOutputAndWarningBudgetBoundaries` |
| 4 | O31 | `formats/markdown` | `TestA9ExportStrictRefusesResourceAndMermaidFailures` |
| 4 | O32 | `formats/markdown` | `TestA9ExportApprovedFallbackPreservesFullSourceAndVisibleWarning` |
| 4 | O33 | `formats/markdown` | `TestA9MermaidContractCancellationRejectsLateArtifact` |

分布：批①4、批②6、批③16、批④7＝33；formats/markdown合计11、markdownview6、app16；0新增子例/0新增SKIP。已对live六根静态顶层声明查名，碰撞0；动态/平台身份必须在实际实现后再双向登记，原validation6 G1=73/G2=5369不动、不计算投影通过。

## 关键冲突和顺序

- **10写目标并未被波次一改动**；本次重新采得7内容pin及3缺席恰同S328。唯一原包直接只读变化是S368 `editor.go`：40,743→41,493 B，新SHA `10e3cf316da4f9fd876c60b1312a9c346f7ffaf212e219f3ad8097ffb2000bbb`。它仍归Tab接续写者，A9不得改。
- **A11选像**为S378（parse/complex/drawio_shapes）加保持的S370 svg/draw，X128已PASS；不退回S370/S376旧测试像。X128不接受整棵当前树，S382仍须阶段闭合/复审，再由Bodhi按硬顺序派A9。
- **A8/S374**八域与A9十域无交集；workbench=8,521 B / `f7877e0246e44d77486e4285d55873a8bcbd29366e2a2b7e88255c12200a06ec` 是R37选定Tab接续输入。X127静审PASS不解除A8运行HOLD，A9回归事前排除3个App＋6个Scene新身份，不能全包跑完再滤。
- **A13/i18n/Tab**后像和新身份会进入包闭包；旧独立副本PASS不覆盖live联合oracle，S383在跑的清单守卫需要末次停写pin。27件差额逐项列在conflicts.md，改动归属按各片证据确认，不把dirty树归本任务。
- **单写Host**：contract.go和reference.go始终同一A9-SHARED-HOST实名写者，贯穿批①到批③并持至片级封存；与Tab/A8共同输入变更错窗，停写独审/运行期间不得被其它片改动。A10等A9实际后像获审/验证/Root接受及租约释放后只读消费；A12真实发布路线仍HOLD。

## 已读来源与编号纠正

有效依据为 `.localtools/bodhi-continuation/a7-candidate/root-ruling-r35-20261129.md`、R2-09/10、S328 `a9_source_scope`、A9 `a9-s1-execprep-r1-20261126-01` 的P2/scope/oracle、`a10a11-r1-ready-03`、`a9-prep-review-result.md` 与 `a10a11-rereview-result.md` 的准备审PASS，以及S314b对R2的复核。旧R1“先A7才实现”口径已按R35修正为实现先行；A7/A17/L5/Windows最终接受仍另账。

现场session-ledger记A9准备为S241、ready03为S250/复审X85；S246=Windows准备、S252=R2裁定包、X86=r15草案④FAIL。用户brief的三个编号不能与这些现存记录强行同名；本包按路径/bytes/SHA引用正确材料，未重写历史。Bodhi可在派工入口补编号别名映射，本包不伪造X86 PASS。

## 运行和独审边界

四批定向命令已逐名锚定33个Test，test显式 `-vet=off -p=1 -parallel=1`；六根宇宙、十包保守反向闭包、A8九禁集、足额旧新union/required+allowed capture/配对wrapper+env与唯一flock槽均已列清。白名单未获最终后像/人员/平台/子例冻结前，命令只是草案；运行后才报告真实终态，不从旧PASS拼绿。test→review→vet→review→build各阶段独签，真实失败即停并保原件。

中间检查①纯函数/唯一seam、②owner/ABA/取消、③真实mount/资产发布/Patch/通知事实、④完整快照/HTML字面oracle；最终非写者审完整10文件33身份。写者/独审者/冻结者/执行者均须Bodhi具名本人接收，本包未代填。正式开工、Go和后像接受均未授予，材料完成不解除这些门。

## 封包前状态刷新（晚于首轮采样；旧段保留为该时点观察）

- **S382 原轮确实在 Go 启动前停止**：1/1,419 冻结输入漂移正是 inventory_test.go 16,859→17,316 B（S383 域内修改），test/vet/build 全 NOT_RUN，0 身份执行。不能把它写成 test FAIL 或既有通过。现场账本已派 S382b 新代重冻/回归；截至本次回读未取得 S382b 阶段闭合结果，vet/build仍须逐阶段复审后另派。A9仍等其出口与Bodhi派工。
- **S383 已停写交付**：17,316 B / `3f35ac47a65e78af6dc16b02b3fccee0559dd8f8b75b6cf916423c20c08c9062`，恰为本包采样pin；报告85 PASS、0新增身份，独审仍待。先前段落所述“在跑”是观察时状态，此补记更新为停写后像，不把85 PASS计入本任务。
- **S368b 接续验证仍有两项FAIL**：同一新冻22身份20 PASS/2 FAIL，原22并未闭合；相关白名单和Editor回归分账。来源为控制方ledger及具名报告，不是S381实跑。Tab写者停线后像不变，S384归因仍在其新诊断域，不据此给A9正式后像接受；A9开工仍需具名选源/错窗。

晚读来源的精确pin如下（该补记只增材料，不更新旧输入清单或历史收据）：

| 路径 | bytes | SHA-256 |
|---|---:|---|
| `tasks/s382-result.md` | 9067 | `11951fa92c250f35a3f69dbcc6680325bef109b87d32a4d79b17adbf8f44746f` |
| `tasks/s382-result-supplement-01.md` | 1656 | `0b2ce516a7589285b8e76aaa02d6dfc27ba4b5aa3db4ba3c94dad1a3096766b2` |
| `tasks/s383-result.md` | 13852 | `08b3dcc5c3d4fb0823ba0224d9416dcd0929408642b80dc05496f5bad6db5a7a` |
| `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s368b-result-full.md` | 15744 | `7db7e9f81393426af2b9afdd4dd866c04f5431d4a3bd79126aec16cd51c7a6fc` |
| `/home/hatch/workspace/goals/levnote/hidden_files/tasks/x131-result.md` | 5212 | `4c2e498c628b8ca25537a46cf876d7797039588996a9b5907cb9e0dbd2292905` |

**X131 当前复审结论补钉：总 verdict=FAIL。** 已实读全文：逐项成绩/白名单/源pin保全PASS，但R37运行前独审者未具名的绑定缺口不闭合；ForeignInputs报告的失败时点亦须更正为“正反导航检查通过 → cleanup()/Frame → 第238行查询失败”。不把S368b原报告的错误时点当根因，不倒填原签发，也不据其局部PASS接受Tab；本包只读消费停线后像，继续等Bodhi选源/错窗。

## 本次静态核验与保全

封包前静态核验 **170/170 通过、0失败**；33身份原oracle（除本包状态字段）逐字段保留，7前像/3缺席、26只读依赖及27项差额一致，A9当前新增声明碰撞0；S378三后像逐字相等，563件产品文件自本次采样至末次回读内容及成员均未变，已读旧材料摘要未变。验证器不调用子进程/Go、不写任何输入。

最初材料自检有1个“完整阶段顺序连续字面标识缺失”（169通过/1失败），仅在本任务尚未封存的新命令草案尾部补明 `test→review→vet→review→build`，原草稿正文保留；初次与修正后结果均封存在verification.json，不改写成首次全绿。这是材料检查，不是产品测试失败或通过。manifest排除自身，收齐本包8件其它文件及本报告的bytes/SHA-256；封存后只读回核。

外部落点状态：`NOT_WRITTEN_OUTSIDE_ALLOWED_ROOT`。需有goals写权的控制方按manifest中本报告pin create-only归档并回读；本会话不请求扩大权限，不冒称goals已送达。
