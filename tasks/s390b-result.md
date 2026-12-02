**S390b 未完成包内→安装字节环，状态 `FAILED_STOPPED / NOT_DETERMINED / GIT_HOLD`：`git.real` 与 `git-remote-http` 的包内逐字节比较均为 NOT_RUN，不能报告 MATCH 或 MISMATCH。矩阵已绑定 0→0、未绑定 41→41（40 行“无发行来源”＋1 行“改版未绑定”）。** run-02 已正确接受 `.zst` 成员，并重新核对两个 pocket 条目→`.deb` 及 ar 成员边界；随后在解码准备的 `chown(...,65534,65534)` 处因单 UID/GID 映射返回 EINVAL，尚未解压、解出数据或调用 cmp。仍缺安全解包与成员比较、独立信任锚/政策、验证器 TCB 来源接受、其它组件认证原包/改版认证、CA 来源与根政策及另批动态实际闭包。任何加载未认证 `libzstd1 +hatch2` 的消费者继续 HOLD。

执行者：星驰，S390b；2026-11-29 UTC。授权消费用户本次同项修正代指令及 R40(b)，范围不变。已完整读取项目 `tasks/s390-result.md`、S390 留存的 R40、X135 第3项及 S385 缺口2；读取 HANDOFF，没有恢复产品开发。全部新增执行证据位于 [run-02](../.localtools/bodhi-continuation/git-nc1-binding-20261129/verification-s390/run-02/)，只新建文件，没有改写 run-01、旧验证脚本、原矩阵、失败原件或旧 manifest。本件不是完成绑定的报告，也不是消费者执行许可。

**已实际完成的独立核对。** S390 的两份签名→索引→唯一条目结论保持原有信任边界；本轮不重跑 gpgv，而是在执行前/失败后逐一复算旧 manifest 所列 296 件，全部 MATCH。另核 S390 报告/receipt、旧 manifest/侧车及 S385；前后快照共301件全部摘要不变。S390 报告仍由 receipt 的 17,875 B / `c72e870fd9590a7cb62d2af50b87e54faa2ede4f83a2329424774b915eb89616` 锚定，旧 manifest 仍为 56,144 B / `702765808764919a89bb2bccdf5a3374d73934bd49986a9d50d41528616e163a`。

逐环原件引用如下；这些引用支持包体来源关系，不替代尚未运行的最后两环：

|环|原件及实际结论|
|---|---|
|候选 keyring→InRelease|S390 `run-01/ubuntu-archive-keyring.gpg`、`noble-{updates,security}-gpgv.{stdout,stderr,command.json}`；原结论两 pocket exit0、VALIDSIG signer `F6ECB3762474EDA9D21B7022871920D1991BC93C`；**独立信任锚仍 OPEN**|
|已验签明文→索引|S390 `run-01/noble-{updates,security}.Release`、`*.Packages`、`*-binding.json`；原结论压缩/未压缩索引长度与 SHA256 均 MATCH；本轮重核这些原件未变|
|索引→唯一条目|S390 `run-01/noble-{updates,security}.git-entry`、`*-binding.json`；两边均唯一 `git / 1:2.43.0-1ubuntu7.4 / amd64`|
|条目→.deb|本轮 `run-02/chain-to-deb.json` 对两边条目的 Size/SHA256 重新核对，均 MATCH；Filename=`pool/main/g/git/git_2.43.0-1ubuntu7.4_amd64.deb`；包体 3,680,654 B / `c79b7948ef9860c97ec74293a90178676e63368a0711c95c28a55af4edf1adab`|
|.deb→ar 压缩成员|本轮 `run-02/deb-ar.json`；全量 ar 解析、边界/填充/唯一性/顺序检查 PASS，成员见下表|
|压缩 tar→成员→安装实物|**NOT_RUN**；`run-02/failure.json` 为停止依据；无包内目标 SHA256，无 cmp exit0，不升级任何绑定行|

**先登记的正确 ar 预期。** [registration.json](../.localtools/bodhi-continuation/git-nc1-binding-20261129/verification-s390/run-02/registration.json) 在解析和运行前已 create-only 写入：`debian-binary` 必须为 `2.0\n`，控制归档与数据归档各恰好一个，分别允许 `control.tar.zst/.xz/.gz` 与 `data.tar.zst/.xz/.gz`，允许两者独立选压缩格式；重复或未知成员拒绝。没有沿用单一 xz 断言。

|实际 ar 成员|bytes|SHA-256|结论|
|---|---:|---|---|
|`debian-binary`|4|`d526eb4e878a23ef26ae190031b4efd2d58ed66789ac049ea3dbaf74c9df7402`|格式标记 MATCH|
|`control.tar.zst`|16782|`671ad7dc72d7ac691db289e2099cb6b0c601e71c137cf68df49dd2f02f4a018c`|合法压缩成员；未解码|
|`data.tar.zst`|3663679|`468ec269edca5b3c946627c1574b71c026db5ddd42e1023e26056967f4009138`|合法压缩成员；未解码|

**失败、停止与安全检查的实际覆盖。** [verify-members.py](../.localtools/bodhi-continuation/git-nc1-binding-20261129/verification-s390/run-02/verify-members.py) 新源码经过 AST 语法检查，实际运行 exit1；`launcher.json`、`launcher-result.json`、`verifier.{stdout,stderr}` 和 `failure.json` 保留原始结果。停止时间为 `2026-11-29T06:53:17.088123+00:00`，位置为脚本第328行：

```text
STAGE: unprivileged-bounded-decode
os.chown(decodedir, 65534, 65534)
OSError: [Errno 22] Invalid argument
```

我在预检中漏查了 UID/GID 映射，写入了当前环境无法满足的 65534 切换假设。失败后只读诊断确认 `/proc/self/{uid_map,gid_map}` 均为 `0 0 1`；`CapInh/CapPrm/CapEff/CapBnd/CapAmb` 全零，`NoNewPrivs=1`。该事实说明本环境的 UID 0 已无 Linux capabilities，不表示旧脚本的身份切换执行成功。本轮没有自行切换为另一种解包执行模型继续运行。

八项恶意合成归档负例（绝对路径、路径穿越、设备、FIFO、符号链接逃逸、绝对符号链接、硬链接逃逸、链接循环）均按预期拒绝，一项内部链接正例按预期接受，原件在 `safety-selftests.json`。这些是解析器自测，**不能冒充实际包的全量安全审计**。

|安全项|实际包本轮结果|
|---|---|
|数据 tar 成员路径穿越|NOT_RUN；未解码|
|绝对成员路径|NOT_RUN；未解码|
|设备/FIFO/其它特殊成员|NOT_RUN；未解码|
|符号链接/硬链接逃逸、循环、悬空|NOT_RUN；未解码|
|只解出普通数据文件、链接不落盘、0600 权限|NOT_RUN；`regular-data/` 尚未创建|
|control 的 Package/Version/Architecture|NOT_RUN；未解码 control；不把索引字段当 control 读回值|
|包内程序/maintainer scripts/安装|均未执行|

失败只创建了空 `decode-input/`，尚未复制包体给解码器；未调用 `dpkg-deb`，未使用 `tar.extract/extractall`，cmp 调用数为0。没有将任何执行失败写成 MISMATCH；MISMATCH 必须来自实际字节比较失败，本轮没有该证据。

**逐组件矩阵。** 新版 [component-matrix.json](../.localtools/bodhi-continuation/git-nc1-binding-20261129/verification-s390/run-02/component-matrix.json) 保留 S390 的41行身份与旧物理 pin，为每行增加本轮在装字节复算、NOT_RUN、停止引用和 HOLD 处置。41个在装文件全部与 S390 pin MATCH；这是在装一致性，不能补出包内成员字节。`matrix-summary.json` 的计数为已绑定0、改版未绑定1、无发行来源40；合计未绑定41，变化为0。下表给出本轮实际物理长度与 SHA256；每行的包内 bytes/SHA256/cmp 均未取得。

|规范实物|包/完整版本（本机自述）|状态|在装 bytes|在装 SHA-256|包内比对 / 消费者|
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
|`/etc/ssl/certs/ca-certificates.crt`|生成/配置数据或无包归属（沿用 S390 来源分类）|无发行来源|181489|`da5a7e5f0b4d971a62c8d43a2b8e563134e5d2738da4a599e4b30dbe360c14c4`|NOT_RUN / HOLD|
|`/etc/ca-certificates.conf`|生成/配置数据或无包归属（沿用 S390 来源分类）|无发行来源|5240|`c56a72a69170d6a4df770fcce6be3a2413fd6047617050c4d6b19e81585678e3`|NOT_RUN / HOLD|
|`/usr/share/keyrings/ubuntu-archive-keyring.gpg`|ubuntu-keyring 2023.11.28.1|无发行来源|3607|`80a36b0a6de2f69f49d2df75ef473ccde121e9e190b9ea01d20a4f63778d5c31`|NOT_RUN / HOLD|
|`/usr/local/share/ca-certificates/hatch-egress-ca.crt`|生成/配置数据或无包归属（沿用 S390 来源分类）|无发行来源|745|`865ec31fd6b78e392aae2118b91e437e69c29e7d625a63c67a12b51cb5ab580e`|NOT_RUN / HOLD|

`/usr/lib/git-core/git.real` 的在装 4,066,232 B / `eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201`、remote-http 的 773,280 B / `71cdcfbb6f04a67b021304ce5cf234dcea7abbce09daf9972fd8d6c58f51f642` 仅为物理 pin。后续仍须把包内 `usr/lib/git-core/git` 明确映射到该 git.real，并逐字节执行 cmp。`/usr/bin/git.real` 需独立登记为备用物理路径；NC1 builtin/HTTPS 别名应按 S390 `seal-context/alias-policy.json` 的固定 real/transport 目标比对，原宿主中指向 hatch-git 的 dashed 链不能被悄悄当成 NC1 目标。版权成员 `usr/share/doc/git/copyright` 与在装对应文件的比对同样未运行。

`libzstd1 1.5.5+dfsg2-2build1.1+hatch2` 仍为“改版未绑定”，需要精确改版字节的交付方认证、源码/补丁、版本与许可绑定；任何加载它的消费者 HOLD。其它 DSO、dash、env、loader 等没有认证原包；五件原件不能支持这些组件的发行绑定。CA bundle、配置、本地附加根保持单独来源/政策缺口，S385→S390 已记录的 CA 摘要变化也没有被抹掉。候选 keyring 的独立来源、指纹准入、吊销/新鲜性及信任政策均保持 **OPEN**，验证器及其 runtime 来源接受同样 OPEN。不得据包体或在装一致性宣称整体信任闭合。

**已准备但未执行的修正件。** [proposed-cap0-plan.json](../.localtools/bodhi-continuation/git-nc1-binding-20261129/verification-s390/run-02/proposed-cap0-plan.json) 与 [proposed-cap0-verifier.py](../.localtools/bodhi-continuation/git-nc1-binding-20261129/verification-s390/run-02/proposed-cap0-verifier.py) 均为 create-only 草案，后者仅检查 AST，**没有执行**。计划在另获继续授权后新建 run-03，把不受支持的 chown/setuid 换成严格验证现有能力边界（五类 capabilities 全零、NoNewPrivs=1、精确 UID/GID 映射），保留原有有界解码、完整路径/类型/链接审计、只写普通0600数据文件、逐字节 cmp 和矩阵规则；不获取任何额外权限。草案源码 pin 为 28,732 B / `bfb4aad19bf1541309fabd1467351311c20b8fe0c1840126ef8bc836f0504e21`。它不是本轮合格验证器或已完成证明。

停止依据为 [R40 原文](../.localtools/bodhi-continuation/git-nc1-binding-20261129/verification-s390/references/R40.md)：**“各项使用新证据代。任一分项失败，即停该项及依赖它的后续步骤，保全原件和失败记录；独立分项可继续。”** 因此本轮完成独立的矩阵重核和失败保全后停止，没有自动重跑 run-02 或启动 run-03。后续能力边界方案与新代执行需要明确继续授权。

**操作边界与落点。** 本轮没有取包、安装、启动 NC1/NC2、真实 C1/C2/C3 或隔离替身，没有读凭据。初始工作区探查曾发出一次 `git status --short`；这是本次证据验证不需要的操作，不作为 NC1 来源、运行资格或动态闭包证据，之后未再调用 Git。没有发出联网或取包命令；也没有把“未发出联网命令”包装成已捕获全部进程网络行为的证明。

报告实际写入项目 `tasks/s390b-result.md`。用户指定的绝对 goals 落点 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s390b-result.md` 超出开发者可写根（仅项目目录与 `/tmp`），批准策略为 never，**未写入 goals、未宣称已投递**。报告和 run-02 manifest 的最终 pin 由 `tasks/s390b-receipt.json` 外置记录；run-02 manifest 排除自身与侧车，不改旧 manifest。既有已接受字节、签署与消费者资格不变。
