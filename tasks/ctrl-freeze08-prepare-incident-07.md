# CTRL incident 07: taint xattrs also settle asynchronously (2026-12-01 ~04:20 CST)

Preparation under S463g stopped at the ~99th file:
ValueError('copied input xattr differs from recorded source set')
(prepare-copy.py:97). All 98 completed copies match their recorded sets
when measured afterwards. Controller reproduction with the exact preparer
sequence (copy+fsync+chmod+chown, then immediate listxattr), 60 trials:
full recorded trio 51, EMPTY set 8, partial set 1. The runtime's taint
stamping lands asynchronously after the write, exactly like the ctime
settling of incident 04. An immediate-equality check on a freshly written
file is therefore racy; minutes later the same files all match.

Fix (materials line): the copied-input xattr check - and every other
metadata equality check applied to files written in the same process
run, including any supervisor verification of its own fresh receipts -
must use settling semantics: re-measure until the observed set is stable
across consecutive measurements, then require equality with the recorded
set; a set that settles DIFFERENT still stops the run; bounded attempts,
then stop. Checks over long-settled files (the formal run's entry/exit
guards over the copy) are unaffected.

Base /home/levnote-freeze08-s463g-01 consumed (98 files, no receipts);
preserved in place.
