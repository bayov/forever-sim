# tank_gear pass 28 (master 6069ef8be)

Changed since fec6eefac: orchestration/standards.md (43: item pool, no acquisition budget, picking; 42: 300g line gone); Warden bis.json notes (doubtful tags dropped, Five Thunders head/chest); no tank row in phase0_specs.json, no tankbench request and no tank gear set changed.

| check | result |
|---|---|
| phase0_check.py tank rows | 27-ish noise flags (known, finding -4); paladin Balanced set differs from list (known, -1) |
| Watchers rings 275975 / 275980 | worn by every tank set; pool excludes them since 2026-12-06 (new -2) |
| requests wear sets | unchanged since last pass |
| standards 43 vs pass doc | consistent: no gold line, any item fair |

Not re-simmed: no list changed. Note: a stray /tg.txt was written by an early command (empty AUDIT_WORK); I could not delete it.
