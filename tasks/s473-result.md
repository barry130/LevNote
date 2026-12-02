我无法创建 `tasks/s473-result.md`：当前工作区由环境强制设为只读。以下是可直接保存的报告内容。本轮未修改文件、未运行 Go 或验证。

**S473 只读诊断：`binary.go:322` 的直接 Create**

结论：**等价**，限于二进制图片预览路径的 owner 与异步请求生命周期。它是二进制专用视图入口，不是绕过普通文档挂载流程的格式视图。依据是二进制标签在 `documentView` 一开始就转给 `binaryDocumentView`（[`view.go:620-622`](/home/hatch/workspace/projects/LevNote/native/app/view.go:620)），而图片视图的 owner 和数据有效性由专用 Host 与二进制 token/generation 校验承担。以下结论只针对本次授权范围，不涵盖其他格式 Adapter。

**Adapter 的构造与注入**

- 应用组合根将 `modules.Builtins()` 放入 `a.adapters`（[`app.go:507-516`](/home/hatch/workspace/projects/LevNote/native/app/app.go:507)）；`modules.Builtins()` 包含 `imageview.Adapter()`（[`modules.go:20-27`](/home/hatch/workspace/projects/LevNote/native/modules/modules.go:20)）。
- `imageview.Adapter()` 的 ID 为 `image`，`Create` 只调用 `newView(host)`（[`adapter.go:12-29`](/home/hatch/workspace/projects/LevNote/native/modules/imageview/adapter.go:12)）。
- 二进制配置先清空 Adapter；只有二进制内容已载入且图片插件启用、激活并有编译内核时，才通过 `adapterByID("image")` 注入该 Adapter（[`binary.go:113-144`](/home/hatch/workspace/projects/LevNote/native/app/binary.go:113)）。因此 `binaryDocumentView` 中 `t.Adapter != nil` 的预览分支可达 Adapter 只有 `image`。

**从 Create 到首次 Draw**

[`binary.go:320-325`](/home/hatch/workspace/projects/LevNote/native/app/binary.go:320) 中，先执行 `t.Adapter.Create(a.editorHost(t))` 并将结果赋给 `t.View`，随后调用 `t.View.Draw(...)`。没有调用标准挂载流程的 `attachCreatedView`，也没有在该分支调用 `bindSourceInput`。

这个省略适用于二进制专用路径：二进制标签在标准 `documentView` 分流处提前返回；图片 Adapter 创建的是只读图片视图。其首次 `Draw` 会触发 `requestImage()`（[`imageview/view.go:45-61`](/home/hatch/workspace/projects/LevNote/native/modules/imageview/view.go:45)）。`Create` 返回后 `t.View` 已赋值，所以 Draw 发起的图片请求可以按实际视图身份校验。

**Owner、epoch、seal 与输入绑定**

- **Owner：** 二进制 Host 的 `BeginImage` 与 `ShowSource` 都收到 view owner，并要求 `t.View == owner`（[`reference.go:268-277`](/home/hatch/workspace/projects/LevNote/native/app/reference.go:268)）。`beginImage` 还要求标签仍打开且为当前标签、二进制仍存在、模式为 preview（[`binary.go:208-216`](/home/hatch/workspace/projects/LevNote/native/app/binary.go:208)）。图片请求完成时再核对 tab、view、adapter、mode、插件可用性，以及 binary token 与 generation（[`binary.go:242-265`](/home/hatch/workspace/projects/LevNote/native/app/binary.go:242)）。这承担了该路径所需的 owner 绑定和过期请求防护。
- **格式 Host epoch：** `configureTab` 重新配置时会递增 `formatHostEpoch` 并清除 `formatHostActive`（[`plugins.go:225-249`](/home/hatch/workspace/projects/LevNote/native/app/plugins.go:225)）；但二进制 Host 不捕获或检查这两个字段。该视图的异步有效性使用独立的 `BinaryGeneration` 和 `BinaryToken`（`binary.go:208-216, 242-265`）。所以二进制预览没有沿用标准格式 Host 的 epoch；本路径的请求生命周期由二进制 generation/token 管理。
- **终端 seal：** 标准挂载为文档编辑器捕获并复核 `editorTerminalSeal`（[`view.go:624-646, 762-768`](/home/hatch/workspace/projects/LevNote/native/app/view.go:624)）。二进制图片 Host 不依赖编辑器输入或可变文档缓冲区，也不使用该 seal；图片请求校验的是二进制 token/generation。二进制只读字节编辑器的 seal 出现在其他 flush/权限校验路径（[`app.go:2323-2330`](/home/hatch/workspace/projects/LevNote/native/app/app.go:2323)），不是该 Create/Draw 路径的 Host seal。
- **输入绑定：** `bindSourceInput` 要求 `t.Doc != nil`，否则直接返回（[`source_language.go:886-888`](/home/hatch/workspace/projects/LevNote/native/app/source_language.go:886)）。二进制视图没有 `Doc`，也没有输入编辑能力；二进制 flush 的状态检查明确要求 `inputBinding == nil`（[`app.go:2323-2330`](/home/hatch/workspace/projects/LevNote/native/app/app.go:2323)）。因此此路径没有输入绑定；它通过只读 Host 和 binary 请求身份校验工作。

**与 `view.go` 标准 `mountAdapter` 流程对照**

| 项目 | 二进制图片预览 | 标准文档挂载 |
|---|---|---|
| 入口 | `documentView` 将二进制标签转给 `binaryDocumentView`；直接 Create 后 Draw | `documentView` 中的 `mountAdapter` 创建分支 |
| Adapter | 仅 `image`，由 `configureBinary` 从编译 Adapter 表注入 | 当前文档路由选出的 Adapter |
| Host | `a.editorHost(t)` 的二进制专用 Host：只读、图片读取、切源码 | `editorHostForMount`：文档 buffer、变更通知、引用、场景等契约 |
| attach | 没有；`beginImage`/`ShowSource` 以传入 owner 对照 `t.View` | Create 后赋 `t.View`，再由 `attachCreatedView` 绑定 owner（[`view.go:766-775`](/home/hatch/workspace/projects/LevNote/native/app/view.go:766)） |
| 首次 Draw 前防护 | 创建的是内置 `imageview` 的轻量 view；图片请求在 Draw 启动，并在调用和完成处校验 owner 及 binary 身份 | Create 前后核对文档、路由、模式、buffer stamp、terminal seal 等；attach 后再绑定输入并复核（[`view.go:658-670, 762-795`](/home/hatch/workspace/projects/LevNote/native/app/view.go:658)） |
| owner | 由专用 Host 在 `BeginImage`/`ShowSource` 调用时核对 `t.View` | 由 `attachCreatedView` 写入 `editorHostForMount` 闭包的 owner |
| epoch / active | 不在 Host 回调中检查 `formatHostEpoch`/`formatHostActive`；请求用 binary generation/token | `mountHostEpoch`、`formatHostActive` 参与挂载期与 Host 回调的有效性判定 |
| seal | 图片 Host 不用终端 seal | 挂载前后捕获并复核终端 seal |
| 输入绑定 | `Doc == nil`，没有 source input binding | attach 后调用 `bindSourceInput` 并检查新 binding/epoch |

**最小后续修复范围：** 本次证据支持“等价”，没有据此提出修复范围。预先具名的独审者：**X158**。