# Healing sim

Healers that heal: healer presets that cast real heals and spend real mana, damage on the tanks and the
raid for them to heal, and a score that ranks healer builds and tells the raid sim how many healers a comp
needs and which. The user, 2026-11-02: "We also want to simulate proper healing soon."

It meets the tank work ([tank_sim.md](tank_sim.md)) in the middle. Tanks need someone healing them for the
chance of death to mean anything, which today is the engine's stand-in heal stream. Healers need damage to
heal, which is the boss hitting the tanks plus the encounter's damage on the raid. Both use the same health
and damage groundwork, which this doc's first milestone builds.

**Where it stands (2026-11-02):** H1, the engine groundwork, is in. Heals are aimed at the hurt and their
overhealing is booked, a healing fight tracks every player's health and kills, the boss has raid damage
events and tank swaps, and the shaman heals others. `tools/healbench` sims a healer in a raid against made-up
profiles and the boss files, whose raid damage comes from Warcraft Logs ([Raid damage from the
logs](#raid-damage-from-the-logs-2026-11-02)): since 2026-12-13 four Hyjal Summit bosses from WoW Forever's own
logs ([Hyjal Summit](#hyjal-summit-2026-12-13)), before that seven Classic ones (`tools/encounters/classic`). H2, the Restoration shaman, is registered with a tank healer
and a raid healer rotation ([H2](#h2-the-restoration-shaman-2026-11-02)) and its own synthetic set. H3, the
priest, paladin and druid healers and the shaman's update to the November 2 notes, is in ([H3](#h3-the-other-healers-2026-11-04)).

**The score since 2026-12-13** ([The score](#the-score-2026-12-13)): each preset is one healer of a mixed team at the
logs' healer count, over the whole kill in both roles (the tank role's boss trading tanks and meleeing in the logs'
stretches and gaps, as the tank bench's), and the line is deaths a fight, not 2% / 5% of fights. That
replaces the user's ruling of 2026-11-02 on the lines (below), at the user's request. **Since 2026-12-14** ([The
design audit](#the-design-audit-2026-12-14)) the line is a fixed constant per role chosen for ranking, not the logs'
deaths (the user's ruling: the aim is no deaths), each boss runs on its own window of the seed, and the bench reports
the slope, the scares and the safe carry (2% of fights with a death) beside the carry. **Since 2026-12-21** ([Split
teams](#the-score-split-teams-2026-12-21)) a 20-player raid has 4 healers, split between the scored roles by the
logs' healing on the tanks (1 on the tanks, 3 on the raid), so mana binds; each healer keeps its own StopCast, a
druid Innervates the team's priest, and the bench prints mana left and time active at the carry.

## The user's rulings (2026-11-02)

- **What a healer is scored on:** effective healing per second, efficient use of mana, keeping the tanks and
  the raid alive, and as few "scares" as possible (a tank or member brought close to death who lives).
- **How heals pick targets:** assignments plus smart targets in the rotation. Each healer has an assignment
  (a tank, several tanks, or the raid), and the rotation can aim a heal at "the most hurt in my assignment"
  and similar. The raid sim fills assignments on its own, and the user can set any of them by hand.
- **Who takes damage:** the main tank, several tanks in some encounters, and per encounter other raid members
  (the user: "Healers need to simulate main tanks (or multiple tanks in certain encounters) and sometimes
  various other raid members taking damage (depending on encounter)").
- **The damage until Forever's bosses exist** (no boss data before 2026-12-09): configurable damage profiles,
  with some representative Classic and Season of Discovery bosses as stand-ins.
- **The score** (2026-11-02, after the scoring agents' report; **the lines changed 2026-12-13** at the user's request,
  [The score](#the-score-2026-12-13): the deaths a fight against a line of deaths, since 2026-12-14 a fixed constant
  per role ([The design audit](#the-design-audit-2026-12-14)), `-line fights` keeps these): **damage carried**, the highest scale of a
  profile's damage the healers hold, with **separate lines**: tank deaths in under 2% of fights, the others'
  deaths in under 5%. Judged at **the encounter's own fight length**. **Separate tank healer and raid healer
  scores** per build, and presets per role. In the raid sim healing is a requirement with a **20% margin**
  (healers carry 1.2 times the encounter's damage), **checked against Warcraft Logs**: the healer counts,
  healing and deaths real raids had on each boss.
- **Downranking** (2026-11-02): no action that picks the exact rank out of all of a heal's ranks. Players
  bind 2 to 4 ranks of a heal and choose one of those by the situation, so a rotation does the same: it casts
  at most 4 ranks of a heal, each on its own condition.
- **Order:** the shared groundwork now. Nobody else is building it (the tank session stopped after its tank
  sheet and bench, waiting on its own open decisions).

## Shared with the tank sim

The user's rulings for tanks ([tank_sim.md](tank_sim.md), 2026-11-02) that apply here too:

- **No death chance floor** as a hard rule. A score is found by bisection at 5% deaths instead, as the tank
  sim's "healing needed" is. The proposed healer score below is built the same way.
- **Some deaths no healing stops**: a hit that kills from full, or a burst between two heals. A healer set
  isn't blamed for those, so the bench is to report them apart, as the tank bench's biggest hit and death floor
  do (not in `tools/healbench` yet).
- **Forever's boss crit** (Classic's 5.6% less 0.04% a Defense point past 300 at level 63, since 2026-12-21 from the
  Warcraft Logs; `forever_crit` for the old 0.6%) holds for the boss's white swings in a healing fight, since it's the
  same engine, so the tanks take crit spikes again. Its melee abilities don't crit (docs/tank_sim.md).
- **The stand-in healer** (the healing model) is what the tank sim scores with until real healers are
  simmed. The healing sim replaces it, and its cadence question (2 ± 1 s or the Molten Core logs' 0.3 s)
  goes away once real heals land.

**Boss encounters are one set for both** (agreed 2026-11-02 with the tank session): a boss is an encounter
with its melee, tank swaps and raid damage events. The tank session sources the bosses' melee and tank
abilities, and the healing side adds their raid damage to the same files.

## What the sim had before H1

Checked 2026-11-02, before H1. H1 ([below](#h1-whats-in-2026-11-02)) has since added the engine pieces this
section lists as missing; the class table still holds, except for the shaman's heals on others.

**The engine could already aim a spell at another player.** An APL cast takes a target, and
`UnitReference{type: Player, index: N}` resolves to raid member N (`sim/core/environment.go`, `GetUnit`).
Attack tables are built for friendly pairs too, and a raid run puts every member in one sim. What's missing:

- **No smart target.** Nothing picks the lowest or most hurt player. The APL editor can't pick a player at
  all (`ui/core/components/individual_sim_ui/apl_helpers.tsx` lists Self, pets, targets and the pull target).
- **No overheal.** `dealHealingInternal` (`sim/core/spell_result.go`) books the whole heal as healing, and
  HPS includes overheal. Only healing threat leaves overheal out.
- **Only a tanked player loses health**, and only with a healing model, a health fight or a leveling session
  (`trackChanceOfDeath`, `sim/core/health.go`). The raid damage hits (`sim/core/raid_hits.go`) take no health
  on purpose: they feed procs and Rage in the DPS Report.
- **Death only books a flag.** A dead player keeps casting, and a heal brings it back.
- **Shields absorb nothing.** `Shield.Apply` (`sim/core/shield.go`) books shielding and an aura.
- **The boss's target is fixed at the start** (`Raid.tanks` and `Target.tank_index`). There's no tank swap.
  The only encounters are the generic Level 60 boss and Vaelastrasz, whose AI casts only Essence of the Red.

**Only the shaman can heal, and only itself.** By class:

| | Heals in the sim | Healing talents | Agent |
|---|---|---|---|
| Shaman | Healing Wave 1–10, Lesser Healing Wave 1–6, Chain Heal 1–3, Riptide, Healing Stream Totem, all with Forever rank data (`sim/shaman/healing.go`, `water_totems.go`). Each healed the shaman (`&shaman.Unit`), and Chain Heal never jumped: they were built for the leveling sim. Healing Stream heals the party. | all of them, tested against the client's curves, but written for self heals: Ancestral Healing buffed only the shaman, and Healing Stream's heal was left out of the metrics (both fixed after H1's audit) | `sim/shaman/_restoration` is parked and doesn't compile |
| Priest | none: Flash Heal, Greater Heal, Renew, Prayer of Healing and Power Word: Shield are commented out and hold WotLK data. Lesser Heal, Heal, Holy Nova, Prayer of Mending and Penance's heal are missing. | Inner Focus, and the mana talents (Meditation, Mental Strength, Silent Resolve). Holy Specialization reaches only Smite, Holy Fire and Penance, and Spiritual Guidance gives spell damage only. | `sim/priest/healing` compiles but isn't registered |
| Druid | none: Healing Touch, Regrowth, Rejuvenation, Swiftmend, Tranquility, Wild Growth and Bloom are missing | the mana ones (Reflection, Furor), none of the healing ones | `sim/druid/_restoration` is parked and doesn't compile |
| Paladin | Lay on Hands on itself. Holy Shock deals damage only, and Light's Vigil is an empty stub. Holy Light and Flash of Light are missing. | Divine Favor on Holy Shock damage only | none (`register_all.go` points at a missing `paladin/holy`) |

None of the four healer specs is registered (`sim/register_all.go`), and their UIs hold talent presets with
blank gear and no working rotation. The priest's APLs use WotLK spell IDs. The presets are used today only as
the raid sim's placeholders, which give their buffs ([raid_sim.md](raid_sim.md), Tank and healer presets).

**Mana is simmed well**, for the DPS casters: regen, Spirit, the five second rule, consumables, time to OOM.
Healers get all of it. The raid sim's mana support isn't healer-aware yet: Innervate and Power Infusion go to
the first casters, Innervate waits for a mage's Evocation, and Mana Tide fires at a fixed time to its own party
([raid_sim.md](raid_sim.md), Assignments). Forever's Spirit regen tables are unverified
(`orchestration/forever_class_changes.md`), and the healer scores lean on them more than any DPS number does.

## The design

### Health, damage and death

**A healing fight tracks every player's health.** A new encounter switch (`track_health`) turns it on: every
player loses health to every hit it takes, tank or not, and can die. The DPS Report doesn't set it, so its
numbers don't move.

**A dead player stops.** It casts nothing, the boss leaves it, and heals don't reach it. The fight goes on.
Death counts against the healers' score, and the raid sim also loses the dead member's damage from then on.

**The stand-in heal stream stays** for a tank sim with no healers. The engine applies it whenever a player has
one (`Player.healing_model`), so a healing fight leaves it off: `tools/healbench` clears it.

### What deals the damage

**The boss's melee on its tank**, as today. A boss can have its own tank, and an encounter can swap tanks on a
timer or on a debuff's stacks, so a two-tank fight has both tanks taking hits in turn.

**Raid damage events**, a list on the encounter. Each one is an ability of the boss:

- its school and its damage range, before the player's resistances and damage taken modifiers
- when: every N seconds with a spread, or at random times with an average rate, from a start time
- who: every player, N random players, the tanks, the melee, or the players in one group (a cleave, a
  breath, a bolt volley on the nearest)
- once or over time (a DoT on its targets)

The DPS Report's raid damage hits stay as they are: a DPS sim doesn't heal, so they take no health there.

**Damage profiles** are named sets of those settings. They come from Classic and Season of Discovery bosses
whose numbers are on record, picked to cover the shapes healers meet:

| Shape | Stand-in | What it tests |
|---|---|---|
| One tank, steady | Patchwerk: heavy melee, Hateful Strike on the healthiest melee in reach | tank healing, the off-tanks' spikes |
| Two tanks, swapping | Broodlord Lashlayer or Ragnaros: a knockback that hands the boss to the second tank | healing two tanks, switching targets |
| Raid damage | Vaelastrasz or Sapphiron: steady damage on everyone | raid heals, mana over a long fight |
| Spiky random targets | Onyxia: Fireball on random members, Deep Breath, a phase of raid damage. Onyxia's Lair is one of Forever's launch raids, so Forever's own numbers replace Classic's when they're known. | reaction, scares |
| A 10-player raid | Season of Discovery's Blackfathom Deeps (Aku'mai or Kelris) | the small raid, two healers |

The numbers come from Warcraft Logs, which shows what Blizzard's servers did (the user, 2026-11-02): Season
of Discovery logs first, then Anniversary (Vanilla, then TBC), then Era, with vmangos only as a last resort
where no log shows a value ([data_sources.md](data_sources.md), Which source wins). Each profile names its
reports. The logs also show how real raids healed each boss: healer counts, HPS and overhealing, which the
sim's healers can be checked against. Forever's raids are 10, 20 and 40 players, so each
profile scales its damage to the raid. When Forever's bosses are known, each gets its own profile.

### Who heals whom

**Each healer has an assignment**: a set of players it heals, which the rotation's smart targets choose
from. An assignment is one or more tanks, a group, or the raid. With none, it's the whole raid.

**New targets for the rotation** (`UnitReference` types):

- **Most hurt**: the player in the assignment missing the most health (for a big heal)
- **Lowest health**: the lowest health percent in the assignment (for a fast heal)
- **Tank N**: the raid's Nth tank
- each of them only among living players, and none when nobody is hurt, so a heal on it waits

With these, an APL reads "Flash Heal on Lowest health when it's under 50%" or "Renew on Tank 1 when it's
missing". New values go with them: a unit's health missing, and its max health.

**Several healers on the same target**: in the game, a healer sees the other healers' casts, and in the sim
two healers can both start a big heal on the same tank, and one heal lands as overheal. That's real, it's
overhealing. A first version doesn't model healers watching each other's casts, and the overheal it causes is
part of the score.

**Chain Heal** jumps to the most hurt player in reach, and **Prayer of Mending** to the most injured in reach
([The reach of the heals that jump](#the-reach-of-the-heals-that-jump-2026-12-21)).
**The group heals** (Prayer of Healing, Tranquility, Holy Nova, Healing Stream, Light's Vigil's party heal)
reach a party and don't jump. Everyone is in reach of everyone for buffs (the raid sim's ruling).

### What a healer scores

**Per heal**: healing, effective healing (what was missing), overhealing.

**Per healer**:

- **Effective HPS**: the healing that was needed, per second
- **Overheal %**
- **Mana**: healing per mana, time to OOM, mana left at the end
- **Deaths**: the chance that a player in its assignment dies
- **Scares**: how often a player in its assignment drops under 20% health and lives, a minute

**The score** (worked out 2026-11-02 by two independent agents, one from how healing is judged and simmed
elsewhere, one from experiments on `tools/healbench`; they agree). Proposed, for the user's decisions below:

- **Primary: damage carried.** The highest scale of a profile's damage at which fights end with a death in
  under 5% of them, found by bisection with interpolation between the two closest scales, paired seeds and
  about 1,600 iterations a step (about 8 sims a score). It weighs throughput against mana on its own, and it
  resolves a 3% gear change (+150 healing or +33 mp5 both moved the raid profile's carry from 0.666 to 0.688).
  It's the same shape as the tank sim's "healing needed".
- **Scored per role**, since the two rank builds differently: a **tank healer** (one healer, the tank's damage,
  tank deaths) and a **raid healer** (raid damage, the others' deaths). In the experiments the efficient
  rotation won the tank role (1.17 against 0.96) and the mid-rank rotation the raid role.
- **At a set fight length**, since length flips rankings: at 90 s throughput builds win, at 300 s efficient
  ones (raid profile: the top-rank rotation 0.80 against the efficient one's 0.71 at 90 s, 0.55 against 0.59 at
  300 s).
- **Next to it**: the profile's death floor (the deaths no healing stops, as the tank bench reports), mana left
  and time to OOM at a standard load, effective healing per mana, scares at the carry, overhealing as a
  diagnostic.
- **Not EHPS.** At a load everyone survives, every build's EHPS is the damage taken (seven tank rotations spent
  10.7k to 18.3k mana for the same 458 to 464 EHPS), and at an overload deaths cut the damage there is to heal.
- **Scares** mostly echo deaths: about none at a standard load, and they show near the cliff how a build fails.
  Reported, not scored.
- **The comp search uses healing as a constraint**, not a DPS term: a set of healers (with its tanks)
  qualifies when its carry at the encounter's damage is at least 1 plus a margin, for tank and raid deaths both.
  The healer count is the smallest that qualifies, and qualifying sets rank by raid DPS as today, so Mana Tide,
  Power Infusion and Innervate still count. Carry doesn't add up across healers (two healers on one tank carry
  far less than twice one), so sets are simmed whole: each tank's healers and the raid's healers on their own,
  carry tabulated per preset set, with fixed stand-in fillers.

**Engine metrics the score needs** (H2): per-iteration raid outcomes (anyone died, a tank died, first death,
dead player-seconds; "Most deaths (one player)" undercounts the chance anyone dies, 11.4% against 14.8%), a
healer's real OOM time, each healer's deaths and scares within its assignment, effective healing per mana, a
profile's death floor, and heals in flight so healers stop sniping each other.

## H1: what's in (2026-11-02)

- **Overhealing.** Every heal books the part that found its target at full health
  (`TargetedActionMetrics.overhealing`, `sim/core/spell_result.go`), and each unit has an effective HPS
  (`UnitMetrics.ehps`: healing less overhealing, no shielding) next to HPS. A target dummy has no health
  bar, so a heal on it is all effective. The healing table has an Overheal column.
- **The healing fight** (`Encounter.track_health`). Every player loses health to every hit it takes and
  dies when it runs out (`sim/core/player_death.go`): its cast stops, its rotation, swings and auras end,
  the mobs on it turn to the next living tank (or any living player once no tank is left), heals don't
  reach it and nothing it would cast goes. Its pets and dots carry on. A fight without the switch is
  unchanged, so the DPS Report's numbers didn't move.
- **Scares** (`UnitMetrics.scares_avg`): a dip under 20% health that we live through, counted once until
  we're back over 50%, per fight. A dip that ends in death is a death, not a scare.
- **Raid damage events** (`Encounter.raid_damage`, `sim/core/raid_damage.go`): school, damage range, who
  (everyone, the tanks, the others, or the boss's target, all of them or N random), timing (every N ± a
  spread, or random with an average) and an optional DoT. Physical goes through armor, the rest through
  resistances.
- **Tank swaps** (`Target.tank_swap_seconds`): the boss turns to the next living tank on a timer. Each
  iteration starts on the first tank again.
- **Heal targets in the rotation**: Most Hurt, Lowest Health and Tank N (`UnitReference`), the Health
  Missing value, and Max Health on any unit. Health % of Most Hurt or Lowest Health reads 100% when nobody
  is hurt, and a heal at them waits. The APL editor offers them, and every player, as cast targets.
- **Assignments** (`Player.heal_assignment`): the players and tanks a healer's Most Hurt and Lowest Health
  pick from. Proto only for now; the raid sim fills it in H6.
- **The shaman's heals** land on the player they're cast at, and on the shaman for a cast at a mob, so the
  leveling sim is unchanged. Chain Heal jumps to the 2 most hurt (within the target's party when it's in
  ours), each jump 50% of the one before. Riptide can go on anyone.
- **Tests**: `sim/raid_healing_test.go` (heals on others and overhealing, death stopping a player, tank
  swaps).

### First numbers

`tools/healbench`, 2 bench shamans (synthetic level 60 caster gear; a Major Mana Potion, a Demonic Rune,
Mageblood and the raid's Wisdom, but no Mana Spring, Mana Tide or Innervate), a Protection warrior (two in
the swap profile) and 7 Frost mages, 180 s, 500 iterations, after the audit's fixes. HPS and EHPS are the two
healers summed, mana left is each healer's. The profiles are made up to test the engine:

| Profile | Scale | HPS | EHPS | Overheal | Mana left | Raid DTPS | Most deaths (one player) | Raid scares a fight |
|---|---|---|---|---|---|---|---|---|
| tank | 1 | 809 | 461 | 43.0% | 3820 | 470 | 0% | 0 |
| raid | 0.5 | 974 | 674 | 30.8% | 5287 | 703 | 0% | 0.01 |
| raid | 1 | 947 | 776 | 18.0% | 622 | 1104 | 99.8% | 3.1 |
| swap | 1 | 1032 | 633 | 38.6% | 1482 | 649 | 2.2% | 0.11 |

The raid profile at full damage is a cliff: the healers run dry and the raid dies. The bench rotation now keeps
Riptide on the tank, and with both healers doing it the overhealing on the tank profiles rose; the rotation is a
test of the engine, not a tuned one (H2).

### The audit (2026-11-02)

Three auditors read H1 cold (the engine, the shaman and the APL editor and the bench, and this doc against the
code). Fixed:

- **A dead player kept regenerating mana**, which put 4,600 mana back into dead healers and into the first
  numbers' raid ×1 row. A dead player's mana now stops (`mana.go`).
- **A wiped health fight never ended**: with nobody left to kill the boss, the fight ran on. It ends now.
- **A dead player's channel kept ticking** on the boss (a channel isn't a hardcast), and some auras turned
  its swings back on as they ended. Both stop now, and a dead player's totems go (its death effects run).
- **A heal at a player who died mid-cast** landed, cost its mana and still jumped. The cast stops unpaid now,
  as the game's fails.
- **Change Target to Most Hurt with nobody hurt crashed**, and Channel Spell at it fell back to the boss. Both
  wait now.
- **A tank swap leaked between iterations** for a boss with no tank of its own. Swaps need a starting tank.
- **Ancestral Healing buffed only the shaman.** Ancestral Fortitude goes on the healed target now (one buff
  per player, shared by every shaman's talent).
- **Healing Stream Totem's heal was left out of the metrics.** It counts now. No DPS Report number moved.
- **Health and Max Health of Most Hurt or Lowest Health read 0 when nobody was hurt**, while Health % read
  100%. All three read a full player's now, so "Lowest Health's Health < 1500" is false at full health.
- **The APL editor's health values lost the pets and Target N** when the heal targets came in. They're back.
- **The tests could pass with Chain Heal's jumps broken.** `TestHealingFightChainHealJumps` counts the jumps and
  their falloff, and new tests cover the dead player's regen, the wiped health fight and an empty heal target.
- Smaller: scares count for players only, and a periodic tick that kills skips the auras it just ended.

**Not fixed yet** (H2 and later), ranked by how much they would bend healer rankings:

1. **Done 2026-11-02** (What healers see, below the audit): ~~Healers see health perfectly, but not each other's heals.~~ No reaction delay, no heals in flight, no
   cancelling a heal that would overheal, and identical healers act in lockstep. The game had HealComm (heals in
   flight shown to other healers) and stop-casting. This penalises slow big heals (Greater Heal, Healing Touch,
   Holy Light, Healing Wave) and favours instants, HoTs and shields. Needed: an incoming heals value or a Most
   Hurt net of incoming heals, a stop-cast rule with a reaction delay, and per-healer jitter.
2. **The mana model decides the score**: healer-aware Innervate and Mana Tide, Mana Spring by group, Water
   Shield in the bench's rotation, Forever's Spirit regen, and the fight length each profile is judged at.
3. **Done 2026-11-02** (Bound ranks, below): ~~**Rank choice.** Classic healers' efficiency is mostly
   downranking. The APL can name a rank but not "the smallest rank that covers the deficit".~~ Not that
   action, by the user's ruling: a rotation binds up to 4 ranks and picks among them.
4. **Absorbs and armor from crit heals**: Power Word: Shield, Divine Aegis and Renewed Hope have no absorb
   pipeline, and Inspiration is missing.
5. **Range and groups**: "everyone in reach" flatters Chain Heal. Group heals and totems reach a party, and
   Prayer of Mending needs a damage taken hook. *Chain Heal still open 2026-12-13* ([The score](#the-score-2026-12-13),
   Left as it was): no cheap stand-in for position was faithful.
6. **The damage model**: "the healthiest melee in reach" (Hateful Strike), players saving themselves
   (healthstones, potions, tank cooldowns), and Judgement of Light, which does nothing yet.
7. **Aura values on Most Hurt or Lowest Health** ("Riptide not on Lowest Health"): the rotation drops them when
   it's built, since nobody is hurt then. On a fixed tank they work.
8. **Time to OOM reads wrong for a healer**: with no heal it can pay for, its rotation finds nothing to cast
   rather than waiting for mana, so the engine never marks it OOM. The bench shows mana left.
9. **An idle healer checks its rotation every 50 ms**, which costs some speed in a long fight.

## The score in the bench (2026-11-02)

*Superseded on the team, the fight length and the lines by [The score](#the-score-2026-12-13) (2026-12-13).*

**The engine books how a healing fight went** (`RaidMetrics.healing_fight`): fights, fights with any death, a
tank's death and another's, the first death's time and the seconds players spent dead, as counts and sums so
results combine. Each unit has its mana spent a fight (`UnitMetrics.mana_spent_avg`), for effective healing per
mana. A healer that wants a heal it can't pay for is marked out of mana by the engine as any caster is; the
"time to OOM wrong" finding was the dead healers' regen, fixed with the audit.

**`tools/healbench`** scores by role (`-role tank|raid|both`), against a made-up `-profile` or a boss from
`tools/encounters` (`-encounter`, at the boss's own fight length):

- **tank**: the boss's melee and its abilities on the tanks, one healer by default, assigned the tanks; fails
  when a tank dies in 2% of fights.
- **raid**: the damage on the raid only, no tanks; fails when anyone dies in 5%.
- **both**: everything; either line fails.

`-carry` finds the damage carried (the scale of all damage at the line: bracketed, bisected five times on the
same seed, interpolated) and the death floor there (every player topped off every 1.5 ± 0.5 s, so only a
one-shot or a burst between heals kills; `-floor` prints it at `-scale`). About 10 sims, 2.5 s for a tank role
score at 800 iterations.

First carries, the bench shaman (a test rotation, not a tuned one), 1,600 iterations:

| Fight | Role | Healers | Carry | Death floor there | At ×1: deaths (tank / other), mana left |
|---|---|---|---|---|---|
| tank profile | tank | 1 | 0.956 | 0% | 5.6% / 4.7%, 1611 |
| raid profile | raid | 2 | 0.824 | 0% | - / 36.6%, 2062 |
| raid profile | both | 2 | 0.683 | 0% | 99.7% / 99.9%, 623 |
| swap profile | tank | 1 | 0.676 | 0% | 100% / 94%, 900 |
| Onyxia (tank side) | tank | 1 | 0.907 | 0% | 37.4% / 29.9%, 1381 |
| Broodlord (tank side) | tank | 1 | 0.818 | 0% | 38.6% / 36.5%, 3990 |

In the tank role "other" deaths are the healer's: once the tank dies the boss turns to it. Broodlord kills the
tank with 3,990 mana left in the healer: his Mortal Strike's healing cut and spikes, not mana, are the limit.

## What healers see (2026-11-02)

The audit's top gap, now in (`sim/core/heal_comm.go`), for healing fights only:

- **Heals in flight**, as Classic's HealComm addon showed them. A heal with a cast time declares its average
  size (`SpellConfig.ExpectedHealing`, the shaman's three heals so far; Chain Heal counts its target only, as
  HealComm did). Most Hurt, Lowest Health and Health Missing take the other healers' heals in flight off
  what's missing, so a second healer doesn't start the same big heal on the same hit.
- **A reaction time**: a healer (`Player.reaction_time_ms`) reads other players' health that long ago, from
  each player's last 32 health changes.
- **Cancelling** (`Player.stop_cast_overheal`): a reaction time before its heal lands, a healer whose heal
  would overheal by more than this share stops it, unpaid, and casts again at once. With no reaction time
  it never gets the chance.

`tools/healbench` gives its healers 0.3 s ± 25% (spread between them so identical healers don't act in
lockstep) and cancels over 50% overheal (since 2026-12-21 each healer's request's own `stopCastOverheal`, 50% when it
sets none: [Split teams](#the-score-split-teams-2026-12-21)); `-reaction` and `-stopcast` change them. What each
piece does, 800 iterations:

| Healers see | Tank profile, 2 healers: overheal, mana left, carry | Raid profile, both roles: carry |
|---|---|---|
| everything at once, no heals in flight (before) | 43%, 3,820, - | 0.683 |
| heals in flight, no reaction time | 26.2%, 6,685, 1.607 | 0.741 |
| heals in flight, 0.3 s late | 44.2%, 4,480, 1.564 | 0.686 |
| heals in flight, 0.3 s late, cancelling over 50% (the bench's default) | 22.6%, 6,323, 1.538 | 0.722 |

A late healer double-heals again (it sees the tank hurt after the other heal landed), and cancelling takes most
of that back. `TestHealingFightHealComm` checks it: without the heals in flight, 42 of 47 Healing Waves in a
fight started in lockstep with the other healer's.

## Bound ranks (2026-11-02)

Downranking the way players do it (the user's ruling): a healer binds 2 to 4 ranks of a heal and picks one by
what's missing, never the exact rank out of all ten.

- **Expected Healing** (`APLValueSpellExpectedHealing`, `sim/core/apl_values_spell.go`): what a heal (one
  rank) heals on average at a unit before crits, as its tooltip says with healing power, healing bonuses and
  the target's healing taken (a Mortal Strike shows). So a line reads "Healing Wave rank 8 at the tank when
  Health Missing (Tank) >= Expected Healing (Healing Wave rank 8, Tank)", with no magic numbers to retune for
  gear. With no player to heal, it's the heal on the caster.
- **At most 4 ranks of a heal** a rotation (`MaxBoundHealRanks`, `sim/core/apl.go`): a priority list line
  that would cast a 5th rank of a heal is off, with a warning on it in the editor.
  `TestHealingFightBoundRanks` checks both.

The bench's Restoration shaman binds 3 ranks of each heal now: Healing Wave 10, 8 and 6 at the tank, and
Chain Heal 3, 2 and 1 at the most hurt, each the biggest that what's missing covers. Against the old rotation
(Healing Wave 9 past 1,800 missing, Chain Heal 3 past 1,200) and other bind sets, carry with one tank
healer (2,000 iterations), and the raid profile's raid healer (500):

| Bind set | Onyxia | Broodlord | Magmadar | Raid profile |
|---|---|---|---|---|
| old: HW 9, CH 3 on fixed lines | 0.895 | 0.795 | 1.661 | 0.833 |
| HW 10, 7; CH 3, 1 | 0.917 | 0.817 | 1.737 | 0.856 |
| **HW 10, 8, 6; CH 3, 2, 1** (the preset) | **0.930** | 0.820 | **1.766** | **0.876** |
| HW 10, 8; CH 3, 1, cast at 80% of their size | 0.871 | 0.835 | 1.574 | 0.868 |

A rank cast at 80% of its size overheals more and runs out of mana sooner on the long fights. One rank
(HW 10, CH 3 alone) carries less than the old rotation on Onyxia (0.863).

Still open from the audit's list: absorbs, healer-aware mana support, range and groups, the damage model's
gaps.

## Hyjal Summit (2026-12-13)

The benches' bosses are four Hyjal Summit bosses from WoW Forever's own first kills (tank_sim.md, [Hyjal
Summit](tank_sim.md#hyjal-summit-2026-12-13), has why these four), every one scored as tank healer and as raid
healer. Their raid side is `raid_from_logs.py --site forever` on 4 to 6 kills a boss (2026-12-12 and 13, 20
players, difficulty 3), as below. Every file's events land the logs' damage on each non-tank to 0.1 a second.

What the raids had (effective healing a second, the healers' HPS with overheal; Warcraft Logs' healer role):

| Boss | Raid | Tanks | Healers | HPS each | Raid HPS | On tanks | On the rest | Each non-tank's DTPS | Deaths a kill (others / tanks) | Kill |
|---|---|---|---|---|---|---|---|---|---|---|
| Gharalis the Abyssal | 20 | 2 | 5 | 751 | 2,915 | 839 | 2,071 | 97.6 | 1.5 / 0.5 | 210 s |
| Kathris the Haunted | 20 | 2 | 4 | 739 | 1,761 | 473 | 1,284 | 57.1 | 2.0 / 0.25 | 261 s |
| Sylvestris Dusksong | 20 | 2 | 5 | 738 | 2,088 | 698 | 1,385 | 75.0 | 6.7 / 0 | 310 s |
| Anara Chillwind | 20 | 2 | 5 | 624 | 2,269 | 677 | 1,596 | 96.8 | 4.7 / 0 | 167 s |

Gharalis's Boiling Scream (a hit on everyone, then its DoT) is 87% of the raid's damage; Kathris's Haunt on
everyone 58%; Dusksong's is spiky random hits (Ricochet 2,233, Storm Leap 2,791 and Shoot 2,400 before armor on
one player); Anara's Lunar Mark DoTs and Lunar Cascade on 89% of the raid every 3 s. Kathris's raid side is
light, but each healer's raid carry on it still differs (below), so the benches run every boss in both roles
rather than skip him for raid healers.

Physical ticks from a boss go through armor under Forever (`SpellFlagArmoredTicks`, tank_sim.md): Boiling
Scream's ticks kept 0.70 of their unmitigated amount on the raid in the logs, as its hits did. Before that the
sim dealt them whole, a third more than the logs on Gharalis's raid.

Dusksong's raid side leaves out two abilities (`from_logs.py` BOSSES `raid_skip`, said in the file's
`raidSource`): **Charged Shot** (9,303), which hits her target (47 of 81 on a tank, most of the rest on the
paladins and druids who hold her before the Stormwraith comes), so it is on the tank side; and **Ruination**
(9,500 to 11,000 Shadow on one player, 2 of the 6 kills, 11 deaths in its 12 hits), which no healer can keep
anyone through. With them on random non-tanks every healer's raid carry was the same 0.52 to 0.53, set by the
one-shots, not the healing.

**A smoke run** (200 iterations, every preset, at the files' damage; carry, then the deaths at ×1), after the
calibration of 2026-12-13 (the first run's in brackets):

| Boss | Tank healers: carry, tank deaths at ×1 | Raid healers: carry, other deaths at ×1 |
|---|---|---|
| Gharalis (25 s) | 0.84 to 0.95, 6 to 23% (0.72 to 0.82, 38 to 71%) | 1.13 to 1.31, 0 to 1% (0.96 to 1.14) |
| Kathris (63 s) | 0.50 to 1.01, 1 to 42% | 1.00 to 1.16, 2 to 5% |
| Sylvestris Dusksong (240 s tank, 310 s raid) | 0.61 to 0.95, mostly out of mana (0.56 to 0.82) | 0.86 to 1.07, 2 to 21% (0.52 to 0.53, 95 to 100%) |
| Anara Chillwind (87 s tank, 167 s raid) | 0.99 to 1.10 | 0.63 to 0.71, 69 to 82% |

Anara's raid carry is the narrowest left (0.63 to 0.71), with most fights losing someone at ×1: her Lunar
Cascade and Lunar Mark on nearly everyone are what the logs show (4.7 deaths a kill there).

**The December 11 and 14 changes** (checked 2026-12-16; docs/tank_sim.md, orchestration/update_ledger.md "The four
Hyjal bench bosses"): Anara's Dec 11 hotfix came before every kill her file was mined from, so it is already in
her numbers. The Dec 14 hotfix (Well of Sorrow in Barrow Deeps, the Underdusk Frenzies) doesn't touch the four
fights. Build 1.60.1.71427 made Gharalis's Rotting Spit hit and DoT Shadow, as the logs had them all along; the
file had them as Nature. The healer team's damage is the same as before; only the resistance that meets it changed.
The Dec 15 hotfix (Boiling Scream's ticks 20% less, Lunar Mark's 10% less, on 4 targets) led to re-mining Gharalis
and Anara from 6 kills each of 2026-12-16. Their raid sides changed:

| Boss | Non-tank damage, unmitigated, per second | Raid healers | Deaths of others a kill | Kill |
|---|---|---|---|---|
| Gharalis | 134.8 → 115.9 | 5 → 4 | 1.5 → 0.33 | 210 → 178 s |
| Anara | 102.2 → 79.8 | 5 → 4 | 4.7 → 2.3 | 167 → 139 s |

**Client 1.60.1.71619** (live 2026-12-22; docs/tank_sim.md) cut most of the four bosses' spell damage, and all four
are mined again from kills of 2026-12-26 and 27 (10, 15, 6 and 6 kills). Their raid sides:

| Boss | Non-tank damage, unmitigated, per second | Raid healers | Deaths of others a kill | Kill |
|---|---|---|---|---|
| Gharalis | 115.9 → 91.3 | 4 → 4 | 0.33 → 1.2 | 178 → 170 s |
| Kathris | 70.9 → 63.5 | 4 → 4 | 2.0 → 1.2 | 261 → 187 s |
| Dusksong | 109.6 → 90.6 | 5 → 4 | 6.7 → 2.2 | 310 → 197 s |
| Anara | 79.8 → 84.4 | 4 → 4 | 2.3 → 2.0 | 139 → 131 s |

Anara's raid took a little more a second in these kills despite the cuts (not looked into).
Kathris's raid side has two new small events (Malady from his Fragmented Souls in 3 of the 15 kills, Aura of Fear),
both Shadow. raid_from_logs.py's rate solver now bisects on the slow side of a ticking event's peak: Gharalis's
Scream DoT, 24 ticks an application in these kills, had gone to a cast every 0.05 s that never ticked.

The table above is of the first kills.

## The score (2026-12-13)

An audit of the healer score (the main session's, 2026-12-13: design, implementation and calibration auditors) found
that the bench answered a different question from the one the report asks. Fixed at the user's request, each with the
finding behind it:

**1. The tank role is the whole kill.** The tank role ran at the file's duration, one main tank's stretch (25 s on
Gharalis, 63 s on Kathris), so mana only counted on Dusksong (240 s). It runs at the logs' median kill
(`raidHealing.fightSeconds`, 167 to 310 s) now, with the logs' tanks (2), and every healer is assigned both:

- **Holds**: a file without `tankSwaps` stretches and gaps turns the boss at the target's `tankSwapSeconds`, the
  logs' median hold (Gharalis 28 s, Kathris 56 s, Anara 30 s), or at its duration when the kill is longer
  (`healscore.Fight.Stint`). The four Hyjal files have them, so the stretches below decide.
- **Stretches and gaps**: the files' tank-side rates are a second of tanking, and the boss melees only part of the
  kill (`tankSwaps.meleeSeconds`: Gharalis 90 of 210 s, Kathris 68 of 254, Anara 115 of 167, Dusksong 240 of 310).
  Applied for the whole kill, Gharalis's tanks took 1,287 a second (paladin_holy, 200 fights) where the logs' kill
  has 990 for 90 s of it. The tank role uses the tank bench's swap model (core's `registerSwapStretches`, the tank
  score worker's, 2026-12-14; docs/tank_sim.md, Tank swaps) from the file's `tankSwaps`: the boss melees one tank a
  stretch and nobody a gap, each drawn from the logs' 10th, 50th and 90th percentiles, each later stretch on the main
  tank with the logs' `mainTankShare`, else on the other, and his events on his target or the tanks land only in a
  stretch. The swap timer (`tankSwapSeconds`) is then unused. Gharalis's tanks take 621 a second over the kill (after the encounter fixes of 2026-12-14).
  Dusksong's main tank held her alone (share 1), so she gets the same model with the timer only switching it on:
  her logs' gaps are short (3.5 s against stretches of 71 s), so her tank side lands over about 95% of the kill
  against the logs' 77% (the time before her first stretch and after her last isn't drawn), 645 a second against 660
  with no gaps. An earlier draft of this change had even gaps at the logs' share of the kill (Dusksong 508), dropped
  to share the tank bench's model.
- `Fight.Duration` is the kill for every role. The raid role has no tanks on the boss, so no gaps.

**2. One healer in a mixed team at the logs' healer count** (the team's size replaced on 2026-12-21: [Split
teams](#the-score-split-teams-2026-12-21)). The tank role had one healer alone and the raid role two
copies of the preset with 7 mages: neither is what the logs' raids had, and a preset's copies amplified its own
quirks. Now the preset is one healer of a team:

- **Tank role**: the logs' tank healers (`healing.healers`: 4 on Gharalis, Kathris and Anara, 5 on Dusksong), all on
  both tanks.
- **Raid role**: the logs' raid healers (`raidHealing.healers`: 5, Kathris 4) among the logs' 18 non-tanks
  (`raidSize` less `tanks`), the rest fillers.
- **The stand-ins** (`healscore.DefaultStandIns`) are the role's presets of the four healing classes in a fixed
  order: Holy priest, Restoration shaman, Holy paladin, Restoration druid; a team of n takes the preset and the first
  n - 1. They are the same for every preset scored, so the only thing that changes between two presets' benches is
  the preset: its healing, its mana and what it gives the team. Why real presets and not the healing model: the
  stand-ins must spend mana, see each other's heals in flight and get Mana Tide like real healers, or the preset
  would share the work with a healer that never runs dry. Why this order: one of each class, so no class's buff
  (Inspiration, Ancestral Fortitude) is doubled for everyone, and the shaman second so every team of four has a Mana
  Tide whoever the preset is. A preset of a stand-in's class plays next to its own preset (the Holy priest next to the
  Holy priest stand-in), as in a real raid with two of a class. `-copies` brings back copies of the preset.
- **Parties as raids set them**: the tanks in the first party, the healers together in the next (a healer party:
  the shaman's Mana Tide and Mana Spring reach the healers), the preset first, the fillers in the rest.
- **The fillers stand idle** (an empty rotation), in both roles. The Frost mage filler's Ice Barrier soaked about
  19 DTPS of each mage's raid damage (the audit), which no healer had to heal; an idle mage casts none. The fillers
  only need to take damage and be healed, and the fights are fixed length, so their DPS counts for nothing.
- The preset reacts in the bench's 0.3 s; the stand-ins spread ±25% around it.

**3. Deaths a fight against the logs' deaths a kill.** The old lines (2% of fights with a tank death, 5% with any
death: the user's ruling of 2026-11-02) asked far more than real raids did: the logs' raids lost 1.5 to 6.7 players a
kill and a tank in 4 of 22 kills. **At the user's request this changes that ruling**: the failure is the expected
deaths a fight over a line from the logs, scaled to the bench's size, so a carry of 1.00 is a team that loses as many
players as the logs' raids did at the logs' damage:

- **Tank role**: the tanks' deaths a fight against the tank deaths a kill **pooled over the four bosses** (4 deaths in
  22 kills, 0.182 a fight: `healscore.PooledTankDeaths`), times the bench's tanks over the logs'. A boss has too
  few tank deaths for a line of its own: 0 in 6 kills on Dusksong and Anara would make any death a failure.
- **Raid role**: the others' deaths a fight against the boss's `deathsOthersPerKill` (Gharalis 1.5, Kathris 2.0,
  Dusksong 4.83, Anara 4.67), times the bench's non-tanks over the logs' (18 / 18). Dusksong's 6.67 leaves out the
  11 kills of Ruination in 6 kills, which the raid side leaves out as unhealable (`healscore.UnhealableKillers`,
  counted from the raid pull's `killers`; the coordinator's call, 2026-12-14), so the line counts deaths of the
  damage the bench deals.
- **Both**: everyone's deaths against the sum.
- `-line fights` (`healscore.LineFights`, the constants `TankLine` and `OtherLine`) restores the old lines.

The engine books each fight's deaths of tanks and of the others (`HealingFightMetrics.tank_deaths`, `other_deaths`,
`fight_tank_deaths`, `fight_other_deaths`); a player dies at most once a fight. healbench's `-vectors` carry each
fight's failure (`failure`: its deaths over the line), which `bench_races.py` crosses at a mean of 1, and rotopt's
healer objective pairs gains on it the same way.

**4. Pairing and errors.**

- The bench runs on labeled random streams by default (`-labeled`, now on), so two presets' fights stay alike past
  where their healing differs.
- `-carry` sims once more at the carry and gives each fight's pull on it, `-(f_i - mean f) / slope`
  (`healscore.Influence`, the slope the bisection's two closest scales give). Its spread over the square root of the
  fights is the carry's error (`Carry SE`), and the spread of two presets' difference fight by fight is their gap's
  paired error, printed as a table below the carries. The report ships `carrySe` (heal_builds, heal_bosses and the
  race rows: the preset race's own, another race's added to its paired gap) and `carryPse` by preset
  id. Over the four bosses the errors add as independent (each boss is its own fights; the seeds are shared, so the
  mean's error is a little understated: on the tank side, before it gave each boss its own iterations, the four-boss
  mean spread about 1.2 times its independent error; Open decisions 6).
- Two presets whose gap is under twice its paired error are **about even** (`evenWith`, the Ranking's ≈).
- **Seeds are disjoint**: fight i was the fight seed + i, so seeds 101 and 202 shared 899 of 1,000 fights. healbench
  spaces seeds a billion fights apart as the tank bench does (`tankscore.Seed`), and `-first-seed` gives a raw first
  seed (bench_races.py tops vectors up with it, as for the tanks).

**5. A normalized mean** (until 2027-01-01: the report's score is now `pointsPerCarry` times the plain mean carry, [the
scale](#the-rotopt-objective-2026-11-25), by the user's ruling that scores are never normalized per run; the tables
below keep the old unit). The plain mean let the bosses where every carry runs high weigh most. The ranking's score is
now the **arithmetic mean of each boss's carry over the median carry of the role's presets there** (`carryNorm`,
1.00 is the middle preset on average), with each preset's worst boss by it (`worstBoss`). The arithmetic mean of the
ratios, not a geometric mean: the ratios stay near 1 (0.8 to 1.3), where the two differ by under 0.01, and the
arithmetic mean's error adds up simply. The plain mean carry (`carry`) stays in the data and on the page, since 1.00
there is still "as many deaths as the logs".

**6. Utility outside the score.** tankheal_text/heal.md's Utility section gives each class a line of what the score
leaves out (Innervate and Power Infusion on another player, dispels, totems for other groups) and what is the same in
every team (blessings, Fortitude, Mark of the Wild, Arcane Intellect: every heal request has the same raid buffs). The
Method card says it, with **dispels**: the engine has none, so Cleanse and Dispel Magic count for nothing. What is in
the score: Mana Tide and Mana Spring for the healer party, the Discipline priest's Power Infusion and the druid's
Innervate on themselves (since 2026-12-21 on the team's priest: [Split teams](#the-score-split-teams-2026-12-21)).

**7. Disc's EHPS and absorbs: no change needed.** The audit read the proto's "EHPS: no shielding" as shields left out.
They aren't: the absorb pipeline (`sim/core/absorb.go`) books what a shield absorbs as its caster's healing, so EHPS and
EH per mana already hold it (Discipline on Dusksong, 50 fights: Power Word: Shield 13,322 healing a fight, 100
overheal; nothing in the old Shielding field). The proto's comment now says so; only the old `Shielding` field
(`shield.go`, which no healer uses) stays out of EHPS.

**8. Presentation.** The Ranking says per role what 1.00 means and, on a boss, the logs' deaths a kill there and the
line (heal_encounters `tankLine`, `raidLine`, `deathsOthersPerKill`, `deathsTanksPerKill`); the boss table shows the
tanks' and the others' deaths a fight in place of the share of fights with a death.

**9. Stale text** fixed: the proto's share "at least 1" (a share under one player hits one player that often),
`healscore.Duration`'s Onyxia and Vaelastrasz, bench_races.py's six and seven bosses, the boss lines of the page
(Gharalis's 25 s, Dusksong's Ruination, which the raid side leaves out).

**Left as it was: Chain Heal's reach** (Not fixed yet, 5). The engine has no positions. The only cheap stand-in is the
party (a jump stays in the previous target's party), which would tie Chain Heal's value to how the bench fills its
parties, and those now follow Mana Tide, not where players stand. So Chain Heal still jumps to the most hurt player in
the raid (in its own party when cast at its own party), and the page's Method card says so.

**The user's calls on it** (the coordinator's, 2026-12-14): the raid line stays the logs' deaths, the page leading
with the normalized score and the carry noted as running over 1.00 for raid healers; the tank line stays pooled;
Dusksong's raid line leaves Ruination's kills out (4.83); the stand-in order stays; the race rows rank on the
normalized score as the presets did (`tankheal.race_norm`, gone with it: each boss's carry, the main run's moved by the race's gap
in the race sims, `bench_races`' `carryBosses`, over the role's median there); Dusksong's tank-side share goes to the
encounter worker, who owns the swap stretches.

**10. Does a log-like team die as the logs' raids did?** At x1 and the logs' healer count (200 fights, Holy paladin
and Holy priest presets):

| | Gharalis | Kathris | Anara | Dusksong | Logs |
|---|---|---|---|---|---|
| Tank deaths a fight, paladin / priest | 0.01 / 0.02 | 0.02 / 0.02 | 0.03 / 0.01 | 0 / 0 | 0.5, 0.25, 0, 0 a kill; 0.18 pooled |
| Other deaths a fight (raid role), paladin / priest | 0 / 0 | 0.04 / 0.02 | 0.28 / 0.24 | 0.03 / 0.03 | 1.5, 2.0, 4.67, 6.67 |

**Neither side reproduces the logs' deaths at x1.** On the tank side, with the handoffs and the re-tuned presets (2026-12-14),
the bench's tanks die about 0.01 times a fight over the four bosses, against the logs' pooled 0.18, so tank carries
run 1.14 to 1.41 on the swap bosses and 1.80 to 1.95 on Dusksong (her tanks didn't die in the logs). Before the
handoffs and the re-tune they died 0.02 and 0.08 times. The raid side is far off: the bench's
non-tanks die 5 to 200 times less often than the logs' at the logs' damage, so its carries run 1.50 to 1.91 (the
damage has to rise by half or more before the team loses as many as the logs' raids). Those deaths are mostly ones a
healer can't prevent: unhealable damage the raid side leaves out (Dusksong's Ruination, 11 of its 40 deaths),
standing in fire, one-shots on a player out of position, deaths in the last seconds of a kill. The line is then the
logs' deaths, not the healers' failures. The ranking (a ratio to the median) and the paired errors don't depend on
it, but "1.00 is the logs' deaths" holds for neither role. Open decision 4.

**11. A carry the search never bracketed is flagged.** healscore's carry search now returns the bracket and whether it
hit an end (`healscore.Carry`: Saturated, the carry is at least its top scale; Floored, at most its bottom one; the
engine worker's fix of 2026-12-13). healbench prints the warning and a `Capped` column, tankheal carries it as
`carryCapped` (per boss, and {boss: cap} over the four), and the Ranking says the carry is only a bound there.
bench_races.py's lattice walk had the same flaw (at j = -60 it stepped on to -61, at +60 both scales stayed under the
line, and the crossing extrapolated past them): it stays in [-60, 60] (scales 0.17 to 5.9), flags a capped boss
(`capped` in the race rows) and clamps every crossing to the lattice.

**The smoke (2026-12-14)**: the nine presets on the four bosses in their role, 400 fights a sim, seed 101, on master
583bef87b's encounter files (the fitted gaps and handoffs, Kathris's fewest-stacks bolts) and Forever's 2026-12-15
Priest tuning (8b8cd1d6d), Dusksong's raid line without Ruination (4.83) and the re-tuned presets (below).
Normalized mean (± its error), plain mean carry, worst boss by the normalized carry:

| Tank healer | Normalized | Carry | Worst boss |
|---|---|---|---|
| Discipline priest | 1.029 ± 0.004 | 1.458 | Kathris 1.016 |
| Holy priest | 1.014 ± 0.005 | 1.439 | Kathris 0.998 |
| Restoration druid | 1.008 ± 0.006 | 1.429 | Gharalis 1.000 |
| Restoration shaman | 0.989 ± 0.007 | 1.403 | Gharalis 0.979 |
| Holy paladin | 0.980 ± 0.005 | 1.382 | Dusksong 0.940 |

Per boss: Gharalis 1.22 to 1.30, Kathris 1.14 to 1.18, Dusksong 1.80 to 1.95, Anara 1.33 to 1.41. Discipline leads
Holy by 0.015 (paired error 0.005); Holy and the druid are about even (0.006, 0.006), and so are the shaman and the
paladin (0.009, 0.006).

| Raid healer | Normalized | Carry | Worst boss |
|---|---|---|---|
| Restoration druid | 1.015 ± 0.004 | 1.688 | Dusksong 0.996 |
| Restoration shaman | 1.003 ± 0.004 | 1.669 | Anara 0.991 |
| Holy paladin | 0.995 ± 0.003 | 1.655 | Gharalis 0.983 |
| Holy priest | 0.991 ± 0.004 | 1.647 | Gharalis 0.979 |

The druid leads the shaman by 0.012 (paired error 0.003); the paladin and the Holy priest are about even (0.004,
0.003). No carry was capped.

## The score: split teams (2026-12-21)

The tank and heal comparison against Warcraft Logs (orchestration/tankheal_logs_plan/heal_score.md, G1) found that mana
never bound: at the carry the tank role's healers ended with 93-99% of their mana and the raid role's with 54-83%, so
+2,000 mana moved the raid score by 0.5% (under one paired error) and the tank score by nothing. The cause was the
team: each scored role had the logs' whole healer count (4, Dusksong 5) on its part of the damage, while in the logs
those healers did both jobs. The tank role had 3-4 times the logs' tank-healing capacity, the raid role 1.4-1.5 times.

**The user's ruling (2026-12-21): a 20-player raid has 4 healers, not 5,** split between the scored roles by the logs'
healing split. Both roles still score every healer preset, at each boss's own median kill (not the DPS report's
170 s fight), and the lines (0.05 / 0.5), size scaling and the normalized mean stay as they were.

- **The team** (`healscore.Bench.Healers`, `TeamHealers`, `SplitHealers`): `RaidTeamHealers` (4 for 20 players, in
  proportion for another size) split at the logs' share of the healing on the tanks (`Logs.TankShare`, raidHealing's
  hpsOnTanks over hpsOnTanks and hpsOnOthers: Gharalis 0.28, Kathris 0.27, Dusksong 0.34, Anara 0.29). The tank role
  has the nearest whole number of the 4 at that share, at least 1 (1 on every boss), the raid role the rest (3), the
  both role all 4. `-healers` still overrides, and `-team logs` brings back the logs' whole count in each role as a
  reference.
- **Dusksong: 1 and 3, as the other bosses.** Her 0.34 is 1.7 healers of the logs' 5 but 1.3 of the raid's 4, so the
  rule gives 1. The A/B below also ran her at 2 and 2: there +150 healing and +2,000 mana move the tank score by under
  one error (+2.0%, +0.9%) against 2.5 and 4.8 errors at one healer, and 2 raid healers on the raid's 2.7 healers'
  worth of damage spread the raid presets by 23%, a ranking of who survives an overload. 1 and 3 is the closer fit
  to the 4 and the one that ranks.
- **The both role trades the boss** (G12): the logs' stretches and gaps apply in every role but raid, so the both
  role's tanks take the tank role's damage (Gharalis within 5%: `TestBothRoleTradesTheBoss`) where it took the boss's
  melee unbroken. The role stays unscored, a diagnostic.
- **StopCast per preset** (G8): a healer keeps its request's own `stopCastOverheal`. One that sets none (every
  shipped request today) cancels at `healscore.BenchStopCast`, the old blanket 0.5, so no number moved; a negative
  value never cancels (the sim reads it as 0; `variants.py`'s `stopcast_never`). `-stopcast` sets every healer's.
  The re-tune sweeps it per preset.
- **Innervate on the priest**: a Restoration druid in the bench, preset or stand-in, Innervates the team's first
  other healer by priest, paladin, shaman (`healscore.InnervateOrder`; 16 of the logs' 33 priests got one), itself
  when alone. Its rotation's Innervate line casts the druid's own Innervate (core tags it with the druid's raid index)
  and reads that healer's mana where it read its own (35%); Dreamstate gives the druid its share. The requests keep
  Innervate on the druid for the UI. In the split teams that is the raid druid (with the priest stand-in); the tank
  druid is alone.
- **Mana and activity at the carry**: healbench's `Mana at carry` (mana left at the end over mana at the start) and
  `Active at carry` (the share of the fight casting, core's cast times; a cancelled heal counts its whole cast, so a
  healer that cancels a lot reads a little high), read between the lattice's two bracketing sims. tankheal.py can
  carry them as `manaAtCarry` and `activeAtCarry` (the report refresh).
- **The carry cache** (`-carry-cache`) keys a carry on the team as built (`team N`, the fillers), so the old bench's
  carries don't start the new one's search.
- **Made-up profiles** (`-profile`) run 170 s, the DPS fight's length; the bosses keep their logs' kills.
- **Who else uses the bench**: rotopt's healer objective (`-heal-roles`) scores at the split team, as the report
  does; `wclsim heal` keeps the logs' team (`TeamLogs`), since it sets the logs' own healers beside what they did.

**The A/B** (400 fights, seed 101, the 4 bosses, every preset in its role, 2026-12-21 master). Three request sets
that differ only for every healer of the team, presets and stand-ins: no flask; no flask and +150 healing power (a
bonus stat: Supreme Power is damage-only now); Distilled Wisdom (+2,000 mana). Each cell is the four-boss mean of the
relative change over the role's presets; in brackets, over the paired error ("Paired SE": the median paired error of
two presets' carries on a boss over the median carry, the yardstick a ranking is read against). CPU is user + sys
seconds of one 400-fight run of the role on the 4 bosses (the mean of the three sets):

| Team | Role | Paired SE | +150 healing | +2,000 mana | Class spread | CPU |
|---|---|---|---|---|---|---|
| The logs' (before) | raid | 0.66% | +1.1% (1.7) | +0.6% (1.0) | 1.8% (2.8) | 272 s |
| The logs' (before) | tank | 2.39% | -0.1% (0) | +0.2% (0.1) | 6.0% (2.5) | 342 s |
| **Split** | **raid** | **0.67%** | **+2.7% (4.0)** | **+2.4% (3.6)** | **5.5% (8.2)** | **153 s** |
| **Split** | **tank** | **2.54%** | **+3.8% (1.5)** | **+5.4% (2.1)** | **29.5% (11.6)** | **99 s** |

- **The raid score now prices both**, over 3.5 errors each: the bar (≥2) is met. Per boss: Gharalis +4.3% / +4.1%,
  Dusksong +3.6% / +4.1%, Kathris +1.6% / +1.0%, Anara +1.1% / +0.5% (13-17% of her fights at the carry die to the
  floor, a property of the boss).
- **The tank score prices mana (2.1 errors) but healing power only at 1.5.** Gharalis (+8.6% / +10.6%) and Dusksong
  (+5.1% / +9.9%) respond; on Kathris (+0.3% / -0.3%) and Anara (+1.5% / +1.6%) a lone tank healer loses its tanks to
  spikes between heals, which neither stat stops. The tank role's error is a rare-event error (tank deaths), the same
  as before.
- **Seeds**: seed 202 (no flask) ranks both roles the same as 101 (Spearman 1.00; normalized means within 0.02).
- **Cost**: the split teams are 0.56 times the raid role's CPU and 0.29 times the tank role's, at the same paired
  errors (0.66 to 0.67%, 2.39 to 2.54%), so the report keeps its iteration counts (1,000 fights a role; the plan's
  2,000 tank fights aren't needed).
- **Tank carries fall under 1**: Gharalis 0.52-0.61, Kathris 0.63-0.93, Dusksong 0.68-0.90, Anara 0.70-1.11. One
  healer carries less than the logs' tank damage at the 0.05 line; the carry is a ranking scale, and 1.00 isn't
  "held". Raid carries: Gharalis 1.50-1.60, Kathris 1.24-1.29, Dusksong 1.10-1.22, Anara 1.13-1.15.
- **The ranking moves** (no flask, normalized): raid shaman 1.026, druid 1.003, paladin 0.991, Holy priest 0.985;
  tank paladin 1.088, Discipline 1.005, Holy 0.994, druid 0.987, shaman 0.846 (the shaman's tank preset casts all
  fight, its Chain Heal with little to jump to). The presets were tuned under the old team; the re-tune (HS4-HS7)
  comes next.

**Mana and activity at the carry** (split, no flask, mana left / active):

| Preset | Raid role | Tank role |
|---|---|---|
| Holy priest | 5-17% / 60-71% (Dusksong 5%) | 29-64% / 55-70% |
| Discipline priest | - | 37-73% / 48-68% |
| Restoration druid | 8-25% / 68-73% | 51-78% / 42-69% |
| Holy paladin | 21-56% / 70-86% | 46-88% / 38-66% |
| Restoration shaman | 18-47% / 72-88% | 45-93% / 94-101% |

Mana binds for the raid priest and druid and on Dusksong for everyone; the raid paladin and shaman still end most
bosses with 40-55%, and the tank role mostly with half or more. The re-tune (presets that spend what they have) and
the healer rule fixes close the rest.

**Not run.** Rate scaling (the designers' `-scale-by rate`: hits more often, not bigger) doubled the paired error in
their A/B, so it needs 4 times the fights for the same ranking error, and the split teams meet the bar without it.
A totem-only shaman (Mana Spring, Mana Tide) in the 1-healer tank team's party: the tank healer ends with half its
mana or more on most bosses, so it would add a player for little; worth an A/B if the re-tuned tank presets run dry.

## HS8: the re-rank on the re-tuned presets (2026-12-22)

Every healer preset after the wave 4 re-tune (HS4-HS7), on the split teams with the re-tuned stand-ins
(`healscore.DefaultStandIns`: the raid team is the preset, `priest_holy_raid` and `shaman_restoration_raid`; the tank
team the preset alone), 800 fights a boss, seeds 202 and 101 (`healbench -carry -role tank|raid`). Normalized mean
(each boss's carry over the role's median there, averaged over the four), gap to the best ± its paired error:

| Tank role | Seed 202 | Seed 101 | Mana / casting at the carry |
|---|---|---|---|
| Holy paladin | 1.067 | 1.057 | 77% / 56% |
| Restoration shaman | 1.052 (−0.015 ± 0.006) | 1.051 (−0.007 ± 0.006) | 73% / 62% |
| Discipline priest | 1.011 (−0.055 ± 0.005) | 1.011 (−0.047 ± 0.005) | 61% / 60% |
| Holy priest | 0.993 (−0.073 ± 0.006) | 0.979 (−0.079 ± 0.006) | 60% / 59% |
| Restoration druid | 0.967 (−0.100 ± 0.006) | 0.965 (−0.092 ± 0.007) | 70% / 59% |

| Raid role | Seed 202 | Seed 101 | Mana / casting at the carry |
|---|---|---|---|
| Holy priest | 1.003 | 1.006 | 50% / 69% |
| Restoration shaman | 1.002 (−0.001 ± 0.002) | 1.000 (−0.005 ± 0.002) | 51% / 80% |
| Restoration druid | 0.998 (−0.005 ± 0.002) | 0.999 (−0.007 ± 0.003) | 25% / 77% |
| Holy paladin | 0.984 (−0.019 ± 0.002) | 0.982 (−0.023 ± 0.003) | 49% / 79% |

Both seeds rank both roles the same. Carries (seed 202): tank Gharalis 0.62-0.80, Kathris 0.90-0.95, Dusksong
0.81-1.02, Anara 1.08-1.12; raid Gharalis 1.56-1.67, Kathris 1.30-1.32, Dusksong 1.23-1.26, Anara 1.16-1.17. The
fights last each boss's median kill in the logs: Gharalis 178 s, Kathris 261 s, Dusksong 310 s, Anara 139 s.

Against the report before (the mixed teams of 2026-12-13): the tank role turns over, the paladin from last (0.992) to
first and Discipline from first (1.027) to third. The teams changed (a lone tank healer now, not a share of a
mixed team) and so did the presets (the paladin's Holy Shock only under 60% and its 75% StopCast, the shaman's heals
at the most hurt tank without the ungated Lesser Healing Wave), and this run doesn't split the two; the raid role keeps its
order (priest 1.003, druid 1.002, shaman 1.001, paladin 0.991 before), with the shaman past the druid by noise.

**The stand-ins move the others.** The same raid presets with the stand-ins of before the re-tune (seed 202, then
once more on seed 101 to confirm): the re-tuned Holy priest and shaman stand-ins lift every other preset's carry, by
more than 2 errors (about 0.010 a boss):

| Raid preset | New stand-ins − old, seed 202 | Seed 101 |
|---|---|---|
| Holy paladin | +0.041 | +0.041 |
| Restoration druid | +0.030 | +0.029 |
| Restoration shaman | +0.030 | +0.021 |
| Holy priest | +0.007 | +0.012 |

The Holy priest gains least, since only the shaman stand-in changed for its team (its other stand-in is its own
preset), so under the old stand-ins it led the raid role by 0.016 to 0.020 and now by 0.001 to 0.005. The order is
the same under both. A preset that is also a stand-in shares its team with a copy of itself (the priest and the
shaman raid presets: two Mana Tides in the shaman's group), a property of the fixed team kept since 2026-12-21.

## The presets re-tuned on the Hyjal bosses (2026-12-14)

The presets were tuned on the seven Classic boss files, one healer alone or two copies. Re-tuned on the new bench
(the four Hyjal files in the preset's role, the mixed team at the logs' healer count, the deaths line; the
coordinator's call, 2026-12-14), a change taken only where it beats the preset by more than 2 paired errors:

- **The variants**: every gate and threshold in the preset's priority list (health percents, mana percents, the
  share of a heal's Expected Healing what is missing must cover) moved 20% down and 25% up, alone and, for a value
  several lines share (the main heals' 0.8x), all together; and every heal gated on the first tank's health aimed
  at the most hurt of the assignment instead. Talents, ranks and consumables were not re-screened.
- **The measure**: the mean over the four bosses of each boss's carry gap to the preset over the preset's carry
  there, with the paired error of the gaps (the same fights). Screened at 100 fights a boss (seed 101); the raid
  candidates over 0.5 errors, and in the tank role the shared gates and the retarget (the tank role's single
  thresholds were too noisy at 100 fights, ±2.5%), then confirmed at 800 fights on seed 202. The variants play
  next to the old presets as stand-ins.

| Preset | Change | Gain (mean relative carry) |
|---|---|---|
| Restoration druid, raid | Regrowth at whoever is under 95%, was 60% | +3.1% ± 0.2 (0.75: +1.0%, 0.85: +2.3%, 1.0: +2.9%) |
| Discipline priest, tank | Power Word: Shield, Penance, Greater Heal and Flash Heal at the most hurt of its assignment, were the first tank | +10.4% ± 0.7 (old stand-ins); +6.0% ± 0.6 next to the re-tuned Holy stand-in |
| Holy priest, tank | the same retarget for Flash Heal, Greater Heal and Inner Focus | +8.0% ± 0.8 |
| Holy paladin, tank | Holy Shock and Flash of Light under 44%, were 35% | +0.6% ± 0.3 (seed 202), +0.8% ± 0.4 (seed 505) |

Why the priests gain most: their big heals waited on the first tank's health, and the tank role's boss now trades
the tanks (about 30% of his melee on the other), so they sat on mana while the other tank dropped. The paladin,
druid and shaman tank presets already heal the most hurt or lowest with their fast heals; their retarget moved
-3.1%, -0.1% and -0.1%. Discipline's shared 0.5 gates up to 0.625 on top of the retarget gained +0.7% ± 0.4, under 2
errors, so not taken. The other presets keep theirs: no variant beat them by 2 errors (the raid Holy priest's best
-0.03%, the shaman's +0.25% ± 0.19, the paladin's +0.21% ± 0.67 at screening; the tank druid's and shaman's best
-0.04% and +0.23%).

**The retarget on the Dec 15 Priest tuning** (Penance's healing doubled, Soul Warding, Power Infusion on the shield;
8b8cd1d6d): the old targeting against the retargeted presets at 800 fights, seed 303, both priests' stand-ins
retargeted. The retarget still clears 2 errors, by less: Discipline +3.0% ± 0.5 (Gharalis +6.6%, Kathris +2.4%,
Dusksong -0.7%, Anara +3.6%), Holy +1.3% ± 0.4 (+2.6%, +0.7%, -0.4%, +2.2%). Kept.

The presets are both the request (tools/healbench/req) and the UI's APL (ui/*/apls), written from the same rotation.
The class generators in orchestration/tools/healers write them (priest_tuning/presets.sh's `target=mosthurt`,
druid_restoration_apl.py's `rg_low=0.95`, paladin_holy_requests.py's tank defaults). A re-tuned preset is also a
stand-in (the Holy priest and the paladin), so every tank healer's bench moved with them.

**The Shaman on the Dec 15 tuning** (Riptide 8 sec, 0.2 a tick, a tick at the cast, Chain Heal +50%;
Purification's 0.5 sec off Healing Wave and Chain Heal; Tidal Focus 10%; Mana Tide 25% more): the same variants
(every gate 20% down and 25% up), plus Chain Heal at the tank under its Riptide, Healing Wave in place of Lesser
Healing Wave, a second Riptide at the most hurt, Healing Wave before Chain Heal in the raid and Riptide at the
lowest. Screened at 300 fights (seed 101), confirmed at 800 (seed 202). Kept: the tank preset casts Riptide at the
most hurt too, after the tank's, +2.5% ± 0.7 (Gharalis +5.4%, Kathris +1.5%, Dusksong 0.0%, Anara +3.1%). Nothing
else held: Lesser Healing Wave never giving way to Healing Wave +0.2% ± 0.7, the fast heal at 44% +0.1% ± 0.4,
the raid's Chain Heal at 0.56 +0.03% ± 0.25 and Riptide at the lowest +0.1% ± 0.2. The tank preset's mana gates
(50% Lesser Healing Wave, 35% Mana Tide) and Healing Wave's 0.6 never bind on these fights.

## The priests against the logs' habits (2026-12-14)

Another session compared the sim's priests with Warcraft Logs (67 Hyjal kills, the top 45 priests): Renew 43% of
their healing, Prayer of Mending 32%, Prayer of Healing 9.5%, Flash Heal 7.7%, Greater Heal 4.2%, the shield 2.2%,
top ranks, Inner Focus once a fight followed by a Prayer of Healing, no Penance, Power Infusion or Shadowfiend.
The habits were benched as candidates (the user's ruling: what top players do isn't right by itself), each kept
only if it beats the preset by more than 2 paired errors of the mean relative carry over the four Hyjal bosses
(screened at 300 / 400 fights, seed 101; the raid finalists at 800, seed 202). priest_tuning/rots.py's holy_raid
gained the blocks `tankrenew` (Renew on both tanks) and `ifpoh` (Inner Focus, then Prayer of Healing under it), and
its `renew` block checks for its own Renew first.

| Variant (raid Holy priest unless named) | Mixed team (the bench) | Old team (`-copies`) |
|---|---|---|
| Flash Heal 7 alone, no rank 4 | **+0.56% ± 0.14 (800 fights), shipped** | |
| Inner Focus, then Prayer of Healing, ahead of Flash Heal | +0.04% ± 0.15 (800) | |
| both of the above | +0.68% ± 0.14 (800): the Inner Focus part +0.1% | |
| Prayer of Healing after Flash Heal (gated on all or half of it) | never cast: identical fights | |
| Prayer of Healing first | -0.92% ± 0.37 | |
| Renew at the most hurt, first, on any hurt (blanket) | -1.02% ± 0.28 | -18.5% ± 0.4 |
| Renew first once half of it is missing | -0.71% ± 0.33 | -14.9% ± 0.3 |
| Renew after Flash Heal (blanket filler) | -0.29% ± 0.29 | -4.0% ± 0.3 |
| the logs' order: Inner Focus and Prayer of Healing, Renew, Flash Heal | -0.82% ± 0.29 | -16.6% ± 0.4 |
| Renew on both tanks | never cast: identical fights | |
| the logs' modal talents `00500503103-23505003030121531` | +0.20% ± 0.30 | |
| Holy tank: Flash Heal 7 alone / Greater Heal 5 alone / both | -0.54% ± 0.56 / +0.13% / -0.37% ± 0.60 | |
| Holy tank: the logs' modal talents | identical fights | |
| Discipline tank: Greater Heal 5 alone | -0.32% ± 0.48 | |

- **Renew and the tanks.** The raid role has never had tanks on the boss (it is the raid's damage only, on the logs'
  non-tanks), in 2026-11-04's bench or today's, so Renew on the tanks never goes out and missing tanks weren't why
  Renew lost. The team was part of it: on the old team (copies of the healer, no stand-ins) Renew loses 4 to 19%, on
  today's mixed team 0.3 to 1%. It loses on both.
- **Ranks.** The raid Holy priest's Flash Heal 4 cost carry; Flash Heal 7 alone ships. The tank healers' ranks keep
  theirs (no top-rank variant within 2 errors of a gain).
- **Talents.** The logs' "27 Discipline / 19 Holy" was a mapping error. Through tools/forever_talents/client/priest.json
  (a talent's `id` is the combatant info's `nodeID`), the 124 healing priests' combatant infos cached in
  ~/.cache/forever-sim/wcl read 17 to 19 Discipline / 32 to 35 Holy: the presets' Holy build, give or take Twilight
  Focus and one Discipline point. No Discipline-heavy build to bench; the modal build is level with the presets.
- **Dusksong's priests out of mana.** The report's Dusksong rows (out of mana at 116 and 122 sec, the tank dead every
  fight, carry 0.61 to 0.66) are from the 240 sec file before the encounter rework. On today's 310 sec file, at the
  logs' damage, both tank priests end with about 7,700 mana and no tank dies (smoke above, carry 1.95), so there is
  nothing to fix; the regenerated report will show it.

## The design audit (2026-12-14)

An audit of the score's design (the coordinator's, 2026-12-14) made recommendations and found bugs. The user: "use
the recommendations, for bugs, fix". The same day the user ruled on the line itself (1), and the coordinator asked for
a seed window per boss in place of a measured factor (6).

**1. The pass line is a fixed constant (the user's ruling, 2026-12-14).** The logs' deaths are "not something we want
to treat as 'ok'; as time goes on we want to reach 0 deaths", and the sim is there to rank specs, races, gear, talents,
consumables, stat weights and rotations. So:

- The damage at x1 stays the logs' damage.
- The line is a fixed number of expected deaths a fight per role, chosen for how well it ranks, with no claim about
  how many deaths are acceptable: **`healscore.TankLineDeaths` = 0.05** (the tanks', tank role) and
  **`RaidLineDeaths` = 0.5** (everyone else's, raid role; scaled when `-fillers` builds a raid of another size). A
  fight with no logs (a made-up profile) gets the same; `DefaultTankDeaths` and `DefaultOtherDeaths` are gone.
- The pooled logs' values (`healscore.PooledTankDeaths` 0.182, `PooledOtherDeaths` 3.364, item 2) and `-line fights`
  (2% / 5% of fights) stay as documented references only.
- A carry is "how many times real raids' damage the team takes at the line". The page's notes, its Damage carried
  help and the Method card no longer say 1.00 is the logs' deaths; they say the line is fixed for ranking and is not
  a count of deaths that are fine.

**Why these levels** (the line audit's sweep, the auditor's: every preset on the 4 bosses at each level, seeds 101
and 202, 800 fights). Per level: the
normalized score's error, the pairs of presets about even (of 10 tank, 6 raid), the rank correlation of the two
seeds' orders over the four bosses (rho) and per boss (per boss), the median carry per boss (Gharalis, Kathris,
Dusksong, Anara), and per boss the share of fights the death floor alone kills someone in against the share the
team loses someone in, at the carry (%):

| Role, line | Error | Even | rho / per boss | Median carry | Floor / team deaths |
|---|---|---|---|---|---|
| Tank 0.03 | 0.0065 | 3 | 1.00 / 0.85 | 1.08, 1.01, 1.65, 1.09 | 1.8/4.5, 2.2/2.6, 16.4/6.9, 1.0/4.1 |
| **Tank 0.05** | 0.0041 | 1 | 1.00 / 0.88 | 1.11, 1.04, 1.72, 1.16 | 2.9/4.8, 4.4/4.2, 21.9/10.8, 2.8/6.2 |
| Tank 0.1 | 0.0041 | 2 | 1.00 / 0.85 | 1.19, 1.09, 1.80, 1.27 | 9.8/8.9, 8.1/8.2, 33.8/17.8, 5.2/12.0 |
| Tank 0.18 (logs) | 0.0031 | 2 | 1.00 / 0.87 | 1.26, 1.15, 1.90, 1.37 | 17.1/16.1, 16.0/16.4, 47.6/28.0, 9.8/19.9 |
| Tank 0.3 | 0.0026 | 0 | 1.00 / 0.97 | 1.33, 1.21, 2.00, 1.47 | 28.5/27.8, 24.6/24.4, 57.6/33.8, 17.5/29.2 |
| Raid 0.1 | 0.0027 | 3 | 0.60 / 0.65 | 1.50, 1.07, 1.08, 0.91 | 0.2/9.4, 2.6/9.2, 2.6/9.5, 1.1/9.2 |
| Raid 0.2 | 0.0022 | 2 | 1.00 / 0.80 | 1.56, 1.14, 1.17, 0.97 | 0.6/17.0, 4.0/16.2, 4.9/17.1, 3.0/18.8 |
| Raid 0.35 | 0.0019 | 1 | 0.80 / 0.85 | 1.64, 1.22, 1.24, 1.03 | 1.9/26.6, 4.9/26.5, 9.2/30.5, 5.4/28.0 |
| **Raid 0.5** | 0.0015 | 1 | 1.00 / 0.95 | 1.68, 1.26, 1.29, 1.07 | 2.2/30.4, 6.5/35.2, 14.5/40.0, 7.6/36.4 |
| Raid 1 | 0.0013 | 1 | 1.00 / 0.85 | 1.79, 1.37, 1.39, 1.16 | 4.2/50.1, 13.2/54.1, 26.6/60.5, 14.4/56.2 |
| Raid 2 | 0.0009 | 1 | 1.00 / 0.90 | 1.93, 1.51, 1.52, 1.29 | 8.8/69.2, 24.2/77.1, 51.4/86.0, 27.4/82.5 |
| Raid 3.36 (logs) | 0.0010 | 0 | 1.00 / 0.85 | 2.07, 1.63, 1.65, 1.41 | 15.0/86.1, 61.3/93.0, 76.6/95.6, 40.9/93.4 |

- **Raid 0.5**: the ranking holds between the seeds (rho 1.00, 0.95 per boss), one pair of six is about even, and
  the floor is 2 to 15% of fights against the team's 30 to 40%, so the deaths are the healing's. At the logs' 3.36
  the floor was 15 to 77%: the line sat in unhealable bursts, and the score rewarded whoever lasted longest into
  them (sustain) rather than healing. Lower lines (0.1, 0.35) lose the ranking's stability.
- **Tank 0.05**: the order is the same at every level (Discipline, druid, Holy, shaman, paladin). 0.05 is the lowest
  level whose floor stays under or level with the tanks' own deaths on three bosses of four (Dusksong's floor is over
  at every level), with an error of 0.004.
- The bisection's doubling from 1 brackets these carries (1.0 to 1.8) in one or two steps, and the lattice search
  covers 1/66 to 66.

**2. One pooled raid line** (before the ruling; now a reference). The raid line was each
boss's own deaths a kill (Gharalis 1.5, Kathris 2.0, Anara 4.67, Dusksong 4.83 net of Ruination), from 4 to 6 kills a
boss: too few to tell a boss's real deaths from its luck, and the boss with the most deaths got the most lenient
line. It was pooled over the scored bosses as the tank line was: 74 deaths in 22 kills, 3.364 a fight (each boss's
deaths a kill times its kills, rounded, summed, over all the kills; Dusksong's net of Ruination's 11). Both pooled
lines are built from an explicit list, `healscore.ScoredBosses` (tankheal.py's BOSSES), and fail when a scored file
has no logs, so a boss file added beside them can't move the line. `TestPooledLines` checks 74/22 and 4/22.

**3. The slope from a wider secant.** The carry's error is each fight's failure at the carry over the failure's slope
(`healscore.Influence`). The slope came from the search's last bracket, 1/32 of a doubling wide (about 3%), whose two
failures are each noisy, so the slope (and the error) was too. It now comes from two sims at K x 0.95 and K x 1.05 on
the same fights (`healscore.SecantAround`, `SecantStep`). Over 4 seeds the per-boss carry error matches the carries'
spread (ratio 0.96). The secant's elasticity, d ln(deaths) / d ln(scale), is the **Slope** column (healbench, the
page's Slope at the score): at the fixed lines 11.8 to 13.5 for tank healers, 8.5 to 9.9 for raid healers. Steep is a cliff (the team runs
out of mana and loses many at once), gentle is spikes.

**4. Scares at the carry**, a diagnostic: the scares a fight of the role's side (the tanks' in the tank role, the
raid's otherwise) in the sim at the carry. At the fixed lines tank healers 0.39 to 0.47 a fight, raid healers 2.1 to
2.2.

**5. The safe carry.** The damage at which 2% of fights have a death in the role (a tank's in the tank role,
anyone's otherwise; `healscore.SafeShare`): how far the team is from deathless, which the user cares about. It is
shown, not scored (healbench `-safe`, on by default; tankheal's `safeCarry`, the page's Safe column). Its search is
the lattice walk (`healscore.LatticeSearch`, scales 1.1^j) started where the carry's own sims put it, so it costs 2
or 3 sims a preset; its error is the carry's, from the bracket's two sims (at 400 fights 2% is 8 fights, so it is
coarse: ±0.01 to ±0.10). Tank healers 1.14 to 1.21, raid healers 0.99 to 1.02 (Anara 0.75 to 0.80: its raid
loses someone in 2% of fights below the logs' damage). On Anara at the logs' lines every tank healer's was 1.10: the
deaths no healing stops (the death floor) reach 2% of fights near there, so there it measures the boss more than the
healer.

**6. A seed window per boss.** Every boss ran on the same seed, so fight i of each saw the same rolls and the four
bosses' carries moved together. Measured over 4 seeds of the 9 presets on the 4 bosses at 400 fights, the four-boss
mean spread 1.16 times the error the bosses' errors give as independent (1.11 for tank healers,
1.31 for raid healers), each boss's own error held (0.96). bench_races.py's bootstrap, which resampled each
boss apart, put the raid heal side's four-boss error 1.14 to 1.21 times too low against one resample matrix shared
by the bosses (the tank side 0.99 to 1.06). Rather than a factor, each boss now runs on its own window of the seed
(`healscore.Fight.SeedOffset`: `tankscore.BossSlot` of the file's name times `BossStride`, the tank bench's
`tankscore.BossSeed`), the same for every preset on it, so presets still pair and the bosses are independent. That
holds in healbench, tankheal's heal runs, rotopt's healer objective and bench_races.py's heal vectors (its
`-first-seed` gets the same offset). heal_agg's factors are gone, and bench_races resamples each boss apart on both
sides. Over 3 seeds with a window per boss (at the logs' lines, before item 1's levels), the four-boss mean spread 0.94 times
its independent error (0.97 tank, 0.84 raid), each boss's own 0.93: the factor is 1.

**7. The normalized error counts the median's own luck.** The normalized carry is the carry over the role's median on
the boss, and the median is a preset's carry with its own luck. Its error is now the paired error to the median's
preset (`tankheal.heal_norm_se`): with an even count, the paired error to the mean of the two middle presets,
Var(c - (a + b)/2) = PSE(c, a)²/2 + PSE(c, b)²/2 - PSE(a, b)²/4; the median preset itself has none on that boss.

**8. The paired errors run a little high.** Over the 4 shared seeds the spread of two presets' carry gap was 0.71
times its paired error on a boss and 0.78 over the four; over the 3 seeds with a window per boss, 0.87 and 0.97. The
normalized carry's error (7) runs higher: 0.66 of it per boss and 0.81 over the four. So "about even" calls are conservative, if
anything. Not changed: open decision 8.

**9. Bugs fixed.**

- `-role both -line fights`: Failure took the larger of the tanks' and the others' shares over their lines, but each
  fights' failures (FightFailures, the error's input) didn't average to it. Each fight's failure is now its death on
  the binding line, so their mean is Failure's.
- A boss's unhealable kills (`killedBy`, Dusksong's Ruination) were dropped silently when the pull file was missing,
  lacked the boss or had another count of fights than the boss file; each is an error now (`TestUnhealableKillsNeedTheirPull`).
- tankheal's `race_rows`: a preset with no race sim of its own race moved its other races by 0 in silence; it warns
  and flags every row (`raceUnanchored`). A race with no paired error from the race sims got 0 for it; it warns and
  flags the row (`pseMissing`).

**The smoke** (healbench at the fixed lines, 0.05 and 0.5, every preset in its role, the 4 bosses, 400 fights a sim,
seed 101, a window per boss, the bisection with the safe carry). Normalized mean (± its error), carry (± its error),
and the means over the bosses of Slope, Scares and Safe, and the worst boss by the normalized carry:

| Tank healer | Normalized | Carry | Slope | Scares | Safe | Worst boss |
|---|---|---|---|---|---|---|
| Discipline priest | 1.017 ± 0.012 | 1.290 ± 0.012 | 13.5 | 0.39 | 1.21 | Dusksong 1.003 |
| Holy priest | 1.006 ± 0.009 | 1.281 ± 0.010 | 12.8 | 0.46 | 1.19 | Anara 0.993 |
| Restoration druid | 1.003 ± 0.007 | 1.274 ± 0.012 | 12.9 | 0.44 | 1.20 | Dusksong 0.998 |
| Restoration shaman | 0.974 ± 0.008 | 1.240 ± 0.011 | 13.4 | 0.41 | 1.15 | Gharalis 0.911 |
| Holy paladin | 0.974 ± 0.011 | 1.231 ± 0.012 | 11.8 | 0.47 | 1.14 | Dusksong 0.936 |

| Raid healer | Normalized | Carry | Slope | Scares | Safe | Worst boss |
|---|---|---|---|---|---|---|
| Restoration druid | 1.008 ± 0.003 | 1.337 ± 0.008 | 8.5 | 2.12 | 1.02 | Dusksong 1.002 |
| Holy priest | 1.005 ± 0.003 | 1.331 ± 0.007 | 9.5 | 2.16 | 1.01 | Gharalis 1.000 |
| Restoration shaman | 0.995 ± 0.002 | 1.319 ± 0.008 | 9.1 | 2.12 | 0.99 | Anara 0.989 |
| Holy paladin | 0.990 ± 0.003 | 1.310 ± 0.007 | 9.9 | 2.14 | 1.01 | Gharalis 0.985 |

Carries per boss: tank healers Gharalis 1.04 to 1.16, Kathris 1.05 to 1.09, Dusksong 1.59 to 1.74, Anara 1.14 to
1.20; raid healers Gharalis 1.65 to 1.71, Kathris 1.25 to 1.28, Dusksong 1.28 to 1.29, Anara 1.05 to 1.08. No carry
was capped.

**What moved.** At the logs' lines (seed 101, the same code otherwise) the tank order was Discipline 1.029, Holy
1.005, druid 1.003, shaman 0.981, paladin 0.980, and the raid order druid 1.016, shaman 1.001, Holy priest 0.996,
paladin 0.994. At the fixed lines the tank order holds, but Discipline's lead shrinks to about even with Holy and the
druid (gaps 0.011 and 0.014, paired errors 0.010 and 0.011; the error grows, since 0.05 deaths a fight is a few
fights' deaths at 400 fights), and the shaman and the paladin are level. On the raid side the Holy priest moves from
third to second, about even with the druid (0.003, 0.005), and the shaman and the paladin are about even (0.006,
0.004): at the logs' 3.36 the line sat in bursts no healing stops, where the shaman's and the druid's sustain counted
most (item 1). The tank side's error at 400 fights is about 2.5 times the raid side's; the report's 1,000 fights
bring it to about 0.005 to 0.007.

## A cheaper bench (2026-12-14)

The user asked for a cheaper healer bench, each change A/B'd against the bench of the day: every preset in its role,
the 4 bosses, 400 fights, seed 101, at the fixed lines. A change passes when every preset's carry and normalized carry
stay within about 2 errors and the ranking moves only within pairs that are about even. Time is CPU seconds (user +
sys) for the whole role, so other sessions' load on the machine counts less; the base, the bisection with the safe
carry, took 1,831 s for the tank role and 1,485 s for the raid role.

**A profile first** (`healbench -cpuprofile`, one boss a role): about 60% of the time is the rotations' checks
(`APLRotation.DoNextAction`). A player with nothing to do looks again every 50 ms, and the raid's 13 idle fillers and
the stand-ins do that for the whole kill. In the raid role, finding the most hurt target (`pickHealTarget`,
`seenMissingWith`) is another 30%.

| Change | Tank role | Raid role | Largest change (errors) | Ranking | Shipped |
|---|---|---|---|---|---|
| Lattice search, cold (no start) | 1.76x | 2.07x | 1.7 | within even pairs | yes, the default |
| Lattice search, warm (last run's carries) | 2.31x | 2.57x | 1.7 | within even pairs | yes, the report's runs |
| No fillers in the tank role | 2.02x | - | 0.7 | within even pairs | yes |
| Idle fillers don't wake up | 1.20x to 1.50x (with fillers) | 1.47x to 1.50x | 0 (the same carries) | the same | yes |
| The safe carry's start from the carry's sims, the row's sim reused | 1.31x (Kathris) | 1.62x (Kathris; 16 to 12 sims a preset) | 0 (the same values) | the same | yes |
| Stand-ins on trimmed rotations | 1.31x | 1.18x | 3.7 | moves | no |
| **All shipped, cold** | **4.83x** | **3.50x** | 1.5 | within even pairs | |
| **All shipped, warm** | **7.48x** | **4.92x** | 1.5 | within even pairs | |

- **The lattice search** (`healbench -search lattice`, now the default; `-search bisect` keeps the old one). It sims
  only the scales 1.1^j, walking from a start to the two that bracket the line, and reads the carry between them on a
  power law (`healscore.LatticeSearch`, `InterpolateLog`). The bracket is 10% wide, the same span the secant had, so
  its two sims give the slope, the error and the scares at the carry with no sim at the carry. The start is the carry
  a run before found for the same preset, boss and bench (`-carry-cache`; tankheal.py keeps it in
  `~/.cache/forever-sim/healbench_carries.json`), else a coarse search on a quarter of the fights. A good start costs
  two sims a preset, against the bisection's ten. The carries come out about 0.3% higher (the power law reads the
  curve better than a straight line over the bisection's last 3%), every preset alike, so the normalized carry
  doesn't move.
- **No fillers in the tank role** (`healscore.Bench.Fillers`). What they did: nothing hits them in the tank role, an
  idle mage casts nothing and gives the healers no buff (Arcane Intellect is among every team's buffs), and Prayer of
  Mending only jumps to the hurt. They were kept for its jumps (2026-11-04), which never reach an unhurt filler.
  `-fillers` puts them back.
- **Idle fillers don't wake up** (core's `APLRotation.DoNextAction`): in a healing fight (`TrackHealth`) an empty
  rotation no longer looks for something to do every 50 ms. Carries, deaths and errors are the same; mana left moves
  by a point or two (when the healers' mana is settled). Only in healing fights: elsewhere the empty rotations of tests
  drive what they check (a swing's extra attacks, a cast's mana), and the leveling session and the replay hear every
  idle check.
- **The safe carry's start**: when no carry sim was under 2% of fights with a death, its search started a third below
  the lowest scale and walked up 10% at a time (4 sims); it now starts where the power law through the two lowest
  sims puts it, and reuses any sim on the lattice. The table's row at x1 is reused by the carry search too.
- **Rejected: stand-ins on trimmed rotations** (the middle ground before a virtual healer: the stand-ins' rotations cut
  to their main heals). It saved 18 to 31%, but the carries fell 0.03 to 0.05 in the tank role (up to 3.7 errors)
  and the raid Holy priest lost 1.5 errors against the others: the stand-ins heal differently, so the presets' work
  around them changes. **Not built: virtual stand-ins.** A stand-in that heals from a fitted profile (throughput over
  time, mana, Mana Tide, heals in flight, reaction, most-hurt targeting, their buffs) would have to match the real
  presets better than the trimmed rotations did, which already move the ranking; the real presets stay. What's left
  of their cost is the rotations' checks; letting a healer sleep until someone is hurt is an engine change for
  another day.
- **Fewer fights early**: the cold lattice's coarse search on a quarter of the fights gives the start; the carry and
  its error come from the full fights at the bracket, so nothing is lost.

## Raid damage from the logs (2026-11-02)

The seven Classic boss files (`tools/encounters/classic` since 2026-12-13, shared with the tank sim) have their
raid side from Warcraft Logs: the boss's damage on the players who aren't tanks as `raidDamage` events with `who`
NotTanks, and what real raids had in `raidHealing`. The tank sim scored on the Anniversary realms' set (the user's
ruling to the tank session), so that's the one benched here; Season of Discovery's is in
`tools/encounters/classic/sod/`.
How they're mined and written: `tools/warcraftlogs/wclcli.py raid` (`wclraid.py`) and
`tools/encounters/raid_from_logs.py`, README in both folders.

- **The tanks** in a log are the players the bosses swung at (5% or more of the swings) and the players who
  tanked an add (30% or more of its swings: Golemagg's two Core Rager tanks, Broodlord's whelps). The rest are
  the non-tanks, and their damage taken is the raid side. The players' own damage (runes, sapper charges,
  Hellfire, Seal of Martyrdom) is left out.
- **An event** is an ability with 2% or more of the non-tanks' damage in 10% or more of the kills: its
  unmitigated hit, the share of the non-tanks a cast hits (the new `RaidDamageEvent.share`, so the file fits a
  10, 20 or 40 player raid), a DoT's ticks, and the rate that lands the logs' damage a second on each non-tank
  after its first cast. Every file's events land what the logs did, within 0.1 a second.
- **`healbench -role raid` and `both`** run the logs' median kill (Onyxia 137 s, Chromaggus 115 s), since the
  file's `duration` is the main tank's time on the boss.

What the raids had (Anniversary, 21 to 30 kills a boss; effective healing a second, the healers' HPS with
overheal; Warcraft Logs' healer role):

| Boss | Raid | Tanks | Healers | HPS each | Raid HPS | On tanks | On the rest | Each non-tank's DTPS | Deaths a kill (others / tanks) | Kill |
|---|---|---|---|---|---|---|---|---|---|---|
| Magmadar | 40 | 1 | 11 | 328 | 1,760 | 599 | 1,058 | 23.6 | 0 / 0 | 54 s |
| Golemagg | 40 | 3 | 11 | 401 | 2,069 | 1,539 | 496 | 11.9 | 0 / 0 | 56 s |
| Ragnaros | 40 | 2 | 11 | 322 | 2,737 | 821 | 1,823 | 47.5 | 0.07 / 0.04 | 97 s |
| Onyxia | 40 | 3 | 11 | 182 | 1,335 | 399 | 895 | 22.6 | 0.05 / 0 | 137 s |
| Broodlord | 40 | 4 | 11 | 439 | 2,071 | 869 | 1,109 | 29.0 | 0 / 0 | 44 s |
| Vaelastrasz | 40 | 1 | 11 | 790 | 4,900 | 1,187 | 3,608 | 106.9 | 0 / 0 | 31 s |
| Chromaggus | 40 | 1 | 11 | 267 | 1,171 | 724 | 417 | 8.6 | 0.05 / 0 | 115 s |

Season of Discovery's Normal raids are 17 to 24 players with 4 or 5 healers, each non-tank taking 43 to 237 a
second (two to four times the Anniversary realms'), and up to 2.5 deaths a kill.

**The bench against them** (the bench's shaman, 1,000 iterations; `raid` is 2 healers and 7 Frost mages,
`both` adds the tank, and 3 healers is the logs' 11 to 40):

| Boss | raid: carry, deaths at ×1 | both: carry, deaths (tank / other) | both, 3 healers |
|---|---|---|---|
| Magmadar | 1.54, 0% | 1.20, 0% / 0.2% | 1.46 |
| Golemagg | 1.92, 0% | 1.35, 0% / 0% | 1.69 |
| Ragnaros | 1.20, 1.1% | 0.52, 98% / 97% | 0.56 |
| Onyxia | **0.67, 56%** | 0.63, 10% / 82% | 0.71 |
| Broodlord | **0.80, 20%** | 0.68, 48% / 61% | 0.74 |
| Vaelastrasz | 1.07, 3% | 0.57, 99% / 98% | 0.62 |
| Chromaggus | 0.93, 8% | 0.82, 17% / 30% | 0.91 |

- **`both` doesn't compare with the logs as it stands.** The tank's damage doesn't shrink with the raid: a
  10-player bench raid puts 2 or 3 healers on a tank that 40-player raids gave 6 to 8 (the tank session's
  `healing.healers`). Ragnaros and Vaelastrasz kill the tank whatever the raid healers do. The check against the
  logs is per role: `tank` at the file's tank healers, `raid` at the logs' raid healers a non-tank.
- **`raid` carries 1 or more on four bosses**, as the logs' deathless kills say it should. Onyxia, Broodlord and
  Chromaggus fall short with mana to spare (6,458, 7,145 and 7,441 left), so it's spikes, not throughput:
  Broodlord's Blast Wave (2,678 to 3,336 Fire on half the raid at once), Onyxia's Flame Breath and Fireballs on
  a Frost mage's health. A 40-player raid answers a spike with any of its 11 healers; the bench's 2 at the same
  ratio react slower. The death floor is under 2% on all three, so a heal could have saved them.
- Not yet in the files: the logs' cast timing and phases (each event is at random times after its first cast),
  players' fire resistance gear and self-saves (the logs' damage is after them; the sim's mages take it
  unmitigated by gear), and who stands where (each cast hits random non-tanks).

## H2: the Restoration shaman (2026-11-02)

**The spec is registered** (`sim/shaman/restoration`): a shaman agent with no auto attacks and the shaman
imbue option of the other specs, in place of the old wowsims package (`_restoration`, never built). Its
heals, Water Shield, Mana Spring Totem (its party, `totem_receivers.go`) and Mana Tide Totem (its party, the
5 min cooldown) were already the shaman's. `tools/healbench`'s requests are the spec now: the bench ran the
same numbers on it as on the Elemental agent it used before. `TestHealingFightRestorationManaTools` checks
the mana tools are cast and reach the party.

**Two rotations, one per role** (`ui/restoration_shaman/apls`, the bench's `shaman_restoration.json` and
`shaman_restoration_raid.json`). Both put Water Shield up at -3 s and Mana Spring Totem at -1.5 s, cast
Lesser Healing Wave at whoever in the assignment is under 35% health, Mana Tide Totem at 35% mana and Mana
Spring again after it, and bind at most 4 ranks of a heal.

- **Tank healer:** Riptide on the tank whenever it's off, Healing Wave 10, 8 and 6 at the tank, Chain Heal 3,
  2 and 1 at the most hurt. Water Shield goes back up as soon as its globes are spent (a tank healer is seldom
  hit; its globes go on its heals' crits).
- **Raid healer:** Riptide at the most hurt when it fits, Chain Heal 3, 2 and 1 at the most hurt, Healing Wave
  10 and 8 for one big hole. Raid damage spends Water Shield's globes every few hits, and a recast is a global
  cooldown, so it goes back up only below 60% mana (0.899 against 0.874 recasting at once on the raid profile,
  1.140 against 1.056 on Vaelastrasz, 0.865 against 0.843 at 300 s).
- Mana Tide at 20, 35, 50 and 70% mana carried the same within the bench's ±0.01 at 120, 180 and 300 s on
  Onyxia's tank side; 90% was 0.01 to 0.02 behind.

Against the bench's earlier rotation (the same heals, no mana tools; 1,000 iterations; the tank role at each
file's tank time, the raid role at the logs' median kill, 2 healers and 7 Frost mages):

| Boss | tank: old → tank healer | raid: old → raid healer |
|---|---|---|
| Magmadar | 1.548 → 1.518 | 1.539 → 1.583 |
| Golemagg | 1.462 → 1.402 | 1.913 → 1.990 |
| Ragnaros | 0.458 → 0.459 | 1.197 → 1.230 |
| Onyxia | 1.031 → 1.031 | 0.672 → 0.695 |
| Broodlord | 0.656 → 0.643 | 0.796 → 0.844 |
| Vaelastrasz | 0.661 → 0.659 | 1.066 → 1.140 |
| Chromaggus | 0.778 → 0.764 | 0.928 → 0.990 |
| Onyxia's tank side at 180 s / 300 s | 0.836 → 0.959 / 0.677 → 0.830 | |

- **The raid healer carries more on every boss.** Its overheal is 21 to 56% against the old rotation's 10 to
  25%: Riptide's HoT and Chain Heal's jumps land on players who are full again.
- **The tank healer is a long-fight rotation.** At the files' tank times (17 to 71 s, the main tank's stint)
  mana never runs short, and Water Shield, Mana Spring and Mana Tide only cost globals: up to 0.06 behind
  (Golemagg). From 180 s it carries a good deal more, since the old rotation runs dry at 178 s on Onyxia.
- **Gear** (2026-11-03, the user's ruling "yes, healer synthetic gear", standards 35): the Restoration
  synthetic set (`tools/database/forever_synthetic_items_shaman_restoration.go`) on a healer row of
  `orchestration/gear_targets.md` taken from two Wowhead Restoration shaman BiS lists (WoW Forever Phase 1 and
  Classic pre-raid; wowsims/sod has none for healers): Stamina 10.8, Intellect 17.5, Spirit 10, spell power
  22.2, healing on top of it 27.1, crit 7.0, MP5 5.4, no hit. Against the Elemental set that stood in before,
  it heals 13 to 18% more per mana, carries the same or more on 8 of the 14 boss and role rows (Golemagg's
  raid side 2.083 against 1.990, Vaelastrasz's 1.199 against 1.140), and up to 0.025 less on the short spiky
  tank fights (Broodlord 0.618 against 0.643): 63 crit rating against 100, and bigger heals overheal more.
  Onyxia's tank side at 300 s carries 0.954 against 0.830. Smaller Healing Wave ranks did worse on it.
- The talents are the bench's (31 Restoration to Riptide, Ancestral Knowledge, Mental Dexterity and
  Shamanistic Focus), not searched: `tools/rotopt` scores DPS.
- The UI presets (builds, rotations, talents, consumes, a raid sim preset) are in; the spec stays unlaunched.

## H3: the other healers (2026-11-04)

One worker a class (brief `orchestration/brief_healers.md`), each with its own doc: [healing_priest.md](healing_priest.md),
[healing_paladin.md](healing_paladin.md), [healing_druid.md](healing_druid.md) and, for the shaman's audit and
tests, [healing_shaman.md](healing_shaman.md). Each audited every heal and healing talent against client 70753
and the November 2 notes (standards 37: a notes-only value is gated under Forever and listed in the class's
`orchestration/round_70753/<class>.md`), has a test per heal and talent, a synthetic set on the Healers rows of
`orchestration/gear_targets.md` (ids 990301-990314 paladin, 990401-990413 druid, 990501-990514 priest), a tank healer and a raid
healer preset (the priest a Discipline tank healer too) and healbench requests. The UI pages stay unlaunched.

- **Priest** (`sim/priest/healing`): Binding Heal removed and Holy Binding in its slot, a Power Word: Shield is
  replaced only by an equal or higher rank (both notes-only). The **absorb pipeline** is in core
  (`sim/core/absorb.go`): a shield takes its share off a hit as the last step of
  `ApplyPostOutcomeDamageModifiers`, so the tank score and everything after see the post-absorb hit; what it
  absorbs is its caster's effective healing, what it never uses healing and overheal (Open decisions 2, the
  default). Power Infusion boosts healing, and a HoT's snapshot takes the healing multipliers, not the damage
  ones.
- **Holy paladin** (`sim/paladin/holy`): every Holy healing line of the notes is in client 70753 (Oath of
  Light, Boundless Light, Holy Power on crit healing, Light's Vigil friendly only, Divine Precision 2). Both
  presets cast Holy Light 9 and 8 only above 50% mana.
- **Restoration druid** (`sim/druid/restoration`): every druid line of the notes is in client 70753 (Bloom,
  Wild Growth's 3 s cast and Naturalist, Swiftmend on our own HoT, Gift of the Earthmother gone, Reflection and
  Subtlety swapped). Innervate on oneself follows the Read Leyline rule. Its one core change, `GetAPLDot` reading
  a HoT on the APL's heal target (`HealthUnit()`), moves the shaman's raid preset by 0.000 on all 7 files.
- **Restoration shaman**: Riptide on the notes (no instant heal, 12 s, 147/180/231 mana; notes-only, the client
  still has the old one), three ranks; the talents on the new tree (`-035-...`); the tank healer adds Lesser
  Healing Wave 6 and 5 above 50% mana and Nature's Swiftness under 50% health (tank mean carry 0.935 to
  1.072); the raid healer loses about 0.07 to the notes' Riptide (1.183 to 1.123).
- **Downranking** is the engine's for every heal now (b57f5cc0a, the user's ruling). On the presets it moved
  nothing: the ranks they cast keep full value at 60 (priest, paladin and shaman measured; the druid's raid
  preset 0, its tank preset tuned with the rule binds ranks the rule favours, up to +0.075 against the same
  rotation at full coefficients).

Carry, 1,000 iterations, each file at its own length (tools/healbench), all nine presets on one build of master
43a70ec18. This is the re-bench after the 2026-11-04 audit fixes (Swiftmend keeps its HoT, the paladin, shaman,
druid and priest heal gate retunes, Vestments of Conviction on Prayer of Mending, the priest's Meditation fix,
with the raid damage share, school crit on direct heals and the health clamp under them) and the tank bench's
change of that day (tanks face the boss: parries, blocks, parry haste):

| Boss | Tank: shaman | Holy priest | Disc priest | Paladin | Druid | Raid: shaman | Holy priest | Paladin | Druid |
|---|---|---|---|---|---|---|---|---|---|
| Onyxia | 1.346 | 1.379 | 1.378 | 1.257 | 1.327 | 0.919 | 0.978 | 0.984 | 0.997 |
| Broodlord | 0.974 | 0.930 | 0.971 | 0.895 | 0.875 | 0.902 | 0.901 | 0.905 | 0.920 |
| Chromaggus | 0.969 | 0.955 | 0.866 | 0.911 | 1.029 | 1.090 | 1.070 | 1.081 | 1.109 |
| Golemagg | 1.915 | 1.969 | 1.991 | 1.911 | 1.904 | 2.662 | 2.597 | 2.699 | 2.660 |
| Magmadar | 2.019 | 2.104 | 2.101 | 1.875 | 2.030 | 1.809 | 2.054 | 1.918 | 2.002 |
| Ragnaros | 0.577 | 0.592 | 0.596 | 0.572 | 0.627 | 1.235 | 1.308 | 1.301 | 1.270 |
| Vaelastrasz | 0.894 | 0.906 | 0.927 | 0.812 | 0.852 | 1.152 | 1.152 | 1.002 | 1.102 |
| Mean | 1.242 | 1.262 | 1.261 | 1.176 | 1.235 | 1.396 | 1.437 | 1.413 | 1.437 |

Before these fixes (the shaman's and druid's columns then on master 41aa10700) the table's tank means were
1.096, 1.231, 1.152, 1.024 and 1.045 and its raid means 1.162, 1.236, 1.189 and 1.207, in the same order. The
raid columns match the class docs' to the third decimal. The shaman's, paladin's and druid's tank columns are
0.10 to 0.13 above their docs' (1.134, 1.043, 1.140), which were benched before the tank bench's change; the
priest's were benched after it and match. The tank healers are now within 0.09 of each other: Holy and
Discipline lead the mean by 0.02, the shaman is ahead of both on Broodlord and Chromaggus and the druid on
Chromaggus and Ragnaros, and the paladin is last on the mean, by 0.06. On the raid the Holy priest and the druid
tie and the shaman (no instant heal on the notes' Riptide) is last.

## Consumables (2026-11-12)

Every healer preset takes the consumables that score best on its own objective, the mean damage carried over
the 7 boss files in its role (healbench `-carry`, paired seeds), under the rules every spec has (standards 8a,
10, 11): phase 1 sources only, one +2% crit elixir, one elixir per slot (healer_gear-20261112-1 to -3).

| Preset | Food | Oil | Flask |
|---|---|---|---|
| Restoration druid, tank and raid | Wicked Smoothie (20 Spirit) | Wizard Oil | Supreme Power |
| Restoration shaman, tank and raid | Runn Tum Tuber Surprise (15 Intellect) | Wizard Oil | Supreme Power |
| Holy paladin, tank / raid | Runn Tum Tuber Surprise | Wizard Oil / Lesser Mana Oil | Supreme Power |
| Holy priest, tank / raid | Runn Tum Tuber Surprise | Lesser Mana Oil / Wizard Oil | Supreme Power |
| Discipline priest (tank) | Runn Tum Tuber Surprise | Wizard Oil | Supreme Power |

All of them keep Greater Mageblood (20 MP5), Greater Intellect (25), Sages (25 Spirit, the one crit elixir),
Cerebral Cortex Compound, the Major Mana Potion and the Demonic Rune, and now take **Greater Cleric's Elixir**
(+40 healing, Alchemy 195, a Forever faction vendor) where they had the Greater Arcane Elixir, whose spell damage
heals nothing (`Spell.HealingPower` reads spell power and healing only). The sim gives each stat its own elixir
slot and the client carries no battle / guardian categories, so Cleric's stacks with Mageblood, Intellect and
Sages as the Arcane Elixir did. The UI gives the builds that differ from their class's default their own
consumables (the paladin's raid healer, the Holy tank healer).

- **Food**: Lobster Stew's 28 spell damage heals nothing either. Sage's Tea (+44 healing) would be best, but its
  recipe (249884), and those of Sunny and Triage Tea, list no source on Wowhead's Forever pages (checked
  2026-11-12), so they are out until one is known; Prehistoric Pulled Raptor (20 Intellect) the same. The legal
  ones are within 0.5% of each other (tank, 1,000 iterations, against no food): Wicked Smoothie druid +0.24%,
  Holy +0.18%, Discipline -0.15%; Runn Tum Tuber Surprise (Dire Maul) Holy +0.44%, Discipline +0.29%, druid +0.12%;
  Root Tea (11 healing) +0.06% or less. Each class takes its best on the screen. Kreeg's Stout Beatdown
  (+25 Spirit, -5 Intellect) is -0.30% to +0.17%, not taken.
- **Oil**: Brilliant Mana Oil and Brilliant Wizard Oil are out: both formulas (20757, 20756) are sold only by
  Rin'wosho, the Zandalar vendor, which the consumables pass rules out as raid-only, as with the Mageblood Potion.
  Of the legal oils, Wizard Oil (Forever: 24 spell power and 24 healing) against Lesser Mana Oil (20 healing,
  10 MP5), tank 2,000 and raid 1,000 iterations, seeds 101 / 202, Lesser Mana Oil's change: druid tank -0.15% /
  -0.17%, raid 0.00% / -0.23%; shaman tank -0.37% / -0.40%, raid -0.31% / -0.28%; paladin tank -0.35% / -0.17%,
  raid **+0.34% / +0.40%**; Holy tank **+0.15% / +0.10%**, raid +0.05% / -0.18%; Discipline -0.18% / -0.15%.
  Before the ruling the Brilliant Wizard Oil beat the Brilliant Mana Oil by 0.3% to 1.7% except the Holy raid
  healer (-0.4%).
- **Flask**: Supreme Power (+150 spell power) against Distilled Wisdom (+2,000 mana). Distilled Wisdom loses the
  mean everywhere: screen (tank 1,000, raid 500) druid -0.15% / -0.29%, shaman -2.36% / +0.12%, paladin -1.39% /
  -1.21%, Holy -1.12% / -0.45%, Discipline -0.50%; the close ones again on the final consumables, seeds 101 / 202:
  druid tank -0.46% / -0.49%, raid -0.08% / -0.40%; shaman raid -0.50% / -0.58%; Holy raid -0.09% / -0.55%;
  Discipline -0.56% / -0.52%. It wins one fight: Chromaggus, the mana-starved one, by 0.075 carry for both priests
  in the tank role, and Broodlord for Discipline (+0.02), but loses Golemagg and Magmadar by
  0.04 to 0.07.
- **Potion**: the Major Mana Potion. The Major Spellblasting Potion's 47 is spell damage, which heals nothing.

Whole requests, before (Arcane Elixir, Lobster Stew, Brilliant Mana Oil) and after, 1,000 iterations, seed 101,
mean carry of the 7 files: tank druid 1.237 → 1.242, shaman 1.248 → 1.257, paladin 1.149 → 1.152, Holy 1.263 →
1.278, Discipline 1.261 → 1.272; raid druid 1.419 → 1.414 (the Brilliant Mana Oil's 15 MP5 lost to the phase 1
ruling outweighs the rest), shaman 1.389 → 1.392, paladin 1.394 → 1.400, Holy 1.440 → 1.440. The ranking in
each role is unchanged.

Raid presets re-tuned 2026-11-12 (seed 101, same bench): the Holy priest takes Twilight Focus 3 for Inspiration 3,
1.440 → 1.461 (healer_fairness-20261112-1), and the paladin drops Holy Light and Divine Favor for Flash of Light 6
and 4 at 0.7x, 1.400 → 1.430 (healer_fairness-20261104-5; docs/healing_paladin.md). Raid order: Holy priest 1.461,
paladin 1.430, druid 1.414, shaman 1.412. The tank presets are unchanged. Enchants: the presets' head (Lesser
Arcanum of Voracity, Intellect), legs, chest and feet (Mystic Rugged Armor Kit) stay; Spirit or Rumination on the
head, Voracity on the legs, Greater Stats on the chest and a kit on the bare hands moved no mean past 0.006.

## The rotopt objective (2026-11-25)

The gear search (`tools/rotopt -gear-search`) can score a healer by the score the Tanking and Healing report
publishes, the damage carried. `-heal-roles tank`, `raid` or `tank,raid` turns it on, with one slot per role and
boss (`-heal-encounter`, the 4 Hyjal boss files by default since 2026-12-13) in place of the fight lengths. A set's score is
the mean carry over the slots times one multiplier, the same for every healing spec, and with both roles each role
weighs half. The multiplier is `pointsPerCarry` in `tools/rotopt/heal_scale.json`, frozen on 2026-12-31 so a priest in
Phase 1 BiS scores about 1000 to 1200 and a gain reads like DPS: +1 is tiny, +50 is about 4%. Scores written down
before that day (lists, notes, commits) were 100 times the carry. healbench and its carry cache keep the raw carry;
the DPS Report scales it (`tools/dps_report/score_scale.py`: presets, races, racials, errors and `adaptive.py`'s luck
goals, so the fight counts stay the same). Report data simmed before 2027-01-01 holds the raw carry, and its page shows
it as ×.
The bench is healbench's, moved into `tools/healscore`: the same raid (`-heal-tank`, `-heal-filler`, their
defaults), healers, fight lengths and seed (`-heal-seed 101`). The tank slots sim the setup's player with its
rotation. The raid slots sim the raid preset's player (`-heal-raid-settings`, the `_raid` request: its talents,
rotation, consumes and buffs) in the gear under test. The setup's rotation knobs reach only the tank slots,
so the healer objective is for the gear search.

A full carry is about 10 sims, too slow to score every candidate. So the first set scored, the starting set,
gets the full carry k on each slot (at `-heal-ref-iters`, 1000 by default) and the slope s of the failure f
(deaths over their line) between the two closest scales the carry simmed. Every set after is one sim per slot
at k, on the same seed, and its carry is the linear estimate k + (1 - f)/s. When f is under 0.3 or over 3 (no
deaths, or far past the line) the slope can't be trusted that far, and the slot brackets the line from k
instead: steps of 10% until f crosses 1, two bisections and the interpolation, as the full carry does. The
error is the error of the mean of the fights' failures (each fight's deaths over the line since 2026-12-13, [The
score](#the-score-2026-12-13); the binomial error of the share of fights failed before), over the slope. Two sets pair
fight by fight on the same seed, so the noise a gain is tested against is the error of the difference in the fights'
failures. Since 2026-12-13 the slots sim the player as one healer of the bench's mixed team (the stand-ins of
`healscore.DefaultStandIns`), over the whole kill, on the deaths line.

The uses count inside the fights, so the objective wants `-use-dur 0` (`-use-aoe-targets 0`), and refuses a
`-use-dur` above 0. That leaves out `-gear-rank-cooldowns` and `-gear-effects-out`, which need it. The boss
files are the fight, so a condition (vs Undead and the like) can't reach it, and `-gear-rank-conditions` is
skipped.

## The reach of the heals that jump (2026-12-21)

The engine has no positions, so an encounter says how close its raid stands: `Encounter.reach`, the share of the
other players within 12.5, 20 and 30 yards of a player. A jump draws who it can reach from that share, each other
player at random with the share's chance (`core.Simulation.InReach`, `sim/core/heal_targets.go`). Unset, the share is 1
and everyone is in reach, with no random draw, so files without it play as before. Source [logs: Forever]: HR7
(orchestration/tankheal_logs_plan/findings/HR7.md), the positions of everyone healed within a second of each other,
every 2 s over 40 kills. They lean high, since a player only has a position when healed, and the healed stand
near the tank and the melee.

| Boss | 12.5 yd | 20 yd | 30 yd |
|---|---|---|---|
| Gharalis the Abyssal | 0.24 | 0.41 | 0.65 |
| Kathris the Haunted | 0.47 | 0.73 | 0.95 |
| Sylvestris Dusksong | 0.21 | 0.42 | 0.73 |
| Anara Chillwind | 0.50 | 0.72 | 0.92 |

- **Chain Heal** (`sim/shaman/healing.go`) jumps to the most hurt player within 12.5 yd of the one it jumps from,
  or one at full health there when nobody in reach is hurt (target type 45; the logs: 77% of jumps took the largest
  deficit in reach, 14% went to a full player). It isn't held to the party: 13% of the logs' jumps from the shaman's
  own party left it.
- **Prayer of Mending** (`sim/priest/healing.go`) jumps to the alive player with no Prayer of Mending missing the most
  health within 20 yd, at random among equals (81% in the logs, a random pick would give 26%). The charge lands 232
  ms after the heal (the median flight), and its heal is fixed at the cast (373 of 403 casts healed the same
  amount each time): the priest's healing power and healing multipliers when cast, the bearer's healing taken and the
  crit roll at each heal (`core.HealSnapshot`), at 1.6 times the sheet's chance under Forever ([Open: verify and
  understand](#open-verify-and-understand), 1).
- The 30 yd share is stored for party auras (Mana Spring) but nothing uses it yet.

On the bench (both roles, 200 iterations, the priest and shaman raid presets, all four bosses), before and after:

| | Before | After | Logs |
|---|---|---|---|
| Prayer of Mending overheal | 33-54% | 32-52% | 21% (post-tuning), 25% (pre) |
| Prayer of Mending heals a cast | 1.5-4.2 | 2.7-4.3 | 4.13 |
| Charges used up by a heal | 17-56% | 32-70% | about 31% |
| Chain Heal overheal | 7.5-14% | 12.5-28% | 28-32% |
| Chain Heal hits a cast | 2.67-2.95 | 2.96-3.00 | 2.79 |
| Chain Heal jumps to a full player | | 5-25% | 14% |

Prayer of Mending still overheals past the logs, and too many of its charges go off on a heal. Most of the gap is likely
the damage. The raid side's hits land too seldom on the bosses other than Gharalis, so a hurt bearer is healed before
a hit takes the charge. The raid preset also recasts Prayer of Mending whenever it's ready, which moves a charge that
still has heals left. Chain Heal almost never runs out of targets, since each player's reach is drawn on its own: in
the game the raid stands in clumps, so a jump from a lone player finds nobody 7% of the time.

## Milestones

**H1: the groundwork** (engine, no healer spec). Done 2026-11-02, see above.

1. Overheal: effective and overheal booked on every heal, in the metrics and the results UI.
2. `track_health`: every player loses health to every hit, death stops the player, heals skip the dead.
3. Raid damage events on the encounter.
4. Assignments and the new targets and values in the APL, and the APL editor offers them.
5. The shaman's heals aim at their target, and Chain Heal jumps.
6. A heal bench (`tools/healbench`), like the tank bench: a healer, a tank, a few DPS players and a
   profile, printing the scores above.

**H2: the Restoration shaman**, the first healer: its agent registered, gear, a rotation, a preset. Its spells
and talents are already in.

**H3: the other healers**, each with a rules audit against Forever's client data and foreverchanges (heal
ranks, costs, coefficients, healing talents), like the DPS class audits:

- **Priest**: Lesser Heal, Heal, Greater Heal, Flash Heal, Renew, Prayer of Healing, Power Word: Shield with
  absorbs (a new absorb pipeline), Holy Nova, Prayer of Mending, Penance's heal, Binding Heal (trained at 25
  since the October 30 hotfix); the Holy and Discipline talents, with Holy Binding, Divine Aegis, Renewed Hope,
  Litany of Light, Power in Light and Inspiration
- **Druid**: Healing Touch, Regrowth, Rejuvenation, Swiftmend, Tranquility, Wild Growth, Bloom; the
  Restoration talents
- **Paladin**: Holy Light, Flash of Light, Holy Shock's heal, Light's Vigil; Illumination, Healing Light, Holy
  Power and the October 30 hotfix talents

**H4: the damage profiles**, sourced, and the score. Then healer gear (synthetic, like the DPS sets), talent
and rotation searches.

**H5: the DPS Report's healer section.**

**H6: the raid sim**: healers heal the simmed tanks and raid, the comp search counts healing, and later
chooses how many healers.

## Open decisions

1. **The scare line**: 20% health, or another; reported only (proposed).
2. **Absorbs** (Power Word: Shield): effective as long as they absorb, and the unused part as overheal
   (proposed).
3. **Done 2026-12-14**: the healer score's lines and the race rows (The score, the user's calls on it).
4. **Done 2026-12-14**: the raid line stays the logs' deaths (The score, 10). **Superseded the same day**: the
   lines are fixed constants per role, chosen for ranking ([The design audit](#the-design-audit-2026-12-14), 1).
5. **Dusksong's tank side** (2026-12-14, The score, 1): the shared stretch model lands it over about 95% of her kill
   against the logs' 77% (240 of 310 s), since it draws no time before her first stretch or after her last. With the
   encounter worker.
6. **Per-boss seeds** (2026-12-14, from the tank side): the tank tools now run each boss on its own iterations
   (`tankscore.BossSeed`: the user seed's window moved by a slot picked from the boss's name, the same for every
   preset, so presets still pair on a boss), and their fudge factors for the four-boss mean are gone. On the tank
   bench over 8 seeds the four-boss mean's spread against its independent error went from 1.21 to 0.95 (scores) and
   1.15 to 0.83 (gaps), and the bosses' fight-level SafeDPS correlation from 0.48 to 0. The heal side (healbench,
   bench_races.py's HealSide) still runs every boss on the same seed and can take the same approach. For the heal
   worker. **Done 2026-12-14** on the heal side too ([The design audit](#the-design-audit-2026-12-14), 6).
7. **Done 2026-12-14: the lines' level** (The design audit, 1): 0.05 tank deaths and 0.5 other deaths a fight, from
   the line audit's sweep.
8. **The paired gap errors run high** (The design audit, 8): about 0.7 to 0.8 of their stated size over the seeds,
   so "about even" is conservative. Left as it is unless the coordinator wants them scaled.

## Open: verify and understand

Rules the sim plays from measurement alone, with no source that explains them. Each stays until someone finds the
cause or the logs stop showing it.

1. **Prayer of Mending and Prayer of Healing crit 1.6 times as often under Forever** (HR9, 2026-12-21, the user's
   ruling: "add the 1.6x rule but add it as something we need to eventually verify and understand"). Source [logs:
   Forever], measured, unexplained, provisional. Their heals crit at 1.6 × the chance the sim gives them without Inner
   Focus, then Inner Focus's 25% on top, at most 100% (`priest.ForeverPrayerCritMultiplier`, `sim/priest/healing.go`;
   test `TestForeverPrayerCrit`). Against the same priests' other heals Prayer of Mending crits +8.6 points in the
   user's logs (n=8,720) and +10.2 to +11.0 on Warcraft Logs (n=10,526), Prayer of Healing +7.9 and +10.9; no other
   heal does. Against the sheet's crit the direct heals sit at +2.5 and the prayers at +10 to +15, so the prayers
   are boosted. No client field, talent, item, note or web mention explains it
   (orchestration/tankheal_logs_plan/findings/HR9.md). To settle:
   - the cause (likely a server script);
   - flat (+8 points) or ×1.6 (the fits are 10 log-units apart; they part for priests far from ~15-20% crit);
   - whether rank 5 Renewed Hope adds about +6 to Prayer of Healing (2σ, n=208);
   - the dip to +4.9 in the user's logs of Dec 1-9.
