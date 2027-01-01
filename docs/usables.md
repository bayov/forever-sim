# Usables

`ui/<spec>/bis/<list>.usables.json` says what each trinket and consumable is worth for one spec, in
numbers that hold for any fight: what one use deals to each enemy it hits, what pressing it costs us,
and what the item adds without its use. A formula turns them into DPS for a fight of any length
against any number of enemies, so nobody sims a fight to compare two items. BayovCore reads the file
for its trinket swaps and for what a consumable is worth.

It replaces no list. The trinket ranks (docs/bis_lists.md) say which trinkets the set is built with,
on their fixed fight lengths. This file says what each is worth on the fight in front of us.

Only Enhancement's Phase 1 list has one now:
`ui/enhancement_shaman/bis/level60_phase1.usables.json`.

## The formula

For a fight of `T` seconds against `N` enemies, with the use ready `r` seconds after the pull (0 when
it's ready at the pull, about 30 for an item we just equipped):

```
uses  = 0 when r >= T - delay, else ceil((T - delay - r) / cd)
clip  = min(1, (T - r - i * cd) / secs) for use i from 0, and 1 when secs is 0
hit   = min(N, cap) when hits is "all", else 1
reach = min(N, passiveCap) when passiveHits is "all", else 1
total = passive * reach * T + sum over the uses of (clip * damage * hit) - cost * uses
dps   = total / T
```

The number of uses is whole (user ruling, 2026-12-30: "I want discrete values"). A 5 min use goes off
once in 300 seconds and twice in 301, and a 7 min boss gets two uses of a 5 min item and three of a 3
min one. The first use takes `first` for its `damage` when the item has one and it's pressed at the pull
(within 5 seconds). One that comes later, off a cooldown or behind another trinket, takes `damage`. The
cost counts once a use, however many enemies it hits.

`usablesItem.score` in `tools/rotopt/usables_check.go` is the formula in Go, and
`tools/rotopt/usables_test.go` its cases. Change it there and in BayovCore together.

## The file

At the top: `spec`, `list` (the BiS list it was measured on), `made`, `sim` (the commit), `client` (the
build of the client's facts), `dps` (the set's DPS at 170s) and `inputs` (see Keeping it current).
`items` is by item ID:

- `name`, and `kind`: `trinket`, `consumable`, or `gear` for other equipment with a use.
- `passive`: the DPS of its procs and equip effects, its use never pressed. Plain stats aren't in it,
  since BayovCore's stat score has them. With `passiveHits` `"all"` it's for each enemy near us, up to
  `passiveCap` of them: Dragonbreath Chili's fire burns the whole pack, where Shadow Oil's bolt hits one.
- `use`, when it has one:
  - `cd`, and `group` with `groupCd` for the cooldown it shares: `burst` (offensive on-use trinkets),
    `explosive`, `potion`, `attack speed`, `defensive`.
  - `secs`: how long it works. A use cut off by the end of the fight counts for the part that fit.
  - `delay`: how long after the press an instant use's damage comes, all at once: the Goblin Land Mine's
    13.4 second fuse. A use with less than that left does nothing, so it isn't counted.
  - `damage`: what one use adds on each enemy it hits. For a buff it's the damage we deal more.
  - `first`: the first use's, when it differs beyond noise. The pull has the most cooldowns to buff. On
    a use with a cast time it's lower: at the pull the cast pushes back everything we open with.
  - `hits`: `"all"` for a use that hits every enemy near it, or 1. `cap` is the number of enemies after
    which its total stops growing (Forever's area cap of 10), and `radius` its reach in yards.
  - `cost`: the damage one use costs us: its cast time, its global cooldown and the swing it restarts.
    Only on uses that hit every enemy. A use on one enemy has it taken off `damage` already, since
    nothing tells them apart there. No `cost` means none we could measure.
  - `health`: what one use deals to us.
  - `stat` and `amount`: a use that's one plain stat for its whole time, so BayovCore can value it with
    the stat weights too.
  - `note`: how to press it, or what the numbers leave out.
- `conditional`: the `passive`, `damage` and `first` that replace the item's own under a condition,
  with the condition's `label` ("vs Trolls", as on the BiS lists). An item without the line isn't
  worth more or less there, beyond noise.
- `se`: the standard error of each number.

Damage is negative for an item that makes this spec do less, like a trinket whose use is a channel.
The file keeps the loss, since that's what the sim measured. BayovCore counts such a use as not pressed.

### What it leaves out

- **Mana potions, runes and mana gems.** Mana is only worth damage on a fight that runs dry, so their
  worth depends on the fight's length in a way a damage per use can't say. The few items with a mana
  use (Second Wind, Burst of Knowledge, Headmaster's Charge, Mindtap Talisman) are in the file with
  what they add before we run dry, and a `note` that says so.
- **Consumables that are plain stats** (elixirs, food, stones, scrolls). The stat weights have those.
- **Two uses at once.** Each item is measured on its own on the set. Two haste uses pressed together are
  worth a little more than their sum.
- **Raid buffs' cooldowns lining up.** A use counts the same whenever it goes off after the first.

## How it's measured

`rotopt -usables-out` (`tools/rotopt/usables.go`) sims the list's picks on the DPS Report's fight for
the spec, with its rotation, buffs and consumables. Each number is the difference of two runs with the
same seeds: with the item, and with its use never pressed, or with none of its effects. A trinket takes
the place of the pick the set loses less without. A consumable is measured on the set without the ones
it shares its cooldown with, and Shadow Oil in the main hand against no weapon buff there. The two
consumables that proc all fight, the oil and Dragonbreath Chili, have a `passive` and no use, measured
against 1 and 4 enemies.

- A use runs on short fights it's pressed once in and on long ones it's pressed several times in,
  against 1 and 4 enemies. The two enemy counts tell its damage from its cost, and the two lengths
  tell the first use from the later ones. A least squares fit of the formula gives the numbers.
- Each run's fights differ in length by up to 2 minutes, all with the same number of uses.
  On one exact length the last cast of a fight either still fits or doesn't. Dynamite's 1
  second cast at the pull pushes everything after it 1 second later, so at 60 seconds it cost a shock
  now and then and looked 3 times as dear as at 50 seconds.
- A use that's only damage takes the damage from its own spells, which the sim counts hit by hit.
- The rotation is the report's without what it says about trinkets (`trinketRotation`), so every use
  goes off as soon as it's ready, as the formula counts them. The report's lines hold Rage of the
  Farseer for its own trinket, and with them a use measured what the hold does.
- A defensive use (Vigilance Charm's) goes off as soon as it's ready too. The sim holds those for a
  health share, so the run sets that share to all of our health.
- Cooldowns, shared cooldowns and cast times come from the registered spell, and how long a use works
  and its stat from a few logged fights. The radius comes from the client's tables
  (`assets/db_inputs/forever_use_items.json`), and the run prints where the sim's facts differ from
  the client's.

What it covers: every trinket of the list and of its dungeon list (`<list>.dungeon.bis.json`), the
gear with a use that the effects file knows, and the consumables of
`tools/rotopt/usables_consumes.go`.

## Making it

```bash
PHASE=1 USABLES_ONLY=1 tools/rotopt/bis_phase0.sh
```

It takes about 5 minutes on 4 cores and prints each item as it goes. Arguments go on to rotopt: `-usables-only
19337,10646` measures only those and keeps the others, `-usables-se 0.2` is slower and surer, and
`-usables-verbose` prints every run pair.

A new number within noise of the last file's gives way to the old one, so a rerun doesn't shuffle
items nothing changed for. `-usables-fresh` takes the new ones.

To check the formula against sims it wasn't measured on:

```bash
PHASE=1 USABLES_ONLY=1 tools/rotopt/bis_phase0.sh -usables-check /tmp/check.json
```

It sims every item on fights of 45, 110, 240 and 420 seconds against 1, 2 and 4 enemies
(`-usables-check-durs`, `-usables-check-targets`), about 12 minutes, and prints each item's mean and
worst error. `-usables-check-spread 10` takes fights up to 10 seconds longer or shorter than those.

On 2026-12-30 the mean error was 0.57 DPS over 39 of the 45 items (468 fights), where the sims' own noise
was 0.26, and the worst 5.7. At one enemy the mean was 0.40, at four 0.78.

A second check that day used the fights we have, with the list's own rotation: the latest Barrow Deeps
and Hyjal kills (79 to 232 seconds), Onyxia at 438 to 857, two longer ones, and pulls of 4 enemies at
24 to 33 seconds. All 20 trinkets were ready at the pull, and BayovCore's own code gave the scores.

- The best trinket was the sim's in 27 of 28 fights, and a tie in the other.
- The best pair was the sim's, or within its noise, in 27 of 28. On Ancient of Decay it was 3.0 DPS
  behind when the sim pressed Chained Essence of Eranikus first, and tied when it pressed Blackhand's
  Breadth first, as the formula counts it.
- The mean error of a raid pair was 0.5 DPS. On the short pulls it was 3.7, and up to 33 of 277 too high
  for two uses that share a cooldown. The rotation holds Rage of the Farseer for Eranikus, so a trinket
  pressed ahead of it delays Rage too. The order of the pairs held.

The formula stays off for these:

- **Mana uses** (see What it leaves out). Burst of Knowledge and Second Wind are up to 5 DPS low on a
  4 minute boss with 2 enemies. The Golden Banana, which gives some Intellect and Spirit too, is 3.6 low
  on 7 minutes of 4.
- **Explosives with a cast, on one exact length.** Whether a last cast still fits moves the sim by up to
  20 DPS from one length to the next on a pull of 4. Over 21 lengths from 20 to 60 seconds the land mine
  was 1.4 DPS high, with the cast it had until 2026-12-30.
- **Procs on short pulls of 4.** Heart of Wyrmthalak, Hand of Justice, Maelstrom and Inverted Stopwatch
  gain 3 to 7 DPS more there than the file says, where the best trinkets are worth 100 and up.
- **Buffs against several enemies.** A few gain some from more enemies, too little to count as hitting
  them all: Major Spellblasting Potion is 5.6 DPS low on a 45 second pull of 4, and Manual Crowd
  Pummeler 5.7 of 69 low on 7 minutes of 4.
- **Uses that make us do less** (Circle of Flame, Mindtap Talisman). They cost far more against 4
  enemies than the file says, but nobody presses them.

A new spec gets a file by running the first command with its `SPEC`.

## Keeping it current

- `node tools/dps_report/stale.mjs --usables` says which files are stale and why, in about a second,
  from the files on disk. `inputs` records a hash of everything the numbers depend on: the sim's code
  and the class's, how we measure, the spec's request with its rotation, its talents, the list's
  picks, the items covered, and the database entries and client facts of both. A trinket that joined
  a list without an entry makes it stale too. `tools/sources/stale.py` and the plain `stale.mjs` list
  it as well.
- `tools/rotopt/bis_phase0.sh` measures it again after it writes the spec's list or its dungeon list,
  when the spec has a file.
- A new client build: `python3 -I tools/sources/use_items.py <build>` reads the client's facts again
  (the `update-sources` skill).
- `usables_test.go` fails when a trinket of the lists has a use in the sim and no `use` in the file.
