# S417 结果：A15 Tab 产品修复最小设计

**状态：待 X134 设计复审，未实现。** X134 明确 PASS 前不写产品代码。

设计包：`.localtools/bodhi-continuation/a15-tab-productfix-design-r49-20261129/`

- `DESIGN.md`：接线/解绑时序、准入与拒绝路径、R39/R41 输入屏障、默认 Tab 编辑语义、22 个身份逐项预期、editor.go 必要性判定及实现停写交接点。
- `MANIFEST.sha256` pin：`05a43cdd4a1a56ecc568dc883612a441ff27c75358125345c1b6e7e84c26391a`（`DESIGN.md`）。

设计仅提议修改 `native/app/source_language_rename.go`：在本次展示有效时，对原目标 `d.original.input` 复用现有 `TabNavigation` 接线，并在当前展示的释放路径解绑。校验覆盖展示/presentation、编辑器实例、既有输入门、原 `SourceTarget` 代际及活动预览密封。只交还无修饰 Tab/Shift+Tab；拒绝时按编辑器现有错误路径披露并消费按键，不移焦、不缩进、不反缩进、不重放。判断现有宿主契约足够，未将 `editor.go` 纳入写域。

本段未实现、未改产品/测试文件、未运行 Go 或测试。A15 身份期待值仍待源码实现及之后新代验证，不宣称任何新 PASS。

**交付位置说明：** 用户指定的 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s417-result.md` 当前为只读，写入失败。此文件是工作区内的同名交接副本，不能代替目标目录写入。
