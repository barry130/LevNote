X148x  
PREFLIGHT_FAIL  
S463-A9-Base-Freeze-08

reviewer=X148x  
预检运行目录：`preflight-s463n-01`  
目标报告路径：`tasks/x148x-s463n-result.md`

**当前文件系统仅允许读取，报告未写入上述路径。以下为本轮完整裁定。** 本轮未修改 goals、工程、材料或宿主证据，未运行制备器、探针或 Go 命令。

本代技术原件成立，流式压缩也解决了上代未压缩观测落盘的问题；不签通过的原因是：**容量证明未满足本代配额探测要求、两份 managed-job 记录缺失、结束及持久归档的计数与观测链未闭合。** 保留宿主退出 0、`failure=null`、`REVIEW_PENDING` 的原始结果，不改记为产品失败。

下文使用：

- `M`：`.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463n-materials-final-01/`
- `H`：`.localtools/bodhi-continuation/a9-smallchain-20261201-08/host-receipts-s463n-01/`
- `P`：`H/preflight-run/`
- `A`：`/var/lib/levnote/freeze08/s463n-01/`

三个指定钉值均已独立复算，相符：

| 对象 | SHA-256 |
|---|---|
| 材料 manifest：`material-pins.json` | `812c4e941f8ee830c2ae4b322404718877622f3244278e9827c4f9bbfd60e2b8` |
| `host-binding.json` | `7a89f005a8b92076de7540e6986b4476ede9eddc79549692d1e03a9aabf24330` |
| `copy-pins.json` | `b301d7a502b9429b1e5750dea485aca9772c632f0cc4572a3e466c73d0e449c7` |

已读取全部 **120 件材料、49,599,800 B**；114 件 manifest 输入及 delivery 绑定的五件证明文件内容摘要全部相符。23 件 basis 与所列来源逐字节一致。运行归档主 manifest 的119件、最终绑定的主清单和释放收据，以及9件 post-release 原件，摘要均相符。

**一、既有七项技术结论及两项处置：在本代原件中独立成立。**

1. **身份链成立。** 11 个探针的 `identity.raw` 与 JSON 等值，raw 摘要对应 ACK，参数对应 invocation，PID 对应 wait 及实际输出；父 PID 均为 **3436**。UID/GID 四值均为1000，附加组为空，五能力集全零，NNP=1，同 PID exec、无特权 FD 转交。所有 wait 均完成且符合预期，剩余成员及信号为空。边界后代 PID **5168**、父 PID **5165** 的实测身份与继承约束相符。

2. **双侧守卫成立。** 本代实际为 **44 次**完整守卫：阶段进出2次、11个探针进出22次、持续守卫20次，属于要求核查的45次量级。44个检查点分别完整覆盖原件／副本各17,401件、原件／副本目录各1,838个、provenance 13件、辅助副本115件，以及材料输入114件和manifest一件；逐检查点计数、路径集合及收据摘要均相符。退出守卫与 `cleanup.json/guard_before_cleanup` 等值，先于清理。17,414件原输入恰分为17,401件项目输入和13件provenance，原pin未刷新；副本内容对应原冻结摘要、独立inode、nlink=1，模式为17,347件0444和54件0555。**继续裁可13件provenance原地守卫、不复制，以及唯一telemetry/mode不复制、仅守卫副本缺席的处置。** 两份登记与上代逐字节相同。

3. **边界实证成立。** PID5165实际读回17,401件副本，副本和原件各17,401次拒写为EACCES；1,889个冻结目录的无名写打开被拒；115件辅助材料、2件host pin拒写，3件外部工具读回。六个写槽均完成创建、写入、关闭、读回、临时ELF执行、撤权后EACCES、恢复及清理。root清理对象为空，没有以root补清理替代非根全周期成功。

4. **slot协议成立。** 共用槽位为 **device=42、inode=21162**。正常holder PID3566退出0；失败holder PID4224按预期退出17。两组各两名竞争者均被拒，独立FD上的unlock未误释holder；释放后PID4057、4805重新取得同inode。主管持锁期间PID4993被拒；最终只释放主管自己的描述符、不删除锁路径，PID5336取得同inode，独立释放核验成立。

5. **四项工具口径继续裁可。** 沉降pin及verify函数与上代逐字相同，保留mtime/ctime和既有expected；R57仍只将三个精确名称且值为`31`的标记作观测，其余名值严格比较，失败传播；扫描器相关函数与上代逐字相同，本代 **3,141条**扫描记录无扫描失败、无relevant Go；S437宿主适配的既有技术规则未被新增gzip和计数入口削弱。drop-exec、边界探针、slot探针均与上代逐字相同，行为由本代原件支持。

6. **材料一致性及历史账目成立。** 328个制备器AST字面量／容器位置与源代码逐项相符，247个静态检查点记录通过。独立重建得到 **19,416条保护路径**，与登记集合完全相同，六写槽零交集。历史失败和上代预算越界裁定保留，未回写为成功。

7. **授权边界成立。** `formal_authorized=false`，`P/run.json/authorization=null`；外层stdout记录正式尝试0、未运行28、`formal_product_pass=false`。正式test/vet/build登记目录均未创建。正式test保持 **0/28**，vet/build未启动。

**二、容量证明v1：字段、原始流绑定及部分条件成立，整体不满足启动要求。**

`capacity-proof.json` SHA-256为：

`63744b6f7b6a69ef98e035243d86a54f1484eaaac8c352da0d0c44c87260e555`

全部必填顶层字段存在；12条原始命令均位于同一次capture时间窗，24份stdout/stderr原件实际存在，root所有、0600，长度及摘要全部相符。mount/user namespace与本代host-binding一致。capture结束于 **2026-12-01 09:35:26.277332（UTC+8）**，早于成功制备作业PID3181的09:36:02入口。

磁盘可用 **7,997,480,960 B**，数值上大于6.5GiB；归档目录的root:root/0700及目录自身无xattr有原始输出支持。

但四类`NOT_APPLICABLE_PROBED`不能裁可：

- 用户／组探测只得到`quota: not found`，project只得到`xfs_quota: not found`，均退出127。
- `findmnt`实际请求及输出均未包含OPTIONS；没有mountinfo、upperdir实际backing mount及其限制的原件。
- statvfs的inode计数为零，不能补成“所有字节配额均未启用”的证明。reason声称“无quota options”，原输出没有该字段支持。
- 归档的effective可用配额同样继承上述未证结论；完整祖先权限及持久挂载条件也未按本代要求留据。

这直接不满足[本代运行手册第76—83行](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463n-materials-final-01/BODHI-RUNBOOK.md:76)，尤其第78行明确禁止仅因工具缺失就判“不适用”。`validate_capacity_proof()`只检查引用存在及reason非空，不能替代该实质要求。

另有本代失败原件：PID2976于 **09:33:52—09:34:17** 已尝试进入制备，因容量证明不存在而被门禁拒绝；PID3132随后因prepare作业目录缺失被拒绝。二者均在base写入前失败，应完整保留，不能将“容量证明早于成功作业”表述成“早于本代任何制备尝试”。

**三、托管作业链：外层回收证据明显补强，但封存要求的managed-job形式仍缺失。**

成功制备PID **3181**，09:36:02—09:39:30，退出0，stdout103B、stderr0B；预检PID **3436**，09:39:39—10:08:17，退出0，stdout260B、stderr0B。外层记录的流钉均复算相符，源流与交付副本逐字节相等。预检PID亦与本代探针父进程一致。

但`A/prepare/job-record.json`、`A/preflight/job-record.json`均不存在，交付的对应目录也没有这两份记录。现有`prepare-job3/job-record.json`、`preflight-job/job-record.json`为外层简式记录，缺少封存要求的schema/revision、job_id/stage、argv/cwd、完整wait对象，以及observation、capacity、budget绑定等字段。

因此可以保留两作业独立PID、起止及退出0的直接支持，**不能据此关闭本代所要求的完整managed-job及绑定链**。要求见[运行手册第85—99行](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463n-materials-final-01/BODHI-RUNBOOK.md:85)。

**四、预算与R57流：压缩运输和完整性成立；完整历史峰值及归档闭合未证。**

两条观测流均只作内存流式解压复核，没有解压落盘：

| 作业 | gzip字节数 | 解压字节数 | 行数／连续序号 |
|---|---:|---:|---|
| prepare | 1,646,529 | 56,000,572 | 1—94,730 |
| preflight | 31,979,319 | 1,264,823,364 | 1—1,707,329 |

解压SHA-256分别为：

- prepare：`6149c11e491fffec72a97c62d553ccb0dd5cf4d3e4fc1f45b27ea897fc68a5eb`
- preflight：`016407ebc217bd914f6655c819a8e80666b4bc46cd76c453341b31c134b827fa`

压缩pin、源流及解压绑定全部一致；全流无序号缺口、无FAILED观测，名称／hex值和空集记录符合R57。预检解压长度超过1GiB，**本代按实际gzip落盘字节计，不据此判预算越界。**

计数实现采用普通文件`st_size`、路径并集及gzip压缩字节，口径正确。prepare账本91条，账本最大1,645,191B，budget-final记峰值11,203,047B；preflight账本828条，最大及budget-final均为 **57,583,822B**。所有样本未触及960MiB停线或1GiB硬线。

剩余缺口：

- 按配置路径并集复算，审查时实际为 **57,586,016B、178个文件**，比预检最后计数多 **2,194B**：最后ledger行310B、budget-final1176B、最终stdout260B、外层job-record448B。没有覆盖这些结束增量的外层计数记录。
- 配置要求的`s463n-host-archives-01/`不存在。实际交付镜像位于`host-receipts-s463n-01/`，共57,581,418B，处于已配置计数根之外。将该镜像与上述并集合并，审查时共 **115,167,434B**，仍低于两条线；但这是事后存量，不能冒充运行及归档期完整历史峰值。
- 两条完整R57流中，对`controller_archive_root`及`persistent_archive_root`下文件的观测均为 **0条**；未交付关闭后独立观测这些日志／状态／归档的补充原件及最终源／归档pin链。

故本项不裁为“已经越过硬线”，也不能裁为“全阶段峰值及归档全过程均已闭合”。要求见[运行手册第59—63行](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463n-materials-final-01/BODHI-RUNBOOK.md:59)及第96—99行。

**最小修正清单：**

1. 保留本代全部成功及失败原件。容量的实质探测不能事后补成制备前证明；在新修订／新base中，于首次制备尝试前完成同一次capture的配额、overlay backing mount、归档持久性及权限核查。无法判定即环境阻断。
2. 两个独立作业各交付规定的managed-job记录及真实回收封套，绑定完整源／归档流、观测binding、容量证明及最终预算；不得从stdout结束行或事后说明补造wait原件。
3. 将实际持久副本纳入约定路径并集，提供覆盖主管关闭、job-record生成和归档新增量的外层计数，以及关闭后日志／状态／归档的R57观测和源／归档钉存。不得刷新旧基线、截断观测或原位补跑已消费目录。

**签署：X148x，PREFLIGHT_FAIL。** 七项技术结论及两项处置继续保留；本代执行取证缺口未闭合。按R57-Q2无需Root重审xattr口径，但本签署不授权正式运行；正式test仍为0/28，A9未关闭，vet/build继续门控。

报告目标为 **`tasks/x148x-s463n-result.md`**；因当前只读权限，**未落盘**。