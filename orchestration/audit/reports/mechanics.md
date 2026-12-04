# Mechanics pass 121 (2026-12-04, master bebbff3ab)

Range c71804655..bebbff3ab. Client 1.60.1.71139 (unchanged per the gate). Dev notes thread t/2360696: still 8 posts, newest 2026-11-04.
New Blizzard information: hotfix post t/2403040/18 (2026-12-04 00:06Z, notes dated December 3).

## Commits

| Commit | Change | Verdict |
|---|---|---|
| a2fd6e654 | Touch of the Grave: casts of spells with an `AOEDot` (Consecration, Blizzard, Rain of Fire, Hurricane, fire totems) no longer roll; hits they land at the cast (Flamestrike) roll via a new OnSpellHitDealt trigger gated on `CurrentTime == LastCastAt`; report hashes move for the 10 paladin requests | Holds. Tier 1 logs (EV-0115 / EV-0116). No double roll: the new trigger excludes SpellFlagNoOnCastComplete and requires AOEDot, the cast trigger requires its absence. `go test --tags=with_db ./sim/paladin/retribution -run TouchOfTheGrave` passes. Side effect: a missed Flamestrike no longer rolls (cast-time rule elsewhere); single-target reports unaffected. |
| b701f8b3d | Windfury Weapon: comment with the log evidence for 20% and totem strikes rolling it | Comment only; matches verdicts. |
| bebbff3ab | TASKS.md: Dec 4 hotfix follow-ups | Read; see below. |

## December 3 hotfixes (tier 1)

| Item | Sim | Result |
|---|---|---|
| Sanctified Judgement restored too much Mana with Benediction | judgement.go:67 models the bug (base x (2 - cut)) | mechanics-20261204-1 (low, worker fix) |
| Shank's cooldown not reset by Preparation | preparation.go:58 omits Shank | mechanics-20261204-2 (low, worker fix) |
| Relentless Strikes treated as 5/5 | talents.go:75 already 4% a point a combo point | matches |
| Eye for an Eye target / HoT crits | not simmed | none |
| Dire Maul tributes persisting through death | no death in the sim | none |
| Demonic Aegis dropping Demon Armor on zoning | no zoning | none |

Server pushes 114511-114670 and 114145 (TASKS.md) are the client update auditor's ledger work; none changes a shared mechanic the sim uses beyond the two above.
