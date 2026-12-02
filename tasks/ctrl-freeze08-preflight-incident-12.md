# CTRL incident 12: in-copy write slots collide with a frozen source path (2026-12-01 08:01 CST)

Preflight under S463l: guards matched (17,401 both sides), slot suite
PASSED in full, post-release probe PASSED - then the boundary probe
stopped the run: O_TMPFILE|O_RDWR open SUCCEEDED on the copy's
.localtools/linux-cache/telemetry, which the probe treats as a frozen
directory. Root cause is a design collision, present since S463b: the
four designated in-copy write slots live at
.localtools/linux-cache/{gopath,build,tmp,telemetry} - the very path
the SOURCE tree itself uses for its own caches, so those directories
are simultaneously (a) frozen input directories (their parents enter
the probe's frozen set via the source manifest) and (b) 1000-owned
writable slots created by the preparer at the same relative path.
The probe did its job; the boundary itself is contradictory at that
path. Fix direction for the materials line: relocate the in-copy
write slots to a relative path that does not exist anywhere in the
source manifest (or outside the copy root under the base), with a
seal-time static check that slot paths and frozen paths are disjoint.
Run dir runs/preflight-s463l-01 preserved and archived by Bodhi into
host-receipts-s463l-01/preflight-run. Formal test still 0/28.

CORRECTION (controller, same morning): the collision is narrower
than first written. The source manifest holds NO files or dirs under
.localtools/linux-cache. Exactly ONE auxiliary copied file sits in a
slot: .localtools/linux-cache/telemetry/mode - the Go toolchain's
telemetry mode file, a runtime artifact produced by earlier wrapper
runs in the source tree, registered by the preparer as an auxiliary
copy. Its parent directory enters the probe's frozen set through the
auxiliary-parents union while also being write_slots[3]. Fix: an
itemized exclusion register for that artifact (pin recorded, not
copied, slot starts empty), plus a seal-time disjointness check
between slot paths and every frozen/auxiliary path and parent.
