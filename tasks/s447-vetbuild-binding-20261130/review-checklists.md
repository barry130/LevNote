# S447 · X148 vet/build 独立复审清单草案

**DESIGN_ONLY。空白勾选不是验收结论。本件不授权运行。** 复审者须检查未来实际实现及物理文件，不能仅审核本说明就填写执行绑定 PASS。每阶段单独归档预检、执行授权、结果复审；未满足项必须注明 HOLD/FAIL 及真实证据路径。

## A. 每阶段独立的绑定预检（vet、build 各填一份）

- [ ] 明确基础 generation/domain、binding_id、stage、实现任务号、独立 review_id、真实 reviewer 与 exact run_dir；所有值由唯一描述派生并与本代权威计划一致。S447 设计号未被误用作 Freeze-05 运行号。
- [ ] 新实现/报告没有修改任何旧证据或冻结输入；新控制域 create-only。基础冻结预检真实 PASS，基础与补充 manifest/plan/contract/delivery/self-check 实物 pins 完整一致，两份计划同像，两次回读指向同一定稿版本。
- [ ] launcher 为阶段固定入口，不调用 test launcher/S437 test main，不接受 caller argv/domain/stage 覆盖；新的 supervisor main、summary、manifest、审计调用已从 test 专用逻辑分离。
- [ ] 精确六条 commands 的 argv/order/IDs/900 秒预算逐项对照本代 plan；外层 cwd 为项目根、wrapper 内 cwd 为 native；无额外 Go 探针，无 flags/GOFLAGS/overlay/modfile/tags 注入。
- [ ] package scope 以冻结目录和 Go 1.27.3 文件选择规则只读展开，目标组计数 1/5/10/6/5/1，28 包完整且唯一归属；静态 tag/平台/包声明的未决为零。依赖与目标包分账，平台排除守卫仍覆盖。
- [ ] report basename 由该阶段 review_id 派生；launcher 比较、实际读取、contract、两份计划视图、report-pins、授权字段及说明一致。旧域/旧编号/小写旧文件名扫描零未分类控制命中，历史来源命中独立列明。
- [ ] 真实报告及 report-pins 固定 generation/stage/binding/review_kind/review_id/结果；正文、结构化回执和现文件一致；来源由控制者固定，不能靠 substring 或执行者自制 PASS 自证。
- [ ] 具名授权另行 SHA 钉存，controller/executor 非空且来源可核对；绑定本阶段、本代、本实现、基础与补充 delivery、报告 pins、前序结果 pins、exact run_dir。预检 PASS 本身不构成执行授权。
- [ ] 运行目录常规、无符号链接祖先/越界/`..`；自身尚未创建；现存前序目录集合严格等于经复审 PASS 的 allowlist。任意失败/STOP/不明旧运行均 HOLD，同代不重试。
- [ ] 守卫复用清单、来源 pin、函数字节/AST 差异可审；revision-01 verifier 的 __file__/BASE 不被搬移误绑。补充控制/授权/前序结果有额外全守卫，不能漏出旧 verifier 的范围。
- [ ] allowlist 环境、计划 unset、HOME/USER/PATH/XDG/cache/tmp、uid/gid/groups、平台与工具链实物 pins 固定；wrapper 的内部 version/Node 校验行为已计入，不在准备期运行 wrapper/source env。
- [ ] 单槽 fd 所有权、dev/inode、独立 contender、NSpid/NSpgid/starttime/ancestry 与进程注册锁无退化；只清理自有组，未知映射 fail-closed，不触碰外来进程。
- [ ] 全量守卫的文件八字段/目录成员/目录身份、运行中连续全守卫及进程扫描保留；真实 cadence/read errors 记录，命名空间观察边界说明准确。
- [ ] 阶段 7200 秒在命令运行和收尾中持续检查；每命令 900 秒、256 MiB 流、8 GiB run、10 秒宽限、30 秒 cleanup，与基线一致。错误停止后续产品命令。
- [ ] 新离线阶段审计器具有独立 pins 和明确输入 schema；旧 test JSONL 审计器不会被误用；未生成伪 test.jsonl、测试身份 PASS/SKIP 或 A8 接受记录。
- [ ] 每条实际命令的原始流、映射、wait/exit、输入前后守卫、清理均有唯一证据。任何非空输出的处理在预检时固定；无运行后临时诊断白名单。
- [ ] 所有 monitors/子进程有界 join/wait，最终全守卫和进程扫描发生在 join 后；原始输出 fsync/manifest 封存后释放锁，释放证明与末级清单再被最终回执固定。尾部失败不能仍返回机械 PASS。
- [ ] 机械结论与独立结果 PASS 分开；NOT_RUN 不造 stdout/exit/wait；失败保留原始证据及剩余 NOT_RUN，不自动续跑、不写回原冻结 stage-status。

## B. vet 专属预检及开工门

- [ ] test 实际结果已由独立 reviewer 审为 PASS；exact run 与身份审计、原 Skip 契约、A9 33 PASS、A8 九项排除、完整性和清理/槽释放证据钉存。机械 pending 不能代替。
- [ ] X148/Bodhi 明确放行六根内 **A8 测试源码的分析/编译范围**，授权明确包含此范围；不会运行/接受九个 A8 测试，不尝试对 vet 使用 -run 名单。
- [ ] 逐包 scope 区分普通源码、ptest 合并源码、存在的 pxtest 与依赖 facts；核验相应输入 pins，不把 28 目标目录当成 28 个实测 action。
- [ ] 接受并在报告明示“冻结范围 + 根命令成功 + 工具链语义推导覆盖”的证据强度；28 包覆盖账本写 per_package_runtime_event_observed=false，缓存/未观测 action 不伪装为新分析。若要求实测每包事件，则当前方案 HOLD，另审命令。
- [ ] 六条无诊断/零退出只是机械条件；独立 vet 审计还检查包映射、wait、原始流 pins、守卫与全部收尾。前序包不能因根命令失败而被推为 PASS。
- [ ] vet 绑定预检真实 PASS + 报告归档/pins + 具名 vet 授权 + test 独立 PASS + 当前全守卫/席位前置条件全部齐备，才允许开工。

## C. build 专属预检及开工门

- [ ] test 独立 PASS 与 vet 独立 `VET_RESULT_PASS` 都有真实、钉存、适用本代的报告；不存在机械 pending 继承。换代桥接必须具名复审或重跑。
- [ ] 静态核验 `_test.go` 不进入 build；test-only 包明确依工具链规则标记不适用而非 PASS。本代普通源码包覆盖数有明确依据。
- [ ] 01 为非 main、02 为五个 main、其余组为非 main；核对 Go 1.27.3 默认 build 语义，批准“无持久交付产物的编译检查”口径；组内 main 数变化导致的默认输出风险未被漏掉。
- [ ] 不加 -o/-a/-work，不转 Windows，不运行产物、不做打包；不要求库组必然产生可收集 .a，不把旧 cache/exe 当新产物。
- [ ] 基础全守卫之外，已钉存 native 根直接成员及预测输出路径的补充守卫；意外新增/修改文件导致失败并保留，不靠删除或补白名单修正。
- [ ] artifact-disposition 记录 expected persistent deliverables=0、实际空列表/异常实物 pins、缓存/tmp 路径与观察限制；无逐包 action 观察时保持推导覆盖标识。
- [ ] build 绑定预检真实 PASS + 报告归档/pins + 具名 build 授权 + test/vet 独立 PASS + 当前全守卫/席位前置条件全部齐备，才允许开工。

## D. 每阶段运行后独立结果复审（各填一份）

- [ ] report-pins/auth/前序结果适用本次 exact generation/stage/binding/run；六条命令各恰运行一次，顺序/argv/cwd/env 无漂移，实际终态/原始流/wait/预算可复算。
- [ ] 28 目标包账本唯一、无漏/额外/错组；变体/平台/test-only 不适用有事前冻结来源。区分 root-command-covered 与 observed action，失败组没有无依据的部分 PASS。
- [ ] 原始流 pins 与实物一致，诊断政策未被事后放宽；阶段离线审计成功且其输入/输出/本体均可核对。test 身份记录没有被本阶段修改。
- [ ] 全过程源/工具/控制/前序证据零漂移；进程身份、槽、守卫、持续监视、清理、最终 fsync/seal、槽释放及末级清单全部闭合。异常/缺证据一律 FAIL/STOP/INCOMPLETE，不发 RESULT_PASS。
- [ ] build 专门复核无持久交付文件的口径、native 根/预测输出位置零漂移及缓存观察限制；vet 专门复核分析范围、测试变体和诊断。
- [ ] 结果报告由独立 reviewer 具名，写明基础输入指纹、base_generation、binding_id、stage、exact run_dir、最终清单 SHA、范围与限制。封存为该阶段 RESULT_PASS 或具体失败结论，不改原冻结文件。
- [ ] vet RESULT_PASS 后仍待 build 的独立门及授权；build RESULT_PASS 不升级为 Windows/GUI/截图/可分发包接受。

建议报告结论分别写：`PREFLIGHT_PASS`（review_kind=stage-binding，指定 stage）与 `VET_RESULT_PASS` / `BUILD_RESULT_PASS`。这些是**待后续复审者确认的 schema 名称**，不是本件已产生的结论；正式 schema 若变动须同步所有消费门。
