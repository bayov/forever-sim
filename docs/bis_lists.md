# BiS lists

A BiS list is the gear search's best set for a spec, with a ranking for every slot of what
else could go there. A player who can't get the pick for a slot reads down its list to the
next item they can get, and sees what it costs them in DPS.

The lists live with their spec, as `ui/<spec dir>/bis/<name>.bis.json`, for example
`ui/enhancement_shaman/bis/level60.bis.json`. BayovCore reads them: `bayovui/build/bis.py`
in the user's WoW folder turns them into the addon's data.

The user's rulings on lists, gear, enchants, consumables and the pages are in
[user_rulings.md](user_rulings.md). They win over anything here.

## How a list is made

`tools/rotopt -gear-search` finds the set the usual way (see `tools/rotopt/gear.go`), slot by
slot until a full round changes nothing. With `-gear-rank-out` it then ranks each slot
(`tools/rotopt/bis.go`). Every item the pool offers for the slot goes into the set in place of
the pick, with the rest of the set as it is and the slot's enchant carried over, and we record
its DPS and what it loses against the set. We keep the best `-gear-rank-keep` (10 by default)
per slot, the picks included.

A slot can have hundreds of items, so we race them instead of scoring them all at `-iters`.
First we drop the weaker rolls of each random suffix. Two rolls of an item with the same suffix
name only differ in how much of each stat they give, so a roll with no more of any stat than
another one can't do better. Then we score everything at `-gear-screen-iters`, then what is
left at about the geometric mean of the two (447 for 100 and 2000), then the rest at `-iters`.
Between two steps an item is dropped only when it is behind by more than `-confidence`
standard errors of the gap: behind an empty slot, or behind the item one and a half times
`-gear-rank-keep` down the list (counting each item and suffix name once). The runs share their
seed, so the error of a gap is the paired one, from each iteration's DPS: a few points of a
stat change little from one iteration to the next, while 2% crit moves every roll after it and
pairs about as badly as two unrelated runs. An item that scores
exactly what the empty slot scores is dropped too, since the runs share their seed and it
changes nothing the sim sees. Before 2026-11-13 we kept a plain top 50 of the 100 iteration
screen, which is several DPS off. Trinkets are within a few DPS of each other and of an empty
slot, so the Phase 0 trinket list lost Blackhand's Breadth (7.7 DPS better than an empty slot)
and came out with 19 of its 25 entries.

A few slots work differently:

- Rings and trinkets are one list each, with both picks on it. Every other item is scored
  in both slots and listed with the better of the two, since we'd put it in place of the pick
  it loses less to. The two slots never hold the same item.
- When the main hand pick is a two hander, a one hander needs an off hand to be fair. We find
  the best one hander with nothing in the off hand, then the best off hand next to it, and then
  score every one hander next to that off hand. Each one hander names that off hand in `with`.
  Two handers and one handers share the main hand list.
- The off hand list then says what we'd hold if we went one hand. It is scored next to that
  one hander, its `with` names it, and none of its entries is a pick. When the pick is a one
  hander, the off hand list is scored next to the main hand pick instead, and the off hand pick
  is on the list with the others.
- With `-gear-rank-two-hand-only` we skip the one hand setup. When the pick is a two hander, the
  main hand list has only two handers and the off hand list is empty, since the off hand stays
  empty next to it. BayovCore shows that off hand as empty.

Two things are left out. A random suffix item comes in several rolls of the same name ("of the
Tiger" with more or less of each stat), so only the best roll of each name is listed. And an
item that scores no better than an empty slot does nothing in the sim (a Hook of the Master
Angler in a trinket slot), so it isn't listed at all.

A loss is the DPS difference at `-iters` with the same random seed, and every run of the
ranking gives each kind of roll its own random source (labeled rands, as the use and effect
values below), the base set's run too. Without them a swap that changes one roll shifts every
roll after it, and the losses were about 1.5 DPS off at 2000 iterations, all of a list moving
with the base's own luck: on the Enhancement Phase 1 list of 2026-12-21, Chain of the Dark Elder
lost 17.9 where a swap of the two sets at 150000 iterations has 13.8. With labeled rands a loss
at 2000 iterations is about 0.5 DPS off, so two entries closer than a DPS are a tie. An entry
can even show a small negative loss when it is within the noise of the pick.

The picks follow the ranking. When a slot's best item beats the set at all at `-iters`, we
score it again next to the set at `-gear-rank-confirm-iters` (10 times `-iters` by default). If
it beats the set by more than `-confidence` paired standard errors there, it takes the pick's place and we rank everything again on the new set, at most three
rankings in all. Confirmed items in different slots go in together, the biggest gain first,
unless together they score below the biggest one alone. Every slot works this way, a one hand
setup in place of a two hander pick too. The gear search can keep an item the ranking then puts
behind, because the ranking runs on the set's best enchants and races every item of the pool,
where the search screened them at a few hundred iterations. On 2026-11-14 the Phase 0 list
kept Wildheart Bracers while its own wrist ranking had Windtalker's Wristguards 2.5 DPS ahead.
We used to ask for the `-confidence` margin at `-iters` too, but then Don Julio's Band stayed
2.3 DPS ahead of the rings on the next run, and it was 2.4 ahead at 20000 iterations.

### The EP trim for tanks and healers

A tank set's score is six boss sims and a healer's is fourteen (seven bosses in two roles), and
a slot's pool holds 500 to 2500 options, most of them random suffix rolls. A DPS search can
afford to screen them all, a tank or healer search can't. So `-gear-ep-keep N` trims the pool
before the search and the ranking (`tools/rotopt/ep.go`). It measures linear stat weights of the
search's own objective on a reference set (`-gear-ep-settings`, the starting set by default):
each stat the pool has goes on the player as a bonus stat, about an item's worth of it, and
its weight is the score it adds over the score without, per point. The runs share their seed
and go through the same scoring as the search, so a tank's weights are in its tank score over
all its bosses and a healer's in damage carried. A healer's reference carries are still measured
on the starting set. Hit and crit count as one stat each, since Forever pays an item's hit and
crit to melee and spells alike. Each slot then keeps its best N options by the weights, from the
item's and the suffix's stats. Set bonuses and enchants don't count there. What the weights
can't judge is always kept: every item with a use or proc effect, modelled or not (so the hand
check still sees the unmodelled ones), every set piece, items with weapon skill, the starting
items and the `-gear-include` items. A weapon slot also keeps the best N of each weapon class
(one hander, two hander, shield, held in off hand) by the weights and by weapon DPS. The run
prints the weights and each slot's count before and after.

## The item pool

`tools/rotopt/item_pool.json` is every item a level 60 search may consider, one row a line, and
the one place to read what is open in which phase (user ruling 2026-12-06). Each row has the
item's `id`, `name`, `slot` (`twohand`, `onehand` and the like for weapons), `ilvl`,
`reqLevel`, `quality`, `type` (the armor or weapon type), its `sources` (`kind` and `where`: dungeon,
raid, world boss, quest, crafted, reputation and standing, PvP reputation, PvP rank, PvP, world drop,
vendor, auction house), its earliest `phase` and `phaseWhy`, the `faction` that alone can get it
and `factionWhy`, the `profession` it needs, its `classes`, `unique` and `uniqueCategory`, its
`set`, `avail` `doubtful` when we don't know a way to get it yet, the hand check's `note`, and a
`doubt` saying what is unsure about the phase tag. `excluded` lists what Forever doesn't have
at all, with the `reason`, and Classic's own PvP rank gear (`tools/rotopt/pvp_rank.go`).

The phases: 0 is Forever now (dungeons, quests, crafting, reputation at every standing, Exalted
too, PvP reputation, world drops, vendors and the auction house), 1 the raids opening on
2026-12-09 (Barrow Deeps, Hyjal Summit, Onyxia's Lair, Onyxia's head quest, the Malleable
Essence crafts, PvP rank gear), 2 Molten Core (no date yet; its loot, quests and material crafts) and 3 later
content (Blackwing Lair, Zul'Gurub, Ahn'Qiraj, Naxxramas, the world bosses and what Classic added
in its phase 3 and later; no date). Our data knows no Forever raid, so a Forever item with no
source at item level 66 and up is phase 1 with a doubt, likely its raid loot.

`go run --tags=with_db ./tools/rotopt -item-pool-write tools/rotopt/item_pool.json` writes it
(`tools/rotopt/item_pool.go`) from `assets/database/db.json`, the wago item exports (PvP rank),
wowhead's Forever listing (unsourced items), the quest sides (faction.go) and the hand check
`tools/rotopt/phase0_content.json`, which keeps only what the data can't say: a `note`,
`doubtful`, `include` (an item our Classic data puts after Classic phase 2 that Forever has now),
a `faction`, a hand `phase` (the Hyjal Summit tier sets, the quests that need Molten Core) and
`out` (not in Forever, the note says why). `bis_phase0.sh` writes the pool again before every run,
so it follows the data. Change the hand check, never the pool. A doubtful item may also have a
`doubt`, a short reason for players ("no known source, stats from Wowhead only"): the DPS Report
names every doubtful pick under the gear of each preset that wears it, with that reason or "source
not confirmed" (`tools/dps_report/gear_doubt.py`).

The pool also takes each raid item's boss from wowtbc.gg's Forever loot tables
(`assets/db_inputs/wowtbc_raid_loot.json`, `tools/rotopt/raid_loot.go`), since AtlasLoot 1.6.5 has
only part of Hyjal Summit's and the Barrow Deeps' loot. An item we place nowhere, or only in its
raid with no boss, gets the boss as a raid source, and the "boss not known yet" part of its note
becomes "Hyjal Summit, Bandalar (wowtbc.gg)". The note's other parts stay. When the hand check or
AtlasLoot names another boss, or only another raid, the pool keeps ours and `-item-pool-write`
prints the item, for us to check which is right.

Bosses go by the game's names, which wowtbc.gg and foreverchanges.pro use too: Sylvestris
Dusksong, Anara Chillwind and Elder Minderel, not AllTheThings' "Sylvestris and Stormwraith",
"Priestess of the Eclipse" and "The Restoration of Ala'ro" (user ruling 2026-12-11,
`otherBossNames` in raid_loot.go, and a test fails when the hand check uses one). When the
sources disagree on a boss, we settle it by majority of AllTheThings, wowtbc.gg,
foreverchanges.pro's raid pages (`/raids/hyjal-summit`, `/raids/barrow-deeps`,
`/raids/onyxias-lair`, only drops players have seen) and Wowhead Forever's "Dropped by" tab, and
write the answer in the hand check's `raid` and `note`. The Forever client has no Dungeon
Journal to settle it. On 2026-12-11 that moved Scarletfang Vest to Khalith the Dreadspinner and
Basaltus' Seal to Council of Thorns. An item no source places keeps "source not known yet" in
its note, and we don't guess a boss for it. To refresh it (wowtbc.gg still fills in these
raids, and `stale.py` says so after 14 days):

    python3 tools/database/wowtbc/raidloot.py
    go run --tags=with_db ./tools/rotopt -item-pool-write tools/rotopt/item_pool.json

then rerun the lists' notes (Regenerating, `RANK_ONLY=1`).

The search's candidates are the pool's rows at `-gear-pool-phase` or earlier (`-gear-pool`,
`bis_phase0.sh` `PHASE`, 0 by default), then what the build can use: slot, armor and weapon
type, class, its professions and its faction. So the next phase adds items by raising `PHASE`,
with no rebuild. An item of a later phase or an excluded one comes off the starting set. The
old flags (`-gear-phase`, `-gear-no-raids`, `-gear-min-ilvl`, `-gear-include`) still work for
a search without a pool.

There is no acquisition budget (user ruling 2026-12-06): any item obtainable in the phase is fair
and the search may pick it, whatever it costs in gold or grind. The gold line (`MAX_GOLD_PER_DPS`,
`MAX_GOLD_PER_PCT` and `phase0_prices.py`), the Exalted no-pick (`infeasible`) and the
already-owned exception (`owned_items.py`) are gone. `-gear-no-pick` takes item IDs the
search ranks but never picks. Only a character list (`"character": true` in phase0_specs.json, the
Enhancement list `level60_phase0.bis.json`) passes the hand check's "skipped" items, which the user
leaves out of their own character for now. The report's lists pick them like any other item (user,
2026-12-07; the report's Enhancement list is `enh_report`, `level60_phase0_report.bis.json`).

The hand check's `"noPick"` (its value is the reason) marks an item that is only a swap, never one
of the picks (user, 2027-01-01; docs/user_rulings.md names them). Every list, the character's own too,
passes it as `-gear-swap-only`. The item keeps its rank and loss but the next best one is picked, and
GEAR_ONLY gives its place to that one too. Its conditional ranks ("vs 4 mobs") still say `bis` when it
beats the picks there, unlike a `-gear-no-pick` item's. `tools/dps_report/no_pick.py` checks the
report's builds, the gear sets and the lists' picks.

The hand check's "pin" items are the user's own picks (Brain Hacker and Five Thunders 7, user
2026-12-06). bis_phase0.sh passes them as `-gear-pin`. A pinned item stays on its slot, and every
other item of that slot is ranked with its real loss but never picked. So a rerun ranks only the
other slots around the pins. A pin with `"pinFor"` (spec keys) holds only for those specs: Brain
Hacker is pinned for `enh` alone, so other specs that can wield it rank it like any item.

Skipped items and pins are the character's choices for Phase 0 only. A later phase's character list
(`PHASE=1`, `level60_phase1.bis.json`) is that phase's final list, with every unlock done: all
reputations, recipes and raids (user, 2026-12-10). So it honours neither, and its entries don't carry
the "skipped" tag. `CHOICES=1` brings both back at any phase, and `CHOICES=0` drops them at Phase 0.

## Conditional ranks

Some items do more in some fights. Blackhand's Breadth's mark doubles on Orcs and Ogres, Seal of
the Dawn gives attack power only against Undead, and Golden Banana doubles in forest or
grassland. The list is ranked on a plain boss, where they get none of that. So with
`-gear-rank-conditions` (`tools/rotopt/bis_conditions.go`) we rank each such item a second time
with its condition met, and write where it would go on the same list in its `conditional` field.
The normal ranks never change.

The item effects declare their conditions in the sim (`core.RegisterItemConditions`, in
`sim/core/item_conditions.go`), so we don't screen the whole pool under every condition. The
creature type helpers (`core.NewMobTypeAttackPowerEffect` and its spell damage twin) declare
theirs, and a custom effect adds one line next to it. A creature condition goes on every target
of the encounter. A condition the fight already meets is skipped.

For each condition we score the set with the condition met, once, and then each of its items in
the set with the condition met too. The item's conditional `loss` is what it loses against that
set. A ring or trinket goes in place of either pick, and the better of the two counts. These runs
are at `-gear-rank-confirm-iters` and share their seed.

Its conditional `rank` is its place among the list's other entries by that loss: after every other
entry whose normal loss is the same or less. The picks lose 0, so an item that loses 0 or more
comes after them. The rank doesn't say whether the item is BiS under the condition, since an item
we never pick can sit above the picks. Its `bis` flag does: it is set when the item beats the set
with the condition met (a negative loss) and isn't one we never pick.

A pick can't be scored this way, since the set with the condition met already holds it, so it
would always lose 0. Blackhand's Breadth on the enhancement list then said 0 "vs Orcs or Ogres",
though its mark doubles there, and BayovCore's Auto Swap never moved it up. So with
`-gear-effects-out` too, a pick's conditional loss is its normal loss less what its effects gain
with the condition met (the effects file's conditional `dps` less its `dps`): -9.9 for the Breadth.
Its rank is the place that loss gives it, and it is `bis`. A condition its effects gain nothing
under keeps its own place and loss 0. Without `-gear-effects-out` every pick keeps that.

An item can make the list only with its condition met, like Seal of the Dawn on a trinket list. So
we look at every conditional item of the slot's pool (the same filters as the search), not only
the listed ones. When one's conditional rank is within `-gear-rank-keep`, it joins the list as a
normal entry, with its normal `dps` and `loss` at `-iters`, at the place its normal loss gives it.
The list can then be longer than `-gear-rank-keep`.

Item sets and enchants with a condition (the Undead slaying sets, Beastslaying, Elemental
Slayer) aren't ranked this way. A set bonus needs the other pieces of the set, and the enchants
have their own list.

## How uses count

With `-use-dur` (`tools/rotopt/use_values.go`) a set is scored in two parts (user, 2026-11-20):

    score(S) = DPS at -durs of S with every use off + the sum of useValue(i, S) over S's uses
    useValue(i, S) = DPS at -use-dur of S - the same with only i's use off

A list scores at 170s. Everything but the uses counts on 170s, because there's little or no time
to regen mana between the user's fights. The uses are pressed at the pull as the APL's
`autocastOtherCooldowns` does, and count on `-use-dur`:

- A DPS list values each use on the DPS Report's own fight, the spec's request's
  `encounter.duration` (170s), since its picks are the report's gear (user, 2027-01-01). There is
  one list a spec and no second run for trinkets: in game, BayovCore's Auto Swap values each use
  for the next fight's length from the spec's usables file (docs/usables.md). Every DPS list
  ranked before then values its uses on 90s and says so in its `use_dur`.
- A dungeon list (`<list>.dungeon.bis.json`, only Enhancement's) values them on 90s. The user's
  level 60 dungeon fights are short, and swapping a usable item in puts it on a 30s equip
  cooldown, so sometimes its use never gets pressed. 90s takes that into account roughly (user,
  2026-11-20).
- A tank or healer list counts its uses inside its boss fights (`-use-dur 0`).

Every score of the gear search works this way: the search, the list's ranks, picks and losses, the
conditional ranks (with the condition met in both parts) and the enchants. An item has a use when
its effect registers a major cooldown in the sim, which covers every trinket use and other usable
gear like Manual Crowd Pummeler. The sim switch is `Player.item_uses_off`: the use isn't
registered as a cooldown, so the autocast never presses it, and an APL that names it finds it
never castable.

The use values of a set depend mostly on which uses it holds, so we measure them once for each
group of uses and reuse them for every set with the same uses. An option without a use then costs
only its run at 170s, and an option with a use adds the 90s runs of its group (one with every use
pressed, and one for each use with it off). Each ranking measures its base set's values on the
base itself. The 90s runs are at `-use-iters` (20000) with labeled random numbers (below).

With a use off, the rotation reads it as the use of an item we don't wear, so nothing waits for it.
Until 2026-12-30 it did wait, though the use never goes on cooldown: Enhancement's Rage of the Farseer
went off at 155 of 170 seconds instead of at the pull, which put about 18 DPS on Chained Essence of
Eranikus' use and took as much off its rank on cooldown. Enhancement's Phase 1 lists are ranked again
since. The lists of other specs whose rotation holds a cooldown for a trinket (`castSpell` lines that
name its item) still have that until their next ranking.

A use can be worth little on a set. On the 2026-11-20 set, Adaptive Combat Assistant's use goes
first at the pull and puts the Forever burst trinkets' shared category on cooldown for 15s, so
Chained Essence of Eranikus goes off 15s later. Its use is worth +0.4 DPS there.

## On cooldown ranks

The user's addon swaps trinkets between fights, so it also needs to know what an item is worth
while its use is on cooldown: a strong use can make a trinket BiS for the pull, and filler for the
next fight. So with `-gear-rank-cooldowns` (`tools/rotopt/bis_cooldowns.go`) every listed item with
a use gets a second rank, from its score without its own use value. The other items' uses still
count. Its cooldown loss is its loss plus its use value, so this needs no runs of its own. The
picks get it too. It is written in the entry's `cooldown` field, with the rank rule of the
conditional ranks: it comes after every other entry that loses as little or less, and `bis` says
it would still be the pick.

A trinket that adds nothing is never ranked (user, 2026-11-24), since its rank would only say where
an empty slot goes. `zeroTrinkets` scores the set with each listed trinket, its use off, against the
set with that slot empty. Those that add less than 0.05 DPS add nothing. That includes the ones whose
stats do nothing for the spec, like Flamebreak Talisman's fire resistance:

- With a use (Barov Peasant Caller), its `cooldown` has only the loss, and no rank.
- Without one, but with a conditional rank (Rune of the Dawn, vs Undead), the entry is marked
  `zero`. It keeps its conditional ranks, and its place on the list says nothing.
- With neither, it isn't listed.

The use values and the effect values below give each kind of roll its own random source
(`SimOptions.use_labeled_rands`). Without it, one Hand of Justice proc shifts every roll after it
in the iteration, and the two runs of a pair are about as noisy as two unrelated runs. On
2026-11-20 it took the paired noise of the effect values from 2.5 to 0.6 DPS at 2000 iterations.

## Uses against several mobs

A dungeon pull is often several mobs, and some uses hit them all: Smokey's Lighter breathes fire
in a cone, and Chained Essence of Eranikus leaves a poison cloud. The list is ranked on one boss, where they hit only the boss. So with
`-use-aoe-targets 4` (`tools/rotopt/bis_aoe.go`, user, 2026-11-20) an item with a use gets one more
conditional rank, `vs 4 mobs`, with the rank rule of the other conditionals.

Only the use counts against the mobs. Its use value is measured on the `-use-dur` fight against 4
copies of the boss, all alive for the whole fight and all in reach of a cone or a cloud. The rest of
the score stays on the one boss at `-durs`. That is what the use adds on a pull, without switching
the rotation or the gear to an AoE build. The rotation is the same against 4 mobs (it has no target
count conditions), and its Magma Totem and Fire Nova hit all of them, but a use value is the run
with the use less the run without it, both against the 4 mobs, so that part cancels out. What stays
is what the use adds to the AoE damage. Manual Crowd Pummeler's haste gains a few DPS that way
(+67.1 to +72.1 on a test set), because more swings give more Dragonbreath Chili procs, and the
chili's fire hits all 4 mobs.

Most uses gain little or nothing on the mobs, and a line for them would only repeat the normal
rank. So an item gets the line only when its use is worth more than 1 DPS more against the 4 mobs
than against the boss. The use values are 0.1 to 0.3 DPS apart from one run to the next at 20000
iterations, so that gain is real. The effects file gets the same line in its `conditional`.

On 2026-11-20 the use values went from the boss to 4 mobs like this: Chained Essence of Eranikus
+17.8 to +71.8, Smokey's Lighter +2.7 to +10.9, Eye of the Beast +7.6 to +15.2 (its spell hit
helps the Magma Totem, Fire Nova and chili damage on all 4), Adaptive Combat Assistant +0.5 to +1.7
and Manual Crowd Pummeler +78.3 to +83.3. Everlook Pathcarver hits up to 4 mobs too, but it splits
the same damage among them, so it gains nothing. Eye of the Beast then goes ahead of the picks on
4 mobs, and Smokey's Lighter goes from 22nd to rank 4. The pass adds about a minute to the ranking
of the trinkets and to the effects pass.

## Uses on a boss

On a dungeon list a use counts on the `-use-dur` fight (90s), for the short pulls and the 30s
equip cooldown a swapped in usable item gets. On a boss we wear the item from the pull, and the fight is as long as
the list's (170s, user, 2026-12-21). So with `-use-boss-dur 170` (`tools/rotopt/bis_aoe.go`) an
item with a use gets one more conditional rank, `vs boss`, with the rank rule of the other
conditionals.

Only the use counts on the boss fight. Its use value is measured on a 170s fight against the same
one boss, and the rest of the score stays at `-durs`. A use on a short cooldown gets pressed more
often there, and a mana use has more fight to help. A long cooldown use can be worth less: Manual
Crowd Pummeler's 30s haste on a 3 min cooldown is a third of a 90s fight but under a fifth of
a 170s one (at 240s, the length before, it was worth +59.3 against +81.1 at 90s on a test set). So, as for the mobs, an item gets the line only
when its use is worth more than 1 DPS more on the boss fight. Both values come from the same
placement (in place of the same pick), for this line and the mobs' one, since a burst trinket's use
is worth less next to another burst trinket it shares a cooldown with. The effects file gets the
same line in its `conditional`, and the list records the length as `use_boss_dur`.

## Effect values

BayovCore scores an item by stat weights, so it can't score an item's effects (a proc, a use, a
mark) and says so in the tooltip. With `-gear-effects-out` (`tools/rotopt/bis_effects.go`) we
measure what each item's effects add on the BiS set, and BayovCore adds that to the item's stat
score.

- `dps` is what the item's effects add to the set's score: the set with the item in its slot, less
  the same set with all of the item's effects left out (`Player.item_effects_off`), both at `dur`
  with every use off, plus the item's use value at `use_dur`. A ring or trinket goes in place of
  the weaker pick, the one the set loses less without. A pick is the set as it is.
- `cooldown`, for an item with a use, is what its effects add while the use is on cooldown: `dps`
  without the use value. It is 0 for an item whose only effect is its use.
- `conditional` is `dps` with each of the item's conditions met. For `vs 4 mobs` (see Uses against
  several mobs) that is the part at `dur` as in `dps`, plus the use value against the 4 mobs, and
  for `vs boss` (see Uses on a boss) the use value on the boss fight.

`sets` holds what each set bonus without plain stats adds (2026-12-05), by the client's set ID
and then the bonus's piece count: `"1679": {"4": 6.2}` on the Elemental list is Forever's Five
Thunders' 4-piece bonus, The Furious Storm. BayovCore shows each bonus beside the set's pieces, and it prices a bonus of
stats with stat weights. A proc, a change to one spell or an energize has no stats, so it takes
the value from here. The sets are every set with a piece anywhere on the list (`-gear-effects-list`
in an `EFFECTS_ONLY` run, the list the run wrote otherwise). A bonus's value is the BiS set with
that bonus forced on (`Player.set_bonuses_on`) less the BiS set with it forced off
(`Player.set_bonuses_off`), both at `dur` with every use off, like an item's. The set's other
bonuses go by what the BiS set wears, the same in both runs, so it is the bonus alone whatever
pieces we wear.

We tell the kinds of bonus apart by forcing each one on and looking at what it changed on the
character (`core.Character.SetBonusKindOf`). A bonus that only added stats isn't in `sets`.
Neither is one that changed nothing, since the sim lists it but doesn't model it (Five Thunders'
5-piece Electrocute isn't in the sim at all, The Elements' 4-piece is "Nothing to do"). A bonus the
sim models that adds nothing on the set is 0. A bonus that does more than stats, like a proc with
stats on top, is measured whole. The run prints each set's left out bonuses and why.

A bonus can clash with one the BiS set wears. The Elements' 5-piece is the same proc as Forever's
Five Thunders' 4-piece (The Furious Storm), and the sim can't register it twice. Their pieces
share slots, so no set wears both. Such a bonus is measured with the BiS set's other set bonuses
(those with more than stats) forced off in both runs, which is the bonus alone again.

The file's `set` holds the item IDs of the set the values were measured on. A re-rank that moves
the gear set makes the file stale, and `TestEffectsFilesMatchGearSets` (`tools/rotopt/bis_test.go`)
then fails until `EFFECTS_ONLY=1 SPEC=<spec> tools/rotopt/bis_phase0.sh` runs again. A file
written before `set` existed (2026-11-27) isn't checked.

The items are every item of the gear pool (the search's own filters: phase, no raids, faction,
class, minimum item level, the includes and excludes) that has an item effect in the sim, and the
set's picks. A one hander goes in the main hand with the off hand empty. An off hand only item
(Force Reactive Disk) is left out next to a two hand pick, since nothing places it. The runs at
`dur` are at `-gear-effects-iters` (10000 in `bis_phase0.sh`), and the use values at `-use-iters`.
On 2026-11-20 the paired noise was 0.1 DPS for most items and 0.3 at most, at both lengths. The
whole effects pass takes about 2.5 min, the uses against several mobs included.

```json
{
  "dur": 180,
  "use_dur": 90,
  "dps": 1003.28,
  "iters": 10000,
  "made": "2026-11-20",
  "sim": "3c9401f7b436+",
  "items": {
    "9449": {"name":"Manual Crowd Pummeler","dps":76.1,"cooldown":0},
    "10455": {"name":"Chained Essence of Eranikus","dps":16.8,"cooldown":0,"conditional":[{"label":"vs Trolls","dps":35.1}]},
    "11815": {"name":"Hand of Justice","dps":7.5}
  },
  "sets": {
    "187": {"5":6.5},
    "1679": {"4":6.5}
  }
}
```

`dur` is the fight length of everything but the uses, `use_dur` the uses' fight length, `dps` the
set's score, and `iters` the iterations of each run at `dur`. `made` and `sim` are as in the list
file.

## Enchants

With `-gear-rank-enchants` the list also ranks the enchants (`tools/rotopt/bis_enchants.go`).
Before the items are ranked, each slot of the set tries every enchant the database has for its
item: the enchant's item type, a two hand enchant only on a two hander, the kits' item and
character level, and the class or profession an enchant may need. `-gear-phase` holds for them
too, so the Zul'Gurub and Naxxramas shoulder and head enchants never come up. The best one
stays when it beats the slot's enchant by more than the noise, and then the next slot goes on
the set as it now is. We go round until a round changes nothing, so that round's lists are all
scored on the final set. Then the items are ranked on the set with those enchants, so the
list's `dps` has them.

Anything that goes in the enchant slot is an option of it, not only the enchanter's: the
Dire Maul arcanums on the head and legs, the leatherworking kits, and Iron Counterweight on a
two hander. One slot holds one of them, so Iron Counterweight and Crusader never stack (user).

The enchants are a few DPS apart, and haste and crit pair badly from one run to the next, so
`-gear-rank-enchant-iters` (10000 in `bis_phase0.sh`) is the iterations of their ranking. A
first try at 1000 iterations had Arcanum of Rapidity 4 DPS behind on the head and 6 ahead on
the legs, where it is level on both. An enchant that scores exactly what no enchant scores
does nothing in the sim (Stamina, resistances, Minor Speed), so it isn't listed. Each slot
keeps `-gear-rank-enchant-keep` (10) enchants, the pick included.

The value of `-gear-rank-enchants` is the hand check of what the game has open, keyed by the
enchant's spell ID (`tools/rotopt/phase0_enchants.json`, 2026-11-14). `avail` is
`doubtful` or `out`, as for items, `note` says why for the player, and `source` is
where the formula comes from, for us. `out` leaves the enchant out of the search (Molten Core's
Weapon Spell Power, the Alliance quest's Fiery Blaze). `infeasible` ranks the enchant with its
real loss but never makes it the pick: Spellblasting is 1.1 DPS ahead of Crusader on the
Enhancement Phase 1 main hand, but its materials cost about 139g an enchant against about 25g
(user, 2026-12-20). A formula with no known source or a drop under about 0.5% is `doubtful`. Anything else is open, and its `note` says what it takes
(Honored reputation, a formula drop rate). An
enchant the search lists with no line in the file gets a warning in the output, so the check
can be filled in.

## The file

```json
{
  "name": "Level 30",
  "spec": "ele",
  "class": "SHAMAN",
  "race": "Orc",
  "faction": "Horde",
  "level": 30,
  "talents": "550430130010301",
  "durations": [120],
  "dps": 89.12,
  "made": "2026-10-16",
  "sim": "abd7cd344ed1+",
  "slots": {
    "head": [
      {"id":10502,"name":"Spellpower Goggles Xtreme","dps":89.12,"loss":0,"bis":true,"enchant":1506},
      {"id":15339,"suffix":2002,"name":"Pathfinder Hat of Nature's Wrath","dps":87.97,"loss":1.15}
    ],
    "chest": [
      {"id":273044,"name":"Arcanowisp Robes","dps":89.12,"loss":0,"unsourced":true,"bis":true},
      {"id":7065,"name":"Green Silk Armor","dps":88.65,"loss":0.47}
    ],
    "mainhand": [
      {"id":271804,"name":"Soulsplatter Mace","dps":89.12,"loss":0,"with":7749,"bis":true},
      {"id":271803,"name":"Greatstaff of the Necrokhans","dps":86.71,"loss":2.41}
    ],
    "offhand": [
      {"id":7749,"name":"Omega Orb","dps":89.12,"loss":0,"with":271804,"bis":true},
      {"id":273027,"name":"Raptor's Gaze","dps":88.56,"loss":0.56,"with":271804}
    ]
  },
  "enchants": {
    "head": [
      {"id":1506,"spell":15397,"item":11645,"name":"Lesser Arcanum of Voracity","effect":"+8 Strength","dps":89.12,"loss":0,"bis":true},
      {"id":2543,"spell":22840,"item":18329,"name":"Arcanum of Rapidity","effect":"+1% attack speed","dps":89.01,"loss":0.11,"avail":"doubtful","note":"Needs Pristine Black Diamond, source unknown"}
    ],
    "hands": [
      {"id":1248640,"game":2563,"spell":1248640,"name":"Enchant Gloves - Superior Strength","effect":"+15 Strength","dps":89.12,"loss":0,"bis":true,"note":"Merchant's Favor Honored"}
    ]
  }
}
```

- `name` is the list's label and `spec` the spec's name in mksettings (`enh`, `ele`, ...).
  `class`, `race`, `faction`, `level`, `talents` and `durations` are the fight it was simmed
  on, and `dps` is the set's DPS there. `use_dur`, when there is one, is the fight length the
  uses count on (see How uses count), and `dps` is then the set's score. `use_boss_dur`, when
  there is one, is the fight length of the `vs boss` lines (see Uses on a boss).
- `made` is the date and `sim` the forever-sim commit it ran on, with a `+` when the working
  copy had changes on top.
- `slots` has `head`, `neck`, `shoulder`, `back`, `chest`, `wrist`, `hands`, `waist`, `legs`,
  `feet`, `finger`, `trinket`, `mainhand`, `offhand` and `ranged`. Each list is in order of
  `loss`, best first, and on a tie a pick goes first (user, 2026-11-20). An item within the
  noise of a pick, or a `-gear-no-pick` one, can sit above the picks, so only `bis` says which
  entries are the picks, never their place. A slot the set leaves empty has no pick, only the items that do something there.
- An entry has the item's `id`, its random `suffix` when it has one, its `name` (with the
  suffix), `dps` and `loss`. `loss` is against the set, so a negative loss beats the slot's
  pick. `bis` marks the picks. `unsourced` marks an item wowhead knows no
  way of getting yet, worth a look by hand. `with` is the item in the other hand: on a one hand
  main hand the off hand it was scored with, on an off hand the main hand.
- `enchant` on a pick is the enchant the set has on it, by its `id` in the slot's enchant list.
- `paired` on an entry says its `loss` is from a paired run of the whole set with that one item in
  (`rotopt -heal-variants`), of that many fights. The priest lists have it on the items that ranked
  above their pick, since one slot's ranking is off by up to 4 points there. A new ranking drops it.
- `conditional` (only with `-gear-rank-conditions`, and only on an item with a condition) says
  where the item would go on this list with its condition met, one line for each condition:
  `{"label":"vs Orcs or Ogres","rank":2,"loss":-0.42,"bis":true}`. `label` is what the player
  reads, `rank` is its place on the list, `loss` is what it loses against the set with the
  condition met, and `bis` says it would be the pick then. See Conditional ranks. `vs 4 mobs` is the same
  for an item whose use gains on several mobs, see Uses against several mobs, and `vs boss` for
  one whose use gains on a long boss fight, see Uses on a boss.
- `cooldown` (only with `-gear-rank-cooldowns`, and only on an item with a use) says where the
  item would go on this list without its use value, as while its use is on cooldown:
  `{"rank":9,"loss":13.7}`, with the same rule as `conditional` (`bis` when it would still be
  the pick). A trinket that adds nothing then has only the loss. See On cooldown ranks.
- `zero` marks a trinket that adds nothing on the list's own fight, and is only listed for its
  conditional ranks. See On cooldown ranks.
- `enchants` (only with `-gear-rank-enchants`) has a list for each slot that takes an enchant,
  keyed like `slots` (`head`, `neck`, `back`, `chest`, `wrist`, `hands`, `legs`, `feet`,
  `mainhand`, ...), in order of `loss` like the item lists, with `bis` on the pick. An enchant
  within the noise of the pick can sit above it. `id` is the enchant's effect ID
  in the sim, what a set's `enchant` holds. `game` is the enchant ID the game puts on an item
  link, when it isn't `id`: Forever's own enchants have their spell ID as effect ID in the sim
  (`tools/database/forever_enchants.go`), and the client's (`assets/db_inputs/forever_enchants.json`)
  says what the game uses. `spell` is the spell its formula teaches, and `item` the item that
  applies it, for an arcanum, a kit or Iron Counterweight. `effect` says what it gives
  ("+8 Strength", "+4 all stats"), empty for a proc or weapon damage enchant (Crusader, Fiery
  Weapon). `dps` and `loss` are at `-gear-rank-enchant-iters`, so the pick's `dps` can differ
  a little from the list's. `avail` and `note` are from `phase0_enchants.json` (see Enchants).
- `avail` and `note` come from the item pool (see The item pool): `avail` is `doubtful` when
  we don't know a way to get it yet, and an open entry has none (user, 2026-11-20: the note
  tells the effort, so open but slow has no tag of its own). `note` is the hand check's note and
  the pool's doubt, what it takes or what's still in the way. `bis_phase0.sh` copies them onto
  the entries after the search.
- `source`, `caveat` and `detail` are the note cut short for the BiS views (BayovCore and the
  Enhancement page), by `tools/rotopt/bis_source.py` (user, 2026-12-22: the whole note under
  each item was far too long). `source` is only where the item comes from ("Barrow Deeps -
  Ravus and Darlissa", "Quest: For All To See", "Leatherworking 300"). A drop's zone and boss
  come from the current item db and loot inputs when they know it (wowtbc.gg, foreverchanges.pro,
  AtlasLoot, Wowhead Forever and the note's boss, by majority, with the game's boss names), so a
  note frozen at "source not known yet" still gets the boss once the data has it. The note's
  source stays for a quest, craft or vendor, and the pool's sources fill in when neither says
  anything. `caveat` is a few words on what changes whether we can get
  it ("AB unconfirmed", "source unknown", "75 Reals"), shown dim after the source. `detail` is
  the bookkeeping for the tooltip ("revealed 2026-12-15 · stats from client build 71427"). None
  of them name the site that said where an item drops. The note stays whole, since BayovCore's
  bis.py reads prices and quests out of it. `bis_phase0.sh` runs it after copying the notes,
  and `python3 tools/rotopt/bis_source.py` redoes every list with no sim.

## Regenerating

`tools/rotopt/bis_lists.sh` writes the shaman lists, from the repo root. It builds each spec's
fight with mksettings and runs the search with `-gear-rank-out`. It takes a while (the script
says how long), because the level 30 pools are big. A new spec is a few more lines there.

`tools/rotopt/bis_phase0.sh` writes the level 60 Phase 0 Enhancement list
(`ui/enhancement_shaman/bis/level60_phase0.bis.json`) and its effect values
(`level60_phase0.effects.json` next to it). It also writes the picks with their enchants as
`ui/enhancement_shaman/gear_sets/level60_phase0.gear.json`, the gear of the sim UI's "Phase 0"
build preset (with the list's talents, under the Phase 0 group). It skips that file when `OUT`
is set, since then the list isn't the real one.

It uses two fight lengths (user, 2026-11-20, see How uses count). Everything but the uses counts
on `DUR` (170s), because there's little or no time to regen mana between fights. Each use counts
for what it adds on `USE_DUR`: for a DPS list the report's fight, read from the spec's request
(`encounter.duration`, 170s, user 2027-01-01), for a dungeon list (`OUT` is
`<list>.dungeon.bis.json`) 90s. `USE_DUR` set by hand wins. The list records them as `durations`
and `use_dur`, and the effects file as `dur` and `use_dur`.

`DUR` is 170 since 2026-12-21 (user). Hyjal was nerfed about 2026-12-16, and the median boss kill on
Warcraft Logs is now 2:47 (1,216 kills of December 20 and 21). Every DPS list we had then was ranked
on 180s, and the two Enhancement Phase 1 lists on 240s. We didn't rank them again for this, so each
one moves to 170s the next time it is ranked in full. Tank and healer lists take their lengths from
the boss encounters.

`USE_DUR` was 90 for every DPS list until 2027-01-01, when it became the report's fight (user). The
DPS lists ranked before then keep `use_dur` 90 until they are ranked again. A list already on 170s
only needs its slots with a use item (those with a `cooldown` line, usually `trinket`, often
`mainhand`, `offhand`, `head`, `legs` or `chest`) ranked again, with `MIX_DURS=1`: a slot without
one shares the base set's use values with every item it ranks, so its losses don't move. From 2026-11-20 to the rework the same day, the list was ranked on 45s with the uses in.

It runs the DPS Report's default
Enhancement fight (Orc, Engineering and Leatherworking, level 63 boss) with the talents
the user plays, from a real pre-raid set. `TALENTS` sets the talents, and the default is
`053303102-055030110051012251-02` (2026-11-14). The search takes the item pool's rows at
`PHASE` (0, what Forever has now) or earlier, see The item pool. It keeps 25 items a slot. Our item data puts Classic patch 1.10's Dungeon Set 2
chain in phase 1 or 2, so its summoned bosses' drops (Sothos and Jarien, Lord Valthalak, Kormok,
Isalien, Mor Grayhoof, Theldren) are `out` in the hand check. Forever made the chain Mokvar's Five
Thunders upgrades, so Beads of Ogre Might (Falrin's Vendetta, a step without a summon) is open. The other way round, the items the hand check marks `include` are phase 0 whatever
their Classic phase. Our data takes its phases from Classic, where these came later, but Forever has
them now: the Darkmoon cards and ticket rewards (the Faire is open), Totem of Rage (Magmus) and
Totem of Sustaining (Scholomance), the Defilers' Arathi Basin rewards (doubtful until we know
Arathi Basin is open), and every other item the hand check keeps that our data puts after phase
2, so a doubtful item is marked on the list rather than left out. The list keeps the off hand empty next to its two hander
(`-gear-rank-two-hand-only`). Then it ranks the enchants on the set (see Enchants), with
`phase0_enchants.json` as the hand check, and the items on the set with its best enchants, and
the conditional items with their condition met (see Conditional ranks), and the items with a use
with their use on cooldown (see On cooldown ranks) and against several mobs. Last it writes the
effect values.

`AOE_TARGETS` is how many mobs the uses are also valued against (4 by default, 0 leaves it out),
for the `vs 4 mobs` lines (see Uses against several mobs). The user's dungeon pulls are often
several mobs, and 4 is a typical pack.

`USE_BOSS_DUR` is the boss fight the uses are also valued on, for the `vs boss` lines (see Uses on
a boss). It is 0 (off) by default, so lists ranked without it don't change, and tanks and healers
never get it. When it is on, it is the same 170 as `DUR` (user, 2026-12-21).

The Enhancement Phase 1 raid list was ranked with `DUR=240 USE_DUR=240 USE_BOSS_DUR=0`, so its uses
count on the whole boss fight, and the dungeon list with `DUR=240 USE_DUR=90` (user, 2026-12-11). The
240 is now 170, so the next raid list takes `PHASE=1` with the default lengths (`USE_DUR` is the
request's 170 since 2027-01-01) and the next dungeon list takes `PHASE=1
OUT=ui/enhancement_shaman/bis/level60_phase1.dungeon.bis.json`, whose `USE_DUR` is 90.

`RANK_ONLY=1 tools/rotopt/bis_phase0.sh` skips the gear search (`-gear-rank-only`) and ranks the
list's own picks again, enchants included. It is for a rerun after
a sim or item data change. The ranking still puts in an item that beats its pick. `FROM` is the
list it takes the picks from (the list itself by default), `OUT` writes somewhere else, and any
arguments go on to rotopt after the script's, so `-iters 300` makes a quick check.

A pick the phase no longer has (a later phase's item, or one now `out`) gives its place to the best entry of its list that
the phase has, so the rerun starts from that item and the ranking takes it from there. On 2026-11-26
the Armaments of Battle rewards went out (the Argent Dawn quests aren't in Forever), and
`RANK_ONLY SLOTS=trinket` replaced Talisman of Ascendance this way. Such an item never joins the
pool, and the script drops it from the lists a `SLOTS` run copies from `FROM` too. A copied
list whose pick went out keeps it, and the run warns, so name that slot in `SLOTS`.

A `SLOTS`, `EFFECTS_ONLY` or `USE_READY_ONLY` rerun stops when `FROM` was ranked on other lengths
than `DUR` and `USE_DUR`. A few slots ranked on 170s next to lists copied from a 180s list would read
as one list. `MIX_DURS=1` goes on anyway. A run also stops when its race is of another faction than `FROM` or the
list at `OUT` (a forgotten `RACE`); `MIX_FACTIONS=1` goes on, and a faction copy (`RACE` with an `OUT` of its own) may
start from the other faction's `FROM`. `RANK_ONLY` without `SLOTS` ranks every slot again and takes
only the picks from `FROM`, so it is how a list moves to a new length. The faction lists copy most
slots from the main list, so rank the main list first.

`EFFECTS_ONLY=1 tools/rotopt/bis_phase0.sh` only writes the effect values, for the picks of
`FROM` (about 2.5 min). `EFFECTS_OUT` writes them somewhere else, and `EFFECTS_OUT=none` leaves
them out of a full or `RANK_ONLY` run.

`USABLES_ONLY=1` measures the spec's usables file instead: what each trinket and consumable is
worth on a fight of any length against any number of enemies (docs/usables.md). A run that writes
the spec's list or its dungeon list also measures the file again when the spec has one, about
5 min more, and `USABLES=0` leaves it.

`GEAR_ONLY=1 SPEC=<spec> tools/rotopt/bis_phase0.sh` sims nothing and writes the spec's gear set
(`gearOut` in `phase0_specs.json`, `ui/<dir>/gear_sets/level60_phase0_<spec>.gear.json`) from the
picks of its list (`FROM`, the list itself by default) with their enchants. Without `SPEC` it writes
every spec's. A full or `RANK_ONLY` run that writes the real list writes the gear set too. Each spec
has one (2026-11-24), for the sim UI and the DPS Report's level 60 DPS specs.

`RANK_ONLY=1 SLOTS=trinket,chest tools/rotopt/bis_phase0.sh` ranks only those lists, their
conditional entries and their enchants (`-gear-rank-slots`), and copies every other list and
enchant list from `FROM` (`-gear-rank-from`). The mainhand and offhand lists are scored
together, so naming either one scores both, but only the named one is written anew. The list's
top-level `dps` is the final set's, measured in this run as in a full one, and each copied entry
keeps its `loss` but gets its `dps` again from that measure (the set's DPS less the loss), so no
figure is left from the old set (2026-11-24). The output prints how far the set moved from the old
list's `dps`. A `SLOTS` run writes the effect values only when `EFFECTS_OUT` is set.

## Against online lists

`tools/rotopt/online_bis.py` scores the full sets of online BiS pages against our lists (user,
2027-01-01). The pages are in `docs/online_bis/phase<N>.json`. A set that beats ours, or an item our
search never looked at, means our list needs a fix.

```
tools/rotopt/online_bis.py run --specs mage_frost,arms --work tmp/online_bis
tools/rotopt/online_bis.py merge --work tmp/online_bis
```

`run` writes one file per spec into the work folder and skips the specs that are done, so several
machines can share the specs, and `merge` takes several `--work` folders. It writes
`docs/online_bis/phase<N>_result.md` and `.json`. Without `--specs` it runs every spec of the input but
the ones whose own sessions do it (`--routed` adds them).

Both sets run through `rotopt -gear-eval-sets` on the same seeds, on our list's race, talents, fight
length and `use_dur`, with our enchants. Tanks and healers get the score their lists use. A set is
scored as listed, and again with our pick in place of what a player can't get in the phase. Then each
online item goes alone into our set, trinkets and rings too. A difference counts as a win only past 3
standard errors and 0.5 DPS or points.

A page may link a crafted tier piece and mean the raid one of the same name, so such a set is scored both
ways and compared by the better one, and the report says which. An item the class can't wear leaves its
slot to our pick. Sites that copy each other (`copyClusters` in `diff.json`) count as one set, the best of
them.

For each online item the report says what our list did with it: ranked it, simmed it but left it off,
cut it before the full sims (the shortlist), left it out by a rule, or never had it in the pool. The
reasons come from the search's own rules (`rotopt -gear-pool-why`, `pool_why.go`). It also
names the slots we filled, the items we replaced, passed over or don't have in our database, and the
items whose effect the sim doesn't model. When an online item shares its name with one of another item
level (a crafted and a raid tier piece), it names both IDs, since the input may hold the wrong one.
`--self-check` adds our own list as an online set, whose difference must be exactly 0.

## Before release

Level 30 was the beta's level cap, so the first lists (Enhancement and Elemental) used it as
endgame: mksettings' level 30 boss for 120 sec, with every item a level 30 can wear. We removed
them on 2026-11-05 (user), because BayovCore showed their picks to leveling characters at every
level. Forever came out on 2026-11-04, and the first level 60 list is the Phase 0 Enhancement one
(2026-11-11).
