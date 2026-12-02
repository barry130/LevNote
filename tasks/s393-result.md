证明包已达到**可交保管方核对签署的草案编制状态**，R40(d)、S385 缺口4及 X135 第5项的草案要素齐备；当前为 **DRAFT_UNSIGNED**，尚不能认定“只签姓名即可生效”。仍缺翔哥具名签署，并须在签署时确认有效 UTC 窗口、撤销/轮换状态、当前管理记录及权限、实际 NC1 helper 匹配关系和 store/erase 副作用接受；历史发行方材料的充分性仍待独审/Root 判断。缺口4未关闭，C2/C3 保持 **GIT_HOLD / QUALIFICATION_OPEN**。

# S393 · NC1 PAT 保管方证明包编制结果

编制人：星驰，S393。日期：2026-11-29（UTC）。权限依据为 R40(d) 的准备授权，仅限 C2/C3。当前项目任务输出为本文件 `tasks/s393-result.md`；没有向工作区外 goals 目录另写副本。

## 交付

新证据代：[git-nc1-pat-attestation-20261129](../.localtools/bodhi-continuation/git-nc1-pat-attestation-20261129/README.md)。所有文件以排他 create-only 方式新建，未覆盖已有文件。

| 交付物 | 内容与状态 |
| --- | --- |
| [历史非秘密记录汇编](../.localtools/bodhi-continuation/git-nc1-pat-attestation-20261129/01-issuer-side-nonsecret-records.md) | 初始权限误判、更正、替换后推送、完整 SHA、历史回读与证明限度。 |
| [具名声明草案](../.localtools/bodhi-continuation/git-nc1-pat-attestation-20261129/02-custodian-declaration-DRAFT_UNSIGNED.md) | 目标/ref、C2写/C3读、绝对UTC窗口、撤销/轮换、当前管理记录、权限/组织/SSO/分支规则、helper匹配、store/erase接受、具名签署/见证栏；全部确认栏未代填。 |
| [缺口与边界](../.localtools/bodhi-continuation/git-nc1-pat-attestation-20261129/03-gaps-and-coverage.md) | 签署时待填核事实、来源限制、未覆盖事项与后续顺序。 |
| source-register.json、originals/ | 11个明确非秘密来源的出处与pin；8份逐字历史摘录/提交头，完整记录行号或解码方法。 |
| authority/、requirement-matrix.json | R40、S385、X135原文副本及12项结构覆盖/待确认状态。 |
| preservation-check.json、validation.json、manifest.json | 原件前后字节一致、离线静态检查与全包清单。 |

## 已汇编的关键事实

1. 初始 PAT 的发放/权限误判记载在 `/home/hatch/memory/2026-11-21.md:90`；403及 `x-accepted-github-permissions` / `metadata=read` 的明确更正在 `/home/hatch/memory/2026-11-22.md:50`，并获台账第18行交叉支持。两者日期与效力区分保留。
2. `/home/hatch/memory/2026-11-23.md:28`起，记载翔哥09:32提供具commit权限的替换PAT，Bodhi替换后端到端推送成功，46893de/f47fc6d已到origin/main。本包只汇编该既有记录，不新取证。
3. 本地原始 `.git/logs/refs/remotes/origin/main:1` 的 update by push 为 `2ebec3d8ef47338f4efa2f913cc64015f61253d6` → `f47fc6d3773c8b51c9a0e4c9c7ce2ecf90c94b4f`，epoch1795397582，离线换算 **2026-11-23T01:33:02Z**。直接离线解压已有Git对象并核对对象ID，确认其parent为 `46893de568151b85bde0cd73c3f4a4c399f1ef25`；没有运行Git。
4. 旧审计保存完整SHA/前一提交/历史push reflog，也明确其自身11-26实时ls-remote因代理失败；后续台账第298行另有控制方成功回读的记载。没有把失败查询、缓存引用或本轮本地读取说成当前远端回读。

**证明限度：**依S385，X-Accepted-GitHub-Permissions说明端点所需权限，不能单独证明令牌已获权限；历史原文的解释未被当作已认证的完整权限枚举。本包没有原始GitHub权限页面、该次原始HTTP响应头/端点/request ID或原始网络push/回读stdout，只有所列既有控制方记载与原始本地reflog/提交对象。该差别已在汇编、草案和缺口清单披露；不补造发行方原件，也不将历史token标签冒充发行方管理ID。

## 签署入口与实际helper合同

草案将管理记录与 `/home/hatch/.git-credentials-levnote` 中实际供目标上下文使用的凭据作**保管方具名绑定**。准确合同是先reset `credential.helper=`、设置 `credential.useHttpPath=true`，再设置：

```text
credential.helper=/usr/lib/git-core/git.real credential-store --file=/home/hatch/.git-credentials-levnote
```

目标上下文为 https / github.com / barry130/LevNote.git。历史host级helper成功不证明此path上下文已匹配；无法具名确认唯一匹配时保持HOLD。store/erase、锁文件及权限行为分别留待保管方接受，且Root仍须另签；C3读ref同样可能有凭据写副作用。

可签署稿需在新signed-successor中填写并签署，保留本草案原样。尚无可替保管方填写的非秘密管理ID、确切当前权限、有效窗口、撤销/轮换结论或副作用接受。本任务不以“仅差签名”为由推定这些事实已确认。

## 验证及封存

离线静态检查 **45/45 PASS**：原文摘录/解码提交头逐件精确重算，11个非秘密来源前后字节/pin一致，历史对象ID及reflog UTC核对、草案字段/未签栏、12项矩阵、README相对链接和新增包的已知秘密值模式检查均通过。模式扫描仅检查本包，不是令牌检验，也不单独保证所有秘密模式均可识别。未运行产品测试。

Manifest收录 **19个文件**，排除自身；含manifest共 **20个包文件**。外部封存pin：

- 文件：`.localtools/bodhi-continuation/git-nc1-pat-attestation-20261129/manifest.json`
- 字节数：`3301`
- SHA-256：`0d600725e8c48a6c73083658e3594689f716f4a8df4d148a0cb5d3d86cdeef57`

本报告不在包内manifest中，避免循环pin。所有摘要均针对明确非秘密记录、历史Git版本对象或新增证明材料，未读取、stat、哈希、复制PAT文件内容或凭据存储行。未联系GitHub、发起认证、执行Git/helper/fill/get/store/erase、改既有证据/配置/索引或准备真实索引；未新增任何真实C1/C2/C3执行许可。
