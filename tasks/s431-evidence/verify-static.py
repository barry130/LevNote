"""S431 text/byte evidence only. Does not execute Go or product code.

Writes only fresh S431 evidence. Lexical checks are not a Go parser/type check.
"""
import difflib
import hashlib
import json
from pathlib import Path
import re

ROOT = Path(__file__).resolve().parents[2]
OUT = ROOT / "tasks/s431-evidence"
TARGETS = ["native/formats/markdown/export.go", "native/formats/markdown/export_bytes_test.go"]
O32 = "TestA9ExportApprovedFallbackPreservesFullSourceAndVisibleWarning"
checks = []


def check(name, ok, detail=None):
    checks.append(dict(name=name, ok=bool(ok), detail=detail))


def pin(path):
    data = (ROOT / path).read_bytes()
    return dict(path=path, bytes=len(data), sha256=hashlib.sha256(data).hexdigest())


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
        elif source[i].isalnum() or source[i] == "_":
            i += 1
            while i < len(source) and (source[i].isalnum() or source[i] == "_"):
                i += 1
        else:
            i += 1
        result.append((source[start:i], start, i))
    return result


def functions(source):
    spans = tokens(source)
    stack, pairs = [], {}
    for value, start, end in spans:
        if value in ("(", "[", "{"):
            stack.append((value, start))
        elif value in (")", "]", "}"):
            opening, offset = stack.pop()
            assert opening == {")": "(", "]": "[", "}": "{"}[value]
            pairs[offset] = end
    assert not stack
    result = {}
    for match in re.finditer(r"^func (?:(\([^\n]+?\)) )?(\w+)\(", source, re.M):
        receiver, name = match.groups()
        body = next(start for value, start, _ in spans if start >= match.end() and value == "{")
        result[(receiver or "") + name] = source[match.start():pairs[body]]
    return result


def write_json(name, value):
    (OUT / name).write_text(json.dumps(value, ensure_ascii=False, indent=2) + "\n")


before = json.loads((OUT / "before-manifest.json").read_text())
pins = {
    TARGETS[0]: (42190, "2af911bd02985a94d694c05a1acfd71b74553cf0464e6eaf82d9d57871122b0e"),
    TARGETS[1]: (42301, "9da7384ad870dacfde123817dd857d3fa06d5ddc4abcdc17238352defacb73ed"),
}
after = [pin(row["path"]) for row in before]
for old, new in zip(before, after):
    path = old["path"]
    if path in TARGETS:
        data = (OUT / "before" / path).read_bytes()
        check("S430-before-pin:" + path, (len(data), hashlib.sha256(data).hexdigest()) == pins[path])
    else:
        check("protected-after-image:" + path, old == new, new)

controls = json.loads((OUT / "controls-before.json").read_text())
for old in controls:
    check("frozen-control:" + old["path"], pin(old["path"]) == old)

old_texts, new_texts = {}, {}
for path in TARGETS:
    old = (OUT / "before" / path).read_bytes()
    new = (ROOT / path).read_bytes()
    old_texts[path], new_texts[path] = old.decode(), new.decode()
    check("UTF8-LF-no-BOM:" + path, not new.startswith(b"\xef\xbb\xbf") and b"\r" not in new)
    old_funcs, new_funcs = functions(old.decode()), functions(new.decode())
    check("lexical-delimiters:" + path, True)
    check("no-function-identity-added-or-removed:" + path, old_funcs.keys() == new_funcs.keys())
    changed = [name for name in old_funcs if old_funcs[name] != new_funcs[name]]
    allowed = ["(s *HTMLSnapshot)renderFallback"] if path == TARGETS[0] else [O32]
    check("only-authorized-function-changed:" + path, changed == allowed, changed)

old_test, new_test = old_texts[TARGETS[1]], new_texts[TARGETS[1]]
begin = new_test.index("\t// Boundary cases stay inside O32.")
end = new_test.index("\t// A cancellation after successful capture", begin)
check("O32-original-body-and-three-CRLF-expectations-byte-exact", new_test[:begin] + new_test[end:] == old_test)
check("no-nested-identities-added", new_test.count("t.Run(") == old_test.count("t.Run("))
batch = json.loads((ROOT / "tasks/s381-a9-refresh-20261129/batches.json").read_text())["batches"][3]
planned = [row["name"] for row in batch["identities"]]
names = re.findall(r"^func (TestA9\w+)\(", new_test, re.M)
check("exact-seven-O27-O33-identities-in-order", names == planned and len(names) == 7, names)
check("plan-remains-not-registered-not-run", all(not row["registered"] and row["actual_terminal"] == "NOT_RUN" for row in batch["identities"]))
check("a9HTMLExport-full-Count-bytes-capacity-digest-helper-preserved", functions(old_test)["a9HTMLExport"] == functions(new_test)["a9HTMLExport"])

# Read the added fixed literals as text; do not run the Go test or exporter.
literal = r'"(?:[^"\\]|\\.)*"'
rows = re.findall(r"\{\s*(" + literal + r"),\s*(" + literal + r"),\s*(" + literal + r"),\s*(\d+),\s*(\d+),\s*\}", new_test[begin:end])
check("eleven-boundary-literal-cases-inside-O32", len(rows) == 11)
expected = [
    ("LF at EOF", 18, 19, 1),
    ("no ending at EOF", 18, 18, 1),
    ("CRLF adjacent block", 18, 20, 2),
    ("LF adjacent block", 18, 19, 2),
    ("CRLF trailing blank line", 18, 20, 1),
    ("CRLF blank lines before next paragraph", 18, 20, 2),
    ("LF blank lines before next paragraph", 18, 19, 2),
    ("CRLF whitespace blank line", 18, 20, 2),
    ("multiline CRLF paragraph", 28, 30, 2),
    ("heading already includes CRLF", 22, 22, 2),
    ("CR at EOF", 18, 19, 1),
]
boundary_evidence = []
for row, (name, parser_end, fallback_end, blocks) in zip(rows, expected):
    actual_name, source, body = map(json.loads, row[:3])
    pre = re.fullmatch(r'<pre class="levnote-resource-source">(.*?)</pre>\n(.*)', body, re.S)
    check("fixed-boundary-literal:" + name, actual_name == name and int(row[3]) == parser_end and int(row[4]) == blocks and pre is not None and pre[1].encode() == source.encode()[:fallback_end])
    boundary_evidence.append(dict(name=name, source_bytes=len(source.encode()), parser_range=[0, parser_end], fallback_range=[0, fallback_end], blocks=blocks, go_executed=False))

old_products = {row["path"]: row for row in json.loads((OUT / "product-before.json").read_text())}
new_products = {p.relative_to(ROOT).as_posix(): pin(p.relative_to(ROOT).as_posix()) for name in ("app", "cmd", "core", "formats", "modules", "ui") for p in (ROOT / "native" / name).rglob("*") if p.is_file()}
changed = sorted(path for path in old_products.keys() | new_products.keys() if old_products.get(path) != new_products.get(path))
check("six-product-roots-only-two-files-changed", changed == sorted(TARGETS), dict(files_before=len(old_products), files_after=len(new_products), changed=changed))

for name, before_dir in (("full.diff", OUT / "before"), ("batch-04-full.diff", ROOT / "tasks/s430-evidence/before")):
    patch = "".join(line for path in TARGETS for line in difflib.unified_diff((before_dir / path).read_text().splitlines(True), new_texts[path].splitlines(True), fromfile="a/" + path, tofile="b/" + path))
    (OUT / name).write_text(patch)

write_json("after-manifest.json", after)
write_json("boundary-literals.json", boundary_evidence)
write_json("static-checks.json", dict(kind="NON_GO_TEXT_BYTES_ONLY", go_executed=False, gofmt_executed=False, registered=False, actual_terminal="NOT_RUN", checks=checks, passed=sum(c["ok"] for c in checks), failed=sum(not c["ok"] for c in checks)))
print(json.dumps(dict(static_pass=sum(c["ok"] for c in checks), static_fail=sum(not c["ok"] for c in checks), failed_checks=[c for c in checks if not c["ok"]], after=[row for row in after if row["path"] in TARGETS], diffs=[pin((OUT / name).relative_to(ROOT).as_posix()) for name in ("full.diff", "batch-04-full.diff")]), ensure_ascii=False))
assert all(c["ok"] for c in checks), "Static evidence check failed; no Go/product execution performed"
