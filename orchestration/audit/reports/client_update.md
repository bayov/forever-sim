# client_update pass 19 (2026-12-05, master b15ab7057c)

Build: **1.60.1.71309** (wago.tools `latest --probe 300`), baseline 71139. Note for `.agents/skills/dps-report/state.json` `foreverClientBuild`: 1.60.1.71309.

## What was checked

- `table_summary.py 71139 71309`: SpellEffect +31/-2/~125, SpellMisc +16/~52, SpellAuraOptions +5/-41/~3, SpellClassOptions ~3, TraitDefinition ~1, TraitDefinitionEffectPoints +4, TraitNodeEntry ~1, ItemSparse ~12 (no stat change). SpellPower, SpellCooldowns, SpellCastTimes, ItemEffect, SpellItemEnchantment, ChrRaces identical.
- `db2diff.py 71139 71309` (853 lines, 210 spells), `items_diff.py` (no request item, no stat), `enchant_diff.py` (nothing).
- Sources: Blizzard hotfix thread t/2403040 posts 17-19 (Dec 1, 3, 4; JSON read fine); development notes thread unchanged since post 10; foreverchanges.pro lists 71309 (2026-12-05) and the Dec 1/3/4 hotfixes.
- Each DPS-relevant line grepped in `sim/` and its value read; open findings in `findings/mechanics.md` checked so nothing is filed twice.

## What 71309 is

The client copy of the November 25 Balance rework and pushes 114344/114399, the December 1 consumable/profession/item lines, the November 24 Blackhand's Breadth fix and the December 3 fixes, plus an unannounced redesign of the Tier 1 3P/5P bonuses. Blizzard's December 4 hunter nerfs are not in the client (server side).

## DPS-relevant rows (ledger section "Build 1.60.1.71309", 17 rows)

| Row | Change | Status |
|---|---|---|
| DRU-71309-01 | Balance rework in the client (Starlight Wrath, Improved Starfire 2 pts, Eclipse crit, Moonkin +10%) | landed |
| DRU-71309-02 | Genesis also raises Hurricane / Tranquility | minor, not checked |
| PAL-71309-01 | Judgement of Command dummies suppress weapon procs | landed |
| PAL-71309-02 | Libram of Law covers Judgement of Command | landed |
| ROG-71309-01 | Relentless Strikes 5/5 bug (Dec 3) | landed (never had the bug) |
| SHR-71309-01 | Revelation priest/warlock buffs spent by a channel tick | landed |
| SHR-71309-02 | Blackhand's Breadth physical, unresistable | landed (PR #140) |
| SHR-71309-03 | Tier 1 3P/5P redesign (warrior, mage, elemental, hunter) | wrong, minor; already mechanics-20261205-3 |
| PAL-HF-12 | Sanctified Judgements mana (Dec 3) | wrong; already mechanics-20261204-1 |
| ROG-HF-09 | Preparation resets Shank (Dec 3) | landed |
| SHR-HF-23/24 | Hunter's Mark 90, Trueshot Aura 90 RAP (Dec 4) | missing; already mechanics-20261205-1 (high) |
| HUN-HF-13..17 | Arcane Shot -30%, Lone Wolf 15%, Volley 30 s, Strider Kick shared cd, Summon Hawk -25% (Dec 4) | missing; mechanics-20261205-1 |

## Findings

- No new finding: every wrong or missing row is already filed by the mechanics auditor.
- Resolved: client_update-20261126-1 (hawk crit), fixed by 0ad046879 (2026-12-01).
- Still open, no new evidence this build: 20261126-2 (demon crit), 20261120-1 (Execute), 20261117-1 (Windfury Totem strike) and the older ones.
