# Healer gear scripts

The Restoration shaman's healer stat mix and synthetic set (orchestration/gear_targets.md, Healers;
standards 35). Copy and adapt them per healer spec.

- `bis_parse.py`: reads a Wowhead guide page's slot tables (`[h3 toc=...]` with ranked `[item=...]` rows).
- `shaman_restoration_mix.py FOREVER_GUIDE.html CLASSIC_GUIDE.html`: each slot's first BiS pick of both
  guides, priced at the standards 1b weights with healing on top of spell power at 0.45, and their average.
  Run from the repo root (it reads assets/database/db.json). The Classic picks are listed by hand in it.
- `shaman_restoration_synth.py`: the set from the row's shares: each piece's lines by hand, an IPF pass to the
  shares, each piece's shape fixed within itself, the staff taking what the set still needs.

Fetch the guide pages with tools/database/forever_wowhead/wowhead.py (`Wowhead().page(path)`), never curl;
the pages are cached in ~/.cache/wow-data/wowhead/pages for 7 days.

The Holy paladin's (docs/healing_paladin.md):

- `paladin_holy_mix.py FOREVER_GUIDE.html`: the Classic pre-raid Holy paladin list priced the same way (the
  Forever Holy guide lists no items yet; the script checks it still has none).
- `paladin_holy_synth.py`: the set, plate pieces and a caster main hand and held off-hand in place of the staff.
- `paladin_holy_requests.py`: the healbench requests, UI rotations and gear set from one set of knobs;
  `--out FILE --role tank|raid --set key=value` writes one variant for tuning.

## Rotation variants and screens (the logs' habits, HS3)

orchestration/tankheal_logs_plan/heal_score.md (G5-G7, HS3): the Warcraft Logs healers' habits as switches, off in
every shipped preset, for the re-tunes (HS4-HS7) to screen.

- `variants.py list [PRESET]` lists each preset's switches; `variants.py write PRESET DIR SWITCH ...` writes
  `DIR/PRESET__SWITCH.json` (and `PRESET__base.json`, the shipped request byte for byte); `a+b` combines switches
  and a bare `knob=value` is a one-off. `variants.py check` (and `python3 -m unittest
  orchestration/tools/healers/test_variants.py`) fails unless every base is the shipped request and every switch
  changes its request. Every preset also takes `stopcast=X` (the player's StopCastOverheal, which the
  bench keeps: none is the bench's 0.5, a negative value never cancels; healbench's -stopcast overrides every healer's), `cons_KEY=VALUE`, `race=` and
  `talents=`.
- The switches are knobs of the class generators: priest_tuning/rots.py (`renewmh`, `renewmhshare`, `renewrank`,
  `pwsmh`, `pwstanks`, `pwstanksgate`, `innerfocus=none`, beside its older `order`, `pws`, `share`, `gate` ...; the
  priest also takes `mh_enchant=ID`, the main hand's enchant, 1248757 Insight), druid_restoration_apl.py
  (`wg_first`, `rj_first`, `tank_wg`), paladin_holy_requests.py (`fol_fit`, `vigil_target`), and
  shaman_restoration_variants.py, which edits the shaman's hand-kept APL (`ch`, `ch_scale`, `chR_scale`, `hw_low`,
  `lhw_low`, `rt_mh_low`, `rt_mh`; HS7's `tank`, `lhw_mana`, `lhw_gate`, `hw_gate`, `hw_ranks`, `mt`, `ns`, `fast`,
  `ws`, `ch_before_hw`, and `mh_enchant` on the player). The shipped knobs come from priest_tuning/presets.sh, `DRUID_SHIPPED` in
  variants.py, the paladin generator's defaults and the shaman's request.
- `druid_restoration_ship.py [tank|raid] [cons_KEY=V|enchant_mh=ID ...]` writes the druid's shipped requests and UI
  APLs from `DRUID_SHIPPED`, keeping the consumables and enchant given (HS5).
- `screen.py PRESET [SWITCH ...] [--roles tank,raid] [--bosses ...] [--iters 300] [--seed 101] [--out DIR]` runs
  healbench -carry on each role and boss with the base and every variant together (the same fights), and prints each
  switch's carry gain over the preset per boss, per role (the bosses' mean, errors in quadrature over their count)
  and over both roles, with the paired error and z; it keeps a change only over z 2 (screen at 300 fights, confirm
  at 800 on seed 202). Raw tables, requests and screen.json go to `--out` (default under the temp dir).
  It runs healbench at GOMAXPROCS 2 (`--procs`): a 50-fight, one-boss, two-role run of 4 switches took 2 minutes, so a
  full 300-fight, four-boss, two-role screen is about 15-20 minutes a switch.
- Some switches do nothing in one role by design: the tank lines (`pws_tank`, `pws_tanks`, `tank_renew`) in the
  raid role, which has no tanks; mana gates (`pws_blanket`, `fol_share`) while mana never falls under them. The
  Discipline talents have no Prayer of Mending, so it has no `pom` switch. The game's "3+ of a party hurt" (Prayer of
  Healing, Wild Growth, Chain Heal rank 3) has no APL value; the switches stand in with the most hurt missing more
  of the heal (`pohshare=1.5`, `ch3_scale`).

## Racial lines (R-RACIAL, 2026-12-21)

`racials.py` writes every healer rotation's racial lines, one a racial the class's races can have, for every race (a
line for a spell the race lacks is dropped on load, with a warning): the racial cooldowns (Berserking, Elune's Light,
Eureka!, Blood Fury) by the knob `racials=auto|cd|window|off` or one at a time (`berserking=`, `elune=`, `eureka=`,
`bloodfury=`), shipped `cd` (on cooldown, as the autocast did); the Undead priest's Dark Sacrifice (`darksac=0.3`,
`darksachp=0.5`); the Dwarf's Stoneform (`stoneform=X`, shipped off). rots.py, druid_restoration_apl.py,
paladin_holy_requests.py (Stoneform only) and shaman_restoration_variants.py call it; the measurements are in the
class docs' Racials sections.
