# BiS page

Builds a spec's BiS page (today the "Enhancement Phase 1 BiS" artifact) into a folder ready to upload.

```sh
make sim/core/proto/api.pb.go          # once in a fresh checkout, so the Go tools build
python3 tools/bis_page/build.py --spec enhancement_shaman --out tmp/bis_page/out/enhancement_shaman \
    [--live-files LIST] [--refresh bulk,raids_sim | all] [--reuse] [--offline] [--wow DIR] [--jobs N] \
    [--gear-from-game [GAME_DIR] | --gear-from-snapshot [FILE]]
```

The folder gets `index.html`, `tips.json` (tooltips), `icons.css` (every icon, inlined once) and
`manifest.json`. With `--live-files` (the live artifact's file list, JSON or one path a line), the manifest
also lists the live files to remove. The first build after the old pipeline removes the 491 `icons/*.jpg`
files and adds `icons.css`. Publish the three page files and remove the listed files in the same publish.

Other tools here:

- `compare.py LIVE_DIR OUT_DIR [--tab id]` diffs two builds tab by tab, ignoring whitespace and how icons are
  embedded.
- `screenshot.sh OUT_DIR SHOTS_DIR [tab ...]` takes one headless Chrome screenshot of each tab. `WIDTH=360`,
  `NAME=neck_bis` and `SHOT_JS="..."` (clicks after the tab opens) take one view of one tab.
- Tests: `python3 tools/bis_page/tests/test_framework.py`, `test_tabs.py`, `test_planraids.py`,
  `test_mygear.py`, `test_itemtips.py` and `test_presets.py`.

## What it needs

- This checkout, with Go and Python 3. The sims use `rotopt` and `wowsimcli`, built from this checkout into
  `tmp/bis_page/bin`.
- The wow repo (BayovCore), default `~/workspaces/wow/deploy`, or `--wow`. Four files are read:
  `bayovui/generated/statweights.json` (stat weights for BiS scores and consumables),
  `bayovui/addons/BayovWikiDungeons/Data.lua` and `bayovui/addons/BayovCore/UpgradesBiSData.lua` (drop
  sources, turn-ins and prices for Plan and Raids), and `bayovui/data/wiki/raidloot.json`.
- Network on the first run: Wowhead Forever tooltips (`nether.wowhead.com`, desktop user agent), icons from
  `wow.zamimg.com`, and the Forever client tables from wago.tools if they aren't in `~/.cache/wow-data`
  yet (tools/sources/wago.py). Everything fetched is kept in `tmp/bis_page/shared`, so later runs (and
  `--offline`) work without it.
- No files outside the two repos, except what it reads from the game folder: the auction scans (below) and,
  with `--gear-from-game`, the gear. `--gear-from-snapshot` reads both from the wow repo's copy instead, so
  it can run in a cloud session, if that session can clone the wow repo and reach Wowhead. Without either it
  still builds, with the notes' own prices.

## Auction house prices in the notes

The list's notes carry prices ("On AH ~296g", "pattern on AH ~91g", "Sewing Machine on AH ~14g"). Each
build reads the newest price of every item from the auction scans in `BayovAuctionData.lua` (every account
under `_forever_/WTF/Account` of the game folder, read-only), or with `--gear-from-snapshot` from the
snapshot's `ah_prices.json`, and writes it into the notes, caveats and details (`bispage/ahprice.py`, which
BayovCore's `bis.py` uses too). The note's words say which item a price is for: the entry itself, its
recipe ("Pattern: <name>", "Formula: <name>"), an Arcanum's Libram, the cheapest other roll, or the item
named just before the price (by the client's item names in `assets/db_inputs/forever_client_items.csv`).
Prices of anything else (vendors, quests, mats) and items with no scan keep the note's price. The snapshot
has no random suffix rolls, so their prices stay too. The build log lists each price it changed.

An enchant or armor kit row shows what its reagents cost instead of its note (`bispage/mats.py`): the
reagents come from BayovCore's `ProfessionsData/forever.lua` in the `--wow` checkout, the prices from the
same scans. The tooltip has each reagent's price and the note.

## Inputs, by kind

The spec's config is `specs/<spec>.json` (on top of `specs/_defaults.json`): title, status line, race and
professions, the loss unit and label, the cap toggles (`hit_toggle`), the stat weights run, the tabs and one object per
tab.

From the repo, read on every build:

- The BiS list and its near sets: `ui/<spec>/bis/level60_phase1.bis.json`, `.sets.json`, `.effects.json`.
- The request: `tools/dps_report/req/...`. Talents come from its talent string. The talent trees come from
  `ui/core/talents/trees/` and `tools/forever_talents/client/`.
- The item db (`assets/database/db.json`) for names, icons and tooltips, and the raid loot inputs.

Committed next to the code, under `data/<spec>/`, because nothing else holds them:

- `player.json` is the user's gear export, which Plan and Raids sim against and the BiS tab compares with
  (My gear). Replace it when the gear changes. Bags and bank aren't in it, so items owned elsewhere go in
  the config's `plan.owned`, with `plan.owned_where` (bags or bank, for the BiS tab's badges) and
  `plan.owned_date`.

## The user's gear from the game

`--gear-from-game [GAME_DIR]` (default `/mnt/d/Gaming/World of Warcraft`) reads the newest worn gear, bags
and bank from BayovCore's SavedVariables instead of `player.json` and the config's owned list. It only
reads the game folder. It finds the character by the GUID in `player.json`:

- Worn gear: `BayovExportHistory.lua` (the login snapshots and gear swaps). The records go into a scratch
  archive in the cache and `logcheck -player-out` builds the player, the way `player.json` was made.
- Bags and bank: `BayovCoreDB.modules.inventory.chars[<name>]` in `BayovCore.lua`, with the name looked up
  by GUID in `BayovLedgerData.lua`'s register.

Trinket gains are over the two best trinkets the user owns, not the worn ones (docs/user_rulings.md). The
`trinkets` step picks the pair and `swapsim.base()` puts it on, so Plan, Raids and the BiS tab all follow it.

WoW writes these files only on /reload, logout or exit. The gear changes the swap sims' inputs, so
`bulk` and `raids_sim` rerun (about 15 minutes). To keep the gear, copy
`tmp/bis_page/<spec>/game/player.json` over `data/<spec>/player.json` and the owned lists into the config.

A cloud session has no game folder, so it passes `--gear-from-snapshot [FILE]` instead. That reads the
same gear, bags and bank from the wow repo's game snapshot, `<wow>/bayovui/data/game_snapshot/<guid>.json`
(pass `--wow <your wow clone>`). The note prices then come from the snapshot's `ah_prices.json`. `local-sim`
makes the snapshot on the user's PC with the wow repo's `bayovui/build/gamesnapshot.py` and pushes it, and
refreshes it when a session asks (docs/spec_sessions.md).
- `consumables/slots.json` is the consumables config: slots, items, how each is valued, sim jobs and rules.
  It is long, so it has its own file. A rotation without `autocastOtherCooldowns` only uses what it lists, so a job
  for such a use needs `"cast"`, or it sims as worth 0.
- `consumables/items.json` holds the consumables' sources and prices. The research and auction house scans
  behind them were lost on 2026-12-12 and read back from the published tab. Update the prices by hand.

Cached steps (`bispage/steps/`, results in `tmp/bis_page/<spec>/steps/`). A step reruns when its inputs,
its code or the sim binary change. `--refresh` forces it, and `--reuse` keeps old results for quick layout
work:

| Step | What it runs | Fresh |
|---|---|---|
| `struct` | the BiS set's character sheet (`rotopt -print-stats`) | under 1s |
| `trinkets` | every pair of the ranked trinkets the user owns, in their gear (n(n-1)/2 runs at 4x iterations) | about 12 min on 4 cores |
| `bulk` | one swap sim of the user's gear per list entry (137 runs) | about 5 min |
| `raids_sim` | one swap sim per raid drop candidate (about 220 runs) | about 8 min |
| `cons_sims` | one sim per consumable change (49 runs at 100k iterations) | 5 to 15 min |
| `casts` | uses per fight of each consumable (`wowsimcli`, 9 runs) | 1s |

The fresh times were measured with other sims sharing the 16 cores. A full fresh build takes about 15 to
30 minutes. A cached build takes about 10 seconds.

## After a game update or a sim change

Rebuild the BiS list first (its DPS and ranks are read as they are), then run the build. Any sim change
reruns the sim steps by itself, because the binary is part of their inputs.

## Adding a spec

Add `specs/<spec>.json` with its list, request, player export and tab objects, and data under
`data/<spec>/`. The tab code reads everything spec specific from the config. Limits today:

- Swap sims (`rotopt -eval`) score a tank or healer list by its own score (`bispage/bench.py`, below). Plan and Raids
  haven't been tried on either and need a matching `min_gain`. The other tabs work for any score.
- The Trinkets tab's Auto Swap order assumes damage trinkets with uses and condition ranks.
- The cap toggles (Hit, and Exp when the stat weights run has an expertise cap) only make sense for melee
  hit and expertise. `hit_toggle: false` turns both off.
- The page holds one spec, or one spec's presets (below).

### Presets

A spec with several lists (Protection Warrior's Balanced, Max threat and Max survival) has `presets`: a list of
`{key, label, list, request, ...}`. Each one's fields go on top of the spec's, and its objects (`talents`, `bis`)
add to the spec's own. Every tab is built once per preset, and a selector shows one at a time
(`bispage/presets.py`). `status` gets `{presets}`, each preset's label and score.

Protection Warrior's page is its own artifact, private to the user: slug ae38f7b6-bae7-41cf-b1d9-bbaa88364471, link
claude.ai/artifact/NWoDywHaoYyuMqprFZvXZr. Republish that one, never Enhancement's.

### A list that isn't scored in DPS

- `weights_run: "shortlist"` takes the Score sort from the list's own `.shortlist.json`, which `bis_phase0.sh`
  writes with the list: each item's measured points under and over 8% hit, in the list's unit.
- `loss.unit` is the word after a number ("pts"), and `fight` says what the score is measured on.
- The scale is the sim's (`tankscore.ScoreScale`), so lists and sims arrive scaled. The config holds only the labels.
- A tank list's sims take their flags from the list's `spec`: its preset's weight from
  `tools/rotopt/phase0_specs.json` and the bosses from `tankheal.py`.
- `consumables` for such a list: `gold_points` (the slider prices this many points, since 1% of a score with an
  arbitrary zero means little), `min_gain` over the sims' noise, `ah_prices` (prices from the build's auction scan)
  and, in the slots file, `cur_from_request` (each preset's own request says what the list uses).
- `tank_weights.py --spec <spec>` measures the stat weights of each preset's BiS set in score points
  (`<list>.weights.json`), which BayovCore's level 60 tank weights read.
- Without `player` and `plan` the page has no My gear. `--gear-from-snapshot` then only takes the prices.

### A healer's list

Its score is the damage carried on the bosses, times `tools/rotopt/heal_scale.json`, in the list's roles (Holy tank and
raid, Discipline tank). It moves only when someone dies, so small changes are noisy and get their own ways:

- The consumables and the stat weights are scored by one `rotopt -heal-variants` run, every variant on the base's fights
  at the base's reference (`bench.heal_scores`). The error of each difference comes with it.
- `heal_weights.py --spec <spec>` measures the stat weights with big steps into `<list>.weights.json`.
  `weights_run: "weights"` makes them the Score sort, stats alone: a healer's procs and uses are smaller than the noise
  the shortlist measures them with. BayovCore's level 60 healer weights read the same file.
- Holy's raid role sims on its own request (`raidReqFile` in `tools/rotopt/phase0_specs.json`), so a consumable job goes
  on both, and the tab marks what either one uses.
