**X148n · S444-A9-Base-Freeze-04：PREFLIGHT_FAIL。** 上代冻结版本不一致的问题已修复；本代仍有一项启动绑定错误，暂不放行 test。全程只读，未运行 Go、launcher 或 supervisor。

1. **PASS — 冻结完整性与版本一致性。**

   独立读取实际文件，核对 bytes、SHA-256、device、inode、mode、nlink、mtime_ns、ctime_ns：**17,243 件 / 320,744,652 B** 全部匹配；**1,838 个目录**的成员集与身份匹配，递归文件集无增漏。

   两份回读的文件行、目录行、固定工件、core 和 contract 记录完全一致；均指向下列当前物理文件：

   | 工件 | bytes | SHA-256 |
   |---|---:|---|
   | frozen-inputs.json | 6,906,827 | `629584621b773c35f931af955c5ac527ee33a89463a9ff79afe4e5cebaeabfdc` |
   | execution-plan-frozen.json | 555,404 | `180bfa9712becb47eba2fa0222afa5eeec31a37482f9cdd8194ee44134309e17` |

   独立重算文件、目录及 core 的规范 JSON 摘要，均符合记录；两次回读间隔为 **14.994388 秒**。[稳定性摘要](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-04/freeze-stability-summary.json)中的全部文件 pin 与现文件相符。

   八组共 **17,476 条 pin** 核对通过，0 不符；其中 artifact-manifest **44 条**、delivery-pins **45 条**全部匹配。终端文件实算为：

   | 工件 | bytes | SHA-256 |
   |---|---:|---|
   | artifact-manifest.json | 17,437 | `4846bcfc663786f22559fb365e3b2b89b12e3bfa2ce6033779a8d1e2cf5a3c37` |
   | delivery-pins.json | 17,929 | `1c6e11970cf7555d4af8d99cc7efffd1afedbec6c8327c0ad81793f0f399e015` |
   | pin-self-check.json | 14,673,612 | `0178c17e93f7c516efc348b91f035df2a69030cbfbfe49057c3a60c581f99087` |

   launcher 在 contract、artifact、delivery 三处均固定为 **5,069 B / `83b54e8c677661293bd5b56f48024585575eac70de5ba400b463954c7d6198ac`**，八字段一致。

2. **PASS — 代间差异与旧域保全。**

   按 Freeze-02 路径集比对，共同输入为 **17,155 件 / 283,292,735 B**；内容及受检元数据变化仅 `native/app/markdown_image_reference_app_test.go` 一件：108,070→108,047 B，SHA 为 **`b58271d46a714ecf35afdd0cb76c1bfe72267baab41787e4435af9e52b109e38`**，与保存的 X148l 后像逐字节相同。其余 **17,154 件**及全部目录记录一致。

   Freeze-03 的 **17,198 件 / 302,039,973 B** 全部原样继承；本代新增 **45 件 / 18,704,679 B** 准备输入，与 preparation 清单加其自身精确对应。六产品根仍为 **568 件 / 6,950,834 B**。

   独立复核旧 -01/-02/-03 全域 **1,113 件文件、174 个目录**，内容、受检元数据、成员集与保全前像一致。

3. **PASS — 计划与工具。**

   只读调用已审 Python 静态展开函数，重算得到 **1,999 顶层 + 3,541 子例 = 5,540**，零未决，结果与封存展开完全一致。身份字段与 helper 绑定保持一致；仅 PNG/JPEG 两条来源定位由 49→47 行。

   **28 test + 6 vet + 6 build** 的完整 commands 与 Freeze-02/03 一致；test 参数齐全，无 `-failfast`，入口均为 `bash .localtools/native-go.sh`。A9 **33 项**全部在正向白名单；A8 **九项**均被执行前正则排除。

   revision-01 审计器 **12,371 B / `c68919fb…`**、S437 守卫 **48,265 B / `a0eca537…`**，以及静态展开器、输入核验器，均与 Freeze-02/03 原件逐字节相同。

4. **FAIL — 启动报告路径仍绑定旧编号。**

   新域、候选运行名、具名授权及 exact run_dir 检查均存在；`runs`、`preflight` 和 `test-s444-01/02/03` 均未创建。

   但[launcher 第 50 行](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-04/s444-launch-test.py:50)要求：

   ```python
   report_pin['path'] == 'x148m-result.md'
   ```

   第 52 行也只读取 `preflight/x148m-result.md`。[binding contract 第 37 行](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-04/runner-binding-contract.json:37)及两份计划同样保留该旧路径；而 [S444 报告第 48 行](/home/hatch/workspace/projects/LevNote/tasks/s444-result.md:48)明确要求归档 `preflight/x148n-result.md`。因此按本次约定归档的报告会在入口被拒绝。内容门虽已检查 X148n，这一归档路径矛盾仍未闭合。

修正清单：

- 保留 Freeze-04 原件与本次失败结论，在新冻结代统一 launcher、binding contract、两份计划及报告中的当前复审归档路径；生成器应覆盖小写文件名的迁移。
- 定稿后重新完成两次全量回读，再生成稳定性摘要和终端 pins，并复核全部条目。
- 新代独立预检通过、报告归档钉存并取得具名执行授权后，仅可进入 test；vet/build 继续分别等待执行绑定复审。

**报告未落盘：** goals 任务目录与项目 `tasks/` 均实测为只读挂载（`ST_RDONLY=true、W_OK=false`），无法创建 `x148n-result.md`。以上为可直接归档的完整报告正文。