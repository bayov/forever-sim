# Phase 1 re-rank after the Dec 14 raid item hotfix: Druid (2026-12-18)

Brief: `briefs/phase1_rerank_1217.md`. Branch `claude/gear-1217-druid` from master, merged with master up to 525379f.
These are the druid's first Phase 1 lists: master had none, so every "before" is the Phase 0 list. Full
`PHASE=1 SPEC=<spec> tools/rotopt/bis_phase0.sh` per spec, at most four at once, started at least 90 s apart.

## Sim fix: the druid Tier 1 sets by set ID (c95dc9a)

The searches first reported "set 2114 isn't in the sim": the Tier 1 sets were not registered by set ID, so their
pieces ranked with no bonus. `sim/druid/item_sets_pve.go` and `items_restoration.go` now register 2112 to 2115 with
`core.NewItemSet` (Forever only, as paladin and priest do):

- **Grovekeeper Raiment (2112):** 2P +10 Spirit, 3P no-op (Rebirth), 4P 26 healing and 9 damage, 5P Swiftmend -3 s.
  These bonuses moved into a map that the synthetic Resto set shares.
- **Rage (2113):** 2P +7 Defense, 3P no-op (Challenging Roar), 4P 1.2% expertise (as paladin does it), 5P Barkskin
  -20 s.
- **Eclipse (2114) and Ferocity (2115):** they already had push 114864's 4P (+14 spell power, +24 attack power) and
  the 5P Insect Swarm +4 s.

New tests: `sim/druid/item_sets_tier1_test.go` and `sim/druid/balance/grovekeeper_sets_test.go`. All ranks were
restarted after the fix.

## Faction fix (master d3ea0df07)

The Grovekeeper Cover, Headdress, Antlers and Cowl were Horde-only after the Wowhead rescrape. Master fixed them with
"faction": "both" while the searches ran, so I merged master and re-ran every Alliance build in full. That covers
Balance, Feral and the three bears, all Night Elf. Resto (Skyborne Windshaper) is Horde and was not affected.

## Guides and recall

These guides are new since the 1210 round and are in `bis_guides.json`:
- RankedBoost's raid BiS (2026-12-15) covers all four specs.
- timesaver.gg's Phase 1 previews (2026-12-12) name only the Grovekeeper sets.

Method.gg is pre-raid only, and Icy Veins returned 403.

Recall (`SHORTLIST_CHECK=1`), with every pick and guide item required:

| Build | Required recall | Shortlist size needed |
|---|---|---|
| Balance | 145/145 | n ≥ 10 |
| Feral | 120/120 | n ≥ 6 |
| Bear Balanced | 89/89 | n ≥ 22 |
| Bear Max threat | 89/89 | n ≥ 55 |
| Bear Max survival | 89/89 | n ≥ 16 |
| Resto | 136/136 | n ≥ 172 (127 without the current-pick rule) |

No build had an item that outscored a pick but missed the shortlist.

## Lists

The list figure is the Alliance gear set (`GEAR_ONLY=1 PHASE=1`). Tank figures are the 3600 s score. The Phase 0 tank
scores (4048, 5290, 2671) were on another scale and are given only for the record.

| Build | Before (Phase 0) | After | Horde copy (Tauren) | Slots changed |
|---|---|---|---|---|
| Balance | 888.48 | 995.58 | 987.61, same picks | 14 of 17 |
| Feral | 1064.60 | 1190.70 | 1178.07: Darkspear Pauldrons, Blackhand's Breadth (a 0.0 tie) | 11 of 17 |
| Bear Balanced | (4048) | 2302.37 | 2295.38, same picks | 13 of 17 |
| Bear Max threat | (5290) | 2806.93 | 2798.92, same picks | 14 of 17 |
| Bear Max survival | (2671) | 1087.65 | 1042.50, same picks | 11 of 17 |
| Resto | 126.55 (145.9 on today's code) | no Phase 1 list (see below) | n/a, Horde build | 0 in round 1 |

The Horde copies re-ranked only the slots where the Alliance pick is not a Phase 1 raid item.

Requests (cb3071b) point at the Phase 1 sets through `phase_gear.py`, limited to these five builds. Each one wears its
gear set item for item.
- **Balance:** 985.22 (0.26) against the list's 995.58, a gap of -10.4.
- **Feral:** 1180.25 (0.25) against 1190.70, a gap of -10.5. Both DPS gaps are the variable-length fight against the
  list's fixed 180 s, at 20000 iterations.
- **Bears:** mean `tankbench -encounter` over the four Hyjal bosses at 1000 iterations. Balanced 2302.5, Max threat
  2807.0, Max survival 1087.75, each within 0.1 of its list.
- **Race rows:** the six (Balance, Balance Wrath and Feral cat, each for Tauren and Skyborne Windshaper) are KEEP (rule).
  They wear the Horde copy.

### Slot changes (Phase 0 → Phase 1, Alliance)

**Balance**
- Head: Feralheart Cowl → Starsong Circlet.
- Neck: Orb of the Darkmoon → King's Covenant.
- Shoulder: Feralheart Spaulders → Deepburn Mantle.
- Back: Arcanoweave Cloak → Decayer's Drape.
- Chest: Feralheart Vest → Starshaper Vestments.
- Hands: Feralheart Hands → Gloves of Distant Self.
- Waist: Feralheart Sash → Wildkeeper's Cord.
- Legs: Ironfeather Leggings → Miststalker Leggings.
- Feet: Feralheart Galoshes → Summitrider Footpads.
- Rings: Rune Band of Wizardry and Channeler's Ring → Signet of Darkhallow and Band of the Bound Wyrm.
- Trinket: Eye of the Beast → Weakness Analyzer.
- Weapon: Sageclaw → Bandalar's Grasp.
- Idol: Swarming Idol → Idol of the Moon.

**Feral**
- Head: Feralheart Cap → Thaloruun, Crown of the Wild King.
- Neck: Amulet of the Darkmoon → Locket of Forbidden Love.
- Back: Cape of the Black Baron → Phantom Commander Cloak.
- Chest: Timbermaw Tunic → Vest of the Lightless Sky.
- Hands: Theramore Gloves → Gloves of Stolen Divinity.
- Waist: Shifter's Belt → Moonsplitter Cord.
- Legs: Warbear Woolies → Dusksong Dungarees.
- Feet: Drudge Boots → Stillwater Striders.
- Rings: Don Julio's Band and Protector's Band → Band of Fallen Ambition and The Uncertain Circle.
- Weapon: The Unstoppable Force → Abysswalker Greathammer.

**Bear Balanced**
- Grovekeeper Headdress, Spaulders, Armor, Gauntlets and Treads replace the Phase 0 head, shoulder, chest, hands
  and feet.
- Neck: Amulet of the Darkmoon → Hunter's Trophy.
- Back: Howler's Furs → Regent's Veil.
- Wrist: Blackmist Armguards → Nightwarden Bindings.
- Waist: Shifter's Belt → Cord of Ancient Burden.
- Legs: Sentinel's Leather Pants → Nightsaber Leggings.
- Ring: Don Julio's Band → Nordrassil's Ward.
- Trinket: Adaptive Combat Assistant → Darkmoon Card: Heroism.
- Weapon: The Unstoppable Force → Sorlandris, Branch of a Thousand Shapes.
- Armor enchants: four slots take enchant 1306532.

**Bear Max threat**
- Grovekeeper Spaulders, Armor, Gauntlets, Leggings and Treads replace the Phase 0 shoulder, chest, hands, legs and
  feet.
- Head: Roostkeeper's Visage.
- Neck: Hunter's Trophy.
- Back: Regent's Veil.
- Wrist: Nightwarden Bindings.
- Waist: Cord of Ancient Burden.
- Rings: Gloomrunner's Ring and Nordrassil's Ward.
- Trinket: Darkmoon Card: Heroism.
- Weapon: Worldspine Maul.

**Bear Max survival**
- Grovekeeper Headdress, Spaulders, Armor, Gauntlets and Leggings replace the Phase 0 head, shoulder, chest, hands
  and legs.
- Back: Cloak of the Verdant Conclave.
- Wrist: Nightwarden Bindings.
- Waist: Cord of Ancient Burden.
- Feet: Ashleaf Treads.
- Trinket: Darkmoon Card: Heroism.
- Weapon: Sorlandris.

**Resto: no Phase 1 list, because the healer score does not respond to gear.**

The search started from the Phase 0 set, which scores 145.9 on today's code. The shortlist took 4h32m, with weights all
near zero: HealingPower -0.007 and Crit -0.015 per point. Round 1, a full pass over every slot with the ilvl 68-72
raid healing gear in the pool, ran 6h49m and swapped nothing. A container restart then killed the confirming slot
ranking, about 23 h in, and I did not re-run it.

A direct check with `tools/healbench -carry`, 2000 iterations, the same four bosses and both roles, stderr about 0.4:

| Gear | Score |
|---|---|
| Phase 0 set | 144.4 |
| +200 healing power | 144.7 |
| Six Grovekeeper Raiment pieces | 144.9 |
| The Raiment plus five raid pieces | 144.5 |

No boss is Capped or Saturated. +200 healing power raises HPS by about 8%, but the carry does not move. The carry is
set by deaths no healer can prevent:
- Tank deaths at the carry: 2.7% to 24.4% across the four bosses.
- Raid deaths: 2.4% to 21.3%.

The Phase 0 list and request stay as they are. A Resto Phase 1 list needs a score that turns throughput into
survival. That is shared healscore and healbench work, which is out of scope here. The other healers' Phase 1 lists
are likely just as flat.

## Set trap

- **Rage:** taken by all three bears, five pieces each. Bear Max survival wears Ashleaf Treads for the Treads
  (+30.1 over them).
- **Eclipse:** not taken by Balance. Its pieces fall 8.7 to 24.9 short, against +11.9 for the 4P and +16.1 for the
  5P.
- **Ferocity:** not taken by Feral. Its pieces fall 3.7 to 26.7 short, against +4.7, +7.3 and +10.3 at 2P, 4P and 5P.
- **Grovekeeper Raiment (Resto):** not taken. Six pieces score 144.9 against the Phase 0 set's 144.4, within noise;
  the score is flat.
- **Spirit of Eskhandar:** no build takes it. The closest piece is the Pelt, -2.4 for Bear Max threat, and the set
  bonus adds +0.0.
- **Scale of the Gods:** no build takes it, and none of its pieces reach the logs.
- **Artisan's crafted Tier pieces:** none picked.

## Flagged picks

Doubtful, or with a source still unconfirmed after the merge with master of 2026-12-18:
- **Idol of the Moon (23197), Balance:** no known source, possibly late content.
- **Deepburn Mantle (278946), Balance:** master now places it on Umbrinoth in the Barrow Deeps, from wowtbc.gg only and
  not confirmed elsewhere.
- **Hunter's Trophy (278980), Bear Balanced and Max threat:** master places it in the Barrow Deeps, boss not known. It
  has an effect, +33 attack power against Humanoids, valued only by target type.
- **Idol of the Ursine Twins (279251), Max threat:** its formula has no known source.

No longer doubtful on master:
- Band of Fallen Ambition (280212), Feral: Hyjal Summit, The Wild King.
- Worldspine Maul (278427), Max threat: Hyjal Summit, The Wild King, and seen worn in logs.

Hand-check notes without a source:
- Thaloruun (278488) and Gloves of Stolen Divinity (280209), Feral.

Tagged this round:
- Feral: 278488, 278502, 278945, 278965, 278977, 279498, 279503 and 280212. 278945 is unique-equipped, and 279503
  carries +7 Defense.
- Balance: 278964, 278966, 278971, 278981 and 280208. 278964 has no source and an unknown bonus stat, 135.
- Bears: Insurgent's Manifesto (271932), a Theramore Revered vendor item and Alliance only.
- Enchant Cloak - Lesser Shadow Resistance (13522). Master has its own entry, a rare formula drop, and the merge keeps
  it. The enchant has no modelled value: the final Bear Balanced set uses Enchant Cloak - Agility, and 13522 is the
  0.95 runner-up.
- Where master had tagged the same items, the merge kept master's entries.

## Build 71427 spells

The druid changes in 71427 (Maul, Moonfire, Rake, Rip and Tiger's Fury) are NPC copies of those spells, per the
ledger rows SP-71427-01 and -02. The sim's own spells are unchanged. The Balance T1 5P (+4000 ms) was already modelled.
No list here is sensitive to them.

## Goldens and hashes

`TestP1Balance.results` and `TestP1Feral.results` each gain the 28 lines of the new set cases (01d4fd7). No existing
result moved. The repo has no update flag: the two `.results.tmp` files were copied by hand, since `make update-tests`
touches every class. TestForeverBear still fails ("Demoralizing Roar up 107 sec"), as it does on master.
`report_hashes.txt`: six entries moved, all from the new gear: `druid__balance`, `-duty-ff`, `-wrath`, `-wrath-duty-ff`,
`druid__feral-cat` and `-duty-ff`. I regenerated them after the last merge with master, whose new item database moves
the Feral hashes again. No Resto hash entry moved, since its request is unchanged. On master's tree the same test also
moves four `shaman__enhancement-*` and three `warrior__fury_2h*` hashes. Those are not mine, so I left them at master's
values; they are stale on master.

## Process notes

- **`item_pool.json` race:** two starts close together raced on the pool rewrite and failed with jq "Unfinished JSON",
  so I started runs 90 s apart. Master has since fixed it by writing a temp file and moving it into place.
- **Container restart:** a restart killed every run in flight, so Feral, the bears and Resto were run twice. The
  lists were ranked on the item database before the merge of 2026-12-18.
- **Resto runtime:** the shortlist took 4h32m and round 1 took 6h49m. Two container restarts killed Resto searches,
  about 10 h and 23 h in.
