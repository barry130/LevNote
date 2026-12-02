**S380 提交包共11件：本报告1件、新证据9件、排除自身的manifest 1件。逐环资格：环境git/hatch-git、git.real、解释器/辅助程序/HTTPS/runtime、credential-store/PAT、生效配置的未来调用冻结、commit/push/ls-remote实际执行与三个消费者重绑，均为 NOT_DETERMINED；各环的链接/字节/权限登记、两份git.real旧pin匹配、12项默认与13项选定覆盖配置快照、argv及消费者范围登记成立。这些“成立”是具名观察，不是正式使用资格。仍缺包装器认证来源/版本/许可、发行物到实际字节的认证绑定、完整实际runtime/env/argv/属性闭包、逐片最终冻结、离线独审与Root另签；继续 GIT_HOLD / QUALIFICATION_OPEN，本包不自授放行。**

编制：星驰，S380。日期：2026-11-29。链ID：`LEVNOTE-CHECKPOINT-GIT-S380-01`。采集窗口完成：`2026-11-29T06:01:29.949569+00:00`；本报告封存检查：`2026-11-29T06:06:09.554237+00:00`。仅为barry130/LevNote待验源码检查点的按对象资格**准备提交包**。

**交付路径限制：**用户指定的goals任务报告路径是 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s380-result.md`，但本会话仅可写项目根及 `/tmp`。未写该goals路径，也未尝试绕过；本报告实际在 `/home/hatch/workspace/projects/LevNote/tasks/s380-result.md`，9件证据与manifest实际在同项目 `tasks/s380-evidence/`。有权限的收集方仍须按本manifest保持字节收录到goals；不能把本地落盘说成已交到goals。证据中的绝对原路径是出处，不是新增写域。

## 1. 裁定与历史基线

已读取 `HANDOFF.md`，没有恢复历史开发或负责人任务。已消费 `.localtools/bodhi-continuation/a7-candidate/root-ruling-r37-20261129.md` **Q1全段（原第3–5行）**、同域R2 **R2-23（原第94–95行）**、S372完整报告和X123完整复审。01件保存完整相关裁定、两份报告全文、Bodhi V6C36及promotion manifest相关行，连同原路径、行号和全文件pin。

R37允许为选定链单独补证，不要求整个A14先关闭，但本地commit和远端push同为GIT_HOLD；不放行包装器，也不改走git.real。R2-23要求链接链/权限、来源许可、runtime、argv、版本出处、生效配置和消费者闭包，经离线独审与Root另签。本用户任务额外明确允许只读Git检视，本次只在静态预检后查询配置；没有扩大到写入或正式动作。

S372/X123的 **94项93 MATCH / 1 DRIFT** 是具名历史比对结论，唯一漂移是 `/usr/bin/git`。本片pin其 `selection.json` 并重新核对本链对象，没有重跑或冒称完成全部94项新盘点；两份git.real当前仍与旧pin一致。X123 PASS接受的是S372整理、失败保全与HOLD处置，不是Git资格PASS。S372的30 PASS/1 FAIL、2904项中12项活动native差异及X123采样时点限定完整保留，不以本次局部稳定重写历史。

|原件简称（完整路径见01/07）|字节|SHA256|
|---|---:|---|
|`root-ruling-r37-20261129.md`|2,774|`20e9d743b3e82644a4f38620daec86f23a19eb5c25cec88365e5c6eb352fd777`|
|`root-ruling-r2-20261126.md`|43,885|`16a5bf398cc4341818668b6a90509fc0b40e593c24cea4de42bebb6fdc9dfc51`|
|`s372-result-full.md`|7,000|`c29e953ac15e87ee6b41d0a3fe0bc9251ddbd3724f0a21b05fdc2416280cf514`|
|`x123-result.md`|9,043|`2e0e72970c57c26600c1725baa64310756665ab62db2528bbf723f76f5023c59`|
|`session-ledger.md`|236,092|`bb7a1c6c1afc14640b2cd273ab01e830b521b29873f486b9fb232c31ff495b1a`|
|`promotion-manifest-20261126.md`|15,266|`737ff307e85009714bff7bbce85eb83b4c8918190428232e704282f98a334df8`|
|`selection.json`|335,044|`3017b44aeddc85dbc269ce4f625ebbb31cc0fc61120190ae3f1cc8a764d7d4cf`|

## 2. 调用链逐对象登记

|环/对象|实际路径、pin或元数据及出处|成立的观察|正式资格|
|---|---|---|---|
|环境git入口|`/usr/bin/git`，symlink文本 `../lib/git-core/hatch-git`；链接lstat25B，mode0777，uid/gid0/0；link-text digest及父目录/ACL见02|本次PATH解析命中该路径；链接本体与目标分开登记|NOT_DETERMINED|
|包装器目标|`/usr/lib/git-core/hatch-git`，9,768 B，SHA256 `41040e9fffe9eefc91874180433f8bded8e0324a20bf76d8969c64eb2bd75c27`；0755、0/0；完整源文本见02|不是旧4,066,232B普通Git；静态REAL及转发逻辑可核|NOT_DETERMINED：未取得包装器认证来源/版本/许可|
|包装器别名|`/usr/lib/git-core/git -> hatch-git`；`git-credential-store -> git`；`git-pack-objects`/`git-index-pack`等逐路径pin见02|dashed helper可能重新进入包装器，不能当另一套独立工具|NOT_DETERMINED|
|底层Git主路径|`/usr/lib/git-core/git.real`，4,066,232 B，SHA256 `eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201`；0755、0/0|与R2旧字节pin相同；包装器REAL指向它|NOT_DETERMINED：旧pin一致不等于认证发行/运行接受|
|底层Git另一路径|`/usr/bin/git.real`，4,066,232 B，同一完整SHA256；0755、0/0，inode/nlink另列02|两路径均匹配；不是两个独立发行来源|NOT_DETERMINED；未选择它绕过包装器|
|bash解释器|`/bin/bash`解析到`/usr/bin/bash`；1,446,024 B，SHA256 `bc5945feb8bd26203ebfafea5ce1878bb2e32cb8fb50ab7ae395cfb1e1aaaef1`；包装器shebang `/bin/bash -p`|解释器字节与本地bash包声明可查|NOT_DETERMINED|
|helper shell|`/bin/sh`解析到dash；129,784 B，SHA256 `86d31f6fb799e91fa21bad341484564510ca287703a16e9e46c53338776f4f42`；见02/09|shell候选已pin；未执行credential helper|NOT_DETERMINED：真实子进程argv未取证|
|凭据助手|单次 `-c credential.helper=store --file=/home/hatch/.git-credentials-levnote`；helper路径经包装器到git.real；03/09、05及历史V6C36|当前配置中没有持久helper；单次传参惯例有历史出处|NOT_DETERMINED：实际get/store/erase及使用授权待审|
|PAT存放|`/home/hatch/.git-credentials-levnote`，lstat为普通文件，非symlink，0600、uid0/gid65534；父权限见02|文件形态/权限观察成立；credential-store明文URL记录形态是历史配置合同|NOT_DETERMINED：未读内容，实际格式/发行者/目标/权限/有效期未知；不记录值、内容hash或认证URL|
|HTTPS传输|`git-remote-https -> git-remote-http`；后者773,280 B，SHA256 `71cdcfbb6f04a67b021304ce5cf234dcea7abbce09daf9972fd8d6c58f51f642`；02/09|本地包归属、ELF依赖及许可原文可查|NOT_DETERMINED：未连接远端，未取得实际loader/TLS/代理选择|
|runtime及辅助命令|02登记23个入口/别名/外部工具路径、36个S372静态runtime候选当前pin（36/36旧字节匹配）；09补规范路径包归属|静态ELF/解释器/共享库候选已登记；03/09有逐包版本、版权文本pin|NOT_DETERMINED：候选不是实际完整加载集|
|生效配置与环境|04默认12项；09选定单helper13项；scope/origin/顺序全保留；相关env键名见04|这次有效配置快照、hooks/属性来源已登记|NOT_DETERMINED：未来写调用的最终env/config/属性未冻结|
|argv与消费者|05的T1/T2/T3与C1/C2/C3，三者全部HOLD|范围及模板登记成立|NOT_DETERMINED：T1具体message/历史完整argv未知；无本次写动作轨迹或另签|

包装器会在一般命令前发现仓库、scrub非允许配置、隔离hook、迁移全局身份，不是普遍无写副作用的透明转发器。当前预检确认：repo配置仅允许项、无config.worktree/modules/gitlink、hooks仅普通sample、缺省global和HOME gitconfig均不存在；当前查询具名前后像无变化。将来状态变更可触发写分支，不能从本次只读窗口推定以后无副作用。

## 3. 每环来源、版本与许可证据

03保留本地dpkg/diversion/包md5资料、许可原文；09按规范路径重新查询归属，给 **37个实际包名** 的本地版本、自述来源与各自copyright全文及pin，包括Git、bash、dash、coreutils、findutils、sed、grep、libc、libcurl/GnuTLS及静态依赖候选。37是已登记本地包声明数，不能写成认证发行闭包完成数。逐对象映射见 `09.object_to_package_mapping`，无法找到owner的两个git.real与hatch-git明确空列并保留NOT_DETERMINED。

关键声明：Git包 `1:2.43.0-1ubuntu7.4` / amd64；bash `5.2.21-2ubuntu4`；dash `0.5.12-6ubuntu5`；libc6 `2.39-0ubuntu8.12`；libcurl3t64-gnutls `8.5.0-2ubuntu10.16`。版本来自本机dpkg文本，**未调用待审目标探版本**。底层real的md5均匹配本地Git原路径md5，git-remote-http也匹配，但这是本机数据库一致性，不是签名发行认证。仅搜索 `/var/cache/apt/archives/git_*.deb` 未找到缓存deb，不据此声称全机无发行物。

Git版权原件 `/usr/share/doc/git/copyright`：19,290 B，SHA256 `e7efbd67e2dac6d950e4607b541778a610561ec77562b8b0a9704a7a3fcbc39c`；GPL-2文本 `/usr/share/common-licenses/GPL-2`：18,092 B，SHA256 `8177f97513213526df2cf6184d8ff986c675afb514d4e68a404010521b880643`。03/09内嵌原文供离线阅读，另有GPL-3/LGPL/BSD/Apache等本地通用文本和各包copyright；各对象的适用范围与认证发行绑定仍NOT_DETERMINED，不能把一个总许可证套到全部组件。

包装器无本机包owner证据、无可举证版本及许可，分别记NOT_DETERMINED，**不从Git许可推定包装器许可**。PAT是访问秘密，不是软件许可授权；历史只支持其为已有credential-store文件，未查令牌值，不把文件存在写成权限有效。

**原始材料缺陷保全：**03初次owner解析把 `diversion by libc6 from/to` 两条诊断标签误收入package候选行，不是两个发行包。03原件保留；09明确排除，仅规范包名算归属。04的14项快照是多一项helper reset的未选变体；最终选定历史单helper用法以09的13项为准。没有覆盖旧输出或回写旧INPUTS。

## 4. 本机runtime与全部有效配置

本机自述 Ubuntu 24.04.5 LTS、hatch-image 0.1.46；Linux `7.0.0-44-generic` / x86_64；采集器uid/euid/gid均0，具体namespaces与父目录权限见02。未从无dockerenv/containerenv标记推断裸机，也未把采集器 `/proc/self/maps` 当Git加载映射。ELF静态解释器为 `/lib64/ld-linux-x86-64.so.2`；git.real NEEDED为libpcre2-8、libz、libc；remote-http另需libcurl-gnutls。loader配置/cache及候选pin见02，未执行ldd、受审二进制探版本、strace或真实commit/push。

有效配置全集来自三次成功只读config查询，分别12、14、13项；实际命令、exit和输出表见04/07/09。默认全集为 **system 1 + local 10 + command 1 = 12项**（详见04逐条表，含user.name/email），command项是包装器注入 `core.hookspath=/dev/null`。选定网络调用再加一项command `credential.helper=store --file=/home/hatch/.git-credentials-levnote`，总13项。未选14项变体同时有空helper reset与store helper。没有遗漏只读查询返回的配置项；当前表无需要隐藏的秘密值，采集器仍设敏感配置值脱敏保护。

来源为 `/etc/gitconfig`、`.git/config` 和包装器command注入；全局候选/不存在路径、权限pin皆登记。没有有效include/filter/core.autocrlf/core.eol/safecrlf配置项，不等于Git没有默认行为。根 `.gitattributes`：3,324 B，SHA256 `888a7b07fb555cbf945cb79ae9dce841a120610d11c773140bb1e0ddd416aa35`，全文保留 `* text=auto eol=lf`、fixtures/handoff `-text`及二进制例外；内嵌vendor属性文件也登记。旧属性注释所称Windows全局autocrlf不当作本机当前值。未暂存或重新解释任何产品字节。

相关环境只收键名，包括 `GIT_PAGER`、`GIT_SSL_CAINFO`、`SSL_CERT_FILE`、HTTP/HTTPS/ALL/NO_PROXY及小写变体、HOME/PATH/LANG/LC_ALL等；完整键集在04。未采集秘密env值。CA/代理真实选择与获签未来调用环境仍NOT_DETERMINED；不因只列键名就假定网络路径已可信。PAT只lstat，未读内容、未hash、未执行helper或认证探测。

## 5. 消费者边界与未执行模板

消费者恰为C1待验检查点commit、C2同仓库main快进push、C3同ref远端回读。唯一remote当前origin URL为 `https://github.com/barry130/LevNote.git`；CWD固定本项目。三个完整argv模板、静态子进程边、历史来源行号及未来接受条件见05，均NOT_RUN。T1 message、逐片精确成员和索引仍待Root另冻；不能将A13/A16等整个活动工作区一次性提交。历史43057c5远端回读只保历史有效，本片没有新ls-remote。

不覆盖其它仓库/remote、强推、其它分支/标签发布、正式发行或GPG/证书签署、Windows Git/GCM、CI、Go或X61工具资格。禁止把fetch refspec中的 `+` 当push授权。另签之后，也只有快进推送且远端完整SHA等于该次本地HEAD才可记已推送；结果不明记PUSH_UNCONFIRMED。本片不运行任何写Git命令。

## 6. 与A14其它缺口分账、交接独审

本包仅对应R37 Q1/R2-23这一条调用链。R2-22最终平台结构oracle、动态case/转义/去重/真实父子关系、533=8+525处置、平台/no-test/合法SKIP、JSONL守恒及校验器负例资格；capture required **和** allowed全集、完整有界解码、预算、独立内容语义与文件系统负例，继续分账。没有新capture，没有将旧151最低映射当允许全集，没有增加旧73/5369身份。

08按O1–O7列已有证据与未决项。后继需交：包装器与底层发行认证/许可；运行时/辅助/TLS闭包及真实执行身份；具体片的argv/env/config/属性和消费者冻结；不泄密的凭据保管/目标权限证明；独立离线资格审阅；最后由Root按确切对象/平台/配置/C1–C3另签。A13 X121与A16 X122仍 X_REVIEW_PASS / GIT_HOLD，A7/A17/L5/Windows/D1不在此求放行。

## 7. 写域、校验和件数

新证据均create-only，写后回读。采集窗口4,421/4,421一致；封存回读另见1项漂移，明细保留manifest，不回滚、不归因。保护检查是具名文件/元数据范围（含Git元数据、政策原件及native非vendor文件），不是全机/全A14审计；即便未来出现并发漂移，也只披露，不回滚、不按mtime归因。本片工具写入目标只有新报告与新证据目录；没有向旧工具、INPUTS、X61控制件或产品源码发出写调用。

开头执行的授权只读 `git status --short --branch`、两条 `rev-parse` 在07保护基线之前，07对此明确披露，不能用后来的前后像宣称覆盖初始包装器所有潜在副作用。随后三次配置查询在相同静态预检和具名保护条件下进行。没有执行commit/push/add/reset/checkout/fetch、credential helper、Git真实入口绕行、Go、产品测试或签署；ls-remote虽获本任务只读许可，本片未执行。初次资料检索范围过广遇到权限拒绝，未绕过；随后改用具名来源路径，未将不可读区域算成已核。

|本包证据件|字节|SHA256|
|---|---:|---|
|`tasks/s380-evidence/01-policy-and-history.md`|24,808|`3d09bcb88378247a4efa1f0ed5a8148ae160d456105b1b858c6e12b097d329bb`|
|`tasks/s380-evidence/02-chain-runtime.json`|190,418|`ed1bc8a9956c3ff77d580f3f83e05dacb92af16f5a80897d2cf40a5211656958`|
|`tasks/s380-evidence/03-source-license.json`|303,763|`c5730bf9cb6a3149995c4b4e5f942cfb11788dfde443efb684c5d5b7d3537954`|
|`tasks/s380-evidence/04-config-environment.json`|22,135|`96c3b0d4f9e19c837594d7de99d64f30063d4d883834e870e69e791b55179a34`|
|`tasks/s380-evidence/05-consumer-argv.md`|6,109|`0453073a2badc975873c68bd389276c2fe7b275edc79504edc81369a8d964b92`|
|`tasks/s380-evidence/06-collect.py`|19,516|`1249dc85179cfefc6d5c75952fe63afbe73feefdecbe6576c73599253ba44d56`|
|`tasks/s380-evidence/07-verification.json`|4,400,715|`7e2f14b26dd6eacc0c90b95724124f4e22c05b97502847055f3aa44f85f8e00c`|
|`tasks/s380-evidence/08-open-items.json`|5,666|`9a7af32999c9201a1dc8649d804f7f4b9cad2d1b86ea9d32492230cbc556f72d`|
|`tasks/s380-evidence/09-supplement.json`|782,156|`ebf2594170e9518350ef5b827e3b16f4ce1b2c327a97b638951e2618879f7d01`|

上述9件加本报告、`tasks/s380-evidence/MANIFEST.json`，合计11件。manifest记录9件证据和本报告的10个payload pin，排除自身防自指，并记录最终保护差异及交付限制；不把本报告或manifest的校验结果称为工具资格通过。manifest字节/hash由交付答复给出。本包件数不包含既有源文件、外部原件或未写入的goals副本。
