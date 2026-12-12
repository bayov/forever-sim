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
times we play alone. The session can't sim the duo yet (A duo sim, below).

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
| Penance (talent) | 30, 40, 50, 60 | On cooldown while mana is over 30% (the solo route only). 30 yards. |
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

The plans are presets of the healing priest sim, "Leveling: Holy healer" (the default,
`DefaultLevelingPlan`) and "Leveling: Solo 21/23/7". Their JSONs are
`ui/healing_priest/apls/leveling_plan_holy.json` and `leveling_plan_solo.json`, and
`tools/levelingplan/configs/undead_priest_leveling_holy.json` and `_solo.json` make the same requests
for the command line. Both play the same rotations. Measured 2026-12-12.

What every number assumes: solo grinding, mobs 1 level below us in a camp, single pulls (the
rotation never looks for a second mob), 1 point of Thrill of Adventure, Talented (the first talent
at 5), the leveling gear plan judged by hand-set weights (`ui/healing_priest/leveling_weights.json`),
the Undead warrior's quest route for quest rewards, food and water, no potions or outside buffs.
The hours compare builds. They aren't a forecast.

The leveling weights are hand-set healer guesses, not measured, until a duo or heal sim exists
(2026-12-12), since we mostly heal our warrior. Next to healing power 1.0: spell power 1.0, Holy and
damage-only power 0.3, MP5 2.0, Spirit 0.8, Intellect 0.7, crit 5 and hit 0.5 per 1%, Stamina 0.5,
wand DPS 1.0. BayovCore's Upgrades uses the same numbers ("Priest leveling"). They judge the solo
gear plan too, so its hours here came from the older, damage-first weights.

### The healing route (default)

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
open choice here: only a duo or dungeon sim can tell which heals more.

### The solo route

wowforever.info's leveling build, 21/23/7, Discipline first: Power in Light 5 (5-9), Wand
Specialization 2, Twin Disciplines 5, Holy Precision 1, Meditation 3 (18-20), Inner Focus, Improved
Power Word: Shield 3, Holy Specialization 5 (25-29), Penance at 30 (its spell comes at 30), Divine Fury
5, Twilight Focus 3, Holy Nova, Blessed Recovery 3, Searing Light 2, Holy Reach 1, Spiritual Guidance
3 (46-48), Spirit Tap 5 and Improved Shadow Word: Pain 2 (49-55).

### Hours

1 to 60, gear seeds 21 to 28, 400 sessions a level:

| Plan | Hours | Deaths | 1-9 | 10-19 | 20-29 | 30-39 | 40-49 | 50-59 |
|---|---|---|---|---|---|---|---|---|
| Leveling: Holy healer | 201.2 ± 1.0 | 17.6 | 2.9 | 10.8 | 20.8 | 35.1 | 55.4 | 76.2 |
| Leveling: Solo 21/23/7 | 187.4 ± 0.7 | 22.1 | 2.8 | 10.5 | 19.2 | 32.3 | 52.6 | 69.9 |

The solo route is 13.8h (7%) faster alone, most of it from 30 on (Penance, Power in Light, Searing
Light). We still default to the healing route, because we heal far more than we kill alone. The
warrior's plan takes 96.4h on the same terms, so a Holy priest grinding alone takes about twice as long.

The rotation's thresholds came from a few hand tries on 2 gear seeds (2026-12-12): Smite and Mind
Blast down to 30% mana beat 50% by about 8h, and resting under 55% mana beat 45%. Power Word: Shield
on every pull cost about 5h for a few deaths less. So it shields only above 60% mana. A Holy Fire
again mid-fight made no difference. Renew under 70% health halved the deaths at no cost in hours.

## A duo sim

The session has one player, the raid's first (`newLevelingSession`, `levelingPlayerLevel`). To sim
the duo we play (the warrior's Prot plan tanking, the priest healing it), the full pass would need:

- Two players in one session: both walk the search together, the warrior pulls, and the mobs come to
  it. The priest stands back out of melee.
- Threat on two players: the mobs hold on the warrior by threat, and heals and shields on it give the
  priest threat (half the healing, split over the mobs), so a mob can come for the priest.
- The priest's rotation aims heals at the warrior (Tanks or Most Hurt, as the healing sim's APLs do),
  and the warrior's options turn off its own heals and food when the priest has mana.
- Rest for both: drink until the priest has mana, eat or be healed until the warrior has health, and
  start the next pull when both are ready.
- XP split: in Classic a two-player party splits a mob's XP by level (half each at the same level),
  with no group bonus under three players. Each one's hours come from its own share.
- Deaths of either one, and the corpse run of the one who died.
- A score: each player's XP an hour, and the priest's mana left and overheal as the healing quality.

That's a few days of work in `sim/core/leveling*.go`. The dungeon side is in the feasibility notes
of the healing sim (docs/healing_sim.md): healbench is a level 60 raid model, with no 5-player packs.

## What's next

The full pass, like the shaman's and warrior's:

1. A `priest_holy_leveling` rotopt template (`tools/rotopt`, like `shaman_enh.go` and
   `warrior_tank.go`), the rotation search per level range and the audit loop
   (`orchestration/auditor_leveling.md`).
2. The talent search on both routes, with the healing talents required by their levels
   (`requiredTalents`), so the search can only move the points the healing doesn't need.
3. Measured stat weights (`tools/levelingplan -weights`) with Holy spell power and healing power
   probes. `weights.go` adds only Fire and Nature power probes today. Then `update-leveling-weights`.
4. A Holy priest quest route from `tools/leveling_route/route.py --race undead --class priest`.
   It reads the RestedXP guides from BayovCore's old RXPGuides folder, which has moved, so we take
   the Undead warrior's route for now.
5. The duo sim above, and then the talent route judged on it.
6. Spirit Tap (a kill effect, like Thrill of Adventure's) if a Shadow dip is ever on the table, and
   Smite, Holy Fire and Shadow Word: Pain checked against our logs (`tools/logcheck`).
