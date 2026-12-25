# wclsim

Sims real Warcraft Logs players on their own gear, to compare a boss's logs with the sim (first
for Ancient of Decay, Hyjal Summit, WoW Forever).

```bash
python3 tools/wclsim/coverage.py players.json -o players.json --budget 100   # time on the boss, optional
go run -tags with_db ./tools/wclsim -in players.json -out results.json   # kills.json next to it is read too
python3 tools/wclsim/summary.py results.json -o compare.md   # --min-parse 90
```

The summary opens with a per-spec table at 95+ parses (ratio, log-buffs ratio, coverage, the ratio
at coverage, Windfury Totem uptime), then the players who parsed 90 or better (the sim plays
perfectly), then splits the ratios by parse bracket (95+, 90-95, 75-90, below 75), overall and per
spec. Each ratio comes over the kill, over the player's active time, against the log-buffs sim,
and against it at the player's coverage.

Run it from the repo root. Flags: `-iters` (1500, about 0.2% standard error), `-workers`, `-uptime`
(50: a buff counts from this percent), `-only <name>`, `-variation` (fight length, 0 s),
`-skip-specs` (tanks and healers).

`players.json` is a list of one player on one kill: `report, fight, name, class, spec, race,
kill_secs, boss_damage, total_damage, active_secs, pet_boss_damage, parse_pct, ilvl, gear
[{slot, id, enchant, temp_enchant, gems, bonusIDs?}], talents_raw, auras_at_pull, buff_uptime
[{id, name, pct}], boss_debuffs, raid_comp, abilities [{guid, name, total, hitCount, missCount,
uses, actor, actorType}], actor_id, coverage, coverage_kind`. `boss_debuffs` can live per kill in `kills.json`
(a list with report and fight, or a map keyed `report:fight`).

## What each record gets

- **Base**: the DPS Report's request (`tools/dps_report/req`, no duty or encounter variant) of the
  class whose spec matches, nearest in the talents that teach an ability (the client tree's
  `passive: false`: Mutilate, Hemorrhage, Bloodthirst...; each one the log and the preset disagree
  on weighs 15 points), then in talent points per tree and in weapons (two-hander, dagger, dual
  wield). Its rotation, consumes, professions, pet and raid buffs stay. When the preset still lacks
  one of the log's ability talents, `fallbacks` says so ("rotation: ...") and the summary lists them.
- **Gear**: the log's items in our slots (the log's slot is the inventory slot less one), its
  enchants (by effect ID, then by the spell that applies it, then the same effect for another slot,
  then the client's stat-only enchant as bonus stats), random suffixes from `bonusIDs` (a
  school's spell damage too, ItemModType 84 to 89, as "of Shadow Wrath" gives it), and weapon
  stones and oils. A rogue's poison from the log goes in its options. A rogue or shaman keeps the
  preset's stone or oil, since the log shows one temporary enchant a weapon and a poison or weapon
  spell hides it.
- **Talents**: the log's `talentTree` (TraitNodeEntry IDs, mapped through the client's
  TraitDefinition to the talent's name, its override name or its spell's, and so onto
  `ui/core/talents/trees` by name, then by spell ID), or a talent string; otherwise the preset's.
  The name comes first because the trees' spell IDs aren't all the client's (they keep the IDs they
  were first made with). `unmapped_talents` lists the log's talents with no place in the tree.
- **Race**: the log's when it has one, else the preset's. Warcraft Logs gives none for Forever.
- **Fight**: the kill's length, against the report's level 63 boss (3731 armor). The repo has no
  armor for Ancient of Decay. No raid damage: the report's presets hit the player twice a minute
  for 1500 (an encounter assumption, which gives a warrior rage and Enrage), but Ancient of Decay
  hits no DPS warrior, so wclsim sets `raid_damage_hits_per_minute` to 0. The report keeps it.
  Hyjal Summit is outdoors in forest, so the encounter's `outdoor_terrain` is Forest (Jewel of the
  Guard Captain and Cleansed Vilebranch Icon give 16 more spell power there). The sim reads a
  terrain as outside a raid instance, where world buffs work, so wclsim takes them off: they do
  nothing in Hyjal.
- **Two sims**: with the preset's buffs and consumables, and with the log's. In the second, a
  raid buff or consumable is on when it was on the player at the pull (`auras_at_pull`) or up
  `-uptime` percent of the kill (`buff_uptime`), and a boss debuff from `-uptime`. Well Fed keeps
  the preset's food (Forever's foods aren't told apart). When `buff_uptime` holds none of the raid
  buffs the player had at the pull, it's their own buffs only, so the in-combat raid buffs
  (shouts, totems, paladin auras, Trueshot, Leader of the Pack) keep the preset's;
  `-strict-uptime` turns them off instead. A list with fewer than two auras we map counts as no
  data and keeps the preset's.
- **Shaman totems** (physical specs: Arms, Fury, every rogue and hunter, Retribution,
  Enhancement, Feral): Forever's combat log writes no aura for Strength of Earth, Grace of Air or
  Windfury Totem, only their SPELL_SUMMON, so `buff_uptime` never has them. Windfury Totem's proc
  does show, as a "Windfury Totem" strike on the player who swung. With the player's `abilities`
  (their DamageDone table by ability), the log-buffs sim has Windfury Totem on when there is any
  such strike and off when there is none, and Strength of Earth follows it: we assume the shaman
  who drops Windfury drops the earth totem for the same party. Grace of Air shares the air slot
  with Windfury under Forever, so it's on only when the kill has two or more shamans (its players
  in `-in`, healers too, or its `raid_comp`). A hunter shows a strike only when it melees, so one
  in a shaman's party who never swung reads as off. Without `abilities` the totems keep the rule
  above.
- **Windfury Totem uptime**: the proc is a flat 20% per landed main hand hit, white or special,
  with a 100 ms cooldown; Execute rolls twice (`sim/core/buffs.go`). So `wf_uptime` is the log's
  strikes over 20% of the player's eligible hits (`log_wf_eligible`): the landed main hand white
  swings (the log's Melee less the off hand's share, which comes from the sim's off hand and extra
  swings per swing slot, so from the weapon speeds), and the landed main hand specials, Execute
  twice, Mutilate's main hand half, Shank, Seal of Command's procs and Judgement of Command
  (EV-0008), and the attacks the damage table can't show landing (Sunder Armor, Rupture, Garrote,
  Death Mark) as their uses less their misses. The sim has no share of a
  totem, so under 99.5% the log-buffs sim runs again without Windfury and `sim_log_buffs` is the
  two weighed by the uptime (`sim_log_buffs_wf_on`, `sim_log_buffs_wf_off`).
- **Pets**: with no `pet_boss_damage` the ratio is against the sim's owner alone (`compared_to`).

## Swing uptime

With `abilities` (and `actor_id`, the player's actor, to leave its pets' rows out), each physical
spec's result has `log_swings` and the log-buffs sim's `swings` (per iteration), counted the same
way on both sides: every outcome (hits, crits, glancing blows, misses, dodges, parries).

- The log's "Melee" is the player's SWING_DAMAGE and SWING_MISSED: both hands, and the extra
  swings of Hand of Justice, Sword Specialization, Reckoning and the like. Windfury Totem's proc is
  no swing under Forever but a strike of its own (the user's log of 2026-12-12: 288 of 304 had no
  swing of the same player in the next 0.5 sec), so the sim's Windfury Totem extra swings (its
  "Windfury Attack" procs) come off its white swings.
- Heroic Strike, Cleave, Maul and Raptor Strike take a main hand swing's place, and players queue
  fewer than the sim, so `melee_uptime` is swing slots, white swings plus those, log over sim;
  `white_swing_ratio` is the white swings alone. Windfury Weapon's strikes count on neither side.
- A hunter's `ranged_uptime` is Auto Shots, log over sim.
- `log_wf_per_hit` and `sim_wf_per_hit` are Windfury Totem strikes per eligible hit (above), the
  sim's counted on its own metrics (its main hand and extra swings' landings, and its specials by
  the client's spell names).

The sim's swing count is the log-buffs sim's, since its haste buffs change it.

Each result says what fell back (`fallbacks`), which enchants and items were left off, and which
log auras we couldn't map.

## Time off the boss

`coverage.py` measures how much of each kill a player spent on the boss, from one events query
per kill (every friendly's casts and begincasts, melee swings and Auto Shots, landed or avoided;
one to three points on Forever, cached). It stops on a BudgetError and never retries a 429.

- Melee specs: melee swings and casts, each covering the next max(2.5 s, 1.5 times the median
  swing gap). A gap past that is time off the boss (moving, dead, out of range).
- Hunters: Auto Shots, melee swings and casts, the same way with the Auto Shot gap.
- Casters: begincast to cast, an instant a 1.5 s GCD, a channel its length or up to the next
  cast (Mind Flay, Wrack, Drain Life...). Gaps under 1 s count as covered: that's latency, not
  time off the boss.

`ratio_coverage` is the log-buffs ratio at that coverage. A melee spec's log-buffs sim runs again
out of melee range for the same share of the kill (`Encounter.pvp_melee_downtime`: random 1 to
10 sec stretches with no white swings or melee abilities, `coverage_method: "sim"`), and its loss
is laid on the uptime-weighed log-buffs DPS. The sim has no time off target for casters or
hunters, so their ratio is divided by the coverage (`"divided"`).

## Tanks

`-tank-requests DIR` turns tank records (`tools/warcraftlogs/wcltanks.py measure` or `avoid`: class, boss, gear,
talents) into tank bench requests and sims nothing: each is its class's `tools/tankbench/req/<class>_<spec>_<setup>.json`
(`-tank-preset`, Balanced by default) with the log's gear, enchants, suffixes and talents put on as above, world buffs
off, named `<boss>__<name>_<report>_<fight>.json`, with a `manifest.json` of what fell back. tankbench sims them on the
boss's encounter file, and `wcltanks.py sim --manifest` reads its `-dump` back:

```bash
go run -tags with_db ./tools/wclsim -in log_tanks.json -tank-requests treq
go run -tags with_db ./tools/tankbench -iters 300 -labeled -dump dump -encounter tools/encounters/kathris.json treq/kathris__*.json
python3 tools/warcraftlogs/wcltanks.py sim dump --manifest treq/manifest.json -o sim_tanks.json
```

## Healers (`wclsim heal`, healers.go)

```bash
python3 tools/warcraftlogs/wclheal.py --budget 100 fetch --encounter 3345 -o heal_logs.json
go run -tags with_db ./tools/wclsim heal -in heal_logs.json -out heal_sims.json -roles both,raid,tank
go run -tags with_db ./tools/wclsim heal -presets -out heal_presets.json      # the presets as they ship
python3 tools/warcraftlogs/wclheal.py compare heal_logs.json heal_sims.json --presets heal_presets.json
```

Each log healer is simmed as the healbench preset of its class and spec for the role (`tools/healbench/req`,
the `_raid` request outside the tank role; a Discipline priest is the Holy one outside the tank role), with the
log's talents and gear (the mapping above) and the preset's rotation, consumables and race, in the healing bench
(`tools/healscore`: the mixed team at the logs' healer count, the stand-ins, the boss file of its encounter) at
the logs' damage. Roles: `tank` and `raid` are the bench's scored roles; `both` is the raid's healers on the tanks
and the raid at once, as the logs' healers heal. The results hold the scored healer's healing by action (raw,
overheal, crits, ticks, casts, cast time, on the tanks, itself or the rest), its mana spent and gained by source,
time out of mana, aura uptimes, its sheet (core.ComputeStats) and the team's healing, damage taken and deaths.
`FOREVER_DATE=2026-12-14` sims the game before the December 15 class tuning, for logs from before it.
