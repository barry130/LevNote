# CTRL incident 03: /tmp is a 512 MB tmpfs - the Freeze-08 base cannot live there (2026-12-01 ~02:05 CST)

Root cause of incident 02 found: /tmp is tmpfs, 512 MB total. Base #1
(/tmp/levnote-freeze08-s463, 479 MB) plus base #2's partial copy (34 MB)
filled it to 100%. The s463c preparer died when the filesystem filled
(its log, also on /tmp, could not even be written - hence exit 120 and an
empty log). The S463d builder session then also failed: its sandbox could
not get temp space ("No space left on device") and it correctly refused
to declare completion.

Measured facts: full input copy is ~283 MB of file content but the two
partial bases together occupied the whole 512 MB; the formal run would
add stage evidence and Go caches on top. /tmp cannot host this
generation. Roomy filesystems: overlay / (7.5 G free) and /home/hatch's
device (150 G, 133 G free). /home itself is 755 root-owned, so a
root-created base directly under /home is traversable by uid 1000 only
as far as the base root's own permissions allow - the R55 form
(independent root, root-owned, copy 0444/0555, write slots only on
input-free branches) is fully preservable there.

Controller action taken under duress (full /tmp was breaking unrelated
sessions, including the builder's own sandbox): both partial bases were
manifested first - 16,031 files with sha256, exactly 15,940 + 91 -
into the -08 domain as ctrl-void-bases-manifest-20261201.txt
(sha256 e17bb9b8655dd005d312544b135532f1e1057242e5fd4e9e5b9cb0eea81a02d2),
then the payloads were removed; /tmp is back to 1% used. Neither base
ever issued a receipt (no copy-pins, no host-binding); both sat on
restart-ephemeral tmpfs and could not have survived to review in any
case. Ratification is requested from the Root (R56 submission).
