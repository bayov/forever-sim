# Healer mechanics, pass 45

- Master: d7ac19d259 (from 001cdfc3c). Run: 2026-12-06. Result: quiet (no new findings).
- Client: 1.60.1.71309 (`wago.py latest`, unchanged since pass 42).
- Blizzard: no Forever blue post newer than the December 4 hotfix post (t/2403040, 2026-12-05 02:13 UTC); searched
  Kaivax, Aggrend, Gnedi, Linxy, Brenoch after 2026-12-04. "Class Tuning Incoming - December 4, 7" (t/2438971) has no
  new staff post since 2026-12-04 21:13 and post 1 unedited since 21:11. The December 7 round isn't out yet.
- update_ledger.md: unchanged since pass 44.

## What changed (watched files, 001cdfc3c..d7ac19d259)

| File | Change | Healer effect |
|---|---|---|
| `sim/druid/prowl.go` | `Stealthed()` is Prowl only; Shadowmeld no longer counts (hotfix 2026-11-10) | none: only Ravage reads it |
| `sim/druid/ravage.go` | comment only | none |
| `sim/druid/feral/shadowmeld_forever_test.go`, `TestP1Feral.results` | Feral test and results | none |

One commit (d3a6d1874). `Stealthed()` is read only by `prowl.go` and `ravage.go`; no Restoration druid heal, talent or
form path reads stealth or Shadowmeld. No file under `sim/core`, `sim/paladin`, `sim/priest`, `sim/shaman` or
`tools/healbench` changed, so every verdict in `ref/healer_mechanics/verdicts.md` stands as of this master.

## Tests

`go test -tags=with_db ./sim/druid/...`: ok (druid, balance, feral, tank; restoration has no test files, already
part of healer_mechanics-20261104-10).

## Findings

None new. Open: healer_mechanics-20261104-10 (untested heal paths), unchanged.
