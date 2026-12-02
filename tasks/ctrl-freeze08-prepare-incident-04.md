# CTRL incident 04: pin() stability check trips on overlay atime (2026-12-01 ~02:41 CST)

Preparation under R56/S463d (capacity proof PASS, 7.402 GiB free; job ran as a
managed background process; streams and exit status preserved under
/var/lib/levnote/freeze08/s463d-01/). The preparer exited 1 with a full
traceback on the FIRST copied file:

  ValueError: changed during pin:
  /home/levnote-freeze08-s463d-01/inputs/.localtools/.../existing-skip-contracts.json
  (prepare-copy.py:93 -> common.py pin(), line 38)

Diagnosis (controller-measured, reproducible): pin() stats the file, reads it
for hashing, stats again, and requires all compared fields stable. On this
overlay mount (rw,relatime,...,metacopy=on) READING a file updates its atime:
a controlled probe (copy file, lstat, full read, lstat) showed st_atime and
st_atime_ns changed and every other field stable. The stability check
therefore fails by the act of measurement itself. On tmpfs this did not trip
(the two earlier preparations passed this code path thousands of times).

Assessment: atime is read-induced on relatime mounts and carries no
tamper evidence - any verification read, including a reviewer's, moves it.
The integrity-bearing fields (size, mtime, ctime, inode, device, nlink,
mode, owner, and the content sha256) were all stable. The fix belongs to
the materials line: exclude atime from the changed-during-pin STABILITY
comparison (it may still be recorded), or an equivalent formulation the
reviewer accepts. Bodhi does not patch sealed materials.

Base /home/levnote-freeze08-s463d-01 is consumed (8 files copied, no
receipts issued); preserved in place, manifest recorded as
ctrl-void-base3-manifest-20261201.txt in the -08 domain.

## CORRECTION (2026-12-01 ~02:52 CST): the atime diagnosis above is WRONG

Bodhi's atime mechanism was diagnosed without reading pin()'s field list.
The sealed common.py never compared atime: the stability set is
(st_dev, st_ino, st_mode, st_nlink, st_size, st_mtime_ns, st_ctime_ns).
S463e spotted this correctly. The atime probe result was real but
irrelevant - atime moves on read and is compared nowhere.

Correct mechanism, measured by the controller: on freshly-WRITTEN files
on this overlay, st_ctime_ns occasionally changes asynchronously after
creation (volatile fsync / copy-up completion). Over 300 identical
create+chmod+chown+pin trials, ctime_ns differed between the two lstats
9 times (~3%); every other field differed 0 times. Pre-existing files
are unaffected. With 17,401 files to copy, the check as written would
trip hundreds of times per preparation - it cannot complete on this
filesystem. The sound fix is a settling measurement in pin(): repeat the
measurement until two consecutive full measurements agree on all fields
(bounded attempts), and record the settled values, so later full-field
verifications compare against settled ctime. S463e's comment-only
revision does NOT fix this race and must not be used for preparation;
it is superseded by S463f.
