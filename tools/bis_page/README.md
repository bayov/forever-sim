# BiS page

Builds a spec's BiS page (today the "Enhancement Phase 1 BiS" artifact) into a folder ready to upload.

```sh
make sim/core/proto/api.pb.go          # once in a fresh checkout, so the Go tools build
python3 tools/bis_page/build.py --spec enhancement_shaman --out tmp/bis_page/out/enhancement_shaman \
    [--live-files LIST] [--refresh bulk,raids_sim | all] [--reuse] [--offline] [--wow DIR] [--jobs N]
```

The folder gets `index.html`, `tips.json` (tooltips), `icons.css` (every icon, inlined once) and
`manifest.json`. With `--live-files` (the live artifact's file list, JSON or one path a line), the manifest
also lists the live files to remove. The first build after the old pipeline removes the 491 `icons/*.jpg`
files and adds `icons.css`. Publish the three page files and remove the listed files in the same publish.

Other tools here:

- `compare.py LIVE_DIR OUT_DIR [--tab id]` diffs two builds tab by tab, ignoring whitespace and how icons are
  embedded.
- `screenshot.sh OUT_DIR SHOTS_DIR [tab ...]` takes one headless Chrome screenshot of each tab.
- Tests: `python3 tools/bis_page/tests/test_framework.py`, `test_tabs.py` and `test_planraids.py`.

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
- No game folder and no files outside the two repos. So it can run in a cloud session, if that session
  can clone the wow repo and reach Wowhead.

## Inputs, by kind

The spec's config is `specs/<spec>.json` (on top of `specs/_defaults.json`): title, status line, race and
professions, the loss unit and label, the hit cap toggle, the stat weights run, the tabs and one object per
tab.

From the repo, read on every build:

- The BiS list and its near sets: `ui/<spec>/bis/level60_phase1.bis.json`, `.sets.json`, `.effects.json`.
- The request: `tools/dps_report/req/...`. Talents come from its talent string. The talent trees come from
  `ui/core/talents/trees/` and `tools/forever_talents/client/`.
- The item db (`assets/database/db.json`) for names, icons and tooltips, and the raid loot inputs.

Committed next to the code, under `data/<spec>/`, because nothing else holds them:

- `player.json` is the user's gear export, which Plan and Raids sim against. Replace it when the gear
  changes. Bags and bank aren't in it, so items owned elsewhere go in the config's `plan.owned`.
- `consumables/slots.json` is the consumables config: slots, items, how each is valued, sim jobs and rules.
  It is long, so it has its own file.
- `consumables/items.json` holds the consumables' sources and prices. The research and auction house scans
  behind them were lost on 2026-12-12 and read back from the published tab. Update the prices by hand.

Cached steps (`bispage/steps/`, results in `tmp/bis_page/<spec>/steps/`). A step reruns when its inputs,
its code or the sim binary change. `--refresh` forces it, and `--reuse` keeps old results for quick layout
work:

| Step | What it runs | Fresh |
|---|---|---|
| `struct` | the BiS set's character sheet (`rotopt -print-stats`) | under 1s |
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

- BiS scores, Plan, Raids and Consumables measure DPS (`rotopt -eval`) and damage stat weights. A tank or
  healer needs a scoring mode for the swap sims (tank or healing flags and their score line), weights that
  count Stamina, Armor, avoidance or healing, and a matching `loss` unit and `min_gain`.
- The Trinkets tab's Auto Swap order assumes damage trinkets with uses and condition ranks.
- The hit view toggle only makes sense for melee hit (`hit_toggle: false` turns it off).
- The page holds one spec. A spec selector over several specs in one artifact is the next step.
