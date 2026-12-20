# wclsim

Sims real Warcraft Logs players on their own gear, to compare a boss's logs with the sim (first
for Ancient of Decay, Hyjal Summit, WoW Forever).

```bash
go run -tags with_db ./tools/wclsim -in players.json -out results.json   # kills.json next to it is read too
python3 tools/wclsim/summary.py results.json -o compare.md   # --min-parse 90
```

The summary's headline table takes the players who parsed 90 or better (the sim plays perfectly),
then splits the ratios by parse bracket (95+, 90-95, 75-90, below 75), overall and per spec. Each
ratio comes over the kill, over the player's active time, and against the log-buffs sim.

Run it from the repo root. Flags: `-iters` (1500, about 0.2% standard error), `-workers`, `-uptime`
(50: a buff counts from this percent), `-only <name>`, `-variation` (fight length, 0 s),
`-skip-specs` (tanks and healers).

`players.json` is a list of one player on one kill: `report, fight, name, class, spec, race,
kill_secs, boss_damage, total_damage, active_secs, pet_boss_damage, parse_pct, ilvl, gear
[{slot, id, enchant, temp_enchant, gems, bonusIDs?}], talents_raw, auras_at_pull, buff_uptime
[{id, name, pct}], boss_debuffs, raid_comp`. `boss_debuffs` can live per kill in `kills.json`
(a list with report and fight, or a map keyed `report:fight`).

## What each record gets

- **Base**: the DPS Report's request (`tools/dps_report/req`, no duty or encounter variant) of the
  class whose spec matches, nearest in talent points per tree and in weapons (two-hander, dagger,
  dual wield). Its rotation, consumes, professions, pet and raid buffs stay.
- **Gear**: the log's items in our slots (the log's slot is the inventory slot less one), its
  enchants (by effect ID, then by the spell that applies it, then the same effect for another slot,
  then the client's stat-only enchant as bonus stats), random suffixes from `bonusIDs`, and weapon
  stones and oils. A rogue's poison from the log goes in its options. A rogue or shaman keeps the
  preset's stone or oil, since the log shows one temporary enchant a weapon and a poison or weapon
  spell hides it.
- **Talents**: the log's `talentTree` (TraitNodeEntry IDs, mapped through the client's
  TraitDefinition to the talent's spell and so onto `ui/core/talents/trees`), or a talent string;
  otherwise the preset's.
- **Race**: the log's when it has one, else the preset's. Warcraft Logs gives none for Forever.
- **Fight**: the kill's length, against the report's level 63 boss (3731 armor). The repo has no
  armor for Ancient of Decay.
- **Two sims**: with the preset's buffs and consumables, and with the log's. In the second, a
  raid buff or consumable is on when it was on the player at the pull (`auras_at_pull`) or up
  `-uptime` percent of the kill (`buff_uptime`), and a boss debuff from `-uptime`. Well Fed keeps
  the preset's food (Forever's foods aren't told apart). When `buff_uptime` holds none of the raid
  buffs the player had at the pull, it's their own buffs only, so the in-combat raid buffs
  (shouts, totems, paladin auras, Trueshot, Leader of the Pack) keep the preset's;
  `-strict-uptime` turns them off instead. A list with fewer than two auras we map counts as no
  data and keeps the preset's.
- **Pets**: with no `pet_boss_damage` the ratio is against the sim's owner alone (`compared_to`).

Each result says what fell back (`fallbacks`), which enchants and items were left off, and which
log auras we couldn't map.
