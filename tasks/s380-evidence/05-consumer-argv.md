# S380 · 选定消费者与 argv 合同（未执行、未放行）

选择日期：2026-11-29。选定链 ID：`LEVNOTE-CHECKPOINT-GIT-S380-01`。本件不是 Root 执行令。消费者恰为下表三项；每项均 `GIT_HOLD / QUALIFICATION_OPEN`。

|消费者|唯一用途与目标|模板|当前处置|
|---|---|---|---|
|C1 / CHECKPOINT-COMMIT|barry130/LevNote 待验源码的逐片检查点；具体片、索引成员和 message 仍待另冻|T1|NOT_RUN / HOLD|
|C2 / CHECKPOINT-FF-PUSH|同仓库 origin 的 refs/heads/main，仅允许快进|T2|NOT_RUN / HOLD|
|C3 / CHECKPOINT-REMOTE-READBACK|同一 origin、同一完整 ref，返回完整 SHA 后与该次本地 HEAD 比对|T3|NOT_RUN / HOLD|

共同 cwd 为 `/home/hatch/workspace/projects/LevNote`。环境 `git` 在本次 PATH 下解析为 `/usr/bin/git`，链接到 `../lib/git-core/hatch-git`；包装器以 `/bin/bash -p` 执行，`REAL=/usr/lib/git-core/git.real`，没有选择绕过包装器的另一入口。具体参数为数组元素，helper 字符串是一整个 `-c` 参数值，不在 argv 中嵌入 PAT 或认证 URL。

```json
{
  "T1": ["git", "commit", "-m", "<Root另签并冻结的单片检查点说明>"],
  "T2": ["git", "-c", "credential.helper=store --file=/home/hatch/.git-credentials-levnote", "push", "origin", "HEAD:refs/heads/main"],
  "T3": ["git", "-c", "credential.helper=store --file=/home/hatch/.git-credentials-levnote", "ls-remote", "origin", "refs/heads/main"]
}
```

这些是**本次待审模板**，未运行。T1 的具体 message 和 commit 精确选项没有历史完整 argv 原件，不得宣称已复原；T2/T3 的目标/ref 与历史 promotion manifest 第214–215行一致，网络命令上的单次 helper 形式据 session-ledger 第594行 V6C36。历史记法 `~/.git-credentials-levnote` 在本件绑定到 `/home/hatch/.git-credentials-levnote`，避免 HOME 展开歧义。这项绝对路径与历史 manifest 第208行相同。历史 `.git/config` helper 不是当前有效配置，不能恢复写入它。

本次**选定**的网络覆盖只有一项 helper：`09-supplement.json.selected_single_helper_config` 保存对应13项有效配置；默认 commit 配置为 `04-config-environment.json` 的12项快照。04中标作 selected-network-command-overlay 的14项变体多了 `-c credential.helper=` 清空项，本次没有选它，不得将其与13项快照混用。集合14→13的澄清只增加新证据，不覆盖04。

本片采集器额外使用 `GIT_OPTIONAL_LOCKS=0`，它是本次只读配置采集条件，不自动加进 T1–T3 的未来运行合同。未来非交互环境可另审 `GIT_TERMINAL_PROMPT=0`，它现在既不是实测环境键也不是历史已证参数。环境中代理、CA、PATH等只记录键名或非秘密路径结构；尚无未来获签 env 冻结件，故 runtime/env 的实际选择仍 NOT_DETERMINED。

## 静态分支与潜在子进程

- 包装器先设置 `GIT_CONFIG_GLOBAL`（缺省 `/var/lib/hatch/git/config`）及 `GIT_CONFIG_PARAMETERS` 的 `core.hookspath=/dev/null`；caller的后续 `-c` 仍可能覆盖。包装器内部 PATH 暂改 `/usr/bin:/bin`，`run()` 恢复原 PATH，再 exec REAL。
- 当前配置与 hooks 状态下，静态预检和具名前后像未发现隔离/重写；这不证明包装器普遍无副作用。将来 repo key/hook变更可走 `scrub()` / `quarantine_hooks()`；全局身份首次迁移也可能写。完整包装器原文和pin在02中。
- T1 的 Git 内置 commit 将写对象/refs；pack子进程或维护行为需要按未来具体命令重新确认。`commit.gpgsign` / `gpg.program` 无当前显式配置，不据此授权正式签署或其它命令。
- T2/T3 的 HTTPS候选路径为 `git-remote-https -> git-remote-http`；后者 773,280 B，SHA256 `71cdcfbb6f04a67b021304ce5cf234dcea7abbce09daf9972fd8d6c58f51f642`。实际子进程 argv、TLS/代理/CA和loader选择未跟踪，均 NOT_DETERMINED。
- helper候选路径为 Git派发的 `git-credential-store -> git -> hatch-git -> git.real`；配置值转换成子命令以及 `get/store/erase` 的实际argv未在本任务运行。PAT只保留原文件元数据，不做 `credential fill`、不调用helper、不验证token。
- `.gitattributes` 的 `* text=auto eol=lf`、fixtures和handoff等 `-text` 与二进制规则已全文pin；这是转换输入，并非所有待验路径的最终属性结论。没有暂存操作，也不批准 add/filter/EOL 转换。具体片的索引成员、blob bytes与属性结果另冻。

## 接受出口与排除项

后继离线独审与Root须按本链确切入口、底层字节、解释器/传输/helper/runtime、argv、cwd/env/config、单片成员和三个消费者另签；本编制者不签资格。即使一个对象获接受，也不自动重绑其它消费者。

仅在另签后，C2才可按**快进**方式推送；禁止 `--force`、`--force-with-lease`、`+` push refspec、mirror、其它分支/仓库和标签发布。禁止把 `remote.origin.fetch` 的 `+`（fetch refspec）误读成允许强推。若远端已有更新、非祖先或结果不明，停下交Root；不在此处授权 fetch/merge/rebase/重写历史。旧HEAD `43057c5b656b51edf882fd50694e49fdc81276e2` 只作历史基线。

成功凭证须同时有：C2 exit0、该次本地完整HEAD、C3的完整SHA与其精确相等及实际命令/退出/输出收据；结果不明记 `PUSH_UNCONFIRMED`。R37说历史43057c5远端回读有效，但不能给下一次调用授信。本片没有新远端查询。

明确不覆盖：其他仓库、CNB或其它remote、强推、正式发行/证书/GPG签署、Windows Git/GCM、CI Git、Go或验证harness、X61生产工具资格。A14结构oracle、533条直接父关系处置、capture required和allowed全集、完整解码和内容语义等仍按R2-22分账；A7/A17/L5、B1–B8/W1–W3/D1亦不在本包求放行。

出处：01-policy-and-history.md 保存R37 Q1、R2-23、S372、X123全文或完整相关段落；各原件完整路径、字节、SHA256及原行号见该件。02/03/04/09逐对象给pin及来源；报告和manifest给本包最终逐件pin。
