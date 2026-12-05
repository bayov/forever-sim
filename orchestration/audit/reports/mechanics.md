# Mechanics pass 123 (2026-12-05, master b15ab7057, client 1.60.1.71309)

Why due: client build 1.60.1.71139 -> 1.60.1.71309. No sim commits since fb177b9 (the only commit is the audit
loop's own b15ab7057); no daily-update commits to TASKS.md or the ledger, no `forever-update/*` merges.

## Blizzard

| Source | Newest | New? |
|---|---|---|
| Dev notes t/2360696 | 8 posts, last 2026-11-04 19:35Z, post 1 edited 2026-11-03 | no |
| Hotfixes t/2403040 | post 19, Kaivax 2026-12-05 02:13Z, "December 4, 2026" | yes: hunter wave of the Dec 4/7 tuning (Hunter's Mark 90, Trueshot Aura 90, Arcane Shot -30%, Lone Wolf 15%, Volley 30 s cd, Strider Kick shares cd with Aimed Shot and Multi-Shot, Summon Hawk -25%); Elder Bloodmane's Purge; a quest immunity |
| Blue post t/2438971 | post 1 edited 2026-12-04 21:11Z (unchanged); Kaivax post 537 (21:13Z) only says one change is to Garrote | no new values |
| Blue tracker | newest Forever: the hotfix post above | |

Recorded under mechanics-20261205-1 (still open; nothing on master).

## Client 71139 -> 71309

`python3 tools/sources/wago.py diff 1.60.1.71139 1.60.1.71309 --by-spell`: about 185 rows.

| Group | Rows | Sim |
|---|---|---|
| Balance druid (Starlight Wrath, Improved Starfire, Moon and Stars, Moonkin Form +10%, Eclipse Wrath crit, Dreamstate) | bake of hotfix push 114344 | matches (sim/druid/talents.go, forms.go, innervate.go) |
| Judgement of Command Attributes_4 0x800000 | bake of push 114399 | matches (soc.go: one weapon proc roll) |
| Libram of Law 1291086 mask adds JoC | bake of Nov 25 hotfix | matches (paladin/items.go, soc.go) |
| Blackhand's Breadth 1318944 Physical, no defense type | bake of push 114402 | matches (item_effects.go) |
| Genesis 1223081 Tranquility | bake of push 114405 | matches (druid/healing.go) |
| Tier 1 3P/5P bonuses (warrior, mage, Elemental, hunter, druid) | redesigned | sim describes old ones: **mechanics-20261205-3** (low, not live) |
| World buffs (Fengus, Mol'dar, Slip'kik) Attributes_3 0x100000 off | death persistence | no sim effect |
| Food, drink, First Aid, healing potions +25% | healing values | not simmed for DPS |
| Shadow Focus 15260 adds VE and Mana Burn | mask | sim already covers all priest Shadow spells |
| Relentless Strikes 14179 aura 109 -> 4 | server-scripted | sim models the Nov 2 notes (5 x 4%) |
| Emerald Dream / NPC spells (Cosmic Wrath, Emerald Lightning, Thunderclap 15588, Stormbolt, Purge 1245883, AV, quest disguises) | | not in the sim |
| Demon Armor/Skin, Demoralizing Roar, Innervate, Dark Inspiration, Sap, Feral Charge (Cat), Eye for an Eye | flag or proc mask bits | no DPS effect found |

Ability / Suppress Caster Procs lists recomputed for 71309 with the generator's logic into scratch: only new NPC and
quest spells join (1285369, 1285371, 1334663, 1334687; 1331365, 1334284, 1334285, 1334295). Regenerating
`client_spell_attributes_auto_gen.go` on 71309 would change nothing the sim uses.

Not baked in 71309: Hunter's Mark, Trueshot Aura, Arcane Shot (hotfix only).

## Findings

- New: mechanics-20261205-3 (low): Tier 1 3P/5P bonuses redesigned in 71309; sim code and comments describe the old ones.
- Updated: mechanics-20261205-1: hunter wave confirmed live by the Dec 4 hotfix post.
- Unchanged open: mechanics-20261205-2, mechanics-20261204-1, mechanics-20261127-1 and older.
