# Duo leveling sim (design)

A design for leveling our Protection warrior and Holy priest together in one leveling session. The
warrior tanks and kills. The priest follows it (two accounts, the priest on /follow) and heals it.
Phases 1 to 4 are built (2026-12-12), the rest isn't. Later agents build it in the phases at the
end, and each phase lands on its own.

Read first: docs/leveling_sim.md (the session), docs/leveling_warrior.md (the warrior's Prot plan,
96.1h alone), docs/leveling_priest.md (the priest's MVP, 194.1h alone, the duo's hours, report, heal ranks and
weights),
docs/healing_sim.md and docs/healing_priest.md (the healer AI we already have).

## What it must answer

1. **The priest's talent order.** The default route takes Meditation at 37 to 39 and Prayer of
   Mending at 50. The other route takes Spiritual Guidance, Spiritual Healing and Prayer of Mending
   first (Prayer of Mending usable at 40) and Meditation at 47. Which one levels the duo faster?
2. **The priest's real leveling stat weights** by level range, measured as duo speed. They were
   hand-set guesses (healing power 1.0, MP5 2.0, Spirit 0.8, Intellect 0.7, crit 5 and hit 0.5
   per 1%) until phase 4.
3. **What the duo costs per level:** time and mana, hours from 1 to 60 as a duo, deaths of each,
   and how long the priest drinks.

Later, maybe: dungeon packs (4 mobs one or two levels above us, like the warrior's pack checks in
docs/leveling_warrior.md, "Tanking dungeons").

## What the engine has today

The leveling session is a full event sim on the core `Simulation`, built with the environment
(`sim/core/environment.go:148`) and reset each iteration (`environment.go:359`). It holds exactly
one player.

- **One player.** `levelingSession` (`sim/core/leveling.go:50`) has one `character`, one `player`
  and one `level`. `newLevelingSession` (`leveling.go:368`) takes the first player in
  `Raid.AllPlayerUnits` and stops. `levelingPlayerLevel` (`:269`) and `prepareLevelingEncounter`
  (`:292`) size the mob pool from that player's level.
- **Mobs always hit that player.** Every pooled mob gets `CurrentTarget = session.player`
  (`leveling.go:396`) and is made with `TankIndex = -1` (`:319`). There is no threat table that
  steers a mob. `retarget` (`:528`), `aggro` (`leveling_world.go:486`) and the from-behind swings
  (`leveling_facing.go`) all key on `leveling.player`. Positions are one point on a 2D plane
  (`leveling_world.go`).
- **One rest state.** `ready`, `startRest`, `refill` and `restTick` (`leveling_rest.go:35-140`)
  sit, feed and water `s.player` only. Sitting blocks casts only for `leveling.player`
  (`sim/core/spell.go:594`). The APL actions are `LevelingRest(eat, drink, healthUntil, manaUntil)`
  and `LevelingBandage` (`leveling_rest.go:204-240`, `proto/apl.proto:76-80`). Food and water come
  from `bestRestorer` (`leveling_tables.go:77`), with Forever's 25% (`:67`).
- **Mana.** The core mana bar: Forever's Spirit regen (`sim/core/mana.go:205-262`), the five-second
  rule and Meditation's casting regen (`sim/priest/talents.go:43`, 17/33/50%). Drinks add mana on
  top.
- **Deaths.** `trackChanceOfDeath` (`sim/core/health.go:213`) takes health from a tanking player.
  `died()` calls `onPlayerDeath` (`leveling.go:716`), which despawns the mobs and costs a corpse
  run, then `revive` (`:754`). A session turns off `TrackHealth` on purpose (`health.go:222`), the
  healing sim's mode that tracks every player's health and kills them (`player_death.go:10`).
- **XP.** `mobKillXP` (`leveling_tables.go:123`) is Classic's, booked in `onMobDeath`
  (`leveling.go:550`). There is no party split and no group bonus anywhere.
- **Metrics.** `LevelingMetrics` (`proto/api.proto:585`): kills, XP, XP an hour, deaths, seconds in
  combat, resting, searching and dead, mobs a pull, mobs on us, food, drinks, bandages. One set for
  the one player.
- **The healer AI exists, but only in the raid sim.** Heal targets `MostHurt`, `LowestHealth` and
  `Tank` are unit references (`proto/common.proto:1420-1440`, `sim/core/heal_targets.go:26-129`),
  with reaction time and stop-casting on overheal (`heal_sight.go`, `heal_comm.go`). The Holy tank
  healer rotation is `ui/healing_priest/apls/holy_tank_healer.apl.json`. healbench and healscore
  (`tools/healscore/healscore.go:166-281`) run it against a real tank player on a level 60 boss with
  `TrackHealth` on. APL values already read another player's mana or health through `source_unit`
  (`proto/apl.proto:451-467`), so the warrior's rotation can read the priest's mana as it is.
- **Heal threat is booked but steers nothing.** A heal books half its effective healing as threat,
  split over the mobs in combat (`sim/core/spell_result.go:147-175`, `BookSplitThreat`). It only
  feeds metrics and `watchThreat` (`threat_check.go:73`), a check against a fixed tank threat rate.
  Power Word: Shield books no threat (`sim/core/shield.go:33`, a TODO). There is no Fade spell. The
  only target switching in the sim is the raid's tank list (`player_death.go:82`).
- **Prayer of Mending** (`sim/priest/healing.go:163-616`): 5 charges, 30 sec, 10 sec cooldown. A
  charge jumps to a random living player without one (`healing.go:594-613`), with no range check. In
  a party of two that is always the other player.
- **The plan tool is single-player.** `tools/levelingplan` reads `Players[0]` in `request.go:212`,
  `weights.go:139` and `:156`, `search.go:106`, `training.go`, `tree_rules.go:125` and `main.go:234`.
  Hours come from XP an hour per level (`plan.go:37`, `hours.go:181`).
- **Weights divide by attack power.** `weightsRow.fill` (`tools/levelingplan/weights.go:232`) fails
  when attack power adds nothing, which is always true for a priest. The metric is mobs killed in a
  20-minute session on paired seeds (`pairedGain`).
- **Talent routes** are pick orders (`LevelingTalentBuild`, `proto/ui.proto:494`). A pick's level
  falls out of its place in the order (`tools/levelingplan/plan.go:82`). The priest's routes are
  `ui/healing_priest/apls/leveling_plan_holy.json` and `leveling_plan_solo.json`.

So what we have is a solo session and a raid healer. The duo joins them.

## The model

### The party

Two players in one party of the raid: the warrior first (the lead, `Raid.tanks[0]`), the priest
second (the follower). Both are the same level. Each brings its own plan's gear, talents and
rotation for that level. The lead keeps everything the solo session does today: it searches, pulls,
chain-pulls and fights, and the world code keeps reading `s.player`. The follower rides along.

In the first phases the follower isn't in the 2D world. It stands with the warrior, every heal
reaches, and no mob ever targets it. That's close to how we play: the priest follows, stands back
and only heals. Phase 5 puts the priest in the world with its own position and threat.

### Who the mobs hit, and threat

Early phases: mobs hit the warrior only, as today. We still book the priest's heal threat per mob,
and count the moments when the priest's threat on a mob passes the warrior's (110% in melee, 130%
at range, Classic's rule). That count tells us how often the priest would pull a mob off the
warrior, without simulating it.

Phase 5 adds a real threat table:

- Each mob keeps threat per player from what is booked today (damage, the warrior's stance
  multipliers, heal threat split over the mobs in combat).
- A mob switches to the priest when the priest's threat passes the warrior's by 30% (the priest
  stands at range). Taunt and Mocking Blow bring it back.
- Power Word: Shield gets Classic's threat. We don't know the rule yet (see Open questions), so it's
  a constant we check against BayovCore's threat readings.
- Fade (level 8): a temporary threat drop with its own cooldown. The priest casts it when a mob is
  coming for it.
- A mob on the priest runs to it and hits it, so the priest can take damage and die.

### The priest's heal AI

A new "Duo" rotation per level band, built from the Holy tank healer rotation, aimed at the warrior
(`Tank` or `MostHurt`):

- **Renew** on the warrior once it's in a fight and under about 90%, kept up while it keeps taking
  damage.
- **Power Word: Shield** on the warrior at the pull when a pack comes in, and only while mana is
  high (the solo MVP found a shield on every pull costs more than it saves).
- **Direct heals by deficit.** Lesser Heal, Heal, Flash Heal and Greater Heal, named by rank so the
  priest downranks. The rank that covers the warrior's missing health is cheaper than the top rank,
  and downranking is how Classic healers keep their mana. Flash Heal only when the warrior is low and
  more than one mob is on it.
- **Prayer of Mending** on the warrior on cooldown while it takes damage. In a duo its jump goes to
  the priest and waits there until the priest is hit (see Open questions).
- **Mana thresholds.** Above a high mark, heal freely and wand or Smite the warrior's target. Below a
  low mark, only heal to keep the warrior alive. Wanding costs no mana and doesn't stop Spirit regen,
  so it's the priest's free damage.
- **Reaction time.** The heal sight's reaction delay (`heal_sight.go`) is a knob. We play two
  characters at once, so it's longer than a raid healer's.

The thresholds start hand-set, like the solo MVP's, and Phase 6 searches them.

### The warrior with a healer

A "With healer" rotation per band, copied from the Prot plan's rotations:

- **Less eating.** Between fights the priest heals the warrior to full while its mana is above a
  mark. The warrior eats only when the priest is low.
- **Bigger pulls.** The chain-pull rules read the priest's mana (`currentManaPercent` with
  `source_unit` set to the priest) next to the warrior's own health. With a fresh priest it takes
  more mobs, with a dry one single mobs.
- **No Victory Rush or Gore Drinker pressure.** They stay in the rotation but the rules for them
  don't have to keep the warrior alive any more.

### Rest and drinking together

Classic's rules: you can only start drinking out of combat, and any action stands you up and ends
the drink. A heal on someone in combat puts the healer in combat. So the follower has its own
combat flag: set when it heals the warrior or attacks during a fight, cleared when the warrior's
fight ends.

Each player gets its own rest state (sitting, eating, drinking, food and drink left). Three ways to
sync them, as an option, so the sim can compare them and report which is faster per level:

1. **Wait.** After a fight both rest. The warrior doesn't pull until the priest has its mana mark.
2. **Pull while it drinks.** The priest drinks out of combat. The warrior pulls the next mob when
   its own health is fine. The priest keeps drinking until the warrior drops under a mark, then
   stands up and heals. This is how duos usually play.
3. **Warrior eats too.** Both sit at once, the warrior eats while the priest drinks, so neither
   waits on the other.

### XP

Classic's party split: each living member gets a mob's XP times its level over the party's level
sum, with no bonus under three players. At the same level that's half each. Whether a mob is gray
goes by the highest level in the party. A dead member gets nothing. Thrill of Adventure works for
each of us on our own (both have 1 point). Each player's hours come from its own share. At the same
level both ding together, so the duo has one hours table.

This is the big catch for the warrior. The duo kills a mob for half the XP, so it levels the warrior
faster than it does alone only when it kills more than twice as fast as the warrior alone. The
priest gains in any case, since it takes 201h alone.

### Deaths

- **The warrior dies.** Until Phase 5 the mobs can't turn to the priest. A session option picks what
  happens: "wipe" (both make the corpse run, the safe guess) or "resurrect" (the mobs are done, the
  priest drinks and casts Resurrection, the warrior comes back at that rank's health and mana).
- **The priest dies** only from Phase 5, once mobs can reach it. Then the warrior fights on alone,
  and the priest's corpse run is the priest's time lost. The duo only pulls again when both are up.

### Metrics

Per player: XP, XP an hour, deaths, seconds dead. For the duo: kills, mobs a pull, mobs on the
warrior. For the priest: mana spent, mana from Spirit (in and out of the five-second rule), from
Meditation, from drinks and from Thrill, overheal share, seconds drinking, drinks, seconds the
warrior waited on the priest, and the threat count above. For the warrior: seconds eating, food.

## Validation

What we can check, and against what:

- **Sanity tests first.** A priest that never casts must give the warrior's solo numbers when the
  warrior plays its solo rotation. The two players' XP must add up to the mobs' XP. The priest's
  mana must balance: spent equals regen plus drinks plus Thrill less the change in the bar.
- **Known numbers.** Classic's party split (half each, no bonus under three), Forever's drinks and
  food (`leveling_tables.go`), Meditation's 17/33/50% and Prayer of Mending's charges and cooldown
  (client data, docs/healing_priest.md).
- **The warrior's damage taken.** The warrior's solo logs (Rageless in Tirisfal Glades and
  Silverpine Forest, 2026-11-28 to 2026-12-10 in `~/wow-combat-logs/forever/`) show how much the
  mobs hit it per level. The duo's heal needs follow from that, so `tools/logcheck` can compare the
  sim's damage taken per mob against them before any priest exists.
- **Other priests' heals.** Oom's dungeon logs (Scholomance, Blackrock Spire, Stratholme, mostly
  level 60) have party priests' heals and Prayer of Mending jumps in a five-player group. That
  checks heal sizes and how PoM bounces, not leveling.
- **The duo itself, once we play it.** The priest isn't made yet. After the first duo evening, both
  clients' logs give: kill to next pull (`logcheck -pacing`), the priest's drink time (its Drink
  auras), its mana over time (advanced logging puts the caster's power on each cast), heals per
  fight, overheal, and deaths. BayovCore's threat readings (`<log>.threat*.jsonl.xz`) show how close
  the priest gets to pulling a mob, and that's where we pin Power Word: Shield's threat. BayovCore's
  XP records (the Ledger's XP group) show the split per kill on each character.

The talent and weight answers (questions 1 and 2) compare builds in the sim, so they only need the
model to be fair to both routes. The hours (question 3) need the duo logs to be trusted.

## Phases

Each lands alone, with tests, and leaves the solo session as it was. The first two answer
question 1.

| # | Phase | Size | Unlocks |
|---|---|---|---|
| 1 | Follower healer in the session | large | nothing alone, the base for all |
| 2 | Duo plans, rotations and hours | medium | Q1, a first Q3 |
| 3 | Duo report per level (built) | small | Q3 |
| 4 | Healer stat weights (built) | medium | Q2 |
| 5 | Threat, the priest in the world, its deaths | large | firmer Q1 to Q3 |
| 6 | Search the duo's rotations | large | tuned Q1 to Q3 |
| 7 | Dungeon packs (later, maybe) | large | dungeon healing |

### 1. Follower healer in the session (large, built 2026-12-12)

Built in `sim/core/leveling_duo.go`, with the rest split per player in `leveling_rest.go`
(`levelingSeat`). Tests: `sim/leveling_duo_test.go` (go test -tags with_db), on
`sim/testdata/leveling_duo_30.json`: the Prot plan's and the Holy plan's level 30 requests put
together, with the priest on `holy_tank_healer.apl.json`.

- **The party.** `levelingParty` takes the lead (`Raid.tanks[0]`, else the first player) and one
  follower. Three players, or two of different levels, is an error. The follower isn't in the 2D
  world, no mob turns to it, and its health is never tracked (it can't die from mobs).
- **Healing.** A duo turns on `Encounter.track_health`, so the priest heals as in a healing fight,
  with its `reaction_time_ms` and heals in flight. The session still owns the warrior's death. The
  follower's attacks go at the lead's target.
- **Rest per player.** Each has its own food, water, drinks and sitting. While the follower sits it
  casts nothing (`blocksCast`). `LevelingRest` and `LevelingBandage` act for the player whose
  rotation calls them. A follower rotation with no rest line gets the default ones (drink below 40%
  to full). Bandages are the lead's only for now (the follower takes no damage).
- **The follower's combat flag.** Set when it heals in the lead's fight or attacks a mob, cleared
  when the lead leaves combat or dies. It can only sit down out of combat, never while the lead
  fights under `follower_stand_up_health`, and with Wait or Eat Too never during the lead's pull or
  fight.
- **`rest_sync`** (`LevelingOptions`): **Wait** (default), the lead doesn't pull while the follower
  sits, and once ready it waits for the follower's rotation to look once and find nothing to do (at
  most 10 sec when it keeps casting). **Pull While Drinking**, the lead goes at once, and a sitting
  follower stands up when the lead, in a fight, drops under `follower_stand_up_health` (default
  50%). **Eat Too**, as Wait, and the lead eats to full while the follower drinks.
- **XP.** Each kill's XP is split by level among the living (half each), with no bonus under three.
  `xp` is the lead's, `follower.xp` the follower's. Both get their own Thrill of Adventure.
- **`lead_death`.** **Wipe** (default): the follower dies too, both make the corpse run and come back
  together. **Resurrect**: the mobs leave, after 5 sec the priest drinks if it lacks the mana, then
  casts Resurrection (10 sec, 75% of base mana, the rank of its level: 70 health at 10 up to 750 at
  58), and the warrior comes back with that rank's health and mana. A follower that isn't a priest,
  or is under level 10, wipes.
- **Metrics.** The lead's `LevelingMetrics` keep the duo's kills, pulls and mobs on us, and add
  `seconds_eating`, `seconds_drinking` and `seconds_waited` (ready, waiting on the follower). The
  follower's own are in `follower`: XP, deaths, seconds dead, resting, drinks, eating and drinking,
  mana spent and its sources (`mana_regen_casting` inside the five-second rule, which is MP5 and
  Meditation's share; `mana_regen_not_casting`; drinks; Thrill; `mana_other`, like Litany's
  refunds), healing, overhealing, and `threat_passes`: mobs a session on which its threat passed
  130% of the lead's (counted once a mob, steering nothing).

Defaults for the user's open questions (none is answered yet, so each is an option or a guess):

- **When the duo starts:** both the same level, from 1. The session refuses two levels.
- **Waiting for drinks:** Wait. The sim can compare all three syncs.
- **How close the priest stands:** not modelled until phase 5. Every heal reaches, and Prayer of
  Mending never jumps back to the warrior (the priest is never hit).
- **When the warrior dies:** Wipe.
- **Heal reaction:** the user drives the priest by switching windows, plus AHK keys on the
  warrior's window that make the priest cast tank heals (Fast heal, Big heal, Renew, Shield, Prayer
  of Mending, dispels on the warrior). So tank heals should get a raid healer's reaction time
  (`reaction_time_ms`, the plan's 200 ms), and anything else a slower one. Phase 1 has the one
  reaction time per player. Phase 2's rotations can keep other actions (wand, Smite, buffs) slower.

What phase 1 shows at level 30 (300 sessions, the Prot plan's solo rotation, the stock tank healer
rotation, camps on): the duo kills 63.3 mobs a session against 62.4 alone, so each gets 17.0k XP
an hour against the warrior's 33.5k alone and the priest's 18.5k alone. The warrior chain pulls and
is almost never out of combat, takes little damage, and the priest only keeps Renew up (57%
overheal, no drinks, 30 threat passes a session from Renew ticks on fresh mobs). So the duo needs
phase 2's "With healer" warrior rotations (bigger pulls) before it can beat the warrior alone.

For phase 2 (each handled there, see below):

- The tank healer rotation is a level 60 raid one: at 30 the priest knows only Renew and Flash Heal
  (under 50%). The "Duo" rotations need Lesser Heal and Heal by deficit.
- A priest in the party gives the warrior Power Word: Fortitude, Divine Spirit and Shadow
  Protection (`Priest.AddRaidBuffs`), whatever its level and talents. That's 390 health at 30, and
  nearly all of the duo's gain there: the warrior alone with those buffs kills as many. Divine
  Spirit is a talent the Holy plan may not have. (Phase 2 found this was already right: the buffs
  go by the rank of the receiver's level, and Divine Spirit is a trainer spell at 30 on Forever.)
- A second player's events make the lead's rotation look at other moments, so a duo with a quiet
  priest matches the solo warrior only statistically, not event for event.
- `prepareLevelingRaid` puts Recovery on both players' main hands.

### 2. Duo plans, rotations and hours (medium, built 2026-12-12)

Built in `tools/levelingplan/duo.go`, with tests in `duo_test.go` and
`sim/core/leveling_recovery_test.go`. Results in docs/leveling_priest.md, "Leveling as a duo".

- **`partner`.** A config field naming another config (docs/leveling_plan.md). `planner.request`
  puts the partner's player at the level next to ours: the tank first as `Raid.tanks[0]`, the
  other second, each with its own plan's gear (same gear seed), talents and rotation. The session
  takes the tank's leveling options, and our config's `restSync`, `leadDeath` and
  `followerStandUpHealth` when it sets them. Only the requests of `-hours` (and `simLevel`) know
  the partner. Search, training and weights stay single.
- **`-hours`** takes our hours from our share of the XP (the follower's when we follow), and each
  row has a `duo` part: the follower's deaths, drinks and drink time, the lead's food, eating and
  waiting, the follower's healing an hour with its overheal share, mana spent, damage an hour and
  its share of the duo's damage, and threat passes an hour.
- **The priest's "Duo" rotation** (`ui/healing_priest/apls/leveling_duo.apl.json`): one rotation
  for 1 to 60, since a named rank we don't know yet casts the highest one we know. Heals on the
  warrior by deficit with every rank of Greater Heal, Heal and Lesser Heal, Renew, Power Word:
  Shield, Prayer of Mending under 80%, and Shadow Word: Pain, Holy Fire, Smite and the wand at the
  warrior's target while it's over half health. The first version cast Prayer of Mending on every
  cooldown and topped up any deficit with Lesser Heal 1: at 55 that was 90% overheal on Prayer of
  Mending, two thirds of the priest's mana, and the priest dealt 10% of the damage. Gating them at
  80% and 75% took the priest to 26% and the duo from 5.95h to 5.06h at 55.
- **The warrior's "With healer" rotation** (`withHealer`): its own plan's rotation, with its rest,
  bandage and pull lines reading its health plus `healerWorth` (0.5) times the priest's mana. It
  moved the hours by under 1% at 8 and not at all at 30, 45 or 55, since the warrior alone already
  chain pulls and almost never rests.
- **Buffs.** `Priest.AddRaidBuffs` was already level-correct (see above). Inner Fire isn't
  modelled, since the priest isn't hit until phase 5.
- **Recovery.** `prepareLevelingRaid` enchants the lead only.
- **A config fix.** A talent name with a colon ("Improved Power Word: Shield:1") takes its count
  after the last colon.

What it found (gear seeds 21 to 28, 400 sessions a level):

- 1 to 60 as a duo takes 142.5h each, against the warrior's 96.1h alone and the priest's 201.2h.
  The duo kills 1.35 times as fast as the warrior alone, so the warrior levels at two thirds of its
  speed. Nobody dies (the warrior alone dies 21 times).
- The priest deals 25% to 36% of the duo's damage and heals far less than it deals (17k to 65k
  healing an hour against 140k to 180k damage at 30 to 49). The warrior is never out of combat
  long (20 mobs a pull) and rarely needs heals, so the priest's mana regen sets the pace.
- Question 1: Meditation first is 0.25h ± 0.02 faster over 27 to 50 (73.13h against 73.38h), on
  every gear seed. Real, but only 15 minutes.

For phase 3 and later:

- The order differs from 27, not 36, since Spiritual Guidance needs 20 points in Holy and Prayer
  of Mending at 40 leaves no room for Twin Disciplines and Mental Strength before it.
- Under Wait the priest almost never drinks, so rest sync barely matters at these rotations. Pull
  While Drinking with more Smite was 1% faster in a quick try. Phase 6 should search the Smite and
  drink marks with the rest sync.
- Threat passes are about 100 to 125 an hour, from Renew, Smite and Holy Fire on fresh mobs.
  Phase 5's threat table may cut the priest's damage a lot.
- The healer stat weights (phase 4) should measure damage too: Spirit and spell power feed Smite,
  and mana regen sets how much it casts.

### 3. Duo report per level (small, built 2026-12-12)

Built in `tools/levelingplan/duo_report.go` (tests in `duo_test.go`). Results in
docs/leveling_priest.md, "Duo report".

- **Per spell and rank.** A duo's `-hours` rows now hold the follower's casts, mana, effective
  healing and damage an hour by spell and rank (`spells`, like "Heal 3"), from the sim's action
  and resource metrics. A rank's mana is what it spent, so the spells add up to `mana_spent`.
  Prayer of Mending's heal takes its rank from the action's tag.
- **Mana.** Where the follower's mana came from an hour (in and out of the five-second rule,
  drinks, Thrill, the rest), the part spent on heals, and its effective healing's part of its
  output.
- **`-report duo.md`** writes markdown tables per band and level: hours next to the other plans in
  `-in` (each of us alone), kills an hour, mobs a pull, deaths of each, the warrior's eating,
  waiting and food, the priest's drinking and drinks, threat passes, the priest's mana, output, and
  heal casts by rank.

What it found (gear seeds 21 to 28, 400 sessions a level, with phase 4's weights):

- 140.8h as a duo, against 96.1h for the warrior alone and 194.1h for the priest alone.
- Nobody dies, the warrior never eats or waits, and the priest drinks only at 10 to 19 (2.4% of
  the time). It spends 60% to 95% of its mana on damage.
- The heal ranks: Renew and Power Word: Shield at the top rank, Lesser Heal 1 to 3 below 20, Heal
  3 and 4 from 30, Greater Heal 1 and 2 in the 50s. Flash Heal never, Prayer of Mending almost
  never.
- Rest sync: Pull While Drinking is 0.13h ± 0.01 faster than Wait over 1 to 60 and wins every band
  by a hair. Eat Too is 0.02h slower. It barely matters, since the priest hardly drinks.

### 4. Healer stat weights (medium, built 2026-12-12)

Built in `tools/levelingplan/weights.go` (tests in `hours_test.go`). Results in
docs/leveling_priest.md, "Stat weights", and `ui/healing_priest/leveling_weights.json`.

- **Probes.** A healer (a `healing...` spec) gets its own: healing power, spell power,
  damage-only and Holy power, MP5, Spirit, Intellect, crit, hit, Stamina and wand DPS. Forever's
  gear hit and crit count for spells and the wand alike, so one probe of each (MeleeHit and
  MeleeCrit, which judge both kinds in the weights file).
- **In the duo.** When the config names a partner, the probes go on our player in the duo's
  session, and the metric is the duo's kills on paired seeds.
- **The unit** is healing power when it adds more than its noise and at least half of what spell
  power adds, else spell power. The row says which (`unit`, `mobsPerUnit`), and the rounds of a
  level are put in one unit. The design's fallback to the warrior's waiting and the priest's
  drinking wasn't needed: the priest's stats show up in the kills, through its damage.
- `-levels` now works with `-weights` too.

What it found (gear seeds 21 to 24, 400 sessions a probe, 2 rounds, about an hour):

- Healing power barely matters: 0.24 to 0.27 of spell power at 10 to 15, 0 to 0.04 from 20. So the
  file is in spell power units, and damage-only power is worth as much as spell power.
- MP5 1 to 3, Spirit 0.4 to 0.9, Intellect 0.1 to 0.9, crit 1.5 to 3.7 and hit 4 to 10 per 1%
  (from 25), wand DPS 6 to 12, Stamina about 0.3 (Touch of the Grave).
- The new weights buy damage, so the duo went from 142.5h to 140.8h, and the priest alone from
  201.2h to 194.1h.
- The priest alone has its own weights too (2026-12-13, `leveling_weights_solo.json`, docs/leveling_priest.md
  "Stat weights alone"). The same measurement without a partner in the config.

For later: dungeon and raid healing weights need a heal fight that healing power can speed up.
healbench's level 60 raids are saturated (extra healing changes nothing), and its Holy raid
rotation casts mostly Flash Heal and no Renew, far from what top Hyjal priests cast (Renew 43% of
healing, Prayer of Mending 32%).

### 5. Threat, the priest in the world, its deaths (large)

- A threat table per mob, from what is booked today. Mobs switch target at 110% in melee and 130%
  at range, and the warrior's taunts bring them back.
- The priest has a position. It follows the warrior and stands 20 to 30 yards back from the fight.
  Heals need range (40 yards), and Prayer of Mending's jump needs 20.
- Power Word: Shield's threat, Fade, and the mob's run to the priest.
- The priest takes damage and can die, with its own corpse run. `health.go:222` gets a duo case
  that tracks both players' health.
- Re-run the question 1 to 3 numbers and say what moved.

### 6. Search the duo's rotations (large)

- A rotopt template for the pair (`tools/rotopt`, like `warrior_tank.go` and `shaman_enh.go`): the
  warrior's pull size against the priest's mana, the priest's heal marks, ranks and when to wand.
- The audit loop (`orchestration/auditor_leveling.md`) on the duo.
- Re-run the talent comparison and the weights on the searched rotations.

### 7. Dungeon packs (later, maybe, large)

Four mobs one or two levels above, as in the warrior's pack checks, with three damage stand-ins.
Prayer of Mending bounces for real in a party of five, so this is where the talent order could flip.

## Risks

- **The duo may level the warrior slower than alone.** Half the XP per kill needs twice the kill
  speed. The sim will show it. It doesn't mean the duo is wrong, since the priest gains a lot.
- **Quest XP is left out.** Quests give each of us the full XP, and only mob kills split. The
  session only grinds, so it understates what the duo gains while questing.
- **Prayer of Mending is weak in a duo.** After its first heal it sits on the priest. That pushes
  question 1 toward Meditation first, but it's a fact of the duo, not a flaw of the model. Dungeons
  could say the opposite.
- **We play two characters at once.** How fast the priest reacts, and whether it wands at all,
  depends on how we drive it. A wrong guess shifts the hours, but both talent routes get the same
  guess.
- **No threat until Phase 5.** The early phases can't show the priest pulling mobs or dying.
  The threat count is our warning.

## Open questions for the user

1. **When does the duo start?** The warrior is already leveling. The sim assumes both at the same
   level from 1. If the priest starts later, the split and gray mobs change, and we'd sim from the
   level you'll meet at.
2. **How do you drive the priest?** Switching windows, key broadcasting, or macros on the
   warrior's keys? This sets how fast the priest reacts and whether it wands or Smites in fights.
3. **Do you wait for the priest to drink?** Or keep pulling single mobs while it drinks? The sim
   can compare both, but it should default to what you'd do.
4. **How close does the priest stand?** Within 20 yards, Prayer of Mending can jump back to the
   warrior once the priest is hit. Further back, its jumps are mostly lost.
5. **When the warrior dies, what usually happens?** Does the priest die too (wipe) or get away and
   resurrect it? Until Phase 5 the sim needs one of the two.
