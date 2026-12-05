# Healer mechanics, pass 41

- Master: fb177b9cbe (from bebbff3ab8). Run: 2026-12-05T00:55:00Z. Result: quiet (no new findings; -11, -17, -19 already
  moved to Resolved at 9855e5fac, re-checked here).
- Client: 1.60.1.71139 (wago latest), unchanged.
- Blizzard: t/2403040 post 18 (Kaivax, notes dated December 3, posted 2026-12-04T00:06Z) read. No healer line. Sanctified
  Judgements with Benediction is a judgement refund (mechanics-20261204-1); the Holy healbench APLs cast no judgement
  (spells 10310, 10329, 1328548, 19943, 20216, 20930, 25292), so no healer row moves. Eye for an Eye (Ret), Relentless
  Strikes, Shank, Demonic Aegis and Dire Maul Tribute persisting through death: no healer mechanic modeled.
- update_ledger.md / TASKS.md: no change in range.

## What changed (watched files)

| Commit | Files | Healer effect |
|---|---|---|
| 9855e5fac Hotfix follow-up | sim/shaman/healing.go | Riptide under Forever costs 150 / 180 / 230 (`riptideForeverManaCost`); client 71139 SpellPower 304804 / 310863 / 310864 on 408521 / 1239242 / 1239243 give 150 / 180 / 230. Match, tier 1. Finding -11 stays resolved. |
| 9855e5fac | sim/paladin/holy_talents.go | Oath of Light aura 60 min under Forever (Nov 25 hotfix, tier 1; client still 5 min). Match. Bench fights are under 5 min, no number moves. -19 stays resolved. |
| 9855e5fac | sim/paladin/items.go, soc.go | Libram of Law x1.04 on Judgement of Command (Nov 25 hotfix). Damage only; no healer preset wears it. |
| 9855e5fac | sim/core/camp_buffs.go (not watched, read) | Mana Well's 29 mp5 on EnergizeMP5, so Innervate leaves it unscaled. Match (aura 24 periodic energize). -17 stays resolved. |
| 9855e5fac | sim/core/character.go, consumes.go (read) | Category 30 shared 60 s timer for Healthstones / Demonic Rune / mana gems. No healer bench uses them in range; no heal path. |
| f430903bd Phase 0 ring re-rank | tools/healbench/req/paladin_holy*.json | Ring 18103 -> 22433 (gear only, +0.3 per the commit). No mechanic. |

## Checks

- Tests: `go test -tags=with_db ./sim/shaman/enhancement/ -run 'Riptide|Healing'` passes; healing_test.go:294 and :369
  pin 230 and 150.
- No test was added for the 60 min Oath or the Mana Well's EnergizeMP5. Both are logged under -10.
- Spells, talents, engine otherwise untouched; verdicts in ref/healer_mechanics/verdicts.md stand.

## Findings

None new. Open: -10 (untested paths) only.
