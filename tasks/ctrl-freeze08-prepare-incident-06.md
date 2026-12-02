# CTRL incident 06: /home is restart-ephemeral - the prepared s463f base is gone (2026-12-01 ~04:19 CST)

When Bodhi returned after the runtime restart that killed S463g, the fully
prepared base /home/levnote-freeze08-s463f-01 (17,401 files, copy-pins
973341a5..., host-binding a53e4c49...) no longer existed, and neither did
/var/lib/levnote. /home sits on the runtime overlay (upperdir under /run),
which is re-laid on runtime replacement; only the 150 G device mounted at
/home/hatch (the workspace) is durable - and R55 forbids changing its
ancestor permissions, while uid 1000 cannot traverse it, so no durable
copy locus exists on this host.

Consequence, recorded plainly: a Freeze-08 generation (copy, preflight,
formal run) must complete inside ONE host generation. Bodhi will archive
every receipt artifact (copy-pins, host-binding, supervisor run archives)
into the durable -08 evidence domain in the workspace immediately after
each stage, so a later wipe cannot destroy reviewability. If a restart
intervenes mid-generation, that generation is void and is re-prepared;
this is the same exposure earlier generations carried with /tmp run
state, now made explicit for the copy itself.
