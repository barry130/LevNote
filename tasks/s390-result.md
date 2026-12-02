**S390 结论：完整发行绑定链尚未成立（PARTIAL / STOPPED / `NOT_DETERMINED / GIT_HOLD`）。** 两份签名有效（以本机候选 keyring 为条件）→两个 pocket 的索引摘要/长度一致→各自唯一 Git 条目及 `.deb` 的 Filename/Size/SHA256 一致；`.deb`→包内成员→安装字节环因验证脚本格式假设错误而停止，**git.real 逐字节比较未执行，不能报告 MATCH**。独立矩阵共 41 行，全部未绑定：Git 两个 real 路径与 transport、dash、env、loader、全部所列 DSO、CA 生成数据/本地附加根及 archive keyring；其中 `libzstd1 1.5.5+dfsg2-2build1.1+hatch2` 单列“改版未绑定”。仍缺包内安全解出/比较、独立信任锚及验证器来源接受、其它组件认证原包/精确改版认证、CA 来源与信任政策，以及另批动态实际闭包。加载该 libzstd 的消费者继续 HOLD，本轮未换库、未启动 NC2。

执行者：星驰，S390；2026-11-29 UTC。授权范围为 R40(b)。先读 R40(b)、S385 缺口2、X135 第3项；三份引用原文已复制留在本证据代 `verification-s390/references/`。本次没有调用 Git、安装包、运行包中程序/maintainer scripts、访问网络或凭据；没有运行真实 C1/C2/C3 或隔离替身流程。R40(c) 动态执行仍待另签。

**原件与信任边界。** 原始 `FETCH-LOG.md` 与 `originals/` 五件保留在 `.localtools/bodhi-continuation/git-nc1-binding-20261129/`，未改写；五件长度/SHA-256 全部与 FETCH-LOG 登记一致，执行后再次核验一致。获取 URL、控制方获取方式和时间仅引用 FETCH-LOG，不冒称由 S390 获取；本代未见另外保存的 HTTP headers/redirect 收据。候选锚 `/usr/share/keyrings/ubuntu-archive-keyring.gpg` 为 3,607 B，SHA-256 `80a36b0a6de2f69f49d2df75ef473ccde121e9e190b9ea01d20a4f63778d5c31`，本机包数据库自述 `ubuntu-keyring 2023.11.28.1 all`。本代留存它的字节副本；其来源是**在装系统文件**，没有独立获取、指纹独立准入、吊销新鲜性或信任政策接受收据。因此签名密码学有效，不等于已取得独立发行信任。

**签名及时间。** 初次单独观测和 run-01 均使用 `/usr/bin/gpgv`、新建空 homedir、绝对 keyring 参数；两个 pocket 均 exit 0，状态同时含 GOODSIG 和 VALIDSIG，未见 BADSIG/ERRSIG/REVKEYSIG/EXPSIG/EXPKEYSIG。完整 signer/primary fingerprint 均为 `F6ECB3762474EDA9D21B7022871920D1991BC93C`，UID 为 `Ubuntu Archive Automatic Signing Key (2018) <ftpmaster@ubuntu.com>`；算法状态为 RSA (1)、SHA-512 (10)。验签观测于 2026-11-29 06:34 UTC 起；下列日期均来自签名或签名明文。

|pocket|签名 UTC|signed Date UTC|Valid-Until|结论|
|---|---|---|---|---|
|noble-updates|2026-11-29 03:22:31|2026-11-29 03:21:46|未提供|候选 keyring 下有效|
|noble-security|2026-11-29 03:21:43|2026-11-29 03:20:59|未提供|候选 keyring 下有效|

未提供 Valid-Until 不能解释为无限新鲜性承诺，也没有自行引入或关闭有效期政策。[原始签名状态及 stderr](../.localtools/bodhi-continuation/git-nc1-binding-20261129/verification-s390/signatures.json) 和 run-01 下两个 `*-gpgv.stdout`/`*.stderr`/`*.command.json` 保留具体 argv/env/exit，签名明文为 `*.Release`。

**索引→包。** 从验签明文的 SHA256 节取精确路径 `main/binary-amd64/Packages.xz`，核对原始压缩字节，再有界解压并同时核对未压缩 `main/binary-amd64/Packages`；四项全部 MATCH。独立解析 Debian control 段落，拒绝重复字段；每个索引恰好一条 `Package: git / Version: 1:2.43.0-1ubuntu7.4 / Architecture: amd64`，完整 epoch 没有遗漏。

|pocket/索引|bytes（登记＝实测）|SHA-256（登记＝实测）|
|---|---:|---|
|updates Packages.xz|1,500,532|`6b598fa46275694b5e09353b215f2da0883edb86a0c7c019fbe13e17bd5e96dc`|
|updates Packages|8,106,296|`afc4487656a37448218d3a043623a77634aa7f80259f539e70c9aff264f51d28`|
|security Packages.xz|1,239,012|`d1517fe061f062e701d60e4fb73e9fa4d772c4a7147e10bd412f1d7c9b5fe230`|
|security Packages|6,728,280|`c1611291b0d2e3065ad9bf8cac1f960289f77f4bd8d9377b843aed714bc18070`|

两个条目均指向 `pool/main/g/git/git_2.43.0-1ubuntu7.4_amd64.deb`，Size `3680654`，SHA256 `c79b7948ef9860c97ec74293a90178676e63368a0711c95c28a55af4edf1adab`，与已获取包完全一致；**两个 pocket 都命中**。明文完整索引、唯一条目与逐项期望/实测值保留在 [run-01](../.localtools/bodhi-continuation/git-nc1-binding-20261129/verification-s390/run-01/) 的 `noble-{updates,security}.Packages`、`*.git-entry`、`*-binding.json`。

**包内步骤失败与停止。** `verify-offline.py` run-01 exit 1，失败在第207行对 ar 成员集合的断言；脚本错误地只允许 `control.tar.xz/data.tar.xz`，实际认证包为下列合法的另一种压缩成员。这个错误属于本次验证器实现，**没有证据表明包摘要或签名有错**，也没有把它写成通过。完整失败原样保留，未修脚本重跑该分项，未继续依赖它的包内→安装字节证明。

|ar 成员|bytes|处理结果|
|---|---:|---|
|debian-binary|4|读到 `2.0` 包格式标记|
|control.tar.zst|16,782|未进入 run-01 解压/完整安全审计|
|data.tar.zst|3,663,679|未进入 run-01 解压/完整安全审计|

先前诊断性 `dpkg-deb --{ctrl,fsys}-tarfile | tar -tvf -` 仅预览列表；data 预览通过 `head -35` 截断，tar 报 `stdout: write error`，shell 因未启用 pipefail 返回0。该预览不作为完整安全审计或成员哈希证据，错误单列于 [preview-diagnostic.json](../.localtools/bodhi-continuation/git-nc1-binding-20261129/verification-s390/preview-diagnostic.json)。未执行 tar 解出、安装或维护脚本。预览显示目标成员长度，不能代替包内 SHA-256/cmp。

`git.real` 在装 pin 为 4,066,232 B / `eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201`；remote-http 在装 pin 为 773,280 B / `71cdcfbb6f04a67b021304ce5cf234dcea7abbce09daf9972fd8d6c58f51f642`。这些是**实物摘要**；本轮没有包内目标字节摘要或 cmp exit0，不能据 S385 相同 pin 宣称绑定。control Package/Version/Architecture、copyright/许可证绑定、Git aliases 对应的原包成员比较均未完成。详见 [stopped-stage.json](../.localtools/bodhi-continuation/git-nc1-binding-20261129/verification-s390/stopped-stage.json) 与 [run-01/failure.json](../.localtools/bodhi-continuation/git-nc1-binding-20261129/verification-s390/run-01/failure.json)。保留脚本中未到达的解包/比对代码不构成执行证据，也不是已合格验证器。

**逐组件来源→字节矩阵。** 这是独立分项：只读 ELF `PT_INTERP/DT_NEEDED`，不运行 ldd、loader 或待审 Git；以标准系统库目录解析候选实物，完整递归图共36个 ELF，未见未解析边。本轮没有获准动态执行，故不能把静态依赖候选冒称实际 exec/maps/late-load 全集；NSS、locale、DNS、其它模块/文件实际访问仍待另批观察。初始根为 Git real、remote-http、dash、env。执行期间另见 S388 的 launcher/alias 合同：其 form 选择 env，E 的四个 Git/builtin 别名指向同一 git.real，HTTPS 别名指向 remote-http；只读副本在 `seal-context/`，不代表接受整个 S388 封存或未知 caller。caller 仍为签署槽，没有实际文件或实物 pin；其来源审查仍 OPEN。

“发行包/版本”列均为**本机包数据库自述**，不是发行认证。按要求使用三个状态词：本轮无“已绑定”；“改版未绑定”指明改版；其余“无发行来源”在本表的精确定义为“本证据代未建立完整认证来源→当前字节关系”，并非断言上游从未发布该组件。`git.real` 通过原包路径 `/usr/lib/git-core/git` 登记包名，不按改名后的路径误查所有权。矩阵 JSON 另含原路径、realpath、链接文本、uid/gid、mode、inode/device/nlink 和原始归属查询；下表列全部41行，文件名为规范实物，除注明外库均位于 `/usr/lib/x86_64-linux-gnu/`。

|组件/规范实物|发行包/完整版本（本机自述）|状态|bytes|SHA-256|
|---|---|---|---:|---|
|`/usr/bin/dash`|dash 0.5.12-6ubuntu5|无发行来源|129784|`86d31f6fb799e91fa21bad341484564510ca287703a16e9e46c53338776f4f42`|
|`/usr/bin/env`|coreutils 9.4-3ubuntu6.3|无发行来源|48072|`886e5fa8be716b03eeda48856e0f04493f2969fc148fb7812594ffac647fa050`|
|`/usr/lib/git-core/git-remote-http`|git 1:2.43.0-1ubuntu7.4|无发行来源|773280|`71cdcfbb6f04a67b021304ce5cf234dcea7abbce09daf9972fd8d6c58f51f642`|
|`/usr/lib/git-core/git.real`|git 1:2.43.0-1ubuntu7.4|无发行来源|4066232|`eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201`|
|`ld-linux-x86-64.so.2`|libc6 2.39-0ubuntu8.12|无发行来源|236616|`5fc0940888e9d2e1a00e66d6b1a559c36364ee867683652e1074fa576952cc3f`|
|`libbrotlicommon.so.1.1.0`|libbrotli1 1.1.0-2ubuntu0.1|无发行来源|141640|`f8cd338ec62f719333abd5cba29a6e0bdb4597dfdffed000ffb868b47e02f2e9`|
|`libbrotlidec.so.1.1.0`|libbrotli1 1.1.0-2ubuntu0.1|无发行来源|51512|`d5060475e7259904af3600d01e809710305b296441815bcaa540119a66530a70`|
|`libc.so.6`|libc6 2.39-0ubuntu8.12|无发行来源|2129424|`755a371e86cc9f564ab54f66140747700fb0a103f698f659f2060f707897e09a`|
|`libcom_err.so.2.1`|libcom-err2 1.47.0-2.4~exp1ubuntu4.1|无发行来源|18504|`022943b3b11c860b049bce41342f1c2594941b7b401d95dfdf235521099fee08`|
|`libcrypto.so.3`|libssl3t64 3.0.13-0ubuntu3.16|无发行来源|5309400|`6866ed711dab8927e1bf82bf1cd30e828bdfc34f3cc1e83b1c9eb01ce6c37d9a`|
|`libcurl-gnutls.so.4.8.0`|libcurl3t64-gnutls 8.5.0-2ubuntu10.16|无发行来源|765856|`83f783be410435ef15c7f0d30de9f0d11f2fc64b9ca0567fb956ab29842214c8`|
|`libffi.so.8.1.4`|libffi8 3.4.6-1build1|无发行来源|47672|`00f593fe192f2851b8ce23b25cec2488d769beb5a8f63e8c9e563071e1075153`|
|`libgmp.so.10.5.0`|libgmp10 2:6.3.0+dfsg-2ubuntu6.1|无发行来源|534896|`0ccdfb6d6f5c039465f6d002cf7e4c072d48ac6a2cffc8dd6c748dec31592804`|
|`libgnutls.so.30.37.1`|libgnutls30t64 3.8.3-1.1ubuntu3.6|无发行来源|2065824|`ddbae2995750875c07bc218d12a062d73f8250678f54dedda7e9be5068781c98`|
|`libgssapi_krb5.so.2.2`|libgssapi-krb5-2 1.20.1-6ubuntu2.10|无发行来源|338696|`c7aa00cf51646f7c32f196d329a562bc873ff32906c9caf6554ca489dd657507`|
|`libhogweed.so.6.8`|libhogweed6t64 3.9.1-2.2build1.1|无发行来源|288920|`c3c606139d4f7776efa4dbd4a6b62e30c916b07a0cafd8c3ef173d6f093607e3`|
|`libidn2.so.0.4.0`|libidn2-0 2.3.7-2build1.1|无发行来源|133192|`6e632fd9a3125db60bbc623719bbc17b0470330321c5b1c57f1ff7190e5551ad`|
|`libk5crypto.so.3.1`|libk5crypto3 1.20.1-6ubuntu2.10|无发行来源|178648|`b37407fb2930939bf78b47267019cd201a8af1f4b6a3852249c849cf3a985798`|
|`libkeyutils.so.1.10`|libkeyutils1 1.6.3-3build1|无发行来源|22600|`f48214417757f18793ed6e180cc14ee1d6f04252a518fc7270e8ca1d0b4260fe`|
|`libkrb5.so.3.3`|libkrb5-3 1.20.1-6ubuntu2.10|无发行来源|823488|`fad617a72b5839d30143e7db03281279089def6f18788cbb0b7f86385301bf04`|
|`libkrb5support.so.0.1`|libkrb5support0 1.20.1-6ubuntu2.10|无发行来源|47904|`936bae947a838bd47676a419dfcfb036d0163249215b58ec706ec7d46b7497aa`|
|`liblber.so.2.0.200`|libldap2 2.6.10+dfsg-0ubuntu0.24.04.1|无发行来源|59888|`ddf14275b1fb70ba06510094071adcc1462e675f15ae6cdcadbf40c1dabe5a03`|
|`libldap.so.2.0.200`|libldap2 2.6.10+dfsg-0ubuntu0.24.04.1|无发行来源|372400|`a9829b999c95452eb0a34cc7b5349427b76dbf3e5d5c8672a5ca69e454c1b151`|
|`libnettle.so.8.8`|libnettle8t64 3.9.1-2.2build1.1|无发行来源|342280|`a245ed916229583d6fe0b07657b3ed945bc148c28cc08b5266295f620d2b91cc`|
|`libnghttp2.so.14.26.0`|libnghttp2-14 1.59.0-1ubuntu0.4|无发行来源|170352|`46764ab5b6ca7e353a322054f0bee45d9158a27f3e6a82a2fa4447f2ba9ba268`|
|`libp11-kit.so.0.3.1`|libp11-kit0 0.25.3-4ubuntu2.2|无发行来源|1714008|`a59efd4792d3343dedea1d26a28f5597abfe3369082deb504c4802a31b014897`|
|`libpcre2-8.so.0.11.2`|libpcre2-8-0 10.42-4ubuntu2.2|无发行来源|625344|`6075a70c30fd7216b9214ae50f2def0ce835092b034088ed9bd64c6a376c740f`|
|`libpsl.so.5.3.4`|libpsl5t64 0.21.2-1.1build1|无发行来源|75768|`ae6c5a9aecc249fc66e03c16ec6c4385d09d7e12e0ea7694bb831ab4fee8133c`|
|`libresolv.so.2`|libc6 2.39-0ubuntu8.12|无发行来源|64008|`4dcb01645dbeea5d17f28fd96a730430a808d828b3b7d6a097cfbc311501f69f`|
|`librtmp.so.1`|librtmp1 2.4+20151223.gitfa8646d.1-2build7|无发行来源|121848|`15a2a75e8c437b9c99971b5ee10278ab110beef1a56d1d9e5d6759ea140e98ac`|
|`libsasl2.so.2.0.25`|libsasl2-2 2.1.28+dfsg1-5ubuntu3.1|无发行来源|101200|`a0f410ad093236856eee59c4ff2838dc04d932ea0993400f23ed77d67d85af34`|
|`libssh.so.4.9.6`|libssh-4 0.10.6-2ubuntu0.5|无发行来源|462360|`b82bd54edb908605b8142be1a6d242df65501af0e9bb7581cc36ebf4d8a5ecfd`|
|`libtasn1.so.6.6.3`|libtasn1-6 4.19.0-3ubuntu0.24.04.2|无发行来源|88216|`59994414d0cdec4f678ef91eaaafc44b26b00bca507e4cc7978caaf79f584173`|
|`libunistring.so.5.0.0`|libunistring5 1.1-2build1.1|无发行来源|1755312|`7bcf825cd449892db5105ad2aed91dcf94a27b796426600c765720c584c54dd1`|
|`libz.so.1.3`|zlib1g 1:1.3.dfsg-3.1ubuntu2.3|无发行来源|113000|`f61677c7bdb7c2aa2a243ea781bfd16afcb361cede7b4ef76127a9d8eb9a5242`|
|`libzstd.so.1.5.5`|libzstd1 1.5.5+dfsg2-2build1.1+hatch2|改版未绑定|755864|`82f62dffa519bd76d39c2ff11eb2fff63bbb6aa5b53666392fb14d6069648172`|
|`/usr/bin/git.real`|git 1:2.43.0-1ubuntu7.4|无发行来源|4066232|`eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201`|
|`/etc/ssl/certs/ca-certificates.crt`|生成/配置数据；ca-certificates 20260816ubuntu0.24.04.2（生成器自述）|无发行来源|181489|`da5a7e5f0b4d971a62c8d43a2b8e563134e5d2738da4a599e4b30dbe360c14c4`|
|`/etc/ca-certificates.conf`|生成/配置数据；ca-certificates 20260816ubuntu0.24.04.2（生成器自述）|无发行来源|5240|`c56a72a69170d6a4df770fcce6be3a2413fd6047617050c4d6b19e81585678e3`|
|`/usr/share/keyrings/ubuntu-archive-keyring.gpg`|ubuntu-keyring 2023.11.28.1|无发行来源|3607|`80a36b0a6de2f69f49d2df75ef473ccde121e9e190b9ea01d20a4f63778d5c31`|
|`/run/hatch/cell-anchors/hatch-egress-ca.pem`|无包归属/无认证交付来源|无发行来源|745|`865ec31fd6b78e392aae2118b91e437e69c29e7d625a63c67a12b51cb5ab580e`|

矩阵机器可读原件为 [component-matrix.json](../.localtools/bodhi-continuation/git-nc1-binding-20261129/verification-s390/independent-inventory/component-matrix.json)，36节点全部 readelf 输出与逐组件 dpkg 查询原文在同目录。[matrix-postcheck.json](../.localtools/bodhi-continuation/git-nc1-binding-20261129/verification-s390/matrix-postcheck.json) 确认41行在报告准备期再次摘要一致。

`libzstd1` 的改版实物为 755,864 B / `82f62dffa519bd76d39c2ff11eb2fff63bbb6aa5b53666392fb14d6069648172`。静态链 remote-http→libcurl-gnutls→libzstd 命中该文件，C2/C3 不得获得绑定/运行资格；**任何实际加载它的消费者在取得精确改版字节的交付方认证、源码/补丁、版本和许可绑定前保持 HOLD**。Git 主程序自身的静态闭包未见 libzstd，不等于 C1 已合格；其其它缺口仍在。没有换库或 NC2 执行。

CA bundle 当前 181,489 B，SHA-256 `da5a7e5f0b4d971a62c8d43a2b8e563134e5d2738da4a599e4b30dbe360c14c4`，与 S385 的 `b9ecd62441cfa667cbb51fef73c3be135f4b27bd3ced491a2cfe4ac6c22fc12e` **不同**；成因未判定，旧证据不改写。`/usr/local/share/ca-certificates/hatch-egress-ca.crt` 为指向 `/run/hatch/cell-anchors/hatch-egress-ca.pem` 的本地附加证书链接，其认证来源/根信任未获。本轮留存公开 CA bundle、配置与附加证书副本；不把“存在于 CA 目录”认成根信任已接受，亦未证明该证书实际参与本轮 NC1 TLS（TLS未运行）。详 [CA 来源补记](../.localtools/bodhi-continuation/git-nc1-binding-20261129/verification-s390/ca-provenance-supplement.json)。

**验证器边界与后续缺项。** gpgv、Python/解码与解析器、readelf、dpkg-query、cmp 候选及诊断用 dpkg-deb/tar 的本机实物 pin 在 [verifier-tcb-pins.json](../.localtools/bodhi-continuation/git-nc1-binding-20261129/verification-s390/independent-inventory/verifier-tcb-pins.json)；cmp 只被登记为候选，本轮未执行。它们及其 runtime 的独立来源/可信验证环境没有另获接受，未用“本机自述”闭合 TCB 信任。所有 JSON 命令记录使用固定非秘密环境；没有读取凭据行、token片段或凭据摘要。

下一次如另获继续该失败分项的授权，须在新运行记录中使用经过检查、支持实际 zstd 成员的有界验证器，先完整路径/类型/链接安全审计及 control核对，再以非特权方式只解数据，执行 git/remote-http及相关成员到在装实物的SHA-256和cmp；保留本次失败。另须独立接受信任锚/TCB，对其它每个实际组件补齐其认证包或等效精确交付认证、CA生成来源/根政策，最后由另批动态观察收敛实际全集。五件原件只覆盖 Git 的候选发行包，不含 dash/env/libc/其它DSO 的对应包体，不能靠本地版本字符串补出这些绑定。

**证据位置与交付限制。** 全部新证据只创建于本代 [verification-s390](../.localtools/bodhi-continuation/git-nc1-binding-20261129/verification-s390/)，失败分项原样保留；manifest 排除自身及其校验侧车，并由项目 `tasks/s390-receipt.json` 外置 pin。请求的 goals 任务落点 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/` 超出本会话开发者指定可写根（仅项目与 `/tmp`），且批准策略为 never；本报告写入项目 `tasks/s390-result.md`，没有声称已写入 goals。控制方仍需把此报告及 receipt 投递到该任务落点。R40真实消费者资格、既有签署与产品字节均未改变。
