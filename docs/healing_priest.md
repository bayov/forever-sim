# Healing priest

The Holy and Discipline priest of the healing sim (`HealingPriest`, `sim/priest/healing`, H3 in
`docs/healing_sim.md`), built on the Restoration shaman's model (H2). Its heals, shields and healing
talents are the priest's (`sim/priest/healing.go`, `healing_talents.go`, Penance's heal in `penance.go`),
its shields go through the absorb pipeline in `sim/core/absorb.go` (below), and its tests are
`sim/raid_healing_priest_test.go`.

Client: 1.60.1.70753 (the November 2 build, which carries the October 30 launch-realm hotfix), with
Blizzard's development notes post 9 (2026-11-02) and the round's rulings (`orchestration/round_70753/`,
standards 37 to 39). Downranking is sim/core's (`sim/core/downrank.go`, every ranked heal under Forever: damage is out since 2026-11-08).

## The rules audit

### Heals: every rank against the client

`orchestration/tools/healers/priest_audit.py` reads every rank of every heal in `sim/priest/healing.go` and
compares it with the client's tables (wago.tools' cache of 1.60.1.70753): the heal effect's base points, growth
a level and variance (SpellEffect: the heal is effect 10, Renew's and the shield's an aura effect 6, Prayer of
Mending's the dummy effect 3 that carries its heal), the coefficient (EffectBonusCoefficient), the learn and
max levels (SpellLevels), the cast time (SpellMisc -> SpellCastTimes) and the mana cost (SpellPower).
**All 424 fields are the client's** (0 differ). A rank heals its base at its learn level plus its growth a level
up to its max level, spread evenly by the variance (`healRank.At`), as the shaman's heals do. The client's
tables, which the sim's are:

#### Lesser Heal

| rank | spell | base | per level | variance | coefficient | learned | max level | cast ms | mana |
|---|---|---|---|---|---|---|---|---|---|
| 1 | 2050 Lesser Heal | 51 | 0.3 | 0.1961 | 0.429 | 1 | 3 | 1500 | 30 |
| 2 | 2052 Lesser Heal | 94 | 0.7 | 0.1795 | 0.571 | 4 | 9 | 2000 | 45 |
| 3 | 2053 Lesser Heal | 163 | 1.2 | 0.1507 | 0.714 | 10 | 15 | 2500 | 75 |

#### Heal

| rank | spell | base | per level | variance | coefficient | learned | max level | cast ms | mana |
|---|---|---|---|---|---|---|---|---|---|
| 1 | 2054 Heal | 270 | 2 | 0.1447 | 0.857 | 16 | 21 | 3000 | 155 |
| 2 | 2055 Heal | 375 | 2.9 | 0.1348 | 0.857 | 22 | 27 | 3000 | 205 |
| 3 | 6063 Heal | 523 | 4 | 0.1258 | 0.857 | 28 | 33 | 3000 | 255 |
| 4 | 6064 Heal | 651 | 4.5 | 0.1214 | 0.857 | 34 | 39 | 3000 | 305 |

#### Greater Heal

| rank | spell | base | per level | variance | coefficient | learned | max level | cast ms | mana |
|---|---|---|---|---|---|---|---|---|---|
| 1 | 2060 Greater Heal | 844 | 5.1 | 0.1192 | 0.857 | 40 | 45 | 3000 | 370 |
| 2 | 10963 Greater Heal | 1099 | 5.8 | 0.1148 | 0.857 | 46 | 51 | 3000 | 455 |
| 3 | 10964 Greater Heal | 1403 | 6.6 | 0.1129 | 0.857 | 52 | 57 | 3000 | 545 |
| 4 | 10965 Greater Heal | 1782 | 7.5 | 0.1094 | 0.857 | 58 | 63 | 3000 | 655 |
| 5 | 25314 Greater Heal | 1960 | 8.1 | 0.1096 | 0.857 | 60 | 65 | 3000 | 710 |

#### Flash Heal

| rank | spell | base | per level | variance | coefficient | learned | max level | cast ms | mana |
|---|---|---|---|---|---|---|---|---|---|
| 1 | 2061 Flash Heal | 194 | 1.9 | 0.2047 | 0.429 | 20 | 25 | 1500 | 125 |
| 2 | 9472 Flash Heal | 249 | 2.2 | 0.1958 | 0.429 | 26 | 31 | 1500 | 155 |
| 3 | 9473 Flash Heal | 312 | 2.5 | 0.1833 | 0.429 | 32 | 37 | 1500 | 185 |
| 4 | 9474 Flash Heal | 383 | 2.8 | 0.1777 | 0.429 | 38 | 43 | 1500 | 215 |
| 5 | 10915 Flash Heal | 507 | 3.3 | 0.1728 | 0.429 | 44 | 49 | 1500 | 265 |
| 6 | 10916 Flash Heal | 644 | 3.7 | 0.1705 | 0.429 | 50 | 55 | 1500 | 315 |
| 7 | 10917 Flash Heal | 825 | 4.2 | 0.165 | 0.429 | 56 | 61 | 1500 | 380 |

#### Prayer of Healing

| rank | spell | base | per level | variance | coefficient | learned | max level | cast ms | mana |
|---|---|---|---|---|---|---|---|---|---|
| 1 | 596 Prayer of Healing | 178 | 0.8 | 0.06431 | 0.286 | 30 | 39 | 3000 | 410 |
| 2 | 996 Prayer of Healing | 265 | 1 | 0.06114 | 0.286 | 40 | 49 | 3000 | 560 |
| 3 | 10960 Prayer of Healing | 401 | 1.3 | 0.05621 | 0.286 | 50 | 59 | 3000 | 770 |
| 4 | 10961 Prayer of Healing | 583 | 1.5 | 0.05389 | 0.286 | 60 | 69 | 3000 | 1030 |
| 5 | 25316 Prayer of Healing | 649 | 1.6 | 0.05421 | 0.286 | 60 | 69 | 3000 | 1070 |

#### Holy Nova (its heal spells, 23455 to 27805)

| rank | spell | base | per level | variance | coefficient | learned | max level | cast ms | mana |
|---|---|---|---|---|---|---|---|---|---|
| 1 | 15237 Holy Nova | 51 | 0.4 | 0.1429 | 0.107 | 20 | 26 | 0 | 185 |
| 2 | 15430 Holy Nova | 82 | 0.5 | 0.1304 | 0.107 | 28 | 34 | 0 | 290 |
| 3 | 15431 Holy Nova | 116 | 0.6 | 0.1385 | 0.107 | 36 | 42 | 0 | 400 |
| 4 | 27799 Holy Nova | 159 | 0.7 | 0.1494 | 0.107 | 44 | 50 | 0 | 520 |
| 5 | 27800 Holy Nova | 238 | 0.8 | 0.1423 | 0.107 | 52 | 58 | 0 | 635 |
| 6 | 27801 Holy Nova | 311 | 0.9 | 0.1472 | 0.107 | 60 | 66 | 0 | 750 |

#### Renew (a tick)

| rank | spell | base | per level | variance | coefficient | learned | max level | cast ms | mana |
|---|---|---|---|---|---|---|---|---|---|
| 1 | 139 Renew | 9 | 0 | 0 | 0.2 | 8 | 13 | 0 | 30 |
| 2 | 6074 Renew | 15 | 0 | 0 | 0.2 | 14 | 19 | 0 | 65 |
| 3 | 6075 Renew | 25 | 0 | 0 | 0.2 | 20 | 25 | 0 | 105 |
| 4 | 6076 Renew | 32 | 0 | 0 | 0.2 | 26 | 31 | 0 | 140 |
| 5 | 6077 Renew | 41 | 0 | 0 | 0.2 | 32 | 37 | 0 | 170 |
| 6 | 6078 Renew | 54 | 0 | 0 | 0.2 | 38 | 43 | 0 | 205 |
| 7 | 10927 Renew | 74 | 0 | 0 | 0.2 | 44 | 49 | 0 | 250 |
| 8 | 10928 Renew | 102 | 0 | 0 | 0.2 | 50 | 55 | 0 | 305 |
| 9 | 10929 Renew | 134 | 0 | 0 | 0.2 | 56 | 61 | 0 | 365 |
| 10 | 25315 Renew | 166 | 0 | 0 | 0.2 | 60 | 65 | 0 | 410 |

#### Power Word: Shield (absorb)

| rank | spell | base | per level | variance | coefficient | learned | max level | cast ms | mana |
|---|---|---|---|---|---|---|---|---|---|
| 1 | 17 Power Word: Shield | 44 | 0.8 | 0 | 0.1 | 6 | 11 | 0 | 45 |
| 2 | 592 Power Word: Shield | 86 | 1.2 | 0 | 0.1 | 12 | 17 | 0 | 80 |
| 3 | 600 Power Word: Shield | 154 | 1.6 | 0 | 0.1 | 18 | 23 | 0 | 130 |
| 4 | 3747 Power Word: Shield | 226 | 2 | 0 | 0.1 | 24 | 29 | 0 | 175 |
| 5 | 6065 Power Word: Shield | 291 | 2.3 | 0 | 0.1 | 30 | 35 | 0 | 210 |
| 6 | 6066 Power Word: Shield | 368 | 2.6 | 0 | 0.1 | 36 | 41 | 0 | 250 |
| 7 | 10898 Power Word: Shield | 470 | 3 | 0 | 0.1 | 42 | 47 | 0 | 300 |
| 8 | 10899 Power Word: Shield | 591 | 3.4 | 0 | 0.1 | 48 | 53 | 0 | 355 |
| 9 | 10900 Power Word: Shield | 749 | 3.9 | 0 | 0.1 | 54 | 59 | 0 | 425 |
| 10 | 10901 Power Word: Shield | 928 | 4.3 | 0 | 0.1 | 60 | 65 | 0 | 500 |

#### Prayer of Mending (each jump's heal)

| rank | spell | base | per level | variance | coefficient | learned | max level | cast ms | mana |
|---|---|---|---|---|---|---|---|---|---|
| 1 | 401859 Prayer of Mending | 172 | 0 | 0 | 0.429 | 40 | 40 | 0 | 210 |
| 2 | 1240826 Prayer of Mending | 298 | 0 | 0 | 0.429 | 50 | 50 | 0 | 305 |
| 3 | 1240827 Prayer of Mending | 413 | 0 | 0 | 0.429 | 60 | 60 | 0 | 390 |

Penance's healing bolts (`penance.go`; 402289, 1240723, 1240724, 1316991): 126 + 0.87/level (30 to 39), 200 +
0.98 (40 to 49), 268 + 1.27 (50 to 59), 425 (60), no variance, coefficient 0.19 a bolt, 3 bolts, the cast's
mana and 12 s cooldown (client). The sim had only the damage bolts; the channel now fires the heal bolts at a
friendly target. Forever's tuning of 2026-12-15 doubles these base heals (the coefficient stays), and the sim
plays that unless `FOREVER_DATE` names an earlier day (`core.ForeverDec15Tuning`).

Other heal rules (client 70753 unless said):

| Rule | Client / source | Sim |
|---|---|---|
| Renew: 5 ticks, 3 s apart (15 s) | SpellMisc DurationIndex, EffectAuraPeriod 3000 | `RenewTicks`, `RenewTickLength`; a new rank replaces another rank's Renew of ours |
| Power Word: Shield: 30 s, 4 s cooldown (Soul Warding takes it off), Weakened Soul 15 s (6788) | client | as client |
| Power Word: Shield absorb: the rank's base + 10% of healing power (coefficient 0.1, downranked), Improved PW:S 7/14/20% on the base only | client; logs 2027-01-02 (notes.md, Priest) | as client |
| Power Word: Shield replaced only by an equal or higher rank | notes ("can now correctly be replaced by a Power Word: Shield of equal or greater rank"); no client field | `ExtraCastCondition`: a lower rank can't be cast over our shield still up. Test `TestHealingPriestShieldReplaceRank` |
| Prayer of Mending: 5 charges, 30 s, 10 s cooldown, jumps on damage taken to a random raid member without it | client (401859 auras; heal 401863) | `registerPrayerOfMendingSpell` |
| Prayer of Healing: its target's party | deep dive 2026-09-30, ImplicitTarget 132/31 | `partyOf(target)` |
| Prayer of Mending's and Prayer of Healing's heals crit at 1.6 × the chance without Inner Focus, Inner Focus's 25% added after (Forever only) | [logs: Forever] HR9, measured, unexplained, **provisional** (orchestration/tankheal_logs_plan/findings/HR9.md; docs/healing_sim.md, "Open: verify and understand") | `ForeverPrayerCritMultiplier`, `foreverPrayerCrit`. Test `TestForeverPrayerCrit` |
| Holy Nova: heals the priest's party (the damage part is not simulated) | client 23455 etc. | `partyOf(priest)` |
| Binding Heal removed | notes ("Binding Heal removed."); client 70753 still has its rows in SkillLineAbility | gone: no rank registered. Test in `TestHealingPriestRanks` |
| Downranking: a rank keeps 1 - 5% a level past 17 of its coefficient | sim/core/downrank.go (user ruling 2026-11-08: heals only) | each heal sets `Rank`/`RequiredLevel`; Prayer of Mending's heal and Penance's heal bolts their rank's `DownrankLevel`. Test in `TestHealingPriestRanks` |
| Power Infusion: 20% more healing as well as damage | client 10060 auras 79 and 136 | `core.PowerInfusionAura` also multiplies `HealingDealtMultiplier` (sim/core/buffs.go) |

### Healing talents

Values are the client's TraitDefinitionEffectPoints curves and the spells each touches its SpellEffect class
masks. Forever's percent spell modifiers multiply each other (as the cost ones do, `reduceCost`).

| Talent | Client 70753 | Sim before | Sim now | Test |
|---|---|---|---|---|
| Spiritual Healing (14898) | 3/7/10% healing, every heal but PW:S (effect 0 the direct heals and Penance, effect 1 Renew) | missing | as client | TalentValues |
| Improved Renew | 5% a rank Renew | missing | as client | TalentValues |
| Improved Healing (14912) | 5% a rank off Lesser Heal, Heal, Greater Heal, Penance, Prayer of Mending | missing | as client | TalentValues |
| Holy Specialization (14889) | 1% crit a rank: Smite, Holy Fire, Penance and every heal (Renew's ticks too), not PW:S | Smite, Holy Fire, Penance only | as client | TalentValues |
| Divine Fury | 0.1 s a rank off Heal and Greater Heal (and Smite, Holy Fire) | damage spells only | as client | TalentValues |
| Spiritual Guidance (14901) | 5% of Spirit a rank as spell damage and as healing (aura 175) | damage only | both | TalentValues |
| Twin Disciplines (1225132) | 1% a rank: Holy Nova, Prayer of Mending, Penance's heal bolts (direct mask), Renew (periodic mask); not PW:S | damage only | as client | TalentValues |
| Mental Agility | 3/7/10% off the instants in its mask: of the heals Renew, PW:S, Holy Nova, Prayer of Mending | damage spells only | as client | TalentValues |
| Twilight Focus (14913) | 23/47/70% pushback protection on the heals with a cast | damage spells only | as client | (pushback only) |
| Improved Power Word: Shield | 7/14/20% more of the absorb's base, not of healing power's part (since 2027-01-02, user ruling, Forever's Warcraft Logs) | missing | as client | TalentValues, ImprovedPowerWordShieldRaisesTheBase |
| Soul Warding | PW:S no cooldown, 15% cost (60% from 2026-12-15, `core.ForeverDec15Tuning`) | missing | as client | TalentValues, TestForeverDec15PriestTuning |
| Meditation | 17/33/50% Spirit regen while casting | in | unchanged | TalentValues |
| Inner Focus | next spell free, 25% crit if not periodic | in | heals too | InnerFocusAndPowerInfusion |
| Power Infusion | 20% damage and healing, 15 s, and from 2026-12-15 20% more absorbed by PW:S | damage only | both (client 10060) | InnerFocusAndPowerInfusion, TestForeverDec15PriestTuning |
| Renewed Hope (425280) | 2% crit a rank for Flash Heal, Lesser Heal, Heal, Greater Heal and Penance on a target with Weakened Soul, and each cuts its Weakened Soul by 1 s a rank | missing | as client | RenewedHope |
| Divine Aegis (431622, 431624) | a crit heal (not a tick) shields its target for 5% a rank of the heal, 12 s, up to 20 a level | missing | as client; a new crit adds to the shield, to the limit (Calls for the user) | DivineAegis |
| Inspiration (14892, 14893) | a crit heal (not a tick) gives 8/17/25% armor for 15 s | missing | as client, one buff a player | Inspiration |
| Litany of Light (1317006) | a heal whose name isn't the last heal's gives back 5/10% of its base cost | missing | as client; the fight's first heal counts | LitanyOfLight |
| Holy Binding (1328569, 1328570) | in Binding Heal's slot since the notes: a Flash Heal on another heals the priest for 50% of it (dummy aura, proc type 16384, a helpful spell done; the tooltip names Flash Heal), no threat | n/a | as client | HolyBinding |
| Blessed Recovery (27811, 27813) | a melee or ranged crit taken, or a hit over 30% of max health, heals 8/17/25% of it over 6 s (3 ticks); a new one carries the old one's rest | missing | as client | BlessedRecovery |
| Spirit of Redemption | | not simulated | not simulated (a dead priest heals; the sim's healers don't die as a rule) | |
| Holy Reach, Spell Warding, Searing Light, Silent Resolve, Martyrdom | range, resistance, damage, threat, pushback on crit | | not healing | |

## The absorb pipeline (sim/core/absorb.go)

Power Word: Shield and Divine Aegis are absorbs: `Unit.NewAbsorbArray(aura)` gives the caster a shield on
every friendly unit (its ranks share one; a new one replaces the old), `Absorb.Apply` puts one up for an amount,
and `Absorb.Add` tops one up to a limit (Divine Aegis).

**What it does to a hit, exactly.** Damage an opponent deals to a unit with shields up goes through them, oldest
first, as the **last step of the damage calculation**: `ApplyPostOutcomeDamageModifiers` (sim/core/spell_result.go)
ends with `result.Target.absorbDamage(sim, spell, result)`, after armor, resists, damage-taken modifiers, the
outcome and the older absorbs (Ice Barrier and the like). Each shield takes `min(its rest, result.Damage)` off
`result.Damage`. So everything after it sees only the damage the shield let through:

- **damageTaken**: the tank score's replay records `result.Damage` when the hit lands (`OnSpellHitTaken` /
  `OnPeriodicDamageTaken` -> `RemoveHealth` -> `tankScore.damageTaken`), which is already the post-absorb amount.
  An absorbed hit is recorded as a smaller hit (0 when the shield takes it whole). `sim/core/tank_score.go` is
  unchanged.
- **GainHealth**: never called. An absorb heals nothing; health simply doesn't go down.
- **healTaken**: untouched. Nothing is recorded as healing taken, so the replay counts the shield once (as
  less damage), never also as healing.
- DTPS and the death check read the same reduced damage.

**What it books** (the brief's default: an absorb is effective healing while it absorbs, its unused part
overhealing): what a shield absorbs is booked on its spell's metrics against the target as `TotalHealing`
(effective). What it never absorbs (it ran out of time, a new shield replaced it, or the target died) is booked
then as `TotalHealing` and `TotalOverhealing`. A shield still up when the fight ends books nothing for its rest.
Shields are not booked as Shielding, so HPS counts them once and EHPS counts what they absorbed.

Tests: `TestHealingPriestPowerWordShield` (the shields' effective healing equals the DTPS they took off,
to 1e-3), `TestHealingPriestShieldUnused` (unused shields are all overheal, no EHPS),
`TestHealingPriestDivineAegis` (its share and limit), and `TestHealingPriestShieldTankScore`: a shielded tank
with tank scoring and no health tracking, 300 iterations; the replay's deaths equal its chance of death, shielded
or not (24.0% shielded against 65.3% without), so the score reads the shields only through damageTaken.

## The presets

Three builds, all on the healing priest synthetic set (990501 to 990514, the healing priest row of
`orchestration/gear_targets.md`), the healers' consumables (Greater Cleric's Elixir, Runn Tum Tuber Surprise, Flask of
Distilled Wisdom since 2026-12-21 (Supreme Power before); the Wizard Oil, but the tank healers the Lesser Mana Oil;
`docs/healing_sim.md`, Consumables, 2026-11-12; [the re-tune](#re-tuned-for-the-split-teams-2026-12-21)), the Restoration
shaman's raid buffs and debuffs, and level 60.
The set's wand (990514, slot 16) carries no stats since 2026-11-04 (healer_fairness-20261104-3): it had 6
Intellect, 10 spell power and 15 healing, 21.4 weighted points (the wand budget of standards 1b), on top of the
902 the four healers' armor spends, while the shaman, paladin and druid fill slot 16 with a stat-less relic.
That put the priest 2.4% over the others; the stats were worth 0.003 carry.

| Build | Talents | Rotation | Knobs (`priest_tuning/presets.sh`) |
|---|---|---|---|
| Holy tank healer (the default) | Holy `00500503113-03505103030121531` | `apls/holy_tank_healer.apl.json` | `pi=0 target=mosthurt pws=0 fh=7 emergency=0.5 share=0.8 mh_enchant=1248757 cons_mainHandImbue=LesserManaOil cons_flask=FlaskOfDistilledWisdom` |
| Holy raid healer | Holy raid `00500503113-33505100030121531` (Twilight Focus 3 for Inspiration 3) | `apls/holy_raid_healer.apl.json` | `pi=0 pws=0.45 order=ifpoh,fh fh=6 share=0.8 emergency=0.45 mh_enchant=1248757 cons_flask=FlaskOfDistilledWisdom` |
| Discipline tank healer | Discipline `005005031330011531-0350510303` | `apls/discipline_tank_healer.apl.json` | `fhfirst=1 pace=1 target=mosthurt fh=7 emergency=0.5 gate=0.85 share=0.5 mh_enchant=1248757 cons_mainHandImbue=LesserManaOil cons_flask=FlaskOfDistilledWisdom` |

Since 2026-12-21 every preset's main hand carries Insight (1248757, the healbench requests and the phase 1 gear sets;
the UI's synthetic set keeps its own enchants).

The rotations are written by `orchestration/tools/healers/priest_tuning/rots.py` (run `presets.sh` from the repo
root; it also writes `tools/healbench/req/priest_holy.json`, `priest_holy_raid.json` and
`priest_discipline.json`; a committed request is its own base, consumables, StopCast and gear, and a new one starts
from the shaman's request with the priest in its slot). `pace=1` adds the Mana on Chromaggus pace gate to the Flash Heal first lines; `target=mosthurt`
aims the tank healers' heals that wait on what's missing at the most hurt of the assignment, which is either tank
once they trade the boss (Renew and Prayer of Mending stay on the first tank; re-tuned on the Hyjal bosses,
`docs/healing_sim.md`, 2026-12-14). Every rotation casts
Flash Heal 7 at whoever in its assignment drops under the emergency line and binds at most 4 ranks of a heal,
each cast once what's missing covers its Expected Healing (or the `share=` part of it, the heal gate). The
tank healers cast Inner Focus right before the biggest heal; the Discipline tank healer also casts Power
Infusion on the priest when a big heal is due. The Holy build has no Power Infusion (it's the Discipline tree's
31-point talent and Holy spends 18 there), so the Holy rotations carry no Power Infusion line
(healer_rotations-20261104-1, healer_fairness-20261104-3; Power Infusion builds under "Talents").

- **Holy tank** (since 2026-12-21): Prayer of Mending and Renew on the tank whenever they're off, then Inner Focus,
  Greater Heal 4, 2 and Flash Heal 7, each once the most hurt of the assignment misses 80% of its Expected Healing.
  Until 2026-12-21 Flash Heal 7 and 4 went first while mana was over 70% and kept pace with the fight (Mana on
  Chromaggus, below).
- **Holy raid** (since 2026-12-21): Prayer of Mending at the most hurt whenever it's ready, a shield on whoever drops
  under 45%, Inner Focus and a Prayer of Healing under it once the most hurt party misses one, then Flash Heal 6 at the
  most hurt once it misses 80% of its Expected Healing; the emergency Flash Heal 7 under 45%. Until 2026-12-21: the
  shield under 60%, no Prayer of Healing, Flash Heal 7 at half a heal, the emergency under 35% (7 and 4 until
  2026-12-14; top rank alone won on the Hyjal bench, `docs/healing_sim.md`). Until 2026-11-04 the rotation went on with
  Prayer of Healing 5, Renew, Inner Focus and Greater Heal 5, 2, but Flash Heal 7 and 4 take every hole those
  would, so they never fired (0 casts in logged iterations on five bosses, Inner Focus once), and moving any of
  them ahead of Flash Heal loses (Prayer of Healing first -0.094 mean carry, Renew first -0.182, Inner Focus
  first -0.003; healer_rotations-20261104-1). They're dropped; `rots.py`'s `order=` knob still writes them.
- **Discipline tank**: Power Word: Shield whenever Weakened Soul is off the most hurt of the assignment (since
  2026-12-21 at any mana; before, under 70% mana only once what's missing covered a Greater Heal), Penance once
  what's missing covers its 3 bolts, Renew, Flash Heal 7 first while mana is over 85% and keeps pace with the fight,
  then Inner Focus, Greater Heal 4, 2 and Flash Heal 7, each once the tank misses half its Expected Healing. The
  mana knobs (Flash Heal first over 85%, no Flash Heal 4; the shield gate until 2026-12-21) kept it from running out
  of mana on Chromaggus (healer_rotations-20261104-2; Tuning, below).

Greater Heal 5, Renew 10 and Prayer of Healing 5 are the Ahn'Qiraj book ranks, out of the game; since 2026-12-21 the
generator binds the top ranks it has (Greater Heal 4, Renew 9, Prayer of Healing 4), which drops the tank healers'
duplicate Greater Heal 4 line (it never fired; the results are the same).

### Re-tuned for the split teams (2026-12-21)

HS4 (orchestration/tankheal_logs_plan/heal_score.md). The bench now scores each role at its share of the logs' healing
(HS1): the tank role is this healer alone on the tanks, the raid role three healers. Since the flask fix Flask of
Supreme Power's spell power heals nothing, Insight (HR3) is in, and Prayer of Mending's and Prayer of Healing's heals
crit 1.6 times as often (HR9, provisional; docs/healing_sim.md, "Open: verify and understand"). Each preset was screened
in its own role with `orchestration/tools/healers/screen.py`: the four Hyjal bosses, 150 fights on seed 101, the leaders
at 300, the finalists at 800 on seed 202. A gain is each boss's carry over the preset's, less 1, their mean ± its
paired error; a change is kept only over 2 errors.

Before (the master presets: Supreme Power, Mighty Intellect, the old rotations) and after, 800 fights on seed 202:

| Preset | | Gharalis | Kathris | Dusksong | Anara | Mean gain | Mana at carry | Active at carry |
|---|---|---|---|---|---|---|---|---|
| Holy tank | before | 0.556 | 0.912 | 0.634 | 1.060 | | 30-62% | 54-70% |
| | after | 0.717 | 0.904 | 0.805 | 1.082 | **+14.3% ± 0.8** | 39-77% | 52-68% |
| Discipline tank | before | 0.621 | 0.928 | 0.677 | 1.105 | | 34-73% | 48-69% |
| | after | 0.699 | 0.945 | 0.806 | 1.121 | **+8.7% ± 1.0** | 36-81% | 48-68% |
| Holy raid | before | 1.587 | 1.297 | 1.187 | 1.156 | | 6-26% | 61-72% |
| | after | 1.634 | 1.318 | 1.232 | 1.162 | **+2.2% ± 0.3** | 16-72% | 60-80% |

Shipped:

- **Flask of Distilled Wisdom, every preset** (+2,000 mana). The validity check: over no flask (which is exactly
  Supreme Power, 0.0 on every boss) Holy tank +8.1% ± 1.0, Discipline +3.3% ± 0.9, raid +0.9% ± 0.3 (150 fights),
  so it clears 2 errors in each role.
- **Insight on the main hand, every preset** (for Mighty Intellect): Holy tank +2.2% ± 0.7 (800), Discipline +2.2 on
  top of its shield change (800: +3.6 ± 0.5 against +1.4 ± 0.4 for the shield alone), raid +0.4% ± 0.2 (800, +0.7 ± 0.2 at 300).
- **Holy tank: Greater Heal leads** (no Flash Heal first above 70% mana) **and Flash Heal 7 alone** (no 4 under it):
  with Insight +5.5% ± 0.6 over the Distilled Wisdom preset (800, seed 202; Greater Heal first +3.0 ± 0.7 with Insight,
  Flash Heal 7 alone +2.5 ± 0.5). Mana stops binding the lone tank healer, so the bigger heal a cast carries more.
- **Discipline tank: a shield whenever Weakened Soul is off** (no mana gate) **and the Lesser Mana Oil** (for the
  Wizard Oil): with Insight +4.4% ± 0.5 over the Distilled Wisdom preset (800; the shield alone +1.4 ± 0.4).
- **Holy raid: Inner Focus into Prayer of Healing, Flash Heal 6 at 80% of its heal, the shield under 45%, the
  emergency Flash Heal under 45%**, with Insight: +1.6% ± 0.3 over the Distilled Wisdom preset (800). Without Flash
  Heal 6 (7 kept) +1.1 ± 0.2; Inner Focus into Prayer of Healing alone +0.8 ± 0.3 (300).

Not kept (gain over the Distilled Wisdom preset ± paired error, 150 fights unless said):

| Switch | Holy tank | Discipline tank | Holy raid |
|---|---|---|---|
| Nightfin Soup for Runn Tum Tuber Surprise | -2.6 | -1.0 | -0.1 |
| The other oil (Wizard / Lesser Mana) | -3.6 (Wizard) | kept | +0.3 (Lesser Mana), +0.1 ± 0.2 |
| No Demonic Rune | -6.7 | -5.0 | -0.9 |
| StopCast never / 0.75 / 0.9 (the bench's 0.5 kept) | -11.1 / -4.3 / -7.8 | -6.8 / -3.0 / -4.4 | -2.1 / -0.2 / -0.7 |
| No Inner Focus before Greater Heal | -1.7 ± 1.9 | -2.4 ± 0.9 | |
| Renew at the most hurt / whenever off them | -1.0 / -3.6 | -0.3 / -1.0 | |
| Power Word: Shield on the tank / the most hurt | -1.9 / -3.6 | | |
| Greater Heal ahead of Flash Heal | shipped | +1.0 ± 0.7 (300); -0.5 with the rest (800) | |
| Flash Heal 7, 5 / 6, 4 / 7, 4 / 6 | +0.6 / +0.3 | -5.2 (7, 4) / -3.1 (6) | -0.6 (7, 5) / -0.7 (7, 4) / shipped (6) |
| Greater Heal 4, 3, 2 / 4 alone | +0.2 / -1.1 | +0.1 / -1.6 | |
| A heal only once the whole heal is missing | +0.4 ± 1.2 (300) | -0.3 (share 0.8) | shipped (0.8) |
| Mana and heal gates ±20-25% (gate, share, emergency, pwsgate) | -1.6 to -0.3 | -2.8 to +0.2 | -0.1 to +0.9 (pws 0.45, emergency 0.45 shipped) |
| No Prayer of Mending | +2.3 ± 1.1 (300); -1.5 on the new rotation (800) | | -2.5 ± 0.4 |
| Prayer of Healing first (ranks 4 / 3) | | | -0.9 / -0.4 |
| Renew after / ahead of Flash Heal / on everyone hurt | | | -1.1 / -1.4 / -1.1 |
| Power Word: Shield under 95% / 75% | | | -1.5 / -0.1 |

The Renew and shield lines on the tanks (`tank_renew`, `pws_tanks`) do nothing in the raid role, which has no tanks.

**Against the logs** (heal_compare.md's post-tuning mix: PoM 31%, Renew 25%, PW:S 15%, FH 11%, GH 8%, PoH 7%, Heal 3%;
15% mana at the end, 94% active). The sim's mix at the carry, mean of the four bosses, 300 fights (share of effective
healing, overheal):

| Preset | Mix |
|---|---|
| Holy tank | GH 31% (15%), FH 29% (14%), PoM 21% (44%), Renew 18% (55%), Holy Binding 2% |
| Discipline tank | PW:S 27% (23%), FH 25% (14%), GH 22% (19%), Renew 15% (55%), Penance 9% |
| Holy raid | FH 53% (10%), PoM 35% (38%), Holy Binding 10%, PoH 2% (1.1 casts, 60% crit with Inner Focus), PW:S under 1% |

- **Renew, PW:S and PoH stay below the logs.** Every Renew and shield blanket the logs' priests use loses here: on
  the tanks Renew already overheals 55% (the tank role's tanks are topped up between hits), and in the raid role a
  Flash Heal on the most hurt carries more than a HoT or shield on whoever is hurt. The logs' priests also dispel
  (Anara: 22 Dispel Magic a fight), which the bench leaves out by ruling.
- **Prayer of Mending overheals 38-44% against the logs' 21%.** In the tank role nobody but the tanks takes damage,
  so its jumps land on full players; in the raid role its trigger on heals still fires on players about to be topped up
  (the reach section in docs/healing_sim.md). Its crit is the measured 1.6 times (33% at the carry; the logs 25-31%).
- **Mana no longer binds** with Distilled Wisdom and Insight: 16-81% left at the carry against the logs' 15% at the end.
  The score keeps the extra mana as margin rather than spending it on the logs' blankets, which it finds don't carry
  more. Activity at the carry is 48-80% against the logs' 94%: the bench's priest waits for a hole, where the logs'
  priests keep casting Renew and shields.

### Mana on Chromaggus (2026-11-27)

Both tank presets end Chromaggus near empty (Holy 412, Discipline 358 mana left in the Phase 0 report). That's
the fight, not the gear or the bench:

- **Bench.** The table's mana is at the report's damage (scale 1), above every tank healer's carry (0.83 to 0.93),
  where 24 to 56% of fights already lose the tank. At the carry the priests end with about 900 to 1,100 mana and
  the deaths come late (108 to 114 s). Chromaggus is the one long single-tank stint, 115 s on one tank where the
  other tank fights are 17 to 71 s, and its tank damage (536 to 661 a second) is
  under the logs' 718. Every tank healer is dry there (shaman 758, druid 827, paladin 1,035 mana left), and the
  carry falls with the length alone (Holy 1.144 at 60 s, 1.016 at 90 s, 0.878 at 115 s). Nothing is wrong with it.
- **Gear.** The synthetic sets end it dry too (Discipline 327 against 374 on Phase 0).
- **Rotation.** The one waste was the Flash Heal first lines, which spent the mana over 70% (85%) in the first
  third of a long fight. They now also need the mana to keep pace with the fight: mana % at least its remaining
  % (`currentManaPercent >= remainingTimePercent`). Mean tank carry of the 7 files, seed 101 at 1,000 iterations
  / seed 202 at 2,000: Holy 1.1936 → 1.1996 / 1.1951 → 1.1990, Discipline 1.2276 → 1.2339 / 1.2261 → 1.2290;
  Chromaggus Holy 0.878 → 0.912, Discipline 0.866 → 0.877; no file loses more than 0.008. At 300 s it's even
  (Golemagg Holy +0.013, Discipline -0.011; Chromaggus and Ragnaros within 0.001). Dropping the lines instead
  wins Chromaggus (Holy 0.938) but loses Broodlord and Vaelastrasz (mean Holy 1.1933, Discipline 1.2191), the
  pace alone in place of the 70% / 85% gate loses Chromaggus (0.876 / 0.829), and pacing the under-50%
  emergency Flash Heal or Discipline's shield gate adds nothing. `TestPriestTankHealersPaceFlashHeal`
  (tools/healbench) checks the paced presets heal more a mana on Chromaggus than without the pace.

So going dry on Chromaggus is real at Phase 0 gear: one priest can't keep its main tank up for 115 s at the
logs' damage, and it runs out near the end of the fights it loses.

### Tuning of 2026-11-04 (healbench, damage carried, 1,000 iterations, the 7 boss files)

On the engine after the healer audit's core fixes (raid damage share, school crit on direct heals, the health
clamp, idle fillers in the tank bench), each boss at its own length, seed 101. Re-running at 2,000 iterations
moves a 7-file mean by up to 0.005: that's the noise.

The heal gate (healer_fairness-20261104-2): `share=` is the part of a heal's Expected Healing the target must
miss before the heal is cast (on the tank rotations Flash Heal first, Inner Focus, and the Greater Heal and
Flash Heal ranks; on the raid rotation the Flash Heal ranks). Mean carry over the 7 files:

| Share | Holy tank | Discipline tank (old mana knobs) | Holy raid |
|---|---|---|---|
| 1.0 (old) | 1.147 | 1.145 | 1.419 |
| 0.9 | 1.155 | 1.155 | - |
| 0.8 | **1.156** | 1.159 | 1.424 |
| 0.7 | 1.154 | 1.155 | - |
| 0.6 | 1.152 | 1.161 | 1.427 |
| 0.5 | 1.152 | **1.162** | **1.437** |
| 0.4 | - | 1.160 | 1.417 |
| 0.3 | - | 1.164 | 1.408 |

Holy tank: 0.9 to 0.5 all beat 1.0 by 0.005 to 0.009 (one to two times the noise); 0.8 ships. Discipline: flat
from 0.5 down; 0.5 ships. Holy raid: 0.5 is 0.019 ahead of 1.0, and 0.4 and below fall back; 0.5 ships.

The Discipline tank's mana (healer_rotations-20261104-2): with the old knobs it runs out of mana on Chromaggus
at 95 s of its 115 s. With share 0.5 (OOM times at carried damage; "lasts" is past the fight's end):

| Variant | Mean carry | Chromaggus, own length | Chromaggus 300 s | Golemagg 300 s |
|---|---|---|---|---|
| old knobs (`pwsgate=0.5 fh=7,4 gate=0.7`) | 1.162 | 95 s | 105 s | 172 s |
| `pwsgate=0.7` | 1.165 | 96 s | 106 s | 177 s |
| `pwsgate=1.0` | 1.142 | 103 s | 120 s | 182 s |
| `pwsgate=0.9 pwsneed=0.7` | 1.159 | 100 s | 117 s | 179 s |
| `pwsgate=0.9 gate=0.85` | 1.150 | lasts (125 s) | 182 s | 192 s |
| `pwsgate=0.9 fhfirst=0` | 1.120 | lasts (148 s) | - | - |
| `pwsgate=0.9 renewgate=0.5` (Renew only over 50% mana) | 1.157 | 102 s | 122 s | 182 s |
| `pwsgate=0.9 fh=4` | 1.110 | lasts (117 s) | 151 s | 239 s |
| **`pwsgate=0.7 gate=0.85 fh=7` (shipped)** | **1.154** | **lasts (119 s)** | 169 s | 195 s |

The shipped one is the best mean of the variants that last all 7 fights at their own lengths (Chromaggus by 4
s; before the tank bench's change of the same day, see the 7 boss files below). None lasts 300 s on Golemagg at carried damage: the best seen is 209 s, at 1.108 mean (Calls for the user).

Re-screened 2026-11-12 on the new consumables (healer_rotations-20261104-2; tank role, own lengths, 1,000
iterations, mean carry of the 7 files, seeds 101 / 202; the shipped one 1.272 / 1.267, Chromaggus 0.871 with
341 mana left, out at 101 s): shield gate 0.9 1.278 / 1.268 (Chromaggus 0.894, out at 107 s); 0.8 1.270 / 1.266;
1.0 1.249 / 1.250; Renew 9 1.270, Renew 8 1.258; Greater Heal at 70% of its heal 1.265; emergency line 40% 1.264;
Flash Heal first over 95% 1.249; Flash Heal 5 below 30% / 50% mana (`fhlow=5 fhlowgate=0.3|0.5`) 1.273 / 1.274;
gate 0.9 with Renew 9 1.273 / 1.272; gate 0.9 with Flash Heal 5 below 50% 1.277 / 1.276; all three 1.268 / 1.265.
The best, gate 0.9 with Flash Heal 5 below 50% (+0.005 / +0.009), loses the long fights (Golemagg, Chromaggus,
Ragnaros at 180 / 300 s, seed 101: 0.738 / 0.591 against 0.750 / 0.612; it lasts longer, 237 s against 210 s on
Golemagg, but heals less), so nothing ships, and none of them lasts Chromaggus at carried damage.

Power Infusion (healer_fairness-20261104-3): the only way to it is 31 Discipline points, which leaves Holy 20,
short of Spiritual Guidance, Spiritual Healing and Holy Binding; that's the Discipline build
`005005031330011531-0350510303`. On the Holy rotations with `pi=1` it carries 1.116 on the tank (Holy build
1.156) and 1.369 on the raid (1.437), so the Holy build keeps no Power Infusion.

### Tuning (healbench, damage carried, 300 iterations; before the audit's engine fixes)

The score is the damage multiplier the healer carries with no death (`-carry`). Onyxia and Broodlord at their
files' lengths, and Onyxia stretched to 180 and 300 s for the long-fight threshold.

Holy tank (`ht0` to `ht3`: the gate on Flash Heal first, and a shield on the tank or not):

| Variant | Onyxia | Onyxia 180 s | Onyxia 300 s | Broodlord | Ragnaros |
|---|---|---|---|---|---|
| shield, gate 70% | 1.244 | 1.097 | 0.904 | 0.866 | 0.578 |
| shield, gate 85% | 1.250 | 1.112 | 0.922 | 0.855 | 0.562 |
| shield, gate 55% | 1.244 | 1.077 | 0.887 | 0.866 | 0.578 |
| **no shield, gate 70% (shipped)** | 1.234 | **1.138** | **0.961** | **0.891** | **0.594** |

The shield costs more mana on the tank than it saves: it's 0.01 ahead on Onyxia's 35 s and behind everywhere
longer.

Discipline tank (the shield's gate and need, Flash Heal first or not):

| Variant | Onyxia | Onyxia 180 s | Onyxia 300 s | Broodlord |
|---|---|---|---|---|
| shield always, Flash Heal first | 1.219 | 0.876 | 0.696 | 0.876 |
| **under 50% mana, shield once a Greater Heal 5 is missing (shipped)** | 1.219 | **0.898** | **0.743** | 0.876 |
| under 70% mana, once half a Greater Heal 5 is missing | 1.219 | 0.898 | 0.722 | 0.876 |
| no Flash Heal first, shield only at full mana or a Greater Heal missing | 1.147 | | 0.818 | 0.833 |
| the same with Flash Heal first | 1.198 | | 0.776 | 0.836 |

Shielding less trades the short fights for the long ones; the shipped one loses nothing short and keeps 0.74
at 300 s. Every Discipline variant OOMs by 140 to 170 s at carried damage.

Holy raid (raid role: 2 healers and 7 Frost mages):

| Variant | Onyxia | Broodlord | Onyxia 300 s |
|---|---|---|---|
| Flash Heal 7, 5, 3 first, shield under 60%, Renew at 60% | 0.716 | 0.834 | 0.561 |
| the same with no shield | 0.664 | 0.777 | 0.564 |
| Prayer of Healing first | 0.650 | 0.815 | 0.555 |
| **Flash Heal 7, 4 first (shipped)** | 0.714 | **0.883** | **0.594** |
| emergency line at 50% | 0.703 | 0.831 | 0.566 |
| the shaman raid healer | 0.693 | 0.869 | 0.558 |

### Talents

Holy (18 Discipline for Inner Focus and Meditation, 33 Holy for Spiritual Guidance and Healing, Holy Binding,
Prayer of Mending and Litany of Light) carries the most on the tank. On the Discipline tank healer's
rotation, against the Discipline build (Onyxia / Broodlord / Onyxia 300 s, 300 iterations):

| Talents | Onyxia | Broodlord | Onyxia 300 s |
|---|---|---|---|
| Discipline `005005031330011531-0350510303` | 1.147 | 0.833 | 0.818 |
| Penance with 30 in Holy `005005031330001-0350510303010153` | 1.137 | 0.807 | 0.863 |
| Discipline 17, Holy 12, no Power Infusion `00500503133001153-035051030301` | 1.161 | 0.833 | 0.812 |

(The shield there only at full mana or a Greater Heal missing, no Flash Heal first.) The hybrids move the
numbers by a few hundredths either way; none reaches the Holy tank healer (1.234, 0.891, 0.961), so Holy is the
default and Discipline the second preset. The raid healer takes Twilight Focus 3 for Inspiration 3
(`00500503113-33505100030121531`): Inspiration's armor after a heal crit is for a tank, and the raid role has none,
while Twilight Focus (70% chance to keep the cast time when hit) is the pushback talent every other raid healer
takes. Healbench -role raid -carry, 1,000 iterations, 7 boss files: 1.440 -> 1.461 (seed 101), 1.449 -> 1.469
(seed 202), nearly all of it Vaelastrasz (1.125 -> 1.262); on the tank the swap loses 0.073, so the tank healer
keeps Inspiration (healer_fairness-20261112-1). The strings need no remap for 70753 (`orchestration/talent_remap_70753.md`:
the priest's tree is the one the sim took as 70707+hf).

### Races

On the Holy tank healer (300 iterations): Human 1.232 / 0.859, Dwarf 1.227 / 0.859, Night Elf 1.238 / 0.859,
Gnome 1.227 / 0.849, Undead 1.228 / 0.859, Troll 1.225 / 0.870 (Onyxia / Broodlord). All within 0.02, so the
presets take Human (Alliance) and Undead (Horde).

### Racials (R-RACIAL, 2026-12-21)

The user's ruling of 2026-12-21: "Add racial lines". Each of the three rotations (priest_tuning/rots.py, with
orchestration/tools/healers/racials.py) has a line for every active racial a healing priest can have, written for every
race: a line for a spell the race doesn't know is dropped when the rotation loads, with a warning, so the lines gate on
race themselves, and the Healing mode's race rows (tools/dps_report/bench_races.py), which swap only the race, cast the
racial of the race they sim. The presets stay Human.

- Berserking (Troll), Elune's Light (Night Elf) and Eureka! (Gnome) are major cooldowns, which Autocast Other Cooldowns
  already cast on cooldown from the pull: the race rows saw them before. Their lines cast them on cooldown too, the same
  fights bit for bit (40 fights on Dusksong: the same carry, HPS and mana). Casting them only when a Greater Heal is due
  (tank) or the most hurt party misses a Prayer of Healing (raid) did no better, and the racials themselves are worth
  little to the score.
- Dark Sacrifice (Undead) is a spell, so only its line casts it, and none did before: under 30% mana, while the priest's
  own health is at least 50% and at least 15 sec of the fight are left. It now costs its 1600 health over the 15 sec where
  the sim keeps health (healing fights, sim/priest/dark_sacrifice.go), like the Demonic Rune's life cost.
- Stoneform (Dwarf) has no line: it cuts only Physical damage the priest takes, and on the Dwarf raid healers it lost
  (below). Chastise, Starshards, Shadowguard and Shadowmeld do nothing for the heal score.

The carry gain on the race, the four Hyjal bosses in the preset's own role (healbench -carry, paired error; 300 fights
seed 101, Dark Sacrifice confirmed at 800 fights seed 202):

| Preset | Racial on cooldown vs unused | When a big heal is due vs on cooldown |
|---|---|---|
| Holy tank | Berserking +0.1% ± 0.8, Eureka! +0.0% ± 0.5, Elune's Light -0.0% ± 1.1 | +0.2% ± 0.7, +0.1% ± 0.5, +0.0% ± 1.0 |
| Discipline tank | Berserking +0.2% ± 0.5, Eureka! -0.4% ± 0.8, Elune's Light -0.0% ± 0.2 | -0.0% ± 1.2, +0.6% ± 0.8, +0.9% ± 0.6 |
| Holy raid | Berserking +0.3% ± 0.3, Eureka! -0.1% ± 0.2, Elune's Light -0.1% ± 0.1 | -0.4% ± 0.3, -0.1% ± 0.2, +0.2% ± 0.2 |

| Dark Sacrifice (800 fights) | under 15% mana | under 30% (shipped) | under 50% | 30%, any health |
|---|---|---|---|---|
| Holy tank | +3.6% ± 0.4 | +3.7% ± 0.5 | +3.3% ± 0.3 | |
| Discipline tank | +1.8% ± 0.4 | +1.9% ± 0.2 | +2.0% ± 0.2 | |
| Holy raid | +0.5% ± 0.1 | +0.4% ± 0.1 | +0.3% ± 0.1 | -0.02% ± 0.00 against the 50% gate |

Dark Sacrifice pays where mana runs short (Dusksong +8.7%, Gharalis +5.9% on the Holy tank healer) and nothing where
it doesn't (Kathris). At 300 fights it cast under 80% mana did as well as under 30% (-0.2% ± 0.5 Holy, -1.1% ± 0.7
Discipline). No timing beat 30% by two errors, so all three presets take it.

### Downranking in sim/core

The heals now take their coefficients from the engine (`sim/core/downrank.go`, each heal's `Rank` and
`RequiredLevel`, Prayer of Mending's and Penance's heals a `DownrankLevel`); the priest's own
`downrankCoefficient` is gone. Measured on the tank presets of the time (healbench, 500 iterations, damage
carried), before and after the merge:

| | Onyxia | Broodlord | Magmadar | Ragnaros |
|---|---|---|---|---|
| Holy tank, before | 906 HPS, 1.242 | 931, 0.866 | 713, 2.075 | 729, 0.578 |
| Holy tank, after | 906 HPS, 1.244 | 931, 0.866 | 713, 2.075 | 730, 0.578 |
| Discipline tank, before | 594 HPS, 1.203 | 600, 0.876 | 479, 1.938 | 362, 0.563 |
| Discipline tank, after | 594 HPS, 1.219 | 600, 0.876 | 479, 1.938 | 362, 0.563 |

No change: the formula is the one the priest had (1 - 5% a level past 17 of the rank's learn level, from
level 60) and the bound ranks are high enough to keep most of their coefficient. The 0.016 on Discipline's
Onyxia is the merge's other changes (Human Spirit), not the coefficients.

### The 7 boss files, 1,000 iterations

`tools/healbench`, damage carried with no death, 1,000 iterations a sim, each boss at its own length, on
master after the 2026-11-04 fixes (the shipped knobs above) and the tank bench's change that day (tanks face
the boss: parries and blocks, parry haste). The tuning above ran before that change; re-checked after it, the
shipped gates still beat the whole-heal gate (share 1.0) by +0.007 (Holy tank), +0.028 (Discipline tank) and
+0.019 (Holy raid) mean carry. Tank role for the two tank healers, raid role for
the raid healer. "Damage carried" is the score; the other columns are at the file's own damage (x1.00), and an
OOM time in brackets is a projection past the fight's end. The other healers' numbers are in
`docs/healing_sim.md` (H3).

| Boss | Healer | Damage carried | EHPS | Overheal | EH per mana | OOM at |
|---|---|---|---|---|---|---|
| Onyxia | Holy tank | 1.379 | 492 | 35.6% | 4.09 | (284 s) |
| Onyxia | Discipline tank | 1.378 | 515 | 19.8% | 3.90 | (205 s) |
| Onyxia | Holy raid | 0.978 | 139 | 50.1% | 2.18 | (1657 s) |
| Broodlord | Holy tank | 0.930 | 521 | 34.8% | 3.95 | (408 s) |
| Broodlord | Discipline tank | 0.971 | 539 | 17.9% | 3.72 | (305 s) |
| Broodlord | Holy raid | 0.901 | 334 | 41.8% | 2.71 | (852 s) |
| Chromaggus | Holy tank | 0.955 | 651 | 30.3% | 4.48 | 124 s |
| Chromaggus | Discipline tank | 0.866 | 619 | 16.9% | 4.48 | 101 s |
| Chromaggus | Holy raid | 1.070 | 94 | 61.6% | 1.53 | (2903 s) |
| Golemagg | Holy tank | 1.969 | 421 | 37.4% | 3.83 | (410 s) |
| Golemagg | Discipline tank | 1.991 | 427 | 23.6% | 3.62 | (444 s) |
| Golemagg | Holy raid | 2.597 | 53 | 72.1% | 0.93 | (2666 s) |
| Magmadar | Holy tank | 2.104 | 389 | 38.2% | 3.66 | (402 s) |
| Magmadar | Discipline tank | 2.101 | 395 | 25.0% | 3.49 | (330 s) |
| Magmadar | Holy raid | 2.054 | 201 | 56.6% | 2.11 | (1644 s) |
| Ragnaros | Holy tank | 0.592 | 431 | 26.5% | 4.78 | (571 s) |
| Ragnaros | Discipline tank | 0.596 | 485 | 6.7% | 4.89 | (482 s) |
| Ragnaros | Holy raid | 1.308 | 312 | 54.9% | 2.33 | (1140 s) |
| Vaelastrasz | Holy tank | 0.906 | 930 | 30.1% | 4.85 | (154 s) |
| Vaelastrasz | Discipline tank | 0.927 | 968 | 10.0% | 5.20 | (121 s) |
| Vaelastrasz | Holy raid | 1.152 | 943 | 42.8% | 4.82 | (367 s) |

Mean carry: Holy tank 1.262, Discipline tank 1.261, Holy raid 1.437. With Prayer of Mending no longer
bouncing between the tank and the priest (fillers in the tank bench), Holy and Discipline are level on the
tank: Holy ahead on Onyxia, Chromaggus and Magmadar, Discipline on Broodlord, Golemagg, Ragnaros and
Vaelastrasz. Both run out of mana in the longer Chromaggus kills at carried damage (OOM without brackets:
Discipline at 101 s, Holy at 124 s, against a 115 s median); at 300 s Discipline runs out at 102 s on
Chromaggus and 210 s on Golemagg.

### The audit's findings (2026-11-04)

- healer_mechanics-20261104-5, fixed: the Vestments of Conviction 5-piece takes 1 s off Prayer of Mending's
  cooldown as well as Penance's (`sim/priest/item_sets_pve.go`; test `TestHealingPriestVestmentsOfConviction`).
  No preset wears it.
- healer_rotations-20261104-1, fixed: the Holy rotations drop Power Infusion (untalented) and the raid healer
  drops its unreachable Prayer of Healing, Renew, Inner Focus and Greater Heal lines (The presets, above).
- healer_rotations-20261104-2, not fixed: the Discipline tank healer's mana knobs (Tuning of 2026-11-04) made it
  last every fight at its own length on the bench of that morning, but with tanks facing the boss it runs out
  on Chromaggus again (101 s) and at 300 s on Chromaggus and Golemagg (Calls for the user).
- healer_fairness-20261104-2, fixed: heal gates 0.8 (Holy tank), 0.5 (Discipline tank, Holy raid).
- healer_fairness-20261104-3, fixed: the wand carries no stats; Power Infusion benched and not taken.
- healer_mechanics-20261104-10, the priest's part and the two core fixes: tests in
  `sim/raid_healing_priest_more_test.go` (rank tables, heal variance, Inner Focus, Power Infusion, Prayer of
  Mending's triggers and jumps, Renew, Blessed Recovery, Twilight Focus, the sets),
  `sim/raid_healing_priest_talents_test.go` (Spiritual Healing, Holy Specialization, Improved Healing, Mental
  Agility, Twin Disciplines, Divine Fury, Renewed Hope, Litany of Light, Holy Binding, Divine Aegis and
  Inspiration), `sim/raid_healing_core_test.go` (school crit on a direct heal, health following max health
  down) and the revived character suites `TestHoly` / `TestDisc` (`sim/priest/healing`, with raid damage).
  Two sim bugs they found are fixed: Litany of Light gave nothing back for a Penance cast as the fight's first
  heal (the channel had no spell code, `sim/priest/penance.go`), and Meditation overwrote the casting regen
  instead of adding to it, wiping Vestments of Transcendence's 3-piece (`sim/priest/talents.go`). Two checks
  can't fail by design and are kept as guards: Twin Disciplines on the shield and Renewed Hope on Renew.

## Calls for the user

Each has a default the sim uses now. Say the word and it changes.

1. **Divine Aegis: add to the shield or replace it.** A new crit tops the shield up to the limit (20 a level),
   as the tooltip's "up to" reads. Replacing it would make it a little weaker on a tank hit by bursts.
2. **Litany of Light: the fight's first heal counts, and "another heal" is by name.** Two ranks of Greater Heal
   are the same heal and give nothing back; Greater Heal after Flash Heal gives 5/10% back.
3. **Prayer of Healing is weak under Forever** (its ranks are the client's: 70753 kept them) and the raid
   rotation casts it after Flash Heal. Default: as the client.
4. **The gear is a mix.** The Forever priest guides list no items yet, so the synthetic set averages Wowhead's
   Classic healing priest pre-raid list with the Forever Restoration shaman list (gear_targets.md). Default:
   that mix, until a Forever priest list exists.
5. **Shadowfiend and Lightwell aren't in Forever's priest** (client 70753 has neither talent nor rank), so the
   sim has neither. Spirit of Redemption isn't simulated (a dead priest heals).
6. **A shield's rest at the fight's end is booked as nothing**, neither healing nor overheal, since the fight
   cut it off rather than the shield going to waste. Default: unbooked.
7. **Prayer of Mending jumps on a hit that does damage after shields.** A hit a Power Word: Shield absorbs
   whole doesn't trigger it, as in game for an absorbed hit ("Absorbed" isn't damage taken).
8. **Renewed Hope without Binding Heal.** The notes removed Binding Heal; Renewed Hope keeps its client spells
   (Flash Heal, Lesser Heal, Heal, Greater Heal, Penance on a Weakened Soul target).
9. **Holy Nova heals the party but deals no damage**: its damage on enemies within 10 yards is left out, as a
   healer stands back, and everyone in the party counts as in reach. None of the three rotations casts it.
10. **Spirit is 10% of the set's stat budget (standards 5), not the Classic priest list's 13%.** A priest
    heals off Spirit more than a shaman (Meditation, Spiritual Guidance), so the cap costs it some regen and
    healing. Default: 10%, as every set.
11. **Holy is the default build, Discipline a preset.** On the 2026-11-04 bench they're level on the tank
    (1.156 against 1.154 mean); Discipline wins four files of seven. Default: Holy stays the default.
12. **Notes-only values.** Two of the healing rules come from Blizzard's notes, not the client (standards 37):
    a Power Word: Shield can be replaced by an equal or higher rank (`ExtraCastCondition`, test
    `TestHealingPriestShieldReplaceRank`), and Binding Heal is removed (client 70753 still has its rows). Both
    are listed under "Notes-only values" in `orchestration/round_70753/priest.md`.
13. **The priest against the other healers** is H3 in `docs/healing_sim.md` now; this doc no longer repeats the
    shaman's numbers.
14. **Spec stays unlaunched** (the brief): `ui/healing_priest` builds, but isn't in the spec list.
15. **The healing priest's wand carries no stats** (healer_fairness-20261104-3), so slot 16 is level with the
    other healers' stat-less relics. Standards 1b gives a wand 21.3 points of its own, as the Shadow priest's
    and the mages' wands keep. Default: stat-less for the healer (worth 0.003 carry); say if the healers should
    instead all get 21.3 points in slot 16.
16. **The Discipline tank healer runs out of mana at carried damage** on Chromaggus (101 s, in the longer
    kills) and at 300 s on Golemagg (210 s) (healer_rotations-20261104-2). No mana knob tried reaches 300 s
    without losing about 0.05 mean carry; carried damage is the most the healer survives, so a mana plan that
    lasts there costs throughput everywhere else. Default: tuned for carry at the fights' own lengths.
17. **The heal gate is lower than the old "missing the whole heal"**: 0.8 for the Holy tank, 0.5 for the
    Discipline tank and the Holy raid healer. Half a Flash Heal missing on the most hurt is a looser trigger than
    a player would use, but it's what carries most here. Default: as benched.
18. **Prayer of Mending and Prayer of Healing crit 1.6 times as often** under Forever (HR9, 2026-12-21), measured from
    the logs with no source found; provisional until it is understood (docs/healing_sim.md, "Open: verify and
    understand"). Default: on.
