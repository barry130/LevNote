# CTRL incident 02: Freeze-08 s463c preparation died mid-copy (2026-12-01 ~02:01 CST)

Executor: Bodhi controller host, s463c-materials-final-01 (pins pre-verified 45/45).
Command: /usr/bin/python3.12 -I -S .../s463c-materials-final-01/prepare-copy.py
Result: process gone after ~30 s wall / ~19.5 s CPU; shell observed exit=120;
stdout/stderr log EMPTY (0 bytes); no traceback, no check() failure text.

State left: base /tmp/levnote-freeze08-s463c-01 exists; all 1,852 directories
created; only 91 files copied (copy loop had just started, .localtools
evidence files first). NO copy-pins.json, NO host-binding.json - no receipt
of any kind was issued from this base.

Cause: NOT determined conclusively. Ruled out: a plain 30 s foreground cap
(a control sleep 45 completed in-foreground, exit 0). The s463c preparer
front-loads full-catalog validation (per-file hash + xattr + directory
children checks over 17,401 files) before copying, making it far more
CPU-heavy than the s463b preparer (which exited normally with a traceback).
Leading hypothesis: a harness resource watchdog on the CPU-heavy foreground
exec. No product/materials logic failure is evidenced: no check fired, the
hardened path validation passed (the 13 absolute paths were excluded from
the copy set as designed), and copying proceeded in order until the kill.

Disposition requested from the builder/reviewer line (Bodhi does not
self-grant): S463d micro-revision changing ONLY the base path to a fresh
/tmp/levnote-freeze08-s463d-01 (plus incident citations), re-sealed and
re-pinned; the s463c-01 partial base is preserved untouched for X148x
disposition, exactly like the s463 base. Bodhi will run the next
preparation as a backgrounded host process.
