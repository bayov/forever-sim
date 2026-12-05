# Healer mechanics, pass 42

- Master: b15ab7057c (from fb177b9cbe). Run: 2026-12-05T07:30:00Z. Result: quiet (no new findings).
- Client: 1.60.1.71309 (wago latest; was 71139). Diff: `python3 tools/sources/wago.py diff 1.60.1.71139 1.60.1.71309 --set mechanics`
  (`--by-spell` crashes on a table without SpellID; the plain diff works).
- Blizzard: t/2403040 post 19 (Kaivax, December 4 hotfixes, 2026-12-05T02:13Z) read from the client_update auditor's fetch
  (the forum rate-limited this pass). Hunter damage, Strider Kick, Blackmaw Hold Purge, a quest: no healer line.
  Development notes thread unchanged since post 10.
- update_ledger.md / TASKS.md: no change in range. The only commit in range is the audit loop's own (b15ab7057).

## What changed (watched files)

None. fb177b9cbe..b15ab7057c touches only orchestration/audit/.

## Client 71139 -> 71309, healer-relevant rows

| Row | 71139 | 71309 | Sim | Verdict | Tier |
|---|---|---|---|---|---|
| Genesis 1223081 #0 (misc 22, periodic) mask_0 | 2228818 | 2228946 (+0x80 Tranquility) | Tranquility in since 23e7db886 | match; client now carries the Nov 25 hotfix (-18) | 1 |
| Genesis 1223081 #1 (misc 0) mask_0 | 0 | 0x400000 (Hurricane, Torrential Downpour) | damage only | no heal effect | 1 |
| Dreamstate 408258 / TraitDef 134397 | Moonfury 16896, curve 2..10 | Innervate share, bp 100, curve 20/40/60/80/100 | innervate.go:91-100 0.2/pt | match; Resto preset has 0 pts, self-Innervates | 1 |
| Innervate 29166 | 100% / 400%, 6 min | same; Attributes_8 +4096 | unchanged | no value change | 1 |
| Revelation 1323377 (priest) / 1323392 | proc 0x14000 | 0x54000 (+done periodic) | enchant_effects.go | no healer preset wears Revelation; DPS auditors' row | 1 |
| Forever food, drink, Healing / Rejuvenation Potion, Healing Draught, First Aid | base | x1.25 | consumables | consumables auditor's domain; no heal spell | 1 |
| Emerald Dream (Nythus) 1270810, (DNT) Mana Regen 1270631 3 -> 2 | | | not modeled | world effect, out of scope | 1 |

No change to SpellPower, SpellCastTimes, SpellCooldowns or any heal rank's SpellEffect. The rest of the diff is
balance druid (Improved Starfire 5 -> 2 ranks, Starlight Wrath, Moon and Stars), Tier 1 3P/5P renames for non-healer
specs, Relentless Strikes, Thunderclap, creature spells.

## Checks

- Engine and heal spells untouched in code and client; verdicts in ref/healer_mechanics/verdicts.md stand.
- Tests: nothing new to test; -10 (untested paths) unchanged.

## Findings

None new. Open: -10 only.
