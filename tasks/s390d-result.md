**S390d 已闭合本项包内成员→安装字节环：`/usr/lib/git-core/git.real`＝MATCH（4,066,232 B / `eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201`），`/usr/lib/git-core/git-remote-http`＝MATCH（773,280 B / `71cdcfbb6f04a67b021304ce5cf234dcea7abbce09daf9972fd8d6c58f51f642`）。自检门四项均 PASS：同内容 MATCH、异内容 MISMATCH、路径逃逸拒绝、包外符号链接仅登记且不阻断。矩阵已绑定 0→3/41，未绑定 38/41（37 行“无发行来源”＋1 行“改版未绑定”）。** 尚缺独立 keyring 获取/准入/吊销与新鲜性政策、验证器 TCB 来源接受、其余组件认证原包、精确 `libzstd1 +hatch2` 交付与源码/补丁/版本/许可认证、CA 来源/根政策及另批动态实际闭包。所有消费者仍为 **NOT_DETERMINED / GIT_HOLD**；本项字节环完成不授予运行资格。

执行者：星驰，S390d；2026-11-29 UTC。授权为本次第四代同项修正及 R40(b)，范围不变。已读 HANDOFF、S390、S390b、S390c 报告与 R40 原文；不恢复产品开发。前三代停点分别是 xz-only 格式断言、chown EINVAL、所有链接目标必须同包存在。本代依用户明确指定方法改为流式成员读取。全部新执行证据位于 [run-04](../.localtools/bodhi-continuation/git-nc1-binding-20261129/verification-s390/run-04/)，create-only；旧失败和旧脚本原样保留。

**自检先行。** 唯一实际执行源码为 `run-04/verify-stream.py`，23,142 B / SHA-256 `2c23efe0c422b3da5559e054d5202dcec8abb337df10b11b54ae1967a495eaf0`。AST 静态检查通过，未发现 extract/extractall、属主/权限还原或身份切换调用。验证器 `main()` 首步生成合成夹具并运行同一个 `scan()` 与 `compare()`；四项结果写成 `selftest-gate.json` 并断言全部通过后，才读取旧包证据或真实包。没有从真包结果反推自检成功。

|自检夹具|预期|实际|结论|
|---|---|---|---|
|`selftest-same.tar`：普通成员与内存安装参照内容相同|MATCH|MATCH|PASS|
|`selftest-different.tar`：普通成员与同一参照内容不同|MISMATCH|MISMATCH|PASS|
|`selftest-escape.tar`：成员名 `../outside`|REJECTED|REJECTED，member path escape|PASS|
|`selftest-external-link.tar`：链接文本 `/outside-package/missing`|登记且不阻断|RECORDED_NOT_BLOCKED；未跟随、未物化|PASS|

这四个 `.tar` 是自制合成证据；真实 control/data tar 流及其成员内容均未落盘。普通文件通过 `tarfile` 的 `r|` 顺序模式读取；`extractfile()` 仅为当前普通成员的流式读取器，未调用文件系统解出 API。每个普通成员按最多 64 KiB 块计算 SHA-256，链接从不交给该读取器。控制文件只在最多 1 MiB 的内存捕获中解析。

**原件连续性与沿用五环。** 没有重跑 gpgv、索引解析、条目认证或 ar 解析。三个报告及三个旧 manifest 分别按其 receipt 复算；manifest 所列 296、20、33 项全部 MATCH。执行前/后全树快照共 **362 个旧文件全部长度/SHA-256 不变**，包含 FETCH-LOG、五件获取原件、run-01/02/03、旧矩阵/脚本/失败及 S390/S390b/S390c 报告和 receipt。依据为 `prior-manifest-continuity.json`、`prior-evidence-before.json`、`prior-evidence-after.json`、`preservation.json`。这证明原件连续性；不把旧签名的条件性改写为独立信任接受。

下表路径以 `verification-s390/` 为基准；`../originals/` 是控制方取得的原件。每个已绑定矩阵行均有含证据 pin 的逐环 `binding_chain`，整体关系另见 `run-04/binding-chain.json`。

|环|原件与本代使用口径|
|---|---|
|候选 keyring→签名|`run-01/ubuntu-archive-keyring.gpg`、`../originals/InRelease-noble-{updates,security}`、`run-01/noble-{updates,security}-gpgv.{stdout,stderr,command.json}`；沿用两 pocket exit0/VALIDSIG、signer `F6ECB3762474EDA9D21B7022871920D1991BC93C`；keyring 独立性 OPEN|
|签名明文→索引|`run-01/noble-{updates,security}.Release`、`../originals/Packages-noble-{updates,security}-main.xz`、`run-01/noble-{updates,security}.Packages` 与 `*-binding.json`；沿用压缩/未压缩长度及摘要 MATCH|
|索引→唯一条目|`run-01/noble-{updates,security}.git-entry` 与 `*-binding.json`；沿用唯一 `git / 1:2.43.0-1ubuntu7.4 / amd64`|
|条目→.deb|`run-03/chain-to-deb.json`、`../originals/git_2.43.0-1ubuntu7.4_amd64.deb`；沿用两 pocket MATCH；包体 3,680,654 B / `c79b7948ef9860c97ec74293a90178676e63368a0711c95c28a55af4edf1adab`|
|.deb→ar 成员|`run-02/deb-ar.json`、`run-03/deb-ar.json`；沿用格式、边界、填充、唯一性和顺序 PASS；合法 `debian-binary`、`control.tar.zst`、`data.tar.zst`|
|压缩成员→tar→普通成员|本代 `control-decode.command.json`、`data-decode.command.json`、`*-decode-members.json`、`control-identity.json`；有界解码、全流读取、逐普通成员 SHA-256 均完成|
|普通成员→安装实物|本代 `member-comparisons.json`，每个目标独立摘要和前后稳定性核对；仅 SHA-256 相等者 MATCH，本轮 MATCH 还均有等长证据|

**真实解码与顺序登记。** `/usr/bin/dpkg-deb --ctrl-tarfile <原包绝对路径>`、`--fsys-tarfile <原包绝对路径>` 的 stdout 直接接流式验证器；未创建解码输入副本、tar 输出文件或成员目录。两个解码命令均 exit0、无超时、stderr 为空；验证器唯一运行 exit0，见 `launcher.json`、`launcher-result.json`、`verifier.stdout`/`verifier.stderr`。固定环境为 PATH=`/usr/bin:/bin`、LC_ALL/LANG=`C`、TZ=`UTC`，不继承代理或凭据环境。每个解码子进程内存 512 MiB、CPU/墙钟各 60 秒，control/data 流预算为 16/128 MiB，单成员 64 MiB、最多 10,000 成员、普通内容合计 128 MiB。验证器另受 768 MiB、CPU 180 秒/墙钟 240 秒约束。

|流|bytes|完整 tar 流 SHA-256|成员登记|
|---|---:|---|---|
|control|61,440|`4247326b7c970703a70646646230ae2e7a10cfea474643e4db2d32ae28ba7ecb`|8 项：7 普通文件、1 目录|
|data|19,558,400|`a476844d8b35a9835d72aca1e67d244b194d669d0f398305083de75c5a876554`|891 项：684 普通文件、147 符号链接、60 目录；0 硬链接/特殊成员|

两条完整 tar 流均与 S390c 成功解码原件的长度/SHA-256 MATCH，见 `tar-stream-continuity.json`。本代为全部 691 个普通成员计算摘要，普通 payload 合计 control 53,982 B、data 18,919,359 B。每项登记原始/规范化 path、type、uid/gid、mode、size、链接目标文本及读取处置。成员自身无绝对路径、无 `..`，规范化不逃逸；重复规范化成员拒绝。链接目标无需同包存在，也不解析、跟随或物化；特殊成员的规则是登记和跳过内容，真实包没有特殊成员，故不声称实际见过设备/FIFO 的处理结果。

S390c 停点的两个链接均已登记而未阻断：`usr/share/doc/git/contrib/persistent-https/LICENSE` → `../../../../common-licenses/Apache-2.0`、`usr/share/doc/git/contrib/subtree/COPYING` → `../../../../common-licenses/GPL-2`。没有读取宿主共享许可证目标。当前身份预检仍为五类 capability 全零、NoNewPrivs=1、UID/GID 映射各 `0 0 1`；归档属主/权限只登记，未应用。

control 普通成员读回为 `Package: git`、`Version: 1:2.43.0-1ubuntu7.4`、`Architecture: amd64`，三项 MATCH。控制文件 1,738 B / `9c73535e2071670e18448dc7339d8a3f6ab2638f004c55c8928bd5c785ac5e09`；完整字段在 `control-identity.json`。维护脚本只作普通数据流摘要，未执行。

**目标实际比较。** 项目既有口径为 SHA-256 相等即字节同一；没有运行 cmp，也没有拿在装 pin 冒充包内摘要。下表包内摘要均从本代当前普通成员 payload 流获得，与目标独立哈希结果相同，且每个目标在比较后再次核对不变。

|包内普通成员→安装目标|两侧 bytes|两侧 SHA-256|结果|
|---|---:|---|---|
|`usr/lib/git-core/git` → `/usr/lib/git-core/git.real`|4,066,232|`eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201`|MATCH|
|`usr/lib/git-core/git-remote-http` → 同名绝对路径|773,280|`71cdcfbb6f04a67b021304ce5cf234dcea7abbce09daf9972fd8d6c58f51f642`|MATCH|
|`usr/bin/git` → `/usr/bin/git.real`|4,066,232|`eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201`|MATCH|
|`usr/share/doc/git/copyright` → 同名绝对路径|19,290|`e7efbd67e2dac6d950e4607b541778a610561ec77562b8b0a9704a7a3fcbc39c`|MATCH（辅助项，不增加矩阵行数）|

矩阵其余38行逐项结果为 NOT_FOUND_IN_PACKAGE：没有在本 Git 包找到各自直接对应的普通成员，不是内容 MISMATCH，也不意味着其它发行包没有它们。总42项比较为4 MATCH、0 MISMATCH、38 NOT_FOUND_IN_PACKAGE；其中原41行矩阵为3 MATCH、38 NOT_FOUND_IN_PACKAGE。没有跟随包内 git dashed 别名、没有把宿主指向 hatch-git 的链替换成 NC1 目标；本代不追加别名或封存资格结论。

**矩阵逐行更新。** [component-matrix.json](../.localtools/bodhi-continuation/git-nc1-binding-20261129/verification-s390/run-04/component-matrix.json) 保留41个原身份、S390物理pin、本代实物pin/复核、独立比较id及资格。41个在装pin与S390全部MATCH。“已绑定”仅表示候选keyring条件下的已验签发行元数据→当前安装字节关系；独立信任与消费者接受仍OPEN/HOLD。“无发行来源”沿用S390的定义：本证据链尚无该组件完整认证来源关系，不是断言上游未发布。

|安装路径|完整包/版本（原本机自述）|绑定状态|本代包内比较|消费者|
|---|---|---|---|---|
|`/usr/bin/dash`|dash 0.5.12-6ubuntu5|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/bin/env`|coreutils 9.4-3ubuntu6.3|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/git-core/git-remote-http`|git 1:2.43.0-1ubuntu7.4|已绑定|MATCH|HOLD|
|`/usr/lib/git-core/git.real`|git 1:2.43.0-1ubuntu7.4|已绑定|MATCH|HOLD|
|`/usr/lib/x86_64-linux-gnu/ld-linux-x86-64.so.2`|libc6 2.39-0ubuntu8.12|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libbrotlicommon.so.1.1.0`|libbrotli1 1.1.0-2ubuntu0.1|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libbrotlidec.so.1.1.0`|libbrotli1 1.1.0-2ubuntu0.1|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libc.so.6`|libc6 2.39-0ubuntu8.12|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libcom_err.so.2.1`|libcom-err2 1.47.0-2.4~exp1ubuntu4.1|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libcrypto.so.3`|libssl3t64 3.0.13-0ubuntu3.16|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libcurl-gnutls.so.4.8.0`|libcurl3t64-gnutls 8.5.0-2ubuntu10.16|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libffi.so.8.1.4`|libffi8 3.4.6-1build1|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libgmp.so.10.5.0`|libgmp10 2:6.3.0+dfsg-2ubuntu6.1|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libgnutls.so.30.37.1`|libgnutls30t64 3.8.3-1.1ubuntu3.6|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libgssapi_krb5.so.2.2`|libgssapi-krb5-2 1.20.1-6ubuntu2.10|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libhogweed.so.6.8`|libhogweed6t64 3.9.1-2.2build1.1|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libidn2.so.0.4.0`|libidn2-0 2.3.7-2build1.1|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libk5crypto.so.3.1`|libk5crypto3 1.20.1-6ubuntu2.10|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libkeyutils.so.1.10`|libkeyutils1 1.6.3-3build1|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libkrb5.so.3.3`|libkrb5-3 1.20.1-6ubuntu2.10|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libkrb5support.so.0.1`|libkrb5support0 1.20.1-6ubuntu2.10|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/liblber.so.2.0.200`|libldap2 2.6.10+dfsg-0ubuntu0.24.04.1|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libldap.so.2.0.200`|libldap2 2.6.10+dfsg-0ubuntu0.24.04.1|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libnettle.so.8.8`|libnettle8t64 3.9.1-2.2build1.1|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libnghttp2.so.14.26.0`|libnghttp2-14 1.59.0-1ubuntu0.4|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libp11-kit.so.0.3.1`|libp11-kit0 0.25.3-4ubuntu2.2|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libpcre2-8.so.0.11.2`|libpcre2-8-0 10.42-4ubuntu2.2|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libpsl.so.5.3.4`|libpsl5t64 0.21.2-1.1build1|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libresolv.so.2`|libc6 2.39-0ubuntu8.12|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/librtmp.so.1`|librtmp1 2.4+20151223.gitfa8646d.1-2build7|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libsasl2.so.2.0.25`|libsasl2-2 2.1.28+dfsg1-5ubuntu3.1|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libssh.so.4.9.6`|libssh-4 0.10.6-2ubuntu0.5|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libtasn1.so.6.6.3`|libtasn1-6 4.19.0-3ubuntu0.24.04.2|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libunistring.so.5.0.0`|libunistring5 1.1-2build1.1|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libz.so.1.3`|zlib1g 1:1.3.dfsg-3.1ubuntu2.3|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/lib/x86_64-linux-gnu/libzstd.so.1.5.5`|libzstd1 1.5.5+dfsg2-2build1.1+hatch2|改版未绑定|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/bin/git.real`|git 1:2.43.0-1ubuntu7.4|已绑定|MATCH|HOLD|
|`/etc/ssl/certs/ca-certificates.crt`|生成/配置数据或无包归属（沿用 S390 分类）|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/etc/ca-certificates.conf`|生成/配置数据或无包归属（沿用 S390 分类）|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/share/keyrings/ubuntu-archive-keyring.gpg`|ubuntu-keyring 2023.11.28.1|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|
|`/usr/local/share/ca-certificates/hatch-egress-ca.crt`|生成/配置数据或无包归属（沿用 S390 分类）|无发行来源|NOT_FOUND_IN_PACKAGE|HOLD|

**仍缺的事项与执行边界。** `libzstd1 1.5.5+dfsg2-2build1.1+hatch2` 维持“改版未绑定”：755,864 B / `82f62dffa519bd76d39c2ff11eb2fff63bbb6aa5b53666392fb14d6069648172`。其精确改版交付方认证、源码/补丁、版本和许可绑定未获；任何实际加载它的消费者保持 HOLD。解码器也使用在装 TCB（含该库）；`verifier-tcb.json` 的 pin 只是实物登记，未构成独立可信验证环境接受，也不冒称完整 TCB 动态闭包。

候选 archive keyring 3,607 B / `80a36b0a6de2f69f49d2df75ef473ccde121e9e190b9ea01d20a4f63778d5c31` 的独立来源/指纹准入/吊销/新鲜性政策仍 OPEN。其余 DSO、dash/env、loader 均缺认证原包；CA bundle、配置和本地附加根仍缺生成来源及根政策。S385→S390 的 CA 摘要变化未回写。字节绑定不接受未知caller、实际exec/maps/late-load闭包、隔离替身流程、真实C1/C2/C3、首片冻结、离线独审或Root按消费者另签；没有换库、没有启动NC2。

**操作边界例外如实登记。** 会话初始目录探查曾非必要调用一次 `git status --short`（在装Git执行），随后未再调用Git；该输出只用于工作区状态，不作绑定、消费者运行或动态实际闭包证据，见 `run-04/operational-exception.json`。因此不能把本次整个会话写成“从未执行Git”。验证器执行期间只运行已登记Python与dpkg-deb解码器；没有解出或执行归档成员/维护脚本，没有安装、发出联网/取包命令、读凭据或运行真实/替身消费者。也不将“未发出联网命令”夸大为全进程网络系统调用取证。`execution-result.json` 的零包内执行计数仅描述验证器运行。

报告实际create-only写入项目 `tasks/s390d-result.md`。用户所称goals任务目录的绝对路径 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/` 不在本会话开发者允许的可写根（仅项目目录与 `/tmp`），批准策略为never；未向goals写入，未宣称已投递，需由有该目录写权的控制方转投。证据清单为 `run-04/evidence-manifest.json`（排除自身与侧车），报告和manifest最终pin由项目 `tasks/s390d-receipt.json` 外置记录。既有签署、已接受产品字节和消费者资格不变。
