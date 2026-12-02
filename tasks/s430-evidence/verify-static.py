"""S430 evidence only: no Go, formatter, subprocess, product writes or execution.

This is a lexer/digest/text check, NOT a Go parser/type checker or product test.
Only this task's new evidence files are written.
"""
import difflib
import hashlib
import json
import pathlib
import re

ROOT = pathlib.Path(__file__).resolve().parents[2]
OUT = ROOT / "tasks/s430-evidence"
TARGETS = ["native/formats/markdown/export.go", "native/formats/markdown/export_bytes_test.go"]
checks = []


def check(name, condition, detail=None):
    checks.append({"name": name, "ok": bool(condition), "detail": detail})


def pin(path):
    data = (ROOT / path).read_bytes()
    return {"path": path, "bytes": len(data), "sha256": hashlib.sha256(data).hexdigest()}


def tokens(source):
    result = []
    i = 0
    while i < len(source):
        if source[i].isspace():
            i += 1
            continue
        start = i
        if source.startswith("//", i):
            i = source.find("\n", i)
            if i < 0:
                break
            continue
        if source.startswith("/*", i):
            end = source.find("*/", i + 2)
            assert end >= 0, ("unclosed comment", i)
            i = end + 2
            continue
        if source[i] in "\"'`":
            quote = source[i]
            i += 1
            while i < len(source) and source[i] != quote:
                assert quote == "`" or source[i] != "\n", ("newline in literal", start)
                i += 2 if quote != "`" and source[i] == "\\" else 1
            assert i < len(source), ("unclosed literal", start)
            i += 1
            result.append((source[start:i], start, i))
            continue
        if source[i].isalnum() or source[i] == "_":
            i += 1
            while i < len(source) and (source[i].isalnum() or source[i] == "_"):
                i += 1
        else:
            i += 1
        result.append((source[start:i], start, i))
    return result


def balanced(source):
    stack = []
    pairs = {}
    for value, start, end in tokens(source):
        if value in ("(", "[", "{"):
            stack.append((value, start))
        elif value in (")", "]", "}"):
            opening, offset = stack.pop()
            assert opening == {")": "(", "]": "[", "}": "{"}[value], (start, opening, value)
            pairs[offset] = end
    assert not stack, stack
    return pairs


def functions(source):
    pairs = balanced(source)
    spans = tokens(source)
    result = {}
    for match in re.finditer(r"^func (?:(\([^\n]+?\)) )?(\w+)\(", source, re.M):
        receiver, name = match.groups()
        body = next(start for value, start, _ in spans if start >= match.end() and value == "{")
        result[(receiver or "") + name] = source[match.start():pairs[body]]
    return result


before = json.loads((OUT / "before-manifest.json").read_text())
after = [pin(item["path"]) for item in before]
for old, new in zip(before, after):
    if old["path"] not in TARGETS:
        check("protected-after-image:" + old["path"], old == new, new)

batch = json.loads((ROOT / "tasks/s381-a9-refresh-20261129/batches.json").read_text())["batches"][3]
patch = []
for item in batch["files"]:
    path = item["path"]
    old = (OUT / "before" / path).read_bytes()
    new = (ROOT / path).read_bytes()
    check("planned-before-image:" + path, len(old) == item["bytes"] and hashlib.sha256(old).hexdigest() == item["sha256"])
    check("UTF8-LF-no-BOM:" + path, not new.startswith(b"\xef\xbb\xbf") and b"\r" not in new)
    old_text, new_text = old.decode(), new.decode()
    old_funcs, new_funcs = functions(old_text), functions(new_text)
    check("balanced-lexical-delimiters:" + path, True)
    allowed = {"renderInline", "renderHTML", "renderList", "renderTable"} if path.endswith("export.go") else set()
    preserved = [name for name, value in old_funcs.items() if name not in allowed and new_funcs.get(name) == value]
    check("original-function-preservation:" + path, len(preserved) == len(old_funcs) - len(allowed), preserved)
    patch.extend(difflib.unified_diff(old_text.splitlines(True), new_text.splitlines(True), fromfile="a/" + path, tofile="b/" + path))

test_source = (ROOT / TARGETS[1]).read_text()
old_test_source = (OUT / "before" / TARGETS[1]).read_text()
old_names = re.findall(r"^func (Test\w+)\(", old_test_source, re.M)
new_names = re.findall(r"^func (Test\w+)\(", test_source, re.M)
expected = [item["name"] for item in batch["identities"]]
added = [name for name in new_names if name not in old_names]
check("exact-seven-reserved-identities-in-order", added == expected, added)
check("no-new-nested-identities", "t.Run(" not in test_source[len(old_test_source):])
check("unregistered-not-run-plan-unchanged", all(not item["registered"] and item["actual_terminal"] == "NOT_RUN" for item in batch["identities"]))
all_tests = []
for file in (ROOT / "native/formats/markdown").glob("*_test.go"):
    all_tests.extend(re.findall(r"^func (Test\w+)\(", file.read_text(), re.M))
check("no-duplicate-package-test-names", len(all_tests) == len(set(all_tests)))

oracle = json.loads((ROOT / ".localtools/bodhi-continuation/a7-candidate/agenda-prep-20261126/a9-s1-execprep-r1-20261126-01/oracle.json").read_text())["fixed_expectations"]["F-EXPORT"]
for name, key in {"a9HTMLSource": "legacy_source", "a9HTMLLegacy": "legacy_html", "a9HTMLPNG": "new_png_html", "a9HTMLMermaidSource": "fallback_source", "a9HTMLFallback": "fallback_html", "a9HTMLFixedWarningJSON": "warning_json"}.items():
    raw = re.search(r"const " + name + r" = (\"(?:[^\"\\]|\\.)*\"|`[^`]*`)", test_source)[1]
    value = raw[1:-1] if raw.startswith("`") else json.loads(raw)
    check("independent-F-EXPORT-literal:" + name, value == oracle[key], {"bytes": len(value.encode())})

source = (ROOT / TARGETS[0]).read_text()
api = source[source.index("// The opt-in resource API"):]
check("no-format-layer-host-import", all(name not in source.split(")", 1)[0] for name in ["native/app", "native/ui", '"os"', '"net/http"']))
check("model-reservation-before-parse", api.index("request.ReserveChild(") < api.index("s.doc = Parse("))
check("explicit-shared-parent-and-HTML-child-cap", "min(int64(HTMLMaxMemory), request.memoryLimit)" in api)
check("capture-full-validates-image", "ValidateImage(ctx, mime, input.Payload, holder)" in api)
for name in ["(s *HTMLSnapshot)Count", "(s *HTMLSnapshot)Export"]:
    fn = functions(source)[name]
    check("no-acquisition-or-parse-in-" + name, not any(word in fn for word in ["Parse(", "ValidateImage(", "DecodeImage(", "BeginHTMLResourceWork(", "Open(", "ReadFile("]))

prior_products = json.loads((OUT / "product-before.json").read_text())
current_products = [pin(str(file.relative_to(ROOT))) for base in ["native/app", "native/cmd", "native/core", "native/formats", "native/modules", "native/ui"] for file in sorted((ROOT / base).rglob("*")) if file.is_file()]
old_map = {item["path"]: item for item in prior_products}
new_map = {item["path"]: item for item in current_products}
changed = sorted(path for path in old_map.keys() | new_map.keys() if old_map.get(path) != new_map.get(path))
check("only-two-product-files-changed", changed == sorted(TARGETS), changed)

(OUT / "full.diff").write_text("".join(patch))
(OUT / "after-manifest.json").write_text(json.dumps(after, indent=2) + "\n")
(OUT / "static-checks.json").write_text(json.dumps({"kind": "NON_GO_STATIC_ONLY", "go_executed": False, "gofmt_executed": False, "registered": False, "actual_terminal": "NOT_RUN", "checks": checks, "pass": sum(c["ok"] for c in checks), "fail": sum(not c["ok"] for c in checks)}, indent=2, ensure_ascii=False) + "\n")
print(json.dumps({"static_pass": sum(c["ok"] for c in checks), "static_fail": sum(not c["ok"] for c in checks), "failed_checks": [c for c in checks if not c["ok"]], "go_executed": False, "changed_products": changed}, ensure_ascii=False))
assert all(c["ok"] for c in checks), "Static evidence check failed; no Go/product execution was performed"
