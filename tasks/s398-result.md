**r3 已达可提交 X140 独立静态复审的编制状态：`READY_FOR_X140_STATIC_REVIEW / PREPARER_NOT_RUN`。** 三项根因已有结构性对策：① 稳定子域先冻，根记录区保持显式 0750，全部记录关闭/fsync/回读后才最终冻结根，冻结后只写域外结果；② 准备器启动首步显式设置自身 umask 0027，双重回读，mkdir 继承 mode 只登记，精确 mode 断言放在显式 chmod/fchmod 之后，每个冻结步骤回读 mode、可读性及摘要成功才继续；③ uid/gid 映射、cwd、PATH/env、解释器、父链和目标等环境假设在首个文件系统写操作前测量、登记并对合同核对，任何探测不符只输出原始诊断并停止，不创建域或失败文件。**仍缺 X140 对精确本包的静态复审结论，以及通过后由后续获授权会话执行的新执行代；本轮不执行。** 此状态不是已完成封存或 Git 消费者放行。

编制：星驰，S398。依据：R40(a) 同项修正，范围不变。编制清单 UTC：`2026-11-29T07:13:25.932974+00:00`。用户指定的本次任务输出就是项目 `tasks/s398-result.md`，本报告写于该路径。没有另外写 goals 路径，也不需要以历史输出路径限制中断本轮。

编制包为新建目录 `.localtools/bodhi-continuation/git-nc1-seal-20261129-r3/`，本轮只编制。未覆盖本轮开始前的任何材料，S388 与 S388b 失败域、原报告、原 manifest、原源码、权限与缺失记录保持原样；原两代仍为失败代。没有创建 `r3/exec`、`r3/sealed-generation-01` 或其 E，没有运行准备器（包括 import、runpy、help、preflight、负例），没有执行任何 Git 命令，没有访问真实索引/配置、PAT 或凭据文件，没有联网或消费者试跑。

|交付项|本包内相对路径与状态|
|---|---|
|准备器源码|`seal-preparer.py`，27,783 bytes；SHA256 `b89b5144d709c4d7a6ea143fe2d49c8701c17038e8ecdcbdde5e3ec2b610afa3`；仅静态解析|
|生命周期合同|`contract/seal-lifecycle.json`、`LIFECYCLE.md`，P0–P6 的时序、每步验证、记录区最后冻结与域外保全|
|环境探测清单|`ENVIRONMENT-PROBES.md`、`contract/preparer-environment.json`；声明启动环境与自身0027，不与消费者0077混用|
|当前实测基线|`contract/observed-baseline.json`，独立只读采集的两失败域、宿主链、父链/权限/ACL/所有者/映射基准；不是准备器运行结果|
|根因逐项对照|`FAILURE-CROSSWALK.md`，原失败字段、结构性修正、源码追踪点和仍未实跑边界|
|后续执行说明|`EXECUTION.md`，前置独审、后续授权、票据格式、完整启动参数、一次执行、失败即停、原始输出及现场保全规则|
|X140 交接入口|`X140-REVIEW-REQUEST.md`，预先具名的八组审查点；只是材料交接，尚无 X140 结论，不声称已联络或审过|
|消费者合同|`consumer-contracts/` 七件，只有 S388 域路径重绑为未来 `r3/sealed-generation-01`；反向替换后与原七件字节一致。launcher/env/config/cwd/argv/helper/禁止回退与未绑定槽位不扩大|
|输入与关系|`inputs/` 十二份原字节副本，`contract/compilation-relations.json` 记录原来源及逐项 pin、七件合同等价关系|
|编制者静态核对|`STATIC-VALIDATION.json`，17 项 AST/文本/JSON/pin 检查；不等于运行验证、形式证明或 X140 独审|
|编制完整清单|`MANIFEST.json`，13,818 bytes；SHA256 **`74a3923448711c4c5f59aaa508bd6c4754a23c94d8617cddbfb012930fa98644`**；31 个载荷、3 个子目录，载荷合计746,988 bytes，另加 manifest 本身|

MANIFEST 排除自身、本报告和尚不存在的执行域/执行记录，以本报告与最终答复外锚；没有循环摘要。未来准备器还会生成另一层 runtime manifest/sidecar/receipt，不能与本编制清单混用。未来 runtime 路径固定为本包下 `sealed-generation-01/`，E 为其 `exec/`；外部成功/失败记录固定为项目 `tasks/s398-r3-execution-01-receipt.json` 和 `tasks/s398-r3-execution-01-failure.json`，本轮二者均未创建。编制包中的 `contract/` 只是文档材料，不能当 E 或完成封存证明。

已读取 HANDOFF、R40(a)、S385 §2/§3、两代失败报告、两份域外失败 manifest、两代准备器完整源码及相关失败转录。关键原输入 pin如下；全部十二项在编制 MANIFEST 的 `input_sources` 中给出。

|输入|bytes|SHA256|
|---|---:|---|
|S388 失败报告|13645|`d259ced3c3ea41ec5aa04a2729c8a47d91027e117e3f8e5e5a9931d8b27bfc5f`|
|S388b 失败报告|12113|`ac0705510a3023a5611d6c469cf8abad313d40c2796721e66b4d578edeed8369`|
|S388 域外失败 manifest|133978|`c9507c3e92868be72ca95d6abd2a8e163faa513ced0fa2c2a1466d69c16bbfdf`|
|S388b 域外失败 manifest|216402|`34d6be221a4c8ca7180cc0f19b3b6e66ea19e6d02b64c0219c0afa2855caeec1`|
|S388 源码|38499|`3951fab0b78fc982d87ef6e2adb77716d5affaa0ed7d4f28ea3278004f9afb32`|
|S388b/r2 源码|37991|`9901be396145165870cd782ed5a2f3942ee6c8af4097dd5c13f299fb8a7c84d3`|
|S385|58260|`0c8bcc556ba8b58fb25b28641c708577fe980beb3507eb11b34dc4fb0a0f192a`|
|R40|3258|`824ff5e811d15a4f097ad911f155c810bbc4eaace5b607bad1f3cc87b989e5f2`|

S388 失败根因对应其 failure.primary/secondary/root_cause：根先0555，再写域内最终记录和failure，均EACCES。r3 的控制流将所有稳定材料放入子域，根记录区单独保留到三个最终记录关闭/fsync/回读；`freeze_directory(SEAL)` 是最后一次域内 chmod，之后不再开域内写文件。异常统一在域外保全，不会重走旧域内 failure 分支。

S388b 对应 failure.actual_cause/failed_line：继承0007将mkdir(0755)变成0750，第325行精确0755断言中止，错误标签 `Premature root freeze` 不代表根真已冻结。r3 `environment` 首步设0027，再以第二次umask返回值和proc状态双回读；`new_directory` 只观察继承mode，随后显式chmod0750再回读。每次freeze_directory均先取得子树，再chmod/fsync，再重新真实读取整个子树，仅允许本次目录mode变化；验证通过事件在下一次冻结前输出。最终另核所有目录0555、普通文件0444、精确成员和预期payload原始字节。

环境通则对应 `environment → preflight → populate`：先核映射/数值身份、cwd、PATH/env完整键值、Python/平台、编制包/输入/旧域/宿主/父链及X140/后续授权证据pin，全部完成且stdout发出PREFLIGHT_PASS后，才到首个固定执行域mkdir。源码没有“删除未知env后再试”、换cwd/解释器/目录、回退PATH、自动扩白或自动新代。前置失败绝不写外部failure；首个mkdir成功后的错误才尝试一次外部failure，保全失败另报stderr。说明中保留SIGKILL/掉电需域外只读保全的边界。

本轮独立编制采集实测继承umask为0007，uid/gid三元组均[0,0,0]、附加组[]，uid_map/gid_map各为0→0长度1；当前cwd为项目根。准备器的**0027与-I/-B是合同中的未来要求**，并非本轮已执行结果。准备器PATH固定 `/usr/bin:/bin`，完整非秘密环境仅PATH、LC_ALL=C、TZ=UTC；交互shell的实际长PATH另登记为编制观测，不拿来作准备器运行PATH。消费者launcher的0077保持旧合同，不偷换为0027。

静态核对结果：17项结构检查通过；最终载荷中15份JSON与3份Python源码解析通过（随后编制MANIFEST本身亦JSON回读通过）；十二原来源及副本摘要一致，七份消费者合同仅路径重绑。两份旧失败manifest所列普通载荷分别12/12、17/17摘要匹配；编制采集前后两失败域共57个节点的当前字节、成员、链接/目标、mode/ACL/uid/gid、inode/device、mtime/ctime再次只读核对一致，读取atime明确排除且不恢复。旧manifest的历史挂载/inode观测与本轮当前基线分开，不声称复现了旧失败运行的完整双时点证据。

CA仍保持S388的 `da5a7e5f0b4d971a62c8d43a2b8e563134e5d2738da4a599e4b30dbe360c14c4`，明确披露不同于S385更早的 `b9ecd62441cfa667cbb51fef73c3be135f4b27bd3ced491a2cfe4ac6c22fc12e`；没有改CA、接受根信任或发行来源。0555/0444与摘要是时点证据，不能抵御特权身份、可写祖先或并发替换；只读预检无法证明未来写入/chmod/fsync必定成功。所称fail-before-side-effects排除要求的进程局部umask设定、stdout/stderr与读取可能更新atime；它明确禁止探测失败前的新建、内容写入、chmod、链接与fsync写操作，不伪称绝对没有任何物理状态变化。

下一接手者为X140，范围仅是本精确包的独立静态复审。X140 PASS材料与后续执行授权必须人工核对来源，再以原文pin绑定票据；源码票据不是密码学签名验证器，不能自填PASS绕过独审。通过后由后续会话按EXECUTION.md一次执行并另写执行报告，不能覆盖本编制报告；失败即保留现场、停依赖项，不修权/回填/覆盖/重跑/另开编号。来源绑定、信任接受、隔离另签及动态结果、C2/C3无秘密证明、首片实际值及合格索引/属性/配置冻结、消费者独审和Root按消费者另签仍属各自门槛，本包不为其代签或关闭缺口。最终资格持续 `NOT_DETERMINED / GIT_HOLD / QUALIFICATION_OPEN`；C1/C2/C3继续 `HOLD / NOT_RUN`。
