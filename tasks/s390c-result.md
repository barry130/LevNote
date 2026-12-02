**S390c 未闭合包内成员→安装字节环：`/usr/lib/git-core/git.real`＝NOT_RUN，`/usr/lib/git-core/git-remote-http`＝NOT_RUN；矩阵已绑定 0/41（0→0），未绑定 41/41。** 本代成功绕过此前 chown EINVAL 并完成两份 tar 的有界解码，但完整安全审计被验证器“所有链接目标必须出现在同一包内”的过严条件阻断，未开始普通文件解出或 cmp。仍缺安全审计完成与逐成员字节比较、独立 keyring/信任政策和验证器 TCB 接受、其它组件认证原包与精确 `+hatch2` 认证、CA 来源/根政策及另批动态实际闭包。状态为 **FAILED_STOPPED / NOT_DETERMINED / GIT_HOLD**；任何加载未认证 `libzstd1 +hatch2` 的消费者继续 HOLD。

执行者：星驰，S390c；2026-11-29 UTC。已读 HANDOFF、S390、S390b 报告及 R40(b)，只消费用户本次第三代同项修正授权，范围不变。全部执行和诊断证据在 [run-03](../.localtools/bodhi-continuation/git-nc1-binding-20261129/verification-s390/run-03/)，create-only 新建；run-01/run-02、五份获取原件、旧脚本、旧失败和 manifest 未改写。报告不是发行信任接受或消费者执行许可。

**本代结构性修正及实际覆盖。** 使用当前映射身份，不调用 chown/chmod 还原归档属性，也不 setuid/setgid；预检确认 CapInh/CapPrm/CapEff/CapBnd/CapAmb 全零、NoNewPrivs=1、UID/GID 映射各为 `0 0 1`。归档 uid/gid/mode 只从 tar 头读取登记。新建输出使用显式 umask 0077，输入副本及解码输出为 0600 普通文件；没有应用包内可执行位或属主。该权限/属主差异本身不改变文件内容，原则上不影响 SHA-256/cmp 的字节结论，**但本代尚无包内目标 SHA-256/cmp 结论，不能借此写 MATCH**。

[registration.json](../.localtools/bodhi-continuation/git-nc1-binding-20261129/verification-s390/run-03/registration.json) 在运行前登记；[verify-members-final.py](../.localtools/bodhi-continuation/git-nc1-binding-20261129/verification-s390/run-03/verify-members-final.py) 为唯一实际执行的验证器。它从 S390b 草案改为当前 capability-free 身份，删除输入副本 chmod，加入两代全树保全、精确安装路径的矩阵升级条件、逐行别名错误隔离与更多负例。未执行的 `verify-members.py` 准备候选也保留；运行前发现并纠正三个旧 run-02 证明引用，另存 final 源码，没有覆盖候选或重跑验证器。AST 检查未见 owner/mode 还原或身份切换调用；最终脚本另设禁用这些还原操作的防线。实际 argv/env、源码 pin、exit 和原始 stdout/stderr 在 `launcher.json`、`launcher-result.json`、`verifier.{stdout,stderr}`。

**沿用并重核的五环。** 本代未重跑 gpgv；使用 S390 原验签证据，并逐字节重核旧 manifest 和报告 receipt 所锚定的文件。两代旧 manifest 的所有列举项核验通过；执行前和失败后完整旧树快照共 **325 文件全部摘要不变**，含获取原件、run-01/run-02 与两代报告/receipt。见 `s390-evidence-before.json`、`s390-evidence-poststop.json`、`preservation-poststop.json`。这证明原件连续性，不补出独立信任锚。

|环|原件及本代结论|
|---|---|
|候选 keyring→InRelease|`run-01/ubuntu-archive-keyring.gpg`、`noble-{updates,security}-gpgv.{stdout,stderr,command.json}`：沿用两 pocket exit0/VALIDSIG，完整 signer `F6ECB3762474EDA9D21B7022871920D1991BC93C`；候选 keyring 独立性仍 OPEN|
|签名明文→索引|`run-01/noble-{updates,security}.Release`、`*.Packages`、`*-binding.json`，压缩及未压缩索引长度/摘要原结论 MATCH；本代重核原件未变|
|索引→唯一条目|`run-01/noble-{updates,security}.git-entry`、`*-binding.json`：唯一 `git / 1:2.43.0-1ubuntu7.4 / amd64`|
|条目→.deb|`run-03/chain-to-deb.json`：两个 pocket 的条目 Size/SHA256 对原包重新核对均 MATCH；Filename 为 `pool/main/g/git/git_2.43.0-1ubuntu7.4_amd64.deb`|
|.deb→ar 成员|`run-03/deb-ar.json`：全量 ar 边界、填充、唯一性、顺序、格式标记检查 PASS；包体仍为 3,680,654 B / `c79b7948ef9860c97ec74293a90178676e63368a0711c95c28a55af4edf1adab`|
|压缩 tar→安全成员→安装实物|两份 tar 解码 exit0；完整安全审计 FAILED_STOPPED；成员解出及所有 cmp 均 NOT_RUN，无任何升级行|

|ar 成员|bytes|SHA-256|
|---|---:|---|
|`debian-binary`|4|`d526eb4e878a23ef26ae190031b4efd2d58ed66789ac049ea3dbaf74c9df7402`|
|`control.tar.zst`|16782|`671ad7dc72d7ac691db289e2099cb6b0c601e71c137cf68df49dd2f02f4a018c`|
|`data.tar.zst`|3663679|`468ec269edca5b3c946627c1574b71c026db5ddd42e1023e26056967f4009138`|

**实际解码与新失败。** 两条命令均只把已认证包的压缩归档解成 tar 字节流，没有安装或调用包内程序：`/usr/bin/dpkg-deb --ctrl-tarfile input.deb`、`/usr/bin/dpkg-deb --fsys-tarfile input.deb`。固定 PATH/locale/TZ，不继承代理/凭据环境；输出上限分别 16 MiB/128 MiB，子进程内存 512 MiB、CPU 60 秒、墙钟超时 60 秒。两命令均 exit0、未超时、stderr 为空，具体记录为 `control-decode.command.json` 与 `data-decode.command.json`。

|解码产物|bytes|SHA-256|
|---|---:|---|
|`control-decode.stdout`|61440|`4247326b7c970703a70646646230ae2e7a10cfea474643e4db2d32ae28ba7ecb`|
|`data-decode.stdout`|19558400|`a476844d8b35a9835d72aca1e67d244b194d669d0f398305083de75c5a876554`|

验证器实际 exit1，失败于 `2026-11-29T07:00:30.441671+00:00`、阶段 `full-archive-safety-audit`，原始异常为：

```text
ValueError: ('dangling link', 'usr/share/common-licenses/Apache-2.0')
```

这是本代沿用草案时未修正的审计策略限制，不是包摘要错误，也不是已证明路径逃逸。首个触发链接是 `./usr/share/doc/git/contrib/persistent-https/LICENSE` → `../../../../common-licenses/Apache-2.0`；词法归一化目标在安装根内，但目标并不包含于这个 Git 包。失败后只读诊断还登记了 `./usr/share/doc/git/contrib/subtree/COPYING` → `../../../../common-licenses/GPL-2`，同样不在该归档内；没有跟随或读取这些宿主目标。诊断见 [failure-diagnostic.json](../.localtools/bodhi-continuation/git-nc1-binding-20261129/verification-s390/run-03/failure-diagnostic.json)。不能把跨包共享许可证引用仅因本包未携带目标就冒称逃逸，也不能事后改掉本代预登记的拒绝规则继续跑。

停止依据为 [R40 原文](../.localtools/bodhi-continuation/git-nc1-binding-20261129/verification-s390/references/R40.md)：**“任一分项失败，即停该项及依赖它的后续步骤，保全原件和失败记录；独立分项可继续。”** 因此没有修改已执行验证器、重跑 run-03、新开 run-04 或继续成员比较。后续只完成独立的在装矩阵复算、旧证据保全和只读失败诊断。

**安全检查的逐项实际状态。** 合成归档自测为14项负例均拒绝、1项内部链接正例接受；覆盖 Unix/Windows 绝对路径、穿越、字符/块设备、FIFO、未知特殊类型、符号/硬链接绝对路径和逃逸、循环、悬空。见 `safety-selftests.json`。这些是验证器自测，不能代替真实包安全审计 PASS。

|真实包安全/处理项|本代实际覆盖|
|---|---|
|绝对路径、成员名中的路径穿越|第一遍遍历已完成并进入链接解析；未发出完整审计 PASS|
|设备、FIFO、其它不支持类型、稀疏、重复名、非目录祖先、大小预算|第一遍遍历及其检查已通过后进入链接解析；完整审计仍未完成|
|符号链接/硬链接逃逸与循环/目标解析|在首个包内缺失的共享许可证目标处 FAILED_STOPPED；后续解析不作 PASS|
|tar 头 uid/gid/mode 登记|失败后只读头清单：control 8项（7普通文件），data 891项（684普通文件、147符号链接、0硬链接）；见 `control-headers-diagnostic.json`、`data-headers-diagnostic.json`，均为诊断元数据，不是完整安全审计|
|应用包内 owner/mode|未应用；只登记 tar 头，不调用还原操作|
|符号/硬链接落盘|0；没有创建包链接|
|只解普通文件内容|NOT_RUN；`regular-data/` 不存在，不能把成功解码 tar 流当作完成安全解出|
|control Package/Version/Architecture 读回核对|NOT_RUN；预登记顺序要求完整安全审计后进行，不把索引字段冒充 control 读回值|
|包内程序/维护脚本/安装|均未执行|

`stage-coverage.json` 明确记录上述覆盖及限制；没有 `safety-summary.json`、`control-identity.json`、`regular-extraction.json` 或 `member-comparisons.json`，cmp 调用数为0。

**指定成员比较及矩阵。** 下表包内字段的 NOT_RUN 指未安全解出并计算选定成员 payload 的长度/摘要，不表示 tar 尚未解码；没有拿成员头长度或在装 pin 冒充包内实测。不存在实际 cmp 失败，所以不写 MISMATCH。

|包内成员→安装目标|包内 bytes/SHA-256|在装 bytes|在装 SHA-256|cmp/结果|
|---|---|---:|---|---|
|`usr/lib/git-core/git` → `/usr/lib/git-core/git.real`|NOT_RUN|4066232|`eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201`|NOT_RUN|
|`usr/lib/git-core/git-remote-http` → 同名在装路径|NOT_RUN|773280|`71cdcfbb6f04a67b021304ce5cf234dcea7abbce09daf9972fd8d6c58f51f642`|NOT_RUN|
|`usr/bin/git` → `/usr/bin/git.real`|NOT_RUN|4066232|`eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201`|NOT_RUN|
|`usr/share/doc/git/copyright` → 同名在装文件|NOT_RUN|未作本代比较 pin|未作本代比较 pin|NOT_RUN|
|`usr/lib/git-core/git-credential-store` → 固定绝对 git.real|NOT_RUN|主程序物理 pin 如上；比较未运行|同上|NOT_RUN|
|保留合同 E 中五个别名|NOT_RUN|比较未运行|比较未运行|NOT_RUN|

E 的别名仍按 S390 `seal-context/alias-policy.json` 登记：git/index-pack/pack-objects/send-pack → `/usr/lib/git-core/git.real`，remote-https → remote-http。没有用原宿主指向 hatch-git 的 dashed 链替换 NC1 目标，也没有接受 S388 封存资格。别名与版权是辅助比较项，不额外计入原41行。

新 [component-matrix.json](../.localtools/bodhi-continuation/git-nc1-binding-20261129/verification-s390/run-03/component-matrix.json) 保留原41行身份，每行记录 S390 pin、本代在装 bytes/SHA-256、复核 MATCH、包内 NOT_RUN、`failure.json` 停止引用与 HOLD。**41个在装 pin 全部与 S390 相同；这只是实物连续性。** 已绑定0、改版未绑定1、无发行来源40；未绑定41，变化0。全表如下，“无发行来源”沿用原定义：本证据代尚无完整认证来源→当前字节证明，而非声称上游从未发布。

|规范实物|包/完整版本（本机自述）|状态|在装 bytes|在装 SHA-256|包内比较/资格|
|---|---|---|---:|---|---|
|`/usr/bin/dash`|dash 0.5.12-6ubuntu5|无发行来源|129784|`86d31f6fb799e91fa21bad341484564510ca287703a16e9e46c53338776f4f42`|NOT_RUN / HOLD|
|`/usr/bin/env`|coreutils 9.4-3ubuntu6.3|无发行来源|48072|`886e5fa8be716b03eeda48856e0f04493f2969fc148fb7812594ffac647fa050`|NOT_RUN / HOLD|
|`/usr/lib/git-core/git-remote-http`|git 1:2.43.0-1ubuntu7.4|无发行来源|773280|`71cdcfbb6f04a67b021304ce5cf234dcea7abbce09daf9972fd8d6c58f51f642`|NOT_RUN / HOLD|
|`/usr/lib/git-core/git.real`|git 1:2.43.0-1ubuntu7.4|无发行来源|4066232|`eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/ld-linux-x86-64.so.2`|libc6 2.39-0ubuntu8.12|无发行来源|236616|`5fc0940888e9d2e1a00e66d6b1a559c36364ee867683652e1074fa576952cc3f`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libbrotlicommon.so.1.1.0`|libbrotli1 1.1.0-2ubuntu0.1|无发行来源|141640|`f8cd338ec62f719333abd5cba29a6e0bdb4597dfdffed000ffb868b47e02f2e9`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libbrotlidec.so.1.1.0`|libbrotli1 1.1.0-2ubuntu0.1|无发行来源|51512|`d5060475e7259904af3600d01e809710305b296441815bcaa540119a66530a70`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libc.so.6`|libc6 2.39-0ubuntu8.12|无发行来源|2129424|`755a371e86cc9f564ab54f66140747700fb0a103f698f659f2060f707897e09a`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libcom_err.so.2.1`|libcom-err2 1.47.0-2.4~exp1ubuntu4.1|无发行来源|18504|`022943b3b11c860b049bce41342f1c2594941b7b401d95dfdf235521099fee08`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libcrypto.so.3`|libssl3t64 3.0.13-0ubuntu3.16|无发行来源|5309400|`6866ed711dab8927e1bf82bf1cd30e828bdfc34f3cc1e83b1c9eb01ce6c37d9a`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libcurl-gnutls.so.4.8.0`|libcurl3t64-gnutls 8.5.0-2ubuntu10.16|无发行来源|765856|`83f783be410435ef15c7f0d30de9f0d11f2fc64b9ca0567fb956ab29842214c8`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libffi.so.8.1.4`|libffi8 3.4.6-1build1|无发行来源|47672|`00f593fe192f2851b8ce23b25cec2488d769beb5a8f63e8c9e563071e1075153`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libgmp.so.10.5.0`|libgmp10 2:6.3.0+dfsg-2ubuntu6.1|无发行来源|534896|`0ccdfb6d6f5c039465f6d002cf7e4c072d48ac6a2cffc8dd6c748dec31592804`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libgnutls.so.30.37.1`|libgnutls30t64 3.8.3-1.1ubuntu3.6|无发行来源|2065824|`ddbae2995750875c07bc218d12a062d73f8250678f54dedda7e9be5068781c98`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libgssapi_krb5.so.2.2`|libgssapi-krb5-2 1.20.1-6ubuntu2.10|无发行来源|338696|`c7aa00cf51646f7c32f196d329a562bc873ff32906c9caf6554ca489dd657507`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libhogweed.so.6.8`|libhogweed6t64 3.9.1-2.2build1.1|无发行来源|288920|`c3c606139d4f7776efa4dbd4a6b62e30c916b07a0cafd8c3ef173d6f093607e3`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libidn2.so.0.4.0`|libidn2-0 2.3.7-2build1.1|无发行来源|133192|`6e632fd9a3125db60bbc623719bbc17b0470330321c5b1c57f1ff7190e5551ad`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libk5crypto.so.3.1`|libk5crypto3 1.20.1-6ubuntu2.10|无发行来源|178648|`b37407fb2930939bf78b47267019cd201a8af1f4b6a3852249c849cf3a985798`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libkeyutils.so.1.10`|libkeyutils1 1.6.3-3build1|无发行来源|22600|`f48214417757f18793ed6e180cc14ee1d6f04252a518fc7270e8ca1d0b4260fe`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libkrb5.so.3.3`|libkrb5-3 1.20.1-6ubuntu2.10|无发行来源|823488|`fad617a72b5839d30143e7db03281279089def6f18788cbb0b7f86385301bf04`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libkrb5support.so.0.1`|libkrb5support0 1.20.1-6ubuntu2.10|无发行来源|47904|`936bae947a838bd47676a419dfcfb036d0163249215b58ec706ec7d46b7497aa`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/liblber.so.2.0.200`|libldap2 2.6.10+dfsg-0ubuntu0.24.04.1|无发行来源|59888|`ddf14275b1fb70ba06510094071adcc1462e675f15ae6cdcadbf40c1dabe5a03`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libldap.so.2.0.200`|libldap2 2.6.10+dfsg-0ubuntu0.24.04.1|无发行来源|372400|`a9829b999c95452eb0a34cc7b5349427b76dbf3e5d5c8672a5ca69e454c1b151`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libnettle.so.8.8`|libnettle8t64 3.9.1-2.2build1.1|无发行来源|342280|`a245ed916229583d6fe0b07657b3ed945bc148c28cc08b5266295f620d2b91cc`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libnghttp2.so.14.26.0`|libnghttp2-14 1.59.0-1ubuntu0.4|无发行来源|170352|`46764ab5b6ca7e353a322054f0bee45d9158a27f3e6a82a2fa4447f2ba9ba268`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libp11-kit.so.0.3.1`|libp11-kit0 0.25.3-4ubuntu2.2|无发行来源|1714008|`a59efd4792d3343dedea1d26a28f5597abfe3369082deb504c4802a31b014897`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libpcre2-8.so.0.11.2`|libpcre2-8-0 10.42-4ubuntu2.2|无发行来源|625344|`6075a70c30fd7216b9214ae50f2def0ce835092b034088ed9bd64c6a376c740f`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libpsl.so.5.3.4`|libpsl5t64 0.21.2-1.1build1|无发行来源|75768|`ae6c5a9aecc249fc66e03c16ec6c4385d09d7e12e0ea7694bb831ab4fee8133c`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libresolv.so.2`|libc6 2.39-0ubuntu8.12|无发行来源|64008|`4dcb01645dbeea5d17f28fd96a730430a808d828b3b7d6a097cfbc311501f69f`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/librtmp.so.1`|librtmp1 2.4+20151223.gitfa8646d.1-2build7|无发行来源|121848|`15a2a75e8c437b9c99971b5ee10278ab110beef1a56d1d9e5d6759ea140e98ac`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libsasl2.so.2.0.25`|libsasl2-2 2.1.28+dfsg1-5ubuntu3.1|无发行来源|101200|`a0f410ad093236856eee59c4ff2838dc04d932ea0993400f23ed77d67d85af34`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libssh.so.4.9.6`|libssh-4 0.10.6-2ubuntu0.5|无发行来源|462360|`b82bd54edb908605b8142be1a6d242df65501af0e9bb7581cc36ebf4d8a5ecfd`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libtasn1.so.6.6.3`|libtasn1-6 4.19.0-3ubuntu0.24.04.2|无发行来源|88216|`59994414d0cdec4f678ef91eaaafc44b26b00bca507e4cc7978caaf79f584173`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libunistring.so.5.0.0`|libunistring5 1.1-2build1.1|无发行来源|1755312|`7bcf825cd449892db5105ad2aed91dcf94a27b796426600c765720c584c54dd1`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libz.so.1.3`|zlib1g 1:1.3.dfsg-3.1ubuntu2.3|无发行来源|113000|`f61677c7bdb7c2aa2a243ea781bfd16afcb361cede7b4ef76127a9d8eb9a5242`|NOT_RUN / HOLD|
|`/usr/lib/x86_64-linux-gnu/libzstd.so.1.5.5`|libzstd1 1.5.5+dfsg2-2build1.1+hatch2|改版未绑定|755864|`82f62dffa519bd76d39c2ff11eb2fff63bbb6aa5b53666392fb14d6069648172`|NOT_RUN / HOLD|
|`/usr/bin/git.real`|git 1:2.43.0-1ubuntu7.4|无发行来源|4066232|`eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201`|NOT_RUN / HOLD|
|`/etc/ssl/certs/ca-certificates.crt`|生成/配置数据或无包归属；沿用 S390 分类|无发行来源|181489|`da5a7e5f0b4d971a62c8d43a2b8e563134e5d2738da4a599e4b30dbe360c14c4`|NOT_RUN / HOLD|
|`/etc/ca-certificates.conf`|生成/配置数据或无包归属；沿用 S390 分类|无发行来源|5240|`c56a72a69170d6a4df770fcce6be3a2413fd6047617050c4d6b19e81585678e3`|NOT_RUN / HOLD|
|`/usr/share/keyrings/ubuntu-archive-keyring.gpg`|ubuntu-keyring 2023.11.28.1|无发行来源|3607|`80a36b0a6de2f69f49d2df75ef473ccde121e9e190b9ea01d20a4f63778d5c31`|NOT_RUN / HOLD|
|`/usr/local/share/ca-certificates/hatch-egress-ca.crt`|生成/配置数据或无包归属；沿用 S390 分类|无发行来源|745|`865ec31fd6b78e392aae2118b91e437e69c29e7d625a63c67a12b51cb5ab580e`|NOT_RUN / HOLD|

**未关闭的缺口与后续边界。** `libzstd1 1.5.5+dfsg2-2build1.1+hatch2` 仍为“改版未绑定”：755,864 B / `82f62dffa519bd76d39c2ff11eb2fff63bbb6aa5b53666392fb14d6069648172`。精确改版交付方认证、源码/补丁、版本与许可绑定未获，任何加载它的消费者 HOLD。本代解码器 TCB 也可能依赖该库；`verifier-tcb.json` 只 pin 本机工具，不构成独立可信验证环境或完整 runtime 来源接受。

候选 Ubuntu archive keyring 的独立获取/来源、指纹准入、吊销与新鲜性政策仍 **OPEN**；在装 keyring 不能自行成为独立信任锚。其它 DSO、dash/env、loader 仍缺认证原包；五件原件仅覆盖 Git 候选包。CA bundle、配置及本地附加根的来源/根政策未闭合，S385→S390 已记录的 CA 摘要变化未被回写。实际动态闭包、隔离替身另签、真实 C1/C2/C3、首片冻结、离线独审与 Root 按消费者另签均未替代。未换库，未启动 NC2。

后续同项修正需要先登记能区分“根内、跨包、只保留元数据的符号链接”与“逃逸/循环/不安全硬链接”的策略；所有链接均不落盘、不跟随宿主目标，所选比较必须在认证包内部解析到普通 payload 才可执行 cmp。完整记录路径/类型/链接检查、保持绝对路径和逃逸拒绝，并对根内缺失目标作明确登记而非悄悄忽略。该方案仅为失败诊断建议，**本代未执行、没有新代授权或通过结论**。

全程未发起联网/取包命令、未读取凭据、未执行 Git 或包内程序/脚本、未安装、未运行真实或替身消费者；没有把未发网络命令夸大为完整网络系统调用取证。新文件仅在 run-03 和项目 tasks 内创建。报告实际写入项目 `tasks/s390c-result.md`；工作区外的绝对 goals 目录不在开发者可写根内，未向该目录投递。证据 manifest 见 `run-03/evidence-manifest.json`（排除自身与侧车）；报告及 manifest 最终 pin 外置记录在 `tasks/s390c-receipt.json`。既有已接受字节、签署与消费者资格不变。
