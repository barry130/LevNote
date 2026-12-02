测试落地与开发实跑已完成：新增 17/17 PASS，旧回归 125/125 PASS，合计 **142 PASS / 0 FAIL / 0 SKIP**，没有缺失、重复或额外身份；当前冻结后像未发现已确认的产品缺陷。仍缺独立运行后审、并发修改后的 live 集成复验，以及另域的 A7 行为接受和真实 Windows worker 资格证据。本报告不签生产件、不启动或代替正式轮。

# S369 · A13 测试落地与实跑

实现者/开发执行者：星驰 S369；日期：2026-11-29 UTC。依据翔哥当日“先推实现，验收回头补”的新指令推进，不等待 A7 行为验收；S313 执行包中旧的等待放行条款按本次直接实施/开发运行授权处理，后审与生产接受仍未作出。已阅读 HANDOFF.md、native/AGENTS.md、S313 执行包、S239 两草案/身份注册表/收据及 X77 准备审 PASS。X77 的 PASS 未当作运行结果。

## 实际写域与输入

- 工程新增仅为 `native/core/plugins/fixture_test.go` 与 `native/app/plugin_fixture_test.go`。两目标创建前均复核缺席；逐文件读取、create-only 写入和字节回读，工程编辑批次最多 2 文件。未用脚本批量改工程源码；执行副本是归档复制，证据脚本只生成登记/日志与调用测试。
- core/plugins 正式文件逐字节沿用草案。app 正式文件先逐字节落地；首轮发现测试接线错误后，仅把 `a13OpenDiagram` 移到 `uiDispatch` 队列安装之前，并补一行原因注释。未更改任何断言、语义 oracle、fixture 读取规则或产品实现；精确差异见 [app 草案差异](s369-evidence/attempt02/app-test-draft-diff.patch)。
- 两正式文件均保持 UTF-8、无 BOM、LF；core 为 7,854 B/224 LF，app 为 26,173 B/605 LF。app 相对草案多 71 B/1 LF，是已记录的接线调整，不是换行转换。
- 唯一成功插件输入仍为真实仓库文件 `native/examples/plugins/diagram-notes.json`：179 B，SHA-256 `317fb43c43863a092ff7aa346c1a436a26c75a8be41dc5e74c7f184aae529a07`，前后不变。运行中的独立副本也是该原件的逐字节副本。成功安装走真实路径与生产 `InstallFile`；缺失/读取失败仍直接 FAIL，无 Skip、内联成功清单、fallback 或测试内摘要行为断言。
- 未写 A7 候选、validation6、A15、A9/A10/A11 产品/测试写域、旧测试、helper、fixture、go.mod 或依赖；validation6 仍为 G1=73/G2=5369，新增身份只登本次后继注册表。没有启动真实 worker、单独执行产品 build/打包、签件、提交推送或正式轮。

| 正式文件 | SHA-256 |
|---|---|
| `native/core/plugins/fixture_test.go` | `2c7ebbd7a0bc90810fa223d9a844983b746d49a92fa2465f694778cbc9446a78` |
| `native/app/plugin_fixture_test.go` | `1b63a6cc9bcb3383d96c6682748e8ee7570b057a6c2e24c33613815009f1f9d3` |

## 选源、运行与唯一 Go 槽

选源为开工时 HEAD `43057c5b656b51edf882fd50694e49fdc81276e2` 的相关 live 前像，加本次两份 A13 测试。历史 source map 的 SHA-256 仍为 `20b3ad43efe95fb92f498d0ae9420220b3416b553d3bfbe74bdd3e73266ca480`，本次 1,393 项开工输入与其中对应的 source_metadata 字节摘要全部匹配；这是有限输入观测，不是全树/A7 接受。

两次分别使用 `.localtools/bodhi-continuation/s369-a13-dev-20261129/` 与 `.../s369-a13-dev-20261129-02/` 的非硬链接源码副本。第二次从第一份冻结副本继承产品源码，只更新已授权 A13 新测试接线；1,393 个不同源码/依赖/入口输入逐件核摘要和 inode，结束后 0 项副本漂移。Go 工具链只读共享，构建缓存可共享，第二次临时目录为独立真实目录。第一次 cp 试图保留属主时遇到沙箱 EINVAL，字节和非硬链接核验通过；第二次复制明确不保留属主。

其他会话在运行期间修改了 live 产品文件。首轮后发现 6 项，最终回读发现 11 项，完整 before/after 摘要列在 [after.json](s369-evidence/attempt02/after.json)。这些修改没有导入本次运行，尤其没有消费并发 A11 几何变更，仍使用原独立矩形 oracle。所有 PASS 仅对应上述冻结副本；不能外推为移动中的最新 live 后像已验收。本次写入的两个正式测试与最终执行副本逐字节相同。

Go 唯一入口均为各独立副本中的 `bash .localtools/native-go.sh`，入口和 env.sh 与仓库原件同字节；版本门确认 Go 1.27.3，离线 vendor、禁代理/校验联网、遥测关闭。只选择六个产品根：`./app/ ./cmd/... ./core/... ./formats/... ./modules/... ./ui/...`，未用裸 `./...`。固定参数为 `test -json -p 1 -parallel 1 -count=1 -timeout=300s -run <39 个精确顶层名的锚定并集>`；完整 argv、cwd、capture 环境和注册表摘要在两份 launch.json，未跑额外产品 suite、vet 或 build。

每次启动前先持有共享 advisory flock `/tmp/levnote-native-go.slot.lock`，扫描当前可见 `/proc` 的 Go/test/vet/build 进程；两次均未发现既有占用，冲突等待次数均为 0。两次串行且不重叠。进程观察有一个 PID 命名空间差异：`Popen.wait` 返回的 PID 都为 3，但 `/proc` 中实际 Go 根分别为 7936、14060，初版监测因此把自己的树误标为 external/slot_conflict=true。原始错误标记未覆盖；按完整精确命令、唯一副本工具路径和 PPID 链独立回读，分别 90/67 个观察到的 Go/tool/test PID 全属本次唯一树，未归属进程为 0，终点无 Go 残留。详见两份 slot-reconciliation.json；此结论限于可观察命名空间和共享锁，不是全宿主证明。

| 开发运行 | UTC 开始 → 结束 | 新增身份 | 全并集 | wait exit |
|---|---|---|---|---|
| 首次：原草案+带 symlink 临时目录 | 2026-11-29T05:22:50.569045+00:00 → 2026-11-29T05:27:11.271737+00:00 | 6 PASS / 11 FAIL | 124 PASS / 18 FAIL | 1 |
| 第二次：测试接线与临时目录修正 | 2026-11-29T05:28:37.667982+00:00 → 2026-11-29T05:31:22.971985+00:00 | 17 PASS / 0 FAIL | 142 PASS / 0 FAIL | 0 |

首轮真实失败全部保留。第二次运行是有明确环境/测试修正后的开发验证；没有修改产品、旧测试或降低 oracle 来消红。每次一次命令内完整执行已登记并集，以满足逐项结果要求；首轮结束后未再用原命名空间重试。两份 stdout.jsonl、stderr.txt、launch.json、wait-and-cleanup.json 和 results.json 均保留。stderr 为空；Fontconfig 的缓存警告在原 JSONL 中保留，未当成测试通过或 Windows 证据。

## 缺陷与修正记录

**已确认产品缺陷：0。** 不能把首轮的 18 个 FAIL 聚合身份直接算成 18 个产品缺陷；静态定位及同断言复跑表明它们来自以下两个接线问题。

| 编号/类别 | 文件或配置、行为与复现 | 处理/验证 |
|---|---|---|
| S369-H01 · 执行环境 | 首份副本的 `.localtools/linux-cache` 指向原缓存，TMPDIR/GOTMPDIR 路径含 symlink。`native/core/document/document.go:115` 的 canonical 会 EvalSymlinks，测试仍与 t.TempDir 原路径比较；复现为首轮 source preservation、本地 reference 和 SaveAs 原路径断言 FAIL。没有证据表明内容/历史真的丢失。 | 第二份副本仅共享 build/gopath，tmp 改为真实目录；原断言通过。首轮日志完整保留。 |
| S369-T01 · 预备测试接线 | `native/app/plugin_fixture_test.go` 的 NativeSVGAndHostExport 在 Open 之前安装队列型 uiDispatch。`native/app/app.go:1164` 因此异步打开，立即 requireDrawioRoute 得到 nil，尚未触达 SVG。 | 只把真实 Open/挂载提前；仍保留相同第二页、矩形、源保真、请求、精确发布和警告断言。第二次真实 SVG 与 fake 发布各自 PASS。 |

若后续最新 live 集成复验暴露真实产品问题，应另列文件/行为/复现并派产品修复；本任务没有顺手修产品。

## 身份与证据逐项结果

正式后继注册为 10 新顶层 + 7 新子例；29 个旧顶层选择器从实际源码展开为 125 项，精确 union 为 142 项（39 顶层 + 103 子例）。逐项终态直接来自 JSONL 的 pass/fail/skip 事件，未以命令退出码代替。142 个注册身份均各有一个终态；0 缺失、0 重复、0 未注册、0 SKIP。旧 readonly 允许保留的既有 SKIP 本次也未发生；capture 环境已设置，light/dark 子例实际运行。

包别名：A = `levnote.local/native/app`；P = `levnote.local/native/core/plugins`；M = `levnote.local/native/modules`。完整包、文件/行、平台、capture 和预期终态见 [正式身份注册表](s369-evidence/attempt02/identity-registry.json)。下表“新增”为本片正式测试，“旧”为只读回归。

| 类别 | 包 | 完整测试身份 | 首轮 | 第二次 |
|---|---|---|---|---|
| 新增 | P | `TestRepositoryDiagramNotesFixtureInstallReloadLifecycle` | PASS | PASS |
| 新增 | P | `TestRepositoryDiagramNotesFixtureRejectsInvalidManifest` | PASS | PASS |
| 新增 | P | `TestRepositoryDiagramNotesFixtureRejectsInvalidManifest/malformed-json` | PASS | PASS |
| 新增 | P | `TestRepositoryDiagramNotesFixtureRejectsInvalidManifest/unknown-native-route` | PASS | PASS |
| 新增 | P | `TestRepositoryDiagramNotesFixtureRejectsInvalidManifest/executable-field` | PASS | PASS |
| 新增 | P | `TestRepositoryDiagramNotesFixtureReloadFailureDisclosure` | PASS | PASS |
| 新增 | A | `TestRepositoryDiagramNotesFixtureInstallNewOpenRender` | FAIL | PASS |
| 新增 | A | `TestRepositoryDiagramNotesFixtureNativeSVGAndHostExport` | FAIL | PASS |
| 新增 | A | `TestRepositoryDiagramNotesFixtureDisableEnablePreservesSource` | FAIL | PASS |
| 新增 | A | `TestRepositoryDiagramNotesFixtureDisableEnablePreservesSource/writable` | FAIL | PASS |
| 新增 | A | `TestRepositoryDiagramNotesFixtureDisableEnablePreservesSource/readonly` | FAIL | PASS |
| 新增 | A | `TestRepositoryDiagramNotesFixtureMissingAdapterDisclosure` | FAIL | PASS |
| 新增 | A | `TestRepositoryDiagramNotesFixtureMissingAdapterDisclosure/writable` | FAIL | PASS |
| 新增 | A | `TestRepositoryDiagramNotesFixtureMissingAdapterDisclosure/readonly` | FAIL | PASS |
| 新增 | A | `TestRepositoryDiagramNotesFixtureRefreshFailureDisclosure` | FAIL | PASS |
| 新增 | A | `TestRepositoryDiagramNotesFixtureInstallFailureDisclosure` | FAIL | PASS |
| 新增 | A | `TestRepositoryDiagramNotesFixtureInvalidDocumentDisclosure` | FAIL | PASS |
| 旧 | P | `TestSchema3StrictAdmission` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/unknown-route` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/wrongcase-drawio` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/trailing-drawio` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/leading-drawio` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/empty-route` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/path-route` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/array-route` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/version-empty` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/version-whitespace` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/version-number` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/api-zero` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/api-unsupported` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/api-fraction` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/api-string` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/id-invalid` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/id-double-dash` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/name-empty` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/extensions-empty` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/extension-empty` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/extension-path` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/extension-null` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/extension-number` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/extensions-object` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/extensions-string` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/keyword-null` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/keyword-number` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/keyword-empty` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/keywords-string` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/comment-number` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/block-unpaired` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/outline-empty` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/outline-rule` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/command` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/script` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/path` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/url` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/dll` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/executable` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/future` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/wrongcase-route` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/wrongcase-extension` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/null-schema` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/null-id` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/null-name` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/null-version` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/null-apiVersion` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/null-extensions` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/null-nativeRoute` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/null-lineComment` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/null-blockStart` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/null-blockEnd` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/null-keywords` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/missing-"schema"` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/missing-"id"` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/missing-"name"` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/missing-"extensions"` | PASS | PASS |
| 旧 | P | `TestSchema3StrictAdmission/missing-"nativeRoute"` | PASS | PASS |
| 旧 | P | `TestSchema3DrawioRouteInstalledLifecycle` | PASS | PASS |
| 旧 | P | `TestSchema3InstalledLifecycleNormalizedMetadataAndCopies` | PASS | PASS |
| 旧 | M | `TestNativeDrawioRouteCapabilitiesAndTemplate` | PASS | PASS |
| 旧 | A | `TestDrawioRouteNewOpenModesAndExactSaveAs` | PASS | PASS |
| 旧 | A | `TestDrawioRouteReadonlySaveAsCreatesWritableExactCopy` | PASS | PASS |
| 旧 | A | `TestDrawioRouteSecondPageFlushesOneTransactionBeforePrepare` | PASS | PASS |
| 旧 | A | `TestDrawioRouteLifecycleFallbackAndInstallDialog` | PASS | PASS |
| 旧 | A | `TestDrawioRouteRealConflictRetainsDraftAndBlocksDisable` | PASS | PASS |
| 旧 | A | `TestDrawioRouteSameIDRefreshRejectsLateExport` | PASS | PASS |
| 旧 | A | `TestFormatRoutingNativeModesOutlineRoundTripAndSaveAs` | PASS | PASS |
| 旧 | A | `TestFormatRoutingNativeModesOutlineRoundTripAndSaveAs/markdown` | PASS | PASS |
| 旧 | A | `TestFormatRoutingNativeModesOutlineRoundTripAndSaveAs/mindmap` | PASS | PASS |
| 旧 | A | `TestFormatRoutingCreationFallbackRecoveryAndReferences` | FAIL | PASS |
| 旧 | A | `TestFormatRoutingReadonlySceneSaveAsAndDisabledFallback` | PASS | PASS |
| 旧 | A | `TestFormatRoutingNewFlushReceiptAndInstallModalRecheck` | PASS | PASS |
| 旧 | A | `TestFormatRoutingNewFlushReceiptAndInstallModalRecheck/conflict` | PASS | PASS |
| 旧 | A | `TestFormatRoutingNewFlushReceiptAndInstallModalRecheck/recovery` | PASS | PASS |
| 旧 | A | `TestFormatRoutingNewFlushReceiptAndInstallModalRecheck/replacement` | PASS | PASS |
| 旧 | A | `TestFormatRoutingNewFlushReceiptAndInstallModalRecheck/route-change` | PASS | PASS |
| 旧 | A | `TestFormatRoutingNewFlushReceiptAndInstallModalRecheck/success-edit` | PASS | PASS |
| 旧 | A | `TestFormatRoutingNewFlushReceiptAndInstallModalRecheck/post-modal-new-draft` | PASS | PASS |
| 旧 | A | `TestFormatRoutingRealPendingDraftBlocksNewDisableAndInstall` | PASS | PASS |
| 旧 | A | `TestFormatRoutingSaveAsPostDialogNativeDraftAndOwner` | FAIL | PASS |
| 旧 | A | `TestFormatRoutingSaveAsPostDialogNativeDraftAndOwner/native-note` | PASS | PASS |
| 旧 | A | `TestFormatRoutingSaveAsPostDialogNativeDraftAndOwner/native-tag-refusal` | FAIL | PASS |
| 旧 | A | `TestFormatRoutingSaveAsPostDialogNativeDraftAndOwner/replacement` | FAIL | PASS |
| 旧 | A | `TestFormatRoutingSaveAsPostDialogNativeDraftAndOwner/closed` | FAIL | PASS |
| 旧 | A | `TestFormatRoutingSaveAsPostDialogNativeDraftAndOwner/recovery` | FAIL | PASS |
| 旧 | A | `TestFormatRoutingSaveAsPostDialogNativeDraftAndOwner/reconfigure` | FAIL | PASS |
| 旧 | A | `TestFormatRoutingPostSaveLoadFailureReconcilesButPersistenceFailureRetains` | PASS | PASS |
| 旧 | A | `TestFormatRoutingPostSaveLoadFailureReconcilesButPersistenceFailureRetains/removed` | PASS | PASS |
| 旧 | A | `TestFormatRoutingPostSaveLoadFailureReconcilesButPersistenceFailureRetains/corrupt` | PASS | PASS |
| 旧 | A | `TestFormatRoutingPostSaveLoadFailureReconcilesButPersistenceFailureRetains/settings` | PASS | PASS |
| 旧 | A | `TestFormatRoutingSameIDRefreshRejectsLateSceneAndExport` | PASS | PASS |
| 旧 | A | `TestFormatRoutingSameIDRefreshRejectsLateSceneAndExport/scene` | PASS | PASS |
| 旧 | A | `TestFormatRoutingSameIDRefreshRejectsLateSceneAndExport/export` | PASS | PASS |
| 旧 | A | `TestFormatRoutingPluginWorkflowCaptures` | PASS | PASS |
| 旧 | A | `TestFormatRoutingPluginWorkflowCaptures/light` | PASS | PASS |
| 旧 | A | `TestFormatRoutingPluginWorkflowCaptures/dark` | PASS | PASS |
| 旧 | A | `TestPluginPublicationResultReconfiguresPublishedTabs` | PASS | PASS |
| 旧 | A | `TestPluginPublicationResultReconfiguresPublishedTabs/enabled=false` | PASS | PASS |
| 旧 | A | `TestPluginPublicationResultReconfiguresPublishedTabs/enabled=true` | PASS | PASS |
| 旧 | A | `TestPluginPublicationNormalSetEnabledUsesResultBoundary` | PASS | PASS |
| 旧 | A | `TestPluginPublicationPrecommitRetainsTabAndExactSettings` | PASS | PASS |
| 旧 | A | `TestPluginPublicationCombinedLoadFailureKeepsBothWarnings` | PASS | PASS |
| 旧 | A | `TestDrawioWorkerSecondPageExactPublicationPreservesState` | PASS | PASS |
| 旧 | A | `TestDrawioWorkerFlushesRealSecondPageDraftBeforePrepare` | PASS | PASS |
| 旧 | A | `TestDrawioWorkerRefusesBeforePreparationWithoutRunner` | PASS | PASS |
| 旧 | A | `TestDrawioWorkerRefusesBeforePreparationWithoutRunner/source` | PASS | PASS |
| 旧 | A | `TestDrawioWorkerRefusesBeforePreparationWithoutRunner/nil-view` | PASS | PASS |
| 旧 | A | `TestDrawioWorkerRefusesBeforePreparationWithoutRunner/group` | PASS | PASS |
| 旧 | A | `TestDrawioWorkerRefusesBeforePreparationWithoutRunner/oversize` | PASS | PASS |
| 旧 | A | `TestDrawioWorkerRefusesBeforePreparationWithoutRunner/flush` | PASS | PASS |
| 旧 | A | `TestDrawioWorkerRefusesPreparationReentryWithoutRunner` | PASS | PASS |
| 旧 | A | `TestDrawioWorkerRefusesPreparationReentryWithoutRunner/buffer` | PASS | PASS |
| 旧 | A | `TestDrawioWorkerRefusesPreparationReentryWithoutRunner/version` | PASS | PASS |
| 旧 | A | `TestDrawioWorkerRefusesPreparationReentryWithoutRunner/view` | PASS | PASS |
| 旧 | A | `TestDrawioWorkerRejectsStalePageViewAndSourceBeforePublish` | PASS | PASS |
| 旧 | A | `TestDrawioWorkerRejectsStalePageViewAndSourceBeforePublish/B-A-B` | PASS | PASS |
| 旧 | A | `TestDrawioWorkerRejectsStalePageViewAndSourceBeforePublish/same-index-reparse` | PASS | PASS |
| 旧 | A | `TestDrawioWorkerRejectsStalePageViewAndSourceBeforePublish/release` | PASS | PASS |
| 旧 | A | `TestDrawioWorkerRejectsStalePageViewAndSourceBeforePublish/post-dialog-page` | PASS | PASS |
| 旧 | A | `TestDrawioWorkerRejectsStalePageViewAndSourceBeforePublish/post-dialog-view` | PASS | PASS |
| 旧 | A | `TestDrawioWorkerRejectsStalePageViewAndSourceBeforePublish/post-dialog-version` | PASS | PASS |
| 旧 | A | `TestDrawioWorkerRejectsStalePageViewAndSourceBeforePublish/post-dialog-editor` | PASS | PASS |
| 旧 | A | `TestDrawioWorkerRejectsStalePageViewAndSourceBeforePublish/post-dialog-name` | PASS | PASS |
| 旧 | A | `TestInvalidPluginManifestIsVisible` | PASS | PASS |

`REAL_VIEW_SVG` = PASS：真实 View.Export 的 namespace、第二页 sentinel、独立矩形与第一页缺席断言完成。`FAKE_HOST_PUBLICATION` = PASS：controlledExporter 引擎/页身份、源码快照/长度、精确 fake SVG 与 warning 完成。同一父测试整体 PASS；真实段没有抵充 fake 段。`REAL_WORKER_WINDOWS` = OUT_OF_SCOPE / NOT_RUN。

六根选择共发出 27 个包终态：25 pass，2 skip（命令包无测试文件），0 fail。无匹配身份的包终态不等于其全套测试通过。各包的真实终态亦逐项保存在 results.json。

## 留存与待后审

- [最终 results.json](s369-evidence/attempt02/results.json)、[完整 JSONL](s369-evidence/attempt02/stdout.jsonl)、[stderr](s369-evidence/attempt02/stderr.txt)、[launch](s369-evidence/attempt02/launch.json)、[wait/cleanup](s369-evidence/attempt02/wait-and-cleanup.json)、[槽位回读](s369-evidence/attempt02/slot-reconciliation.json)。
- [首轮 FAIL 逐项记录](s369-evidence/results.json)、[首轮原始 JSONL](s369-evidence/stdout.jsonl)、[首轮槽位回读](s369-evidence/slot-reconciliation.json)，均未改写成 PASS。
- [开工前像](s369-evidence/before.json)、[历史 source map 有限回读](s369-evidence/source-map-readback.json)、[最终副本冻结](s369-evidence/attempt02/copy-freeze.json)、[结束输入回读](s369-evidence/attempt02/after.json)、[修正说明](s369-evidence/attempt02/correction.json)。
- capture 三件为最终 `captures/routing-plugins-light-760x480.png`、`routing-plugins-dark-760x480.png`、`routing-document-taskmd-760x480.png`；这些是 Tester headless 截图，不是物理桌面验收。证据文件字节/摘要汇总见 [evidence-index.json](s369-evidence/evidence-index.json)。
- 后续还需独立运行后审及并发最新 live 后像集成复验；A7 行为接受、Windows worker 生命周期与物理输入资格另域处理。未为这些项补造结果或签署生产件。
