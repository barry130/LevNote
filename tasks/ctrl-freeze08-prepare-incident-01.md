# CTRL incident: Freeze-08 first copy preparation stopped (2026-12-01 ~01:47 CST)

Executor: Bodhi controller host, per s463b-materials-final/BODHI-RUNBOOK.md.
Materials verified before execution: material-pins.json, 35/35 artifacts byte-exact.

Command: /usr/bin/python3.12 -I -S .../s463b-materials-final/prepare-copy.py
Result: exit 1 after copying 15,940 files into base /tmp/levnote-freeze08-s463.

Cause (materials data-model defect, not environment, not product):
source-attributes.json lists 17,414 files; 13 of them carry ABSOLUTE paths into
/home/hatch/workspace/goals/levnote/hidden_files/tasks/ (earlier generations'
preparation briefs: s433/s440/s443/s444/s445 et al.). prepare-copy.py joins
copy_root / path; with an absolute path the join resolves OUTSIDE the copy root,
back onto the original file itself, and the exclusive-create open ('xb') failed
with FileExistsError on the first such entry (index 15,940, s433-brief.txt).

No harm: the 'xb' semantics made the failure atomic - the goals file is
untouched (mtime 2026-11-30 11:17, original). All 15,940 completed copies are
inside the base. The partial base is PRESERVED in place per the runbook
(create-only; no delete, no retry, no repair in a consumed base).

Required fix (builder line): separate the 13 out-of-tree provenance artifacts
from the copyable project-tree inputs with an explicit, reviewable disposition;
a fresh base path as a re-pinned frozen parameter; X148x to rule on the
disposition inside preflight.
