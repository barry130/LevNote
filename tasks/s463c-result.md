# S463c · Freeze-08 制备事故材料修正交付报告

执行者：星驰 / S463c。生成名：`S463-A9-Base-Freeze-08`。新材料修订：`S463c-final-01`。宿主执行：Bodhi；预检与树外处置裁可：X148x。

**结论：MATERIAL_CORRECTION_DELIVERED / PROVENANCE_DISPOSITION_PENDING_X148x / BODHI_HOST_EXECUTION_PENDING。** 本件只完成 Freeze-08 材料修正与封存。13 件的「原地守卫、不入副本」为候选处置，未批准；未制备新宿主副本、未运行探针、未执行正式命令，不签 PREFLIGHT_PASS，不申请关闭 A9。

新修订目录：`.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463c-materials-final-01`（下称 C）。旧 `s463b-materials-final`、`s463-continuation` 及 S462 文件保持原样。产品/测试源码无本件写入。

goals 任务目录经 `statvfs` 确认为 **ST_RDONLY**；按用户回退规则，本报告写入 **项目 `tasks/s463c-result.md`**，未尝试写入 goals。

## 1. 事故定性与旧 base 保全

先读 `tasks/ctrl-freeze08-prepare-incident-01.md`，再核对 S463b 的 runbook、制备器与 17,414 行输入。事故是复制数据模型缺陷：13 行 `path` 为绝对 goals 路径，`copy_root / path` 丢弃左根，命中原文件，`xb` 独占创建原子失败。原件不改写；不得把该事件记为产品失败或放开权限。

旧 base **`/tmp/levnote-freeze08-s463` 已消费**。本轮只读捕获并复核其中 **15,940 件**现存文件的八字段 pin 和文件集合，未删除、改权限、修补、续拷或复用。保留至 **X148x 处置**。逐件保全依据见 `consumed-base-preservation.json`。新 base 仅冻结为 `/tmp/levnote-freeze08-s463c-01`，本轮未创建。

## 2. 输入分册、13 件逐项清单与候选处置

原 17,414 件精确分区为：

- **17,401 件项目树输入**：`source-attributes.json/files` 只含规范项目相对路径；每一行原 pin、执行位、owner、xattr 原样继承。1,838 件目录记录原样保留。
- **13 件树外溯源工件**：`provenance-attributes.json/files` 单独收录绝对原路径和原八字段 pin、owner、xattr；去掉会误导复制的 `copy_*` 字段。类别为 7 份历史简报和 6 份历史复审结果。原 S463b 完整清单与 `reference/frozen-inputs.json` 不改写。

候选处置 **ROOT_GUARD_IN_PLACE_NO_COPY**：由 root 原地按既有 pin 复算，**不建立任何副本映射**。理由是这些文件只提供历史溯源，28 条正式命令的 argv、cwd/go_cwd、实际 allowlist 环境和包装脚本均不寻址它们。root 在制备前后、每载荷前后及周期守卫中核验八字段、owner、xattr；发现任何漂移即停止，不重定基线。

测试身份的文件/原件拒写/父目录集合仅由 17,401 件项目清单生成；13 件及其 goals 父目录不进入边界探针遍历。非 root 读取副本里的 provenance 清单内容属于读取控制元数据，不会据此 open/stat/list goals 原文件。**这是静态计划与代码审查结论，不冒充尚未执行的系统调用轨迹或宿主边界通过证据。**

当前 manifest 明示 `approved=false`、`PENDING_X148x_PREFLIGHT_RULING`。X148x 仍须在预检中裁可。正式入口另检查其 report-pins 的 `provenance_disposition`、本修订 provenance manifest SHA-256 以及布尔 `provenance_disposition_approved=true`；本轮没有创建该批准、报告、授权或宿主绑定。

| # | 绝对原路径 | 类别 | bytes | SHA-256 | 处置状态 |
|---:|---|---|---:|---|---|
| 1 | `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s433-brief.txt` | 历史简报 | 1621 | `4a444d8b99ee56d6e341b4f5215cef3d915f860508315c25a2deb3fb5e7b7463` | root 原地守卫；待 X148x |
| 2 | `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s440-brief.txt` | 历史简报 | 1849 | `7dd3f93cba5329df199cf33fec33b72c65cce5750f5635376e855774c1ac2c9d` | root 原地守卫；待 X148x |
| 3 | `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s443-brief.txt` | 历史简报 | 1922 | `bae436b9ca61c853a7ae1b55867c9009106dff55729591bf74d70878dccd71b5` | root 原地守卫；待 X148x |
| 4 | `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s444-brief.txt` | 历史简报 | 2120 | `da4fb7c3545cc82fa148731c5807310201a66968aacac5f02cc771a2f2d55e1e` | root 原地守卫；待 X148x |
| 5 | `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s445-brief.txt` | 历史简报 | 2203 | `e838bb9bf6e7727ce26f38bef7efcbe54beceb499e617c2d4c99b20c4e7f747e` | root 原地守卫；待 X148x |
| 6 | `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s455-brief.txt` | 历史简报 | 2499 | `dd235d608c31bd39ae759605c7f2b7e113ef9dce4eb7e5931abefaeb4764a617` | root 原地守卫；待 X148x |
| 7 | `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s460-brief.txt` | 历史简报 | 3250 | `adf81c130b66b7b5bf58708cfd3c29fa5545aad27fa99cf8ef0054565fb887bb` | root 原地守卫；待 X148x |
| 8 | `/home/hatch/workspace/goals/levnote/hidden_files/tasks/x148l-result.md` | 历史复审结果 | 5887 | `86163bc22f277dcbf548aeffd8b92e7651e9c9a1b7876f78ff742c90f46fad3f` | root 原地守卫；待 X148x |
| 9 | `/home/hatch/workspace/goals/levnote/hidden_files/tasks/x148m-result.md` | 历史复审结果 | 3043 | `2a088ed602a9b750bf4ea43cc348b203643943eb4618ca6097545888f7e499ea` | root 原地守卫；待 X148x |
| 10 | `/home/hatch/workspace/goals/levnote/hidden_files/tasks/x148n-result.md` | 历史复审结果 | 5059 | `619ccd669a0d889558e575a4cbe016120b03dec4980374ff9ff80adbf43f4f68` | root 原地守卫；待 X148x |
| 11 | `/home/hatch/workspace/goals/levnote/hidden_files/tasks/x148p-result.md` | 历史复审结果 | 3099 | `94abc3ee88023a33223d74d031468e25b0c216ca8715aa7a512ed0cfe7b29f66` | root 原地守卫；待 X148x |
| 12 | `/home/hatch/workspace/goals/levnote/hidden_files/tasks/x148r-result.md` | 历史复审结果 | 3244 | `ca7341f1f52a4cfa6158fc3687bc3f5e742813683865383f932f3ff7d901f099` | root 原地守卫；待 X148x |
| 13 | `/home/hatch/workspace/goals/levnote/hidden_files/tasks/x148u-result.md` | 历史复审结果 | 7728 | `72e70a5c373170f8be606241f8f7405989e281d695907c8fb79a8d97d3be3450` | root 原地守卫；待 X148x |

完整逐件八字段（bytes、sha256、device、inode、mode、nlink、mtime_ns、ctime_ns）均沿用既有值，见 provenance-attributes.json。分区精确性和既有 pin 完整相等经静态封存核查，17,401＋13＝17,414，无遗漏、无重叠。

## 3. 28 条命令逐条输入审查

`command-input-audit.json` 按 28 条逐条列出完整 argv（含长选择器）、实际 exec argv、cwd、go_cwd、完整有效环境及对 13 件的引用结果。环境从 `common.py:environment` 的字面字符串拼接表达式作受限 AST 提取，未导入或运行该模块/函数。包装脚本链只读审阅 `.localtools/native-go.sh`、`env.sh` 和 copy-relative 依赖清单；另对六个产品根的 **544 个 Go 文件**检查 goals 原路径/13 个文件名的文字引用，命中 0。

28/28 的 argv、包、选择器、required_top_level、forbidden、A9/A8/full-depth 合同与 S463b 保持不变；只迁移 cwd、环境根和证据路径。所有命令 cwd＝新 copy_root，go_cwd＝其 native；实际环境路径都在新 base 或固定 `/usr/bin:/bin` 工具位置，不指向 goals。以下为逐条索引，完整长 argv/环境以 JSON 为准。

| 命令 | 包 | argv 与前代 | cwd/go_cwd | 对 13 件的静态寻址 |
|---|---|---|---|---|
| test-01 | `levnote.local/native/cmd/levnote` | 逐 token 相同 | 新 copy_root / native | 13/13 均无引用 |
| test-02 | `levnote.local/native/cmd/levnote-drawio-svg` | 逐 token 相同 | 新 copy_root / native | 13/13 均无引用 |
| test-03 | `levnote.local/native/cmd/levnote-markdown-export` | 逐 token 相同 | 新 copy_root / native | 13/13 均无引用 |
| test-04 | `levnote.local/native/cmd/levnote-mindmap-preview` | 逐 token 相同 | 新 copy_root / native | 13/13 均无引用 |
| test-05 | `levnote.local/native/cmd/levnote-mindmap-svg` | 逐 token 相同 | 新 copy_root / native | 13/13 均无引用 |
| test-06 | `levnote.local/native/core/document` | 逐 token 相同 | 新 copy_root / native | 13/13 均无引用 |
| test-07 | `levnote.local/native/core/enginecatalog` | 逐 token 相同 | 新 copy_root / native | 13/13 均无引用 |
| test-08 | `levnote.local/native/core/engineipc` | 逐 token 相同 | 新 copy_root / native | 13/13 均无引用 |
| test-09 | `levnote.local/native/core/engineruntime` | 逐 token 相同 | 新 copy_root / native | 13/13 均无引用 |
| test-10 | `levnote.local/native/core/enginescene` | 逐 token 相同 | 新 copy_root / native | 13/13 均无引用 |
| test-11 | `levnote.local/native/core/i18n` | 逐 token 相同 | 新 copy_root / native | 13/13 均无引用 |
| test-12 | `levnote.local/native/core/plugins` | 逐 token 相同 | 新 copy_root / native | 13/13 均无引用 |
| test-13 | `levnote.local/native/core/search` | 逐 token 相同 | 新 copy_root / native | 13/13 均无引用 |
| test-14 | `levnote.local/native/core/session` | 逐 token 相同 | 新 copy_root / native | 13/13 均无引用 |
| test-15 | `levnote.local/native/core/text` | 逐 token 相同 | 新 copy_root / native | 13/13 均无引用 |
| test-16 | `levnote.local/native/formats/code` | 逐 token 相同 | 新 copy_root / native | 13/13 均无引用 |
| test-17 | `levnote.local/native/formats/drawio` | 逐 token 相同 | 新 copy_root / native | 13/13 均无引用 |
| test-18 | `levnote.local/native/formats/markdown` | 逐 token 相同 | 新 copy_root / native | 13/13 均无引用 |
| test-19 | `levnote.local/native/formats/mindmap` | 逐 token 相同 | 新 copy_root / native | 13/13 均无引用 |
| test-20 | `levnote.local/native/formats/raster` | 逐 token 相同 | 新 copy_root / native | 13/13 均无引用 |
| test-21 | `levnote.local/native/formats/sourceoutline` | 逐 token 相同 | 新 copy_root / native | 13/13 均无引用 |
| test-22 | `levnote.local/native/modules` | 逐 token 相同 | 新 copy_root / native | 13/13 均无引用 |
| test-23 | `levnote.local/native/modules/graphview` | 逐 token 相同 | 新 copy_root / native | 13/13 均无引用 |
| test-24 | `levnote.local/native/modules/imageview` | 逐 token 相同 | 新 copy_root / native | 13/13 均无引用 |
| test-25 | `levnote.local/native/modules/markdownview` | 逐 token 相同 | 新 copy_root / native | 13/13 均无引用 |
| test-26 | `levnote.local/native/modules/sourceview` | 逐 token 相同 | 新 copy_root / native | 13/13 均无引用 |
| test-27 | `levnote.local/native/ui/editor` | 逐 token 相同 | 新 copy_root / native | 13/13 均无引用 |
| test-28 | `levnote.local/native/app` | 逐 token 相同 | 新 copy_root / native | 13/13 均无引用 |

## 4. 制备器硬化断言位置

本次只做 AST/compile、静态屏障/清单检查和材料读回；未执行制备器或负例运行。位置均据最终文件 AST 取得：

| 位置 | 断言与作用 |
|---|---|
| `common.py:55–68` `relative_under` | 先断言字符串、非空、无 NUL、POSIX/Windows 非绝对、无反斜杠/空段/`.`/任意 `..`、规范拼写；首次 join 后 resolve(strict=False)，结果必须严格在根内并与词法路径一致，拒绝符号链接。 |
| `common.py:70–75` `absolute_under` | 冻结绝对参数须规范且严格属于指定根，再转相对入口调用同一校验。 |
| `prepare-copy.py:14–64` `validated_plan` | 只读全量屏障：逐件文件源/目标、目录源/目标/children、所有材料源/目标（含 manifest 自身）以及 base/copy/material/slots/runs/binding/module 等参数；拒绝重复、文件当父目录和写槽交叠。 |
| `prepare-copy.py:66–126` `main` | 先调用 validated_plan 并核验材料/原件/工具及 root provenance，才允许首次 umask/mkdir；复制只使用已校验的三元组，目标使用 xb；全量复制结束再次核验原 pin。 |
| `common.py:77–92` `guard_provenance` | root-only，13 件绝对路径仅允许既定 goals 任务目录；原地既有八字段/owner/xattr 守卫，不复制、不重基线。 |
| `common.py:101–136` `guard` | 所有原件/副本/目录/辅助材料路径使用安全入口，叠加 provenance root 守卫与宿主绑定摘要检查。 |

`prepare-copy.py` 第 **69** 行完成全量路径校验调用，首次状态/文件系统变更位于第 **88** 行。任一绝对路径、父目录逃逸或材料/目录坏路径都在建 base 及任何写入之前整批拒绝。AST 确认 validated_plan 无写入调用，且屏障先于首次变更。未把静态证明写成动态负例或宿主执行通过。

## 5. 新旧冻结参数逐项差异

权威 JSON 为 `parameter-diff.json`：parameters.json 共有 **26 项叶级变化**，另列 **9 项衍生有效环境变化**、**73 项 execution-plan 变化**及 4 项宿主/复审解析引用。下表不省略六个 write_slots。

| 参数 | S463b-final-01 | S463c-final-01 |
|---|---|---|
| `/base` | `/tmp/levnote-freeze08-s463` | `/tmp/levnote-freeze08-s463c-01` |
| `/consumed_base` | `<ABSENT>` | `/tmp/levnote-freeze08-s463` |
| `/copy_pin_manifest_path` | `<ABSENT>` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463c-materials-final-01/copy-pins.json` |
| `/copy_root` | `/tmp/levnote-freeze08-s463/inputs` | `/tmp/levnote-freeze08-s463c-01/inputs` |
| `/environment_additions/GOMODCACHE` | `/tmp/levnote-freeze08-s463/inputs/.localtools/module-cache` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/module-cache` |
| `/host_binding_path` | `<ABSENT>` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463c-materials-final-01/host-binding.json` |
| `/limited_output` | `/tmp/levnote-freeze08-s463/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463b-materials-final/runs/test-s463-01-r53-limited` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463c-materials-final-01/runs/test-s463c-01-r53-limited` |
| `/material_relative` | `.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463b-materials-final` | `.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463c-materials-final-01` |
| `/material_revision` | `S463b-final-01` | `S463c-final-01` |
| `/material_root` | `/tmp/levnote-freeze08-s463/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463b-materials-final` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463c-materials-final-01` |
| `/path_mapping/copy_prefix` | `/tmp/levnote-freeze08-s463/inputs` | `/tmp/levnote-freeze08-s463c-01/inputs` |
| `/provenance_approval_status` | `<ABSENT>` | `PENDING_X148x_PREFLIGHT_RULING` |
| `/provenance_disposition_candidate` | `<ABSENT>` | `ROOT_GUARD_IN_PLACE_NO_COPY` |
| `/provenance_manifest` | `<ABSENT>` | `provenance-attributes.json` |
| `/readonly_module_cache` | `/tmp/levnote-freeze08-s463/inputs/.localtools/module-cache` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/module-cache` |
| `/runs/build` | `/tmp/levnote-freeze08-s463/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463b-materials-final/runs/build-s463-01` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463c-materials-final-01/runs/build-s463c-01` |
| `/runs/test` | `/tmp/levnote-freeze08-s463/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463b-materials-final/runs/test-s463-01` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463c-materials-final-01/runs/test-s463c-01` |
| `/runs/vet` | `/tmp/levnote-freeze08-s463/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463b-materials-final/runs/vet-s463-01` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463c-materials-final-01/runs/vet-s463c-01` |
| `/slot` | `/tmp/levnote-freeze08-s463/slot/go.lock` | `/tmp/levnote-freeze08-s463c-01/slot/go.lock` |
| `/stage_root` | `/tmp/levnote-freeze08-s463/evidence-stage` | `/tmp/levnote-freeze08-s463c-01/evidence-stage` |
| `/write_slots/0/path` | `/tmp/levnote-freeze08-s463/inputs/.localtools/linux-cache/gopath` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/linux-cache/gopath` |
| `/write_slots/1/path` | `/tmp/levnote-freeze08-s463/inputs/.localtools/linux-cache/build` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/linux-cache/build` |
| `/write_slots/2/path` | `/tmp/levnote-freeze08-s463/inputs/.localtools/linux-cache/tmp` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/linux-cache/tmp` |
| `/write_slots/3/path` | `/tmp/levnote-freeze08-s463/inputs/.localtools/linux-cache/telemetry` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/linux-cache/telemetry` |
| `/write_slots/4/path` | `/tmp/levnote-freeze08-s463/home` | `/tmp/levnote-freeze08-s463c-01/home` |
| `/write_slots/5/path` | `/tmp/levnote-freeze08-s463/evidence-stage` | `/tmp/levnote-freeze08-s463c-01/evidence-stage` |

| 衍生环境字段 | 原值 | 新值 |
|---|---|---|
| `HOME` | `/tmp/levnote-freeze08-s463/home` | `/tmp/levnote-freeze08-s463c-01/home` |
| `PATH` | `/tmp/levnote-freeze08-s463/inputs/.localtools/bin:/tmp/levnote-freeze08-s463/inputs/.localtools/go1.27.3/bin:/usr/bin:/bin` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/bin:/tmp/levnote-freeze08-s463c-01/inputs/.localtools/go1.27.3/bin:/usr/bin:/bin` |
| `GOROOT` | `/tmp/levnote-freeze08-s463/inputs/.localtools/go1.27.3` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/go1.27.3` |
| `GOPATH` | `/tmp/levnote-freeze08-s463/inputs/.localtools/linux-cache/gopath` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/linux-cache/gopath` |
| `GOCACHE` | `/tmp/levnote-freeze08-s463/inputs/.localtools/linux-cache/build` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/linux-cache/build` |
| `GOTMPDIR` | `/tmp/levnote-freeze08-s463/inputs/.localtools/linux-cache/tmp` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/linux-cache/tmp` |
| `TMPDIR` | `/tmp/levnote-freeze08-s463/inputs/.localtools/linux-cache/tmp` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/linux-cache/tmp` |
| `TEST_TELEMETRY_DIR` | `/tmp/levnote-freeze08-s463/inputs/.localtools/linux-cache/telemetry` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/linux-cache/telemetry` |
| `GOMODCACHE` | `/tmp/levnote-freeze08-s463/inputs/.localtools/module-cache` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/module-cache` |

| 宿主/复审引用 | 原解析位置 | 新解析位置 |
|---|---|---|
| `host-binding.json` | `/tmp/levnote-freeze08-s463/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463b-materials-final/host-binding.json` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463c-materials-final-01/host-binding.json` |
| `copy-pins.json` | `/tmp/levnote-freeze08-s463/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463b-materials-final/copy-pins.json` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463c-materials-final-01/copy-pins.json` |
| `preflight/report-pins.json` | `/tmp/levnote-freeze08-s463/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463b-materials-final/preflight/report-pins.json` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463c-materials-final-01/preflight/report-pins.json` |
| `preflight/x148x-result.md` | `/tmp/levnote-freeze08-s463/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463b-materials-final/preflight/x148x-result.md` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463c-materials-final-01/preflight/x148x-result.md` |

host-binding/copy-pins 都是 **待 Bodhi 现场生成**的真实物理收据，并非本件工件。新绑定额外包含 revision、base/copy_root/material_root、provenance manifest pin 和制备前后 root 守卫。其相对文件名不变，解析位置、绑定 manifest 摘要及物理 pin 均须新生成；旧预检/授权不可继承。UID/GID、空附加组、五能力集零、NNP、namespace 映射预期及执行位策略不变。

`BODHI-RUNBOOK.md` 已同步两条宿主入口，均指新修订和新 base：

```sh
/usr/bin/python3.12 -I -S /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463c-materials-final-01/prepare-copy.py
/usr/bin/python3.12 -I -S /tmp/levnote-freeze08-s463c-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463c-materials-final-01/host-supervisor.py --stage preflight
```

以上只作 Bodhi 操作入口展示，本轮未执行。

## 6. 与上一修订逐工件差异表

41 件 S463b 原件不改写。新目录 51 件逐项列于下表，完整旧八字段在 previous-revision-pins.json；差异理由与非自引用内容摘要在 revision-diff.json。下表的新摘要均从封存后的最终物理文件读取，含重新生成的证明工件。

| 工件 | 差异 | 旧 SHA-256 | 新 SHA-256 | 原因 |
|---|---|---|---|
| `BODHI-RUNBOOK.md` | 新副本修订/重生成 | `0444dfaa7088a96727ce09bd5c85de327e6a4066a94cc757cb3badfb7385470d` | `e0b138d9efdf9337d770d0b9f305d724b78352bc4079eb89e80a5fd928e30c34` | 同步新修订/新 base/输入分册/待 X148x 候选处置/前置校验/新复审门 |
| `INPUT-CLASSIFICATION.md` | 新增 | — | `10c4b25b84a4aaef354fcccabc50e64e7c90f1b55c1fd535045755fa40869f73` | 新增本修订分类、静态寻址审查、参数差异或旧件保全依据；无运行授权 |
| `S437-DIFF.md` | 新副本修订/重生成 | `72356948eaa8c2ba33d90b4011a5cdea7507c490e4cdecb3c81b983ed90d093d` | `bc1a99255d895d62ac26b135202d22200d7c8f8f6124b869df9074dc83584e29` | 保留 S437 适配基线并同步当前 17401+13 分区和新阶段名 |
| `arrival-audit.json` | 字节不变，独立新文件 | `655422005449796e30bcf1d8e55ea69c5b9ad46fdeaff65ddb4b1cffd5bcbe37` | `655422005449796e30bcf1d8e55ea69c5b9ad46fdeaff65ddb4b1cffd5bcbe37` | 历史依据/审计/判定/载荷原字节复用，新目录内独立文件 |
| `artifact-inventory.md` | 新副本修订/重生成 | `d5c94513795e07b76bb5ca8f547b01beb84cc17f53f01b16856df4ead6b94e8e` | `0e5cf72defdba450d4804b704f827415f2b0370aa1265546c8b8e7775941be5a` | 独立生成本修订封存/读回/自检证据；不能复用旧修订的物理 pin |
| `basis/ctrl-freeze08-prepare-incident-01.md` | 新增 | — | `01aa772052e8606136fe52625358543a2fcdc11137dbd931e07b908dc5639758` | 新增本修订分类、静态寻址审查、参数差异或旧件保全依据；无运行授权 |
| `basis/ctrl-nonroot-probe-20261201.txt` | 字节不变，独立新文件 | `dfa811d6cfd93be9804fdee459d28e31dca85873174ea3c93d3d699287ea2ca1` | `dfa811d6cfd93be9804fdee459d28e31dca85873174ea3c93d3d699287ea2ca1` | 历史依据/审计/判定/载荷原字节复用，新目录内独立文件 |
| `basis/r54-result.md` | 字节不变，独立新文件 | `5a897b4a65da4eb814868bbb735591cb8f13a5e2efa08fa7be9d802d50b9ae6b` | `5a897b4a65da4eb814868bbb735591cb8f13a5e2efa08fa7be9d802d50b9ae6b` | 历史依据/审计/判定/载荷原字节复用，新目录内独立文件 |
| `basis/r55-result.md` | 字节不变，独立新文件 | `6250c09e2ef12a662a70bda6d0de4c310ee4d4887e70648a73b0b9d11fd46939` | `6250c09e2ef12a662a70bda6d0de4c310ee4d4887e70648a73b0b9d11fd46939` | 历史依据/审计/判定/载荷原字节复用，新目录内独立文件 |
| `basis/s463-brief.txt` | 字节不变，独立新文件 | `170084195dce421eb671527bb5ef29080060d25dbc7237bd39a3749e44e75d09` | `170084195dce421eb671527bb5ef29080060d25dbc7237bd39a3749e44e75d09` | 历史依据/审计/判定/载荷原字节复用，新目录内独立文件 |
| `basis/s463b-brief.txt` | 字节不变，独立新文件 | `bf5873be6607e68376eef8308a365cb35564e9e8e2aa0a9f30d81748f0bae6af` | `bf5873be6607e68376eef8308a365cb35564e9e8e2aa0a9f30d81748f0bae6af` | 历史依据/审计/判定/载荷原字节复用，新目录内独立文件 |
| `boundary-probe.py` | 新副本修订/重生成 | `6b883cbd3c785045baa6ecd73e627bd6e0a1e32da4f91accec4a66b533cf89de` | `1a2969415d19c02701b917e13209957e7269b71ddb10bef599a3b0d217ac866f` | 澄清仅项目输入父目录；由新项目清单消除原 goals 路径的非 root open/父目录访问 |
| `command-comparison.json` | 新副本修订/重生成 | `c153b0e8ab7f790cdb4b4729560f4ff6aca91ebf1abed74d3bc7fd029692016a` | `b1d3219d810472b620df1385c5ef67884cb1b1ce842f6389e7aa67beb24dcd52` | 继承原 28 命令对照并搬迁当前路径；新逐条审查见 command-input-audit.json |
| `command-input-audit.json` | 新增 | — | `0eda90da3938fcb6cc2ba745544fd1035891a40a41385f0854f34e0b016e97fc` | 新增本修订分类、静态寻址审查、参数差异或旧件保全依据；无运行授权 |
| `common.py` | 新副本修订/重生成 | `8d066c97638fe8676e18e522ff76a2ac3052f4ef63d9f6f43341d1972bdc83da` | `b2d638d0b989e28561a24be874624ac2ac5ebc1f2a8be27a53e8d62cd0c6b41e` | 新增路径规范/边界校验及 root-only 原地 provenance 守卫，所有 root 守卫纳入 13 件；材料路径验证 |
| `consumed-base-preservation.json` | 新增 | — | `57e730df514c15dfc229028e8dcadb9b6fb114a92a3ed7c3d17242333bc907c5` | 新增本修订分类、静态寻址审查、参数差异或旧件保全依据；无运行授权 |
| `delivery-verification.json` | 新副本修订/重生成 | `6b38cedd19caa685295ecc33036043093f99b0a5400f860440016d82d0ed61e0` | `b8a32d9ead4083edc049b86a70dd0e0d2a96512ea7f0e22b878d2ffa71d71bda` | 独立生成本修订封存/读回/自检证据；不能复用旧修订的物理 pin |
| `drop-exec.py` | 字节不变，独立新文件 | `6d87b332e4a2a604cfe8068570af943133a7226507013d46a03c8fca78a8cce7` | `6d87b332e4a2a604cfe8068570af943133a7226507013d46a03c8fca78a8cce7` | 历史依据/审计/判定/载荷原字节复用，新目录内独立文件 |
| `execution-plan.json` | 新副本修订/重生成 | `ed1d4bd7b7fded2ed5d15b229096cbe8464a35392c2eec15f76fdf241b9aab71` | `87c845cf94cc120b8cf3ff64e5fba910520b1f80980d1e3f9d235fbf474dcc2e` | 28 argv/包/选择器/身份数合同不动，仅新 cwd、环境根、阶段证据路径与分区注记 |
| `host-supervisor.py` | 新副本修订/重生成 | `089e19177674d1d172b1779413b7f875b4dc2738c1b25002ae459a01d1a55b4f` | `a48657a819ec0eb9164d5b4b016eb14e56c97ffbc1098e571312ab941f6d400b` | 绑定新修订/base/路径和 provenance manifest；阶段改名；正式门须 X148x 对分区处置明确裁可 |
| `input-classification.json` | 新增 | — | `b91a5cbc12b52051de5a00ea2b5516c0ce98363b4d5fa21833b3c9c5b47c15c7` | 新增本修订分类、静态寻址审查、参数差异或旧件保全依据；无运行授权 |
| `ledger-worker.py` | 字节不变，独立新文件 | `1940cb733ac35b24bec585def4652cffbc506566b8123b6abf89dbee5b701813` | `1940cb733ac35b24bec585def4652cffbc506566b8123b6abf89dbee5b701813` | 历史依据/审计/判定/载荷原字节复用，新目录内独立文件 |
| `material-pins.json` | 新副本修订/重生成 | `f8c6bc14959cf934881e4f0133dc8c3021956d2ea965499d8cfefb089695a6f2` | `0e9752c29e6f7d89daef2730dbf3e1103fe724e3bddde3c2d7cc6e4f3568e914` | 独立生成本修订封存/读回/自检证据；不能复用旧修订的物理 pin |
| `parameter-diff.json` | 新增 | — | `53ebfc9c37429effec84b5d5da5ec28136b28b831669170aee4fee366aee5351` | 新增本修订分类、静态寻址审查、参数差异或旧件保全依据；无运行授权 |
| `parameters.json` | 新副本修订/重生成 | `0ffdec62fa2b9cfb5c8f4027cb3b75d4c4a1113d93dd4f6908dfb8078ab0877b` | `5482a6f53474fd5ebfe1144a742d40f9cb9ddcda5a7050b049da68a77ea83db5` | 26 项逐叶参数变更及衍生环境/绑定路径重冻，见 parameter-diff.json |
| `pin-self-check.json` | 新副本修订/重生成 | `827e343c9ef07e3c43d6365a1aa5477a84dfc8ac65a57ab9a03f9ac930dc12da` | `74bd948cf2033b9aab6f2acedef5e5db649447d3a50920194c9710d0701c045f` | 独立生成本修订封存/读回/自检证据；不能复用旧修订的物理 pin |
| `prepare-copy.py` | 新副本修订/重生成 | `9657209c9836b959280a7174b45bcd436864e66cb5284325a3e78bc54a99d8fd` | `f409ce7521279dd17218b0a0fde9621476cd280409d49797e840334752310dc0` | 全量只读 validated_plan 屏障先于所有写入；17,401 复制与 13 原地守卫分开；新 host-binding 字段 |
| `preservation-baseline.json` | 新增 | — | `3944117a711eda5878345eac953b9c8eb8327641366dc6d60a6a159bfcb6cad9` | 新增本修订分类、静态寻址审查、参数差异或旧件保全依据；无运行授权 |
| `previous-revision-pins.json` | 新增 | — | `697963e2bb0b001b91b023d1dc73647703d0ea4b20c83c5a6257bd92e1d8cc76` | 新增本修订分类、静态寻址审查、参数差异或旧件保全依据；无运行授权 |
| `prior-material-candidate-pins.json` | 字节不变，独立新文件 | `880eed96f9255e39f5f3a161576c8e96546fffbd698ebfe63ccd141f70c85aa8` | `880eed96f9255e39f5f3a161576c8e96546fffbd698ebfe63ccd141f70c85aa8` | 历史依据/审计/判定/载荷原字节复用，新目录内独立文件 |
| `probe-contract.json` | 新副本修订/重生成 | `6a43164d35267bd8789efb824c5eda7fc5bca98f6488d3d18e0d1f21a06f9f3d` | `56bb6fd33018ec1ee9b0867cde08bf1ba08a9ac41770c5965387ba83de82f3ac` | 17401 副本与13原地守卫范围、未执行声明及待裁可状态同步 |
| `probe-exit0.elf` | 字节不变，独立新文件 | `87858b6b4d11ebf4caff9c548fb26bd9da6dea051cc22b61006afb180c2793a3` | `87858b6b4d11ebf4caff9c548fb26bd9da6dea051cc22b61006afb180c2793a3` | 历史依据/审计/判定/载荷原字节复用，新目录内独立文件 |
| `provenance-attributes.json` | 新增 | — | `ee9d1785d9b03150235689d24054a11890a64e5d429f2a651948071abdc9c73c` | 新增本修订分类、静态寻址审查、参数差异或旧件保全依据；无运行授权 |
| `readback-01.json` | 新副本修订/重生成 | `84424ec3a8fdf30e096e7a4cd4858cc8e49c80d29d92a292f70c8d53e7fabb60` | `737decb12002f476be918560edf77071b922be49e8655b35577645028c9b1f22` | 独立生成本修订封存/读回/自检证据；不能复用旧修订的物理 pin |
| `readback-02.json` | 新副本修订/重生成 | `6a5f193d58c51a9a076dc142123379d3ae33e27f3ee9c43131fd5216cc274e2c` | `297a0017a5958c4b1a41addfd078e2175e8705a14e86a0c46e0550d1ee23e49b` | 独立生成本修订封存/读回/自检证据；不能复用旧修订的物理 pin |
| `receipt-schema.json` | 新副本修订/重生成 | `5fe9dbeb970fa45a624173066a743a9b8fac13e7d37cf1cf7050dc9e49cf4070` | `63c4b946884f3856ded07d2432da5594a1c6e9d967ed38ac762a565058d46be6` | 增加 root provenance guard、host-binding、X148x 处置裁可字段；纯 schema 非真实收据 |
| `reference/execution-plan-frozen.json` | 字节不变，独立新文件 | `f2efeae279d56d760bbf65fb3de94668bfbe76ae9ad800f690dde40ff8184d18` | `f2efeae279d56d760bbf65fb3de94668bfbe76ae9ad800f690dde40ff8184d18` | 历史依据/审计/判定/载荷原字节复用，新目录内独立文件 |
| `reference/external-tools.json` | 字节不变，独立新文件 | `35efd715e9055982a859244af2723107354224d361f9daff872ea1c0120c647e` | `35efd715e9055982a859244af2723107354224d361f9daff872ea1c0120c647e` | 历史依据/审计/判定/载荷原字节复用，新目录内独立文件 |
| `reference/frozen-inputs.json` | 字节不变，独立新文件 | `f75cf26031d1198a941b5ca1472d7a68a2b29f8a16ae05b900748dbd51ce269e` | `f75cf26031d1198a941b5ca1472d7a68a2b29f8a16ae05b900748dbd51ce269e` | 历史依据/审计/判定/载荷原字节复用，新目录内独立文件 |
| `reference/r53-limited-contract.json` | 字节不变，独立新文件 | `a5e8222b87f244714fd205541e5b70d54445dcd35107d01b4dfc135a45580e0a` | `a5e8222b87f244714fd205541e5b70d54445dcd35107d01b4dfc135a45580e0a` | 历史依据/审计/判定/载荷原字节复用，新目录内独立文件 |
| `reference/r53-limited-judge.py` | 字节不变，独立新文件 | `92d25dca74782fb917edd2ddb647c549c44e6d80a0a96bd52d7bc6342b2a85fa` | `92d25dca74782fb917edd2ddb647c549c44e6d80a0a96bd52d7bc6342b2a85fa` | 历史依据/审计/判定/载荷原字节复用，新目录内独立文件 |
| `reference/s434-revision-01/audit-jsonl.py` | 字节不变，独立新文件 | `c68919fb6a2963b6fd7fb260d6fe840482574ee64e4ea8f714d41a9e29324eb4` | `c68919fb6a2963b6fd7fb260d6fe840482574ee64e4ea8f714d41a9e29324eb4` | 历史依据/审计/判定/载荷原字节复用，新目录内独立文件 |
| `reference/s434-revision-01/expected-descendants.json` | 字节不变，独立新文件 | `5943d9d07889feb82216d12de1a5e1da59ed17bd48092315fe5bc85be8effc9b` | `5943d9d07889feb82216d12de1a5e1da59ed17bd48092315fe5bc85be8effc9b` | 历史依据/审计/判定/载荷原字节复用，新目录内独立文件 |
| `reference/s436-runner-fix/s437-supervisor-source.py` | 字节不变，独立新文件 | `a0eca5375a578cb2d7c677544ea06566d212a6b32c51a8e5f3b9e1d2e988f541` | `a0eca5375a578cb2d7c677544ea06566d212a6b32c51a8e5f3b9e1d2e988f541` | 历史依据/审计/判定/载荷原字节复用，新目录内独立文件 |
| `reference/s436-runner-fix/s460-supervisor-bound.py` | 字节不变，独立新文件 | `163038d6751ee31a30b447825c963630e4b637c5b2c176917cdc1a6dde7cd9c4` | `163038d6751ee31a30b447825c963630e4b637c5b2c176917cdc1a6dde7cd9c4` | 历史依据/审计/判定/载荷原字节复用，新目录内独立文件 |
| `review-binding-contract.json` | 新副本修订/重生成 | `ba8cbb93d978fb491e09e1cc6c1b8ac98678da9729028ca8b325e09bec00aade` | `27f57e8a2893ac4f771e6b74aaa72908071a0f883ba32176a5273237b841750a` | 增加 provenance 候选处置、正式裁可证据字段、新布局绑定要求 |
| `revision-diff.json` | 新增 | — | `6aa66de7ba031a1ea034fa2db84145f1c2b7c32c28f28138fb603c2ce67a4faa` | 本差异表不自引用摘要；最终物理 pin 列在 material-pins.json 与报告 |
| `seal-materials.py` | 新副本修订/重生成 | `b41727fbcf07b186afa79f71f3ded61b937339ed3decad24f98b2cd6a43a7c76` | `322a4a8c61516ceae56f3a04aa80c8f240ed2e37fb4a5925fe66b48799a8dc5b` | 本地静态分区/语法/路径屏障AST/28命令/源与旧域与旧base保全审查、create-only 双读回与重建自检 |
| `slot-probe.py` | 字节不变，独立新文件 | `d4a611d55e3e8e086947f340775e269321399734a8af2ba80303b7b168e64ec3` | `d4a611d55e3e8e086947f340775e269321399734a8af2ba80303b7b168e64ec3` | 历史依据/审计/判定/载荷原字节复用，新目录内独立文件 |
| `source-attributes.json` | 新副本修订/重生成 | `13d423cf8408a7c97489f28b20959e82defea573cf505aea6348e4a4e2611a8b` | `83fa9d69afcac61e03553e01795f2c01f8e0d08444af4c172b824bc965aebfbb` | 原 17414 拆为原样17401相对项目行；目录1838原样；旧完整清单原件保留 |
| `static-audit.json` | 新副本修订/重生成 | `7dd1a39c73f7379959a96353b9e5ef59eb0b1204de628fc8df593e97e472313d` | `ce43a94287e8281c322d88ddbe70bb68a0181dcd7d9afe44ca62e52435a02af8` | 独立生成本修订封存/读回/自检证据；不能复用旧修订的物理 pin |

## 7. 新修订 pin 总表（最终物理文件）

所有 **51 件**工件均列于下表。material-pins.json 是 45 件全部可执行/控制/数据/依据材料的权威八字段清单；读回另覆盖该 manifest，共 46 件。6 件自证明/清单不递归自纳入同一 manifest；delivery-verification 与本报告对其另行列 pin，没有排除任何执行或控制输入。

| 工件 | bytes | SHA-256 |
|---|---:|---|
| `BODHI-RUNBOOK.md` | 10561 | `e0b138d9efdf9337d770d0b9f305d724b78352bc4079eb89e80a5fd928e30c34` |
| `INPUT-CLASSIFICATION.md` | 7738 | `10c4b25b84a4aaef354fcccabc50e64e7c90f1b55c1fd535045755fa40869f73` |
| `S437-DIFF.md` | 5758 | `bc1a99255d895d62ac26b135202d22200d7c8f8f6124b869df9074dc83584e29` |
| `arrival-audit.json` | 20623 | `655422005449796e30bcf1d8e55ea69c5b9ad46fdeaff65ddb4b1cffd5bcbe37` |
| `artifact-inventory.md` | 5223 | `0e5cf72defdba450d4804b704f827415f2b0370aa1265546c8b8e7775941be5a` |
| `basis/ctrl-freeze08-prepare-incident-01.md` | 1493 | `01aa772052e8606136fe52625358543a2fcdc11137dbd931e07b908dc5639758` |
| `basis/ctrl-nonroot-probe-20261201.txt` | 891 | `dfa811d6cfd93be9804fdee459d28e31dca85873174ea3c93d3d699287ea2ca1` |
| `basis/r54-result.md` | 4816 | `5a897b4a65da4eb814868bbb735591cb8f13a5e2efa08fa7be9d802d50b9ae6b` |
| `basis/r55-result.md` | 3945 | `6250c09e2ef12a662a70bda6d0de4c310ee4d4887e70648a73b0b9d11fd46939` |
| `basis/s463-brief.txt` | 3786 | `170084195dce421eb671527bb5ef29080060d25dbc7237bd39a3749e44e75d09` |
| `basis/s463b-brief.txt` | 1873 | `bf5873be6607e68376eef8308a365cb35564e9e8e2aa0a9f30d81748f0bae6af` |
| `boundary-probe.py` | 6707 | `1a2969415d19c02701b917e13209957e7269b71ddb10bef599a3b0d217ac866f` |
| `command-comparison.json` | 228769 | `b1d3219d810472b620df1385c5ef67884cb1b1ce842f6389e7aa67beb24dcd52` |
| `command-input-audit.json` | 266876 | `0eda90da3938fcb6cc2ba745544fd1035891a40a41385f0854f34e0b016e97fc` |
| `common.py` | 8773 | `b2d638d0b989e28561a24be874624ac2ac5ebc1f2a8be27a53e8d62cd0c6b41e` |
| `consumed-base-preservation.json` | 5745007 | `57e730df514c15dfc229028e8dcadb9b6fb114a92a3ed7c3d17242333bc907c5` |
| `delivery-verification.json` | 2154 | `b8a32d9ead4083edc049b86a70dd0e0d2a96512ea7f0e22b878d2ffa71d71bda` |
| `drop-exec.py` | 3357 | `6d87b332e4a2a604cfe8068570af943133a7226507013d46a03c8fca78a8cce7` |
| `execution-plan.json` | 550255 | `87c845cf94cc120b8cf3ff64e5fba910520b1f80980d1e3f9d235fbf474dcc2e` |
| `host-supervisor.py` | 34539 | `a48657a819ec0eb9164d5b4b016eb14e56c97ffbc1098e571312ab941f6d400b` |
| `input-classification.json` | 1715 | `b91a5cbc12b52051de5a00ea2b5516c0ce98363b4d5fa21833b3c9c5b47c15c7` |
| `ledger-worker.py` | 7457 | `1940cb733ac35b24bec585def4652cffbc506566b8123b6abf89dbee5b701813` |
| `material-pins.json` | 15149 | `0e9752c29e6f7d89daef2730dbf3e1103fe724e3bddde3c2d7cc6e4f3568e914` |
| `parameter-diff.json` | 24654 | `53ebfc9c37429effec84b5d5da5ec28136b28b831669170aee4fee366aee5351` |
| `parameters.json` | 4025 | `5482a6f53474fd5ebfe1144a742d40f9cb9ddcda5a7050b049da68a77ea83db5` |
| `pin-self-check.json` | 15121 | `74bd948cf2033b9aab6f2acedef5e5db649447d3a50920194c9710d0701c045f` |
| `prepare-copy.py` | 9084 | `f409ce7521279dd17218b0a0fde9621476cd280409d49797e840334752310dc0` |
| `preservation-baseline.json` | 52282 | `3944117a711eda5878345eac953b9c8eb8327641366dc6d60a6a159bfcb6cad9` |
| `previous-revision-pins.json` | 13318 | `697963e2bb0b001b91b023d1dc73647703d0ea4b20c83c5a6257bd92e1d8cc76` |
| `prior-material-candidate-pins.json` | 15905 | `880eed96f9255e39f5f3a161576c8e96546fffbd698ebfe63ccd141f70c85aa8` |
| `probe-contract.json` | 4251 | `56bb6fd33018ec1ee9b0867cde08bf1ba08a9ac41770c5965387ba83de82f3ac` |
| `probe-exit0.elf` | 129 | `87858b6b4d11ebf4caff9c548fb26bd9da6dea051cc22b61006afb180c2793a3` |
| `provenance-attributes.json` | 9834 | `ee9d1785d9b03150235689d24054a11890a64e5d429f2a651948071abdc9c73c` |
| `readback-01.json` | 14948 | `737decb12002f476be918560edf77071b922be49e8655b35577645028c9b1f22` |
| `readback-02.json` | 14948 | `297a0017a5958c4b1a41addfd078e2175e8705a14e86a0c46e0550d1ee23e49b` |
| `receipt-schema.json` | 2909 | `63c4b946884f3856ded07d2432da5594a1c6e9d967ed38ac762a565058d46be6` |
| `reference/execution-plan-frozen.json` | 557201 | `f2efeae279d56d760bbf65fb3de94668bfbe76ae9ad800f690dde40ff8184d18` |
| `reference/external-tools.json` | 1298 | `35efd715e9055982a859244af2723107354224d361f9daff872ea1c0120c647e` |
| `reference/frozen-inputs.json` | 6985758 | `f75cf26031d1198a941b5ca1472d7a68a2b29f8a16ae05b900748dbd51ce269e` |
| `reference/r53-limited-contract.json` | 4527 | `a5e8222b87f244714fd205541e5b70d54445dcd35107d01b4dfc135a45580e0a` |
| `reference/r53-limited-judge.py` | 14385 | `92d25dca74782fb917edd2ddb647c549c44e6d80a0a96bd52d7bc6342b2a85fa` |
| `reference/s434-revision-01/audit-jsonl.py` | 12371 | `c68919fb6a2963b6fd7fb260d6fe840482574ee64e4ea8f714d41a9e29324eb4` |
| `reference/s434-revision-01/expected-descendants.json` | 1988463 | `5943d9d07889feb82216d12de1a5e1da59ed17bd48092315fe5bc85be8effc9b` |
| `reference/s436-runner-fix/s437-supervisor-source.py` | 48265 | `a0eca5375a578cb2d7c677544ea06566d212a6b32c51a8e5f3b9e1d2e988f541` |
| `reference/s436-runner-fix/s460-supervisor-bound.py` | 48468 | `163038d6751ee31a30b447825c963630e4b637c5b2c176917cdc1a6dde7cd9c4` |
| `review-binding-contract.json` | 1441 | `27f57e8a2893ac4f771e6b74aaa72908071a0f883ba32176a5273237b841750a` |
| `revision-diff.json` | 31660 | `6aa66de7ba031a1ea034fa2db84145f1c2b7c32c28f28138fb603c2ce67a4faa` |
| `seal-materials.py` | 15007 | `322a4a8c61516ceae56f3a04aa80c8f240ed2e37fb4a5925fe66b48799a8dc5b` |
| `slot-probe.py` | 1168 | `d4a611d55e3e8e086947f340775e269321399734a8af2ba80303b7b168e64ec3` |
| `source-attributes.json` | 14276911 | `83fa9d69afcac61e03553e01795f2c01f8e0d08444af4c172b824bc965aebfbb` |
| `static-audit.json` | 2135 | `ce43a94287e8281c322d88ddbe70bb68a0181dcd7d9afe44ca62e52435a02af8` |

## 8. 两次读回、重建自检与原件保全结论

1. 本地材料封存：45 项材料＋manifest＝**46 项**，两次八字段读回相同版本 `S463c-final-01`，间隔 **2.064171384 秒**；从最终文件重建 46/46 相符，mismatch＝0。证据为 readback-01.json、readback-02.json、pin-self-check.json。
2. 封存后独立全交付核查：在任何材料写入停止后，对**全部 51 件最终工件**（含所有自证明工件）再做两次八字段读回，间隔 **2.050152266 秒**，51/51 相同，集合无增减；其后从物理文件再次重建 51 项 pin，零不符。两次单调时钟区间：`2458873287356–2458920382415`、`2460970534681–2461143195124`。该最终八字段表见下附录；这两次附加读回没有写回或消费新修订封存器。
3. 12 个 Python 文件仅 AST 解析和 compile（不 exec）；JSON 全可解析；S437 原映射/monitor 段与 R53 原限定 outcome block 关系保持；28/28 argv、包与契约保持。没有把这些写成代码行为、权限或产品通过证据。
4. 全部 **17,401 项目原件＋13 goals 原件**的既有八字段与 owner/xattr 核对一致，1,838 目录集合/身份/owner/xattr 一致。既有 Freeze-08 **132 文件**（S462 51、旧候选 40、S463b 41）与路径集合无变化；S463b 41 件再次按最终封存后的原件复核，零不符。
5. 旧七域 **1878 项**按 S462 既有基线核验无变化。已消费旧 base 的 15,940 件文件及文件集合按本轮只读到场基线核验一致，未操作其权限、属主、ACL 或目录项。新增修订必然改变 Freeze-08 容器目录成员，不把该容器变化混作旧封存文件 pin 漂移。

## 9. 未运行与待回交声明

- **未运行** prepare-copy.py、host-supervisor.py、drop-exec.py、boundary-probe.py、slot-probe.py、ledger-worker.py 或 ELF；未运行制备、边界/身份/槽位/继承/拒写/临时二进制探针，也未执行动态路径负例。
- 正式 Go test **0/28**；go version/list/test/vet/build 均未运行。仅执行本地材料写作/只读静态检查及 `seal-materials.py` 材料封存；没有导入/执行制备器或载荷验证语法。
- **未创建新 base、host-binding、copy-pins、运行目录、预检结果、PASS、具名授权或 A9 关闭声明**。宿主制备与实测仍由 Bodhi 执行；13 件候选处置和最终形态独立预检仍归 X148x。
- S462/S463b/旧候选及旧账原样保留。旧工作树已有产品/测试脏项不认领为本件工作，也未修改；本轮保全以既有输入 pin 为准，不以当前两份内容相同替代历史 pin。

## 附录：51 件最终交付八字段表

此表为封存后附加两次读回及最终重建均相同的完整元数据。内容长度/摘要见上表；device/inode/mode/nlink/mtime_ns/ctime_ns 如下，合起来就是八字段。

| 工件 | device | inode | mode（八进制，含类型） | nlink | mtime_ns | ctime_ns |
|---|---:|---:|---|---:|---:|---:|
| `BODHI-RUNBOOK.md` | 97 | 1516405 | `0o100660` | 1 | 1796061216142931301 | 1796061216142931301 |
| `INPUT-CLASSIFICATION.md` | 97 | 1516467 | `0o100660` | 1 | 1796061216143562819 | 1796061216143562819 |
| `S437-DIFF.md` | 97 | 1516406 | `0o100660` | 1 | 1796061416505156128 | 1796061416505156128 |
| `arrival-audit.json` | 97 | 1516407 | `0o100660` | 1 | 1796061105322309687 | 1796061105323494897 |
| `artifact-inventory.md` | 97 | 1516474 | `0o100660` | 1 | 1796061448504778691 | 1796061448504939702 |
| `basis/ctrl-freeze08-prepare-incident-01.md` | 97 | 1516446 | `0o100660` | 1 | 1796061105594581781 | 1796061105594710755 |
| `basis/ctrl-nonroot-probe-20261201.txt` | 97 | 1516409 | `0o100660` | 1 | 1796061105322675987 | 1796061105323710812 |
| `basis/r54-result.md` | 97 | 1516410 | `0o100660` | 1 | 1796061105322883559 | 1796061105323710812 |
| `basis/r55-result.md` | 97 | 1516411 | `0o100660` | 1 | 1796061105323102718 | 1796061105323710812 |
| `basis/s463-brief.txt` | 97 | 1516412 | `0o100660` | 1 | 1796061105323295668 | 1796061105323710812 |
| `basis/s463b-brief.txt` | 97 | 1516413 | `0o100660` | 1 | 1796061105323494897 | 1796061105323710812 |
| `boundary-probe.py` | 97 | 1516463 | `0o100660` | 1 | 1796061106517820796 | 1796061106517898082 |
| `command-comparison.json` | 97 | 1516452 | `0o100660` | 1 | 1796061106323740990 | 1796061106325327062 |
| `command-input-audit.json` | 97 | 1516466 | `0o100660` | 1 | 1796061216138745664 | 1796061216138745664 |
| `common.py` | 97 | 1516460 | `0o100660` | 1 | 1796061214912501623 | 1796061214912501623 |
| `consumed-base-preservation.json` | 97 | 1516445 | `0o100660` | 1 | 1796061105545740956 | 1796061105549740957 |
| `delivery-verification.json` | 97 | 1516475 | `0o100660` | 1 | 1796061448517513188 | 1796061448517619258 |
| `drop-exec.py` | 97 | 1516417 | `0o100660` | 1 | 1796061105325278607 | 1796061105325278607 |
| `execution-plan.json` | 97 | 1516457 | `0o100660` | 1 | 1796061106433740994 | 1796061106435290542 |
| `host-supervisor.py` | 97 | 1516462 | `0o100660` | 1 | 1796061106505003894 | 1796061106505178346 |
| `input-classification.json` | 97 | 1516449 | `0o100660` | 1 | 1796061106271740987 | 1796061106272970570 |
| `ledger-worker.py` | 97 | 1516420 | `0o100660` | 1 | 1796061105326536706 | 1796061105326536706 |
| `material-pins.json` | 97 | 1516470 | `0o100660` | 1 | 1796061446272755459 | 1796061446273771773 |
| `parameter-diff.json` | 97 | 1516465 | `0o100660` | 1 | 1796061416565523812 | 1796061416565523812 |
| `parameters.json` | 97 | 1516456 | `0o100660` | 1 | 1796061106418830067 | 1796061106419067514 |
| `pin-self-check.json` | 97 | 1516473 | `0o100660` | 1 | 1796061448489755553 | 1796061448490835457 |
| `prepare-copy.py` | 97 | 1516461 | `0o100660` | 1 | 1796061416494961435 | 1796061416494961435 |
| `preservation-baseline.json` | 97 | 1516444 | `0o100660` | 1 | 1796061105371740949 | 1796061105372720056 |
| `previous-revision-pins.json` | 97 | 1516443 | `0o100660` | 1 | 1796061105351740948 | 1796061105352917101 |
| `prior-material-candidate-pins.json` | 97 | 1516423 | `0o100660` | 1 | 1796061105327562607 | 1796061105327562607 |
| `probe-contract.json` | 97 | 1516464 | `0o100660` | 1 | 1796061106530378288 | 1796061106530662224 |
| `probe-exit0.elf` | 97 | 1516425 | `0o100660` | 1 | 1796061105328106064 | 1796061105328106064 |
| `provenance-attributes.json` | 97 | 1516448 | `0o100660` | 1 | 1796061106238356118 | 1796061106238465302 |
| `readback-01.json` | 97 | 1516471 | `0o100660` | 1 | 1796061446328462321 | 1796061446328565686 |
| `readback-02.json` | 97 | 1516472 | `0o100660` | 1 | 1796061448434458957 | 1796061448434558777 |
| `receipt-schema.json` | 97 | 1516459 | `0o100660` | 1 | 1796061106467740996 | 1796061106469289770 |
| `reference/execution-plan-frozen.json` | 97 | 1516428 | `0o100660` | 1 | 1796061105328758423 | 1796061105328758423 |
| `reference/external-tools.json` | 97 | 1516429 | `0o100660` | 1 | 1796061105329631555 | 1796061105329631555 |
| `reference/frozen-inputs.json` | 97 | 1516430 | `0o100660` | 1 | 1796061105334740947 | 1796061105334740947 |
| `reference/r53-limited-contract.json` | 97 | 1516431 | `0o100660` | 1 | 1796061105336094703 | 1796061105336094703 |
| `reference/r53-limited-judge.py` | 97 | 1516432 | `0o100660` | 1 | 1796061105336379911 | 1796061105336379911 |
| `reference/s434-revision-01/audit-jsonl.py` | 97 | 1516434 | `0o100660` | 1 | 1796061105336700062 | 1796061105336700062 |
| `reference/s434-revision-01/expected-descendants.json` | 97 | 1516435 | `0o100660` | 1 | 1796061105337740948 | 1796061105337740948 |
| `reference/s436-runner-fix/s437-supervisor-source.py` | 97 | 1516437 | `0o100660` | 1 | 1796061105338981359 | 1796061105339067308 |
| `reference/s436-runner-fix/s460-supervisor-bound.py` | 97 | 1516438 | `0o100660` | 1 | 1796061105339351505 | 1796061105339351505 |
| `review-binding-contract.json` | 97 | 1516458 | `0o100660` | 1 | 1796061106451987301 | 1796061106452256906 |
| `revision-diff.json` | 97 | 1516468 | `0o100660` | 1 | 1796061416804177811 | 1796061416804311612 |
| `seal-materials.py` | 97 | 1516440 | `0o100660` | 1 | 1796061307465115012 | 1796061307465115012 |
| `slot-probe.py` | 97 | 1516441 | `0o100660` | 1 | 1796061105340010825 | 1796061105340010825 |
| `source-attributes.json` | 97 | 1516447 | `0o100660` | 1 | 1796061106191740984 | 1796061106202740984 |
| `static-audit.json` | 97 | 1516469 | `0o100660` | 1 | 1796061446115755452 | 1796061446117589311 |
