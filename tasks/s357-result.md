# S357 · 星驰 · X61 启动日执行包交付

日期：2026-11-28。状态：**DOCUMENT_ONLY / NOT_EXECUTED / NO_SIGNATURE_CREATED**。

完整规程已落盘：

[`x61-launch-execpack-20261128.md`](../.localtools/bodhi-continuation/a7-candidate/x61-launch-execpack-20261128.md)

- 项目相对路径：`.localtools/bodhi-continuation/a7-candidate/x61-launch-execpack-20261128.md`
- bytes：61,680。
- raw SHA-256：`38941665695604ba2c7c1c63c1df1c6866771f12656336063b733331a0d89454`。

已先通读具名启动授权，并核对 rev1、S354、第二十二审、W20 `generate-instance.py` / `entry_wiring.py` / `entry-controller.py`、W21生成规则/rebind/launcher、v3 materialize及两套wait源程序。此工作区 rev1 实文件在项目根 `a7-candidate/x61-launch-control-runbook-20261128-rev1.md`，证据根下同名路径不存在；包内已明确解析，未自行复制或更换治理原件。

执行包覆盖：排他创建EPI/调用域及空evidence父的顺序；八件接受源→新物化→alias；W21后继policy→原rebind→static；13项runtime挂载；namespace内17,494项源/目标分账重建、目录和支持树核验与目标封印；原生FORMAL合同及双验；Root生产签件请求/准确发布路径；rev1第一节18行现场门、消费pins矩阵和scope计数；Bodhi签署时机与实读Root pin；H→A/P→M正式launcher入口与argv/env/cwd；静态预算及原D建议14,400秒的分项依据；三份外部wait签署；B全状态归档与四分差异；单attempt失败封存。

源码确认：生产仍执行W20 `formal-proposal`，没有另一个production/formal子命令。其原生合同保留unsigned/no-authority声明，生产差异在随后独立Root/Bodhi签署及执行，不能改生成器声明、手造合同或复用S354旧inode/D。CONTROL不挂载；原始origin放受保护的`/var/lib/levnote-controller/x61-original-calls/<call-id>/`，CONTROL只收归档。AUTH先只封D叶，待两签件发布后整体封只读。

**必须据实回报的接口不一致：** 包§12.1 `WAIT-PARENT-INTERFACE`指出，rev1要求supervisor的真实父exec到freeze外部wait CLI并写独立JSON；获准`/pa/e6-external-parent.py`却固定exec另一套`/pa/external_wait_record.py`，两者参数/schema不同，无切换接口。不能让组外进程伪造真实父WAITED。本包完整列出准确源码、两套argv和可提交的承接口径；未擅改八件、放宽规程或宣称已解决。执行时该门未获具名处理依据则停在current-control及正式child之前；这不是重新申请已签发的X61总体授权，也不撤销治理RELEASE。

仅做文档静态核验：7个Python代码块可解析，4个Bash块通过`bash -n`，18行清单齐全，围栏配对、引用输入摘要及13挂载/143运行叶/140与10表计数按源件核对。未运行块中的业务动作。没有创建X61 EPI、CASE或固定别名，没有物化、生成合同、mount、setpriv、探针、Go、正式链、签署或推送。以上现场动作均由执行者按规程另行据实记录。
