"""Finalize S431 evidence only; no subprocess, Go or product writes."""
import hashlib
import json
from pathlib import Path
import re

ROOT = Path(__file__).resolve().parents[2]
OUT = ROOT / "tasks/s431-evidence"
report = ROOT / "tasks/s431-result.md"


def pin(path):
    data = path.read_bytes()
    return dict(path=path.relative_to(ROOT).as_posix(), bytes=len(data), sha256=hashlib.sha256(data).hexdigest())


after = json.loads((OUT / "after-manifest.json").read_text())
for row in after:
    assert pin(ROOT / row["path"]) == row, row["path"]
    if row["path"].endswith(("/export.go", "/export_bytes_test.go")):
        for phase, manifest in (("before", "before-manifest.json"), ("after", "after-manifest.json")):
            expected = next(r for r in json.loads((OUT / manifest).read_text()) if r["path"] == row["path"])
            data = (OUT / phase / row["path"]).read_bytes()
            assert (len(data), hashlib.sha256(data).hexdigest()) == (expected["bytes"], expected["sha256"])
for row in json.loads((OUT / "controls-before.json").read_text()):
    data = (ROOT / row["path"]).read_bytes()
    assert (len(data), hashlib.sha256(data).hexdigest()) == (row["bytes"], row["sha256"])

text = report.read_text()
for name, size, digest in (
    ("full.diff", 5464, "746a9b304912338c8206fd0ddd10565b245fc620d56cb6967ba25a2bc20c9f2f"),
    ("batch-04-full.diff", 68750, "e80cd8a76e53fc9e99db8315ce01ad99c86781a541c03d6988ce40902dbbed27"),
):
    actual = pin(OUT / name)
    assert actual["bytes"] == size and actual["sha256"] == digest and digest in text

checks = json.loads((OUT / "static-checks.json").read_text())
assert checks["passed"] == 42 and checks["failed"] == 0 and not checks["go_executed"]
links = re.findall(r"\]\(([^)]+)\)", re.sub(r"`[^`]*`", "", text))
for link in links:
    path = report.parent / link.split("#")[0]
    if path.name not in ("artifact-manifest.json", "packaging-check.json"):
        assert path.is_file(), link

result = dict(kind="EVIDENCE_PACKAGING_ONLY", checked_links=len(links), before_after_pins=True, ten_protected_pins=True, parser_and_plan_frozen=True, diff_hashes_match_report=True, static_checks=42, go_executed=False, registered=False, actual_terminal="NOT_RUN", exit_code=0)
(OUT / "packaging-check.json").write_text(json.dumps(result, ensure_ascii=False, indent=2) + "\n")
files = sorted([report] + [p for p in OUT.rglob("*") if p.is_file() and p.name != "artifact-manifest.json"])
index = [pin(path) for path in files]
(OUT / "artifact-manifest.json").write_text(json.dumps(index, ensure_ascii=False, indent=2) + "\n")
for link in links:
    assert (report.parent / link.split("#")[0]).is_file(), link
for row in index:
    assert pin(ROOT / row["path"]) == row
print(json.dumps(dict(**result, indexed_files=len(index)), ensure_ascii=False))
