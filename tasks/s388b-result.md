**S388b r2 封存未完成，状态为 `FAILED_STOPPED / GIT_HOLD`。** 完成封存 manifest 及其摘要均无（`seal-manifest.json` 未生成）；域外失败保全 manifest `tasks/s388b-failure-seal-manifest.json` 为 216,402 bytes，SHA-256＝`34d6be221a4c8ca7180cc0f19b3b6e66ea19e6d02b64c0219c0afa2855caeec1`，它不是完成封存证明。与 S388 的关系：原代保持失败原状，只读保全、不覆盖、不回填、不改权限、不复用其域；r2 为独立 create-only 尝试，现亦失败保全。仍缺完整新代封存、来源/发行绑定与信任接受、另签隔离取证及结果、C2/C3 无秘密凭据证明、首片实际值/合格索引/配置/属性冻结、离线独审及 Root 按消费者另签；C1/C2/C3 全部 NOT_RUN，继续 `NOT_DETERMINED / GIT_HOLD / QUALIFICATION_OPEN`。

编制：星驰，S388b。UTC：`2026-11-29T06:56:51.862529+00:00`。链 ID：`LEVNOTE-CHECKPOINT-GIT-S385-NC1`。仅消费 R40(a) 同项修正授权，范围不变。本次报告按用户指定写入项目 `tasks/s388b-result.md`，未写其它 goals 路径。

## 1. 依据与新代停点

已读 HANDOFF、S388 失败报告与域外失败 manifest、原始 stderr、R40(a)、S385 §2（及 §3 合同）和旧准备器。7 份输入原字节封入 r2 `inputs/`。旧失败 manifest 为 133,978 bytes / `c9507c3e92868be72ca95d6abd2a8e163faa513ced0fa2c2a1466d69c16bbfdf`；S388 报告 13,645 bytes / `d259ced3c3ea41ec5aa04a2729c8a47d91027e117e3f8e5e5a9931d8b27bfc5f`；S385 为 58,260 bytes / `0c8bcc556ba8b58fb25b28641c708577fe980beb3507eb11b34dc4fb0a0f192a`；R40 为 3,258 bytes / `824ff5e811d15a4f097ad911f155c810bbc4eaace5b607bad1f3cc87b989e5f2`。

新证据代：`/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/git-nc1-seal-20261129-r2`。创建前不存在，使用 mkdir 与 O_EXCL|O_NOFOLLOW；准备器仅实际启动一次，exit 1。失败原因由本次准备器引入：它预期 `mkdir(..., 0755)` 后根 mode 精确为 0755，却忽略继承的 umask＝0007，实际根为 **0750**，在第 325 行断言失败。异常文案 `Premature root freeze` 不准确：根所有者写位仍在，最终根冻结尚未执行。

失效发生于稳定子域已设为 0555、根记录区尚未写 `static-observation.json` 的阶段；`static-observation.json`、`seal-manifest.json`、`manifest.sha256` 和域内 `failure.json` 均不存在，域外成功 receipt `tasks/s388b-post-freeze-verification.json` 亦不存在。不能称最终封存或冻结后全量摘要验证已完成。

R40 要求分项失败即停并保全，因此未修 root mode、未重开权限、未覆盖准备器、未重跑、未自动另建 r3。r2 现保留根 0750，8 个子目录 0555，17 个普通文件 0444，5 个链接 lstat 0777。准备器已成功 create-only 写域外 `tasks/s388b-failure.json`；后续仅作只读保全采集与外部报告。

原始运行转录 `tasks/s388b-failure-run.txt`：997 bytes / `f3e58d41a0ed9da22616878d096047d9f383939640567671e8dc588a0dd5d7f5`。域外失败记录 `tasks/s388b-failure.json`：343 bytes / `9de7db9db359329c78993b8c619ece5a321a72ff309960783046962fe488abc2`。准备器 `seal-preparer.py` 为 37,991 bytes / `9901be396145165870cd782ed5a2f3942ee6c8af4097dd5c13f299fb8a7c84d3`，与实际调用的 `/tmp/levnote-s388b-seal-r2.py` 相同。

准备器启动前，一次草稿生成因引号嵌套未通过语法解析，未创建 r2；修正草稿后 AST 解析通过才启动。失败后的一个只读诊断草稿亦有括号语法错误，未执行文件操作。两者均未被当作封存验证通过。实际 r2 失败与上述工具诊断分开记录。

## 2. 已落盘的冻结时序合同与未达步骤

原 S388 缺陷是在最终记录落盘前冻结整个目录。r2 新增 `contract/seal-lifecycle.json` 明确分域顺序：

1. 根记录区可写，先写全部输入、源文、README、合同及五个别名；普通文件逐个关闭/fsync 为 0444。
2. E、contract、inputs、空目录等稳定子域先冻结为 0555，根记录区保持可写。
3. 写完 `static-observation.json`、`seal-manifest.json`、`manifest.sha256`，全部关闭/fsync 后，才对根做最终 0555 冻结。
4. 最终冻结后仅回读全部文件，检查可读性/摘要/静态解析/别名与目标/精确成员/空目录/权限；结果写域外 receipt 和报告，不回填冻结域。
5. 任一失败停依赖项，域外保存失败；不修权、不覆盖、不重试、不扩白。

本次实际到第 2 步后、进入第 3 步前失败。**合同已修正旧冻结顺序，实物完成仍未成立。** 17 个已有普通文件仅按当前失败现场读回/摘要、8 份合同可解析、E 为 5/5；根未最终冻结，不能把这些检查冒称冻结后完整验证。未来需要另获新证据代授权，在创建前正确处理或验证 umask 对目录 mode 的影响；不得修补现有失败 r2 冒称本次完成。

## 3. 五别名与逐环实物登记

E＝`/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/git-nc1-seal-20261129-r2/exec`，精确包含与 S388 同名同目标的五项；没有自动增加命令或替代入口。

|别名|link 文本/直接目标|link 文本 SHA-256|目标 bytes|目标 SHA-256|
|---|---|---|---:|---|
| `git` | `/usr/lib/git-core/git.real` | `096619c18ad0b5d344a9e0cacd96ba4c99ac8aa0e0a20d792e4eae3f86b84b86` | 4066232 | `eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201` |
| `git-remote-https` | `/usr/lib/git-core/git-remote-http` | `c17497ed6d4ed05c89d2e6865e105828ab46cbf3f5ef681e374be42a26175bbb` | 773280 | `71cdcfbb6f04a67b021304ce5cf234dcea7abbce09daf9972fd8d6c58f51f642` |
| `git-pack-objects` | `/usr/lib/git-core/git.real` | `096619c18ad0b5d344a9e0cacd96ba4c99ac8aa0e0a20d792e4eae3f86b84b86` | 4066232 | `eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201` |
| `git-index-pack` | `/usr/lib/git-core/git.real` | `096619c18ad0b5d344a9e0cacd96ba4c99ac8aa0e0a20d792e4eae3f86b84b86` | 4066232 | `eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201` |
| `git-send-pack` | `/usr/lib/git-core/git.real` | `096619c18ad0b5d344a9e0cacd96ba4c99ac8aa0e0a20d792e4eae3f86b84b86` | 4066232 | `eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201` |

|请求路径|规范目标|bytes|SHA-256|
|---|---|---:|---|
| `/usr/lib/git-core/git.real` | `/usr/lib/git-core/git.real` | 4066232 | `eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201` |
| `/usr/lib/git-core/git-remote-http` | `/usr/lib/git-core/git-remote-http` | 773280 | `71cdcfbb6f04a67b021304ce5cf234dcea7abbce09daf9972fd8d6c58f51f642` |
| `/usr/bin/dash` | `/usr/bin/dash` | 129784 | `86d31f6fb799e91fa21bad341484564510ca287703a16e9e46c53338776f4f42` |
| `/usr/bin/env` | `/usr/bin/env` | 48072 | `886e5fa8be716b03eeda48856e0f04493f2969fc148fb7812594ffac647fa050` |
| `/lib64/ld-linux-x86-64.so.2` | `/usr/lib/x86_64-linux-gnu/ld-linux-x86-64.so.2` | 236616 | `5fc0940888e9d2e1a00e66d6b1a559c36364ee867683652e1074fa576952cc3f` |

manifest 逐项记录 link 文本/摘要、规范目标/字节摘要、权限/所有者/ACL/capability、device/inode/nlink、路径分量与静态 ELF PT_INTERP；另单列 `/bin/sh → dash → /usr/bin/dash`。五个目标均为 0755、uid:gid＝0:0；链接 mode 0777 是 lstat 元数据，不等于目标可写。宿主目标只在原位引用，未 chmod、改写或替换。时点摘要/权限不是抵御 root、可写祖先或未来宿主变更的不可变保证。

CA `/etc/ssl/certs/ca-certificates.crt` 为 181,489 bytes / `da5a7e5f0b4d971a62c8d43a2b8e563134e5d2738da4a599e4b30dbe360c14c4`，与 S388 失败 manifest 一致；它与 S385 较早的 `b9ecd62441cfa667cbb51fef73c3be135f4b27bd3ced491a2cfe4ac6c22fc12e` 不同，明确披露。r2 未改 CA，也不接受其根信任/来源。实际 DSO/NSS/locale/CA 读取闭包未证明。

## 4. 已建合同保持与摘要

旧七份合同只将旧证据代绝对路径改为 r2 路径，反向规范化后 7/7 与旧原字节一致；新增第八份只描述冻结时序。域外失败 manifest 的合同集合摘要为 `7e8e5f9c75f85c95f50d474dc24909265082b291ca1f8d038023777e19c1a40b`；算法为按 relative_path 排序的 contract_set 数组经 UTF-8 `json.dumps(..., ensure_ascii=False, indent=2, sort_keys=True)` 加 LF 后取 SHA-256，包含表内比较/角色字段，不与原七合同集合摘要混用。

|合同文件|bytes|SHA-256|
|---|---:|---|
| `contract/alias-policy.json` | 1291 | `3ace01f4ca3fd3782965f6fd7bfe55ad2afe568cdd35f2e73e3afcc92daa9ff9` |
| `contract/configuration.json` | 3911 | `a0cfcaa369509175e629469b728121530fdcae1f0817e3c2ba3aece3d3272082` |
| `contract/consumers.json` | 10564 | `f9b22de9a4ae156e952a166046108b66f861a99119772287a9d75879c4b0ae2b` |
| `contract/credential-helper.json` | 1509 | `1c4b71ebb6f9b3dcd7058d326321887f0def7415767f21e6aa1d004b01f155e6` |
| `contract/environment.json` | 3306 | `f04badafd66c51f907cd51eca65599cd86043a14334ecccaaec480e4cc4ac3ae` |
| `contract/launcher.json` | 1659 | `9f5f35fae377d2a77b1693c807a563c2f37fbdab331b8a9f101e1238a724d621` |
| `contract/workdir-and-piece-gates.json` | 2385 | `3f3a9cc63feb7a34d97675a4a6eeb364e6d09711c36f6ea408fc89bc32493e0c` |
| `contract/seal-lifecycle.json` | 2601 | `715afc01c6227facfd9e4a89e675189e486a644805d839cc6811dcee8213abc3` |

保留 `/usr/bin/env -i`、完整非秘密 env 白名单、显式空 outer env、`GIT_EXEC_PATH=E`、`PATH=E`、空 HOME/XDG、禁系统/global 配置与提示、LC_ALL=C、TZ=UTC；不透传 LD_*、proxy/CA、Git 配置注入、SSH/askpass/trace/debug。逐消费者有序 `-c`、cwd、JSON argv 模板保留，缺项即失败、无宿主路径回退、无自动扩白。launcher 是未运行的合同，调用者身份/源码/权限/运行模型仍须另签。

C1 清空 helper；C2/C3 依序 reset helper、useHttpPath=true，只准绝对 `/usr/lib/git-core/git.real credential-store --file=<SIGNED_CREDENTIAL_FILE_ABSOLUTE_PATH>`；无默认路径，未 stat/读/哈希/复制/创建真实凭据文件。get/store/erase、准确 shell argv 及凭据/锁写副作用（含 C3）仍须隔离证据及保管方/Root 接受。

cwd 均为 `/home/hatch/workspace/projects/LevNote`。C1 仅另签索引的 commit；C2 显式 HTTPS URL、完整 C1 OID 到 main 正常快进 push；C3 同 URL/ref 完整 OID 比对。身份/日期/编码、正文、OID、凭据路径和调用者/uid/gid/groups/namespaces/rlimits/file-view 等槽未擅自物化，不能执行。真实有效 local 配置/属性/include/URL 特例/转换/alternates/replace 等仍须逐片冻结，普通 `-c` 不能代替。server 域 upload-pack/receive-pack/http-backend 不入 E。

## 5. 原代保全、边界与后续

只读复核 S388：12/12 载荷字节及 metadata、5/5 别名/link/目标与 9/9 目录均与原域外失败 manifest 相同，四项缺失记录仍缺失。r2 初次失败前的 before/after 值只在失败进程内存，尚未序列化；不声称具有本次运行全程的双时点证明。域外保全采集自身前后完整快照相同（排除读取可能更新的 atime），旧代和 r2 均无后续写入或改权限。

没有执行任何 Git 本体（包括 status/config/version/commit/push/ls-remote/fetch），没有针对真实仓库运行 Git、准备/读取真实索引或配置；没有联网、真实 PAT 或凭据文件访问。credential helper、env launcher、dash helper、loader、隔离器、观察器、发行验证器和产品测试均 NOT_RUN。只做创建证据及失败后的存在性/路径解析/metadata/摘要/静态解析检查。

本件未完成 R40(a) 新代封存，也不消费 R40(b)/(c)/(d) 执行权或改判 S390。下一步必须另分配获权新证据代，先处理目录创建受 umask 过滤的事实，再完整写记录、最终冻结和回读；现有 S388 与 r2 失败代均保持原状。来源/发行与精确改版 libzstd 认证、隔离另签及完整原始结果、C2/C3 非秘密保管方证明、首片冻结、离线独审与 Root 按消费者另签继续前置，四缺口均不得登记为已闭合。
