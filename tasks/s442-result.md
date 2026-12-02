# S442 · A9 批次③测试文件编译缺陷修复与静态清扫

复审者：X148（编号 X148l）。本轮按 X148k 裁定执行。工程源码写域严格限于
`native/app/markdown_image_reference_app_test.go`；`native/app/assets.go` 与
`native/app/reference.go` 只读清扫、未修改。

## 报告位置

指定 goals 任务目录 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/`
实测不可写（`test -w` 失败）；按裁定回退写入项目 `tasks/s442-result.md`。

## 修复结果

仅完成三项指定字节修改：

1. 删除普通导入 `"image"`。
2. 删除普通导入 `"image/png"`。
3. 仅把原第 1879 行条件中的 `*changes != 1` 改为 `changes != 1`。

条件的另一半 `tab.Doc.Buffer.String() != wantBody`、完整失败消息及严格的
`changes != 1` 计数约束均保留。未添加空白导入、虚假引用，未改动其他正确的
`*changes` 解引用，也未放宽计数条件。

## 前后像与完整 diff

| 像 | bytes | SHA-256 |
|---|---:|---|
| 修复前 `markdown_image_reference_app_test.go` | 108,070 | `6eaf29eff095b3dd643a90f515c0ecaad8bb12e1c8fae031781909d8c0c52830` |
| 修复后 `markdown_image_reference_app_test.go` | 108,047 | `b58271d46a714ecf35afdd0cb76c1bfe72267baab41787e4435af9e52b109e38` |
| 完整 diff 文件 | 1,006 | `6b9f7dc36bbe0c2c15e6b70b0324ef3352cb9000fd137c506df4450ff6fe3614` |

前像：[before/native/app/markdown_image_reference_app_test.go](s442-evidence/before/native/app/markdown_image_reference_app_test.go)；后像：[after/native/app/markdown_image_reference_app_test.go](s442-evidence/after/native/app/markdown_image_reference_app_test.go)；完整 diff：[markdown_image_reference_app_test.diff](s442-evidence/markdown_image_reference_app_test.diff)。

```diff
--- native/app/markdown_image_reference_app_test.go.before
+++ native/app/markdown_image_reference_app_test.go.after
@@ -8,8 +8,6 @@
 	"encoding/json"
 	"errors"
 	"fmt"
-	"image"
-	"image/png"
 	"io/fs"
 	"os"
 	"path/filepath"
@@ -1876,7 +1876,7 @@
 			t.Fatalf("literal percent/path suffix changed: href=%q path=%q", receipt.Href, receipt.Path)
 		}
 		wantBody := strings.Replace(a9AssetSource, "旧", "![图片]("+receipt.Href+")", 1)
-		if tab.Doc.Buffer.String() != wantBody || *changes != 1 { t.Fatal("fixed source did not receive one exact byte preserving reference") }
+		if tab.Doc.Buffer.String() != wantBody || changes != 1 { t.Fatal("fixed source did not receive one exact byte preserving reference") }
 		if !a.Save(tab, false) { t.Fatalf("real App save failed: %s", a.Message) }
 		wantDisk := append([]byte{0xef, 0xbb, 0xbf}, []byte(wantBody)...)
 		if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, wantDisk) { t.Fatal("save rewrote BOM, CRLF, or unrelated bytes", err) }
```

删除两个导入后，文件总行数从 1,925 变为 1,923，所以原第 1879 行条件在后像
显示为第 1877 行；这是同一处单一条件修改。

## 批次③静态清扫（只读）

清扫范围为修复前的三件文件共 3,392 行（`assets.go` 1,145、`reference.go`
322、测试文件 1,925）；未运行 Go。清扫逐项检查导入使用、指针解引用、参数／
返回值／赋值类型与符号定义，并只读追踪了 `editor.Host`、A9 resource contract、
`markdown.ImageReservation`、图片路径／引用规划及 mounted Markdown View gate。

| 文件／位置 | 检查项 | 结果与依据 |
|---|---|---|
| `native/app/assets.go:3-19` | 导入使用 | **PASS**。`context`、`crypto/sha256`、`encoding/json`、`errors`、`fmt`、`io`、`io/fs`、`math`、`os`、`strings`、`time`、`unicode/utf8` 及三个项目包均在本文件有对应标识符使用。 |
| `native/app/assets.go:25-121` | 字段与指针类型 | **PASS**。`assetFile`、`assetIO`、`assetLease`、`assetPublication`、`assetTarget` 的字段类型与调用点一致；`*editor.ResourceError`、`*markdown.ImageReservation`、`*assetOwnedFile` 解引用对象均由对应指针字段／变量提供。 |
| `native/app/assets.go:332-913` | 参数／返回值／赋值 | **PASS**。`assetIO` 注入函数、`assetLease` 额度转换、`publishReserved`／`insertReferenceReserved` 返回值，以及 `markdown.ValidateImage`、`PlanImageReference`、`ImageByteToUTF16` 的参数和返回值均与只读契约定义一致。 |
| `native/app/assets.go:925-1103` | lifecycle contract 与符号 | **PASS**。`assetResourceAuthority` 的 `issue/current/watch/retire` 与测试 provider 对齐；`BeginImageReferenceResource` 的接口签名与 `modules/markdownview` 导出方法对齐；`editor.Resource*`、`text.*`、`markdown.*` 引用均可在契约文件中找到定义。 |
| `native/app/reference.go:3-12` | 导入使用 | **PASS**。`errors`、`net/url`、`path`、`path/filepath`、`reflect`、`strings`、`core/text`、`ui/editor` 均有使用。 |
| `native/app/reference.go:179-265` | Host 字段与回调类型 | **PASS**。新增 `SourceMutationError` 是 `editor.Host` 中定义的 `func(editor.View) error`；`Changed`、`DraftRecoveryChanged`、`BeginScene`、`ShowSource` 的现有赋值也与 Host 契约一致。 |
| `native/app/reference.go:268-322` | 解引用与符号 | **PASS**。`*adapter.SceneEngine` 对应 `*editor.SceneCapability`，`reflect.ValueOf(*input)` 的 `input` 为 `*editor.Editor`；`beginImage`、`beginScene`、`setMode`、`activateOutlineAnchor`、`recoverDraft`、`tabIsOpen` 等符号均有定义。 |
| `native/app/markdown_image_reference_app_test.go:3-20` | 导入使用 | **PASS**。`image` 与 `image/png` 已删除；其余导入均有实际包标识符使用。字符串 MIME 值不构成 Go 导入使用。 |
| `native/app/markdown_image_reference_app_test.go:430-706` | 测试 provider 类型 | **PASS**。`a9AssetIO` 闭包满足 `assetIO` 字段签名；`a9JointProvider` 的 lease、request、result、watch 回调与 `assetResourceAuthority`／`editor.Resource*` 定义一致。 |
| `native/app/markdown_image_reference_app_test.go` 全文 | 解引用对象 | **PASS**。除已修复的原第 1879 行外，`*changes`、`*f.changes`、`*changes2`、`*failureChanges` 等都来自 helper 返回的 `*int` 或结构体指针字段；`*adapter`、`*resource`、`*pathError` 等也与声明类型一致。其余指针解引用未发现把 `int`、值结构体或非指针对象当指针使用的情况。 |
| 三件文件全文 | 符号定义存在性 | **PASS**。未发现未定义的包符号、类型、方法、字段或本地 helper 引用。 |

**清扫发现：0 项。** 因此 `assets.go`、`reference.go` 没有需要提交控制方另定
写域的必须修复项；两件文件本轮保持只读。

清扫时记录的当前只读文件像为：`assets.go` 56,152 bytes，SHA-256
`dda619351ab73c832e38db978004d3e319677a7a98b89fde6a9bcfc0a8a0648c`；
`reference.go` 11,656 bytes，SHA-256
`369c3cbf8fbeeb66b260ab07e83705908f367e853fd3310622e20662a345c519`。

## 未运行声明

本轮未运行 Go、`go test`、`go vet`、`go build` 或 Go 格式化工具；没有编译、测试
或运行时通过声明。仅进行了文件读取、静态搜索、字节复制／比较、SHA-256 与 diff
核对。修复后的真实编译与测试留待 X148l 复审及控制方后续授权。
