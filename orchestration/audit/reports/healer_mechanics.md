# Healer mechanics, pass 48

- Master: aae89c250 (from d20ea619b). Run: 2026-12-07. Result: quiet (no new findings).
- Client: 1.60.1.71309 (unchanged; gate `client_build`). Blizzard: nothing newer than t/2438971 (pass 47 checked
  2026-12-07). No new client build, so no verdict reopens.

## What changed (watched files, d20ea619b..aae89c250)

| File | Change | Mechanic reached |
|---|---|---|
| `sim/shaman/talents.go` (ceca6a3de) | Maelstrom Weapon comment only: notes that wowsims/forever rolls a stack on Brain Hacker's hit; code unchanged | none (Enhancement DPS, not a heal) |
| `tools/healbench/req/paladin_holy{,_raid}.json` (072a86888) | Holy re-rank: Theramore Mantle, Redeemer's Waistcord, Martyr's Legplates, Amalgam's Band, Rosewine Circle, Evergreen Shield; neck Enchant Necklace - Healing Power (1249058, +11 healing); head/legs Lesser Arcanum of Resilience (1505) / Voracity (1509) | none: plain stat items and stat-only enchants; a lone Devout Skirt (1 piece, no bonus) dropped, so no set bonus on either side |

None of the new items carries an on-use, proc or item-specific code in `sim/` (grep of every new id).

## Spec tables

No spell, talent or set bonus changed for any healer; verdicts in `ref/healer_mechanics/verdicts.md` stand as of
pass 46.

## Engine

No engine file changed; pass 46's engine checks stand.

## Tests

Finding -10 (untested mechanics) stays open, unchanged this pass.
