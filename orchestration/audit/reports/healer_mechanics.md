# Healer mechanics, pass 51

- Master: cf33db4164 (from bbf7b67419; only the audit loop's own commit moved). Run: 2026-12-09. Result: quiet (no new findings).
- Client: 1.60.1.71309 -> 1.60.1.71346 (`wago.py latest`). `table_summary.py`: 192 spells changed or added, almost all the
  Dec 7 class tuning written into the client plus NPC spells; SkillLineAbility's 7854 changed rows are two unnamed columns only.
- Blizzard: blue tracker read 2026-12-09. New Forever posts: t/2403040 #20 (Dec 7 tuning, 2026-12-08 01:19Z) and #21
  (Dec 8 hotfixes, 2026-12-09 01:09Z); t/2443604 (Darkmoon decks go live with the raids, no mechanics).
- Ledger: no `orchestration/update_ledger.md` change since the last pass. TASKS.md:635 (which Priest "early development"
  talents were removed) is answered below.

## Client 71346: what reaches the healers

| Spell / table | 71309 | 71346 | Sim | Verdict | Tier |
|---|---|---|---|---|---|
| Holy Shock heal 1311605 / 25914 / 25913 / 25903 (SpellEffect bp) | 114 / 156 / 230 / 320 | 137 / 187 / 276 / 384 | `HolyShockHealForeverBase` 137/187/276/384 (`sim/paladin/holy_shock.go:108`) | match | 1 |
| Oath of Light 1328548 rpl (eff 0/1/2) | 6.667 / 1.917 / 3.833 | 10 / 2.91667 / 5.75 | `OathOfLightForeverPerLevel` (`sim/paladin/holy_talents.go:186`) | match | 1 |
| Priest tree 1114: TraitNode 105865 (Holy Specialization 14889, pos 9280,21300) | present (duplicate) | removed | sim's Holy Specialization is row 0 (node 110855, pos 6220,2130, kept) | no change | 1 |
| Improved Rebirth 1293644 mask word 2 +512 | | | rez not simmed | n/a | 1 |
| Shadow Weaving 15258, Call of Thunder 16120, Lightning Mastery 16166, Maelstrom Weapon 408498/408505 | | | DPS talents; no healer preset takes them | n/a (mechanics pass) | 1 |
| Seal/Judgement of Fury, Holy Shield, Righteous Fury | | | protection only | n/a | 1 |
| NPC Tranquility 1324542, Prayer of Healing 1334652, boss breaths | | | not in `sim/core/raid_damage*.go` | n/a | 1 |

The hotfix-push values the sim took on pass 46 are now the client's own; no heal, healing talent or healer set row
differs from what the sim uses.

## Blizzard Dec 7 / Dec 8 (tier 1)

| Note | Healer reach |
|---|---|
| Holy Shock base heal +20%, Oath of Light ~+50% (#20) | already landed (pass 46), now confirmed by the client |
| "some Priest and Hunter talents from the early development of Forever were unintentionally accessible" (#20) | client: priest duplicate Holy Specialization node; hunter Lightning Reflexes duplicate and Improved Serpent Sting (nodes 104982, 105003, tree 1091). No sim tree, healer preset or search uses them |
| Revelation no longer consumed by Holy Shock / Light's Vigil's initial cast (#21) | no healer preset wears Revelation (only protection paladin BiS lists) |
| +25% to Healthstone, food, Recombobulator, talisman absorbs etc. for the stamina increase (#21) | none used in healing fights; the stamina increase itself landed (ledger SHR-HF-13) |
| Pet health / Mend Pet / Health Funnel, Touch of the Grave | not healers |

## Engine

No heal, health, mana, raid damage or HoT engine file changed; pass 46's checks stand.

## Tests

Finding -10 (untested mechanics) stays open, unchanged this pass.
