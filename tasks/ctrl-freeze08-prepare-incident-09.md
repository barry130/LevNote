# CTRL incident 09: the taint stamp is regime-variable; xattr equality is not a sound copy gate (2026-12-01 ~06:15 CST)

Preparation under S463i copied all 17,401 inputs successfully, then
stopped in the materials loop: replay/archive/preflight-stderr.log
settled to an EMPTY xattr set while the policy (from its source)
expects the taint trio. Controller measurements since:

- In the consumed s463i copy, 17,463 of 17,476 files carry the trio;
  exactly 13 are empty: 12 Go testdata fixtures whose ORIGINALS are
  also unstamped (their checks passed - both sides empty) and the one
  material file, whose original is a 0-byte runtime job log that DOES
  carry the trio (runtime-created files are stamped at creation).
- Probe: 20 zero-byte + 20 tiny files written plainly to /home - NONE
  stamped after 60 s. A second probe an hour later: every variant
  (plain/fsync/chmod/chown/full) carried exactly ONE xattr, not the
  trio. An earlier probe (incident 07) saw the full trio in 51/60
  immediate reads. The stamp's arity and timing vary with the
  runtime's own bookkeeping regime; they are not a function of the
  file, its content, or the writing process.

Conclusion drawn by the controller: the stamps are the runtime's
taint bookkeeping ('1' values), carrying no project content. Copy
fidelity is already proven by the byte pins (independent inode,
sha256, size, mode, owner, directory entries). Xattr-set equality as
a pass/fail gate has now stopped three preparations (emptiness,
settling race, empty-source regime) without protecting anything the
byte pins do not. Escalated to the Root as R57: proposal to demote
xattr sets to recorded observations in the receipts (they are already
recorded per file) and remove them as equality gates on both the copy
side and the source-drift side. Base s463i-01 preserved as-is.
