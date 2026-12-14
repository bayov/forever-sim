# Leveling priest

What the leveling session (`docs/leveling_sim.md`) models of a Holy priest from level 1 to 60, and
our plan for one. This is the first pass (2026-12-12): hand-written rotations and talent routes,
no rotation or talent search, no audit. "What's next" says what the full pass should do.

We level Undead (not settled yet), Horde, with the Legacy perks Well Rested 5, Talented 5 and
Thrill of Adventure 1, the same as the warrior. Well Rested isn't in the sim, since the session has
no rested XP.

We mostly level in a duo with our protection warrior (docs/leveling_warrior.md): the warrior tanks
and kills, the priest heals it, out in the world and in dungeons. Solo questing is the exception.
So the talents follow healing, not solo speed, and the solo hours below are a sanity check for the
times we play alone. The duo is in "Leveling as a duo", below.

## Abilities

The priest of the leveling session is the healing priest (`ui/healing_priest`, `sim/priest/healing`):
the priest's attacks plus every heal. A rotation names the top rank of a spell and casts the highest
rank we know at our level (`sim/priest/leveling.go` registers the attacks' rank families, and
`sim/priest/healing.go` the heals'). A heal cast at a mob lands on us.

| Spell | Levels | In the solo rotation |
| --- | --- | --- |
| Smite | 1, 6, 14, 22, 30, 38, 46, 54 | The pull below 20, then while mana is over 30%. 30 yards. |
| Shadow Word: Pain | 4, 10, 18, 26, 34, 42, 50, 58 | On the mob once it's pulled, unless it's under 30%. 30 yards. |
| Power Word: Shield | 6, 12, ..., 60 | On us once a mob is on us, while mana is over 60%. |
| Renew | 8, 14, ..., 56, 60 | On us in combat under 70% health. |
| Lesser Heal | 1, 4, 10 | On us under 35% in combat, or under 60% between pulls with mana over 60%. |
| Heal | 16, 22, 28, 34 | The same, from 16. |
| Flash Heal | 20, 26, ..., 56 | The same, from 20. |
| Mind Blast | 10, 16, ..., 58 | While mana is over 30%. 30 yards. |
| Holy Fire | 20, 24, 30, ..., 60 | The pull from 20. 30 yards. |
| Penance (talent) | 30, 40, 50, 60 | On cooldown while mana is over 30% (the solo and Discipline routes). 30 yards. |
| Shoot (wand, 5019) | any wand | When mana is under 30% or the mob under 25%. 30 yards. |

Mind Flay reaches 20 yards, and Shadow Word: Death and Devouring Plague 30. The rotations don't
cast them. Greater Heal (40) and Prayer of Mending (talent, 40) are in the plan's spell book but the
solo rotation doesn't need them.

The attacks had no reach before this pass, so in a session they reached a mob from anywhere. Now
they reach 30 yards (`PriestSpellRange`), and Mind Flay 20, and only in a session.
`sim/priest/healing/leveling_test.go` checks that a mob found further out is pulled from 30 yards,
that the top rank of Smite casts the highest rank we know, and that the wand kills mobs.

Not simulated for a priest alone: Inner Fire and Power Word: Fortitude on ourselves (no self buffs
are modelled), Psychic Scream, Fade, Shadowfiend, the Undead racials Touch of Weakness and Dark
Sacrifice, Holy Reach and Shadow Reach (the reach stays 30 yards), and Spirit Tap.

## Leveling 1-60

The plans are presets of the healing priest sim, "Leveling: Discipline 31/20" (the default,
`DefaultLevelingPlan`), "Leveling: Holy healer" and "Leveling: Solo 21/23/7". Their JSONs are
`ui/healing_priest/apls/leveling_plan_holy.json`, `leveling_plan_solo.json` and
`leveling_plan_disc.json`, and `tools/levelingplan/configs/undead_priest_leveling_holy.json`,
`_solo.json` and `_disc.json` make the same requests for the command line. All three play the same
rotations. Measured 2026-12-12, again 2026-12-13 with the Discipline route.

What every number assumes: solo grinding, mobs 1 level below us in a camp, single pulls (the
rotation never looks for a second mob), 1 point of Thrill of Adventure, Talented (the first talent
at 5), the leveling gear plan judged by the duo's weights (`ui/healing_priest/leveling_weights.json`),
the Undead warrior's quest route for quest rewards, food and water, no potions or outside buffs.
The hours compare builds. They aren't a forecast.

The leveling weights are measured in the duo (2026-12-12, "Stat weights" below): next to spell
power, damage-only power is worth as much and healing power almost nothing. They judge the solo
gear plan too. The priest alone has its own measured weights now ("Stat weights alone", below), but
the solo hours still pick gear by the duo's, so all the hours here compare on the same gear.

The Discipline route is the default since 2026-12-14, the user's ruling for now. After Forever's
Priest tuning of 2026-12-15, Discipline ties or beats Holy in dungeons at every level ("Dungeon
healing", below), and it levels a little faster alone (187.2h to Holy's 194.1h, "Hours"). The user
decides for good before making the Priest, the week of 2026-12-21. Until 2026-12-14 the healing
route was the default. BayovCore's Training widget takes its heals and talents from the default.

### The healing route

Holy's healing core first, Meditation next, then Holy's deep talents. It ends in the healing sim's
Holy tank healer build (18/33/0, `TalentsHoly`, docs/healing_priest.md).

| Levels | Talent |
| --- | --- |
| 5-7 | Improved Renew 3 |
| 8-12 | Holy Specialization 5 |
| 13-14 | Divine Fury 2 |
| 15-17 | Inspiration 3 |
| 18-19 | Divine Fury 4 |
| 20 | Holy Binding (with Flash Heal at 20) |
| 21 | Divine Fury 5 |
| 22-24 | Improved Healing 3 |
| 25-26 | Litany of Light 2 |
| 27-31 | Twin Disciplines 5 |
| 32-36 | Mental Strength 5 |
| 37-39 | Meditation 3 |
| 40 | Inner Focus |
| 41-45 | Spiritual Guidance 5 |
| 46-48 | Spiritual Healing 3 |
| 49 | Spirit of Redemption |
| 50 | Prayer of Mending |
| 51 | Improved Power Word: Shield 1 |
| 52-54 | Mental Agility 3 |
| 55 | Holy Nova |

For dungeons from 15 to 20 it has Improved Renew, Holy Specialization, Divine Fury for Heal at 16,
Inspiration on the tank, and Holy Binding with Flash Heal at 20. Meditation needs 10 points in
Discipline first, so it comes at 37 to 39. The other order, Spiritual Guidance, Spiritual Healing
and Prayer of Mending first (Prayer of Mending at 36, its spell at 40) and Meditation at 47, is the
open choice here. As a duo, Meditation first is the faster order, by 15 minutes ("Leveling as
a duo", below). Dungeons could still say otherwise.

### The solo route

wowforever.info's leveling build, 21/23/7, Discipline first: Power in Light 5 (5-9), Wand
Specialization 2, Twin Disciplines 5, Holy Precision 1, Meditation 3 (18-20), Inner Focus, Improved
Power Word: Shield 3, Holy Specialization 5 (25-29), Penance at 30 (its spell comes at 30), Divine Fury
5, Twilight Focus 3, Holy Nova, Blessed Recovery 3, Searing Light 2, Holy Reach 1, Spiritual Guidance
3 (46-48), Spirit Tap 5 and Improved Shadow Word: Pain 2 (49-55).

### The Discipline route (default)

Discipline first and healing talents where it can, then Holy. It ends in the healing sim's
Discipline healer build (31/20/0, `TalentsDiscipline`, docs/healing_priest.md), which is the only
way to Power Infusion. Top Hyjal priests are said to run about 27 Discipline and 19 Holy
(unverified).

| Levels | Talent |
| --- | --- |
| 5-9 | Twin Disciplines 5 |
| 10-14 | Mental Strength 5 |
| 15-17 | Meditation 3 |
| 18-20 | Improved Power Word: Shield 3 |
| 21 | Inner Focus |
| 22-24 | Mental Agility 3 |
| 25 | Soul Warding |
| 26-29 | Renewed Hope 4 |
| 30 | Penance (its spell comes at 30) |
| 31 | Renewed Hope 5 |
| 32-34 | Divine Aegis 3 |
| 35 | Power Infusion |
| 36-38 | Improved Renew 3 |
| 39-43 | Holy Specialization 5 |
| 44-48 | Divine Fury 5 |
| 49-51 | Inspiration 3 |
| 52 | Holy Nova |
| 53-55 | Improved Healing 3 |

What the sims don't count of it:

- Inner Focus and Power Infusion are in the sim, but no leveling rotation casts them. Here they are
  dead points.
- Penance is only cast at mobs, for damage (alone and in the duo). Its heal is never cast.
- Divine Aegis, Renewed Hope and Inspiration work, but they need crit heals or shields on someone
  who is getting hit. Alone we rarely heal, and in the duo the warrior barely needs it, so they add
  next to nothing.
- Discipline talents the route doesn't take and the sim doesn't have: Martyrdom, Improved Inner
  Fire (Inner Fire isn't modelled) and Improved Mana Burn. Silent Resolve is in the sim, but there's
  no threat in the session.

### Hours

1 to 60, gear seeds 21 to 28, 400 sessions a level, the gear judged by the duo's measured weights
(2026-12-13):

| Plan | Hours | Deaths | 1-9 | 10-19 | 20-29 | 30-39 | 40-49 | 50-59 |
|---|---|---|---|---|---|---|---|---|
| Leveling: Holy healer | 194.1 ± 1.0 | 20.9 | 2.9 | 10.8 | 20.4 | 33.7 | 52.9 | 73.3 |
| Leveling: Solo 21/23/7 | 181.7 ± 0.8 | 21.1 | 2.8 | 10.5 | 18.9 | 31.2 | 50.5 | 67.7 |
| Leveling: Discipline 31/20 | 189.5 ± 1.1 | 25.0 | 2.9 | 10.5 | 19.1 | 31.9 | 53.2 | 71.8 |

The Discipline route is 4.6h ± 0.2 faster alone than the Holy one, and 7.8h ± 0.3 slower than the
solo route. It gains from 10 to 39 (Mental Strength, Mental Agility and Penance at 30 come early) and
loses it back from 40, where Holy's damage talents come late (Holy Specialization at 39 to 43,
Divine Fury at 44 to 48) and it has no Power in Light or Searing Light. It dies 4 more times than
Holy, mostly at 40 to 59.

With the hand-set healer weights they took 201.2h and 187.4h: the measured weights buy damage.

Forever's Priest tuning of 2026-12-15 (cheaper shields with Soul Warding, Penance heals twice as
much; docs/dungeon_healing_design.md) takes the Discipline route to 187.2h ± 1.2 alone, 2.3h less,
most of it at 30 to 59 where it rests less (24% of 50-59 resting before, 21% after). The table
above is from before it (`FOREVER_DATE=2026-12-14` gives the same numbers). The solo route,
re-run, comes out the same to the hundredth of an hour, and the Holy route takes neither talent.

The solo route is 12.5h (6%) faster alone, most of it from 30 on (Penance, Power in Light, Searing
Light). We still default to a healing route (Discipline since 2026-12-14), because we heal far
more than we kill alone. The warrior's plan takes 96.1h on the same terms, so a Holy priest grinding alone takes about twice as long.

The rotation's thresholds came from a few hand tries on 2 gear seeds (2026-12-12): Smite and Mind
Blast down to 30% mana beat 50% by about 8h, and resting under 55% mana beat 45%. Power Word: Shield
on every pull cost about 5h for a few deaths less. So it shields only above 60% mana. A Holy Fire
again mid-fight made no difference. Renew under 70% health halved the deaths at no cost in hours.

## Heal ranks

Which rank of each heal to cast, every 4 levels from 10 to 60 (2026-12-12). "Efficient" is the
rank with the most healing per mana, and "fast" the one with the most healing per second. The
cells give the efficient rank, then the fast one when it's another rank.

| Level | +heal | LH | Heal | Flash | GH | Renew | PWS | PoH | PoM |
|---|---|---|---|---|---|---|---|---|---|
| 10 | 0 | 3 | - | - | - | 1 | 1 | - | - |
| 14 | 34 | 2 / 3 | - | - | - | 1 / 2 | 2 | - | - |
| 18 | 45 | 2 / 3 | 1 | - | - | 1 / 2 | 3 | - | - |
| 22 | 70 | 2 / 3 | 1 / 2 | 1 | - | 1 / 3 | 3 | - | - |
| 26 | 99 | 3 | 1 / 2 | 1 / 2 | - | 1 / 4 | 4 | - | - |
| 30 | 139 | 3 | 1 / 3 | 1 / 2 | - | 1 / 4 | 5 | 1 | - |
| 34 | 177 | 3 | 1 / 4 | 1 / 3 | - | 1 / 5 | 5 | 1 | - |
| 38 | 232 | 3 | 3 / 4 | 1 / 4 | - | 1 / 6 | 6 | 1 | - |
| 42 | 232 | 3 | 3 / 4 | 2 / 4 | 1 | 3 / 6 | 7 | 1 / 2 | 1 |
| 46 | 264 | 3 | 3 / 4 | 4 / 5 | 1 / 2 | 5 / 7 | 7 | 1 / 2 | 1 |
| 50 | 322 | 3 | 4 | 5 / 6 | 1 / 2 | 5 / 8 | 8 | 2 / 3 | 2 |
| 54 | 331 | 3 | 4 | 6 | 3 | 6 / 8 | 9 | 2 / 3 | 2 |
| 58 | 409 | 3 | 4 | 6 / 7 | 3 / 4 | 7 / 9 | 9 | 2 / 3 | 2 |
| 60 | 410 | 3 | 4 | 7 | 4 / 5 | 7 / 10 | 10 | 5 | 3 |
| 60 | 0 | 3 | 4 | 7 | 5 | 10 | 10 | 5 | 3 |
| 60 | 700 | 3 | 4 | 5 / 7 | 2 / 5 | 7 / 10 | 10 | 3 / 5 | 3 |

What it assumes:

- Each rank's heal, mana and cast time are the sim's (`sim/priest/healing.go`, the Forever
  client's), at the average of its roll, with the growth per level up to its max level.
- Forever's downranking (`sim/core/downrank.go`): a rank keeps 5% less of its +healing
  coefficient for each level we are past its learn level plus 17. The full table's "Coeff kept"
  column shows what's left.
- +healing is our leveling gear plan's healing and spell power at that level, averaged over gear
  seeds 21 to 28 (the Holy plan judged by the hand-set healer weights). The last two rows show
  level 60 with none and with 700.
- Talents are left out, except Divine Fury's 0.5 sec off Heal and Greater Heal (5 points by 21 on
  the healing route). The others (Spiritual Healing, Improved Healing, Holy Specialization) move
  every rank of a heal alike, so they don't change which rank is best.
- Instant spells count a 1.5 sec global cooldown as their time. Renew's number is all five ticks
  (15 sec). Prayer of Healing heals each of us, so a duo gets twice the table's number. Prayer of
  Mending is one heal, its first: in a duo its jumps wait on the priest, who isn't hit.
  Power Word: Shield is what it absorbs.

What it says:

- Lesser Heal 3 heals the most per mana of the direct heals until about 40 (3.2 to 3.4 a mana,
  Heal 2.6 to 2.9), but slowly (2.5 sec for 250). Lesser Heal 2 is a little cheaper
  than rank 3 until about 24.
- From about 42 Heal 3 and 4 and Greater Heal pass it, as Lesser Heal 3 loses its +healing. Heal
  1 and 2 lose theirs from 33 and 39.
- Greater Heal heals about the same per mana at every rank (2.9 to 3.3 with our gear), so the rank
  that covers the warrior's missing health is the right one. Its top rank is the fastest.
- Flash Heal is the least efficient direct heal at every level. Use its top rank when speed
  matters, and don't downrank it.
- Renew rank 1 heals the most per mana until about 38 (it costs 30), but only 45 to 150 over 15
  sec. The top Renew is the fast one.
- Power Word: Shield's top rank is both the most efficient and the fastest at every level.
- Prayer of Healing is the worst per mana (0.5 to 0.7 for each of us), even counted twice.

The Duo rotation (below) casts heals by deficit, biggest rank first, and so follows these ranks
for Heal and Greater Heal. What it casts, rank by rank, is in "Duo report" below. For dungeons the
ranks were searched ("Heal ranks for dungeons", below).

<details>
<summary>Every rank, every 4 levels</summary>

| Level | +heal | Rank | Mana | Cast | Heal | Heal/mana | Heal/sec | Coeff kept | Best |
|---|---|---|---|---|---|---|---|---|---|
| 10 | 0 | Lesser Heal 1 | 30 | 1.5 | 52 | 1.72 | 34 | 100% |  |
| 10 | 0 | Lesser Heal 2 | 45 | 2.0 | 97 | 2.17 | 49 | 100% |  |
| 10 | 0 | Lesser Heal 3 | 75 | 2.5 | 163 | 2.17 | 65 | 100% | efficient fast |
| 10 | 0 | Renew 1 | 30 | instant | 45 | 1.50 | 30 | 100% | efficient fast |
| 10 | 0 | Power Word: Shield 1 | 45 | instant | 47 | 1.05 | 31 | 100% | efficient fast |
| 14 | 34 | Lesser Heal 1 | 30 | 1.5 | 66 | 2.21 | 44 | 100% |  |
| 14 | 34 | Lesser Heal 2 | 45 | 2.0 | 117 | 2.60 | 58 | 100% | efficient |
| 14 | 34 | Lesser Heal 3 | 75 | 2.5 | 192 | 2.56 | 77 | 100% | fast |
| 14 | 34 | Renew 1 | 30 | instant | 79 | 2.63 | 53 | 100% | efficient |
| 14 | 34 | Renew 2 | 65 | instant | 109 | 1.68 | 73 | 100% | fast |
| 14 | 34 | Power Word: Shield 1 | 45 | instant | 51 | 1.14 | 34 | 100% |  |
| 14 | 34 | Power Word: Shield 2 | 80 | instant | 92 | 1.15 | 61 | 100% | efficient fast |
| 18 | 45 | Lesser Heal 1 | 30 | 1.5 | 71 | 2.36 | 47 | 100% |  |
| 18 | 45 | Lesser Heal 2 | 45 | 2.0 | 123 | 2.74 | 62 | 100% | efficient |
| 18 | 45 | Lesser Heal 3 | 75 | 2.5 | 201 | 2.68 | 80 | 100% | fast |
| 18 | 45 | Heal 1 | 155 | 2.7 | 313 | 2.02 | 116 | 100% | efficient fast |
| 18 | 45 | Renew 1 | 30 | instant | 90 | 3.00 | 60 | 100% | efficient |
| 18 | 45 | Renew 2 | 65 | instant | 120 | 1.85 | 80 | 100% | fast |
| 18 | 45 | Power Word: Shield 1 | 45 | instant | 53 | 1.17 | 35 | 100% |  |
| 18 | 45 | Power Word: Shield 2 | 80 | instant | 97 | 1.21 | 64 | 100% |  |
| 18 | 45 | Power Word: Shield 3 | 130 | instant | 159 | 1.22 | 106 | 100% | efficient fast |
| 22 | 70 | Lesser Heal 1 | 30 | 1.5 | 76 | 2.52 | 50 | 80% |  |
| 22 | 70 | Lesser Heal 2 | 45 | 2.0 | 135 | 3.01 | 68 | 95% | efficient |
| 22 | 70 | Lesser Heal 3 | 75 | 2.5 | 219 | 2.92 | 88 | 100% | fast |
| 22 | 70 | Heal 1 | 155 | 2.5 | 340 | 2.19 | 136 | 100% | efficient |
| 22 | 70 | Heal 2 | 205 | 2.5 | 435 | 2.12 | 174 | 100% | fast |
| 22 | 70 | Flash Heal 1 | 125 | 1.5 | 228 | 1.82 | 152 | 100% | efficient fast |
| 22 | 70 | Renew 1 | 30 | instant | 115 | 3.83 | 77 | 100% | efficient |
| 22 | 70 | Renew 2 | 65 | instant | 145 | 2.23 | 97 | 100% |  |
| 22 | 70 | Renew 3 | 105 | instant | 195 | 1.86 | 130 | 100% | fast |
| 22 | 70 | Power Word: Shield 1 | 45 | instant | 55 | 1.22 | 37 | 100% |  |
| 22 | 70 | Power Word: Shield 2 | 80 | instant | 99 | 1.24 | 66 | 100% |  |
| 22 | 70 | Power Word: Shield 3 | 130 | instant | 167 | 1.29 | 112 | 100% | efficient fast |
| 26 | 99 | Lesser Heal 1 | 30 | 1.5 | 77 | 2.57 | 51 | 60% |  |
| 26 | 99 | Lesser Heal 2 | 45 | 2.0 | 140 | 3.11 | 70 | 75% |  |
| 26 | 99 | Lesser Heal 3 | 75 | 2.5 | 240 | 3.20 | 96 | 100% | efficient fast |
| 26 | 99 | Heal 1 | 155 | 2.5 | 365 | 2.35 | 146 | 100% | efficient |
| 26 | 99 | Heal 2 | 205 | 2.5 | 471 | 2.30 | 189 | 100% | fast |
| 26 | 99 | Flash Heal 1 | 125 | 1.5 | 246 | 1.97 | 164 | 100% | efficient |
| 26 | 99 | Flash Heal 2 | 155 | 1.5 | 291 | 1.88 | 194 | 100% | fast |
| 26 | 99 | Renew 1 | 30 | instant | 139 | 4.64 | 93 | 95% | efficient |
| 26 | 99 | Renew 2 | 65 | instant | 174 | 2.68 | 116 | 100% |  |
| 26 | 99 | Renew 3 | 105 | instant | 224 | 2.13 | 149 | 100% |  |
| 26 | 99 | Renew 4 | 140 | instant | 259 | 1.85 | 173 | 100% | fast |
| 26 | 99 | Power Word: Shield 1 | 45 | instant | 56 | 1.25 | 38 | 85% |  |
| 26 | 99 | Power Word: Shield 2 | 80 | instant | 102 | 1.27 | 68 | 100% |  |
| 26 | 99 | Power Word: Shield 3 | 130 | instant | 172 | 1.32 | 115 | 100% |  |
| 26 | 99 | Power Word: Shield 4 | 175 | instant | 240 | 1.37 | 160 | 100% | efficient fast |
| 30 | 139 | Lesser Heal 1 | 30 | 1.5 | 75 | 2.52 | 50 | 40% |  |
| 30 | 139 | Lesser Heal 2 | 45 | 2.0 | 141 | 3.14 | 71 | 55% |  |
| 30 | 139 | Lesser Heal 3 | 75 | 2.5 | 253 | 3.38 | 101 | 85% | efficient fast |
| 30 | 139 | Heal 1 | 155 | 2.5 | 399 | 2.57 | 160 | 100% | efficient |
| 30 | 139 | Heal 2 | 205 | 2.5 | 509 | 2.48 | 203 | 100% |  |
| 30 | 139 | Heal 3 | 255 | 2.5 | 650 | 2.55 | 260 | 100% | fast |
| 30 | 139 | Flash Heal 1 | 125 | 1.5 | 263 | 2.11 | 175 | 100% | efficient |
| 30 | 139 | Flash Heal 2 | 155 | 1.5 | 317 | 2.05 | 212 | 100% | fast |
| 30 | 139 | Renew 1 | 30 | instant | 149 | 4.98 | 100 | 75% | efficient |
| 30 | 139 | Renew 2 | 65 | instant | 214 | 3.29 | 143 | 100% |  |
| 30 | 139 | Renew 3 | 105 | instant | 264 | 2.51 | 176 | 100% |  |
| 30 | 139 | Renew 4 | 140 | instant | 299 | 2.14 | 199 | 100% | fast |
| 30 | 139 | Power Word: Shield 1 | 45 | instant | 57 | 1.27 | 38 | 65% |  |
| 30 | 139 | Power Word: Shield 2 | 80 | instant | 105 | 1.32 | 70 | 95% |  |
| 30 | 139 | Power Word: Shield 3 | 130 | instant | 176 | 1.35 | 117 | 100% |  |
| 30 | 139 | Power Word: Shield 4 | 175 | instant | 250 | 1.43 | 167 | 100% |  |
| 30 | 139 | Power Word: Shield 5 | 210 | instant | 305 | 1.45 | 203 | 100% | efficient fast |
| 30 | 139 | Prayer of Healing 1 | 410 | 3.0 | 218 | 0.53 | 73 | 100% | efficient fast |
| 34 | 177 | Lesser Heal 1 | 30 | 1.5 | 67 | 2.23 | 45 | 20% |  |
| 34 | 177 | Lesser Heal 2 | 45 | 2.0 | 133 | 2.95 | 66 | 35% |  |
| 34 | 177 | Lesser Heal 3 | 75 | 2.5 | 251 | 3.35 | 100 | 65% | efficient fast |
| 34 | 177 | Heal 1 | 155 | 2.5 | 424 | 2.74 | 170 | 95% | efficient |
| 34 | 177 | Heal 2 | 205 | 2.5 | 541 | 2.64 | 216 | 100% |  |
| 34 | 177 | Heal 3 | 255 | 2.5 | 695 | 2.72 | 278 | 100% |  |
| 34 | 177 | Heal 4 | 305 | 2.5 | 803 | 2.63 | 321 | 100% | fast |
| 34 | 177 | Flash Heal 1 | 125 | 1.5 | 279 | 2.24 | 186 | 100% | efficient |
| 34 | 177 | Flash Heal 2 | 155 | 1.5 | 336 | 2.17 | 224 | 100% |  |
| 34 | 177 | Flash Heal 3 | 185 | 1.5 | 393 | 2.12 | 262 | 100% | fast |
| 34 | 177 | Renew 1 | 30 | instant | 142 | 4.75 | 95 | 55% | efficient |
| 34 | 177 | Renew 2 | 65 | instant | 225 | 3.47 | 150 | 85% |  |
| 34 | 177 | Renew 3 | 105 | instant | 302 | 2.88 | 201 | 100% |  |
| 34 | 177 | Renew 4 | 140 | instant | 337 | 2.41 | 225 | 100% |  |
| 34 | 177 | Renew 5 | 170 | instant | 382 | 2.25 | 255 | 100% | fast |
| 34 | 177 | Power Word: Shield 1 | 45 | instant | 56 | 1.24 | 37 | 45% |  |
| 34 | 177 | Power Word: Shield 2 | 80 | instant | 105 | 1.32 | 70 | 75% |  |
| 34 | 177 | Power Word: Shield 3 | 130 | instant | 180 | 1.38 | 120 | 100% |  |
| 34 | 177 | Power Word: Shield 4 | 175 | instant | 254 | 1.45 | 169 | 100% |  |
| 34 | 177 | Power Word: Shield 5 | 210 | instant | 318 | 1.51 | 212 | 100% | efficient fast |
| 34 | 177 | Prayer of Healing 1 | 410 | 3.0 | 232 | 0.57 | 77 | 100% | efficient fast |
| 38 | 232 | Lesser Heal 1 | 30 | 1.5 | 52 | 1.72 | 34 | 0% |  |
| 38 | 232 | Lesser Heal 2 | 45 | 2.0 | 117 | 2.61 | 59 | 15% |  |
| 38 | 232 | Lesser Heal 3 | 75 | 2.5 | 244 | 3.25 | 97 | 45% | efficient fast |
| 38 | 232 | Heal 1 | 155 | 2.5 | 429 | 2.77 | 172 | 75% |  |
| 38 | 232 | Heal 2 | 205 | 2.5 | 588 | 2.87 | 235 | 100% |  |
| 38 | 232 | Heal 3 | 255 | 2.5 | 742 | 2.91 | 297 | 100% | efficient |
| 38 | 232 | Heal 4 | 305 | 2.5 | 868 | 2.85 | 347 | 100% | fast |
| 38 | 232 | Flash Heal 1 | 125 | 1.5 | 298 | 2.38 | 199 | 95% | efficient |
| 38 | 232 | Flash Heal 2 | 155 | 1.5 | 360 | 2.32 | 240 | 100% |  |
| 38 | 232 | Flash Heal 3 | 185 | 1.5 | 424 | 2.29 | 283 | 100% |  |
| 38 | 232 | Flash Heal 4 | 215 | 1.5 | 483 | 2.24 | 322 | 100% | fast |
| 38 | 232 | Renew 1 | 30 | instant | 126 | 4.21 | 84 | 35% | efficient |
| 38 | 232 | Renew 2 | 65 | instant | 226 | 3.47 | 151 | 65% |  |
| 38 | 232 | Renew 3 | 105 | instant | 345 | 3.29 | 230 | 95% |  |
| 38 | 232 | Renew 4 | 140 | instant | 392 | 2.80 | 261 | 100% |  |
| 38 | 232 | Renew 5 | 170 | instant | 437 | 2.57 | 291 | 100% |  |
| 38 | 232 | Renew 6 | 205 | instant | 502 | 2.45 | 335 | 100% | fast |
| 38 | 232 | Power Word: Shield 1 | 45 | instant | 54 | 1.20 | 36 | 25% |  |
| 38 | 232 | Power Word: Shield 2 | 80 | instant | 105 | 1.31 | 70 | 55% |  |
| 38 | 232 | Power Word: Shield 3 | 130 | instant | 182 | 1.40 | 121 | 85% |  |
| 38 | 232 | Power Word: Shield 4 | 175 | instant | 259 | 1.48 | 173 | 100% |  |
| 38 | 232 | Power Word: Shield 5 | 210 | instant | 326 | 1.55 | 217 | 100% |  |
| 38 | 232 | Power Word: Shield 6 | 250 | instant | 396 | 1.59 | 264 | 100% | efficient fast |
| 38 | 232 | Prayer of Healing 1 | 410 | 3.0 | 251 | 0.61 | 84 | 100% | efficient fast |
| 42 | 232 | Lesser Heal 1 | 30 | 1.5 | 52 | 1.72 | 34 | 0% |  |
| 42 | 232 | Lesser Heal 2 | 45 | 2.0 | 97 | 2.17 | 49 | 0% |  |
| 42 | 232 | Lesser Heal 3 | 75 | 2.5 | 210 | 2.81 | 84 | 25% | efficient fast |
| 42 | 232 | Heal 1 | 155 | 2.5 | 389 | 2.51 | 156 | 55% |  |
| 42 | 232 | Heal 2 | 205 | 2.5 | 559 | 2.72 | 223 | 85% |  |
| 42 | 232 | Heal 3 | 255 | 2.5 | 742 | 2.91 | 297 | 100% | efficient |
| 42 | 232 | Heal 4 | 305 | 2.5 | 872 | 2.86 | 349 | 100% | fast |
| 42 | 232 | Flash Heal 1 | 125 | 1.5 | 278 | 2.23 | 185 | 75% |  |
| 42 | 232 | Flash Heal 2 | 155 | 1.5 | 360 | 2.32 | 240 | 100% | efficient |
| 42 | 232 | Flash Heal 3 | 185 | 1.5 | 424 | 2.29 | 283 | 100% |  |
| 42 | 232 | Flash Heal 4 | 215 | 1.5 | 494 | 2.30 | 329 | 100% | fast |
| 42 | 232 | Greater Heal 1 | 370 | 2.5 | 1053 | 2.85 | 421 | 100% | efficient fast |
| 42 | 232 | Renew 1 | 30 | instant | 80 | 2.66 | 53 | 15% |  |
| 42 | 232 | Renew 2 | 65 | instant | 179 | 2.76 | 120 | 45% |  |
| 42 | 232 | Renew 3 | 105 | instant | 299 | 2.85 | 199 | 75% | efficient |
| 42 | 232 | Renew 4 | 140 | instant | 392 | 2.80 | 261 | 100% |  |
| 42 | 232 | Renew 5 | 170 | instant | 437 | 2.57 | 291 | 100% |  |
| 42 | 232 | Renew 6 | 205 | instant | 502 | 2.45 | 335 | 100% | fast |
| 42 | 232 | Power Word: Shield 1 | 45 | instant | 49 | 1.09 | 33 | 5% |  |
| 42 | 232 | Power Word: Shield 2 | 80 | instant | 100 | 1.25 | 67 | 35% |  |
| 42 | 232 | Power Word: Shield 3 | 130 | instant | 177 | 1.36 | 118 | 65% |  |
| 42 | 232 | Power Word: Shield 4 | 175 | instant | 258 | 1.47 | 172 | 95% |  |
| 42 | 232 | Power Word: Shield 5 | 210 | instant | 326 | 1.55 | 217 | 100% |  |
| 42 | 232 | Power Word: Shield 6 | 250 | instant | 404 | 1.62 | 269 | 100% |  |
| 42 | 232 | Power Word: Shield 7 | 300 | instant | 493 | 1.64 | 329 | 100% | efficient fast |
| 42 | 232 | Prayer of Healing 1 | 410 | 3.0 | 252 | 0.61 | 84 | 100% | efficient |
| 42 | 232 | Prayer of Healing 2 | 560 | 3.0 | 333 | 0.60 | 111 | 100% | fast |
| 42 | 232 | Prayer of Mending 1 | 210 | instant | 272 | 1.29 | 181 | 100% | efficient fast |
| 46 | 264 | Lesser Heal 1 | 30 | 1.5 | 52 | 1.72 | 34 | 0% |  |
| 46 | 264 | Lesser Heal 2 | 45 | 2.0 | 97 | 2.17 | 49 | 0% |  |
| 46 | 264 | Lesser Heal 3 | 75 | 2.5 | 178 | 2.38 | 71 | 5% | efficient fast |
| 46 | 264 | Heal 1 | 155 | 2.5 | 359 | 2.32 | 144 | 35% |  |
| 46 | 264 | Heal 2 | 205 | 2.5 | 537 | 2.62 | 215 | 65% |  |
| 46 | 264 | Heal 3 | 255 | 2.5 | 758 | 2.97 | 303 | 95% | efficient |
| 46 | 264 | Heal 4 | 305 | 2.5 | 900 | 2.95 | 360 | 100% | fast |
| 46 | 264 | Flash Heal 1 | 125 | 1.5 | 266 | 2.13 | 177 | 55% |  |
| 46 | 264 | Flash Heal 2 | 155 | 1.5 | 356 | 2.30 | 238 | 85% |  |
| 46 | 264 | Flash Heal 3 | 185 | 1.5 | 438 | 2.37 | 292 | 100% |  |
| 46 | 264 | Flash Heal 4 | 215 | 1.5 | 510 | 2.37 | 340 | 100% | efficient |
| 46 | 264 | Flash Heal 5 | 265 | 1.5 | 627 | 2.37 | 418 | 100% | fast |
| 46 | 264 | Greater Heal 1 | 370 | 2.5 | 1096 | 2.96 | 438 | 100% | efficient |
| 46 | 264 | Greater Heal 2 | 455 | 2.5 | 1325 | 2.91 | 530 | 100% | fast |
| 46 | 264 | Renew 1 | 30 | instant | 45 | 1.50 | 30 | 0% |  |
| 46 | 264 | Renew 2 | 65 | instant | 141 | 2.17 | 94 | 25% |  |
| 46 | 264 | Renew 3 | 105 | instant | 270 | 2.57 | 180 | 55% |  |
| 46 | 264 | Renew 4 | 140 | instant | 384 | 2.75 | 256 | 85% |  |
| 46 | 264 | Renew 5 | 170 | instant | 469 | 2.76 | 313 | 100% | efficient |
| 46 | 264 | Renew 6 | 205 | instant | 534 | 2.60 | 356 | 100% |  |
| 46 | 264 | Renew 7 | 250 | instant | 634 | 2.54 | 423 | 100% | fast |
| 46 | 264 | Power Word: Shield 1 | 45 | instant | 48 | 1.07 | 32 | 0% |  |
| 46 | 264 | Power Word: Shield 2 | 80 | instant | 96 | 1.20 | 64 | 15% |  |
| 46 | 264 | Power Word: Shield 3 | 130 | instant | 174 | 1.34 | 116 | 45% |  |
| 46 | 264 | Power Word: Shield 4 | 175 | instant | 256 | 1.46 | 171 | 75% |  |
| 46 | 264 | Power Word: Shield 5 | 210 | instant | 329 | 1.57 | 219 | 100% |  |
| 46 | 264 | Power Word: Shield 6 | 250 | instant | 407 | 1.63 | 272 | 100% |  |
| 46 | 264 | Power Word: Shield 7 | 300 | instant | 508 | 1.69 | 339 | 100% | efficient fast |
| 46 | 264 | Prayer of Healing 1 | 410 | 3.0 | 261 | 0.64 | 87 | 100% | efficient |
| 46 | 264 | Prayer of Healing 2 | 560 | 3.0 | 347 | 0.62 | 116 | 100% | fast |
| 46 | 264 | Prayer of Mending 1 | 210 | instant | 285 | 1.36 | 190 | 100% | efficient fast |
| 50 | 322 | Lesser Heal 1 | 30 | 1.5 | 52 | 1.72 | 34 | 0% |  |
| 50 | 322 | Lesser Heal 2 | 45 | 2.0 | 97 | 2.17 | 49 | 0% |  |
| 50 | 322 | Lesser Heal 3 | 75 | 2.5 | 169 | 2.25 | 68 | 0% | efficient fast |
| 50 | 322 | Heal 1 | 155 | 2.5 | 321 | 2.07 | 129 | 15% |  |
| 50 | 322 | Heal 2 | 205 | 2.5 | 514 | 2.51 | 205 | 45% |  |
| 50 | 322 | Heal 3 | 255 | 2.5 | 750 | 2.94 | 300 | 75% |  |
| 50 | 322 | Heal 4 | 305 | 2.5 | 949 | 3.11 | 380 | 100% | efficient fast |
| 50 | 322 | Flash Heal 1 | 125 | 1.5 | 252 | 2.01 | 168 | 35% |  |
| 50 | 322 | Flash Heal 2 | 155 | 1.5 | 350 | 2.26 | 233 | 65% |  |
| 50 | 322 | Flash Heal 3 | 185 | 1.5 | 456 | 2.46 | 304 | 95% |  |
| 50 | 322 | Flash Heal 4 | 215 | 1.5 | 535 | 2.49 | 357 | 100% |  |
| 50 | 322 | Flash Heal 5 | 265 | 1.5 | 662 | 2.50 | 441 | 100% | efficient |
| 50 | 322 | Flash Heal 6 | 315 | 1.5 | 782 | 2.48 | 521 | 100% | fast |
| 50 | 322 | Greater Heal 1 | 370 | 2.5 | 1145 | 3.10 | 458 | 100% | efficient |
| 50 | 322 | Greater Heal 2 | 455 | 2.5 | 1398 | 3.07 | 559 | 100% | fast |
| 50 | 322 | Renew 1 | 30 | instant | 45 | 1.50 | 30 | 0% |  |
| 50 | 322 | Renew 2 | 65 | instant | 91 | 1.40 | 61 | 5% |  |
| 50 | 322 | Renew 3 | 105 | instant | 238 | 2.26 | 158 | 35% |  |
| 50 | 322 | Renew 4 | 140 | instant | 369 | 2.64 | 246 | 65% |  |
| 50 | 322 | Renew 5 | 170 | instant | 511 | 3.01 | 341 | 95% | efficient |
| 50 | 322 | Renew 6 | 205 | instant | 592 | 2.89 | 395 | 100% |  |
| 50 | 322 | Renew 7 | 250 | instant | 692 | 2.77 | 461 | 100% |  |
| 50 | 322 | Renew 8 | 305 | instant | 832 | 2.73 | 555 | 100% | fast |
| 50 | 322 | Power Word: Shield 1 | 45 | instant | 48 | 1.07 | 32 | 0% |  |
| 50 | 322 | Power Word: Shield 2 | 80 | instant | 92 | 1.15 | 61 | 0% |  |
| 50 | 322 | Power Word: Shield 3 | 130 | instant | 170 | 1.31 | 113 | 25% |  |
| 50 | 322 | Power Word: Shield 4 | 175 | instant | 254 | 1.45 | 169 | 55% |  |
| 50 | 322 | Power Word: Shield 5 | 210 | instant | 330 | 1.57 | 220 | 85% |  |
| 50 | 322 | Power Word: Shield 6 | 250 | instant | 413 | 1.65 | 275 | 100% |  |
| 50 | 322 | Power Word: Shield 7 | 300 | instant | 517 | 1.72 | 345 | 100% |  |
| 50 | 322 | Power Word: Shield 8 | 355 | instant | 630 | 1.77 | 420 | 100% | efficient fast |
| 50 | 322 | Prayer of Healing 1 | 410 | 3.0 | 263 | 0.64 | 88 | 85% |  |
| 50 | 322 | Prayer of Healing 2 | 560 | 3.0 | 366 | 0.65 | 122 | 100% | efficient |
| 50 | 322 | Prayer of Healing 3 | 770 | 3.0 | 493 | 0.64 | 164 | 100% | fast |
| 50 | 322 | Prayer of Mending 2 | 305 | instant | 436 | 1.43 | 291 | 100% | efficient fast |
| 54 | 331 | Lesser Heal 1 | 30 | 1.5 | 52 | 1.72 | 34 | 0% |  |
| 54 | 331 | Lesser Heal 2 | 45 | 2.0 | 97 | 2.17 | 49 | 0% |  |
| 54 | 331 | Lesser Heal 3 | 75 | 2.5 | 169 | 2.25 | 68 | 0% | efficient fast |
| 54 | 331 | Heal 1 | 155 | 2.5 | 280 | 1.81 | 112 | 0% |  |
| 54 | 331 | Heal 2 | 205 | 2.5 | 460 | 2.25 | 184 | 25% |  |
| 54 | 331 | Heal 3 | 255 | 2.5 | 699 | 2.74 | 280 | 55% |  |
| 54 | 331 | Heal 4 | 305 | 2.5 | 915 | 3.00 | 366 | 85% | efficient fast |
| 54 | 331 | Flash Heal 1 | 125 | 1.5 | 225 | 1.80 | 150 | 15% |  |
| 54 | 331 | Flash Heal 2 | 155 | 1.5 | 324 | 2.09 | 216 | 45% |  |
| 54 | 331 | Flash Heal 3 | 185 | 1.5 | 431 | 2.33 | 287 | 75% |  |
| 54 | 331 | Flash Heal 4 | 215 | 1.5 | 539 | 2.51 | 359 | 100% |  |
| 54 | 331 | Flash Heal 5 | 265 | 1.5 | 665 | 2.51 | 444 | 100% |  |
| 54 | 331 | Flash Heal 6 | 315 | 1.5 | 801 | 2.54 | 534 | 100% | efficient fast |
| 54 | 331 | Greater Heal 1 | 370 | 2.5 | 1153 | 3.12 | 461 | 100% |  |
| 54 | 331 | Greater Heal 2 | 455 | 2.5 | 1412 | 3.10 | 565 | 100% |  |
| 54 | 331 | Greater Heal 3 | 545 | 2.5 | 1700 | 3.12 | 680 | 100% | efficient fast |
| 54 | 331 | Renew 1 | 30 | instant | 45 | 1.50 | 30 | 0% |  |
| 54 | 331 | Renew 2 | 65 | instant | 75 | 1.15 | 50 | 0% |  |
| 54 | 331 | Renew 3 | 105 | instant | 175 | 1.66 | 116 | 15% |  |
| 54 | 331 | Renew 4 | 140 | instant | 309 | 2.21 | 206 | 45% |  |
| 54 | 331 | Renew 5 | 170 | instant | 453 | 2.67 | 302 | 75% |  |
| 54 | 331 | Renew 6 | 205 | instant | 601 | 2.93 | 401 | 100% | efficient |
| 54 | 331 | Renew 7 | 250 | instant | 701 | 2.80 | 467 | 100% |  |
| 54 | 331 | Renew 8 | 305 | instant | 841 | 2.76 | 561 | 100% | fast |
| 54 | 331 | Power Word: Shield 1 | 45 | instant | 48 | 1.07 | 32 | 0% |  |
| 54 | 331 | Power Word: Shield 2 | 80 | instant | 92 | 1.15 | 61 | 0% |  |
| 54 | 331 | Power Word: Shield 3 | 130 | instant | 164 | 1.26 | 109 | 5% |  |
| 54 | 331 | Power Word: Shield 4 | 175 | instant | 248 | 1.41 | 165 | 35% |  |
| 54 | 331 | Power Word: Shield 5 | 210 | instant | 324 | 1.54 | 216 | 65% |  |
| 54 | 331 | Power Word: Shield 6 | 250 | instant | 412 | 1.65 | 275 | 95% |  |
| 54 | 331 | Power Word: Shield 7 | 300 | instant | 518 | 1.73 | 345 | 100% |  |
| 54 | 331 | Power Word: Shield 8 | 355 | instant | 641 | 1.81 | 427 | 100% |  |
| 54 | 331 | Power Word: Shield 9 | 425 | instant | 782 | 1.84 | 521 | 100% | efficient fast |
| 54 | 331 | Prayer of Healing 1 | 410 | 3.0 | 247 | 0.60 | 82 | 65% |  |
| 54 | 331 | Prayer of Healing 2 | 560 | 3.0 | 369 | 0.66 | 123 | 100% | efficient |
| 54 | 331 | Prayer of Healing 3 | 770 | 3.0 | 501 | 0.65 | 167 | 100% | fast |
| 54 | 331 | Prayer of Mending 2 | 305 | instant | 440 | 1.44 | 293 | 100% | efficient fast |
| 58 | 409 | Lesser Heal 1 | 30 | 1.5 | 52 | 1.72 | 34 | 0% |  |
| 58 | 409 | Lesser Heal 2 | 45 | 2.0 | 97 | 2.17 | 49 | 0% |  |
| 58 | 409 | Lesser Heal 3 | 75 | 2.5 | 169 | 2.25 | 68 | 0% | efficient fast |
| 58 | 409 | Heal 1 | 155 | 2.5 | 280 | 1.81 | 112 | 0% |  |
| 58 | 409 | Heal 2 | 205 | 2.5 | 407 | 1.99 | 163 | 5% |  |
| 58 | 409 | Heal 3 | 255 | 2.5 | 666 | 2.61 | 266 | 35% |  |
| 58 | 409 | Heal 4 | 305 | 2.5 | 901 | 2.96 | 361 | 65% | efficient fast |
| 58 | 409 | Flash Heal 1 | 125 | 1.5 | 203 | 1.63 | 136 | 0% |  |
| 58 | 409 | Flash Heal 2 | 155 | 1.5 | 304 | 1.96 | 203 | 25% |  |
| 58 | 409 | Flash Heal 3 | 185 | 1.5 | 421 | 2.28 | 281 | 55% |  |
| 58 | 409 | Flash Heal 4 | 215 | 1.5 | 546 | 2.54 | 364 | 85% |  |
| 58 | 409 | Flash Heal 5 | 265 | 1.5 | 699 | 2.64 | 466 | 100% |  |
| 58 | 409 | Flash Heal 6 | 315 | 1.5 | 838 | 2.66 | 559 | 100% | efficient |
| 58 | 409 | Flash Heal 7 | 380 | 1.5 | 1009 | 2.65 | 673 | 100% | fast |
| 58 | 409 | Greater Heal 1 | 370 | 2.5 | 1202 | 3.25 | 481 | 95% |  |
| 58 | 409 | Greater Heal 2 | 455 | 2.5 | 1479 | 3.25 | 591 | 100% |  |
| 58 | 409 | Greater Heal 3 | 545 | 2.5 | 1787 | 3.28 | 715 | 100% | efficient |
| 58 | 409 | Greater Heal 4 | 655 | 2.5 | 2133 | 3.26 | 853 | 100% | fast |
| 58 | 409 | Renew 1 | 30 | instant | 45 | 1.50 | 30 | 0% |  |
| 58 | 409 | Renew 2 | 65 | instant | 75 | 1.15 | 50 | 0% |  |
| 58 | 409 | Renew 3 | 105 | instant | 125 | 1.19 | 83 | 0% |  |
| 58 | 409 | Renew 4 | 140 | instant | 262 | 1.87 | 175 | 25% |  |
| 58 | 409 | Renew 5 | 170 | instant | 430 | 2.53 | 287 | 55% |  |
| 58 | 409 | Renew 6 | 205 | instant | 618 | 3.01 | 412 | 85% |  |
| 58 | 409 | Renew 7 | 250 | instant | 779 | 3.12 | 519 | 100% | efficient |
| 58 | 409 | Renew 8 | 305 | instant | 919 | 3.01 | 613 | 100% |  |
| 58 | 409 | Renew 9 | 365 | instant | 1079 | 2.96 | 719 | 100% | fast |
| 58 | 409 | Power Word: Shield 1 | 45 | instant | 48 | 1.07 | 32 | 0% |  |
| 58 | 409 | Power Word: Shield 2 | 80 | instant | 92 | 1.15 | 61 | 0% |  |
| 58 | 409 | Power Word: Shield 3 | 130 | instant | 162 | 1.25 | 108 | 0% |  |
| 58 | 409 | Power Word: Shield 4 | 175 | instant | 242 | 1.38 | 161 | 15% |  |
| 58 | 409 | Power Word: Shield 5 | 210 | instant | 321 | 1.53 | 214 | 45% |  |
| 58 | 409 | Power Word: Shield 6 | 250 | instant | 412 | 1.65 | 274 | 75% |  |
| 58 | 409 | Power Word: Shield 7 | 300 | instant | 526 | 1.75 | 351 | 100% |  |
| 58 | 409 | Power Word: Shield 8 | 355 | instant | 649 | 1.83 | 433 | 100% |  |
| 58 | 409 | Power Word: Shield 9 | 425 | instant | 806 | 1.90 | 537 | 100% | efficient fast |
| 58 | 409 | Prayer of Healing 1 | 410 | 3.0 | 238 | 0.58 | 79 | 45% |  |
| 58 | 409 | Prayer of Healing 2 | 560 | 3.0 | 385 | 0.69 | 128 | 95% | efficient |
| 58 | 409 | Prayer of Healing 3 | 770 | 3.0 | 528 | 0.69 | 176 | 100% | fast |
| 58 | 409 | Prayer of Mending 2 | 305 | instant | 473 | 1.55 | 316 | 100% | efficient fast |
| 60 | 410 | Lesser Heal 1 | 30 | 1.5 | 52 | 1.72 | 34 | 0% |  |
| 60 | 410 | Lesser Heal 2 | 45 | 2.0 | 97 | 2.17 | 49 | 0% |  |
| 60 | 410 | Lesser Heal 3 | 75 | 2.5 | 169 | 2.25 | 68 | 0% | efficient fast |
| 60 | 410 | Heal 1 | 155 | 2.5 | 280 | 1.81 | 112 | 0% |  |
| 60 | 410 | Heal 2 | 205 | 2.5 | 390 | 1.90 | 156 | 0% |  |
| 60 | 410 | Heal 3 | 255 | 2.5 | 631 | 2.47 | 252 | 25% |  |
| 60 | 410 | Heal 4 | 305 | 2.5 | 867 | 2.84 | 347 | 55% | efficient fast |
| 60 | 410 | Flash Heal 1 | 125 | 1.5 | 203 | 1.63 | 136 | 0% |  |
| 60 | 410 | Flash Heal 2 | 155 | 1.5 | 286 | 1.85 | 191 | 15% |  |
| 60 | 410 | Flash Heal 3 | 185 | 1.5 | 404 | 2.18 | 269 | 45% |  |
| 60 | 410 | Flash Heal 4 | 215 | 1.5 | 529 | 2.46 | 353 | 75% |  |
| 60 | 410 | Flash Heal 5 | 265 | 1.5 | 699 | 2.64 | 466 | 100% |  |
| 60 | 410 | Flash Heal 6 | 315 | 1.5 | 838 | 2.66 | 559 | 100% |  |
| 60 | 410 | Flash Heal 7 | 380 | 1.5 | 1018 | 2.68 | 678 | 100% | efficient fast |
| 60 | 410 | Greater Heal 1 | 370 | 2.5 | 1168 | 3.16 | 467 | 85% |  |
| 60 | 410 | Greater Heal 2 | 455 | 2.5 | 1479 | 3.25 | 592 | 100% |  |
| 60 | 410 | Greater Heal 3 | 545 | 2.5 | 1787 | 3.28 | 715 | 100% |  |
| 60 | 410 | Greater Heal 4 | 655 | 2.5 | 2148 | 3.28 | 859 | 100% | efficient |
| 60 | 410 | Greater Heal 5 | 710 | 2.5 | 2311 | 3.26 | 925 | 100% | fast |
| 60 | 410 | Renew 1 | 30 | instant | 45 | 1.50 | 30 | 0% |  |
| 60 | 410 | Renew 2 | 65 | instant | 75 | 1.15 | 50 | 0% |  |
| 60 | 410 | Renew 3 | 105 | instant | 125 | 1.19 | 83 | 0% |  |
| 60 | 410 | Renew 4 | 140 | instant | 222 | 1.58 | 148 | 15% |  |
| 60 | 410 | Renew 5 | 170 | instant | 390 | 2.29 | 260 | 45% |  |
| 60 | 410 | Renew 6 | 205 | instant | 578 | 2.82 | 385 | 75% |  |
| 60 | 410 | Renew 7 | 250 | instant | 780 | 3.12 | 520 | 100% | efficient |
| 60 | 410 | Renew 8 | 305 | instant | 920 | 3.02 | 613 | 100% |  |
| 60 | 410 | Renew 9 | 365 | instant | 1080 | 2.96 | 720 | 100% |  |
| 60 | 410 | Renew 10 | 410 | instant | 1240 | 3.02 | 827 | 100% | fast |
| 60 | 410 | Power Word: Shield 1 | 45 | instant | 48 | 1.07 | 32 | 0% |  |
| 60 | 410 | Power Word: Shield 2 | 80 | instant | 92 | 1.15 | 61 | 0% |  |
| 60 | 410 | Power Word: Shield 3 | 130 | instant | 162 | 1.25 | 108 | 0% |  |
| 60 | 410 | Power Word: Shield 4 | 175 | instant | 238 | 1.36 | 159 | 5% |  |
| 60 | 410 | Power Word: Shield 5 | 210 | instant | 317 | 1.51 | 211 | 35% |  |
| 60 | 410 | Power Word: Shield 6 | 250 | instant | 408 | 1.63 | 272 | 65% |  |
| 60 | 410 | Power Word: Shield 7 | 300 | instant | 524 | 1.75 | 349 | 95% |  |
| 60 | 410 | Power Word: Shield 8 | 355 | instant | 649 | 1.83 | 433 | 100% |  |
| 60 | 410 | Power Word: Shield 9 | 425 | instant | 810 | 1.90 | 540 | 100% |  |
| 60 | 410 | Power Word: Shield 10 | 500 | instant | 969 | 1.94 | 646 | 100% | efficient fast |
| 60 | 410 | Prayer of Healing 1 | 410 | 3.0 | 226 | 0.55 | 75 | 35% |  |
| 60 | 410 | Prayer of Healing 2 | 560 | 3.0 | 374 | 0.67 | 125 | 85% |  |
| 60 | 410 | Prayer of Healing 3 | 770 | 3.0 | 530 | 0.69 | 177 | 100% |  |
| 60 | 410 | Prayer of Healing 4 | 1030 | 3.0 | 700 | 0.68 | 233 | 100% |  |
| 60 | 410 | Prayer of Healing 5 | 1070 | 3.0 | 766 | 0.72 | 255 | 100% | efficient fast |
| 60 | 410 | Prayer of Mending 3 | 390 | instant | 589 | 1.51 | 393 | 100% | efficient fast |
| 60 | 0 | Lesser Heal 1 | 30 | 1.5 | 52 | 1.72 | 34 | 0% |  |
| 60 | 0 | Lesser Heal 2 | 45 | 2.0 | 97 | 2.17 | 49 | 0% |  |
| 60 | 0 | Lesser Heal 3 | 75 | 2.5 | 169 | 2.25 | 68 | 0% | efficient fast |
| 60 | 0 | Heal 1 | 155 | 2.5 | 280 | 1.81 | 112 | 0% |  |
| 60 | 0 | Heal 2 | 205 | 2.5 | 390 | 1.90 | 156 | 0% |  |
| 60 | 0 | Heal 3 | 255 | 2.5 | 543 | 2.13 | 217 | 25% |  |
| 60 | 0 | Heal 4 | 305 | 2.5 | 674 | 2.21 | 269 | 55% | efficient fast |
| 60 | 0 | Flash Heal 1 | 125 | 1.5 | 203 | 1.63 | 136 | 0% |  |
| 60 | 0 | Flash Heal 2 | 155 | 1.5 | 260 | 1.68 | 173 | 15% |  |
| 60 | 0 | Flash Heal 3 | 185 | 1.5 | 324 | 1.75 | 216 | 45% |  |
| 60 | 0 | Flash Heal 4 | 215 | 1.5 | 397 | 1.85 | 265 | 75% |  |
| 60 | 0 | Flash Heal 5 | 265 | 1.5 | 523 | 1.98 | 349 | 100% |  |
| 60 | 0 | Flash Heal 6 | 315 | 1.5 | 663 | 2.10 | 442 | 100% |  |
| 60 | 0 | Flash Heal 7 | 380 | 1.5 | 842 | 2.22 | 561 | 100% | efficient fast |
| 60 | 0 | Greater Heal 1 | 370 | 2.5 | 869 | 2.35 | 348 | 85% |  |
| 60 | 0 | Greater Heal 2 | 455 | 2.5 | 1128 | 2.48 | 451 | 100% |  |
| 60 | 0 | Greater Heal 3 | 545 | 2.5 | 1436 | 2.63 | 574 | 100% |  |
| 60 | 0 | Greater Heal 4 | 655 | 2.5 | 1797 | 2.74 | 719 | 100% |  |
| 60 | 0 | Greater Heal 5 | 710 | 2.5 | 1960 | 2.76 | 784 | 100% | efficient fast |
| 60 | 0 | Renew 1 | 30 | instant | 45 | 1.50 | 30 | 0% |  |
| 60 | 0 | Renew 2 | 65 | instant | 75 | 1.15 | 50 | 0% |  |
| 60 | 0 | Renew 3 | 105 | instant | 125 | 1.19 | 83 | 0% |  |
| 60 | 0 | Renew 4 | 140 | instant | 160 | 1.14 | 107 | 15% |  |
| 60 | 0 | Renew 5 | 170 | instant | 205 | 1.21 | 137 | 45% |  |
| 60 | 0 | Renew 6 | 205 | instant | 270 | 1.32 | 180 | 75% |  |
| 60 | 0 | Renew 7 | 250 | instant | 370 | 1.48 | 247 | 100% |  |
| 60 | 0 | Renew 8 | 305 | instant | 510 | 1.67 | 340 | 100% |  |
| 60 | 0 | Renew 9 | 365 | instant | 670 | 1.84 | 447 | 100% |  |
| 60 | 0 | Renew 10 | 410 | instant | 830 | 2.02 | 553 | 100% | efficient fast |
| 60 | 0 | Power Word: Shield 1 | 45 | instant | 48 | 1.07 | 32 | 0% |  |
| 60 | 0 | Power Word: Shield 2 | 80 | instant | 92 | 1.15 | 61 | 0% |  |
| 60 | 0 | Power Word: Shield 3 | 130 | instant | 162 | 1.25 | 108 | 0% |  |
| 60 | 0 | Power Word: Shield 4 | 175 | instant | 236 | 1.35 | 157 | 5% |  |
| 60 | 0 | Power Word: Shield 5 | 210 | instant | 302 | 1.44 | 202 | 35% |  |
| 60 | 0 | Power Word: Shield 6 | 250 | instant | 381 | 1.52 | 254 | 65% |  |
| 60 | 0 | Power Word: Shield 7 | 300 | instant | 485 | 1.62 | 323 | 95% |  |
| 60 | 0 | Power Word: Shield 8 | 355 | instant | 608 | 1.71 | 405 | 100% |  |
| 60 | 0 | Power Word: Shield 9 | 425 | instant | 769 | 1.81 | 512 | 100% |  |
| 60 | 0 | Power Word: Shield 10 | 500 | instant | 928 | 1.86 | 619 | 100% | efficient fast |
| 60 | 0 | Prayer of Healing 1 | 410 | 3.0 | 185 | 0.45 | 62 | 35% |  |
| 60 | 0 | Prayer of Healing 2 | 560 | 3.0 | 274 | 0.49 | 91 | 85% |  |
| 60 | 0 | Prayer of Healing 3 | 770 | 3.0 | 413 | 0.54 | 138 | 100% |  |
| 60 | 0 | Prayer of Healing 4 | 1030 | 3.0 | 583 | 0.57 | 194 | 100% |  |
| 60 | 0 | Prayer of Healing 5 | 1070 | 3.0 | 649 | 0.61 | 216 | 100% | efficient fast |
| 60 | 0 | Prayer of Mending 3 | 390 | instant | 413 | 1.06 | 275 | 100% | efficient fast |
| 60 | 700 | Lesser Heal 1 | 30 | 1.5 | 52 | 1.72 | 34 | 0% |  |
| 60 | 700 | Lesser Heal 2 | 45 | 2.0 | 97 | 2.17 | 49 | 0% |  |
| 60 | 700 | Lesser Heal 3 | 75 | 2.5 | 169 | 2.25 | 68 | 0% | efficient fast |
| 60 | 700 | Heal 1 | 155 | 2.5 | 280 | 1.81 | 112 | 0% |  |
| 60 | 700 | Heal 2 | 205 | 2.5 | 390 | 1.90 | 156 | 0% |  |
| 60 | 700 | Heal 3 | 255 | 2.5 | 693 | 2.72 | 277 | 25% |  |
| 60 | 700 | Heal 4 | 305 | 2.5 | 1003 | 3.29 | 401 | 55% | efficient fast |
| 60 | 700 | Flash Heal 1 | 125 | 1.5 | 203 | 1.63 | 136 | 0% |  |
| 60 | 700 | Flash Heal 2 | 155 | 1.5 | 305 | 1.97 | 203 | 15% |  |
| 60 | 700 | Flash Heal 3 | 185 | 1.5 | 460 | 2.48 | 306 | 45% |  |
| 60 | 700 | Flash Heal 4 | 215 | 1.5 | 622 | 2.89 | 415 | 75% |  |
| 60 | 700 | Flash Heal 5 | 265 | 1.5 | 824 | 3.11 | 549 | 100% | efficient |
| 60 | 700 | Flash Heal 6 | 315 | 1.5 | 963 | 3.06 | 642 | 100% |  |
| 60 | 700 | Flash Heal 7 | 380 | 1.5 | 1142 | 3.01 | 761 | 100% | fast |
| 60 | 700 | Greater Heal 1 | 370 | 2.5 | 1379 | 3.73 | 552 | 85% |  |
| 60 | 700 | Greater Heal 2 | 455 | 2.5 | 1728 | 3.80 | 691 | 100% | efficient |
| 60 | 700 | Greater Heal 3 | 545 | 2.5 | 2036 | 3.74 | 814 | 100% |  |
| 60 | 700 | Greater Heal 4 | 655 | 2.5 | 2397 | 3.66 | 959 | 100% |  |
| 60 | 700 | Greater Heal 5 | 710 | 2.5 | 2560 | 3.61 | 1024 | 100% | fast |
| 60 | 700 | Renew 1 | 30 | instant | 45 | 1.50 | 30 | 0% |  |
| 60 | 700 | Renew 2 | 65 | instant | 75 | 1.15 | 50 | 0% |  |
| 60 | 700 | Renew 3 | 105 | instant | 125 | 1.19 | 83 | 0% |  |
| 60 | 700 | Renew 4 | 140 | instant | 265 | 1.89 | 177 | 15% |  |
| 60 | 700 | Renew 5 | 170 | instant | 520 | 3.06 | 347 | 45% |  |
| 60 | 700 | Renew 6 | 205 | instant | 795 | 3.88 | 530 | 75% |  |
| 60 | 700 | Renew 7 | 250 | instant | 1070 | 4.28 | 713 | 100% | efficient |
| 60 | 700 | Renew 8 | 305 | instant | 1210 | 3.97 | 807 | 100% |  |
| 60 | 700 | Renew 9 | 365 | instant | 1370 | 3.75 | 913 | 100% |  |
| 60 | 700 | Renew 10 | 410 | instant | 1530 | 3.73 | 1020 | 100% | fast |
| 60 | 700 | Power Word: Shield 1 | 45 | instant | 48 | 1.07 | 32 | 0% |  |
| 60 | 700 | Power Word: Shield 2 | 80 | instant | 92 | 1.15 | 61 | 0% |  |
| 60 | 700 | Power Word: Shield 3 | 130 | instant | 162 | 1.25 | 108 | 0% |  |
| 60 | 700 | Power Word: Shield 4 | 175 | instant | 240 | 1.37 | 160 | 5% |  |
| 60 | 700 | Power Word: Shield 5 | 210 | instant | 327 | 1.56 | 218 | 35% |  |
| 60 | 700 | Power Word: Shield 6 | 250 | instant | 427 | 1.71 | 284 | 65% |  |
| 60 | 700 | Power Word: Shield 7 | 300 | instant | 552 | 1.84 | 368 | 95% |  |
| 60 | 700 | Power Word: Shield 8 | 355 | instant | 678 | 1.91 | 452 | 100% |  |
| 60 | 700 | Power Word: Shield 9 | 425 | instant | 839 | 1.97 | 559 | 100% |  |
| 60 | 700 | Power Word: Shield 10 | 500 | instant | 998 | 2.00 | 665 | 100% | efficient fast |
| 60 | 700 | Prayer of Healing 1 | 410 | 3.0 | 255 | 0.62 | 85 | 35% |  |
| 60 | 700 | Prayer of Healing 2 | 560 | 3.0 | 444 | 0.79 | 148 | 85% |  |
| 60 | 700 | Prayer of Healing 3 | 770 | 3.0 | 613 | 0.80 | 204 | 100% | efficient |
| 60 | 700 | Prayer of Healing 4 | 1030 | 3.0 | 783 | 0.76 | 261 | 100% |  |
| 60 | 700 | Prayer of Healing 5 | 1070 | 3.0 | 849 | 0.79 | 283 | 100% | fast |
| 60 | 700 | Prayer of Mending 3 | 390 | instant | 713 | 1.83 | 476 | 100% | efficient fast |

</details>

## Leveling as a duo

The duo session (docs/duo_leveling_design.md, phases 1 to 4, 2026-12-12): our Prot warrior's plan
(docs/leveling_warrior.md) leads and tanks, and the Holy priest follows and heals it, both at the
same level with their own gear, talents and rotations. Each kill's XP is split in half. The configs
are `tools/levelingplan/configs/undead_priest_leveling_duo.json` (the healing route) and
`undead_priest_leveling_duo_pom.json` (Prayer of Mending first), which name the warrior's config as
their `partner`:

    go run --tags=with_db ./tools/levelingplan -hours -in undead_priest_leveling_duo.json,undead_warrior_leveling_prot.json,undead_priest_leveling_holy.json -first-gear-seed 21 -sessions 400 -out duo.json -report duo.md

`-report` writes the duo's report per band and level as markdown ("Duo report", below), with the
other two plans' hours (each of us alone) as columns.

The priest plays the "Duo" rotation (`ui/healing_priest/apls/leveling_duo.apl.json`, hand-set):

- Drink between pulls under 30% mana, to 90%. The warrior waits (rest sync Wait, the default).
- Flash Heal, else Heal, else Lesser Heal on the warrior under 35% in a fight.
- Power Word: Shield on it with three mobs on it or under half health, with mana over 50%.
- Prayer of Mending on it under 80%, with mana over 40%. Renew on it under 80%.
- Heals by deficit, biggest rank first, once what the warrior is missing covers 80% of the rank's
  heal: Greater Heal 5, 3, 2, 1, Heal 4, 3, 2, 1, Lesser Heal 3, 2, 1. In a fight under 75%, between
  pulls under 70% with mana over 60%, and under 20% mana only when the warrior is under half.
- When the warrior is over half health, help kill its target: Shadow Word: Pain with mana over
  50%, Penance on cooldown over 35% (the Discipline route, from 30), Holy Fire over 50%, Smite over
  35%, and the wand otherwise.

Power Word: Fortitude, Divine Spirit (a trainer spell at 30 on Forever, not a talent) and Shadow
Protection are on both of us all the time, at our level's rank, at no mana. Inner Fire isn't
modelled: it only gives the priest armor, and the priest isn't hit until phase 5.

The warrior plays its own plan's rotations "With healer": where its rest, bandage and pull lines
read its health, they read its health plus half the priest's mana share (`healerWorth`). So with
a fresh priest it eats only once the priest runs dry. It changes little, because the warrior
alone already chain pulls and almost never rests.

### Hours as a duo

1 to 60, gear seeds 21 to 28, 400 sessions a level, the priest's gear judged by the duo's
measured weights ("Stat weights", below):

| Who | Hours | Deaths | 1-9 | 10-19 | 20-29 | 30-39 | 40-49 | 50-59 |
|---|---|---|---|---|---|---|---|---|
| The duo (each of us) | 140.8 ± 0.2 | 0 | 2.7 | 8.9 | 15.8 | 24.3 | 38.0 | 51.0 |
| The duo, Discipline priest | 140.7 ± 0.2 | 0 | 2.7 | 8.9 | 15.8 | 23.9 | 38.2 | 51.2 |
| The warrior alone | 96.1 | 21 | 2.0 | 7.7 | 11.3 | 16.1 | 25.9 | 33.0 |
| The priest alone | 194.1 ± 1.0 | 21 | 2.9 | 10.8 | 20.4 | 33.7 | 52.9 | 73.3 |

The Discipline route (`undead_priest_leveling_disc_duo.json`, 2026-12-13, same seeds) is even with
the Holy one in the duo: 0.13h ± 0.02 faster, which is nothing. The 2026-12-15 tuning moves it by
0.04h (140.65h), since the duo's priest barely shields or heals with Penance. Penance helps at 30 to 39 (0.4h),
and Holy's earlier Holy Specialization and Divine Fury win it back from 40. Both deal the same share
of the duo's damage and heal the same share, since the warrior barely needs heals either way.

Penance first stalled the duo: when the warrior killed the mob in Penance's last half second, the
channel ended with the mob, its last tick never came, and nothing woke the priest's rotation again.
The warrior then waited on the priest for the rest of the session (about half the sessions at 30).
`killTarget` now wakes the rotation of whoever channeled at the mob
(`TestLevelingDuoChannelCutShort`). The Holy duo and the priests alone didn't change.

The duo kills about 1.35 times as fast as the warrior alone, but each kill gives each of us half.
So the warrior levels at two thirds of its speed alone (45h more), and the priest 53h faster than
alone. Neither dies. The measured weights took the duo from 142.5h (the hand-set weights) to
140.8h, and the priest alone from 201.2h to 194.1h, since they buy damage, not healing. Quests aren't in the session, and they give each of us the full XP, so a duo
that quests loses less than this.

What the priest does (levels 30 to 49, phase 2's numbers): it deals a quarter to a third of the
duo's damage (36% at 30, 25% from 40), 140k to 180k damage an hour against 17k to 65k healing an
hour (about a fifth of it overheal). So most of its worth is the damage, and its mana sets how much: it Smites until
35% and then wands, and it almost never drinks (under 1% of the time). The warrior takes little
damage on mobs a level below it, so it hardly needs the heals. It's the warrior's damage plus the
priest's that sets the pace, not the warrior's health.

A quick try on levels 30 and 55 (2 gear seeds, 200 sessions): Pull While Drinking with the priest
Smiting down to 20% was 1% faster than this. Spending more mana under Wait made it slower, since
the warrior waits for the drinks.

### Duo report

From the run above (`-report`), per 10 levels. The full report has every level too.

| Levels | Duo h | Warrior alone | Priest alone | Kills/h | Mobs a pull | Priest drinking | Drinks | Threat passes/h |
|---|---|---|---|---|---|---|---|---|
| 1-9 | 2.73 | 2.04 | 2.92 | 322 | 15.8 | 1.0% | 13.7 | 315 |
| 10-19 | 8.93 | 7.68 | 10.83 | 296 | 12.3 | 2.4% | 85.2 | 221 |
| 20-29 | 15.84 | 11.33 | 20.37 | 272 | 14.1 | 0.5% | 25.6 | 142 |
| 30-39 | 24.28 | 16.11 | 33.74 | 269 | 18.2 | 0.2% | 11.8 | 128 |
| 40-49 | 38.04 | 25.94 | 52.92 | 243 | 20.0 | 0.0% | 2.5 | 104 |
| 50-59 | 51.00 | 32.96 | 73.34 | 234 | 20.3 | 0.0% | 1.3 | 83 |

Nobody dies, and the warrior never eats or waits on the priest (under 1% of the time). The priest's
mana an hour, where it went and where it came from, and its output:

| Levels | Mana spent | On heals | Casting regen | Spirit regen | Drinks | Thrill | Damage/h | Healing/h | Healing part | Overheal | Its part of the damage |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1-9 | 14.6k | 40% | 0 | 12.6k | 0.7k | 0.8k | 9k | 10k | 54% | 5% | 23% |
| 10-19 | 27.5k | 37% | 0 | 21.1k | 3.5k | 1.7k | 40k | 21k | 35% | 7% | 36% |
| 20-29 | 37.4k | 5% | 0.6k | 30.8k | 0.8k | 3.0k | 93k | 3k | 3% | 15% | 38% |
| 30-39 | 64.2k | 10% | 9.0k | 45.6k | 0.4k | 5.1k | 141k | 14k | 9% | 17% | 30% |
| 40-49 | 96.0k | 21% | 31.4k | 50.9k | 0.1k | 7.0k | 188k | 51k | 21% | 19% | 27% |
| 50-59 | 119.1k | 14% | 43.3k | 58.6k | 0.0k | 9.0k | 271k | 47k | 15% | 22% | 26% |

"Casting regen" is inside the five-second rule (MP5 and Meditation's share of Spirit, so 0 until
Meditation at 37 with no MP5 gear), "Spirit regen" outside it. Healing is effective healing with
shields. The priest spends 60% to 95% of its mana on damage (Smite, Holy Fire, Shadow Word: Pain)
and wands the rest of the time. It only drinks at 10 to 19, where Lesser Heal and Renew on a
warrior who still fights single mobs cost the most.

What it casts an hour, heals by rank (rank: casts):

| Levels | Renew | Power Word: Shield | Prayer of Mending | Lesser Heal | Heal | Greater Heal | Smite | Holy Fire | Shadow Word: Pain | Wand shots |
|---|---|---|---|---|---|---|---|---|---|---|
| 1-9 | 1: 55.6 | 1: 0.3 | - | 2: 33.5, 1: 88.0 | - | - | 318 | - | 21 | 39 |
| 10-19 | 2: 64.1, 1: 41.9 | 3: 0.1, 2: 0.5, 1: 0.1 | - | 3: 33.4, 2: 43.2, 1: 1.3 | 1: 1.1 | - | 280 | - | 43 | 523 |
| 20-29 | 4: 6.2, 3: 8.2 | 4: 0.3, 3: 0.2 | - | 3: 0.4 | 2: 0.3, 1: 0.3 | - | 332 | 34 | 24 | 525 |
| 30-39 | 6: 5.6, 5: 20.8, 4: 2.7 | 6: 1.9, 5: 0.9 | - | - | 4: 0.8, 3: 1.7, 2: 1.5, 1: 0.1 | - | 324 | 32 | 23 | 535 |
| 40-49 | 7: 41.8, 6: 19.7 | 8: 1.1, 7: 3.0, 6: 0.9 | - | - | 4: 12.2, 3: 3.6, 2: 0.1 | 1: 1.2 | 319 | 30 | 19 | 551 |
| 50-59 | 9: 13.8, 8: 26.5 | 9: 4.2, 8: 1.9 | 2: 0.1 | - | 4: 2.2, 3: 0.1 | 3: 0.1, 2: 1.0, 1: 2.9 | 370 | 30 | 18 | 551 |

Which heal ranks the Duo rotation casts:

- Renew and Power Word: Shield are always the top rank we know (the rotation names the top rank).
  Two ranks show in a band because the band crosses a new rank's level.
- Lesser Heal 1 and 2 below 10, then Lesser Heal 2 and 3 to 19. From 20 the warrior's deficits
  are small and it barely needs direct heals.
- Heal 3 and 4 in the 30s and 40s, Heal 4 most from 40, as "Heal ranks" says.
- Greater Heal 1 and 2 at 46 to 59, rarely rank 3: the deficit picks the rank that covers it, and
  the warrior is seldom down by more than a Greater Heal 1.
- Flash Heal never (the warrior is never under 35%), and Prayer of Mending almost never: it comes
  at 50 and waits for the warrior to drop under 80%.

Rest sync (gear seeds 21 to 24, 200 sessions a level, paired): Pull While Drinking is 0.13h ±
0.01 faster over 1 to 60 than Wait, and faster in every band by 0.01 to 0.05h. Eat Too is 0.02h
slower. It barely matters, since the priest hardly drinks.

### Stat weights

The priest's leveling weights (`ui/healing_priest/leveling_weights.json`) are measured in the duo
(2026-12-12): `-weights` on `undead_priest_leveling_duo.json`, gear seeds 21 to 24, 400 sessions a
probe, 2 rounds. Each probe goes on the priest, and the metric is the duo's kills in a 20 minute
session. The unit is spell power (healing and damage), not healing power, because healing power
adds almost nothing:

| Level | Healing power | Spell damage | Holy damage | MP5 | Spirit | Intellect | Crit 1% | Hit 1% | Stamina | Wand DPS |
|---|---|---|---|---|---|---|---|---|---|---|
| 5 | 0.06 | 0.89 | 0.85 | 1.47 | 0.72 | 0.28 | 0.15 | 0.32 | 0.27 | 0 |
| 10 | 0.27 | 0.53 | 0.50 | 1.35 | 0.46 | 0.24 | 0.27 | 0.49 | 0.19 | 2.1 |
| 15 | 0.24 | 0.67 | 0.64 | 0.99 | 0.25 | 0.27 | 1.05 | 2.38 | 0.45 | 11.9 |
| 20 | 0.03 | 0.98 | 0.94 | 0.91 | 0.43 | 0.26 | 1.09 | 2.49 | 0.34 | 7.6 |
| 25 | 0.00 | 1.00 | 0.94 | 1.58 | 0.42 | 0.18 | 1.50 | 4.18 | 0.32 | 7.6 |
| 30 | 0.00 | 1.00 | 0.93 | 2.76 | 0.84 | 0.93 | 1.71 | 4.65 | 0.29 | 8.7 |
| 35 | 0.03 | 0.97 | 0.91 | 0.93 | 0.35 | 0.40 | 2.80 | 4.35 | 0.29 | 10.1 |
| 40 | 0.03 | 0.97 | 0.94 | 1.30 | 0.49 | 0.28 | 2.49 | 5.11 | 0.26 | 7.2 |
| 45 | 0.01 | 1.01 | 0.93 | 1.64 | 0.90 | 0.24 | 2.92 | 4.68 | 0.31 | 7.6 |
| 50 | 0.01 | 0.94 | 0.86 | 0.63 | 0.44 | 0.12 | 3.40 | 8.48 | 0.28 | 7.7 |
| 55 | 0.01 | 1.02 | 1.03 | 1.31 | 0.70 | 0.32 | 3.36 | 9.26 | 0.25 | 6.0 |
| 59 | 0.04 | 0.99 | 0.94 | 2.00 | 0.89 | 0.25 | 3.68 | 10.05 | 0.32 | 5.9 |

Errors (one standard error, in the file): about 0.02 to 0.05 on the powers, 0.1 to 0.2 on MP5
and Spirit (0.9 at 35), 0.4 to 1 on crit and 1 to 1.5 on hit.

What it says:

- **Healing power barely matters in the duo.** Next to spell power it's 0.24 to 0.27 at 10 to 15,
  where the warrior still fights single mobs and takes real damage, and 0 to 0.04 from 20. The
  warrior rarely needs heals, and the priest's damage and mana set the pace. So damage-only power
  (Smite and Holy Fire) is worth as much as spell power, and in healing power units every weight
  would be huge and noisy (spell power 34 ± 9 at 20).
- Mana: MP5 1 to 3, Spirit 0.4 to 0.9, Intellect 0.1 to 0.9 (Spirit and MP5 pay for more Smites
  before the wand).
- Crit and hit grow with level (crit 1.5 to 3.7, hit 4 to 10 per 1%): Forever's gear hit and crit
  count for spells and the wand alike, so one weight judges both (MeleeHit and MeleeCrit in the
  file).
- Wand DPS is worth 6 to 12 spell power: the wand is half the priest's damage.
- Stamina 0.25 to 0.45, from Touch of the Grave (the Undead racial drains 4% of maximum health).
  The priest isn't hit until phase 5, so Stamina's survival worth isn't in it.

These are for leveling in the duo. Healing in dungeons and raids wants healing power, which this
session can't show. The first round's gear came from the hand-set weights, the second from the
first round's, in healing power units at 5 to 20; the file has them all in spell power units.

### Stat weights alone

The same measurement for the priest alone on the Holy route, grinding solo
(`ui/healing_priest/leveling_weights_solo.json`, 2026-12-13): `-weights` on
`undead_priest_leveling_holy.json`, gear seeds 21 to 24, 400 sessions a probe, 2 rounds. The metric
is our kills in a 20 minute session, and the unit is spell power again (healing power stays under
its bar at every level):

| Level | Healing power | Spell damage | Holy damage | MP5 | Spirit | Intellect | Crit 1% | Hit 1% | Stamina | Wand DPS |
|---|---|---|---|---|---|---|---|---|---|---|
| 5 | 0.00 | 1.00 | 0.87 | 0.56 | 0.04 | 0.37 | 0.25 | 0.82 | 0.41 | 0 |
| 10 | 0.13 | 0.98 | 0.66 | 0.89 | 0.15 | 0.61 | 0.40 | 0.90 | 0.58 | 0.1 |
| 15 | 0.05 | 0.98 | 0.58 | 0.42 | 0.08 | 0.16 | 0.48 | 1.18 | 0.28 | 1.3 |
| 20 | 0.03 | 0.98 | 0.64 | 0.54 | 0.10 | 0.34 | 0.69 | 1.28 | 0.25 | 1.1 |
| 25 | 0.01 | 0.99 | 0.62 | 0.66 | 0.14 | 0.47 | 0.85 | 1.80 | 0.15 | 0.9 |
| 30 | 0.03 | 0.98 | 0.61 | 0.85 | 0.21 | 0.45 | 1.31 | 2.78 | 0.21 | 1.2 |
| 35 | 0.03 | 0.98 | 0.62 | 0.76 | 0.21 | 0.34 | 1.66 | 3.32 | 0.19 | 1.2 |
| 40 | 0.04 | 0.97 | 0.57 | 0.89 | 0.40 | 0.23 | 2.09 | 4.46 | 0.26 | 1.9 |
| 45 | 0.03 | 0.97 | 0.60 | 0.47 | 0.32 | 0.02 | 2.42 | 5.09 | 0.25 | 2.0 |
| 50 | 0.02 | 0.99 | 0.60 | 0.67 | 0.40 | 0.00 | 3.09 | 6.37 | 0.21 | 2.0 |
| 55 | 0.01 | 0.98 | 0.56 | 0.72 | 0.42 | 0.10 | 3.56 | 6.99 | 0.26 | 2.4 |
| 59 | 0.02 | 0.98 | 0.58 | 0.89 | 0.51 | 0.14 | 4.33 | 8.84 | 0.31 | 3.4 |

Errors are about 0.01 on the powers, under 0.1 on MP5, Spirit and Intellect, 0.1 to 0.3 on crit
and hit.

Next to the duo's:

- Healing power is worth nothing alone either (0 to 0.13). We heal ourselves little.
- Holy damage is worth only 0.6 of spell power alone (0.9 in the duo), because Shadow Word: Pain
  and Mind Blast are a bigger part of our damage.
- The mana stats are worth less alone: MP5 0.4 to 0.9 (1 to 3 in the duo) and Spirit 0.04 to 0.5
  (0.4 to 0.9). Probably because alone we rest between pulls anyway.
- The wand is worth a lot less alone (1 to 3.4 against 6 to 12), since alone we wand only to
  finish mobs and save mana, while in the duo it's half the priest's damage.
- Crit and hit grow the same way but a bit lower (crit 0.3 to 4.3, hit 0.8 to 8.8 per 1%).
- Stamina is worth about the same (0.15 to 0.6 alone, 0.25 to 0.45 in the duo).

The solo plans still pick their gear by the duo's weights, so the hours above stay comparable.

### Talent order: Meditation before or after Prayer of Mending

The healing route takes Twin Disciplines, Mental Strength and Meditation at 27 to 39 and Spiritual
Guidance, Spiritual Healing, Spirit of Redemption and Prayer of Mending at 41 to 50. The other
order takes Spiritual Guidance to Prayer of Mending at 27 to 36 (Prayer of Mending castable at 40)
and Twin Disciplines to Meditation at 37 to 49. They differ only at 27 to 50.

Levels 27 to 50 as a duo, gear seeds 21 to 28, 400 sessions a level, paired:

| Order | 27-29 | 30-39 | 40-49 | 50 | 27-50 |
|---|---|---|---|---|---|
| Meditation first (default) | 5.78 | 24.46 | 38.44 | 4.45 | 73.13 |
| Prayer of Mending first | 5.77 | 24.43 | 38.73 | 4.45 | 73.38 |

Meditation first is faster by 0.25h ± 0.02 (15 minutes), on all 8 gear seeds. Spiritual Guidance
first wins 0.09h at 27 to 37 (more spell power for Smite), and loses 0.34h at 38 to 48, where it
lacks Meditation's regen while casting. Prayer of Mending adds little in a duo: its jump goes to
the priest, who isn't hit, so each cast heals once. The difference is real but small, 0.3% of
those levels and well under what the hand-set rotations and the missing threat could move. So
keep Meditation first. Dungeons, where Prayer of Mending bounces between five players, say the
same by a wider margin ("Talent order in dungeons", below).

## Dungeon healing

The dungeon sim (docs/dungeon_healing_design.md, phases 2 to 5, 2026-12-14) replays the damage
real Forever parties took in our combat logs, pull by pull, onto a party our Priest heals. The
Priest has the route's talents and ranks and gear picked for dungeons, and the `holy_dungeon` or
`disc_dungeon` rotation, whose thresholds and ranks were searched for every 5 levels (phase 5). The
score is the time the group loses an hour: waiting for our mana between pulls at a chain-pull pace
(the group starts a pull once we have 80%), 60 seconds a death, and 3 minutes plus the pull a wipe.
It uses the pulls logged within 5 levels of ours, any tank, and we heal only. Forever's Priest
tuning of 2026-12-15 is in.

Seconds lost an hour:

| Level | Holy route | Discipline route | Holy - Discipline | Easier pulls (damage ×0.7): Holy - Discipline | Before the retune (×1) |
|---|---|---|---|---|---|
| 20 | 497 s/h | 236 s/h | +260 (+104 to +500) | +50 (+6 to +135) | +223 |
| 30 | 554 | 253 | +301 (+139 to +531) | +112 (+33 to +220) | +613 |
| 40 | 407 | 288 | +118 (+6 to +199) | +16 (+2 to +36) | +67 |
| 50 | 652 | 558 | +94 (+56 to +136) | +27 (+4 to +52) | +61 |
| 60 | 482 | 382 | +100 (+53 to +164) | +19 (+4 to +39) | +47 |
| 50, Warrior tanks only | 503 | 438 | +65 (+35 to +109) | +24 (+2 to +58) | +68 |
| 60, Warrior tanks only | 194 | 146 | +48 (+13 to +89) | -4 (-6 to -2) | +45 |

The brackets are how far the difference could move with other logged runs (5th to 95th
percentile). 20 to 40 rest on 6 to 8 logged runs each, so those are the least sure.

- **Discipline is ahead at every level**, by 1.5 to 5 minutes an hour, and by 4 to 5 below 40.
- **The retuned rotations lose 3 to 8 minutes an hour less** than the first ones on both routes.
  Most of it is binding no cheap Heal ranks (they keep a tenth of our +healing at 50) and a Renew
  below its top rank. The Priest now ends pulls with 70 to 90% of its mana.

What each heals with (damage ×1):

| Level | Holy | Discipline |
|---|---|---|
| 20 | Lesser Heal 90%, Renew 4% | Lesser Heal 62%, Renew 37% |
| 30 | Lesser Heal 53%, Renew 31%, Heal 13% | Penance 33%, Power Word: Shield 32%, Renew 28% |
| 40 | Renew 59%, Greater Heal 34% | Penance 49%, Shield 32%, Renew 8%, Greater Heal 8% |
| 50 | Renew 35%, Prayer of Mending 29%, Greater Heal 24%, Heal 7% | Penance 32%, Shield 32%, Renew 22%, Greater Heal 11% |
| 60 | Renew 44%, Prayer of Mending 31%, Greater Heal 17% | Renew 32%, Shield 30%, Penance 30%, Greater Heal 5% |

Logged Priests at 50+ heal with Prayer of Mending, Renew and Greater Heal most, as ours now do (the
design doc's phase 4). They start pulls at about 72% mana and drink every fifth pull or so, where
ours waits for 80%. So ours saves more mana than they do.

### Heal ranks for dungeons

Which ranks the tuned rotations bind ("Holy / Discipline" where they differ). The levels after
each row, up to the next, take the same number of ranks below the top. Several ranks in a cell are
bound together, and the rotation casts the biggest that the missing health covers 2.5 to 3 times.
Flash Heal is only the emergency heal.

| Level | Lesser Heal | Heal | Flash Heal | Greater Heal | Renew | Shield | Prayer of Healing | Prayer of Mending (Holy) | Penance (Disc) |
|---|---|---|---|---|---|---|---|---|---|
| 15 | 3 | - | - | - | 1 | 2 | - | - | - |
| 20 | 3 | 1 / - | 1 | - | 3 / 1 | 3 / 2 | - | - | - |
| 25 | 3 | 2, 1 / - | 1 | - | 3 / 1 | 4 | - | - | - |
| 30 | 3 | 3, 2 / - | 1 / 2 | - | 1 / 2 | 5 / 4 | 1 | - | 1 |
| 35 | 3 / - | 4, 3 / 4 to 1 | 2 / 3 | - | 3 / 2 | 5 | 1 | - | 1 |
| 40 | - | 4, 3 / - | 4 | 1 | 4 / 3 | 6 | 2 | 1 | 2 |
| 45 | - | 4, 3 / - | 5 | 1 | 5 / 4 | 7 | 2 | 1 | 2 |
| 50 | - | 3 / - | 6 | 2, 1 | 5 | 8 | 3 | 1 | 3 |
| 55 | - | 4 / - | 6 | 3, 2, 1 | 6 | 9 | 3 / 2 | 1 | 3 |
| 60 | - | 4 / - | 6 / 7 | 4 / 5 | 7 / 10 | 10 | 5 | 2 | 4 |

- **Never bind Heal 1 and 2 past the 30s.** Holy keeps the top one or two Heal ranks, Discipline
  none past 20.
- **Renew one to three ranks below the top**, which is cheaper for what it heals. Neighbouring
  ranks differ by a few seconds an hour, so it's "not the top", more than which.
- **Prayer of Mending rank 1 until 60.** It heals 5 times wherever it bounces.
- **Greater Heal, Shield, Prayer of Healing and Penance**: the top rank, or near it.
- **Lesser Heal 3** until about 35, then it goes.

### Talent order in dungeons

Meditation first stays, and by more than in the duo. Spiritual Guidance, Spiritual Healing and
Prayer of Mending first save 1.5 to 2.5 minutes an hour at 30 to 37, but without Meditation the
Priest loses 5 to 6 minutes an hour at 40 to 48 (×1, paired). For Discipline, moving Improved
Renew before Divine Aegis and Power Infusion loses 0.5 to 1 minute an hour at 32 to 35, so its
order stays too.

### Stat weights for dungeon healing

`ui/healing_priest/dungeon_weights.json` (healing power 1, damage ×0.7, both routes together,
with the retuned rotations):

| Level | MP5 | Spirit | Intellect | Crit 1% | Hit, damage only, Stamina | Before the retune: MP5 / Spirit / Int / crit |
|---|---|---|---|---|---|---|
| 20 | 2.6 | 0.9 | 1.1 | 3.0 | 0 | 2.1 / 0.6 / 1.7 / 1.0 |
| 30 | 3.5 | 0.6 | 1.3 | 5.7 | 0 | 2.7 / 0.6 / 1.4 / 2.0 |
| 40 | 3.7 | 0.8 | 1.3 | 6.7 | 0 | 4.5 / 1.6 / 2.2 / 3.9 |
| 50 | 3.7 | 1.7 | 1.1 | 5.6 | 0 | 7.5 / 3.0 / 2.5 / 10.2 |
| 60 | 5.0 | 2.4 | 1.3 | 9.0 | 0 | 14.4 / 5.5 / 4.1 / 20.0 |

The retuned Priest rarely runs dry, so a point of a mana stat saves far less than before, and the
mana weights at 50 to 60 fell by half to two thirds. Healing power's own worth barely moved. Crit
rose below 40. Damage ×1 gives about the same set. Each route's own are in
`dungeon_weights_holy.json` and `dungeon_weights_disc.json`. The Discipline one is noisy at 35, 40
and 60 (healing power saves almost nothing there), so the Discipline gear plan picks with the one
set.

## What these sims can't tell us about dungeon healing

The leveling and duo sims grind mobs a level below us in the open world. So they can't say the
following (the dungeon sim, above, now answers the first three in part):

- Which heals better in a dungeon, Holy or Discipline. In the duo the warrior barely gets hurt, so
  heals are 3% to 21% of what the priest does, and neither tree's healing talents get tested.
- What healing power is worth. It's worth nothing in both sessions, but a dungeon is where it
  should matter most.
- How much Prayer of Mending, Divine Aegis, Inspiration, Renewed Hope and Penance's heal give,
  since these need several people taking real damage at once.
- Whether our mana lasts through a long dungeon run with bosses, where we can't drink between
  every pull.
- Anything about threat on the priest, the priest dying, Inner Focus and Power Infusion on a big
  pull, or Fear Ward and dispels.

## What's next

The full pass, like the shaman's and warrior's:

1. A `priest_holy_leveling` rotopt template (`tools/rotopt`, like `shaman_enh.go` and
   `warrior_tank.go`), the rotation search per level range and the audit loop
   (`orchestration/auditor_leveling.md`).
2. The talent search on both routes, with the healing talents required by their levels
   (`requiredTalents`), so the search can only move the points the healing doesn't need.
3. Measured stat weights are done for the duo ("Stat weights"), alone ("Stat weights alone") and for
   dungeon healing ("Dungeon healing"). Raid healing weights need a heal fight that healing power
   can speed up (healbench's raids are saturated; dungeon design phase 6).
4. A Holy priest quest route from `tools/leveling_route/route.py --race undead --class priest`.
   It reads the RestedXP guides from BayovCore's old RXPGuides folder, which has moved, so we take
   the Undead warrior's route for now.
5. The duo's later phases (docs/duo_leveling_design.md): threat and the priest's deaths, and a
   searched Duo rotation.
6. Spirit Tap (a kill effect, like Thrill of Adventure's) if a Shadow dip is ever on the table, and
   Smite, Holy Fire and Shadow Word: Pain checked against our logs (`tools/logcheck`).
