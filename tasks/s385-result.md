**新链在技术上有条件可行，但当前不可执行，继续 `GIT_HOLD / QUALIFICATION_OPEN`。缺口1：可设计不经过 hatch-git 的新对象链，主入口直用 git.real、凭据子命令用绝对路径、子进程使用受控 exec/PATH；静态可行性成立，排除包装器的实际闭包仍未证明。缺口2：Ubuntu 签名元数据→包→安装字节的离线绑定方法可行，官方目录检索可见指定 Git 包；本轮未取得签名元数据或包，尚无认证绑定，且本机 libzstd1 带 +hatch2，不能直接当成 Ubuntu 原包。缺口3：隔离取证方案可实施，但隔离权限、观察器完整性与 C1/C2/C3 实际结果均未验证，全部 NOT_RUN。缺口4：可建立不含秘密值的发行方侧记录＋具名保管方证明，仅适用于使用 PAT 的 C2/C3；现未收到证明，归属、仓库授权、权限和窗口有效性仍未知。仍缺新链实物封存、全部发行/来源绑定、另批隔离运行及结果、PAT 证明、离线独审和首片冻结后 Root 按消费者另签；本报告不是放行或取证运行令。**

编制：星驰，S385。日期：2026-11-29（UTC）。文件性质：方案与只读可行性证据。拟议新链 ID：`LEVNOTE-CHECKPOINT-GIT-S385-NC1`；它不是对 S380 链的暗中切换或续签。C1＝逐片待验源码检查点 commit，C2＝同仓库 main 正常快进 push，C3＝同一 ref 完整 SHA 回读。

**输出位置限制：**用户指定的 goals 报告位置是 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s385-result.md`。当前仅项目根与 `/tmp` 可写，approval policy 为 never；本轮可用客户端仅有受该权限限制的文件操作，无另一路 goals 写入能力。故本报告 create-only 写在 `/home/hatch/workspace/projects/LevNote/tasks/s385-result.md`；没有写入或试探写入 goals。收集方须在获权环境按最终外部摘要原字节收录，回读并提供 receipt；本地完成不等于 goals 已交付。目录的 POSIX mode 不解除 sandbox 限制。

## 1. 消费的裁定、证据等级与本轮事实

已读 `HANDOFF.md`，未恢复暂停的产品开发。已读 R38 全段、R37 全段（包括 Q1）、R2-23 完整段、S380 报告与资格包相关节点/来源/配置/argv/未决项、X130 全段；复算 S380 manifest 的全部 10 个 payload，字节数与 SHA256 全部一致。没有运行 S380 的采集器。R38/X130 所指的 a7-candidate 文件实际位于项目 `.localtools/bodhi-continuation/a7-candidate/`，未以根目录中另一份候选材料替代裁定。

裁定继承：X130 的 PASS 只接受提交包的完整性、披露与 HOLD 处置；R38 明令旧链 C1/C2/C3 均不可执行，也没有批准改走 git.real。四缺口必须在放行前闭合，不能挪入放行后债务。R2-23 要求改入口即按新对象全量重绑，R37 Q1 允许只补这条链，无须等待整个 A14。A13/A16 原 `X_REVIEW_PASS / GIT_HOLD`、A15-S1 的 X129 后续复审、A8-S1 无注册/执行许可，以及 G1–G5、X61、L5 等状态均保持原范围。

本轮实做只读事项：读取原件及元数据、复算 S380 10 载荷、读取并复算其 36 个静态 runtime 候选（36/36 MATCH）、重新核对入口/别名、密钥环/CA/拟用观察工具的文件字节；没有把 36 个候选改称实际加载全集。仅对公开 Ubuntu 归档/官方技术文档作文本检索；本机 Python 对指定 .deb 的一次 HEAD 请求遭 `URLError: [Errno 1] Operation not permitted`，无包体下载。公开目录检索结果列出 `git_2.43.0-1ubuntu7.4_amd64.deb`（页面显示 2025-10-31、约 3.5M），这是存在性线索，不是已取回或验签。当前 `/var/lib/apt/lists/` 仅见 `partial`，没有现成 Packages 链可供本轮验签。[P1]

本轮没有执行任何 Git 程序（包括 status/config/版本查询）、credential helper、strace、隔离器、gpgv、dpkg-deb、产品程序或产品测试；没有 commit/add/push/ls-remote/fetch，也没有读取、哈希、复制 PAT 文件内容或调用目标仓库 API。本轮 Python 只用作资料读取/摘要和新报告写入，不充当已获资格的来源验签器。对拟用工具只做静态文件检查，不等于其已获得取证资格。

## 2. 缺口1：NC1 新链定义与包装器排除

### 2.1 逐环构成

本节是未来另签后的目标结构，**图内的新目录、别名、配置与 launcher 尚未创建**。主 Git 入口固定为实际文件 `/usr/lib/git-core/git.real`。设 `E=/opt/levnote-checkpoint-git-s385/exec` 为拟议只读执行目录；不重写现有 `/usr/bin/git`、`/usr/lib/git-core/git` 或它们的链接。E 的创建权限、目录实物、链接文本、父目录权限/ACL、所有者与封存摘要须另外补交，不能把下列“目标摘要”当成已存在的 E 的 pin。

```text
获准调用者（代码/版本/权限/实际启动 argv 也须具名）
  └─ /usr/bin/env -i <完整非秘密 env 白名单>       [可选固定 launcher；若使用即纳入链]
       └─ /usr/lib/git-core/git.real <公共选项> <C1|C2|C3>
            ├─ 内置 commit / push / ls-remote
            ├─ 子 Git：E/git -> /usr/lib/git-core/git.real
            │    └─ 必要的内置 pack-objects / index-pack / send-pack 等
            ├─ 若请求 dashed 形式：E/git-<已准许内置命令> -> git.real
            ├─ C2/C3：https -> E/git-remote-https
            │    └─ /usr/lib/git-core/git-remote-http -> libcurl/GnuTLS/实际依赖
            └─ C2/C3：/bin/sh（dash）解释下面的绝对路径 helper 字符串
                 └─ /usr/lib/git-core/git.real credential-store --file=<获签路径> <operation>
                      └─ 内置 credential-store；不找 git-credential-store 符号链接
每个 ELF 分支：内核按 PT_INTERP 启动 /lib64/ld-linux-x86-64.so.2
               -> 实际映射的 DSO、NSS/locale/信任数据（分别记账）
```

为什么还要 E：上游 v2.43.0 `exec-cmd.c` 的子 Git 准备逻辑使用命令名 `git`，并把 exec path 放到 PATH 前面；仅改变最外层入口，不能排除后续子进程命中原来的 `git -> hatch-git`。NC1 同时将 `GIT_EXEC_PATH=E`、`PATH=E`，E 中至少有指向固定 real 的 `git`，以及指向固定 remote-http 的 `git-remote-https`；对可能的 dashed 内置入口逐项列白名单、建新别名。缺项直接失败，禁止回退到原 git-core 或 `/usr/bin`。[P2] 上游源文只能证明设计动机，Ubuntu 补丁和本机实际行为仍需发行绑定与动态证据，不可据此直接宣告包装器已被排除。

E 中别名的 link-text digest、解析目标 digest、权限和实际 exec 路径都要记录。建议初始允许 `git`、`git-pack-objects`、`git-index-pack`、`git-send-pack`；按已审源码核实最小集，动态出现的新命令先停止并另建证据代，而非自动扩白。`git-upload-pack`、`git-receive-pack` 和 `git-http-backend` 只属于隔离假远端的 server 域，不能凭它们在测试中出现就扩成生产消费者。不得提供指向原包装器的“便利链接”。脚本/Python 工具若只属于准备或观察，须分列，不放进生产 PATH。

### 2.2 凭据助手的确定性写法与副作用

C2/C3 拟议覆盖顺序（每个 `-c` 后的值均为单个 argv 元素）：

```text
-c credential.helper=
-c credential.useHttpPath=true
-c "credential.helper=/usr/lib/git-core/git.real credential-store --file=/home/hatch/.git-credentials-levnote"
```

Git 的 helper 规则允许绝对路径命令，操作名由 Git 追加；空 helper 先清掉继承列表。这一值期望经 `/bin/sh -c ...` 启动绝对路径 real，随后其内置 credential-store 处理 `get`、`store` 或 `erase`；绝不写 `store --file=...`、`git credential-store ...` 或 `/usr/lib/git-core/git-credential-store ...`。[P3] 完整 shell argv、Git 追加的 operation 及成功/失败路径均留待隔离日志确认。C1 清空 helper 列表且禁止提示，不需要 PAT 证明。

**已知副作用必须另签：**直接使用 credential-store 的成功认证可能触发 `store`，失败可能触发 `erase`，从而写凭据文件；C3 的 Git 用途虽是回读，也不能据此称整条调用链无写副作用。NC1 保留这套原生语义，要求保管方与 Root 明确接受其写入/锁文件/权限行为；隔离实验必须用假文件覆盖成功与失败分支。不接受凭据改写时，另提 NC1-R：公开、固定源码的 get-only helper adapter，对 store/erase 明确 no-op，仍以绝对 real 执行 get；其源码/许可/代码摘要/argv 及失败反馈须另审另跑，不能在 NC1 结果上临时换一段 shell。

`credential.useHttpPath=true` 用于限制匹配上下文，但可能与现有只有 host 的存储项不兼容；由保管方仅证明可按该仓库上下文匹配，不向本代理展示存储行。若无法匹配即 HOLD，不降为跨仓库 host 级匹配、不转用默认凭据文件，也不在本轮迁移或重写秘密。helper 的 get 结果只能走进程管道，不进入 argv/env/收据。

### 2.3 包装器处置结论

在上述目标结构中没有设计上必须调用 hatch-git 的环。当前实际别名仍是：`/usr/bin/git -> ../lib/git-core/hatch-git`、`/usr/lib/git-core/git -> hatch-git`、`git-credential-store/git-pack-objects/git-index-pack -> git`。如果任一实际 exec/脚本解释器/递归 Git 最终解析到 hatch-git，或原 git-core 被重新加入 PATH，NC1 的排除证明失败，立即停止；不能说“只重入一下无害”。可选处置仅为：新证据代修复并重新取证，或恢复申请原包装器精确摘要的来源/版本/许可证明并重新独审。旧链缺口1不会因本设计而记为 CLOSED。

去掉包装器也去掉其 hook 隔离、配置清理和全局身份迁移，不继承其“安全处理已发生”的假设。NC1 用明确冻结的配置与拒绝规则替代；不能静默抄用包装器代码、假定其迁移后的身份或恢复历史全局 helper。

## 3. NC1 的配置、环境、argv 与逐环 pin

### 3.1 共同配置和环境合同（拟议，未生效）

- 通过空白环境启动，所有允许的 env 键和值逐字节冻结；禁止按当前宿主环境透传。固定 `GIT_EXEC_PATH=E`、`PATH=E`、封存空 HOME/XDG 目录、`GIT_CONFIG_NOSYSTEM=1`、`GIT_CONFIG_GLOBAL=/dev/null`、`GIT_TERMINAL_PROMPT=0`、`GCM_INTERACTIVE=never`、`LC_ALL=C`、`TZ=UTC`。C1 的 author/committer 身份、日期及编码须另冻，不能由本报告替人指定。调用者若可直接 execve 并提供完整 env，可省略 env 程序，但这构成待明示的 launcher 变体。
- 不继承 `GIT_CONFIG_PARAMETERS`、`GIT_CONFIG_COUNT/KEY_*/VALUE_*`、GIT_DIR/WORK_TREE/INDEX_FILE/OBJECT_DIRECTORY/ALTERNATE_OBJECT_DIRECTORIES、GIT_NAMESPACE、GIT_SSH*、GIT_PROXY_COMMAND、GIT_EXTERNAL_DIFF、GIT_ASKPASS、SSH_ASKPASS、LD_PRELOAD/LD_AUDIT/LD_LIBRARY_PATH、PYTHONPATH、BASH_ENV/ENV、TRACE/DEBUG 变量。与 index/worktree 相关的覆盖若首片确有必要，必须作为具名新合同单列，不可悄悄继承。
- 不继承所有大小写 HTTP/HTTPS/ALL/NO_PROXY、GIT_SSL_*、CURL_CA_BUNDLE、SSL_CERT_*。NC1 选择**直连、无代理**，冻结 `http.proxy=`，禁止 URL/remote 特定 proxy、redirect、extraHeader、URL rewrite、remote helper/SSH 覆盖。若实际环境必须用企业代理，另成 NC-P 链，补代理来源、信任与回环代理实验；不能把本方案的直连证明拿去覆盖代理。
- 以每次 command scope 固定 `core.hooksPath=<封存空目录>`、`core.fsmonitor=false`、`gc.auto=0`、`maintenance.auto=false`、`commit.gpgSign=false`、`push.gpgSign=false`、`fetch.recurseSubmodules=false`、`push.recurseSubmodules=no`；禁止 signer、editor、外部 filter/textconv/diff/fsmonitor、hooks、递归子模块、自动维护产生未登记程序。C1 用 `-F`，无需 editor。仅网络消费者允许 `protocol.https.allow=always`，其余协议默认 `protocol.allow=never`。file 协议只在本地 fixture 变体允许。
- 系统/global 被关闭仍不足以关闭 local 配置。首片前须静态检查 `.git/config`、config.worktree、commondir/worktrees、include/includeIf、attributes 路径、alternates、replace/grafts、子模块与 remote 定义；对本地有效配置建立白名单并逐项保留 scope/origin/顺序。任何额外或隐藏 include/URL 特例、credential 特例均拒绝启动，不能假定普通 `-c http.proxy=` 会覆盖所有更具体匹配。原 12/13 项是旧链快照，**不等于 NC1 配置**。
- 显式 `http.sslVerify=true`、`http.followRedirects=false`、`http.sslCAInfo=/etc/ssl/certs/ca-certificates.crt`、`http.sslCAPath=<封存空 CA 目录>`。现 CA bundle 仅有静态 pin，其根成员/本地附加根/生成来源与信任政策另审；不能因文件存在就信任任何其中根。若换成经认证 CA 集生成的私有 bundle，必须更新路径/pin、重跑 TLS 变体并另签。

上述不是可直接复制执行的完整 env/argv；尖括号字段、新目录和首片身份尚未提供。最终冻结件须给出 argv 的 JSON 数组、env 的完整映射（不含秘密）、cwd、umask、uid/gid/groups、namespaces、rlimits、文件 view 与退出规则。调用者、env launcher 和解释器也在来源/许可/实际执行审查内，不得拿“直接调用”把父启动环藏掉。

### 3.2 三消费者模板与消费者范围变化

设公共数组 `G=[/usr/lib/git-core/git.real,--no-pager,--no-replace-objects,逐项冻结的-c参数]`。下列仅为分开的 argv 数组模板，**不是本轮运行命令**：

```json
{
  "C1_tail": ["commit", "--no-gpg-sign", "--cleanup=verbatim", "-F", "<封存提交正文文件>"],
  "C2_tail": ["push", "--porcelain", "--recurse-submodules=no", "https://github.com/barry130/LevNote.git", "<C1_RESULT_FULL_OID>:refs/heads/main"],
  "C3_tail": ["ls-remote", "--exit-code", "--refs", "https://github.com/barry130/LevNote.git", "refs/heads/main"]
}
```

网络模板另加 §2.2 的 reset＋绝对 helper，C1 只有 reset。C2 显式完整源 OID，C3 精确一个 ref；不存在 `+`、force、mirror、其它仓库/分支/标签。显式 URL 取代旧模板的 origin 名称，避免 pushurl 漂移，但 URL rewrite、redirect 和具体匹配配置仍须拒绝/核验。这是新 argv 合同，不能借旧 T1/T2/T3 的留存自动通过。

C1 只提交事前冻结的索引；`add`、构造索引、write-tree、fetch、merge/rebase 都不在 C1/C2/C3 授权中。若还没有可用的合格索引，须另呈“索引准备”消费者和权限；不能以再呈要求含索引 blob 为由暗中获准暂存。C2 不知本地/远端祖先关系或非快进即停止，由 Root 决定是否另排读取/整合，不自动 fetch。C3 必须取得与 C2 源 OID 相同的完整 SHA；无结果、超时或不一致统一不得记“已推送”。

### 3.3 关键实际文件 pin（本轮只读重核）

下表字节摘要指文件内容；链接本体的文本、lstat、真实路径、inode/device/nlink、父权限与 ACL 须在新链实物封存时逐个冻结。现 Git core 父目录 `/usr`、`/usr/lib`、`/usr/lib/git-core` 都为 root:root/0755；这是本时点观察，不是不可变保证。两份 real 不能算两个独立发行来源。

|环|实际文件/目标|字节|SHA256|资格含义|
|---|---|---:|---|---|
|主程序/内置 helper/子 Git 目标|`/usr/lib/git-core/git.real`|4066232|`eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201`|与 S380 匹配；发行绑定未获|
|备用路径，未选为主入口|`/usr/bin/git.real`|4066232|`eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201`|不自动成为另一路合格链|
|HTTPS transport|`/usr/lib/git-core/git-remote-http`|773280|`71cdcfbb6f04a67b021304ce5cf234dcea7abbce09daf9972fd8d6c58f51f642`|E 的 https 别名拟指向它|
|helper shell|`/bin/sh -> dash`，规范路径 `/usr/bin/dash`|129784|`86d31f6fb799e91fa21bad341484564510ca287703a16e9e46c53338776f4f42`|dash 包自述 0.5.12-6ubuntu5；需发行绑定|
|可选 env launcher|`/usr/bin/env`|48072|`886e5fa8be716b03eeda48856e0f04493f2969fc148fb7812594ffac647fa050`|若使用即须绑定 coreutils 发行|
|ELF loader|`/lib64/ld-linux-x86-64.so.2`|236616|`5fc0940888e9d2e1a00e66d6b1a559c36364ee867683652e1074fa576952cc3f`|链接目标/实际加载待新封存|
|libcurl/GnuTLS|`/lib/x86_64-linux-gnu/libcurl-gnutls.so.4`|765856|`83f783be410435ef15c7f0d30de9f0d11f2fc64b9ca0567fb956ab29842214c8`|NEEDED/late-load 实际集合待取证|
|自定义来源风险|`/lib/x86_64-linux-gnu/libzstd.so.1`|755864|`82f62dffa519bd76d39c2ff11eb2fff63bbb6aa5b53666392fb14d6069648172`|本机包 `1.5.5+dfsg2-2build1.1+hatch2`，非已认证 Ubuntu 原包|
|现 CA bundle|`/etc/ssl/certs/ca-certificates.crt`|181489|`b9ecd62441cfa667cbb51fef73c3be135f4b27bd3ced491a2cfe4ac6c22fc12e`|当前 pin，不是根信任接受|
|归档 keyring 候选|`/usr/share/keyrings/ubuntu-archive-keyring.gpg`|3607|`80a36b0a6de2f69f49d2df75ef473ccde121e9e190b9ea01d20a4f63778d5c31`|本机 ubuntu-keyring 自述 2023.11.28.1；信任锚另核|
|明确排除的包装器|`/usr/lib/git-core/hatch-git`|9768|`41040e9fffe9eefc91874180433f8bded8e0324a20bf76d8969c64eb2bd75c27`|不能执行；不能用 Git GPL 代证许可|

Git 主文件静态 PT_INTERP 为上述 loader，直接 NEEDED 为 pcre2-8、z、c；remote-http 另有 libcurl-gnutls。完整 S380 候选重核见附录 A，仍只称候选。bash、包装器用的 sed/find/mv 等不会因旧表出现就自动进入 NC1；若新链实际出现它们须解释并补证。反之未列出的 NSS、证书模块或 locale 资源若实际被读取/映射，也必须新增登记，不能用“36/36 MATCH”掩盖。

## 4. 缺口2：离线发行字节绑定方案

### 4.1 认证模型和现阶段可行性

Ubuntu/Debian 常规做法是签名 Release/InRelease 认证索引，再由索引摘要认证 .deb；**不是假定每个 .deb 都有单独发行方签名**。用户要求的“签名 .deb”在本方案落实为以下完整可离线验证链：[P4]

```text
独立核准的 Ubuntu archive 公钥指纹/信任政策
 -> keyring（文件 pin，签名者 fingerprint 与来源收据）
 -> InRelease 或 Release + Release.gpg（验签）
 -> Release 的 SHA256 + Size + 精确路径绑定 Packages.xz
 -> 解码后的 Packages 中唯一匹配的 Package/Version/Architecture 条目
 -> 该条目的 Filename/Size/SHA256 绑定 .deb
 -> .deb 的 control + data 归档（不安装、不跑 maintainer scripts）
 -> 包内目标文件字节 -> SHA256 + cmp 与安装实际文件逐字节比对
```

指定包目标是 `Package: git`、`Version: 1:2.43.0-1ubuntu7.4`、`Architecture: amd64`。归档文件名通常不带 epoch `1:`，检索命中的是 `git_2.43.0-1ubuntu7.4_amd64.deb`；不得把文件名的无 epoch 当成版本不符。官方 pool 目录存在性线索可支持后续尝试取回，但本轮没有认证的 Size/SHA256、签名验证结果或包内文件，不宣告二进制比对已通过。

### 4.2 后续完整步骤与通过条件（均未运行）

1. **先锁信任锚和验证器。**由来源负责人给出 Ubuntu archive 公钥完整 fingerprint 的独立可信渠道、批准者、keyring 取得时间/原始字节、有效/吊销策略。现 keyring 只作为候选，不能“用本机自述证明本机可信”。验签器 gpgv、解码器、dpkg-deb/tar、比较器及其 runtime 亦需来源接受或使用另一个已获准的离线验证环境；不执行待审 Git 来证明自身版本。
2. **在获准取回阶段保留原件。**按 noble 的对应 pocket/时间点取得 InRelease 或 Release/Release.gpg、Release 指定的 `main/binary-amd64/Packages.xz`、以及条目精确指向的 Git .deb；同时保留 URL、UTC、HTTP 头、重定向链和原始字节。只取包与元数据，不安装、不运行包中二进制。若当前索引已不含旧版，使用保留该版本的 Ubuntu 签名历史快照/受认证存档，连同同一时期索引取得；不能拿今天的 Release 配一份未经绑定的旧 Packages。
3. **离线验签。**在空 GnuPG homedir 中，用指定 keyring 验证 `Release.gpg Release`；或验证并提取 InRelease 的签名明文。示意 `gpgv --homedir <空目录> --keyring <已核keyring> --status-fd 1 Release.gpg Release`，必须 exit0、VALIDSIG 指纹在准入集合，且保留签名原件与状态输出。拒绝未知签名、算法/密钥不符合政策、被吊销或内容不一致；不能用 HTTPS 200 替代。记录 signed Date/Valid-Until（若存在）及审核时刻；历史过期元数据只支持经过单独接受的历史来源证明，不自动支持当前新鲜性，不静默关闭有效期检查。
4. **绑定索引。**从已验签明文的 SHA256 节解析精确 Packages 路径、长度、摘要，先校验下载的压缩字节，再有界解码；若 Release 同时含未压缩索引摘要也核对。禁止从网页或 dpkg 数据库补写摘要。对 Packages 段落使用 Debian control 格式解析，确认唯一/一致的 git、完整 epoch 版本、amd64、Filename、Size、SHA256；重名冲突、超预算或解析歧义即失败。
5. **绑定包。**先核 .deb 的 Size 与 SHA256，然后只读列出包格式/control/归档路径，复核 control 中 Package/Version/Architecture 与条目完全相同；与发行索引不一致即失败。解包器在无网络、非特权、空目录中处理，先拒绝绝对路径、`..`、逃逸 symlink/hardlink，再按档案实际成员/硬链接关系解出文件。`dpkg-deb --extract <deb> <新目录>`只作为未来已审命令示例，不执行安装、postinst、triggers、diversion 或 apt 操作。
6. **映射安装文件，不按新名字查包。**包内目标预计是 `usr/bin/git` 及/或 `usr/lib/git-core/git`；以实际归档成员为准。把这些发行字节与 `/usr/lib/git-core/git.real` 和 `/usr/bin/git.real` 分别比较；`cmp -- <extracted-git> <installed-real>` 必须 exit0，长度一致、各自 SHA256 一致。预期安装 pin 为 `eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201`，若包内不匹配则认证绑定失败，不能用本机 diversion/MD5 解释成通过。包内 md5sums 可补充检查，但安全绑定依赖签名链与 SHA256/逐字节比较，不能只做 MD5。
7. **扩展到所有被选发行组件。**对 remote-http、dash、env（若选）、loader、每个实际 DSO/模块逐个执行相同流程，给出“实际规范路径→包名/完整版本/架构→签名索引→deb SHA256→包内成员→实物 SHA256/字节比较”的矩阵。版权/许可证/例外与安装包内相应文件一起绑定；不把 Git GPL 套到全部组件。配置、CA、NSS 数据和生成物另外给出来源/生成规则及信任接受。任何一个实际使用环未绑定，只能报告局部 MATCH，不能宣布整个链完成。
8. **形成可离线重放的证据包。**包含全部原始签名、索引、包或获准存档引用及原始字节、密钥来源、验证器 pin、解析规则/源码、命令 argv/env/exit/log、逐文件矩阵和排除自身的 manifest。独审不需联网、不需 PAT、不执行待审 Git，即可重算各环来源与字节。包体/原始日志体积不能成为只留网页截图的理由。

### 4.3 必须显式保留的发行障碍

本轮读 `/var/lib/dpkg/status` 与 S380 09 的结果相符：`libzstd1` 自述 `1.5.5+dfsg2-2build1.1+hatch2`。它作为 HTTPS runtime 候选不能被标成 Ubuntu 官方同版本已经存在；`+hatch2` 也不直接证明恶意或运行中必定加载。后续先以实际动态集确定它是否属于每个消费者，再对使用它的消费者选择以下二者之一：

- **NC1 原样字节路线：**取得该精确 libzstd 构建的交付方认证、源码/补丁、版本、许可及来源到当前 SHA256 的绑定，满足 R38 所允许的等效认证证明；没有这些就保持该消费者 HOLD。
- **另成 NC2 的纯发行物路线：**在新私有 runtime/隔离镜像中选择可认证的 Ubuntu zstd 及所需兼容闭包，明确替换成员、loader 查找策略与目录/库 pin；不安装到当前系统、不覆盖原库。保留主 real 绝对入口需明确镜像/挂载 view，不能只偷偷设置 LD_LIBRARY_PATH。由 Root 先准入新运行模型，整链重新封存/动态取证/独审，不能把 NC1 日志直接转记 NC2。

类似地，CA bundle 是生成/可扩展数据，不是凭 Git 的 .deb 可认证的二进制成员；归档 keyring 的本机存在也不是独立信任根。当前没有证明其它全部 runtime 版本均可从 Ubuntu 取回。C1 若实际不使用定制库，可按自身闭包单独审；C2/C3 不得因此搭便车。

## 5. 缺口3：先报批的隔离动态取证方案

### 5.1 安全边界、取证工具和启动条件

这是另呈运行计划的内容，不是本轮执行记录。运行者需另获“只在新隔离域作合成 Git 写入/假远端交互”的明确许可，并先封存隔离器、观察器、server、生成器、fixture、解析器和版本/源码/许可；本报告不授予该许可。隔离器存在不代表 user namespace、ptrace、mount、cgroup 或 loopback 权限已被允许，本轮没有试跑；若宿主不支持，转到经另审的断网 VM，不降级到真实工作区裸跑。

1. 使用独立 mount/user/pid/net namespace 或等效断网 VM，非特权运行，移除宿主网络、HOME、SSH/GPG/agent socket、桌面钥匙串和真实凭据挂载。私有 proc 只暴露隔离 PID；net namespace 仅 lo，路由/防火墙无外部出口、无宿主代理 socket，DNS 不可外发。先验证只能连接批准 loopback 端点，再运行 Git。隔离控制/内核/容器镜像 pin 与权限检查单独列入观察 TCB。
2. **不复制真实待推片或真实仓库 .git。**从公开、极小、无秘密的合成文本生成 repo 与 bare remote，两个有明确祖先关系的提交及独立分歧 fixture；需要贴近工作负载时仅复制公开的属性规则或生成等价路径/大小，不复制生产 blob/OID/refs、alternates、hooks 或配置。fixture Git 写命令本身也是后续获准实验的一部分，不在本轮执行。
3. 镜像内可将 Git 主程序和依赖放在与拟议生产链相同的绝对路径；E 是新只读目录，旧包装器及其别名不进入可执行 view。若为保留原目录做只读 bind，须逐文件白名单并屏蔽 hatch-git/包装器入口，不挂整个宿主 `/usr/lib/git-core`。镜像构成要说明每个 namespace 路径所对应的宿主输入 pin，避免“同路径”掩盖不同文件。
4. 凭据路径在私有 root 内用只含 `S385_DUMMY_NOT_A_TOKEN` 等明确非令牌测试字串的假文件占位，0600；不 bind 真实 `/home/hatch/.git-credentials-levnote`，也不挂整个宿主 HOME。Git 看到的绝对路径可以一致，来源必须标成 dummy。所有日志允许的 auth 数据均是合成值；真实 PAT 永不进入隔离域，不用真实令牌 hash 充当标识。
5. 服务端分域：本地 bare 后端；HTTPS fixture 用固定 Python TLS gateway（源码和 runtime 另 pin）转发 smart HTTP 到固定 `/usr/lib/git-core/git-http-backend`，后端只可访问合成 bare 库。gateway 发 401 Basic challenge 强制触发 dummy helper，校验假值后授予实验写入；禁止匿名成功掩盖 helper 未运行。测试证书仅有私有测试 CA，主机名用 `git.s385.invalid`，在私有 hosts 指向 loopback；不使用 github.com 域、不依赖公网 DNS。server 侧 pack/receive/upload 过程单独标识，不能误算成 client 的程序集合。

本轮静态可见 strace、bwrap、unshare、gpgv、dpkg-deb 与 Python；它们未经本任务执行/资格接受。`git-http-backend` 也仅已读取字节，不是已验运行后端。关键工具 pin 见附录 B；后继必须补其发行/许可/依赖与 tracer 的不漏进程/不截断负例自检。

### 5.2 分层实验矩阵与每项判定

|组/消费者|合成场景|要采的结论|不能外推的结论|
|---|---|---|---|
|F1 / C1|合成 staged 索引、固定 message/身份/时间、与生产同选项；小/足量对象两种固定 fixture|commit 实际程序/argv/loader/映射、hook/filter/signer/maintenance 排除、仅 fixture 对象/refs 写入|真实首片 blob/属性转换/正文已正确；所有可能输入的完整闭包|
|F2 / C2|`file://` 到独立 bare，正常快进/非快进拒绝；仅在此 fixture 准许 file 协议|本地 pack/send/receive 路径及 FF 退出合同|HTTPS、TLS、proxy、CA、网络 credential 均未覆盖|
|F3 / C3|同 bare 精确 main 回读与缺失 ref 负例|输出解析、完整 OID 对照、缺失/错误退出不记已推送|GitHub 认证、HTTPS、目标仓库存在性|
|H1 / C2|loopback HTTPS smart receive，401→dummy get→快进成功→store；分歧拒绝、认证失败→erase|真实 remote-http、shell/helper 操作和 argv；TLS 正向验证、CA 文件选择、client pack 与 server 边界|真实 PAT 权限/效期、GitHub 端策略、真实公网链/代理|
|H2 / C3|相同 HTTPS fixture，401→get→指定 ref 回读；缺失 ref/认证失败/连接中断|C3 自身闭包；不能从 H1 推断相同；失败及 helper 副作用证据|真实远端 SHA、真实授权、网络可达性|
|H3 / C2/C3|仅在隔离域：错误 CA、过期/错误主机名证书、重定向、错误凭据 host/path、意外 helper/exec 缺项|TLS/redirect/匹配/封闭 PATH 的 fail-closed；错误不被静默降级；没有访问包装器|生产服务器证书链与将来更新可用性|
|P1 / C2/C3|注入指向 loopback 陷阱的宿主 proxy/CA env，由最终 launcher 的白名单丢弃；监测陷阱及全部 connect|NC1 无代理环境构造确实生效；实际 connect 仅 loopback server，CA 正是冻结测试 bundle|任何生产代理路径已合格|
|P2（可选另链）|显式回环 CONNECT proxy、认证/错误隧道/独立代理 CA 负例|只为另提 NC-P 的实现与观察器做验证|不计 NC1 正式闭包，不把本地 proxy 当生产 proxy|

file:// 会引入生产 HTTPS 不使用的本地后端，H 组才覆盖 client TLS/helper。H 组的测试 CA、目标 hostname/port、dummy credential、repo 与负载大小均与生产不同，必须逐字段列差异。C2/C3 若未产生 401 或 get，H 组不算 helper 证据；若缺少 store/erase 分支，也不能宣称 credential-store 全操作已验证。成功与失败实验保留原始退出、日志，不通过删掉失败日志造出“全绿”。

### 5.3 观察方法、exec/loader 记账与证据结构

主采集采用经资格核验的 strace，完整跟随 fork/vfork/clone/execve/execveat，记录退出/信号、时间、PID/PPID、cwd、文件与网络调用。示意参数：`-ff -ttt -T -v -s 65535 -yy -e trace=%process,%file,%memory,%network -o <新目录>/trace`，之后才是该次绝对主入口与 argv。此处只给语义设计，后继须按实际 strace 版本核对选项；启动前限制 argv/env/path 总长度到可无截断观测的已审预算。任何丢失 child、pid 对不上、截断、日志缺页/超预算、观察器异常终止，均判为证据不完整，不仅看 Git exit0。[P5]

不能把 `execve` 列表、`ldd`、NEEDED 或一次 `/proc/self/maps` 当动态闭包。所需记录具体是：

- 每个 exec 事件：原始 syscall 路径与 argv、文件实际 inode/device/规范路径/摘要、解释器链、该子进程 cwd/env（只允许预先声明的无秘密映射）、退出和父子关系。对 shell 内置动作与 shebang/ELF 内核加载也做分层解释；没有独立 exec 的 loader 不能从表里消失。
- 对每个 ELF，保存静态 PT_INTERP 与其实际文件 pin；结合带 FD 路径的 open/mmap/mprotect 事件区分“探查失败”“读过的数据”“映射的 DSO/代码”。loader 早于用户态 syscall 的映射须补 exec 事件时进程 maps/exe 证据。不能仅靠异步轮询短命进程作完整保证。
- 若 strace 本身无法提供无遗漏的 exec 停点快照，另呈一个**单一 ptrace observer**：在 PTRACE_EVENT_EXEC 停点采 `/proc/<pid>/exe`、maps、auxv/AT_BASE，再跟踪 syscall 与 late-load；其代码/版本/正确性负例须先获准。不得让两个 ptrace tracer 同时抢同一 tracee。也可用经核准等效机制；没有可用完整观察器就保持该项 OPEN。LD_DEBUG 仅作为另一次诊断运行，不能把加了诊断 env 的运行冒作生产 env 原样证据。
- 记录 loader/cache/ld.so.conf、实际读取的 NSS/resolv/hosts、locale、crypto policy、信任目录/文件及可能 dlopen 的库。读过不等于加载，未在该固定场景触发不等于永远不会加载。把 vDSO 等内核映射标成内核对象，不伪造磁盘文件摘要；内核/namespace 环境另冻。
- client/server/observer/fixture-provisioner 四域各有独立 PID 集与文件 pin，不把服务端依赖算进生产 client，也不把观察器扩大的依赖当 Git 实际依赖。link-text 与目标字节都要核，特别断言无任何 exec 最终落到 hatch-git 摘要。
- HTTPS 保存实际 socket sockaddr/connect、HTTP/TLS 后端选择的非秘密诊断、CA 文件/目录读取、握手成功与错误因果、fixture gateway 记录和证书链；proxy env/config 的有效结果与 connect 一起证明选择。原始网络字节仅限已确认全部为合成内容的隔离运行，不在真实生产 PAT 会话中重用广泛 syscall/HTTP 调试记录。

每次运行分别产出 `run.json`（消费者/变体/输入pin/实际argv/env/cwd/权限/退出）、原始 trace、原始 stdout/stderr、`exec-ledger.jsonl`、`loads.jsonl`、`file-reads.jsonl`、`network.jsonl`、配置/属性快照、输出对象/refs 对照、before/after 元数据差异与预算/守恒检查。所有派生行必须指回原始日志偏移；原始→派生→manifest 可离线重算，按运行独立封存，不把不同场景的集合拼成“一次生产实际集合”。在日志解析器上安排漏 child、argv 截断、错 link target、晚加载、意外网络、观察器失败等负例。

### 5.4 实验可迁移的边界与生产再呈

可迁移的是：同一二进制/loader/runtime pin、同一绝对路径分派及 helper 形式、同一安全配置与无秘密 env 下，在明确场景中的 client 调用/加载证据与失败处理。迁移前须给出字段逐项等价表，证明只改变已列的 repo fixture、OID、dummy credential、loopback hostname/port、测试 CA 等参数；对对象规模、属性/filter、protocol negotiation、压缩与 auth 触发差异作单独评估。输入变化触发新的程序/依赖可能性时，补合成覆盖或保留缺口，不能无条件外推。

不可迁移的是：真实待推片成员/索引/属性转换、真实仓库当前祖先关系及 SHA、真实 PAT 能力、真实 GitHub TLS 链/DNS/组织策略/SSO/权限/公网代理与 CA 最终路径。loopback TLS 只能证明 client 的机制与测试选择，不证明真实网络环境已可信。NC1 未来若坚持无代理，应冻结生产空 proxy 环境、信任根集合及预期验证政策；不能以 H 组替代目标实际运行收据。

再呈时须清楚标出“隔离实测成立”和“仅凭冻结等价性申请”，由独审与 Root 决定是否足够支持精确生产消费者；不足则另呈不含真实 PAT/待推片的补充验证或等效可信证明，继续 HOLD，不能先跑生产再补缺口。获准真实调用后应只留不会泄密的最小进程/结果收据，不自动把本实验的全量 syscall/HTTP trace 带入 PAT 会话。

## 6. 缺口4：仅 C2/C3 的不含秘密值证明

本节只列构成与获权取证路径。本轮不读取令牌、不调用 credential fill/get、不访问 token 页面、不发任何认证 API 请求，也不联系 barry130/LevNote 远端。

### 6.1 可用发行方侧证据及其证明限度

1. **令牌权限页面的具名记录（优先的仓库范围依据）。**由有权保管方在其已认证账户内操作，记录 token 类型（fine-grained/classic）、非秘密名称或管理记录 ID、resource owner、明确的 selected repositories（包含 barry130/LevNote）、权限、创建/到期时间、状态与采集 UTC、页面位置、操作者及复核者。页面不得出现生成后的完整 token、显示/复制 token 操作或认证 URL；若页面无某字段如撤销状态，则明确“未显示”，不补造。保留无秘密原始截图/导出及摘要，受控原件有来源/时间/保管签名，不能用匿名手写列表冒作发行方记录。fine-grained 的选定资源/权限模型和 classic 的 scope 模型应分别记录。[P6]
2. **由保管方另行获准取得的 GitHub 响应头。**只保留获准端点/方法、UTC、状态、非秘密 request ID、认证主体的可信记录，以及服务器实际返回的 `X-OAuth-Scopes` / `X-Accepted-OAuth-Scopes`（若有）。前者是相应 OAuth/classic 模型的 scope 线索，后者说明端点接受哪些 scope，不能互相代替；没有 header 不能推定没有权限或证明有效。[P7] 不保留 Authorization、Cookie、Set-Cookie、带用户信息的 URL、完整请求 dump 或任何 token/hash；原始收据在保管方端生成即排除秘密。
3. **fine-grained 场景的限制。**`X-Accepted-GitHub-Permissions` 说明访问某端点所需权限，可用于对照；它本身不证明该 token 已获这些权限，也不保证每次成功响应都有该头。fine-grained 不保证给出 X-OAuth-Scopes，不能拿其缺失当失败。按 GitHub 官方端点权限要求和具名 token 页面记录共同解释。[P8]
4. **仓库与窗口的证据不能由普通 API 成功替代。**公开仓库 GET 成功可能无需认证，不能证明 C2 的写权限；某次 API 200、scope 名或页面配置也不能证明分支保护/组织审批/SSO 在拟执行窗口已满足。应由保管方/仓库管理方给出目标仓库、用户角色/组织批准、必要 Contents 读写与其它涉及成员的权限说明（例如触及 workflow 文件时另核相应权限）；classic 若无法仓库级收窄，要披露其较宽授权，由 Root 决定是否接受。无需为证明权限做真实 push。

### 6.2 保管方具名声明的最小要素

|字段|必须写明的内容|
|---|---|
|证明人|真实姓名/可核验职务或角色、与账户/仓库的获权关系、签署方式与 UTC、复核者/联系路径；由保管方提供，本报告不代填|
|无秘密标识|本次证明 ID、token 管理名/发行方非秘密 ID、类型、对应账户/资源所有者；不含 token 值、值片段、值 hash 或存储行|
|目标与消费者|授权仓库 `barry130/LevNote`、ref `refs/heads/main`、C2 正常快进写入与 C3 读取，禁止其它仓库/强推等；C1 不依赖此声明|
|权限依据|fine-grained selected repos/Contents 读写或 classic scopes，必要的组织/SSO/审批、分支规则与 workflow 等附加权限判断；引用发行方记录 ID/时间而非秘密|
|效期与状态|绝对起止 UTC、到期时间/无到期的披露、未撤销/未轮换的核对时刻、窗口内有效性的责任声明；超时或轮换立即作废重证|
|绑定本机路径|声明由其在受控环境核对“该非秘密管理记录对应实际 `/home/hatch/.git-credentials-levnote` 供这次 helper 使用的凭据”，仅描述方法/见证与时间，不交出文件内容/内容摘要；若文件含多项，明确仅目标上下文可匹配|
|存储与使用控制|谁可访问、权限/所有者核对、明文 credential-store 风险接受、秘密只经 helper 管道、是否允许 approve/store/erase 及锁文件写入；不满足则选 get-only 新变体另审|
|证据与一致性|发行方页面/响应头的无秘密原件 pin、采集者/见证链、各记录同属此 token 的绑定方法、页面/证据脱敏说明、撤销/泄露后的通知与 HOLD 流程|

“无秘密管理 ID”和“helper 文件中实际凭据”之间必须由可信保管方具名绑定，不能让本代理用 token hash 做桥；若发行方不提供相关信息，就用页面记录＋保管方具名陈述及独立见证，明确它是责任声明而非密码学证明。声明缺目标/权限/窗口中任何一项时，C2/C3 继续 HOLD；`0600`、文件存在、HTTP 200 或本人自称有权限都不能单独关闭缺口4。发行方侧取证本身要由保管方在另行获准窗口进行，本报告不授权其现在联系远端。

## 7. 再呈包结构、补件和停止条件

以下均是**未来新材料域**的计划文件，不表示本轮已创建。建议以 `LEVNOTE-CHECKPOINT-GIT-S385-NC1/<证据代>/` 封存，所有失败/旧代原样保留，manifest 排除自身并由外部 receipt pin。

|拟议件|必须内容/关闭的前置|
|---|---|
|`00-SUBMISSION.md`|新链 ID、替代旧链的精确范围、R38 四缺口逐项状态、C1/C2/C3 各自请求；旧链 HOLD 不回写|
|`01-CHAIN.json` + `01-CHAIN.md`|主入口、launcher、每条 exec/helper/loader 边；E 的实际链接文本与目标、cwd、目录/权限/ACL、禁止回退规则、各平台/runtime、来源/许可/版本/pin；未知环不能空白冒通过|
|`02-ORIGIN/`|密钥信任链、签名 Release/索引/deb、包内→实物字节矩阵、版权/许可、所有实际组件；特别处置 +hatch2、CA 生成/信任根、验证器 TCB|
|`03-ISOLATION-PLAN/`|先交本方案细化版、精确 fixture/observer/server pin、隔离与无秘密证明、允许网络/预算、失败停止、具体运行授权；获批前不得运行|
|`04-DYNAMIC/<run-id>/`|按 C1/C2/C3 和 F/H/P 变体独立留原始日志、argv/env/loader/deps/helper/TLS/proxy/CA ledger、负例与派生守恒；列 production 差异与残余，不能写成真实取证已做|
|`05-PAT-ATTESTATION/`|仅 C2/C3：发行方侧无秘密记录＋保管方具名声明、窗口、权限与路径绑定；不含 token/片段/hash/认证 URL|
|`06-FIRST-SLICE/`|下表的实际首片冻结件、属性/有效配置与 env/argv/正文；不使用“大概 HEAD”“全部 dirty 文件”|
|`07-INDEPENDENT-REVIEW.md`|与编制者独立的具名离线审阅者，复算对象/来源/原始trace/等价边界/首片范围，按消费者分别给结论和残缺；不是复用 X130 的包审 PASS|
|`08-ROOT-RULING.md`|Root 对精确新链/环境/pin/首片/时间窗分别另签 C1、C2、C3；可分别 HOLD，不因 C1 获签而授权 PAT 消费者|
|`MANIFEST.json` + 外部 receipt|所有载荷字节/hash/成员全集、原件和更正代关系、工具/输入/输出边界；manifest 排除自身，独立记录最终摘要、goals 接收实际位置/回读结果|

首片冻结必须具名齐全：

- **基点与目标：**本地分支及完整基点 OID、父树/对象格式、目标 URL/ref；与远端已知基点/祖先关系的来源和时点。旧 `43057c5...` 历史回读只保历史范围，不当新基点。还须限定核对基点/索引的读取工具资格及授权。
- **成员与索引：**精确路径全集、增删改/重命名、mode、stage、每项 index blob OID 与独立字节摘要、blob 内容/长度，确认无未解决 stage；`.git/index` 本身 pin 与 gitdir/commondir/alternates/replace 状态。排除其它队列片、可变运行目录、工具/缓存/秘密；未具名项不得夹带。冻结和复核需有停写窗，漂移即新代重审。
- **属性与转换：**根及所有相关层级 `.gitattributes`、info/attributes、全局属性来源、各成员最终 effective attrs；text/eol/encoding/filter/ident/export/submodule 结果及拟提交 blob 与工作文件字节的解释。原 `text=auto eol=lf` 不能替代逐成员结果；任何外部 filter 触发须先补链而非静默运行。
- **配置：**全部有效 scope/origin/顺序、includes 明确有/无、hooks/signer/editor/fsmonitor/gc/maintenance/filter/EOL/remote/rewrite/credential/http/TLS/proxy 的最终值、系统/global 禁用证据与 local 白名单；E/空目录/CA/loader view 的实际 pin。不能用 S380 的 12/13 项快照冒作 NC1。
- **env/argv 与启动人：**完整非秘密 env 映射、argv JSON/cwd、uid/gid/groups/umask/namespace/rlimit、所有执行工具和观察/结果程序 pin；秘密只由获签 helper 管道提供，另有保管证明。C1/C2/C3 三套实际参数分别冻结，C2 的源完整 OID 在 C1 结果后具名绑定，首片模板不得默认为 HEAD 任意漂移。
- **提交正文：**冻结 UTF-8 正文字节、编码/换行、外部文件 pin、作者/提交者/时间和唯一父提交，保留 R35 要求的“待验源码检查点、非已验收发行/不改变原接受状态”的免责声明。正文模板：`LevNote 待验源码检查点：<片ID>`，空行后写 `Base: <完整基点>`、`Slice: <片ID与冻结成员清单pin>`、`Validation: <已实跑证据及NOT_RUN范围>`、`Status: 待验源码快照；不宣称正式发行或扩大既有验收。`；该模板尚无具体正文/身份，不可直接提交。生成结果若与期望索引/正文不符立即 HOLD。

**放行顺序：**先审并另批隔离方案→获得合成动态结果与发行绑定→补 PAT 证明及真实首片冻结→离线独审→Root 对各消费者另签→才可能执行获准真实调用并逐片留收据。若 Root 判定隔离到生产的闭包证据仍不充分，则补方案，不以生产试跑填前置缺口。正式调用结果仍须 C2 exit0、快进成功、C3 精确 ref 完整 SHA 等于本次冻结本地源 OID 才记已推送；任何结果不明为 `PUSH_UNCONFIRMED`。本报告不新增 staged-index 准备、Go、CI、签署、A8、A15 或正式轮执行许可。

## 8. 本次交付、局限与可复核出处

本轮仅新建本报告；没有更改旧材料、产品源码或 Git 元数据。此处的“没有更改”描述本代理发出的写操作范围，不声称监控了共享工作区全部并发变化。本报告写后需回读、重核引用输入与摘要；最终外部 SHA256 由完成答复给出，避免在自身内自指。goals 接收仍需获权收集方完成，不计作已送达。

本轮方案可行性不是形式资格结论。尤其没有已创建的 E/完整 launcher 合同、没有发行链认证、没有动态运行结果、没有证明 PAT 或真实 HTTPS 网络选择，不能把附录的静态工具/库 pin 当成这些缺项的替代。本报告可供另行报批隔离方案及选择 NC1/NC2 路线，不能给任何一条真实 Git 命令授信。

### 8.1 本轮读取的裁定与主要材料 pin

以下是本报告生成前读取的原字节；路径说明与原文权限边界保持原样。

|原件|字节|SHA256|
|---|---:|---|
|`.localtools/bodhi-continuation/a7-candidate/root-ruling-r38-20261129.md`|2934|`2c351fff62f917a281ea2365abeea77d5a46a824ef77edb73c3a5e98b559c4a9`|
|`/home/hatch/workspace/goals/levnote/hidden_files/tasks/x130-result.md`|3444|`338758ca648fe1626aaf5c08fae6f9bc6a7794ae9cc9a720a178f99369cf6b02`|
|`.localtools/bodhi-continuation/a7-candidate/root-ruling-r37-20261129.md`|2774|`20e9d743b3e82644a4f38620daec86f23a19eb5c25cec88365e5c6eb352fd777`|
|`.localtools/bodhi-continuation/a7-candidate/root-ruling-r2-20261126.md`|43885|`16a5bf398cc4341818668b6a90509fc0b40e593c24cea4de42bebb6fdc9dfc51`|
|`tasks/s380-result.md`|16424|`356331114e55d3429da0c106c22126275632f528a3626cca1a8e21f612c383ce`|
|`tasks/s380-evidence/MANIFEST.json`|4133|`3fd18c042bba249144a08cc9336180b10f2f5cfea4b3bc8d3ce0b2d22180d629`|
|`HANDOFF.md`|8690|`9967369fd842f60842af23ff737f8c60b2183ee4c3708e91aa41c662da1da4cb`|

S380 的 10 payload 本轮均复算 MATCH，manifest 自身摘要与 X130 所述 `3fd18c...` 完整值一致。附录 A 的 MATCH 只对应其 02 中 36 个静态候选；不是把 S372 的 94 项全盘点重新跑过，也不重写其历史 93 MATCH/1 DRIFT。

### 8.2 公开技术出处（2026-11-29 文本查阅）

公开页面/源码提供机制与可取得性依据，均未作为离线认证发行物收录；将来须封存实际消费字节及其出处。URL 以代码形式给出，便于离线审核者精确查找；不含认证信息。

- [P1] Ubuntu 官方归档 `https://archive.ubuntu.com/ubuntu/pool/main/g/git/`；本轮官方目录检索列出指定 amd64 包。另查 `https://packages.ubuntu.com/noble/git` 的版本线索。只确认存在性，不持有包体或认证索引。本机 HEAD 失败原因为网络权限拒绝，无 HTTP 成功结果。
- [P2] Git 上游 v2.43.0：`https://raw.githubusercontent.com/git/git/v2.43.0/exec-cmd.c`（exec path/PATH 与子 Git 分派）、`https://raw.githubusercontent.com/git/git/v2.43.0/git.c`（内置命令表含 credential-store 与主分派）。上游版本源码不是本机 Ubuntu 补丁和二进制认证证明。
- [P3] Git 官方 credential helper 规则：`https://git-scm.com/docs/gitcredentials`；同时读取本机 `/usr/share/man/man7/gitcredentials.7.gz`，4754 B，SHA256 `7d03ff85938ecf88e4fd36de84b4f2b437c72c770d8a81a426170ecb87f57bba`。其绝对路径、空 helper reset、shell/operation 规则与所提合同相符；没有执行 helper。
- [P4] Ubuntu apt-secure 手册：`https://manpages.ubuntu.com/manpages/noble/man8/apt-secure.8.html`；本机 `/usr/share/man/man8/apt-secure.8.gz`，4193 B，SHA256 `45ba8c8e16c2acea47eb4c65bce0aa973df69e1551877658bba51f8180898c6e`。发行认证对象是签名元数据与包摘要链，区别于逐包独立签名。
- [P5] strace 项目文档入口 `https://strace.io/`。本报告的 syscall/预算/隔离与负例清单属于拟议观察设计，具体已装版本参数及完整性尚待获准验证，不声称已做观察器资格验收。
- [P6] GitHub 官方 PAT 管理：`https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens`。
- [P7] GitHub 官方 scopes/响应头说明：`https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/scopes-for-oauth-apps`。
- [P8] GitHub 官方 REST 权限排错：`https://docs.github.com/en/rest/using-the-rest-api/troubleshooting-the-rest-api`。这里只消费公开文档，不调用目标 API，不访问令牌管理页面。

## 附录 A：S380 静态 runtime 候选的本轮重核

**36 项全部重核 MATCH，均为只读摘要结果。**规范路径为本轮 realpath 观察；S380 包/版权映射在 `tasks/s380-evidence/09-supplement.json`。列在这里不等于被 NC1 实际调用/加载，更不等于发行认证；例如 bash 是旧包装器解释器而非 NC1 必选项。新增实际库/数据仍待动态记录。

|候选路径|本轮规范路径|字节|SHA256|与S380|
|---|---|---:|---|---|
|`/usr/lib/git-core/git.real`|`/usr/lib/git-core/git.real`|4066232|`eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201`|MATCH|
|`/bin/bash`|`/usr/bin/bash`|1446024|`bc5945feb8bd26203ebfafea5ce1878bb2e32cb8fb50ab7ae395cfb1e1aaaef1`|MATCH|
|`/usr/lib/git-core/git-remote-http`|`/usr/lib/git-core/git-remote-http`|773280|`71cdcfbb6f04a67b021304ce5cf234dcea7abbce09daf9972fd8d6c58f51f642`|MATCH|
|`/lib64/ld-linux-x86-64.so.2`|`/usr/lib/x86_64-linux-gnu/ld-linux-x86-64.so.2`|236616|`5fc0940888e9d2e1a00e66d6b1a559c36364ee867683652e1074fa576952cc3f`|MATCH|
|`/lib/x86_64-linux-gnu/libpcre2-8.so.0`|`/usr/lib/x86_64-linux-gnu/libpcre2-8.so.0.11.2`|625344|`6075a70c30fd7216b9214ae50f2def0ce835092b034088ed9bd64c6a376c740f`|MATCH|
|`/lib/x86_64-linux-gnu/libz.so.1`|`/usr/lib/x86_64-linux-gnu/libz.so.1.3`|113000|`f61677c7bdb7c2aa2a243ea781bfd16afcb361cede7b4ef76127a9d8eb9a5242`|MATCH|
|`/lib/x86_64-linux-gnu/libc.so.6`|`/usr/lib/x86_64-linux-gnu/libc.so.6`|2129424|`755a371e86cc9f564ab54f66140747700fb0a103f698f659f2060f707897e09a`|MATCH|
|`/lib/x86_64-linux-gnu/libtinfo.so.6`|`/usr/lib/x86_64-linux-gnu/libtinfo.so.6.4`|208328|`e6089d7bb95eee5b545f3770dd69095b0bca47d26701cad145af429561d16306`|MATCH|
|`/lib/x86_64-linux-gnu/libcurl-gnutls.so.4`|`/usr/lib/x86_64-linux-gnu/libcurl-gnutls.so.4.8.0`|765856|`83f783be410435ef15c7f0d30de9f0d11f2fc64b9ca0567fb956ab29842214c8`|MATCH|
|`/lib/x86_64-linux-gnu/libnghttp2.so.14`|`/usr/lib/x86_64-linux-gnu/libnghttp2.so.14.26.0`|170352|`46764ab5b6ca7e353a322054f0bee45d9158a27f3e6a82a2fa4447f2ba9ba268`|MATCH|
|`/lib/x86_64-linux-gnu/libidn2.so.0`|`/usr/lib/x86_64-linux-gnu/libidn2.so.0.4.0`|133192|`6e632fd9a3125db60bbc623719bbc17b0470330321c5b1c57f1ff7190e5551ad`|MATCH|
|`/lib/x86_64-linux-gnu/librtmp.so.1`|`/usr/lib/x86_64-linux-gnu/librtmp.so.1`|121848|`15a2a75e8c437b9c99971b5ee10278ab110beef1a56d1d9e5d6759ea140e98ac`|MATCH|
|`/lib/x86_64-linux-gnu/libssh.so.4`|`/usr/lib/x86_64-linux-gnu/libssh.so.4.9.6`|462360|`b82bd54edb908605b8142be1a6d242df65501af0e9bb7581cc36ebf4d8a5ecfd`|MATCH|
|`/lib/x86_64-linux-gnu/libpsl.so.5`|`/usr/lib/x86_64-linux-gnu/libpsl.so.5.3.4`|75768|`ae6c5a9aecc249fc66e03c16ec6c4385d09d7e12e0ea7694bb831ab4fee8133c`|MATCH|
|`/lib/x86_64-linux-gnu/libnettle.so.8`|`/usr/lib/x86_64-linux-gnu/libnettle.so.8.8`|342280|`a245ed916229583d6fe0b07657b3ed945bc148c28cc08b5266295f620d2b91cc`|MATCH|
|`/lib/x86_64-linux-gnu/libgnutls.so.30`|`/usr/lib/x86_64-linux-gnu/libgnutls.so.30.37.1`|2065824|`ddbae2995750875c07bc218d12a062d73f8250678f54dedda7e9be5068781c98`|MATCH|
|`/lib/x86_64-linux-gnu/libgssapi_krb5.so.2`|`/usr/lib/x86_64-linux-gnu/libgssapi_krb5.so.2.2`|338696|`c7aa00cf51646f7c32f196d329a562bc873ff32906c9caf6554ca489dd657507`|MATCH|
|`/lib/x86_64-linux-gnu/libldap.so.2`|`/usr/lib/x86_64-linux-gnu/libldap.so.2.0.200`|372400|`a9829b999c95452eb0a34cc7b5349427b76dbf3e5d5c8672a5ca69e454c1b151`|MATCH|
|`/lib/x86_64-linux-gnu/liblber.so.2`|`/usr/lib/x86_64-linux-gnu/liblber.so.2.0.200`|59888|`ddf14275b1fb70ba06510094071adcc1462e675f15ae6cdcadbf40c1dabe5a03`|MATCH|
|`/lib/x86_64-linux-gnu/libzstd.so.1`|`/usr/lib/x86_64-linux-gnu/libzstd.so.1.5.5`|755864|`82f62dffa519bd76d39c2ff11eb2fff63bbb6aa5b53666392fb14d6069648172`|MATCH|
|`/lib/x86_64-linux-gnu/libbrotlidec.so.1`|`/usr/lib/x86_64-linux-gnu/libbrotlidec.so.1.1.0`|51512|`d5060475e7259904af3600d01e809710305b296441815bcaa540119a66530a70`|MATCH|
|`/lib/x86_64-linux-gnu/libunistring.so.5`|`/usr/lib/x86_64-linux-gnu/libunistring.so.5.0.0`|1755312|`7bcf825cd449892db5105ad2aed91dcf94a27b796426600c765720c584c54dd1`|MATCH|
|`/lib/x86_64-linux-gnu/libhogweed.so.6`|`/usr/lib/x86_64-linux-gnu/libhogweed.so.6.8`|288920|`c3c606139d4f7776efa4dbd4a6b62e30c916b07a0cafd8c3ef173d6f093607e3`|MATCH|
|`/lib/x86_64-linux-gnu/libgmp.so.10`|`/usr/lib/x86_64-linux-gnu/libgmp.so.10.5.0`|534896|`0ccdfb6d6f5c039465f6d002cf7e4c072d48ac6a2cffc8dd6c748dec31592804`|MATCH|
|`/lib/x86_64-linux-gnu/libcrypto.so.3`|`/usr/lib/x86_64-linux-gnu/libcrypto.so.3`|5309400|`6866ed711dab8927e1bf82bf1cd30e828bdfc34f3cc1e83b1c9eb01ce6c37d9a`|MATCH|
|`/lib/x86_64-linux-gnu/libp11-kit.so.0`|`/usr/lib/x86_64-linux-gnu/libp11-kit.so.0.3.1`|1714008|`a59efd4792d3343dedea1d26a28f5597abfe3369082deb504c4802a31b014897`|MATCH|
|`/lib/x86_64-linux-gnu/libtasn1.so.6`|`/usr/lib/x86_64-linux-gnu/libtasn1.so.6.6.3`|88216|`59994414d0cdec4f678ef91eaaafc44b26b00bca507e4cc7978caaf79f584173`|MATCH|
|`/lib/x86_64-linux-gnu/libkrb5.so.3`|`/usr/lib/x86_64-linux-gnu/libkrb5.so.3.3`|823488|`fad617a72b5839d30143e7db03281279089def6f18788cbb0b7f86385301bf04`|MATCH|
|`/lib/x86_64-linux-gnu/libk5crypto.so.3`|`/usr/lib/x86_64-linux-gnu/libk5crypto.so.3.1`|178648|`b37407fb2930939bf78b47267019cd201a8af1f4b6a3852249c849cf3a985798`|MATCH|
|`/lib/x86_64-linux-gnu/libcom_err.so.2`|`/usr/lib/x86_64-linux-gnu/libcom_err.so.2.1`|18504|`022943b3b11c860b049bce41342f1c2594941b7b401d95dfdf235521099fee08`|MATCH|
|`/lib/x86_64-linux-gnu/libkrb5support.so.0`|`/usr/lib/x86_64-linux-gnu/libkrb5support.so.0.1`|47904|`936bae947a838bd47676a419dfcfb036d0163249215b58ec706ec7d46b7497aa`|MATCH|
|`/lib/x86_64-linux-gnu/libsasl2.so.2`|`/usr/lib/x86_64-linux-gnu/libsasl2.so.2.0.25`|101200|`a0f410ad093236856eee59c4ff2838dc04d932ea0993400f23ed77d67d85af34`|MATCH|
|`/lib/x86_64-linux-gnu/libbrotlicommon.so.1`|`/usr/lib/x86_64-linux-gnu/libbrotlicommon.so.1.1.0`|141640|`f8cd338ec62f719333abd5cba29a6e0bdb4597dfdffed000ffb868b47e02f2e9`|MATCH|
|`/lib/x86_64-linux-gnu/libffi.so.8`|`/usr/lib/x86_64-linux-gnu/libffi.so.8.1.4`|47672|`00f593fe192f2851b8ce23b25cec2488d769beb5a8f63e8c9e563071e1075153`|MATCH|
|`/lib/x86_64-linux-gnu/libkeyutils.so.1`|`/usr/lib/x86_64-linux-gnu/libkeyutils.so.1.10`|22600|`f48214417757f18793ed6e180cc14ee1d6f04252a518fc7270e8ca1d0b4260fe`|MATCH|
|`/lib/x86_64-linux-gnu/libresolv.so.2`|`/usr/lib/x86_64-linux-gnu/libresolv.so.2`|64008|`4dcb01645dbeea5d17f28fd96a730430a808d828b3b7d6a097cfbc311501f69f`|MATCH|

## 附录 B：拟用隔离/观察/验证工具的静态可取得性

下列文件本轮只读取/摘要，**没有执行**；pin 不授予来源/运行资格。server 和观察器的外部依赖仍需补齐，固定 Python TLS gateway 的源码尚未提供；不能把工具在磁盘上存在说成隔离/ptrace 已可用。

|用途|实际文件|字节|SHA256|
|---|---|---:|---|
|观察候选|`/usr/bin/strace`|2087432|`28f957c227012de0b18d1bd7fff2d396cb693ea60ed8013be68de071e84b5001`|
|隔离候选|`/usr/bin/bwrap`|72160|`e318903862396f96de3df57264e0158682b952fd3fb53ac23d876413e7b30f71`|
|隔离候选|`/usr/bin/unshare`|43624|`a23c8863860669003dc4660039fe642f5795c8c2195898ebc5d01afa1ac3d11c`|
|归档验证候选|`/usr/bin/gpgv`|310416|`f14d026b9eae172c432e015bce227483293b4966f2f3fdcfa582f71d3dbb2ae8`|
|包解出候选|`/usr/bin/dpkg-deb`|146000|`fc9dde782ca8309b65ab92e61d13318bf463cd1aa71daa8967b87b81b48b63d2`|
|合成server解释器候选|`/usr/bin/python3.12`|8020928|`e50d468e8b0adfb05733f5b87b3cff34829c4a8c1aea50c865aa8bdfe4bb150f`|
|合成smart-HTTP后端|`/usr/lib/git-core/git-http-backend`|660928|`1d4ed7a1c98a71afe932b897621664c5cc0b47196d7a9372c65911ed2c636924`|
|可选生产launcher|`/usr/bin/env`|48072|`886e5fa8be716b03eeda48856e0f04493f2969fc148fb7812594ffac647fa050`|

本报告所有未来运行件均标为计划；本轮唯一新材料是此文件。报告实际生成 UTC：`2026-11-29T06:24:08.067037+00:00`。
