# S447 · A9 vet/build 执行绑定设计准备

日期：2026-11-30。设计者：星驰 / S447。状态：**DESIGN_ONLY / NOT_AUTHORIZATION**。

本件只读引用 Freeze-05；仅新建本任务材料。没有实现或执行 launcher、supervisor、守卫、审计器、wrapper 或任何 Go 命令，没有创建 preflight、授权、运行目录或阶段结果。本件不构成 test、vet、build 的放行，不认定当前 test 已 PASS。所有后文的“必须”都是待实现、待独立复审的设计要求。

## 1. 基线与交付边界

基线域 `B = .localtools/bodhi-continuation/a9-smallchain-20261130-05`，基线代 `S445-A9-Base-Freeze-05`。权威命令来自 `B/execution-plan-frozen.json` 的 `vet.commands` / `build.commands`；两份计划须逐字节一致。基线 launcher 为 `B/s445-launch-test.py`，binding 为 `B/runner-binding-contract.json`。只读来源的实际 bytes/SHA/元数据见本目录 `source-reference-pins.json`；这是引用核对，不是全量冻结完整性复审。

现有 test 入口的报告门是 `preflight/x148o-result.md` + `preflight/report-pins.json`，具名授权必须 `stage=test`。该报告及授权都不能移作 vet/build 放行。当前计划明确写出 vet 会分析/编译 A8 测试源码，须 X148/Bodhi 在 vet 边界明确放行分析范围；build 是编译检查，不是发行构建。

后续实现应采用**两个独立且阶段固定的 launcher + 两个阶段 supervisor 入口**。可共享经审查的通用守卫代码，但 vet 入口只能取 `plan.vet`，build 入口只能取 `plan.build`，不能由调用者选择任意 stage/argv。禁止调用 test launcher，禁止执行 S437 原 `main()` 后试图把结果改名。

建议另建 create-only 阶段绑定补充域 `D`，在旧冻结域之外。D 的正式路径、实现任务号、两阶段复审号由后续控制者指定，S447 不抢占编号。D 只读固定 B，独立封存 launcher、supervisor、阶段审计器、绑定描述、包映射和交付清单，并由持续守卫覆盖这些新控制文件。**不能把新控制文件补写入 Freeze-05 已封存 manifest/delivery，也不能原地改它的 launcher、计划或 contract。** 若当地冻结流程要求所有控制进入新代，先整体换代，按第 9 节重新冻结；不能靠“补充域”绕开该流程。

本次附带 `command-package-map.json`：从原计划完整提取 12 条 argv 和 900 秒预算，按冻结 inventory 分成六组，合计 28 个目标包。该文件标为设计材料，不是可执行计划，不是新授权，不是运行覆盖证据。

## 2. 两阶段的精确命令与目录

所有命令均为独立 argv 数组，不经 shell 拼接，不增删参数。外层 cwd 为 `/home/hatch/workspace/projects/LevNote`；wrapper 固定切到其 `native`。每阶段六条顺序串行，遇错停止，不并行、不自动续跑。

| 序号 | vet argv 的可读表示 | build argv 的可读表示 | inventory 目标包数 |
|---|---|---|---:|
| 01 | `bash .localtools/native-go.sh vet -p=1 ./app/` | `bash .localtools/native-go.sh build -p=1 ./app/` | 1 |
| 02 | `bash .localtools/native-go.sh vet -p=1 ./cmd/...` | `bash .localtools/native-go.sh build -p=1 ./cmd/...` | 5 |
| 03 | `bash .localtools/native-go.sh vet -p=1 ./core/...` | `bash .localtools/native-go.sh build -p=1 ./core/...` | 10 |
| 04 | `bash .localtools/native-go.sh vet -p=1 ./formats/...` | `bash .localtools/native-go.sh build -p=1 ./formats/...` | 6 |
| 05 | `bash .localtools/native-go.sh vet -p=1 ./modules/...` | `bash .localtools/native-go.sh build -p=1 ./modules/...` | 5 |
| 06 | `bash .localtools/native-go.sh vet -p=1 ./ui/...` | `bash .localtools/native-go.sh build -p=1 ./ui/...` | 1 |

ID 分别严格为 `vet-01..vet-06`、`build-01..build-06`。`./app/` 只选 app 本包，其余 `...` 包括相应根本包和子包。不能换成 `./...`、28 条逐包命令、`-json/-v/-x/-n/-a/-o/-fix/-toolexec` 或额外 list/env/version 探针。不能经 GOFLAGS 注入这些开关。若要求更强的运行时逐包观察或可交付二进制，须另拟命令、重新复审相应执行计划，不能在本绑定内悄悄添加。

Freeze-05 已预留的精确运行目录是：

- `B/runs/vet-s445-01`。
- `B/runs/build-s445-01`。

本设计的 S447 是设计任务号，**不据此改名为 vet-s447/build-s447**。运行名必须取当前代权威描述与计划中的 execution_roots。后续换代后用新代派生的新名，旧目录永不复用。当前不创建上述目录。

与 test launcher 的差异：test 的 `any(run_parent.iterdir())` 会拒绝任何已存在运行。vet/build 必须允许且仅允许钉存并复审 PASS 的前序阶段目录存在；逐一枚举当前代目录并比对前序结果清单。自身运行路径必须尚不存在；任何自身已消费目录、其他未登记目录、前序 FAIL/STOP/不完整清理均拒绝。成功前序阶段不是同阶段重试；任一阶段失败后不得在同代重试、换候选名或推进后续阶段。

## 3. 两道启动门及前序结果门

校验顺序：确认基础冻结及补充控制 pins → 独立阶段复审报告门 → 前序结果门 → 具名执行授权门 → 精确新目录与前序目录集合 → 才可进入 supervisor/槽。门失败时不触碰槽、不执行 Go、不伪造运行产物。

### 3.1 阶段报告归档与钉存

D 为 vet/build 分别保存 `preflight/<stage>/<review_id.lower()>-result.md` 和 `preflight/<stage>/report-pins.json`。它们是未来真实报告；本次不创建模板 PASS 文件。

report-pins 必须包含：`schema`、`base_generation`、`binding_id`、`stage`、`review_kind=stage-binding`、具名 reviewer、该阶段 review_id、`result=PREFLIGHT_PASS`；报告相对路径/bytes/SHA；基础 manifest/两份同像 plan/delivery pins；D 的 binding descriptor、launcher、supervisor、auditor、package map 及补充 delivery 的 pins。报告正文须明确本代、本绑定、本阶段的复审结论与范围，不能仅搜索到历史引文中的 PASS 字样就通过。

运行请求由控制者提供 report-pins 的独立 SHA。launcher 稳定读取常规非符号链接文件，读前后比对身份/大小/时间字段并复算 SHA。拒绝路径越界、绝对归档路径、`..`、链接祖先、report basename 不符、wrong stage/review/generation、任何 pin 漂移。校验器同时检查结构化回执与对应真实报告，不能让回执覆盖报告中的 FAIL。SHA 固定内容，不代替授权来源；可信摘要和报告来源须由控制者交付，执行者不能自制 PASS 回执自证。

### 3.2 前序结果门

vet 至少要求同一有效冻结输入下的 **test 经独立结果复审 PASS**，不是 test 进程 exit=0 或 `PASS_MECHANICAL_REVIEW_PENDING`。需钉存 test 的 exact run_dir、run-final、审计/身份结果、artifact-manifest-final、清理与槽释放证据、具名结果复审报告和结果 pins。A9 33 PASS、1999 顶层与 3541 子例/精确祖先 Skip 豁免、A8 九项执行前排除及原 Skip 契约，由 test 结果复审负责，vet 不补造测试身份。

build 要求上述 test PASS **以及 vet 经独立结果复审 PASS**。每个结果回执都绑定基础输入内容指纹和所属冻结代。新代不能只凭“源码未改”继承旧 PASS；必须有具名 reviewer/controller 的显式可继承性复审，覆盖产品、vendor、工具链、fixture、平台、环境、命令及控制语义，或在新代重跑前序阶段。没有这份桥接即前序门未满足。

### 3.3 具名执行授权

另行 SHA 钉存的真实授权必须精确包含：`base_generation`、`binding_id`、`stage=vet|build`、`authorized=true`、controller 与 executor 的具名身份、exact root-relative `run_dir`、该阶段 report-pins SHA、基础 manifest/plan/delivery SHA、补充 binding/delivery SHA、前序结果 pins SHA。vet 还必须明确 `a8_test_source_analysis=authorized`，覆盖六根中的 A8 测试源码分析/编译，不能把 test 的九项运行排除误当 vet 源码排除。

授权不能跨阶段、跨代、跨运行目录、跨实现字节使用；build 必须另发授权。执行者核对实际 uid/gid/groups、环境、平台及工具 pins，并在启动前固定 invocation/environment receipt。本设计不指定谁现在获得执行席位，也没有授权任何 executor。

## 4. 守卫复用及 supervisor 改造边界

S437 原件 SHA `a0eca5375a578cb2d7c677544ea06566d212a6b32c51a8e5f3b9e1d2e988f541`。它的 main/summary/manifest/test 流程写死 28 条 test、5540 身份、test.jsonl、原复审任务路径和 21600 秒阶段预算。**只换 DOMAIN/PLAN/RUN 等全局变量不足以得到 vet/build runner**。

后续可按函数逐项对照复用下列机制；须发布来源 pin、复用函数列表、字节/AST 差异清单及独立复审。不可把“共享”说成未经核验的原样复用。

| 组件 | 复用方式与必须保持的语义 |
|---|---|
| `stable_pin` / 基础 pin 核验 | 基础 inputs/contract/delivery/external tools 不改；额外固定 D 的控制文件与真实前序结果/报告/授权，校验八字段与 SHA。不能只检查补充域而漏掉基础冻结。 |
| revision-01 `verify-inputs.py` | 可按原字节调用其原域路径；该脚本由 `__file__` 推导 BASE，随意搬走会查错域。外层守卫另查 D/授权/前序证据，不能声称旧 verifier 已覆盖这些新增文件。 |
| `/tmp/levnote-native-go.slot.lock` | supervisor 自己持有非阻塞独占 fd；fd/path dev+inode 一致；同命名空间独立 contender 得 EAGAIN/EWOULDBLOCK。锁覆盖命令、monitor join、最终全守卫、fsync 与原始输出封存。不能用 /proc/locks 的 PID 字段替代证明。 |
| 进程身份、组所有权、注册锁 | 复用 NSpid/NSpgid、starttime、namespace 映射与 ancestry；启动和注册/扫描共用锁，关闭 fork/exec 未登记窗口。仅操作已证明属于本次执行的组，映射失败只操作直接子进程句柄并 STOP。 |
| 双监视器与清理 | 250ms 为进程扫描目标，记录真实节奏、读失败与可见命名空间边界；全量文件/目录守卫连续运行，记录开始/结束/时长/间隙。外来相关 Go、不明必需身份、漂移、成员变化、监视器异常立即停止。 |
| 环境 | 复用 allowlist：linux/amd64/CGO=0、GOENV/GOWORK=off、GOFLAGS=-mod=vendor、GOPROXY/GOSUMDB=off、GOVCS=*:off、GOTOOLCHAIN=local、GOTELEMETRY=off、GOMAXPROCS=2、C.UTF-8/UTC；完整保留计划 unset。HOME 不重用；HOME/USER/PATH/XDG/缓存/tmp 与实际身份均钉存。 |
| 封存 | 原始 stdout/stderr 逐字节保留，fsync，清单指向实际内容；manifest 不自钉，post-release receipt 由末级清单覆盖，末级摘要外部发布。最终 PASS 不得早于全部必需尾部证据完成。 |

新 main 必须按阶段读取六条命令，校验 exact argv/order/IDs，写阶段化 schema/run_id/reviewer/generation；去掉 test 身份登记、test.jsonl 别名和 JSONL test 审计调用。**保留 test 的全部冻结身份/排除输入作为守卫输入**，不能删它们来规避 vet 对测试源码的分析。

预算取原计划：vet/build 各 7200 秒；每命令 900 秒；单命令 stdout+stderr 合计 268435456 B；run 输出 8589934592 B；终止宽限 10 秒、清理等待 30 秒。阶段单调时钟截止需在命令运行循环及守卫/审计/收尾中检查，不能仅在每条命令前检查。发生失败时只允许有界的证据封存与安全清理，不再启动后续产品命令。超时或资源预算触发不能因随后取得 exit=0 而恢复 PASS。

wrapper 会内部执行 go version 并执行 Node 固定补丁校验，再 cd native/exec Go；这属于每条冻结命令的既有行为，执行阶段须记入工具链/进程证据。S447 仅阅读脚本，没有 source env.sh（会 mkdir 缓存），没有运行 wrapper。

## 5. vet：无测试 JSONL 时的逐包核验与终态

### 5.1 静态范围先封存

以冻结 `package-inventory.json` 和递归目录成员为起点，用 Go 1.27.3 的路径匹配、文件后缀及 build constraints 规则只读核验六组目标包。D 中封存逐包阶段清单：import path、相对目录、所属 command_id、适用普通源码、包内测试源码、外部 `_test` 包、平台排除、输入 pins 和规则版本。未决 tag/目录/包声明、无法判定的 cgo/平台或清单不一致，均阻止阶段预检通过；不在执行期加 go list 补救。

原 inventory 的 28 行是**目标包目录清单**，不是 vet action 日志，也不是外部测试变体清单。默认 vet 包括测试源码；Go 1.27.3 `cmd/go/internal/vet/vet.go` 会经 `TestPackagesFor` 分析 ptest（包含原包源码）及存在的 pxtest，依赖可能只生成 facts。需把普通/包内测试/外部测试源码的覆盖归属分别核验，不能简单宣称每包都产生两个独立 action。Windows-only 文件继续守卫但不是 Linux 的分析输入；A8 的 Linux-active 测试源码在范围内，九个测试不会因此被运行或接受。

### 5.2 两层账本，不能伪造包终态事件

1. **命令实测账本**：六个 ID 各恰有一次 launch、PID 映射、wait/exit、原始流、前后守卫和清理证据；零退出、无超时/诊断/异常才成功。stdout/stderr 都为空可被接受，但空流本身不证明覆盖。为避免把未识别诊断静默忽略，默认任何非空输出都置 `REVIEW_REQUIRED` 并停止后续命令；X148 可在正式绑定复审中事前批准精确非诊断模式，不能运行后临时白名单。非零退出始终 FAIL。
2. **逐包覆盖账本**：逐一关联冻结 package map 的 28 个目标包及适用测试变体，验证唯一归属、完整输入 pins、exact 命令成功证据和终态；状态写 `VET_COVERED_BY_SUCCESSFUL_ROOT_COMMAND`，`evidence_basis=root-command-exit-and-frozen-scope`，`per_package_runtime_event_observed=false`。这表示经工具链语义推导的覆盖，不是“观察到该包 vet 进程运行”。缓存命中不伪装成新分析，不从 /proc 采样缺席推断包遗漏或已完成。

根命令失败/STOP 时，其覆盖包最多是 `UNPROVEN`，不能因前面没输出诊断就部分登记 PASS；后续未启动命令及其包保持 NOT_RUN。重复/缺失 ID、缺包、额外目标包、错误组属、未知诊断、输入漂移、未完成 wait/清理都使审计失败。

这六条无 `-v/-json/-x` 命令**无法提供每包实际 action 的完整独立运行事件流**。本设计选用“冻结范围 + 根命令成功 + 钉存工具链语义”的逐包覆盖核验；该证据强度必须由 X148 在阶段复审中显式接受。若要求观察每包实际分析，当前绑定不得放行，须另审命令/观测方案，不能伪造 test JSONL 或暗加参数。目标包、依赖 facts、测试身份三者分开；不把 std/vendor 依赖数冒充 28 个产品包数。

### 5.3 阶段审计与终态

新增离线 vet 审计器，仅消费实际六条命令证据、阶段包清单、基础/控制 pins、守卫、进程与清理封存。旧 `audit-jsonl.py` 只用于 test 的既有结果验证，不得拿它审 vet 原始流或生成 test pass/skip 事件。

允许的运行终态：`FAIL`（真实非零或已确认诊断）、`STOP/INCOMPLETE`（守卫/预算/身份/封存/覆盖不明）、`PASS_MECHANICAL_REVIEW_PENDING`（六条及逐包覆盖审计全部满足，所有必需收尾完成）。最后一种不是阶段 PASS。只有 X148 独立结果复审钉存后才能得到独立 `VET_RESULT_PASS` 回执，并由控制者另行决定是否授权 build。不得在原冻结 stage-status 中回填结果。

## 6. build：编译覆盖与产物核验

入口、报告门、授权门、守卫、原始证据、逐包覆盖语义与 vet 相同，但固定 stage=build、六条 build argv、7200 秒预算、独立 build 审计器，不接受 vet 授权。build 不分析 `_test.go`，不能据此重算测试 PASS；A9/A8 的身份结果来自前序 test，不由 build 改写。

Go 1.27.3 `cmd/go/internal/work/build.go` 的帮助和 `runBuild` 明确：无 `-o` 时，单个非 main 包或多个包的 build 是编译检查；仅单个 main 目标默认写出可执行文件。当前 01 是 app 非 main；02 的冻结 inventory 是五个 main 包；03/04/05/06 均为非 main 包组。因此本计划**预期无持久可交付二进制/ZIP/安装包**。临时 link/对象及可复用缓存不等于本次可交付产物。

开工前逐包核实 Linux-active 普通源码、package 声明与 main 计数；build 必须按工具链 `omitTestOnly` 规则处理只有测试文件的包，明确 `NOT_APPLICABLE_TEST_ONLY`（有源码依据），不能因它属于 test inventory 就伪造 build 完成。若实际范围从五个 main 变成一个，或其他组出现单 main，必须阻止按本设计启动并重新审查默认输出路径和冻结目录风险，不能运行后删掉文件掩盖漂移。

build 产物核验分三项：

- **实际命令与包覆盖**：6/6 命令成功，28 目标目录逐项交代普通源码适用性；本代无 test-only 豁免才可写 28/28 `BUILD_COVERED_BY_SUCCESSFUL_ROOT_COMMAND`。日志/缓存限制与 vet 相同，默认非空输出需复审；不要求 nonexistent 的每包 `.a` 或 EXE。
- **受保护目录零漂移**：命令前后与运行中全量核验原冻结文件八字段、目录成员/身份；尤其不能在 native 根或六根留下默认可执行文件、库、coverage、生成源码或改动。原计划对显式文件+递归根的覆盖之外，还需补充守卫 native 根直接成员/身份及任何预测默认输出位置，边界在开工前钉存；不能误称旧 verifier 已递归保护整个 native 根。任何意外文件保留为失败证据，不删除、不补入白名单。
- **产物账本**：`artifact-disposition.json` 明确 `kind=compilation-check`、`persistent_deliverables_expected=0`、实际交付产物列表应为空及理由、缓存/tmp 精确路径与前后只读观察、是否缓存命中不可判定。缓存可由既定环境正常更新，不把全缓存目录无变化作为 PASS 条件，也不把旧缓存文件算作新产物；不清缓存、不新增 `-a/-work/-o`。若意外持久产物确实出现，记录路径/bytes/SHA/元数据及失败，不执行它。

build 的机械终态同第 5 节；最终 `BUILD_RESULT_PASS` 仍需独立结果复审。即使通过，也仅说明该 Linux/amd64/CGO=0 输入下的六根编译检查，不证明 Windows 构建、GUI/物理输入、worker 生命周期、截图、签名或可分发包有效。

## 7. 未来运行证据的最小集合

以下是设计要求的文件名，不是本次创建的结果。所有结果 create-only；未启动阶段只保留 NOT_RUN，不能创建 stdout/exit/wait 冒充运行。

| 层级 | 必需证据 |
|---|---|
| 运行前 | 基础与补充 pins、阶段报告/授权/前序结果 pins、invocation、实际环境/uid/gid/groups、工具链、stage-package-scope、精确包映射、锁自证、初始进程扫描与全守卫。 |
| 每命令 | `command.json`、`invocation.json`、`environment.json`、`process-start.json`、`stdout.raw`、`stderr.raw`、`wait.json`、`exit.json`、`command-result.json`、`input-before/after.json`、持续 full-guard/process 扫描证据及实际预算计时。 |
| 离线阶段审计 | 阶段审计器自身 pin/invocation/wait/原始流、`command-status.json`、`package-coverage.json`、`audit/mechanical-check.json`；build 加 `artifact-disposition.json`。这些可采用 JSON/JSONL 存储，但不是 Go test JSONL 身份流。 |
| 收尾 | 所有直接子进程 wait、已跟踪组清空证明、full-guard 与 process monitor 均 join 后的最终全守卫及进程扫描、`cleanup.json`、原始输出 fsync、封存清单、槽释放及独立释放证明、`artifact-manifest-final.json`，最后 create-only `run-final.json` 指向全部必需尾部证据。尾部失败使结果 STOP，不可先写 PASS 后靠正文免责声明修正。 |

后续独立结果报告及结果 pins 作为外层追加证据，引用 sealed run，不改已封存文件。正式实现若调整证据 schema，必须在阶段复审中逐字段说明；不能照抄 S437 带 test/S435b/X148d 的输出标签造成错代错阶段。

## 8. 独立复审与开工前置条件

可直接采用的分阶段勾检清单见 `review-checklists.md`。报告应分别给出“绑定实现预检结论”和“实际运行结果结论”，不能把设计批准视为实现预检通过，也不能把预检通过视为运行授权。vet 与 build 各有独立复审号、报告 pins 和具名执行授权；可以由同一 X148 续审，但不能一份未分阶段的宽泛 PASS 同时放行。

目前仍未完成：正式实现、阶段补充域封存、静态源码适用性清单、阶段审计器、阶段预检、真实前序结果 PASS、执行授权与席位安排。均由后续任务完成，本件不启动它们。

## 9. 冻结换代与单点派生

Freeze-04 的具体教训：launcher 第 50/52 行与 contract/两份计划仍读取 `x148m-result.md`，报告却要求 `x148n-result.md`；正文编号已变仍会被旧文件名拒绝。Freeze-05 用唯一 REVIEW_ID 派生小写 basename 修正。本设计把这一点扩展到两阶段。

后续唯一权威描述 `binding-descriptor.json` 应包含：基础 producer task、freeze date/sequence、base_generation/base_domain、binding_id，以及各阶段的真实 review_id、result_review_id、run_sequence。基础域/代号/预留 run path 由基础代描述派生并与权威计划交叉核验；报告 basename 只由该阶段 `review_id.lower() + '-result.md'` 派生。不得复制三套独立手写路径，S447 也不预填未来 X148 编号。

同一派生值生成 launcher 常量/比较与读取路径、contract、补充 plan/view、report-pins 约束、授权约束、报告说明、审计 schema 和 expected run path。所有组件交叉核对 generation/stage/binding_id/review_id/basename/pins。D 通过一个描述固定基础代，不能由运行时 `--domain`、`--stage` 或环境变量换绑。

迁移顺序：

1. 保留全部旧域、失败报告、已消费目录及结果字节/元数据；新域 create-only，不原地替换全局字符串。
2. 设置一次新代描述及每阶段复审号；重派生所有当前控制路径/编号、命令包映射、基础与补充工具 pins、前序结果可继承性要求。
3. 对新域当前控制文件全文扫描旧大小写编号、域路径、producer/run 名；每个命中具名分类。历史 provenance 可以保留，但参与本代实际读取/比较/授权的旧值零容忍。特别同时检查小写文件名与报告正文编号。
4. 一次定稿核心控制/manifest/两份计划/contract pins；随后两次独立全量回读必须针对同一最终像，记录真实间隔；生成稳定性摘要，再生成 artifact/delivery 与逐条 self-check。若任何已定稿对象改变，废弃本代准备结果，不能在回读后修补 pins。
5. 新代基础冻结预检及 vet/build 各自绑定预检重新进行；新报告归档钉存、显式前序结果桥接或新结果 PASS、另行具名授权全部满足后，才可启动相应阶段。旧授权不得迁移为新授权。

补充域也须遵守固定顺序与无循环钉存：固定实现/描述/包映射 → 同像回读 → 补充 delivery → 后置真实 reviewer 报告及 pins → 后置真实授权 → 实际 run → 独立结果报告。后置证据不能倒写进其已引用的清单；各级末端 SHA 由外部受信交付固定。
