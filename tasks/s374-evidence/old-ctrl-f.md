# S374 · 旧 Ctrl+F 缺陷前像（落笔前）

2026-11-29；写者星驰。原始七文件、一个新增缺席、四个只读保护文件见
`before.json` 和 `before/`。均独立字节副本，非硬链接；live 七文件与 S240
前像相符。UTF-8 无 BOM、LF，无 CRLF。未写候选或 validation6。

本记录区分源码实测与运行实测：**源码路径已逐行实测；运行实测/RED 为
NOT_RUN**。R35 Q2 和本次任务明确禁止 RED/GREEN/vet/build，本环境没有
另获授权的 GUI 实测；不能将下述分支观测冒充实际 Ctrl+F 运行失败。

## 后续获准时的复现步骤

1. 用 `newSearchTextApp` 建立文本 App，将 Doc/Editor 同时指向
   `text.NewWithLimit("a", 1)`；先编辑并 Undo 留 redo，设置反向选择。
2. 在真实 `ui.NewTester(a.View, 1180, 780)` 中聚焦“文档编辑区”，通过已安装
   原生文本客户端设置超限的首个 preedit（🙂）。确认 `InputActionError()`
   返回原 `SizeLimitError`，`CompositionActive()==false`、无 mark/Buffer group。
3. 先保存 ShowFind、面板/控件身份、Query、Replacement、选项、FindIndex、
   cache、generation、focus intent、源 stamp/selection/history、当前及 pending focus。
4. 真实 `tester.Key(ui.Cmd, ui.KeyF)`，断言不得开启查找、不得聚焦“查找内容”，
   只允许当前 Message。用同一个
   `TestHostFindFocusRoutesRejectWithoutPanelOrFocusEffects` 身份取得 RED。
5. 对重复 Ctrl+F、活动栏按钮、`navigation.find`（含已开 palette、插件面板）
   做对照。解除拒绝后普通帧不得自动重放；显式重试才可成功。

## 本次落笔前实际观测（静态，不是 RED）

- `view.go:601–603` 的真实 Ctrl+F caller 调 `openFind()`；保护段未动。
- `search_navigation.go:111–135` 的 `openFind()` 调组合布尔检查，然后直接
  ShowFind / requestFindFocusAt；该函数 `InputActionError` 调用数 **0**、
  `HostFindFocusError` 调用数 **0**。因此上述 markless retained 拒绝不在其判据中。
- `requestFindFocusAt` 调 `input.CancelFocus()`；旧兑现只核四元组，未核 View、
  Scene epoch 或 Buffer version。
- `command_palette.go:41` 在 openFind 前执行 `ShowPlugins=false`；其处理器在
  `command.run` 前关闭 palette。`workbench_chrome.go:140–142` 同样先关插件。
- Scene 旧文件未实现 HostFindFocusGuard；completion 只保存 Warning.Message，
  丢弃 Code，不能按 LABEL_TRUNCATED 判定。
- 既有 `native/ui/editor/input_admission_test.go:147–195` 提供真实 installed-client
  首次无 mark 拒绝 fixture 的可复用原理；本次仅阅读，没有执行该测试。

运行命令、stdout/stderr、exit：均无；实际 RED 尚欠，不能报 PASS/FAIL。

## 实施后的复现交接补充（不回填运行结果）

上文“源码实测”仅指逐行静态核查，不是 GUI 实测或 Go 运行证据。当前
Routes 源码通过公开的真实 `Editor.SetMarkedText` 建立主 Editor retained
refusal，再走真实 App `tester.Key(ui.Cmd, ui.KeyF)`；未使用 fake 主 guard。
它没有访问 Editor 私有的 installed-client 字段，不能将其表述为已完成
installed-client 运输链的实测。首轮断言先检查 retained SizeLimitError 及无
活动组合，再比较面板、焦点和完整源状态；新增用例尚未执行。

获准补 RED 时，应在新的独立旧产品副本中仅叠放本次后像的
`native/app/find_keyboard_test.go`（包含本文件内的两个 snapshot helper），
其余产品源码仍用已保存前像及原基线依赖。同一个 Routes 身份先执行旧
Ctrl+F 路由，保留真实“面板/焦点发生变化”的断言失败、双流、退出及监督
收据。不要把另外两个 App 新测试一起叠到旧源码：它们引用新增 helper，
缺符号编译错误不算 RED。此为未来执行者的输入构造说明，本次未建立运行根、
未生成或执行 Go 命令，也未正式登记身份。
