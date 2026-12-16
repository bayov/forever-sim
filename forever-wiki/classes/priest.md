# Priest

Source: wowforevertalents.com dataset (BlizzCon 2026 footage overlaid on Classic Era 1.15.9 client tables), data version 2026-09-13/14. See [../README.md](../README.md) for caveats. Numbers on new talents were read off level 38 demo characters, so absolute damage and mana values are not level 60 values.

Talents: 53 total, 14 new, 27 changed, 12 unchanged (verified).

Row N needs 5*(N-1) points spent in that tree. Row 1 is the top row. Rows 3, 4, 5 and 7 hold the 11, 16, 21 and 31 point talents.

Warning on multi-rank NEW and CHANGED talents: the footage showed rank 1 only. The dataset scaled the other ranks linearly from rank 1, which sometimes produces nonsense (for example Maelstrom Weapon rank 5 reading 'stacks up to 25 times'). Treat rank 1 as observed and the rest as a guess until the beta client is out. The [ranks 2+ unverified] tag marked every multi-rank new or changed talent. Settled 2026-10-12: every rank of every priest talent was read from the client's trait curves (TraitDefinitionEffectPoints joined to CurvePoint, wago.tools build 1.60.1.70338), and the tag now reads [ranks settled by client trait curves]. Where the ranks below differ from the curves, the Beta client section has the client's numbers.

## Beta client 1.60.1.70338 (2026-10-12)

The priest tree and spells from the beta client: the tree hyjal.cc read out of build 1.60.1.69876 (`tools/forever_talents/client/priest.json`) with the tooltips that changed by build 1.60.1.70338 (foreverchanges.pro, which reads the client's TraitNode tables), and every number below from the 70338 client tables on wago.tools (TraitDefinitionEffectPoints for the per-rank values, SpellEffect, SpellLevels, SpellPower, SpellCooldowns, SpellMisc, SkillLineAbility, ItemSet and ItemSetSpell). Rank counts, rows, columns and prerequisites match the BlizzCon data. `tools/forever_talents/data/priest.json` is regenerated from the client tree, so the per-talent text further down is superseded where it differs. The sim follows the client.

Talents (the ranks the BlizzCon data guessed that were wrong):

- Wand Specialization 13 / 25%. Improved Power Word: Shield 7 / 14 / 20%. Mental Agility 3 / 7 / 10%. Twilight Focus 23 / 47 / 70%. Blessed Recovery 8 / 17 / 25%. Inspiration 8 / 17 / 25%. Searing Light 2 / 5% Holy damage. Spiritual Guidance 1 / 3 / 5 / 6 / 8% of Spirit as spell damage (5% a rank as healing). Spiritual Healing 3 / 7 / 10%. Shadow Weaving 33 / 67 / 100%.
- Penance (20 point Discipline talent) at 60: 3 bolts of 92 Holy damage at 19% each, 385 Mana, 12 sec cooldown. The bolts fly at speed 40 (every bolt row; wowsims/forever fe7af8b9b9, in the sim since 2026-10-23). The channel is the cast, so it rolls on-cast procs (Vestments of the Devout's 5 pieces) once a Penance and the bolts don't; until 2026-10-23 the sim let neither roll them. Power Infusion needs Penance. Inner Focus now says its crit is only for a non-periodic spell.
- Spirit Tap also triggers when an enemy with the priest's Vampiric Embrace dies. Vampiric Embrace lasts 30 sec (30 sec cooldown since client 70425, 1 min before) and can't be resisted (70425) and Improved Vampiric Embrace is gone, so it always heals for 20%. It is a harmful spell cast, so it rolls on-cast procs such as Vestments of the Devout's 5 pieces (the sim since 2026-10-23, as wowsims/forever has it).
- Shadow Weaving puts a 3% stack (2% until Blizzard's 2026-12-04 class tuning, t/2438971, live Dec 7, hotfix push 114623: 15258 effect 0 aura 270 2 -> 3; up to 5, 15 sec) on the target that only raises the Shadow damage of the priest who put it there (aura 270). It counts on each hit and tick, so a damage over time spell already ticking gains the stacks put on after it (the sim since 2026-10-23).
- Improved Mind Flay: each Mind Flay tick deals 18 / 35% more than the tick before it (10 / 20% until Blizzard's 2026-12-04 class tuning, t/2438971, live Dec 7; hotfix push 114623 sets 1225139's curve 83151 to 18 / 35, where the post says 18 / 25), read as compounding (1, 1.35, 1.8225 at 2 points; notes.md NtV-2).
- Shadowform: 10% more Shadow damage, 50% off the mana cost of Shadow spells (a school cost aura; it and the talent cost cuts all multiply, wowsims/forever fef2bcaebd), +100% critical strike damage bonus for Shadow Word: Pain, Mind Blast, Mind Flay, Devouring Plague, Mana Burn, Shadowguard and, since client 70425, Shadow Word: Death (crits deal 200%), 15% less Physical damage taken. It costs 40% of base mana and blocks healing spells and Chastise (StanceExclude 0x8000000 on 1277335), so Smite and Holy Fire are castable in it.
- Darkness and Searing Light are school damage auras (they cover every Shadow or Holy damage the priest deals and multiply with Shadowform). Twin Disciplines' class mask covers the periodic part of Shadow Word: Pain and Devouring Plague and the direct part of Chastise, Holy Nova, Shadowguard and Touch of Weakness; client 70425 added Shadow Word: Death and Penance's bolts to the direct mask and Mind Flay and Starshards to the periodic one. Mind Blast is in neither. Mental Agility's covers Shadow Word: Pain, Devouring Plague, Vampiric Embrace, Shadowform, Power Infusion, Smite, Holy Fire and Chastise, not Mind Blast, Mind Flay or Shadow Word: Death. Percent cost cuts multiply each other, so Mental Agility 3/3 with Devouring Contagion 2/2 leaves Devouring Plague at 45% of its cost (the sim added them up to 40% until 2026-10-23). Inner Focus's crit leaves out Shadow Word: Death.

Spells at their top rank (level 60):

- Shadow Word: Pain 127 every 3 sec for 18 sec (762, Classic 852) at 20% a tick, 120% over the 6 ticks (Classic 100%).
- Mind Blast 477 to 503 (Classic 508 to 537), 42.9% for every rank.
- Mind Flay 390 over 3 sec (Classic 426) at 16.7% a tick (Classic 15%).
- Devouring Plague: every race learns it, 106 every 3 sec for 24 sec (848, Classic 904) at 10% a tick, 24 sec cooldown since client 70425 (1 min before, Classic 3 min).
- Shadow Word: Death (new, trained from 32): 444 to 472 at 42.9%, 340 Mana, instant, 18 sec cooldown since client 70425 (15 sec before). If the target lives, the priest takes 30% of their maximum health (10% before client 70753), and nothing on a miss; the sim models it, but nothing in the DPS presets reads the priest's health.
- Smite 167 to 186 (Classic 384 to 429; the sim deals 9% more with rank 8, 182 to 203, as if the retune of the low ranks reached it, by the user's ruling on the report assumptions, 2026-10-15) and Holy Fire 184 to 232 plus 75 over 10 sec (Classic 355 to 449 plus 145). Both are usable in Shadowform.
- Racial priest spells. Night Elf: Starshards 1800 Arcane over 6 sec (Classic 936) at 16.7% a tick, now on a 30 sec cooldown. Dwarf: Chastise (new), 272 to 306 Holy at 14.3%, instant, 2 min cooldown, Humanoids only. Undead: Dark Sacrifice (new), gives up 1600 health over 15 sec for 1600 mana plus the priest's Spirit, 10 min cooldown. Troll: Shadowguard 96 + 26.7% of spell power a hit (Classic 116): 3 charges for 10 min, 250 mana, and now only castable in Shadowform (StanceMask 0x8000000 on 19312). A direct hit taken (melee, ranged or a harmful spell, not a periodic tick: proc flags 0x222a8) strikes the attacker, at most once every 3.5 sec; the strike can't crit, causes no threat and flies at speed 20. The buff row's own effect says 116, but the tooltip prices the strike off the triggered row (28382, 96), which is dealt. Twin Disciplines (its direct mask), Mental Agility, Shadow Focus and Inner Focus's free cast all cover it. In the sim since 2026-10-23 (wowsims/forever shadowguard.go): the raid's 2 hits a minute at 1500 make it a damage spell for a Troll Shadow priest. Human: Feedback, Divine Grace. Gnome: Confounding Flash, Contingency Plan. Fear Ward and Desperate Prayer are no longer tied to one race.

Forever's Tier 1 shadow set, Raiments of Conviction (ItemSet 2105): 2 pieces +1% hit, 3 pieces Shackle Undead 10 sec longer, 4 pieces up to 21 spell damage against Undead, 5 pieces Devouring Plague 60 sec shorter cooldown, which is all of it. The Discipline and Holy set (Vestments of Conviction) gives 10 Spirit, Fear Ward's cooldown, 26 healing and 9 damage, and Penance and Prayer of Mending 1 sec shorter. The client pieces have no stats yet.

## Spellbook changes (trainer abilities)

0 of 42 trainer abilities confirmed from footage. Abilities not listed below are either verified unchanged or still Classic placeholders (unverified).

### Not yet verified (Classic text assumed)

Lesser Heal, Smite, Renew, Desperate Prayer, Resurrection, Cure Disease, Heal, Fear Ward, Flash Heal, Holy Fire, Holy Nova, Prayer of Healing, Abolish Disease, Greater Heal, Lightwell, Shadow Word: Pain, Fade, Hex of Weakness, Mind Blast, Touch of Weakness, Psychic Scream, Devouring Plague, Mind Soothe, Shadowguard, Mind Vision, Mind Flay, Mind Control, Shadow Protection, Prayer of Shadow Protection, Power Word: Fortitude, Power Word: Shield, Starshards, Inner Fire, Dispel Magic, Elune's Grace, Feedback, Shackle Undead, Mana Burn, Levitate, Divine Spirit, Prayer of Fortitude, Prayer of Spirit

## Talents

### Discipline

18 talents, 7 new. 31-point talent: Power Infusion.

#### Row 1 (0 points)

- **Power in Light** (5 ranks, column 1) [NEW] [ranks settled by client trait curves] [70425: Holy Fire or Shadow Word: Pain, per the 15 October notes]
  - Rank 1: Your Smite and Penance spells deal 2% increased damage to targets afflicted with your Holy Fire or Shadow Word: Pain.
  - Rank 2: Your Smite and Penance spells deal 4% increased damage to targets afflicted with your Holy Fire or Shadow Word: Pain.
  - Rank 3: Your Smite and Penance spells deal 6% increased damage to targets afflicted with your Holy Fire or Shadow Word: Pain.
  - Rank 4: Your Smite and Penance spells deal 8% increased damage to targets afflicted with your Holy Fire or Shadow Word: Pain.
  - Rank 5: Your Smite and Penance spells deal 10% increased damage to targets afflicted with your Holy Fire or Shadow Word: Pain.
- **Wand Specialization** (2 ranks, column 2) [CHANGED] [ranks settled by client trait curves] (in the sim since 2026-10-23: magic wands only, the row's school mask 126; see sim-status.md, Wand Shoot)
  - Rank 1: Increases your damage with Wands by 13%.
  - Rank 2: Increases your damage with Wands by 25%.
  - Classic (5 ranks):
    - Rank 1: Increases your damage with Wands by 5%.
    - Rank 2: Increases your damage with Wands by 10%.
    - Rank 3: Increases your damage with Wands by 15%.
    - Rank 4: Increases your damage with Wands by 20%.
    - Rank 5: Increases your damage with Wands by 25%.
- **Twin Disciplines** (5 ranks, column 3) [NEW] [ranks settled by client trait curves]
  - Rank 1: Increases the damage and healing of your instant cast spells by 1%.
  - Rank 2: Increases the damage and healing of your instant cast spells by 2%.
  - Rank 3: Increases the damage and healing of your instant cast spells by 3%.
  - Rank 4: Increases the damage and healing of your instant cast spells by 4%.
  - Rank 5: Increases the damage and healing of your instant cast spells by 5%.

#### Row 2 (5 points)

- **Silent Resolve** (3 ranks, column 1) [CHANGED] [ranks settled by client trait curves]. Client 70425 widened its school mask from Holy to Holy and Shadow (update ledger PRI-70425-16; 70450 tooltip "your spells"); the sim follows that since 2026-10-25.
  - Rank 1: Reduces the threat generated by your spells by 10% and reduces the duration of Stun, Fear, and Silence effects inflicted on you by 5%.
  - Rank 2: Reduces the threat generated by your spells by 20% and reduces the duration of Stun, Fear, and Silence effects inflicted on you by 10%.
  - Rank 3: Reduces the threat generated by your spells by 30% and reduces the duration of Stun, Fear, and Silence effects inflicted on you by 15%.
  - Classic (5 ranks):
    - Rank 1: Reduces the threat generated by your spells by 4%.
    - Rank 2: Reduces the threat generated by your spells by 8%.
    - Rank 3: Reduces the threat generated by your spells by 12%.
    - Rank 4: Reduces the threat generated by your spells by 16%.
    - Rank 5: Reduces the threat generated by your spells by 20%.
  - The pure Shadow Level 60 preset takes all 3 ranks (a must-take, standards 26, 2026-10-23), for about 1 DPS (958.7 / 961.8 / 958.0 at 120 / 180 / 300 sec, from 959.8 / 962.7 / 959.0). Forever's version cuts Holy and Shadow threat by 30% at 3/3 (client 70425, PRI-70425-16; the sim since 2026-10-25). Reconfirmed by the user on 2026-10-25 once that was known.
- **Holy Precision** (3 ranks, column 2) [NEW] [ranks settled by client trait curves]
  - Rank 1: Increases your chance to hit with Holy spells by 6%.
  - Rank 2: Increases your chance to hit with Holy spells by 12%.
  - Rank 3: Increases your chance to hit with Holy spells by 18%.
- **Mental Strength** (5 ranks, column 3) [CHANGED] [ranks settled by client trait curves] [70425: row 2, 2% a rank]
  - Rank 1: Increases your total Intellect by 2%.
  - Rank 2: Increases your total Intellect by 4%.
  - Rank 3: Increases your total Intellect by 6%.
  - Rank 4: Increases your total Intellect by 8%.
  - Rank 5: Increases your total Intellect by 10%.
  - Classic (5 ranks):
    - Rank 1: Increases your maximum Mana by 2%.
    - Rank 2: Increases your maximum Mana by 4%.
    - Rank 3: Increases your maximum Mana by 6%.
    - Rank 4: Increases your maximum Mana by 8%.
    - Rank 5: Increases your maximum Mana by 10%.
- **Martyrdom** (2 ranks, column 4) [CHANGED] [ranks settled by client trait curves]
  - Rank 1: Gives you a 50% chance to gain Focused Casting for 6 sec after being the victim of a melee or ranged critical strike. The Focused Casting effect prevents you from losing casting time when taking damage and increases your resistance to Interrupt effects by 20%.
  - Rank 2: Gives you a 100% chance to gain Focused Casting for 6 sec after being the victim of a melee or ranged critical strike. The Focused Casting effect prevents you from losing casting time when taking damage and increases your resistance to Interrupt effects by 20%.
  - Classic (2 ranks):
    - Rank 1: Gives you a 50% chance to gain the Focused Casting effect that lasts for 6 sec after being the victim of a melee or ranged critical strike. The Focused Casting effect prevents you from losing casting time when taking damage and increases resistance to Interrupt effects by 10%.
    - Rank 2: Gives you a 100% chance to gain the Focused Casting effect that lasts for 6 sec after being the victim of a melee or ranged critical strike. The Focused Casting effect prevents you from losing casting time when taking damage and increases resistance to Interrupt effects by 20%.

#### Row 3 (10 points)

- **Mental Agility** (3 ranks, column 1) [CHANGED] [ranks settled by client trait curves]
  - Rank 1: Reduces the mana cost of your Smite, Holy Fire, and instant cast spells by 3%.
  - Rank 2: Reduces the mana cost of your Smite, Holy Fire, and instant cast spells by 6%.
  - Rank 3: Reduces the mana cost of your Smite, Holy Fire, and instant cast spells by 9%.
  - Classic (5 ranks):
    - Rank 1: Reduces the mana cost of your instant cast spells by 2%.
    - Rank 2: Reduces the mana cost of your instant cast spells by 4%.
    - Rank 3: Reduces the mana cost of your instant cast spells by 6%.
    - Rank 4: Reduces the mana cost of your instant cast spells by 8%.
    - Rank 5: Reduces the mana cost of your instant cast spells by 10%.
- **Inner Focus** (1 rank, column 2) [unchanged]
  - Cost: Instant, 3 min cooldown
  - When activated, reduces the Mana cost of your next spell by 100% and increases its critical effect chance by 25% if it is capable of a critical effect.
- **Improved Power Word: Shield** (3 ranks, column 3) [CHANGED] [ranks settled by client trait curves] [70425: row 3]
  - Rank 1: Increases the damage absorbed by your Power Word: Shield by 7%.
  - Rank 2: Increases the damage absorbed by your Power Word: Shield by 14%.
  - Rank 3: Increases the damage absorbed by your Power Word: Shield by 21%.
  - Classic (3 ranks):
    - Rank 1: Increases the damage absorbed by your Power Word: Shield by 5%.
    - Rank 2: Increases the damage absorbed by your Power Word: Shield by 10%.
    - Rank 3: Increases the damage absorbed by your Power Word: Shield by 15%.
- **Meditation** (3 ranks, column 4) [CHANGED] [ranks settled by client trait curves]
  - Rank 1: Allows 17% of your Mana regeneration to continue while casting.
  - Rank 2: Allows 33% of your Mana regeneration to continue while casting.
  - Rank 3: Allows 50% of your Mana regeneration to continue while casting.
  - Classic (3 ranks):
    - Rank 1: Allows 5% of your Mana regeneration to continue while casting.
    - Rank 2: Allows 10% of your Mana regeneration to continue while casting.
    - Rank 3: Allows 15% of your Mana regeneration to continue while casting.

#### Row 4 (15 points)

- **Improved Inner Fire** (3 ranks, column 1) [CHANGED] [ranks settled by client trait curves]
  - Rank 1: Increases the Armor bonus of your Inner Fire spell by 15% and increases its total charges by 4.
  - Rank 2: Increases the Armor bonus of your Inner Fire spell by 30% and increases its total charges by 8.
  - Rank 3: Increases the Armor bonus of your Inner Fire spell by 45% and increases its total charges by 12.
  - Classic (3 ranks):
    - Rank 1: Increases the Armor bonus of your Inner Fire spell by 10%.
    - Rank 2: Increases the Armor bonus of your Inner Fire spell by 20%.
    - Rank 3: Increases the Armor bonus of your Inner Fire spell by 30%.
- **Improved Mana Burn** (2 ranks, column 2) [CHANGED] [ranks settled by client trait curves]
  - Rank 1: Reduces the casting time of your Mana Burn spell by 0.5 sec.
  - Rank 2: Reduces the casting time of your Mana Burn spell by 1 sec.
  - Classic (2 ranks):
    - Rank 1: Reduces the casting time of your Mana Burn spell by 0.25 secs.
    - Rank 2: Reduces the casting time of your Mana Burn spell by 0.5 sec.
- **Soul Warding** (1 rank, column 3) [NEW]
  - Requires: Improved Power Word: Shield (3/3)
  - Reduces the cooldown on your Power Word: Shield spell by 4 sec and reduces its mana cost by 15%.
  - From 2026-12-15 (announced 2026-12-12 in Blizzard's post us.forums.blizzard.com t/2447984): 60% off the mana cost, not 15%. In the sim from that day (`core.ForeverDec15Tuning`, `FOREVER_DATE`).

#### Row 5 (20 points)

- **Penance** (1 rank, column 2) [NEW]
  - Cost: 100 Mana, Enemy: 36 yd range / Friendly: 40 yd range, Channeled, 12 sec cooldown
  - Launches a volley of holy light at the target, causing 96 Holy damage to an enemy, or 233 healing to an ally. Instantly and every 1 sec for 2 sec.
  - From 2026-12-15 (announced 2026-12-12 in Blizzard's post us.forums.blizzard.com t/2447984): its base healing doubles. No new numbers were given, so the sim doubles every rank's base heal and keeps the 19% coefficient a bolt.
- **Renewed Hope** (5 ranks, column 3) [NEW] [ranks settled by client trait curves]
  - Requires: Soul Warding (1/1)
  - Rank 1: Your heals from Flash Heal, Binding Heal, Lesser Heal, Heal, Greater Heal and Penance gain 2% increased critical strike chance when cast on targets with Weakened Soul, and reduce the remaining duration of Weakened Soul on their target by 1 sec.
  - Rank 2: Your heals from Flash Heal, Binding Heal, Lesser Heal, Heal, Greater Heal and Penance gain 4% increased critical strike chance when cast on targets with Weakened Soul, and reduce the remaining duration of Weakened Soul on their target by 2 sec.
  - Rank 3: Your heals from Flash Heal, Binding Heal, Lesser Heal, Heal, Greater Heal and Penance gain 6% increased critical strike chance when cast on targets with Weakened Soul, and reduce the remaining duration of Weakened Soul on their target by 3 sec.
  - Rank 4: Your heals from Flash Heal, Binding Heal, Lesser Heal, Heal, Greater Heal and Penance gain 8% increased critical strike chance when cast on targets with Weakened Soul, and reduce the remaining duration of Weakened Soul on their target by 4 sec.
  - Rank 5: Your heals from Flash Heal, Binding Heal, Lesser Heal, Heal, Greater Heal and Penance gain 10% increased critical strike chance when cast on targets with Weakened Soul, and reduce the remaining duration of Weakened Soul on their target by 5 sec.

#### Row 6 (25 points)

- **Divine Aegis** (3 ranks, column 3) [NEW] [ranks settled by client trait curves]
  - Requires: Renewed Hope (5/5)
  - Rank 1: Your critical heals create a protective shield on the target, absorbing 5% of the amount healed. Lasts 12 sec.
  - Rank 2: Your critical heals create a protective shield on the target, absorbing 10% of the amount healed. Lasts 12 sec.
  - Rank 3: Your critical heals create a protective shield on the target, absorbing 15% of the amount healed. Lasts 12 sec.

#### Row 7 (30 points)

- **Power Infusion** (1 rank, column 2) [CHANGED]
  - Requires: Penance (1/1)
  - Cost: 173 Mana, 30 yd range, Instant, 3 min cooldown
  - Infuses the target with power, increasing their spell damage and healing done by 20% for 15 sec.
  - Classic: Infuses the target with power, increasing their spell damage and healing by 20%. Lasts 15 sec.
  - From 2026-12-15 (announced 2026-12-12 in Blizzard's post us.forums.blizzard.com t/2447984): it always applies to the Priest too, and Power Word: Shield benefits from it (the sim: 20% more absorbed while it's up). The sim's Priest casts it only on itself, so the first part changes nothing there.

### Holy

17 talents, 4 new. 31-point talent: Prayer of Mending.

#### Row 1 (0 points)

- **Twilight Focus** (3 ranks, column 1) [NEW] [ranks settled by client trait curves]
  - Rank 1: Gives you a 23% chance to avoid interruption caused by damage while casting any spell.
  - Rank 2: Gives you a 46% chance to avoid interruption caused by damage while casting any spell.
  - Rank 3: Gives you a 70% chance to avoid interruption caused by damage while casting any spell.
- **Improved Renew** (3 ranks, column 2) [unchanged]
  - Rank 1: Increases the amount healed by your Renew spell by 5%.
  - Rank 2: Increases the amount healed by your Renew spell by 10%.
  - Rank 3: Increases the amount healed by your Renew spell by 15%.
- **Holy Specialization** (5 ranks, column 3) [unchanged]
  - Rank 1: Increases the critical effect chance of your Holy spells by 1%.
  - Rank 2: Increases the critical effect chance of your Holy spells by 2%.
  - Rank 3: Increases the critical effect chance of your Holy spells by 3%.
  - Rank 4: Increases the critical effect chance of your Holy spells by 4%.
  - Rank 5: Increases the critical effect chance of your Holy spells by 5%.

#### Row 2 (5 points)

- **Spell Warding** (5 ranks, column 2) [unchanged]
  - Rank 1: Reduces all spell damage taken by 2%.
  - Rank 2: Reduces all spell damage taken by 4%.
  - Rank 3: Reduces all spell damage taken by 6%.
  - Rank 4: Reduces all spell damage taken by 8%.
  - Rank 5: Reduces all spell damage taken by 10%.
- **Divine Fury** (5 ranks, column 3) [unchanged]
  - Rank 1: Reduces the casting time of your Smite, Holy Fire, Heal and Greater Heal spells by 0.1 sec.
  - Rank 2: Reduces the casting time of your Smite, Holy Fire, Heal and Greater Heal spells by 0.2 sec.
  - Rank 3: Reduces the casting time of your Smite, Holy Fire, Heal and Greater Heal spells by 0.3 sec.
  - Rank 4: Reduces the casting time of your Smite, Holy Fire, Heal and Greater Heal spells by 0.4 sec.
  - Rank 5: Reduces the casting time of your Smite, Holy Fire, Heal and Greater Heal spells by 0.5 sec.

#### Row 3 (10 points)

- **Holy Nova** (1 rank, column 1) [CHANGED]
  - Cost: 185 Mana, Instant
  - Causes an explosion of holy light around the caster, causing 31 to 36 Holy damage to all enemy targets within 10 yards and healing all party members within 10 yards for 68 to 77. These effects cause no threat.
  - Classic: Causes an explosion of holy light around the caster, causing 29 to 33 Holy damage to all enemy targets within 10 yards and healing all party members within 10 yards for 54 to 62. These effects cause no threat.
- **Blessed Recovery** (3 ranks, column 2) [CHANGED] [ranks settled by client trait curves]
  - Rank 1: After being struck by a melee or ranged critical hit, or suffering more than 30% of your maximum Health from a single attack, heal 8% of the damage taken over 6 sec. Refreshing this effect carries over any remaining healing.
  - Rank 2: After being struck by a melee or ranged critical hit, or suffering more than 30% of your maximum Health from a single attack, heal 16% of the damage taken over 6 sec. Refreshing this effect carries over any remaining healing.
  - Rank 3: After being struck by a melee or ranged critical hit, or suffering more than 30% of your maximum Health from a single attack, heal 25% of the damage taken over 6 sec. Refreshing this effect carries over any remaining healing.
  - Classic (3 ranks):
    - Rank 1: After being struck by a melee or ranged critical hit, heal 8% of the damage taken over 6 sec.
    - Rank 2: After being struck by a melee or ranged critical hit, heal 16% of the damage taken over 6 sec.
    - Rank 3: After being struck by a melee or ranged critical hit, heal 25% of the damage taken over 6 sec.
- **Inspiration** (3 ranks, column 4) [CHANGED] [ranks settled by client trait curves]
  - Rank 1: Your non-periodic critical heals increase your target's Armor by 8% for 15 sec.
  - Rank 2: Your non-periodic critical heals increase your target's Armor by 16% for 15 sec.
  - Rank 3: Your non-periodic critical heals increase your target's Armor by 25% for 15 sec.
  - Classic (3 ranks):
    - Rank 1: Increases your target's armor by 8% for 15 sec after getting a critical effect from your Flash Heal, Heal, Greater Heal, or Prayer of Healing spell.
    - Rank 2: Increases your target's armor by 16% for 15 sec after getting a critical effect from your Flash Heal, Heal, Greater Heal, or Prayer of Healing spell.
    - Rank 3: Increases your target's armor by 25% for 15 sec after getting a critical effect from your Flash Heal, Heal, Greater Heal, or Prayer of Healing spell.

#### Row 4 (15 points)

- **Holy Reach** (2 ranks, column 1) [unchanged]
  - Rank 1: Increases the range of your Smite and Holy Fire spells and the radius of your Prayer of Healing and Holy Nova spells by 10%.
  - Rank 2: Increases the range of your Smite and Holy Fire spells and the radius of your Prayer of Healing and Holy Nova spells by 20%.
- **Improved Healing** (3 ranks, column 2) [CHANGED] [ranks settled by client trait curves]
  - Rank 1: Reduces the Mana cost of your Lesser Heal, Heal, Greater Heal, Penance, and Prayer of Mending spells by 5%.
  - Rank 2: Reduces the Mana cost of your Lesser Heal, Heal, Greater Heal, Penance, and Prayer of Mending spells by 10%.
  - Rank 3: Reduces the Mana cost of your Lesser Heal, Heal, Greater Heal, Penance, and Prayer of Mending spells by 15%.
  - Classic (3 ranks):
    - Rank 1: Reduces the Mana cost of your Lesser Heal, Heal, and Greater Heal spells by 5%.
    - Rank 2: Reduces the Mana cost of your Lesser Heal, Heal, and Greater Heal spells by 10%.
    - Rank 3: Reduces the Mana cost of your Lesser Heal, Heal, and Greater Heal spells by 15%.
- **Searing Light** (2 ranks, column 3) [CHANGED] [ranks settled by client trait curves]
  - Requires: Divine Fury (5/5)
  - Rank 1: Increases your Holy damage done by 2%, and gives a 5% chance each time your Holy Fire spell deals periodic damage for your next Holy Nova to cost no Mana.
  - Rank 2: Increases your Holy damage done by 4%, and gives a 10% chance each time your Holy Fire spell deals periodic damage for your next Holy Nova to cost no Mana.
  - Classic (2 ranks):
    - Rank 1: Increases the damage of your Smite and Holy Fire spells by 5%.
    - Rank 2: Increases the damage of your Smite and Holy Fire spells by 10%.
- **Binding Heal** (1 rank, column 4) [NEW]
  - Cost: 155 Mana, 40 yd range, 1.5 sec cast
  - Heals a friendly target and the caster for 346 to 403. Low threat.

#### Row 5 (20 points)

- **Litany of Light** (2 ranks, column 1) [NEW] [ranks settled by client trait curves]
  - Rank 1: When you cast a healing spell, gain Mana equal to 5% of the base cost of the spell if your previous heal was a different spell.
  - Rank 2: When you cast a healing spell, gain Mana equal to 10% of the base cost of the spell if your previous heal was a different spell.
- **Spirit of Redemption** (1 rank, column 2) [CHANGED]
  - Requires: Improved Healing (3/3)
  - Upon death, the priest becomes the Spirit of Redemption for 15 sec. The Spirit of Redemption cannot move, attack, be attacked or targeted by any spells or effects. While in this form the priest can cast any healing spell free of cost. When the effect ends, the priest dies.
  - Classic: Upon death, the priest becomes the Spirit of Redemption for 10 sec. The Spirit of Redemption cannot move, attack, be attacked or targeted by any spells or effects. While in this form the priest can cast any healing spell free of cost. When the effect ends, the priest dies.
- **Spiritual Guidance** (5 ranks, column 3) [CHANGED] [ranks settled by client trait curves]
  - Rank 1: Increases your spell healing by up to 5% of your total Spirit and your spell damage by up to 2% of your total Spirit.
  - Rank 2: Increases your spell healing by up to 10% of your total Spirit and your spell damage by up to 3% of your total Spirit.
  - Rank 3: Increases your spell healing by up to 15% of your total Spirit and your spell damage by up to 4% of your total Spirit.
  - Rank 4: Increases your spell healing by up to 20% of your total Spirit and your spell damage by up to 6% of your total Spirit.
  - Rank 5: Increases your spell healing by up to 25% of your total Spirit and your spell damage by up to 8% of your total Spirit.
  - Classic (5 ranks):
    - Rank 1: Increases spell damage and healing by up to 5% of your total Spirit.
    - Rank 2: Increases spell damage and healing by up to 10% of your total Spirit.
    - Rank 3: Increases spell damage and healing by up to 15% of your total Spirit.
    - Rank 4: Increases spell damage and healing by up to 20% of your total Spirit.
    - Rank 5: Increases spell damage and healing by up to 25% of your total Spirit.

#### Row 6 (25 points)

- **Spiritual Healing** (3 ranks, column 3) [CHANGED] [ranks settled by client trait curves]
  - Requires: Spiritual Guidance (5/5)
  - Rank 1: Increases the amount healed by your spells by 3%.
  - Rank 2: Rank 2 values not yet captured from footage.
  - Rank 3: Rank 3 values not yet captured from footage.
  - Classic (5 ranks):
    - Rank 1: Increases the amount healed by your healing spells by 2%.
    - Rank 2: Increases the amount healed by your healing spells by 4%.
    - Rank 3: Increases the amount healed by your healing spells by 6%.
    - Rank 4: Increases the amount healed by your healing spells by 8%.
    - Rank 5: Increases the amount healed by your healing spells by 10%.
  - Note: Rank 1 reads 3% in the footage (Classic: 2% per rank over five ranks, the earlier 4% came from a screenshot). Ranks 2-3 not yet seen.

#### Row 7 (30 points)

- **Prayer of Mending** (1 rank, column 2) [NEW]
  - Requires: Spirit of Redemption (1/1)
  - Cost: 210 Mana, 40 yd range, Instant, 10 sec cooldown
  - Places a spell on the target that heals them for 247 the next time they take damage or receive non-periodic healing. When the heal occurs, Prayer of Mending jumps to a party or raid member within 20 yards. Jumps up to 5 times and lasts 30 sec after each jump. This spell can only be placed on one target at a time per caster.

### Shadow Magic

18 talents, 3 new (4 with 70425's Dark Inspiration, which took the place of Shadow Affinity and Improved Fade). 31-point talent: Shadowform.

#### Row 1 (0 points)

- **Shadow Focus** (5 ranks, column 1) [CHANGED] [ranks settled by client trait curves]
  - Rank 1: Increases your chance to hit with your Shadow spells by 1%.
  - Rank 2: Increases your chance to hit with your Shadow spells by 2%.
  - Rank 3: Increases your chance to hit with your Shadow spells by 3%.
  - Rank 4: Increases your chance to hit with your Shadow spells by 4%.
  - Rank 5: Increases your chance to hit with your Shadow spells by 5%.
  - Classic (5 ranks):
    - Rank 1: Reduces your target's chance to resist your Shadow spells by 2%.
    - Rank 2: Reduces your target's chance to resist your Shadow spells by 4%.
    - Rank 3: Reduces your target's chance to resist your Shadow spells by 6%.
    - Rank 4: Reduces your target's chance to resist your Shadow spells by 8%.
    - Rank 5: Reduces your target's chance to resist your Shadow spells by 10%.
- **Blackout** (5 ranks, column 2) [unchanged]
  - Rank 1: Gives your Shadow damage spells a 2% chance to stun the target for 3 sec.
  - Rank 2: Gives your Shadow damage spells a 4% chance to stun the target for 3 sec.
  - Rank 3: Gives your Shadow damage spells a 6% chance to stun the target for 3 sec.
  - Rank 4: Gives your Shadow damage spells a 8% chance to stun the target for 3 sec.
  - Rank 5: Gives your Shadow damage spells a 10% chance to stun the target for 3 sec.
- **Spirit Tap** (5 ranks, column 3) [CHANGED] [ranks settled by client trait curves]
  - Rank 1: Gives you a 20% chance to gain a 100% bonus to your Spirit for 15 sec after killing a non-trivial target. For the duration, your Mana will regenerate at a 50% of normal rate while casting.
  - Rank 2: Gives you a 40% chance to gain a 100% bonus to your Spirit for 15 sec after killing a non-trivial target. For the duration, your Mana will regenerate at a 50% of normal rate while casting.
  - Rank 3: Gives you a 60% chance to gain a 100% bonus to your Spirit for 15 sec after killing a non-trivial target. For the duration, your Mana will regenerate at a 50% of normal rate while casting.
  - Rank 4: Gives you a 80% chance to gain a 100% bonus to your Spirit for 15 sec after killing a non-trivial target. For the duration, your Mana will regenerate at a 50% of normal rate while casting.
  - Rank 5: Gives you a 100% chance to gain a 100% bonus to your Spirit for 15 sec after killing a non-trivial target. For the duration, your Mana will regenerate at a 50% of normal rate while casting.
  - Classic (5 ranks):
    - Rank 1: Gives you a 20% chance to gain a 100% bonus to your Spirit after killing a target that yields experience. For the duration, your Mana will regenerate at a 50% rate while casting. Lasts 15 sec.
    - Rank 2: Gives you a 40% chance to gain a 100% bonus to your Spirit after killing a target that yields experience. For the duration, your Mana will regenerate at a 50% rate while casting. Lasts 15 sec.
    - Rank 3: Gives you a 60% chance to gain a 100% bonus to your Spirit after killing a target that yields experience. For the duration, your Mana will regenerate at a 50% rate while casting. Lasts 15 sec.
    - Rank 4: Gives you a 80% chance to gain a 100% bonus to your Spirit after killing a target that yields experience. For the duration, your Mana will regenerate at a 50% rate while casting. Lasts 15 sec.
    - Rank 5: Gives you a 100% chance to gain a 100% bonus to your Spirit after killing a target that yields experience. For the duration, your Mana will regenerate at a 50% rate while casting. Lasts 15 sec.

#### Row 2 (5 points)

- **Improved Mind Blast** (5 ranks, column 1) [unchanged] [70425: row 2]
  - Rank 1: Reduces the cooldown of your Mind Blast spell by 0.5 sec.
  - Rank 2: Reduces the cooldown of your Mind Blast spell by 1 sec.
  - Rank 3: Reduces the cooldown of your Mind Blast spell by 1.5 sec.
  - Rank 4: Reduces the cooldown of your Mind Blast spell by 2 sec.
  - Rank 5: Reduces the cooldown of your Mind Blast spell by 2.5 sec.
- **Improved Shadow Word: Pain** (2 ranks, column 3) [unchanged]
  - Rank 1: Increases the duration of your Shadow Word: Pain spell by 3 sec.
  - Rank 2: Increases the duration of your Shadow Word: Pain spell by 6 sec.
- **Shadow Reach** (2 ranks, column 4) [CHANGED] [ranks settled by client trait curves]
  - Rank 1: Increases the range of your offensive Shadow spells by 10%.
  - Rank 2: Increases the range of your offensive Shadow spells by 20%.
  - Classic (3 ranks):
    - Rank 1: Increases the range of your Shadow damage spells by 6%.
    - Rank 2: Increases the range of your Shadow damage spells by 13%.
    - Rank 3: Increases the range of your Shadow damage spells by 20%.

#### Row 3 (10 points)

- **Improved Psychic Scream** (2 ranks, column 2) [unchanged]
  - Requires: Blackout (5/5)
  - Rank 1: Reduces the cooldown of your Psychic Scream spell by 2 sec.
  - Rank 2: Reduces the cooldown of your Psychic Scream spell by 4 sec.
- **Mind Flay** (1 rank, column 3) [CHANGED]
  - Cost: 45 Mana, 20 yd range, Channeled
  - Assault the target's mind with Shadow energy, causing 104 Shadow damage over 3 sec and slowing their movement speed by 50%.
  - Classic: Assault the target's mind with Shadow energy, causing 75 Shadow damage over 3 sec and slowing their movement speed by 50%.
- **Improved Mind Flay** (2 ranks, column 4) [NEW] [ranks settled by client trait curves]
  - Requires: Mind Flay (1/1)
  - Rank 1: Each instance of damage of Mind Flay deals 10% more damage than its previous instance of damage.
  - Rank 2: Each instance of damage of Mind Flay deals 20% more damage than its previous instance of damage.
  - 70425 text. From Dec 7 (hotfix push 114623, curve 83151) the ranks are 18% and 35%. The sim reads it as compounding: at 2 points the three ticks deal 1, 1.35 and 1.8225 times a plain tick. Before 70425 it was 10% a rank on every tick, more range and a slow.

#### Row 4 (15 points)

- **Dark Inspiration** (5 ranks, column 1) [NEW in 70425] [ranks settled by client trait curves]
  - Rank 1: Your Mind Blast and fully channeled Mind Flay causes Dark Inspiration, increasing yours and your party's Spirit by 3% for 10 sec.
  - Rank 2: Your Mind Blast and fully channeled Mind Flay causes Dark Inspiration, increasing yours and your party's Spirit by 6% for 10 sec.
  - Rank 3: Your Mind Blast and fully channeled Mind Flay causes Dark Inspiration, increasing yours and your party's Spirit by 9% for 10 sec.
  - Rank 4: Your Mind Blast and fully channeled Mind Flay causes Dark Inspiration, increasing yours and your party's Spirit by 12% for 10 sec.
  - Rank 5: Your Mind Blast and fully channeled Mind Flay causes Dark Inspiration, increasing yours and your party's Spirit by 15% for 10 sec.
  - Client 1326159, buff 1326168. Only a Mind Blast that lands triggers it (wowsims/forever talents_shadow.go). The sim gives the buff to the priest only.
- **Vampiric Embrace** (1 rank, column 2) [CHANGED]
  - Cost: 40 Mana, 30 yd range, Instant, 1 min cooldown
  - Afflicts your target with Shadow energy that causes all party members to be healed for 20% of any Shadow spell damage you deal for 30 sec. Vampiric Embrace also grants a chance for your Spirit Tap talent to trigger when enemies afflicted by it die.
  - Classic: Afflicts your target with Shadow energy that causes all party members to be healed for 20% of any Shadow spell damage you deal for 1 min.
- **Shadow Weaving** (3 ranks, column 3) [CHANGED] [ranks settled by client trait curves]
  - Rank 1: Your Shadow damage spells have a 33% chance to increase the Shadow damage the target takes from you by 2% for 15 sec, stacking up to 5 times.
  - Rank 2: Your Shadow damage spells have a 67% chance to increase the Shadow damage the target takes from you by 2% for 15 sec, stacking up to 5 times.
  - Rank 3: Your Shadow damage spells have a 100% chance to increase the Shadow damage the target takes from you by 2% for 15 sec, stacking up to 5 times.
  - From Dec 7 (Blizzard 2026-12-04 class tuning, t/2438971; hotfix push 114623, 15258 effect 0 2 -> 3): 3% a stack.
  - Classic (5 ranks):
    - Rank 1: Your Shadow damage spells have a 20% chance to cause your target to be vulnerable to Shadow damage. This vulnerability increases the Shadow damage dealt to your target by 3% and lasts 15 sec. Stacks up to 5 times.
    - Rank 2: Your Shadow damage spells have a 40% chance to cause your target to be vulnerable to Shadow damage. This vulnerability increases the Shadow damage dealt to your target by 3% and lasts 15 sec. Stacks up to 5 times.
    - Rank 3: Your Shadow damage spells have a 60% chance to cause your target to be vulnerable to Shadow damage. This vulnerability increases the Shadow damage dealt to your target by 3% and lasts 15 sec. Stacks up to 5 times.
    - Rank 4: Your Shadow damage spells have a 80% chance to cause your target to be vulnerable to Shadow damage. This vulnerability increases the Shadow damage dealt to your target by 3% and lasts 15 sec. Stacks up to 5 times.
    - Rank 5: Your Shadow damage spells have a 100% chance to cause your target to be vulnerable to Shadow damage. This vulnerability increases the Shadow damage dealt to your target by 3% and lasts 15 sec. Stacks up to 5 times.

#### Row 5 (20 points)

- **Silence** (1 rank, column 1) [CHANGED]
  - Cost: 225 Mana, 20 yd range, Instant, 45 sec cooldown
  - Silences the target, preventing them from casting spells for 5 sec and interrupting their spellcasts for 3 sec.
  - Classic: Silences the target, preventing them from casting spells for 5 sec.
- **Devouring Contagion** (2 ranks, column 3) [NEW] [ranks settled by client trait curves]
  - Rank 1: Reduces the mana cost of your Devouring Plague by 25%. Targets that die while Devouring Plague is active spreads it, jumping to a nearby enemy within 5 yards for the remaining duration.
  - Rank 2: Reduces the mana cost of your Devouring Plague by 50%. Targets that die while Devouring Plague is active spreads it, jumping to a nearby enemy within 5 yards for the remaining duration.

#### Row 6 (25 points)

- **Early Demise** (2 ranks, column 1) [NEW] [ranks settled by client trait curves]
  - Rank 1: Increases Shadow Word: Death's critical strike chance on targets at or below 20% health by 15%.
  - Rank 2: Increases Shadow Word: Death's critical strike chance on targets at or below 20% health by 30%.
- **Darkness** (5 ranks, column 3) [unchanged]
  - Rank 1: Increases your Shadow damage done by 2%.
  - Rank 2: Increases your Shadow damage done by 4%.
  - Rank 3: Increases your Shadow damage done by 6%.
  - Rank 4: Increases your Shadow damage done by 8%.
  - Rank 5: Increases your Shadow damage done by 10%.

#### Row 7 (30 points)

- **Shadowform** (1 rank, column 2) [CHANGED]
  - Requires: Vampiric Embrace (1/1)
  - Cost: 345 Mana, Instant, 1.5 sec cooldown
  - Assume Shadowform, increasing your Shadow damage by 10%, reducing the Mana cost of all Shadow spells by 50%, increasing the critical strike damage bonus of your Shadow spells by 100%, and reducing Physical damage taken by you by 15%. However, you may not cast healing spells while in this form.
  - Classic: Assume a Shadowform, increasing your Shadow damage by 15% and reducing Physical damage done to you by 15%. However, you may not cast Holy spells while in this form.
