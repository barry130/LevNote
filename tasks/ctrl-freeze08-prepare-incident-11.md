# CTRL incident 11: preparer hardcodes a stale consumed-bases list (2026-12-01 07:16 CST)

Preparation under S463k stopped before any mutation:
ValueError('all consumed bases forbidden') at validated_plan. The
preparer's source hardcodes the expected consumed-bases list (7
entries, ending at s463i-01) while parameters.json carries 8
(including s463j-01); the equality check between them fails. A
same-revision inconsistency between two pinned files - pinning proves
the bytes are as authored, not that they agree with each other.
Zero side effects; base /home/levnote-freeze08-s463k-01 was never
created and is NOT consumed (the stop precedes the create-only step).

Fix (materials line): synchronize the two lists, and make the seal
process statically cross-check every hardcoded list in the preparer
against parameters.json so the class cannot recur silently.
