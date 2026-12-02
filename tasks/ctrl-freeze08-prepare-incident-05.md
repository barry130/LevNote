# CTRL incident 05: preflight guard demands zero xattrs; the runtime stamps every file (2026-12-01 ~03:04 CST)

Preparation under S463f SUCCEEDED (exit 0; 17,401 inputs copied; copy-pins.json
7,028,994 B / 973341a5...; host-binding.json a53e4c49..., formal_authorized=false).
The final-form preflight then failed before any probe ran:
ValueError('unexpected copy xattrs'), completed_commands 0, REVIEW_PENDING.
Run dir runs/preflight-s463f-01 holds the failure record; preserved.

Mechanism (controller-measured): common.py:135 requires copy files to have
NO xattrs. But this runtime stamps user.hatch_tainted{,.n,.u} on files it
touches - the ORIGINALS carry them (and source-attributes.json records them;
the preparer verified originals against those records), a fresh file written
from a literal gets user.hatch_tainted, and the controller's own job logs
carry the full trio. For sampled pairs the copy's xattr names AND values are
byte-EQUAL to the source's. A zero-xattr invariant is unsatisfiable in this
environment; the sound invariant is equality with the source's recorded set.

Fix belongs to the materials line: replace the emptiness check with
equality against the per-file recorded xattr set for copied inputs, define
explicit expectations for preparer-generated auxiliary files, and sweep ALL
xattr expectations in the materials for the same assumption (including any
guard over supervisor-created outputs, which will also be stamped).
The prepared s463f base itself is intact; but its in-copy materials are
byte-pinned by copy-pins, so a revised guard implies a fresh base again.
