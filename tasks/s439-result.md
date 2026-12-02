# S439 · Markdown HTML memory-limit compile fix

**Result: implemented; Go was not run.** Only `native/formats/markdown/export.go` was edited for the code change. `native/formats/markdown/parser.go` and all other source files were left untouched by this task. The workspace already contained unrelated modifications, including earlier uncommitted changes in `export.go`; the diff below is the complete S439 delta relative to that file's immediate pre-edit contents, not the accumulated working-tree diff against `HEAD`.

## Change

Added a typed helper in `export.go` and used it at both `ReserveChild` sites:

```diff
--- a/native/formats/markdown/export.go
+++ b/native/formats/markdown/export.go
@@ -553,3 +553,10 @@
 }

+func minInt64(a, b int64) int64 {
+	if a < b {
+		return a
+	}
+	return b
+}
+
 // The opt-in resource API is UI-thread-owned pure format work. It neither

@@ -782 +789 @@
-	holder, err := request.ReserveChild(ImageCharge{Memory: memory}, min(int64(HTMLMaxMemory), request.memoryLimit))
+	holder, err := request.ReserveChild(ImageCharge{Memory: memory}, minInt64(int64(HTMLMaxMemory), request.memoryLimit))

@@ -1147 +1154 @@
-	holder, err := request.ReserveChild(ImageCharge{Memory: memory}, min(int64(HTMLMaxMemory), request.memoryLimit))
+	holder, err := request.ReserveChild(ImageCharge{Memory: memory}, minInt64(int64(HTMLMaxMemory), request.memoryLimit))
```

`minInt64` accepts and returns `int64`. Each call compares `int64(HTMLMaxMemory)` with `request.memoryLimit` and passes their smaller value to `ReserveChild`, preserving the intended child memory cap. The parser's `min(int, int) int` remains unchanged.

Line-level locations in the resulting file:

- `export.go:789` (`CaptureHTMLResources`): replace the shadowed `min` with `minInt64`; both operands and the result are `int64`.
- `export.go:1154` (`BeginHTMLResourceWork`): same correction for the second child reservation.
- `export.go:555-560`: define the typed comparison helper.

## `min` / `max` call-site audit

- `export.go:374`: `min(maxListDepth+1, len(block.Items))`. `maxListDepth` is the untyped integer constant `8`; `len` returns `int`. This resolves to package-level `parser.go:569` `min(int, int) int`, and the result is a valid `make` capacity (`int`).
- `export.go:789` and `export.go:1154`: the two reservation calls now resolve to the local `minInt64(int64, int64) int64` helper and match the `ReserveChild` parameter type.
- No `max(...)` calls occur in `export.go`. Package-level `parser.go:562` `max(int, int) int` is not called from this file.

No further same-kind call/type hazard was found in `export.go`.

## Byte record and static checks

The immediate pre-edit file image was **42,789 bytes**, SHA-256 `4be0bce2147c525685e0bfc11a347e7347eda07238a7cd999d8f5244c946ba94`. The resulting file is **42,871 bytes**, SHA-256 `f12d02a717dbb2f83df09f6e06f7c40fc97922a7fb9c8c6d18f311423ca7baa2`. The +82-byte delta consists of the 72-byte helper and two five-byte `min` → `minInt64` identifier expansions. The applied patch changes only those two call expressions and inserts the helper; no other file bytes were edited for S439.

Static self-check: visually checked the helper's braces and `int64` operands/result; searched every `min`/`max` call in `export.go` and checked its package binding; `git diff --check -- native/formats/markdown/export.go` reported no whitespace errors. **No Go command, compiler, formatter, or test was run.** Compilation and tests remain for the new frozen generation as requested.

The goals task directory `/home/hatch/workspace/goals/levnote` is not writable in this workspace, so this report is saved at `tasks/s439-result.md`.
