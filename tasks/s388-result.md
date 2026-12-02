**S388 封存未完成，状态为 `FAILED_STOPPED / GIT_HOLD`。** E＝`/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/git-nc1-seal-20261129/exec` 已创建，精确包含 `git`、`git-remote-https`、`git-pack-objects`、`git-index-pack`、`git-send-pack` 五个别名，七份合同文件已落盘；但准备器过早将控制域设为 0555，导致最终域内 manifest 和失败记录均无法创建，已按 R40 失败即停。域外失败保全 manifest `s388-failure-seal-manifest.json` 为 133,978 bytes，SHA-256＝`c9507c3e92868be72ca95d6abd2a8e163faa513ced0fa2c2a1466d69c16bbfdf`，它不是完成封存的 manifest。合同固定 env -i、非秘密 env 白名单、GIT_EXEC_PATH=E、PATH=E、逐消费者有序 -c、cwd/argv 模板及绝对 git.real credential-store --file=<获签路径>；缺项即失败，无宿主路径回退。仍缺完整封存新代、S390 发行绑定、隔离取证另签及结果、C2/C3 无秘密凭据证明、首片实际值冻结、离线独审与 Root 按消费者另签；C1/C2/C3 全部未运行。

编制：星驰，S388。UTC：`2026-11-29T06:43:59.373001+00:00`。链 ID：`LEVNOTE-CHECKPOINT-GIT-S385-NC1`。本件只消费 R40(a)，未扩展到 R40(b)/(c)/(d)。最终资格维持 `NOT_DETERMINED / GIT_HOLD / QUALIFICATION_OPEN`。

**输出位置限制：**用户要求 goals 任务目录 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s388-result.md`，但当前 developer 文件写域仅项目根和 `/tmp`，approval policy 为 never，且没有另一路 goals 写入工具。故本报告 create-only 写于 `/home/hatch/workspace/projects/LevNote/tasks/s388-result.md`；没有尝试绕过限制、写入 goals，也不声称 goals 已交付。获权收集方须按本轮最终报告摘要原字节收录、回读并给 receipt；投递仍缺。目录 POSIX 权限不扩大工具写域。

## 1. 依据、停点与原件保全

已读 HANDOFF，未恢复产品开发；已读 R40(a)、S385 §2（另以 §3 固定配置/env/argv）、X135 第2项。三份输入原文已复制到新代 `inputs/`，源文件未改写。输入摘要：R40 3258 bytes / `824ff5e811d15a4f097ad911f155c810bbc4eaace5b607bad1f3cc87b989e5f2`；S385 58,260 bytes / `0c8bcc556ba8b58fb25b28641c708577fe980beb3507eb11b34dc4fb0a0f192a`（与 R40/X135 锚一致）；X135 8806 bytes / `10a5be34e72357216f60b7b440893c71a2a8968877bcdf5364281c865e0ee6ea`。

本控制域在执行前不存在，使用 mkdir/O_EXCL create-only；E 位于用户本轮指定控制域，未创建 S385 原拟 `/opt/...` 目录，未借此改成 NC2。五个别名、输入、准备器源码、README 和七份合同落盘后，准备器先 chmod 所有目录为 0555，再尝试创建 `static-observation.json`，得到 EACCES；异常分支在同目录创建 `failure.json` 亦被拒绝，进程退出 1。错误来自本轮准备器的冻结顺序，尚不能称封存完成。

按 R40「任一分项失败，即停该项及依赖它的后续步骤，保全原件和失败记录」，该代现保持原状；未重开权限、重写现有字节、重跑准备器、自动另建证据代或扩白。当前 `static-observation.json`、`seal-manifest.json`、`manifest.sha256`、`failure.json` 均不存在。失败保全只在项目 `tasks/` 新建本报告、原始 stderr 转录 `s388-failure-run.txt` 和域外 `s388-failure-seal-manifest.json`；这不补记为原代完成。原代 README 描述的是预期完成结构，实际状态以本报告和域外失败 manifest 为准。

`s388-failure-run.txt` 为 1713 bytes / `ffdc637bcb66217ffbd32cc8b455fb6263afc1d3542b224657d4a352b8951968`，包含工具调用、exit 1 与两段 stderr traceback。原代 `seal-preparer.py` 已封存，其字节与实际调用的 `/tmp/levnote-s388-seal.py` 一致；失败行和冻结顺序可直接复核。域外 manifest 覆盖当前 12 个普通载荷、五个别名及目标、五个二进制环、shell 路径、CA 数据和权限/所有者/ACL 元数据，不含其自身和本报告，避免循环摘要。

## 2. E 已建实物及逐环登记

|别名|link 文本/直接目标路径|link 文本 SHA-256|目标 bytes|目标 SHA-256|
|---|---|---|---:|---|
| `git` | `/usr/lib/git-core/git.real` | `096619c18ad0b5d344a9e0cacd96ba4c99ac8aa0e0a20d792e4eae3f86b84b86` | 4066232 | `eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201` |
| `git-remote-https` | `/usr/lib/git-core/git-remote-http` | `c17497ed6d4ed05c89d2e6865e105828ab46cbf3f5ef681e374be42a26175bbb` | 773280 | `71cdcfbb6f04a67b021304ce5cf234dcea7abbce09daf9972fd8d6c58f51f642` |
| `git-pack-objects` | `/usr/lib/git-core/git.real` | `096619c18ad0b5d344a9e0cacd96ba4c99ac8aa0e0a20d792e4eae3f86b84b86` | 4066232 | `eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201` |
| `git-index-pack` | `/usr/lib/git-core/git.real` | `096619c18ad0b5d344a9e0cacd96ba4c99ac8aa0e0a20d792e4eae3f86b84b86` | 4066232 | `eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201` |
| `git-send-pack` | `/usr/lib/git-core/git.real` | `096619c18ad0b5d344a9e0cacd96ba4c99ac8aa0e0a20d792e4eae3f86b84b86` | 4066232 | `eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201` |

五个别名的解析结果均等于表中绝对目标路径：remote-https 到 remote-http，其余四个到 git.real。链接文本摘要覆盖原始文本字节，不含末尾换行/NUL。每项的链接 lstat、link bytes/SHA-256、规范目标路径、目标 bytes/SHA-256、权限/所有者、device/inode/nlink 和路径分量均登记在失败保全 manifest 的 `aliases` 中。

|请求路径|规范目标路径|bytes|SHA-256|目标 mode / uid:gid|
|---|---|---:|---|---|
| `/usr/lib/git-core/git.real` | `/usr/lib/git-core/git.real` | 4066232 | `eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201` | 0755 / 0:0 |
| `/usr/lib/git-core/git-remote-http` | `/usr/lib/git-core/git-remote-http` | 773280 | `71cdcfbb6f04a67b021304ce5cf234dcea7abbce09daf9972fd8d6c58f51f642` | 0755 / 0:0 |
| `/usr/bin/dash` | `/usr/bin/dash` | 129784 | `86d31f6fb799e91fa21bad341484564510ca287703a16e9e46c53338776f4f42` | 0755 / 0:0 |
| `/usr/bin/env` | `/usr/bin/env` | 48072 | `886e5fa8be716b03eeda48856e0f04493f2969fc148fb7812594ffac647fa050` | 0755 / 0:0 |
| `/lib64/ld-linux-x86-64.so.2` | `/usr/lib/x86_64-linux-gnu/ld-linux-x86-64.so.2` | 236616 | `5fc0940888e9d2e1a00e66d6b1a559c36364ee867683652e1074fa576952cc3f` | 0755 / 0:0 |

五个链接本体 mode 0777、owner root:root；目标均 0755、root:root（uid/gid 0:0）。E 和控制域及所有新建子目录为 0555，普通载荷为 0444；0777 是 symlink lstat mode，不代表目标可写。`/bin/sh → dash` 最终解析 `/usr/bin/dash`，`/bin`、`/lib64` 等中间链接及五个 ELF 的静态 PT_INTERP 另逐路径登记。所有目标与 S385 对应 bytes/SHA-256 匹配，此处只证明静态一致性。

manifest 记录控制域及目标祖先权限/所有者和 POSIX ACL/capability xattr；absent 与 not_supported 分开记录，未将“不支持读取”冒称“无 ACL”。存在可写祖先和有权修改宿主目标的主体；普通 mode/摘要不是抵御 root 的不可变保证。目标保持宿主原位，未复制替换、chmod 或写入宿主入口。

`/usr/bin/git` 与 `/usr/lib/git-core/git` 仍为原有 hatch-git 链接；本轮没有改写宿主任何 Git 入口。失败 manifest 记录其当前只读实物。初次准备器虽走到前后比较完成后的写入阶段，但 before/after 原始值只留在失败进程内存，不能声称已保留序列化的双时点证明。

## 3. 已落盘的合同与摘要

合同集合 SHA-256：`d9a67ee0ad3532a173de4ff55f17ae578f8b2d71f0128b5f729ce267fae08092`。计算输入为 manifest 中按相对路径排序的 `contract_set` 数组，UTF-8 `json.dumps(..., ensure_ascii=False, indent=2, sort_keys=True)` 加 LF；各文件摘要如下。

|文件|bytes|SHA-256|
|---|---:|---|
| `contract/alias-policy.json` | 1288 | `af6c8c53740d3dfac0e7bec80d88a7de2cc04d2101686f050955463bc5de42e8` |
| `contract/configuration.json` | 3893 | `31369262a314ba3c34429049831c62c8a182fad4962a65afbdbfec841a88a236` |
| `contract/consumers.json` | 10492 | `ee8f915be736f3ba0c8926d313849e553932dc83001ee702f35e27060a93291c` |
| `contract/credential-helper.json` | 1509 | `1c4b71ebb6f9b3dcd7058d326321887f0def7415767f21e6aa1d004b01f155e6` |
| `contract/environment.json` | 3270 | `bb4505b8557d44cba44c22dbd3a54dca21381bc45977f689be14613f6c7277d9` |
| `contract/launcher.json` | 1653 | `81df95b6f700a236029612ba1ccfcda585a0fe451a8d60eda021e8bcccd10da4` |
| `contract/workdir-and-piece-gates.json` | 2385 | `3f3a9cc63feb7a34d97675a4a6eeb364e6d09711c36f6ea408fc89bc32493e0c` |

`launcher.json`、`consumers.json` 固定 `/usr/bin/env -i` 形式和每个 C1/C2/C3 的完整 JSON argv 模板；调用者须以显式空 outer env 启动 env，避免 env 本身受 LD_* 影响。它们是非执行合同文件，没有运行 launcher 或交付获资格的 preflight 实现；调用者源码/摘要/权限、uid/gid/groups、namespaces、rlimits、file view 均须另签绑定。封存代理的实际身份不成为消费者身份。

`environment.json` 列出完整白名单映射：GIT_EXEC_PATH=E、PATH=E、空 HOME/XDG、GIT_CONFIG_NOSYSTEM=1、GIT_CONFIG_GLOBAL=/dev/null、GIT_TERMINAL_PROMPT=0、GCM_INTERACTIVE=never、LC_ALL=C、TZ=UTC；C1 另有作者/提交者身份和日期的必签槽。宿主 Git 配置注入、gitdir/worktree/index/objects 覆盖、SSH/askpass、LD_*、proxy/CA 覆盖及 trace/debug 等环境一律不透传。无秘密值进入 argv/env。

`configuration.json` 对每片每次调用完整重发有序 -c：空 hooks、禁 fsmonitor/自动维护/签名/递归子模块；默认 protocol.allow=never，C2/C3 仅额外准 HTTPS；http.proxy= 空、sslVerify=true、followRedirects=false、固定 CA bundle 与空 CA-path。C1 清空 helper；C2/C3 按序 reset helper、useHttpPath=true、绝对 real helper。每个 -c 和值均是独立 argv 元素，不由 shell 拼拆。C1 的 commitEncoding 是必签槽，未擅自赋值。

合同要求逐片冻结 .git/config、config.worktree、gitdir/commondir/worktrees、include/includeIf、各来源 attributes、有效转换配置、alternates/replace/grafts/子模块等，并核对 scope/origin/顺序/值；拒绝未列 local 配置、URL rewrite、URL/remote 更具体 proxy/redirect/header/credential 覆盖及额外程序。普通 -c 不能代替该检查。本轮未读取真实 `.git` 的配置或索引，不能称实际生效配置已经核验。

三者 cwd 固定 `/home/hatch/workspace/projects/LevNote`，禁止 -C、gitdir/worktree 环境或符号链接换址。C1 tail 为 commit --no-gpg-sign --cleanup=verbatim -F <获签正文>；C2 为显式 `https://github.com/barry130/LevNote.git` 与完整 C1 OID:refs/heads/main 的正常快进 push，无 force/+/mirror；C3 为同 URL 的 ls-remote --exit-code --refs refs/heads/main，完整回读 OID 必须等于 C2 源。祖先关系不明、不快进或回读缺失/不一致/超时即停止，不自动 fetch，不记已推送。

凭据 helper 仅 `/usr/lib/git-core/git.real credential-store --file=<SIGNED_CREDENTIAL_FILE_ABSOLUTE_PATH>`，Git 后续追加 get/store/erase。绝对获签文件路径未提供、未读/stat/哈希/创建，合同无默认；只允许冻结的无空白/引号/元字符的绝对路径语法，否则停并另审。不得换用 store 简写、git credential-store、原 dashed 别名、默认文件或未经审查的 get-only adapter。get/store/erase、准确 shell argv 与 store/erase 的写文件/锁副作用（含 C3）仍需隔离证据及保管方/Root 接受。

身份、日期、编码、正文路径/字节、C1 完整 OID、凭据路径和运行模型的尖括号槽均为阻断性的必签绑定，不可作为字面值运行；物化件须另冻、离线独审和 Root 按消费者签署。C1 不授权 add、真实索引准备或 write-tree，C2/C3 不授权 fetch、整合或其它消费者。

`alias-policy.json` 固定 E 精确五项；缺别名/目标、摘要漂移、新命令、hatch-git 重入或原 git-core、/usr/bin 加入搜索路径，均失败停依赖项，不查找后备、不自动扩白。upload-pack/receive-pack/http-backend 留在隔离 server 域，不加入 E。PATH 规则不构成对任意绝对 exec 的隔离证明。

## 4. 边界、未决项与处置

本轮只做文件创建、链接创建及文件/metadata/ACL/静态 ELF 头读取；Git、credential helper、env launcher、dash helper、loader、隔离器、观察器、发行验证器和产品测试全部 NOT_RUN。没有 commit/push/ls-remote/fetch/status/config/version 等任何 Git 调用，没有真实仓库试跑、真实索引准备、联网或真实 PAT 内容访问。E 存在性/解析静态登记为 5/5；这不弥补封存最终化失败。

CA bundle 仅静态数据 pin，未判定根信任、生成来源或认证发行；DSO/NSS/locale 的实际加载闭包也未证明。本轮不作 S390 的来源/发行绑定矩阵结论，不替换库或启动 NC2；精确改版 libzstd 的认证与消费者 HOLD 处置仍归其后续证据。

S388 失败代保持原状，完成封存需另行分配的新证据代；本轮不自动重试。后续仍须 S390、另签隔离运行与原始结果、C2/C3 非秘密凭据证明、首片基点/精确成员/合格索引/blob/属性/配置/正文/身份/env/argv/运行模型冻结、离线独审和 Root 按消费者另签。goals 报告尚待获权收录及 receipt。不得将已建五链接或已冻结模板登记为封存成功、四缺口闭合或真实消费者放行。
