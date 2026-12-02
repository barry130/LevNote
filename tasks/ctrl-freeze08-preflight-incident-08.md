# CTRL incident 08: supervisor cannot /proc-read its own privilege-dropped children (2026-12-01 05:14 CST)

Preflight under S463h exited 1 - but the privilege drop itself is PROVEN
by the failure record's embedded receipt: the launched drop-exec child
reported Uid/Gid 1000/1000/1000/1000, Groups [], CapInh/Prm/Eff/Bnd/Amb
all zero, NoNewPrivs 1. The stop came from the supervisor's process
scanner: for the launched child (pid 11511, the slot-hold probe) it
demanded the S437-style NSpid/NSpgid mapping, but reading
/proc/11511/status and /proc/11511/exe returned PermissionError(13).
A process that drops privileges and sets NoNewPrivs is non-dumpable;
the kernel denies those /proc reads even to the namespace creator.
The /proc/stat subset (pid/ppid/pgrp/state/starttime/comm) read fine.

Diagnosis: the S437-derived scanner assumed same-identity (root)
children and a PID-namespace mapping layer. On the host there is no new
PID namespace, and dropped children are unreadable by design. Fix
direction for the materials line, bounded so violation detection is
not weakened: for PIDs the supervisor itself launched through
drop-exec, child identity is bound by the launcher's post-drop receipt
plus the ACK handshake (both already implemented), the /proc scan uses
the readable stat subset for liveness/group membership, and a
status/exe EACCES on such a known dropped child is expected, not a
contradiction. Unknown Go-related processes still stop the run; the
fallback must never extend to processes the supervisor did not launch.

Run dir runs/preflight-s463h-01 preserved in the base and archived by
Bodhi into the durable domain (host-receipts-s463h-01/preflight-run).
Preflight completed_commands 0; formal test still 0/28.
