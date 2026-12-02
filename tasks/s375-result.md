**对照已完成：25项合同检查及F1–F7均已逐项对照当前源码并绑定出处、字节数与SHA-256。** R1冻结件无漂移；发现D01当前draw.io SVG/解析两文件相对POC生产者基线的漂移、D02已知POC01 go.mod历史摘要例外，以及D03本轮期间3个未消费源码/测试文件的共享工作区漂移，均只登记未修复。未交付清单列12项：中性artifact、真实SVG发布/receipt十文件路线、28身份和执行准备、PNG后端/保真/平台、PDF、打印、多页和全文布局等仍缺；真实SVG/receipt实施HOLD、PNG继续后置，ErrPNGUnsupported保留。本次产品源码写域和实际写入均为零。仍缺本后继材料独立X复审、Root接受，以及用户指定goals目录的报告具名副本：该目录不在本次可写根内，报告实际先落仓库tasks/s375-result.md，不能声称goals已落盘。

S375 / 星驰，2026-11-29。按用户本次明确任务及R35第一波槽位7执行。只增合同后继材料，不恢复根手册历史开发任务，不重开R1 III–V/F1–F7，不实施PNG/PDF/打印或真实SVG回执，不修改A7候选与validation6。S325是原合同片只读终核，不充作本材料独审。

## 实际交付与落点

新域：`.localtools/bodhi-continuation/a12-contract-successor-s375-20261129/`。全部创建前ABSENT，独占创建；9件材料加本报告共10件。最终因观察到真实D03额外创建DRIFT-ADDENDUM，原scope/verification的8件计划保持原文，增域说明和最终成员在增补及ARTIFACTS中给出。

| 材料 | 用途 |
|---|---|
| CONTRACT-COMPARISON.md | CT01–CT25、F1–F7，以及D01/D02、G01/G02的逐项源码现状对照。只摘锚点，不替代冻结原文。 |
| UNDELIVERED.md | U01–U12，逐项列未交付内容、状态、pin出处、责任角色、重开条件和出口；未具名者待Bodhi安排，不代签。 |
| INPUT-PINS.json / PIN-INDEX.md | 100个真实消费输入的完整路径、原始bytes、SHA-256；机读件另含inode/nlink/mode/mtime。缺席对象不伪填哈希。 |
| SOURCE-OBSERVATION.json | 写入前六根563项＋go.mod/go.sum/vendor/modules.txt三项，总计566；旧十文件前像/ABSENT、28个拟议身份的逐项观察、已有Git状态及关键保护件。不是正式freeze或registry。 |
| VERIFICATION.json | 真实自检、100输入、12关键保护件、十文件、原POC清单与现有PNG解码，以及D03前后pin；保留observed_product_scope_stable=false。 |
| DRIFT-ADDENDUM.md | D03三条共享工作区变化的完整前后pin；对照/清单和材料计数的只增后继。 |
| FILE-SCOPE.md / ARTIFACTS.json | 产品零写域、create-only边界、独审待安排、报告权限限制；最终新文件长度/hash/普通文件及nlink=1回读。ARTIFACTS自不列自身摘要，避免循环。 |

## 发现的漂移和差距

**D01：producer同源性不再可直接继承。** 当前 `native/formats/drawio/svg.go` 为16,106 bytes / `1b9c4c3a6251fd8b506d4d709006805f17f1f7785195d55ab96ac48995ad283c`，POC producer及冻结A7副本为15,572 / `47f3e584eef6e2ad981fae539ee6e2eca3e93ddbd16f22b7dec3d5fa086944cf`。解析配套 `native/formats/drawio/parse.go` 为44,156 / `a4eef6933a05a0c5beaaad8375fe5205381c13068194d46d508e214db1c0d51b`，旧候选为38,435 / `dadda92d1d11ebb6264cf33f9400e5306c957c778f231af84aaf115b6f1669b0`。SVG出现ComplexShapePolygon及fallback/几何分支变化；本件不判A11通过、不改旧POC样本，后继须消费独审/Root选择的实际后像及独立oracle。导图SVG producer仍与原POC相同。

**D02：历史例外延续。** POC01清单67项仅66相符，go.mod旧hash为 `b4c6d0fea5558c72054642475043af6298804de4b05a494414473b6c8cd59a1c`，当前1,555 bytes / `c64e21fa412edb75788c535211a1ea7350d583ca6abca4f7b1f224667060bf86`，与02保留基线相符。这是S325 G1已有问题，未谎称本轮新改动，也未重写旧清单。

**D03：本轮共享树期间变化。** 566项前后观察中563项字节及记录元数据不变，3项改变，完整证据见DRIFT-ADDENDUM及VERIFICATION：

| 路径 | 前bytes / SHA-256 | 后bytes / SHA-256 |
|---|---|---|
| `native/app/find_keyboard_test.go` | 26679 / `5b6685b11117cbb2fbe81926d293379a16d9cc3789f4f31540f84565d1935117` | 26522 / `22c49052b4f606a8b8bf10edd73404cf24479f9ee8e7e3741300cdb731ad82c2` |
| `native/app/search_navigation.go` | 14840 / `50cb2ed8d754d7f647efba65469319fb255504e91d3836a5119b63d898c8fac3` | 14930 / `4f47a59e46471b5eee9c621e64eb62e5c2c07f526885a62f3b92d5154fac9ac1` |
| `native/modules/graphview/scene_preview.go` | 11664 / `d9e2913ff0a0d80b049d273270beae0b2ad1226e640b150bd44e07c4b51485a5` | 11673 / `30eba35af158b92c89c7835856df65e9476f28185e44a4e95699bb225b6ada29` |

这3项不属于本件100个消费输入；100/100输入均稳定，故本轮A12逐项对照以列明pin成立，但不能说整个工作区未变。S375没有向这些路径执行写命令，未猜测具体作者、未回滚他人工作。后续仍在共享写入的树必须按实际消费窗口重钉，不据本件形成整树接受。

**G01/G02：已知实现差距未修复。** WriteNewFile经writeAtomic丢弃atomicOutcome.Committed；目录同步可能在目标已发布后报错；临时Remove错误未观测。App只拿error，尚无published/verified/durable/cleanup真实回执。当前warning页/cell进入文字前缀，范围为整source，文件发布报错在warning披露循环前return；旧SVG解析失败与渲染失败分类也未完成A12中性错误映射。这些早期方案已部分指出，是合同到实现的差距，不冒称本轮新回归。

## 实际完成的核对

- 冻结正文 **26,650 bytes / `e38a46e4130deeb20ce396b0481b939933eafae548718eb72cf08c4f4b78fb5e`**，与R1钉定值一致；III–V/F1–F7未重写。
- 100/100消费输入字节及元数据稳定；12/12关键保护件稳定。未做整个A7或validation6命名空间的全量哈希，不能扩大声称其完整遍历验证；本轮所有写命令均不指向这些域。
- 旧proposed十文件：4个既有文件前像仍相符，6个新文件仍ABSENT。28个TestA12S1为PLAN的顶层提案；六根Go源码未检出对应身份，也未检出ExportDocumentPNG/RasterizePageSVGToPNG/PNGArtifact/WriteArtifactFile。只读观察，不正式注册、不运行。
- POC02清单 **819/819** 相符；02保留基线 **139/139** 相符；原SVG **7/7**、当前参考字体 **3/3** 均匹配。POC01为66/67及D02例外，保留真实结果。
- 完整解码已有参考PNG14＋旧显式ceil候选PNG14，**28/28** 尺寸精确符合公式；14个参考PNG也与原pin一致。这是旧文件完整性/尺寸核对，不是重跑POC；内容结论仍为旧canvas **14/14不合格**，不能抵F1–F7。
- 保留原unsupported与错误优先级：graphview Export先Flush/同步，PNG分支仍nil＋ErrPNGUnsupported；当前固定四engine、protocol1、无新后端依赖，未把raster/png.go的读入预算冒充导出预算。

## 未执行、仍缺及交接

没有运行Go/gofmt、产品test/vet/build、renderer/POC、worker/GUI、系统导出/打印、正式链或平台验收；没有改产品源码、冻结件、A7候选或validation6，没有Git暂存、提交、推送/远端回读、发布签名或CI激活。读原PNG用Pillow完整解码，不调用renderer。只读Git状态用于记录既有WIP，不取得R2-23工具资格或推送证明。

本件能登记 `A12_CONTRACT_FROZEN / S375_COMPARISON_COMPLETE / IMPLEMENTATION_HOLD / PNG_DEFERRED_NOT_DELIVERED / INDEPENDENT_REVIEW_PENDING`。真实SVG/receipt十文件路线仍HOLD；PNG后置并保留unsupported；PDF与打印各自HOLD。A12整项、A7、validation6、A17/L5、原B7、W2/W3、D1及Windows接受均不因本件关闭。

后继由Bodhi绑定独立X审阅者并交Root消费实际后像。S1仍缺DTO/API、ownership/Is-As、预算/释放、真实发布验证/清理seam、正式28身份与足额union、配对wrapper/env及新的分片执行签发；PNG另缺获准后端/字体/依赖、原批F1–F7、真实worker/Windows与实际包体积。不得由执行者自行填PASS或修漂移。

**报告落点限制：** 用户指定goals路径是 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s375-result.md`，当前可写根只有项目根和/tmp，审批策略never。因此本报告实际创建于 `/home/hatch/workspace/projects/LevNote/tasks/s375-result.md`；未对goals路径尝试越权写入，状态为 `NOT_WRITTEN_OUTSIDE_ALLOWED_ROOT`。请具备该目录写权的控制方按最终ARTIFACTS中的本报告pin create-only交接并回读，不能把当前仓库副本当作goals已送达。

## 已落盘关键材料pin

所有下列路径相对新后继域；最终全集（含本报告、增补和核验件）见ARTIFACTS.json。

| 材料 | bytes | SHA-256 |
|---|---:|---|
| `CONTRACT-COMPARISON.md` | 17419 | `f1daa3683227f9c0a1d13a72747a919979766f453e90a2ec327acd69371dbb8c` |
| `UNDELIVERED.md` | 9815 | `adeef11c7e95c2c4e7eec52af9c6a9967e2ca2e907ff2621f58540cc55e3e768` |
| `INPUT-PINS.json` | 43177 | `2babaa690fd7cc79b8ad5f891d9aa83f7453811969511191267f773f50c4a93e` |
| `PIN-INDEX.md` | 17259 | `17fdc0503ca0f6a5e24140c4e20fb5ef0ba70d901db52639a297ad03584e967a` |
| `SOURCE-OBSERVATION.json` | 171086 | `c8c0954dc9140c2d9445b765ba26b852d23c531a88b33fa8bc7ebd841e0e7dee` |
| `VERIFICATION.json` | 111636 | `328f686e816c7a4dcdf618ca9477dcf4935370eb0436e43346846667dfe33bdc` |
| `DRIFT-ADDENDUM.md` | 3324 | `de68934e9b826e0b1f7267c1bb25a509e6efd05c376646155e254ba8a284e06b` |
