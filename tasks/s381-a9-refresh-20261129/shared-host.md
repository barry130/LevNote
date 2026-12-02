# S381 · A9-SHARED-HOST 单写者与错窗

状态：窗口方案已整理，**实名/租约/实施根均待 Bodhi 派工**；本包不持产品写权，也未占 Go 槽。事件窗口不是已经预约的墙钟时段。

## 固定合同与责任

两件共享源码仅由同一个 **A9-SHARED-HOST** 写者修改：批①的 `native/ui/editor/contract.go` 与批③的 `native/app/reference.go`。建议该同一写者完成全部四批十文件，禁止在两批间把 Host 转交 A10、A8 或 A15；不得拆成两个并行租约。每次只读一文件、改一文件、回读一文件。

唯一检查字段是 `Host.SourceMutationError func(owner View) error`；仅 UI 线程纯检查，不授写许可、不 Flush/Unmark、不改焦点/草稿。核当前 mount/owner/附件/binding/lease，返回真实 `InputActionError()` 原对象；缺 seam 拒绝新写。clean idle readonly 可通过检查，写者仍须随后拒绝 readonly。无 CheckDocumentAction 别名、无第二 guard、无共享 CommitReceipt；不得借 A8 HostFindFocusGuard 授写。

资产发布、Buffer Patch 已提交事实和 Changed/Report 通知分阶段。首次可重入通知前深拥有 before/after UTF-16 范围、完整定向 SelectionSet/primary/generation、完整 ChangeStamp、Version 和 history/裁剪事实；通知失权不能抹去已提交 Buffer 或误删已引用资产。保留 reference.go 现有 current(binding)、terminalSeal、consumeSourceChange 和 mounted observer 路径。O16/O18/O19/O20/O26 与 O21/O22 必须覆盖真实链，不能只测 assets helper。

## 事件窗口

| 窗口 | 进入条件 | 允许动作 | 停写/交接出口 |
|---|---|---|---|
| W0：当前准备 | R35 排序、X128 已读；S382 尚待闭合 | S381 仅本材料域。Bodhi 核 X128/S382、Tab 接续及 A8 写者状态 | 本包交出，不授写权 |
| W1：开工登记 | S382 阶段/独审/Root 顺序确认满足，Bodhi 派工；重新核 7 前像+3缺席 | 登记唯一实名写者、不同人的独审者、冻结者/执行者、起止事件、绝对实施根和 source→copy 映射 | 缺名、漂移、link/inode不安全均停；源/候选/validation6不同 inode，nlink=1 |
| W2：批①② | Tab/A8 涉及共同输入的写者停写并释放；选定 readonly 后像 | 同一个 Host 写者先 3 件再 2 件；其它片不得改共同输入 | 各批内部检查停点；批①有未接 host seam，不启用生产 provider、不当可交付完成 |
| W3：批③④ | 前批已回读；依赖仍同一选源 | 同一写者接 reference.go 与资产事务，再做 opt-in HTML | 累计 10 件/33 身份停写，封存完整后像，不对四小批分别签接受 |
| W4：片级独审/执行 | 全片写权关闭、实际 union/白名单/capture/工具/环境冻结 | 非写者审完整片；另领唯一 Go 槽，test→review→vet→review→build | 失败保原件，后阶段 NOT_RUN；修正另建证据代/后像重审 |
| W5：释放/接续 | A9 实际验证及 Root 片级后像接受，Bodhi 记录释放 | 关闭 A9-SHARED-HOST 租约；A10 只读消费新 pin；A12 映射再钉 | 无接受/释放回执不启动 A10；Git 另受资格 HOLD |

## 与其它切片的错窗

- **A15 Tab 接续**：S368 的 editor.go、source_language_rename.go 及两新测试由 Tab 写者拥有；A9 不修改它们。A9 的 SourceMutationError 要消费实际 Editor 输入准入，Tab 的 owner/retained/guard 会影响这一合同。Bodhi 先让 Tab 在 R37 选定的 S374 workbench 后像上完成一次停写检查点，再为 A9 重新取 readonly pin；或明确先冻结一份 Tab WIP 作为仅开发依赖，披露其未接受状态。两种选择都须具名记录，不从正在写的树采样。Tab 若在 A9 冻结后续写，A9 当前 freeze 失效，执行前停手重冻。
- **A8-S1**：S374 的六 App 两 GraphView 写域与 A9 无路径交集；contract.go/reference.go/view.go 未改。X127 只是静审 PASS，九身份注册与执行仍 HOLD。A8 源码后像可按 Bodhi 选源只读消费，不能让 A8 借新 Host 接线；A9 不重写 A8 焦点/Scene guard，也不以 A9 PASS 给它签接受。冻结/运行时 A8 停写；不能把 A8 的九身份纳入 A9 合跑。
- **A11/S382**：三形状不读写 Host；排序为了先交几何。A9 不需要倒过来改 A11。先完成当前 X128→S382 的硬顺序，且 Go 只有一槽；本任务不与 S382 争槽。
- **i18n/S383、A13**：共享六根冻结或 app 包输入时也要停写；若它们的输入持续变化，A9 只保本次观察，不签运行 freeze。A13 消费未来 A9 Host 时须获审后像和独立 want。

实际租约记录须含 writer/reviewer/freezer/operator 本人接收、source pins、copy dev/ino/nlink、W1/W4/W5 UTC 和释放收据。本包不代填签名、不假定准备写者自动成为实施者。Bodhi 必须在写权交给 A10 前保留 A9 两文件精确后像和独审/验证/Root 记录。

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
