# S413 · A9 批次② View 生命周期

实施者：星驰（S413）  
依据：S381 批次计划及批次①后像  
状态：源码已写，未运行、未注册，待 X141 独立复审。

用户指定的 goals 归档路径 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s413-result.md` 当前为只读文件系统，本次写入未成功；本报告保存在仓库 `tasks/s413-result.md`，未冒称外部归档完成。

## 批次②文件后像

| 文件 | 计划操作 / 前像 | 实际后像 | 偏差 |
|---|---|---|---|
| `native/modules/markdownview/image_reference.go` | `create-only`，前像 ABSENT | 5,859 bytes · SHA-256 `837e46edf99f578c8f149b9d5013005a08511ebdc7517c28f515bcc3d5f4e5e1` | 无；只增加 View 侧请求/lifecycle helper，无渲染接线 |
| `native/modules/markdownview/image_reference_test.go` | `modify`，前像 16,963 bytes · SHA-256 `9ef851fa5a414e0f0f26512822cc4e63ad62f128c9cc9e271a1c6c44e57000bc` | 33,070 bytes · SHA-256 `84526bc768890880dcbe711d41537683aa081530a5cb0ac2af6ebf2e6f1e9fa8` | 无；保留原测试，仅追加 O05–O10 与受控 provider/真实 Buffer 辅助代码 |

实现 helper 通过现有 `Host.BeginResource` 启动请求；缺 provider 或完整捕获授权时拒绝。完成时核对 owner View release 代次、Buffer identity/version/ChangeStamp、SelectionGeneration、完整定向 SelectionSet 与结果 ResourceIdentity；旧/重复结果只释放自身，错误对象原样交给当前披露回调。该 helper 不改文档、历史、选择、焦点或 Changed 链，也不接图片绘制。mounted/input/target 生命周期 lease 的签发与退休仍由受控 provider seam 负责；没有新增合同或替代 `SourceMutationError`。

## 身份逐项对照

| Oracle | 身份 | 状态 | 偏差 |
|---|---|---|---|
| O05 | `TestA9ResourceRequestRequiresCurrentMountedOwner` | NOT_REGISTERED / NOT_RUN | 无 |
| O06 | `TestA9ResourceRequestRejectsBufferStampAndSelectionABA` | NOT_REGISTERED / NOT_RUN | 无 |
| O07 | `TestA9ResourceCompletionRetirementAndDuplicateDelivery` | NOT_REGISTERED / NOT_RUN | 无 |
| O08 | `TestA9ResourceCancellationDoesNotCancelSuccessor` | NOT_REGISTERED / NOT_RUN | 无 |
| O09 | `TestA9ResourceFailureDisclosurePreservesSourceAndHistory` | NOT_REGISTERED / NOT_RUN | 无 |
| O10 | `TestA9ResourceReadSuccessIsNotDocumentEdit` | NOT_REGISTERED / NOT_RUN | 无 |

以上六项按计划位于 `image_reference_test.go`。测试源码内存在函数声明不等同于向 33 身份总账登记；没有登记身份，也没有执行身份。

## 前置 pin 与范围

开工前及收尾回读的批次①三文件 SHA-256 均匹配指定 X141 基线：

| 文件 | SHA-256 |
|---|---|
| `native/ui/editor/contract.go` | `ce07c3b63688f368cf4d002dbe1332b9ae6dcf10fc7fcec71db40a79c6166914` |
| `native/formats/markdown/image.go` | `0e0e72ae7e26fad5202c4559eb1f3b1e354a9a88f48202a61a5560e158dc446c` |
| `native/formats/markdown/image_test.go` | `eed8c1a40dbd3969125f4f32da10e7137e94bb8bc19a3edd0d936e88552ead83` |

批次①文件未修改。未改 `editor.go`、批次③/④文件及其他产品源码。批次②两个文件均逐文件回读并核对 bytes/SHA-256；测试文件差异仅为新增 `crypto/sha256` 导入和文件末尾追加内容。

## 未运行声明

未运行 Go、gofmt、任何测试、身份登记、vet、build 或 worker；未宣称测试通过。仅进行源文件读取、计划/pin 核对、SHA-256/bytes 核对及 `git diff --check` 静态检查。所有六身份保持 **NOT_REGISTERED / NOT_RUN**。X141 独立复审与后续验证仍待完成。
