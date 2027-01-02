# User rulings

These are the user's rulings on BiS lists, gear, enchants, consumables, the searches behind
them and the pages that show them. They win over any default in code, skills or other docs.
When the user rules on something new, add a line here with the date.

## Characters and factions

- Every BiS answer is a Horde one. Alliance-only items are out of every gear search (user, 2026-09-22).
- The shaman is an Orc, the paladin and the rogue are Undead, and the priest is Undead too (user,
  2026-09-22, rogue 2026-09-23, priest 2026-12-31).
- The shaman has Engineering and Leatherworking, the paladin Blacksmithing and Enchanting, the
  priest Enchanting and Tailoring, and the rogue Leatherworking with the second profession open
  (user, 2026-09-29, shaman 2026-10-06, priest 2027-01-01). The priest's lists are made with them
  (`professions` in `tools/rotopt/phase0_specs.json`), so Truefaith Vestments are open.
- Crafted gear from a profession the character doesn't have is allowed only when it binds on equip,
  because then we can buy it (user, 2026-09-29).
- Any Orc race comparison for rogue or Enhancement also gets an "Orc (axe)" row with the best axe of
  the same tier equipped (a two-hander for the shaman), so Axe Specialization shows (user, 2026-09-17).

## Item pool and feasibility

See [bis_lists.md](bis_lists.md#the-item-pool) for how the pool works.

- Never drop a candidate item silently. Keep it, mark it doubtful with a reason, and check the marked
  ones by hand. When a filter is added to the item pipeline, count what it removes and say so (user, 2026-09-22).
- Gear whose availability is unsure is used, not asked about. It goes in as doubtful with a note
  saying what is unsure (user, 2026-11-23).
- Gold alone is never a reason to call an item doubtful. Alterac Valley rewards are available, not
  doubtful (user, 2026-12-06).
- Items Forever doesn't have (`out` in the hand check) are left out of the search, not only tagged (user, 2026-11-12).
- There is no acquisition budget. Any item obtainable in the phase is fair, Exalted rewards and long
  grinds included, whatever it costs in gold. This replaced the Exalted no-pick, the 30g per DPS gold
  line and the owned-item exception (user, 2026-12-06).
- PvP rank gear counts, the rank 14 weapons included: the lists rank it and may pick it. It is open
  from Phase 1, each piece only to the faction whose rank sells it (user, 2027-01-02).
- The Phase 1 list is the phase's final list, with every unlock assumed: all reputations (Revered with
  Guardians of Hyjal included), all recipes and all three raids farmed. It honours no skipped items or
  pins. Phase 0 lists stay only as a reference (user, 2026-12-10).
- Crafted Tier 1 pieces share the "Artisan's Tier" limit of 1 worn, or 2 with Rousing Seed Pod. Phase 1
  lists use the limit of 2. Raid tier pieces from tokens have no cap (user, 2026-12-10).
- Darkmoon Faire cards count as available (user, 2026-11-13).
- Every Five Thunders piece is available, since they come from Mokvar's upgrade quests. The BiS page
  lists the base pieces under the bosses that drop them (user, 2026-11-20).
- Lists are ranked against a level 63 boss (user, 2026-11-13).
- When a two-hander is the pick, the off hand list stays empty (user, 2026-11-13).

## Ranking and list numbers

- A list scores everything but the uses on a 170s fight, because there's little or no time to regen
  mana between fights (user, 2026-11-20, 170s since 2026-12-21). See [How uses count](bis_lists.md#how-uses-count).
- The dungeon ranking values each use on a 90s fight, for the short pulls and the 30s equip cooldown
  of a swapped in usable item (user, 2026-11-20). Changed on 2027-01-01 (below) for every spec with
  no dungeon list of its own. Enhancement's dungeon list still follows it.
- The one list of each DPS spec values each use on the DPS Report's own fight length (170s, the
  request's `encounter.duration`), the fight it is the report's gear for. We don't double the sims
  with a second trinket ranking or trinket swaps in the report: BayovCore's Auto Swap values each
  use for the next fight's length in game ("use same fight length we sim ... No need for trinket
  swaps in report", user, 2027-01-01).
- The two picked trinkets of a list are the mainstays: what you wear all the time. They may have a use.
  Some trinkets are only swaps for when their conditions hold: Chained Essence of Eranikus (10455),
  Cannonball Runner (13382), Smokey's Lighter (13171), Barov Peasant Caller (14022) and Everlook
  Pathcarver (274759). They do almost nothing until pressed. No list picks one, the user's own lists
  included, and no DPS Report build of either faction wears one. The next best trinket takes its place
  ("I consider eranikus to be a 'swap' I can use when conditions are met", user, 2027-01-01). Every list
  still ranks them and marks the conditions they win under, for Auto Swap and the usables. They are
  `noPick` in `tools/rotopt/phase0_content.json`, and `tools/dps_report/no_pick.py` stops a report run or
  publish with a build that wears one or a list that picks one. Blackhand's Breadth stays a mainstay (user, 2027-01-01). Ask the
  user before another trinket becomes a swap.
- Raids get their own ranking and Auto Swap priority. There, uses count on the raid fight length
  (170s) and are pressed as often as their cooldown allows (user, 2026-12-19, 170s since 2026-12-21).
- A use counts in the main rank, so a trinket with a strong use can be the overall BiS. Items with a
  use also get an "on cooldown" line, ranked with the use never pressed (user, 2026-11-20).
- The "vs boss" line values the use over the full 170s boss fight (user, 2026-12-21). See
  [Uses on a boss](bis_lists.md#uses-on-a-boss).
- An item whose effect depends on a condition (creature type, race, zone) is ranked without and with
  the condition, and both ranks are kept. The tooltip shows one line per condition, like "#2 vs Orcs
  and Ogres, 0.1% behind BiS". A pick shows no redundant condition line (user, 2026-11-20). See
  [Conditional ranks](bis_lists.md#conditional-ranks).
- On-use effects are simmed, never left as stats only. Forever tooltips can differ from Classic, so
  check the in-game tooltip or the client data (user, 2026-11-20).
- The "Hit < 8% / Hit 8%+" toggle decides how hit is valued for every number in a BiS list, the "My
  gear" gain over the worn item included. The user's current hit is never used there (user, 2026-12-28).
- A separate "Exp <4.6% / Exp 4.6%+" toggle works the same way for expertise. They are two thin
  toggles with a tooltip per option, not one combined toggle (user, 2026-12-30).
- The old "over hit cap" tooltip row is gone. BiS ranks and scores follow the Hit and Exp cap toggles, and the
  item tooltip's BiS section shows the other cap side in a dim line ("Hit 8%+", "Exp 4.6%+") (user, 2026-12-31).
- On the BiS page and in BayovCore, a trinket's gain over the user's own gear is over the two best trinkets they own,
  worn or in bags or bank, not the ones they have on (user, 2027-01-01). Every other slot compares with what they wear.
  The page picks the two with the sim (`swapsim.base`), BayovCore by the stat weights (`M.ourTrinkets`).
- BiS and upgrade gains and losses show as DPS everywhere, on the page and in BayovCore: "+6.8 DPS", "-4.4 DPS",
  "4.4 DPS behind". Never as a percent (user, 2026-12-31).
- Only a feature that judges equipping a bag item right now (BayovCore Upgrades) may use current hit (user, 2026-12-28).
- The BiS set is one set. The doll, the picks and the stars are always the sim's picks, and the hit
  toggle only reorders the slot lists (user, 2026-12-06).
- Slot lists are ordered by stat weight score, highest first, and the tooltip's "#N" is that place.
  The picks stay the sim's even when a pick sits below a higher-score item (user, 2026-11-30).
- We keep every full BiS set within 0.5% DPS of the best one. Every item in any of those sets is tagged
  BiS, and clicking the tag shows the best set the item belongs to. This holds in BayovCore and on the
  BiS page (user, 2026-12-18).
- Near-BiS set searches keep the BiS trinkets fixed. Trinkets aren't part of a "set" because the user auto
  swaps them and changes them all the time (user, 2026-12-31).
- An item whose conditional rank beats the picks gets a separate "Situational BiS" tag with its
  condition. The main BiS tag and the near sets stay on the general rank. An item that is already BiS
  keeps its BiS tag and adds the condition line (user, 2026-12-21).
- The DPS Report's main presets use no cooldown of 30 minutes or more, since a player gets it on one
  boss a night (Recklessness 30 min, Inferno 1 hour). A build with one gets a separate variant that
  uses it, shown under the Ranking's "Long cooldowns" filter, off by default (user, 2026-12-30).
- Healing scores are multiplied by one constant, the same for every healing spec we sim (Holy, Discipline and the
  report's paladin, druid and shaman healers), so they compare across specs and read like DPS: +1 is a tiny upgrade
  and +50 a big one, about 4% at BiS. It is picked once so the priests' Phase 1 BiS lands at about 1000 to 1200, then
  frozen, never normalized per run, so scores grow with gear (user, 2026-12-31, passed on by local-sim). The number,
  picked from the Undead Phase 1 lists, is in `tools/rotopt/heal_scale.json`, and everything that shows a healing score
  reads it there.

- Tank scores are scaled by one fixed constant, 0.5 (`tankscore.ScoreScale`), so a good set reads near a DPS
  spec's numbers, just above 1000. It is frozen and never fitted again, so the score grows with gear (user, 2026-12-31).
  See [tank_sim.md](tank_sim.md#the-scale).
- A Protection Warrior in a raid has three jobs: stay alive, hold threat and do damage. Every list counts all
  three, and the presets are only different sweet spots of them, so no list turns the tank into a DPS warrior
  (user, 2027-01-01). Balanced weighs them alike, Max survival, Max threat and the new Max DPS count their own
  three times. Every list keeps one-hander and shield, needs at most one healer and lets an average raider go all
  out, on every boss (user's go-ahead on that proposal, 2027-01-01, and on the four lists, 2027-01-02). See
  [tank_sim.md](tank_sim.md#own-damage-and-floors-2027-01-02).
- Bear, Protection Paladin and Warden count their own damage too, scored like the warrior's lists, with the same
  floors (user, 2027-01-02). The Warden gets no exception from the one-healer limit, though it needs more healing than
  that at Dusksong and its three lists may become nearly the same ("keep it the same as others", user, 2027-01-02). See
  [tank_sim.md](tank_sim.md#own-damage-and-floors-2027-01-02).
- Every tank spec and weight we sim shares that one constant (Protection Warrior's four presets, bear,
  Protection Paladin, Warden), so tank scores compare across specs. Healing has its own. A point should feel like a DPS:
  +1 is a tiny upgrade and +50 a big one, about 4% at BiS (user, 2026-12-31).

## Enchants and consumables

- The enchant slot holds one thing. Iron Counterweight and Crusader never stack, so Blacksmithing is
  worth nothing for Enhancement (user, 2026-11-11).
- An enchant whose materials cost far more for a tiny gain is ranked with its real loss but never
  picked. Spellblasting is 1.1 DPS ahead of Crusader on the Enhancement Phase 1 main hand, but it
  costs about 139g against about 25g, so Crusader is the pick (user, 2026-12-20). See [Enchants](bis_lists.md#enchants).
- An enchant's row on the BiS page shows what its reagents cost at the newest auction prices, not its formula's
  price or where the formula comes from, which stay in its tooltip (user, 2027-01-01).
- Consumables are Phase 1 only: nothing whose only source is an unopened vanilla raid (Molten Core,
  Zul'Gurub, Blackwing Lair, Ahn'Qiraj, Naxxramas), and no holiday soulbound items. So Brilliant oils
  are out and Enhancement uses Elemental Sharpening Stone (2026-12-28). See
  [standards.md](../orchestration/standards.md#consumables).
- Assume the user's Enhancement Shaman uses Elemental Sharpening Stone, whatever it costs. It's locked on the BiS
  page's Consumables tab (`lock` in its `slots.json`) and in BayovCore (`LS.LOCKS` in `LoadoutSeeds.lua`) until they
  say otherwise (user, 2027-01-01).
- Under Forever a shaman imbue and a totem's weapon buff act as character buffs, so every class can
  add an oil or a stone on top. The shaman imbue is a class setting, not a consumable (user, 2026-10-08).
- Enhancement presets assume we provide Windfury Totem for the group (user, 2026-10-07).
- Windfury Totem and Flametongue Totem don't stack, and the latest one placed holds for the whole
  group. So no preset runs Flametongue Totem next to the group's Windfury Totem (user, 2026-11-08).
- Manual Crowd Pummeler is a raid-only opener. Its spare weapon checklist rows are opt-in and off by
  default, and the spare weapon's oil is the one the user picks, not a tier chosen by gold (user, 2026-12-01).
- No class option may place buffs, totems or summons for free before the pull. They go in the APL's
  prepull actions, spaced by the GCD (user, 2026-10-16).
- Faerie Fire and Curse of Recklessness don't stack under Forever (user, 2026-10-08).

## Professions

- A profession is worth only what you must have it for: BoP crafts and profession-locked use (Goblin
  Sapper Charge, Alchemist's Stone). BoE crafts count for nothing because we can buy them (user, 2026-11-11).
- The user won't take a profession for one item that won't stay BiS in later phases (user, 2026-11-11).
- Camp features (the skill 20 campfire objects such as Lodestone or Camp Chair) don't count toward a
  profession's value (user, 2026-11-11).

## Talent and gear searches

- Every shaman talent search at 60 keeps Spirit Weapons (`-require spiritWeapons`). The sim scores no
  threat, but a raiding Enhancement shaman can't go without it (user, 2026-09-17).
- Level 20 + 5 searches, if they come back, pin Stormstrike for the shaman, Improved Ghost Wolf 2 for
  the shaman and Pursuit of Justice 2 for the paladin (user, 2026-09-17 and 2026-09-29).
- When a talent change shows no DPS difference, the search takes the build with the most mana left
  at the end of the fight (user, 2026-09-25).
- Enhancement keeps Improved Stormstrike 2 and Tidal Focus 2 for the mana. Don't propose a build that
  runs out of mana sooner on DPS alone (user, 2026-12-07). Kept for Phase 1 after
  a recheck on its set at 170s: Improved Stormstrike 1 with Reverberation 4 gains 0.3% DPS but runs short
  on mana in twice as many fights, and Tidal Focus pays through its hit (user, 2026-12-31).
- Gear search chains should finish in minutes, not hours. Enchants go in their own pass on the picked
  set at the end (user, 2026-10-06).
- A stat weight run should take about 2 minutes in total. Size the iterations from a quick timing run (user, 2026-10-02).
- Every stat weight report lists all measured stats (Str, Agi, AP, Hit, Crit, Int, Spirit, SP, MP5,
  weapon DPS, Spell Pen), with before and after on a rerun. A stat dropped as zero still gets a row (user, 2026-11-15).
- PvP gear searches give health and armor an EP (`-health-weight`, `-armor-weight`) with two presets,
  "PvP" and "PvP (High HP)", instead of sweeping minimum health floors. Armor gets about a quarter of
  the health weight (user, 2026-10-06).

## BiS page and BayovCore views

- Item rows show only where the item comes from, like "Barrow Deeps - Ravus and Darlissa". Reveal
  dates and stats origin go in the tooltip as dim text. Never name the site a drop source came from,
  not even in tooltips (user, 2026-12-22).
- A caveat that changes whether an item is gettable or trustworthy may stay as a short dim fragment (user, 2026-12-22).
- Boss names are the in-game ones (as wowtbc.gg and the client write them), like "Sylvestris
  Dusksong", not AllTheThings' names (user, 2026-12-11).
- Raid drops are cross-checked across AllTheThings, wowtbc.gg and foreverchanges.pro, and a conflict is
  settled by majority (user, 2026-12-11).
- Not every raid item is a boss drop. Crafted items, quest rewards, reputation vendor items, trash and
  world drops get that source, never a guessed boss (user, 2026-12-11).
- A pick that is a grind gets no "Best now" stopgap. Only a doubtful pick gets one, and only from items
  checked by hand as gettable now (user, 2026-11-20).
- BayovCore has two Auto Swap presets picked by loadout: the raid loadout takes the raid priority and
  the default loadout the dungeon one. There is no special raid mode (user, 2026-12-20).

## Report and page text

- Pages we build link items, enchants, consumables and talents to Wowhead Forever
  (`wowhead.com/forever/item=<id>` or `/forever/spell=<id>`), never Wowhead Classic. Talents link the
  spell of the taken rank. Enchants link their scroll or libram item when there is one, else the spell (user, 2026-12-08).
- Write seconds with no space: "170s", "90s", "120s / 180s / 300s". Game tooltip text stays as the game writes it (user, 2026-10-16).
- Notes and UI text keep only what a reader can't get from the page. Cut sentences that explain how a
  table, chart or default works (user, 2026-10-16).
- Every sim UI preset list is a folder tree, and every preset has a `group` and a short `tooltip`
  (user, 2026-10-07). The "Synthetic" folder holds the DPS Report builds under their report names (user, 2026-10-31).

## Sources and data

- For how a mechanic works, the Forever beta and its client data come first, then Season of
  Discovery, then Anniversary and 2019 Classic. Cite vmangos or other private server cores only as a
  last resort, and say so (user, 2026-10-09).
- wago.tools DB2 tables at the Forever client build are a source for the latest client (user, 2026-10-09).
- A settled beta answer is a hypothesis. Check it again on every new combat log and tell the user when
  one breaks. The list is in `beta_handoff.md` under "Recheck with every new log" (user, 2026-10-10).
- Every mechanic we aren't sure of goes in `notes.md` under "# Need to Verify", grouped by class, with
  level 60 only checks under "## At 60" (user, 2026-10-07).

## Sessions

- The Enhancement session works only on Enhancement. When its change moves other classes' DPS
  Report builds, it says so once and leaves the regeneration to the report session (user, 2026-12-14).
- forever-sim is a public repo. Never commit the user's gear, bags, bank or auction house data here
  (user, 2026-12-30). See [spec_sessions.md](spec_sessions.md).
- Never share links that show the user's GitHub account name. That's why the DPS Report is on
  forever-dps.pages.dev (user, 2026-12-31).
