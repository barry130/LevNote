# S463o 换代字面量原子清单

由最终程序与 S463n 原件独立 tokenize 比对；文件、旧/新行、旧/新 token、类别逐项列出。跨多个值的登记跨度已拆为单个字面量。

| 文件 | 旧行 | 新行 | 旧值 | 新值 | 类别 |
|---|---:|---:|---|---|---|
| `host-supervisor.py` | 532 | 532 | `'preflight-s463n-01'` | `'preflight-s463o-01'` | b.RUN_DIRECTORY_LITERAL |
| `host-supervisor.py` | 532 | 532 | `'test-s463n-01'` | `'test-s463o-01'` | b.RUN_DIRECTORY_LITERAL |
| `prepare-copy.py` | 18 | 18 | `'/home/levnote-freeze08-s463n-01'` | `'/home/levnote-freeze08-s463o-01'` | a.BASE_LITERAL |
| `prepare-copy.py` | None | 19 | `（无；追加）` | `'/home/levnote-freeze08-s463n-01'` | a.CONSUMED_APPEND |
| `seal-materials.py` | 11 | 11 | `'s463m-materials-final-01'` | `'s463n-materials-final-01'` | c.PREDECESSOR_ANCHOR |
| `seal-materials.py` | 13 | 13 | `'S463n-final-01'` | `'S463o-final-01'` | d.REVISION_LITERAL |
| `seal-materials.py` | 207 | 207 | `'S463m-final-01'` | `'S463n-final-01'` | c.PREDECESSOR_ANCHOR |
| `seal-materials.py` | 207 | 207 | `113` | `120` | c.PREDECESSOR_ANCHOR |
| `seal-materials.py` | 208 | 208 | `'S463m pin coverage'` | `'S463n pin coverage'` | c.PREDECESSOR_ANCHOR |
| `seal-materials.py` | 352 | 352 | `1` | `2` | c.PREDECESSOR_ANCHOR |
| `seal-materials.py` | 362 | 362 | `'s463m'` | `'s463n'` | c.PREDECESSOR_ANCHOR |
| `seal-materials.py` | 362 | 362 | `'s463n'` | `'s463o'` | c.PREDECESSOR_ANCHOR |
| `seal-materials.py` | 362 | 362 | `'S463m'` | `'S463n-final-01'` | c.PREDECESSOR_ANCHOR |
| `seal-materials.py` | 362 | 362 | `'S463n'` | `'S463o-final-01'` | c.PREDECESSOR_ANCHOR |
| `seal-materials.py` | 364 | 364 | `'s463m'` | `'s463n'` | c.PREDECESSOR_ANCHOR |
| `seal-materials.py` | 364 | 364 | `'s463n'` | `'s463o'` | c.PREDECESSOR_ANCHOR |
| `seal-materials.py` | 364 | 364 | `'S463m'` | `'S463n-final-01'` | c.PREDECESSOR_ANCHOR |
| `seal-materials.py` | 364 | 364 | `'S463n'` | `'S463o-final-01'` | c.PREDECESSOR_ANCHOR |
| `seal-materials.py` | 375 | 375 | `'S463m-final-01'` | `'S463n-final-01'` | c.PREDECESSOR_ANCHOR |
| `seal-materials.py` | 375 | 375 | `107` | `114` | c.PREDECESSOR_ANCHOR |
| `seal-materials.py` | 381 | 381 | `'S463m-final-01'` | `'S463n-final-01'` | c.PREDECESSOR_ANCHOR |
| `seal-materials.py` | 386 | 386 | `10` | `11` | c.CONSUMED_COUNT |
| `seal-materials.py` | 387 | 387 | `3` | `4` | c.PREDECESSOR_ANCHOR |
| `seal-materials.py` | 389 | 389 | `'/home/levnote-freeze08-s463m-01'` | `'/home/levnote-freeze08-s463n-01'` | c.PREDECESSOR_ANCHOR |
| `seal-materials.py` | 391 | 391 | `'/home/levnote-freeze08-s463n-01'` | `'/home/levnote-freeze08-s463o-01'` | c.PATH_LITERAL |
| `seal-materials.py` | 397 | 397 | `'## Bodhi 托管后台制备副本'` | `'## S463n 观测落盘计数'` | c.PREDECESSOR_ANCHOR |
| `seal-materials.py` | 399 | 399 | `'s463m'` | `'s463n'` | c.PREDECESSOR_ANCHOR |
| `seal-materials.py` | 399 | 399 | `'s463n'` | `'s463o'` | c.PREDECESSOR_ANCHOR |
| `seal-materials.py` | 399 | 399 | `'S463m'` | `'S463n-final-01'` | c.PREDECESSOR_ANCHOR |
| `seal-materials.py` | 399 | 399 | `'S463n'` | `'S463o-final-01'` | c.PREDECESSOR_ANCHOR |
| `seal-materials.py` | 402 | 402 | `'S463m-final-01'` | `'S463n-final-01'` | c.PREDECESSOR_ANCHOR |
| `seal-materials.py` | 430 | 430 | `10` | `11` | c.CONSUMED_COUNT |
| `seal-materials.py` | 467 | 467 | `'权威全八字段清单 material-pins.json；读回/自检等由 delivery-verification.json 绑定，delivery 和原始静态观测流由 tasks/s463n-result.md 绑定。'` | `'权威全八字段清单 material-pins.json；读回/自检等由 delivery-verification.json 绑定，delivery 和原始静态观测流由 tasks/s463ob-result.md 绑定。'` | d.DERIVED_REPORT_PATH |
| `seal-materials.py` | 476 | 476 | `'Full R57_XATTR_OBSERVATION raw stderr at tasks/s463n-seal-stderr.log; external content pin in delivery report'` | `'Full R57_XATTR_OBSERVATION raw stderr at tasks/s463o-seal-stderr.log; external content pin in delivery report'` | d.DERIVED_REPORT_PATH |
| `static-cross-check.py` | 135 | 135 | `'.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463n-materials-final-01'` | `'.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01'` | c.STATIC_AUDIT_LITERAL |
| `static-cross-check.py` | 146 | 146 | `'-s463n-01'` | `'-s463o-01'` | c.STATIC_AUDIT_LITERAL |
| `static-cross-check.py` | 150 | 150 | `'已消费数量为 10 项（新增已消费 S463m）'` | `'已消费数量为 11 项（新增已消费 S463n）'` | c.STATIC_AUDIT_LITERAL |
| `static-cross-check.py` | 150 | 150 | `10` | `11` | c.STATIC_AUDIT_LITERAL |
| `static-cross-check.py` | 151 | 151 | `10` | `11` | c.STATIC_AUDIT_LITERAL |
| `static-cross-check.py` | 169 | 169 | `'s463m-materials-final-01/prepare-copy.py'` | `'s463n-materials-final-01/prepare-copy.py'` | c.STATIC_AUDIT_LITERAL |
| `static-cross-check.py` | 176 | 176 | `'与 S463m 只存在逐项登记的修订/清单/事故12微修订'` | `'与 S463n 只存在逐项登记的修订/清单/事故12微修订'` | c.STATIC_AUDIT_LITERAL |
| `static-cross-check.py` | 197 | 197 | `1` | `2` | c.STATIC_AUDIT_LITERAL |
| `static-cross-check.py` | 206 | 206 | `'preflight-s463n-01'` | `'preflight-s463o-01'` | c.STATIC_AUDIT_LITERAL |
| `static-cross-check.py` | 221 | 221 | `",'/home/levnote-freeze08-s463m-01'"` | `",'/home/levnote-freeze08-s463n-01'"` | c.STATIC_AUDIT_LITERAL |
| `static-cross-check.py` | 301 | 301 | `'/var/lib/levnote/freeze08/s463n-01'` | `'/var/lib/levnote/freeze08/s463o-01'` | c.STATIC_AUDIT_LITERAL |
| `static-cross-check.py` | 303 | 303 | `'/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463n-host-archives-01'` | `'/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-host-archives-01'` | c.STATIC_AUDIT_LITERAL |
| `static-cross-check.py` | 328 | 328 | `23` | `24` | c.STATIC_AUDIT_LITERAL |
