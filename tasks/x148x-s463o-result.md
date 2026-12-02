X148x  
PREFLIGHT_FAIL  
S463-A9-Base-Freeze-08

reviewer=X148x  
预检运行目录名：`preflight-s463o-01`  
目标报告路径：`tasks/x148x-s463o-result.md`

**完整复审已完成。当前文件系统权限仅允许读取，报告未写入目标路径；以下为完整报告正文。** 本轮未修改 goals、材料、工程或归档，未运行制备器、探针或 Go test/vet/build。

本代两份 managed-job 记录的字段与真实回收链已经补齐；关闭计数也能重建。仍不通过的原因是：**容量证明的“不适用”结论不受原始输出支持，且持久归档缺少本代 copy-pins 原文，关闭后的源／归档观测及最终钉链不完整。** 保留两作业退出 0、预检 `failure=null`、`REVIEW_PENDING` 的原始事实，不改记为产品失败。

以下简称：

- `M`：`.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/`
- `A`：`.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-host-archives-01/`
- `P`：`A/mirror/run-preflight-s463o-01/`

| 要求绑定 | SHA-256 | 本轮复核 |
|---|---|---|
| 材料 manifest | `dc86abe587a03fe661691a2c2b4a105d6101d27f92aa0d28b48e4d17e921555c` | 从 `M/material-pins.json` 独立复算相符 |
| host-binding | `0b51ad7ab5824f934497e6c2f16e89c9d8deced8f3723c7516a20fa77fb817e8` | 将 `P/run.json` 内嵌对象按原 `put()` 格式在内存序列化，得到 2,991 B，摘要相符；未冒称读取了独立原文件 |
| copy-pins | `27a8a715768bb6fa31087d498011805f8f218fc854a75ffd24bcd4f52d976b88` | 与 host-binding、44 份守卫收据引用一致；**本代原文缺失，不能独立复算内容摘要及逐项物理 pin** |

119 件 manifest 输入、delivery 引用的五件证明文件、24 件 basis 与所列来源，内容摘要／逐字比较均相符。预检主 manifest 的119件、最终 manifest 对主清单及释放收据的绑定、9件 post-release 原件，内容摘要均相符。未将重启后镜像的现有 inode、时间等元数据冒充原宿主物理 pin。

**技术七项与两项处置的逐项裁定如下。不能将本代概括为“七项全部独立复算通过”。**

1. **身份链成立。** 11组 `identity.raw` 与 JSON 等值，raw 摘要对应 ACK，参数、环境及目录对应 invocation，PID 对应 wait；父 PID 均为9155。UID/GID 四值均1000、附加组为空、五能力集全零、NNP=1，同 PID exec，无特权 FD 转交。所有 wait 完成、退出符合预期，剩余成员、信号及停止原因为空。边界后代 PID10835、父 PID10827 的身份及继承证据相符。

2. **双侧守卫的执行与观测成立，完整物理 pin 的独立复算未闭合。** 共44份守卫记录：阶段进出2份、11组探针进出22份、持续守卫20份。全量观测逐检查点覆盖原件／副本各17,401件、原件／副本目录各1,838个、provenance13件、辅助副本120件，以及材料输入119件和manifest一件；计数、去重路径数量、原项目及目录的严格 xattr 对照均无不符。退出守卫与 `cleanup.json/guard_before_cleanup` 等值，先于清理。但本代9,520,417 B的 `copy-pins.json` 未被关闭程序纳入镜像，原 `/home` 已消失，因此无法像上轮一样独立检查其逐文件独立 inode、nlink、mode、owner及八字段物理 pin。守卫中的 `match=true` 和摘要引用不能替代该原文。

3. **边界实证成立。** PID10827实际读回17,401件副本；副本和原件各17,401次拒写为EACCES，1,889个冻结目录的无名写打开被拒，120件辅助材料和2件host pin拒写，3件外部工具读回。六写槽均完成创建、写入、关闭、读回、临时ELF执行、撤权后EACCES、恢复及清理。root清理对象为空，没有用root补清理替代非根全周期成功。

4. **slot协议成立。** 全部实证使用同一 `device=42、inode=44140`。正常holder PID9283退出0，失败holder PID9961按预期退出17；各两名竞争者均被拒，独立FD上的unlock未误释holder。释放后PID9792、10485重新取得同inode；主管持锁期间PID10659被拒；最终主管只释放自己的描述符、不删除路径，PID11014取得同inode并完成独立释放核验。

5. **四项工具口径继续裁可。** 沉降pin／verify、R57限定规则、扫描器及S437宿主适配的相关实现与前代保持一致。17个Python程序中13个逐字节不变；其余4个按登记的38个字节跨度在内存重放后，与本代程序逐字节相同，站点外零差异。3,207条扫描记录及初终快照均无扫描失败、无relevant Go；保留其中原始读取失败记录，没有将其隐藏或改写为“无读取错误”。

6. **材料一致性及历史账目成立。** 独立核对329个制备器AST字面量／容器位置及44条语义规则，零不符；独立重建19,421条保护路径，与登记集合完全相同，六写槽零交集。消费清单共11项，原十项前缀逐项不变，末项保留S463n的PREFLIGHT_FAIL及其限定，没有回写历史失败。

7. **授权边界成立。** 参数及内嵌host-binding均为 `formal_authorized=false`，`P/run.json/authorization=null`。原始stdout记录正式尝试0、未运行28、`formal_product_pass=false`；运行镜像中没有正式commands目录。正式test仍为 **0/28**，vet/build未启动。

13件provenance原地守卫、不复制，以及唯一telemetry/mode排除的**处置口径继续裁可**。两份登记与前代逐字节相同，相关观测、守卫及边界结果支持既有规则；这不消除本代copy-pins原文缺失，也不等于签发本代整体通过。

**容量缺口(a)：时间顺序已闭合，实质证明未闭合。**

容量证明SHA-256为：

`4b2f92a56bd8e9d8fb211b8315d6bb631f1174784d5fcd601ffe9c1cf65f5a83`

15条原始命令的30份stdout/stderr均存在，长度和摘要全部相符。capture为 **2026-12-01 02:36:05.125427—02:36:05.335878 UTC**，早于本代首次制备PID8906于 **02:36:17.028344 UTC** 启动；本轮没有沿用上代存在早先失败尝试的描述。

已补齐findmnt的SOURCE/FSTYPE/OPTIONS、mountinfo和namei原件。磁盘可用7,513,980,928 B，数值超过6.5 GiB；但以下原始事实阻止签通过：

- `upperdir-backing`退出1，stderr明确为 `/run/hatch/overlay/upper` 不存在；没有取得upperdir实际backing mount、statvfs及限制。
- quota用户／组、repquota、xfs_quota四条探测均退出127，原文为工具不存在。
- 四类reason却统一声称backing mount没有相关配额选项，并据此令effective availability等于raw free。这一结论不由上述失败输出支持；inode计数为零也未提供手册要求的限制／用量／剩余额证据。
- getfacl不存在，fallback仅记录归档目录自身的mode、owner和空xattr。namei补出了祖先传统权限，但未取得所有祖先的ACL或等效无ACL证据。
- `persistent=true`为capture程序直接填写；现有overlay挂载输出及不可见的backing信息不足以核足手册要求的归档持久存储条件。

这正落入手册第78行“工具缺失／upperdir不可见而无法判断不得判不适用”的拒绝条件。本代记录中的 `CAPACITY_PROOF=PASS` 应作为原始记录保留，**不被本次复审裁可**。

**managed-job缺口(b)：所问字段及真实回收要求已闭合。**

| 作业 | PID | UTC起止 | wait |
|---|---:|---|---|
| prepare | 8906 | 02:36:17.028344—02:39:52.358276 | completed，return_code=0，signal=null |
| preflight | 9155 | 02:39:56.729046—03:09:21.197379 | completed，return_code=0，signal=null |

两份记录分别位于规定的prepare/preflight目录镜像中，schema必填字段及嵌套字段齐全。stdout/stderr源流和归档流、observation-binding、capacity-proof及budget-final的长度／摘要全部相符。

`job_run_v2.py`每次仅启动一个Popen，真实调用`p.wait()`后生成独立记录；预检PID又与全部探针父PID交叉相符。两作业独立、先后不重叠。这里接受真实退出0及回收记录，不把它扩张为容量证明成立、PREFLIGHT_PASS或正式授权。

**归档与关闭缺口(c)：路径、运输及计数明显补强，最终观测和钉链仍未闭合。**

两条观测流均已全量流式解压复算，没有解压落盘：

| 作业 | gzip落盘B | 完整解压B | 连续行号 |
|---|---:|---:|---|
| prepare | 1,647,043 | 56,082,586 | 1—94,745 |
| preflight | 32,032,532 | 1,265,222,769 | 1—1,707,840 |

压缩pin及源／解压bytes、SHA-256、行数全部相符；无序号缺口、失败观测、非法标记值或枚举／空集不符。解压长度不作为落盘预算判据。

持久归档现位于约定路径。外层计数可按镜像和收据重建：

| 组成 | 文件数 | 字节数 |
|---|---:|---:|
| 持久归档，排除尚未写入的closing-record | 181 | 48,649,703 |
| `/var/lib`源集合，由mirror对应部分重建 | 45 | 34,004,814 |
| 原运行目录，由运行镜像重建 | 131 | 14,578,813 |
| copy-pins／host-binding引用长度 | 2 | 9,523,408 |
| **合计** | **359** | **106,756,738** |

与closing-record完全相符。随后写入的closing-record自身为1,109 B；补入后为 **106,757,847 B／360文件**，不能说359文件已经包含它。

prepare的93条ledger样本及budget-final，preflight的851条ledger样本及budget-final均未停线；两作业记录峰值分别为11,228,116 B和58,103,005 B。关闭重建值及补入关闭记录后的值也均低于 **960 MiB＝1,006,632,960 B** 和 **1 GiB＝1,073,741,824 B**。**本轮不裁为已发生预算越界。**

剩余缺口是：

- 关闭流的176条观测恰好覆盖mirror内176个文件，序号、名称／hex及空集检查通过，摘要与closing-record相符；但`closing_v2.py`只枚举mirror。两条主观测流中，controller/persistent归档路径观测也均为0。因此未提供关闭后源侧45件及mirror外四份作业流归档副本的对应观测。
- 关闭流没有逐件源／归档独立内容pin总表；closing-record只绑定容量证明和关闭观测流，未形成覆盖两份job-record、ledger及最终归档状态的完整源／归档钉链。
- 关闭程序仅复制`/var/lib`和runs，没有复制material_root下的两份宿主生成收据。本代copy-pins原文因而未持久保存；历史replay内同名文件不能替代。
- 所以可以确认已核样本、可重建关闭存量低于两线，**不能据此签认“全阶段历史峰值及完整归档闭合均已独立证明”**。

关闭记录自身SHA-256为：

`f72be42d107121c6bc4ca34b574c2a886ee19c57a989ced382ef9fbfe04728e5`

**最小修正清单：**

1. 保留本代全部成功、失败及关闭原件。在新修订／新base首次制备尝试前，完成一次联合capture，实证upperdir backing、适用配额、归档持久性及完整祖先权限／ACL；无法判定就环境阻断，不再用固定reason签PASS。
2. 持久保存本代生成的完整copy-pins及host-binding原文，并闭合关闭后的源／归档逐路径观测和独立内容pin链，覆盖作业记录、完整日志、ledger、运行最终清单及归档副本。不得用摘要引用、旧replay或事后重建的物理元数据代替遗失原文。
3. 关闭计数覆盖最终记录新增量，明确包含归档阶段；保留采样峰值与可证全阶段峰值的区别。已有两份真实managed-job记录保留，无需补造或重签其wait。

**最终结论：PREFLIGHT_FAIL。** 正式test仍 **0/28**，vet/build未动，A9未关闭。R57-Q2允许X148x在证据齐全时独立签通过；本次证据尚未齐全。目标报告路径为 `tasks/x148x-s463o-result.md`，当前只读权限下**未写入**。