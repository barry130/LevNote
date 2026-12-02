# CTRL incident 10: slot directory created 0700 - the holder cannot reach the lock (2026-12-01 06:37 CST)

Preflight under S463j: entry/exit guards MATCH (17,401 originals and
copies, provenance guard match), the scanner amendment held, and the
run reached the slot suite. There the first holder (uid 1000) died at
slot-probe.py:12 with PermissionError on open(go.lock, O_RDWR).
Supervisor recorded 'holder did not acquire' after its 15 s window.

Root cause, controller-verified on disk: the slot DIRECTORY
/home/levnote-freeze08-s463j-01/slot is mode 0700 root:root. The
preparer sets os.umask(0o077) before its first mutation and creates
the base with an explicit chmod back to 0755, but the later
slot.parent.mkdir(mode=0o755) has no such fix-up, so the umask cut it
to 0700 and uid 1000 cannot traverse to the lock file (itself correctly
0660 root:1000). Controller reproduced with setpriv to 1000: EACCES.
Full-class sweep of the base: home/ and evidence-stage are 0700 but
owned 1000:1000 (correct, private); the in-copy write slots are 0700
1000:1000 (correct); slot/ is the ONLY wrong directory.

Fix (materials line): after creating the slot parent, chmod it to
0755 explicitly, and add a preparer self-check asserting the slot
directory's final mode so this class cannot silently recur. Run dir
runs/preflight-s463j-01 preserved in the base and archived by Bodhi
into host-receipts-s463j-01/preflight-run. Formal test still 0/28.
