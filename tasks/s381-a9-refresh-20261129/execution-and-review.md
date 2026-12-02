# S381 · 定向命令草案与独审工作单
**DRAFT / NOT RUN / 无 Go 运行令。** 下列命令只供 Bodhi 在实际后像停写、实名分配、独审并冻结运行物后复制到新的执行材料；本包不提供可启动 runner，不调用 wrapper/version/list/gofmt。批内定向运行可另外排期，四批仍作为一片接受。
## 执行根、工具和单槽
命令 cwd 为获准实施副本的仓库根，入口只用 `bash .localtools/native-go.sh`（该 wrapper 自行 cd native），与**同根** `.localtools/env.sh` 配对；绝不 source 候选 env 或复用 validation6/run02。源码副本不得与 live/候选/已消费证据同 inode/硬链接，原 7 modify 前像逐字核，3 create-only 用 lstat 确认缺席（断链符号链接也算存在）。
唯一产品包宇宙明确为 **`./app/ ./cmd/... ./core/... ./formats/... ./modules/... ./ui/...`**。下表只选宇宙内具名包；禁止 `./...`，不得把 handoffs/history/vendor 扫作产品根。wrapper、env、Go 二进制及 runtime、Node/依赖补丁26+7、vendor、工具链身份、平台/build tags、cwd/argv、外置 cache/tmp 和离线环境须按实际新根重冻；本次 pin 仅供对照，不授工具资格。
每次任何 Go 阶段（含 gofmt/list/version，如后续获准）都先由控制方取得 `/tmp/levnote-native-go.slot.lock` 排他 flock，持锁后扫描 `/proc/*/cmdline` 和 comm，覆盖 go/compile/link/asm/cgo/gofmt/test2json/*.test，保存锁 FD/进程身份与输入前后 pin。冲突或扫描错误先记录并等待/停手，不能把 /proc/exe 空读当独占；不向别片发信号，不另造槽。锁继承到子进程，真实父 wait/exit、零残留及后读完成后释放。阶段 launcher 墙钟/关闭/清理预算须事前具名冻结，不能把 Go 包内 300s 当 launcher 总预算。
## 每批定向 test 草案
测试选择器逐名且锚定；新增 33 顶层均 0 t.Run/0 新 SKIP，普通循环涵盖边界与 ABA。`expected_terminal=PASS` 是未来预期；当前全为 NOT_RUN，未正式注册。表内每条是单独新证据代的候选命令，不是依次自动执行的脚本。`-vet=off` 保持 test 与 vet 独立；不使用 -failfast 掩盖未跑身份，真实 FAIL 后不进入下一阶段。
### 批 1：合同与纯函数，4 身份

```bash
bash .localtools/native-go.sh test -json -vet=off -p=1 -parallel=1 -count=1 -timeout=300s -run '^(TestA9ImageReferenceRoundTripExactBytesAndRanges|TestA9ImageReferencePathRepresentationRefusesAmbiguity|TestA9ImageAdmissionFormatAndBudgetBoundaries|TestA9ImageAdmissionAggregateReservations)$' ./formats/markdown/
```

严格预期：batches.json 批 1 的完整 `(Package,Test)` 集合；每项恰一次 run/一次 PASS 终态、无子例/额外名，所选包命令终态成功。只验证本批候选定向行为，不代足额既有回归。

### 批 2：Markdown View 生命周期，6 身份

```bash
bash .localtools/native-go.sh test -json -vet=off -p=1 -parallel=1 -count=1 -timeout=300s -run '^(TestA9ResourceRequestRequiresCurrentMountedOwner|TestA9ResourceRequestRejectsBufferStampAndSelectionABA|TestA9ResourceCompletionRetirementAndDuplicateDelivery|TestA9ResourceCancellationDoesNotCancelSuccessor|TestA9ResourceFailureDisclosurePreservesSourceAndHistory|TestA9ResourceReadSuccessIsNotDocumentEdit)$' ./modules/markdownview/
```

严格预期：batches.json 批 2 的完整 `(Package,Test)` 集合；每项恰一次 run/一次 PASS 终态、无子例/额外名，所选包命令终态成功。只验证本批候选定向行为，不代足额既有回归。

### 批 3：App 资产事务，16 身份

```bash
bash .localtools/native-go.sh test -json -vet=off -p=1 -parallel=1 -count=1 -timeout=300s -run '^(TestA9AssetPublishNeverOverwritesOrRetriesOtherErrors|TestA9AssetStageShortWriteCloseAndVerificationFailures|TestA9AssetPublishedBeforeCommitFailureCleansOnlyOwnIdentity|TestA9AssetCleanupFailureRecordsActualOrphan|TestA9AssetTransactionCommitsOneUndoableReference|TestA9AssetUndoRedoAndSaveFailureKeepCommittedAsset|TestA9AssetTargetAdmissionRejectsReadonlyUnsavedIMEAndDraft|TestA9AssetDeliveryRejectsOwnerPathPolicyAndBaselineChanges|TestA9AssetCallbackReentryCannotWriteSuccessor|TestA9AssetCommittedBeforeChangedReentryKeepsAsset|TestA9AssetChangedUsesMountedObserverAndConsumeSourceChange|TestA9AssetNotificationAndCompletionAreExactlyOnce|TestA9AssetCanceledRunningWorkRetainsReservation|TestA9AssetCrashWindowMatchesDeclaredRecoveryContract|TestA9AssetSaveReopenPreservesBOMCRLFAndPercent20|TestA9AssetRetiredReportCannotReachSuccessor)$' ./app/
```

严格预期：batches.json 批 3 的完整 `(Package,Test)` 集合；每项恰一次 run/一次 PASS 终态、无子例/额外名，所选包命令终态成功。只验证本批候选定向行为，不代足额既有回归。

### 批 4：opt-in HTML 导出，7 身份

```bash
bash .localtools/native-go.sh test -json -vet=off -p=1 -parallel=1 -count=1 -timeout=300s -run '^(TestA9ExportResourceOptInPreservesLegacyLiteralBytes|TestA9ExportTwoPassUsesOneImmutableSnapshot|TestA9ExportRejectsStaleAndMismatchedResourceIdentity|TestA9ExportResourceOutputAndWarningBudgetBoundaries|TestA9ExportStrictRefusesResourceAndMermaidFailures|TestA9ExportApprovedFallbackPreservesFullSourceAndVisibleWarning|TestA9MermaidContractCancellationRejectsLateArtifact)$' ./formats/markdown/
```

严格预期：batches.json 批 4 的完整 `(Package,Test)` 集合；每项恰一次 run/一次 PASS 终态、无子例/额外名，所选包命令终态成功。只验证本批候选定向行为，不代足额既有回归。

## 足额回归与 A8 白名单
从 live 六根按文本 imports 重新做保守反向闭包（包含测试，不解释 build tags）：**app、cmd/levnote、cmd/levnote-markdown-export、formats/markdown、modules、modules/graphview、modules/imageview、modules/markdownview、modules/sourceview、ui/editor**，仍为十包。这是本次独立扫描结果，非直接复用旧包数；实际 A9 落笔后须再算，core/text 的 Patch/Selection 全回归可另列为相关支架，不能当旧包数已覆盖它。
冻结者须从真实后像双向列出所有旧顶层、动态/直接子例、平台/no-test/SKIP原理由、前驱已登记新增与 A9 33；不能照抄548/5369或做5369+33。新增 A13/A11/Tab/i18n 状态分栏，运行集合和归属分栏。只跑四条新增选择器不能形成 SLICE_VALIDATED。
**A8 的禁运行集如下（已直接从 S374 live 源码枚举，3 app + 6 graphview）：**

- `levnote.local/native/app::TestHostFindFocusRoutesRejectWithoutPanelOrFocusEffects`
- `levnote.local/native/app::TestHostFindFocusRequestDoesNotCrossCurrentOwner`
- `levnote.local/native/app::TestHostFindFocusAdmissionOrderAndOwnedErrors`
- `levnote.local/native/modules/graphview::TestSceneHostFindFocusReadyLoadedLabel`
- `levnote.local/native/modules/graphview::TestSceneHostFindFocusLoadingFailureAndMissingProvider`
- `levnote.local/native/modules/graphview::TestSceneHostFindFocusRefreshReleaseAndLateCompletion`
- `levnote.local/native/modules/graphview::TestSceneHostFindFocusBufferIdentityAndVersion`
- `levnote.local/native/modules/graphview::TestSceneHostFindFocusTruncationAndReadableDetail`
- `levnote.local/native/modules/graphview::TestSceneHostFindFocusRepeatedObservationPreservesState`

R35/R37 的口径是**事前白名单执行**，绝不全包执行再从 JSONL 扣掉 A8。app/graphview 在 HOLD 未解除时，冻结完整许可顶层清单（相关旧集＋已许可前驱＋A9），减去上述九名，并独审核全部分支/子例，生成逐包 `^(完整名1|完整名2)$`；实际 argv 要写完整选择器，不能用示意词启动。顶层获准不等于可漏其子例；JSONL 守卫比较完整父子身份集合，禁止任何 forbidden run 事件。白名单必须先于启动冻结，不能从 stdout 反推。允许集、必需集、合法 SKIP 与包终态分别列明。
后继命令形状（**占位，不可执行**）为 `bash .localtools/native-go.sh test -json -vet=off -p=1 -parallel=1 -count=1 -timeout=300s -run <事前审过的完整白名单正则> ./app/` 与 graphview 对应命令；两包独立记账。其它闭包包也只取许可旧/新身份和事前确定的子例，不能顺手把未授权 Tab/i18n 等切片合验。若要联合执行先由 Root/Bodhi 签同一后像、各片足额 union、同工具和唯一槽。
R37 已将 Tab 的 app 全包回归延后，A9 不反向取消这一 HOLD。当前普通的“app/graphview 足额全包接受”必须记债；有限白名单通过只证明许可集合。A8 登记执行获准后，另冻两全包补验。选取不含 A8 增量的独立实施副本若有需要，应另经具名选源/差额审查，不删除或回滚 live A8，也不伪称其为当前完整 live。
## vet / build 草案与放行点
只在该片 test 证据及守卫独审通过后，再由控制方分别签发下一阶段。每个阶段各有新 run_id、命令/双流/exit/锁/输入前后 guard/清理收据；失败原件封存、后阶段 NOT_RUN，修复不能在旧冻结轮改源。不得用默认 test 隐式 vet 代第二阶段。
候选的闭包 vet（根目录 cwd，**未获本包执行授权**）：

```bash
bash .localtools/native-go.sh vet ./app/ ./cmd/levnote/ ./cmd/levnote-markdown-export/ ./formats/markdown/ ./modules/ ./modules/graphview/ ./modules/imageview/ ./modules/markdownview/ ./modules/sourceview/ ./ui/editor/
```

vet 无逐测试终态，按包/命令结果及原始输出实报；不能把通过写成33项 PASS。vet 包含测试编译/分析而 `-run` 不能过滤它：控制方须先明确允许分析 A8 等并发源码的范围，或保持受影响包阶段 HOLD；不能借 A9 命令替 A8 签 vet。当前 S382 的专用 vet/build 派工只属于 A11，不自动转授本包。
复审 vet 后的候选六根 build（逐根单独记录，唯一槽串行；每行另签阶段预算）：

```bash
bash .localtools/native-go.sh build ./app/
bash .localtools/native-go.sh build ./cmd/...
bash .localtools/native-go.sh build ./core/...
bash .localtools/native-go.sh build ./formats/...
bash .localtools/native-go.sh build ./modules/...
bash .localtools/native-go.sh build ./ui/...
```

这是期望的整合 build 草案，须在 A9/其它片输入可冻结且根级范围获准后执行；包 build 不跑测试身份，不代表 A8 或 Windows 行为接受。若写者仍活跃、上一阶段未审、阶段范围不明或出现漂移，停于具体条件，不自行扩权。
## 独审安排与停写点
| 点位 | 审者/责任 | 必核出口 |
|---|---|---|
| 开工前 | Bodhi 具名非写者 | R2/R35、真实 X128+S382 顺序出口、正确A9/ready03审件、10前像、独立实施副本、唯一Host租约、Tab/A8错窗；本包编制者无自动实施权 |
| 批①停点 | 非写者做中间检查，可与最终审者同人 | 3文件、O01–04；唯一seam/纯函数不触IO；PNG/JPEG白名单和预算/UTF16/%20/after上下文/解析更低限制；缺seam拒绝；不签片接受 |
| 批②停点 | 非写者 | 2文件、O05–10；owner/ABA/取消/重复/真实Buffer；读取成功不改dirty/history；不绘制接线、不偷加provider |
| 批③停点 | 非写者 | 3文件、O11–26；真实Adapter/mount、原error/nil/readonly/IME/草稿、no-replace/清理身份、独立账本、一步Patch、Changed重入前事实、保BOM/CRLF |
| 批④/整片停写 | 与写者不同的人独审完整10件33身份 | 2文件、O27–33；默认严格/显选兼容、字面HTML转义/data和warning预算/同一快照/错误优先级；旧API逐字节，Mermaid不冒充实现；负控和真实want |
| 运行冻结前 | 独立冻结者＋身份/capture审者 | 重算足额旧/新完整键、A8禁集、平台/子例、required及allowed capture全集、工具/env/wrapper/预算；检查无自审、无活跃写者 |
| test→review | 非执行者独审 | 真实双流/父wait/exit、每名run/终态、包终态、白名单精确相等、guard、capture解码、零残留；保失败 |
| vet→review→build | 逐阶段不同于写者的审者；Bodhi派执行者 | 阶段独签、不拼绿、六根build逐根结果，未运行项和HOLD具名保留 |
| 后像接受 | Root | A9基础片范围、完整验证和欠账；A7/A17/L5/Windows/发行与Git资格各自不代签；租约释放后A10重钉 |

所有审者/冻结者/执行者姓名目前 **UNASSIGNED**，不得以本材料存在当作接收。准备静审 PASS（X85、A9准备审、S314b）只保历史材料范围；本片产品独审仍必须针对实际十文件后像。

规范阶段顺序（供静态核验按字面核同）：**test→review→vet→review→build**。先前只分别写各边界，未提供这一完整连续标识；此处补齐，不改变任何命令或放行条件。
