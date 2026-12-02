"""S374 read-only source audit; writes evidence only, never product source.

Run from the LevNote root. This is byte/text accounting, not a Go parser,
compiler, identity registration, test run, source freeze or independent review.
Output files and after/ are create-only; use a new evidence root for a rerun.
"""

from pathlib import Path
from datetime import datetime, timezone
import difflib
import hashlib
import json
import re


ROOT = Path.cwd()
OUT = ROOT / "tasks/s374-evidence"
PREP = ROOT / ".localtools/bodhi-continuation/a8s1-execution-prep-20261126-01"
CANDIDATE = ROOT / ".localtools/bodhi-continuation/a7-candidate/tree"


def digest(data):
    return hashlib.sha256(data).hexdigest()


def metadata(path):
    assert not path.is_symlink(), path
    data = path.read_bytes()
    data.decode("utf-8")
    stat = path.stat()
    return {"path": str(path.relative_to(ROOT)), "bytes": len(data),
            "sha256": digest(data), "bom": data.startswith(b"\xef\xbb\xbf"),
            "crlf": data.count(b"\r\n"), "lf": data.count(b"\n"),
            "bare_cr": data.count(b"\r") - data.count(b"\r\n"),
            "inode": stat.st_ino, "device": stat.st_dev, "nlink": stat.st_nlink}


def mask_comments_and_strings(source):
    output = list(source)
    i = 0
    while i < len(source):
        start = i
        if source.startswith("//", i):
            end = source.find("\n", i)
            end = len(source) if end < 0 else end
        elif source.startswith("/*", i):
            end = source.find("*/", i + 2)
            assert end >= 0, "unclosed comment"
            end += 2
        elif source[i] in "\"'`":
            quote = source[i]
            i += 1
            while i < len(source):
                if quote != "`" and source[i] == "\\":
                    i += 2
                    continue
                if source[i] == quote:
                    break
                i += 1
            assert i < len(source), "unclosed quoted text"
            end = i + 1
        else:
            i += 1
            continue
        for j in range(start, end):
            if source[j] != "\n":
                output[j] = " "
        i = end
    return "".join(output)


def function_texts(source):
    masked = mask_comments_and_strings(source)
    stack = []
    pairs = {")": "(", "]": "[", "}": "{"}
    for i, char in enumerate(masked):
        if char in "([{":
            stack.append(char)
        elif char in ")]}":
            assert stack and stack.pop() == pairs[char], ("unbalanced", i)
    assert not stack, "unbalanced final delimiter"
    result = {}
    for match in re.finditer(r"^func (\w+)\([^\n]*", masked, re.M):
        start = masked.index("{", match.start())
        depth, end = 1, start + 1
        while depth:
            if masked[end] == "{":
                depth += 1
            elif masked[end] == "}":
                depth -= 1
            end += 1
        name = match.group(1)
        assert name not in result, name
        result[name] = source[match.start():end]
    return result


def main():
    before = json.loads((OUT / "before.json").read_text())
    result = {"time": datetime.now(timezone.utc).isoformat(),
              "writer": "S374 星驰", "kind": "STATIC_SELF_CHECK_ONLY",
              "registration": "HOLD / NOT_REGISTERED",
              "red_green_vet_build": "HOLD / NOT_RUN",
              "go_and_gofmt_invocations_by_s374": 0,
              "compiler_or_typecheck": "NOT_RUN",
              "files": [], "protected": [], "candidate_before_matches": [],
              "preparation_18_matches": [], "old_test_body_changes": [],
              "added_proposed_names": [], "new_t_Run": 0}
    copies, differences = [], []
    preserved = 0
    for entry in before["files"]:
        path = ROOT / entry["path"]
        current_bytes = path.read_bytes()
        current_text = current_bytes.decode("utf-8")
        row = metadata(path)
        assert not row["bom"] and not row["crlf"] and not row["bare_cr"], row
        assert row["nlink"] == 1, row
        baseline = OUT / "before" / entry["path"]
        old_bytes = baseline.read_bytes() if entry["exists"] else b""
        if entry["exists"]:
            assert len(old_bytes) == entry["bytes"] and digest(old_bytes) == entry["sha256"]
            candidate = CANDIDATE / entry["path"]
            assert candidate.read_bytes() == old_bytes, candidate
            assert candidate.stat().st_ino != path.stat().st_ino or candidate.stat().st_dev != path.stat().st_dev
            result["candidate_before_matches"].append(entry["path"])
        else:
            assert not baseline.exists()
            assert not (CANDIDATE / entry["path"]).exists()
        current = function_texts(current_text)
        old = function_texts(old_bytes.decode("utf-8"))
        old_tests = {name: body for name, body in old.items() if name.startswith(("Test", "Benchmark"))}
        preserved += len(old_tests)
        changed = [name for name, body in old_tests.items() if current.get(name) != body]
        result["old_test_body_changes"].extend(changed)
        added = [name for name in current if name.startswith("Test") and name not in old]
        nested = sum(len(re.findall(r"\bt\.Run\s*\(", mask_comments_and_strings(current[name]))) for name in added)
        result["added_proposed_names"].extend(added)
        result["new_t_Run"] += nested
        row.update({"added_top_level_names": added, "preserved_old_test_bodies": len(old_tests),
                    "balanced_text_delimiters": True})
        result["files"].append(row)
        copies.append((entry["path"], current_bytes))
        differences.extend(difflib.unified_diff(old_bytes.decode("utf-8").splitlines(True), current_text.splitlines(True),
                                              fromfile="before/" + entry["path"], tofile="after/" + entry["path"]))
    proposal = json.loads((PREP / "identities.proposed.json").read_text())["entries"]
    assert sorted(result["added_proposed_names"]) == sorted(entry["name"] for entry in proposal)
    assert not result["old_test_body_changes"] and result["new_t_Run"] == 0
    result["preserved_old_test_and_benchmark_bodies"] = preserved
    # This is a literal declaration check, not formal platform expansion.
    occurrences = {}
    for entry in proposal:
        package_dir = ROOT / Path(entry["planned_test_file"]).parent
        name = entry["name"]
        matches = [str(path.relative_to(ROOT)) for path in package_dir.glob("*.go")
                   if re.search(r"^func " + re.escape(name) + r"\(", path.read_text(), re.M)]
        assert matches == [entry["planned_test_file"]], (name, matches)
        occurrences[name] = matches
    result["new_declaration_occurrences"] = occurrences
    for entry in before["protected"]:
        path = ROOT / entry["path"]
        row = metadata(path)
        same = row["bytes"] == entry["bytes"] and row["sha256"] == entry["sha256"]
        row["same_as_before"] = same
        if entry["path"].endswith("/draw.go"):
            row["scope"] = "S370 PARALLEL OBSERVATION ONLY; NOT WRITTEN BY S374"
            result["parallel_draw_go"] = row
        else:
            assert same, entry["path"]
            result["protected"].append(row)
        assert (CANDIDATE / entry["path"]).read_bytes() == (OUT / "before" / entry["path"]).read_bytes()
    block = b"".join((ROOT / "native/app/view.go").read_bytes().splitlines(keepends=True)[618:877])
    assert len(block) == before["view_protected_block"]["bytes"]
    assert digest(block) == before["view_protected_block"]["sha256"]
    result["view_protected_block"] = {"bytes": len(block), "sha256": digest(block), "same_as_before": True}
    for entry in before["preparation_18"]:
        data = (ROOT / entry["path"]).read_bytes()
        assert len(data) == entry["bytes"] and digest(data) == entry["sha256"], entry["path"]
        result["preparation_18_matches"].append(entry["path"])
    members = []
    for line in (PREP / "MANIFEST.sha256").read_text().splitlines():
        expected, name = line.split(maxsplit=1)
        name = name.strip().lstrip("*")
        assert digest((PREP / name).read_bytes()) == expected, name
        members.append(name)
    assert len(members) == 17
    assert set(members) == {str(path.relative_to(PREP)) for path in PREP.rglob("*") if path.is_file()} - {"MANIFEST.sha256"}
    result["preparation_manifest_17"] = members
    # Only evidence paths are written, after every read-only check succeeds.
    assert not (OUT / "after").exists()
    assert not (OUT / "after.json").exists() and not (OUT / "source.diff").exists()
    for relative, data in copies:
        destination = OUT / "after" / relative
        destination.parent.mkdir(parents=True, exist_ok=True)
        with destination.open("xb") as stream:
            stream.write(data)
        assert destination.read_bytes() == data
        assert destination.stat().st_ino != (ROOT / relative).stat().st_ino
    with (OUT / "source.diff").open("x") as stream:
        stream.write("".join(differences))
    with (OUT / "after.json").open("x") as stream:
        json.dump(result, stream, ensure_ascii=False, indent=2)
        stream.write("\n")
    print(json.dumps({"files": result["files"], "protected_count": len(result["protected"]),
                      "old_bodies_unchanged": preserved, "added_names": len(proposal),
                      "new_t_Run": result["new_t_Run"], "preparation_members": len(members),
                      "after_json_sha256": digest((OUT / "after.json").read_bytes()),
                      "go": "NOT_RUN"}, ensure_ascii=False, indent=2))


if __name__ == "__main__":
    main()
