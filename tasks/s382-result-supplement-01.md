**S382 补记 01：三阶段结论不变，test/vet/build 均 NOT_RUN；Go 调用仍为 0。**

主报告的静态 NOT_RUN 目录表遗漏了 `native/modules` 包本身（原脚本只遍历了其子目录）。该包也在原计划 `./modules/...` 范围内，本轮同样未启动。现 create-only 补记如下，不覆盖原报告、原冻结清单、STOP 或证据 manifest。

该包共 8 个静态顶层测试声明，均 0 RUN / NOT_RUN；不是平台筛选或实跑结果。

- `TestImageBuiltinAdapterIsNeutralAndReadOnly`（`native/modules/image_composition_test.go`）：NOT_RUN。
- `TestDecodeImageComposesPNGAndJPEGWithoutPixelCopies`（`native/modules/image_composition_test.go`）：NOT_RUN。
- `TestDecodeImageTransfersRejectionAndCancellation`（`native/modules/image_composition_test.go`）：NOT_RUN。
- `TestDecodeImageUsesDeclaredSizeWithoutReadingFile`（`native/modules/image_composition_test.go`）：NOT_RUN。
- `TestNativeRouteAdapterCapabilitiesTemplateAndSemanticOutline`（`native/modules/native_route_test.go`）：NOT_RUN。
- `TestNativeDrawioRouteCapabilitiesAndTemplate`（`native/modules/native_route_test.go`）：NOT_RUN。
- `TestNativeRouteAdaptersOwnMutableCapabilities`（`native/modules/native_route_test.go`）：NOT_RUN。
- `TestInstalledSourceOutlineFactoryRemainsSchema2Only`（`native/modules/native_route_test.go`）：NOT_RUN。

逐名 JSON 原件：`tasks/s382-evidence/modules-root-not-run-supplement.json`。本补记只纠正静态报表完整性，不启动任何 Go 命令、不重冻或续跑。原证据清单 19/19 成员回读哈希仍相等；新增项归入 `evidence-manifest-02.json`。
