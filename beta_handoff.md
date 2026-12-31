# Beta verification session: handoff

Written 2026-10-10 by the audit session for the session that runs the beta tests.

## Your job

You go through the items in `notes.md` under `# Need to Verify` that we can test on the WoW
Forever beta, and you settle them with the user. The beta stops at level 30, so only items
marked "Beta" (or that you can show work at level 30) are yours. The user plays the game.
You design each test, tell the user exactly what to do, read what comes back, do the math,
and record the answer.

For each item:

1. Read the bullet in `notes.md` and the audit section it points to (`shaman_audit.md`, item
   numbers like 4.13). Look at the sim code it names, so you know what the sim does today.
2. Write the user a short test plan: character, talents, gear, imbue and totems, where to
   fight, how many hits or procs we need and why that many, and what to screenshot or run.
3. Read the results and work out the answer with the numbers shown. Say how sure the sample
   makes us.
4. Show the user the answer and the sim change it implies. Wait for their OK before changing
   anything in the sim.
5. Record it (see "Recording results") and commit.

The user's standing rules apply to you too:

- Don't take tooltips at face value. The beta's tooltips can have bugs. Ask the user before
  changing anything based on a tooltip.
- Sources, best first: the Forever beta itself, then Season of Discovery (the beta client
  reuses a lot of its code), then Anniversary and 2019 Classic. Avoid citing vmangos, it's a
  private server. https://wago.tools/db2 has the latest Forever client data (build 70291 and
  up).
- Rotation changes go to notes.md, not presets. Rerun knobs or talent searches only when the
  user asks.

## Who else is working here

The audit session (`forever-sim-1c` in ListAgents, likely `forever-sim-c3` after a restart
on 2026-10-10. Names change on restart, so check ListAgents) keeps going through
`shaman_audit.md` sections 5 to 11 at the same time, in the same jj working copy. It edits
the sim's Go code and tests, `shaman_audit.md`, and adds new items to Need to Verify. Some
of those new items will be marked Beta and become yours. There is also an older idle
`forever-sim-9b` session. Leave it alone.

You can reach the audit session with SendMessage (find its name with ListAgents). Use it
when a beta result changes something in the audit, or when you need to touch a file it holds.

### Who edits what

| Path | Owner | Notes |
|---|---|---|
| `beta_handoff.md` | you | Keep the status list at the end current. |
| The beta results log | you | See "Recording results". |
| `notes.md` `# Need to Verify` | both | The audit session adds bullets, you remove or rewrite the ones you settle. |
| `shaman_audit.md` | audit session | Send it your results and it records them under the item. |
| `sim/**`, `proto/**`, `ui/**`, `*.results` goldens | audit session | You may change them for an OK'd beta result, with the checks below. |

### Rules for sharing the working copy

These are from when we used jj with one shared folder. Since 2026-12-31 the repo is on git, and each
session works in a worktree of its own (`CLAUDE.md`, "Where to work"), so follow the `cm` skill instead.

- Commit only your own paths: `jj commit -m "<msg>" <path> <path>...`. Never run a bare
  `jj commit`, and never use the `/cm` skill's last step that commits everything left,
  because it would sweep up the audit session's unfinished edits.
- Never commit the working copy's `D beta_log.txt`. The user deleted that file in the
  working copy, and its deletion stays out of every commit unless the user says otherwise.
- Never run jj commands that rewrite or drop other people's changes: `jj restore` (without
  the user's go), `jj abandon @`, `jj squash`, `jj edit`, `jj new` with moved changes.
- Edit shared files (`notes.md`) with small Edit tool changes to single bullets. Read the
  file right before you edit it. Never rewrite the whole file with a script or the Write tool.
- Before you change a file under `sim/`, run `jj diff --summary`. When the audit session has
  uncommitted changes in that file, message it and wait, or ask it to make the change.
- Golden refresh (`make update-tests`) copies every `*.results.tmp` in the repo. Run it only
  when no one else has uncommitted `sim/` changes. Otherwise copy only the `.results.tmp`
  files your change produced.
- When a test fails in a file you didn't touch, check `jj diff --summary` first. It's
  probably the audit session in the middle of an edit. Wait a minute and rerun, and don't
  "fix" it.
- jj sometimes says "Could not acquire lock for index file" when the other session runs jj
  at the same time. The commit usually went through. Check `jj log -r 'master..@'` and see
  the `/cm` skill's notes on divergent leftovers.
- Tests need the item database tag: `go test -tags=with_db ./sim/shaman/...`.
- Don't start long rotopt runs unless the user asks. They slow the machine down for both
  sessions.

### Committing

Commit and push without asking once a piece of work is done (the user's standing rule):

```
git commit -m "<one line in the imperative>

Claude-Session: <your session link from your own system reminder>" -- <your paths>
git fetch origin master && git rebase origin/master
git push origin HEAD:master
git rev-parse HEAD origin/master
```

The push is done when both print the same commit. Tell the user the
commit ID and message.

## How beta testing has worked so far

- The user plays a level 30 Orc shaman on the beta. They also have a level 20 Undead
  paladin and an Undead rogue around level 15, and can make level 1 characters of any
  class (2026-10-10).
- Before 2026-10-10 we read hits from screenshots of the chat combat log. Now the user types
  `/combatlog` before and after a run, and we read the file it writes in
  `/mnt/d/Gaming/World of Warcraft/_classic_beta_/Logs/WoWCombatLog-*.txt`. It has 0.1 ms
  timestamps, every miss, dodge and parry, and a raw damage field that looks like the hit
  before armor and crit. Count SWING_DAMAGE lines, not their SWING_DAMAGE_LANDED copies.
- For the character's setup, the user types `/bayov export` (their BayovCore addon, since
  2026-10-10). It opens a window with race, level, gear, imbues, talents, skills and sheet
  stats as JSON, and the user pastes it to us. It leaves buffs out on purpose. The memory
  `bayov-export` has the layout.
- Before that, the user ran /run lines and screenshotted what they printed. Ones we've used:
  - `/run for i=1,5 do print(i, UnitStat("player",i)) end`
  - `/run print("ap", UnitAttackPower("player")) print("hp", UnitHealthMax("player")) print("crit", GetCritChance()) print("regen", GetManaRegen())`
  - `/run print(UnitDamage("player"))` for the weapon damage range and the damage percent.
- How we count hits: the whole hit is the shown amount plus the overkill. Crits are listed
  apart (melee crits are 2x a normal hit, spell crits 1.5x). Glancing blows are left out.
  Boars of one level all have the same armor, so a ratio of two attacks on them doesn't
  depend on armor.
- The raw data from every earlier test is in `beta_log.txt`, which is deleted in the working
  copy. Read it with `git show origin/master:beta_log.txt`. It lists the weapons the user
  has (Barbaric Battle Axe of Healing 3.6, Twin-bladed Axe of the Owl 2.7, Bloody Brass
  Knuckles 1.6) and the past runs.

## Recording results

- Raw data (every hit, every timestamp, the /run output) goes in `beta_results.txt`. The
  user chose a new file over bringing `beta_log.txt` back (2026-10-10).
- The log reading scripts are in `tools/combat_log/` (its README says how to run them). Copy the
  log to a scratch file first, because it grows while the user plays. Keep the scripts there,
  not in a scratchpad: `/tmp` was wiped once (2026-10-10) and took them with it.
- A settled item comes off the Need to Verify list in `notes.md`. When it settles in the
  sim's favor, remove the bullet. When the sim changes, remove it once the change is in.
  When it only narrows down, rewrite the bullet with what's left.
- When the item has an audit number (4.1, 4.12, 4.13, 7.3 and so on), send the result to the
  audit session so it can record it in `shaman_audit.md`.
- A sim change from a beta result needs a Go test that would have failed before it, like the
  audit's tests in `sim/shaman/enhancement/*_test.go`. Keep the test fast. The user doesn't
  want the suite to grow slow.
- When you learn something future sessions need (a new test method, a beta quirk), save it
  in memory.

## The list

The full text of each item is in `notes.md`. This is the order I'd take them in, by how much
the answer moves the sim's DPS, with what I know beyond the bullet.

1. **Do Windfury Weapon's attacks trigger Flametongue Totem?** The sim procs Flametongue
   Totem on every landed main hand hit, so a Windfury proc can bring 3 Flametongue Totem
   hits (the swing and both attacks). The user remembers seeing only 1. Windfury Weapon and
   Flametongue Totem, then count the Flametongue Totem hits that follow each pair of
   Windfury Weapon hits. Before you plan it, check Flametongue Totem's buff in the client
   (wago SpellAuraOptions: ProcChance, ProcCategoryRecovery and ProcTypeMask) for a cooldown
   that would explain a single proc. Item 4.13, `proc_matrix_test.go`.
2. **Do Flametongue Weapon and Flametongue Totem proc on a miss, dodge, parry or block?** The
   sim procs on every landed hit and counts a block as landed. Fight a mob from the front
   and look for a Flametongue hit right after a Melee or Stormstrike miss, dodge, parry or
   block. Flametongue Weapon blocks Flametongue Totem, so test each one on its own. Item
   4.13.
3. **Do Windfury Weapon's attacks restart the swing timer?** The sim says no (two yellow
   attacks, as in the SoD sim). Era made them extra attacks, which do restart it. The swing
   times around a Windfury proc show it: the next Melee hit comes either on the old schedule
   or a full swing after the Windfury hits. This one needs timestamps finer than a second,
   so it depends on the combat log file or many samples. Item 4.12.
4. **Stormstrike's damage model.** We assume the normalized speed plus 0.3 (3.6 for
   two-handers, 2.7 for one-handers). Two other models fit the data so far. The bullet says
   which runs tell them apart. The data so far is in shaman_audit.md 4.1 and
   `beta_log.txt`. Then **Stormstrike with a dagger** and **Rage of the Storm's +10%
   Stormstrike** use the same method.
5. **Do the Flametongue Weapon and Flametongue Totem procs trigger Elemental Devastation?**
   The sim says no. Elemental Devastation is in row 2 of the elemental tree, so a level 30
   build can take it. A Flametongue crit that brings the buff with no spell crit around it
   answers it. Spell crit is a few percent, so it takes a couple of hundred procs.
6. **Weapon Mastery as a baseline +10%.** The sim doesn't give it, and the level 30 sheet
   showed no bonus. White hits on critters above the UnitDamage range would show it.
7. **Spirit regen of the classes we haven't measured** (druid, hunter, mage, priest,
   warlock). Needs those characters. One GetManaRegen reading below 50 Spirit and one above
   settles a class.
8. **Undead paladin base stats** (paladin section of the list). Needs an Undead paladin.
   Settled, see the status.

Not marked Beta, but maybe testable at level 30. Ask the user whether they're worth it:

- Revelation (the weapon enchant): which spells trigger it, its cooldown, its chance.
- The server batch window (the sim lands white hits and their procs 10 ms after the swing).
- Stacking of the Forever-only elixirs.
- Skipped earlier: the miss rate test (shaman_audit.md 4.4), whether GetManaRegen counts
  MP5 (2.4), Toughness (1.8, item 8.27).

Not yours: anything that needs level 31 or more (the Windfury Totem swing reset needs 32,
Maelstrom Weapon 34, everything under "At 60").

## Status

Keep this current as you go.

Saved by the user for a later session (2026-10-11): Frostbrand Weapon (14) and Spirit regen
of the other classes (7). Dagger and fist Stormstrike (4) ran on 2026-10-12, and the dagger's
1.8 is in the sim. The one-hander's 2.7 was verified the same night (the user, 74 fist
Stormstrikes).
Every other item is settled, parked or assumed. Also watch Healing Stream crits on every new log (the recheck list): the
23:25 log had 8.3%, over the sim's flat 5%.

- [x] 1. Windfury Weapon attacks and Flametongue Totem. Settled 2026-10-10: Flametongue Totem
  procs only on white swings. The client (70291 and 70338) gives its buff ProcTypeMask 0x4,
  and the user saw no proc from Stormstrike on the beta. The audit session made the sim
  change. Windfury Weapon's attacks weren't counted on their own, so the item 2 run checks
  them on the side (it uses Windfury Weapon with Flametongue Totem).
- [x] 2. Flametongue procs on a miss, dodge, parry or block. Settled 2026-10-10 in the sim's
  favor: Flametongue Totem and Flametongue Weapon proc on every landed hit (blocks included)
  and never on a miss, dodge or parry.
- [x] 3. Windfury Weapon attacks and the swing timer. Settled 2026-10-10 in the sim's favor:
  after 3 Windfury procs from Stormstrike, the next swing came on the old schedule (within
  36 ms), so the attacks don't restart it.
- [x] 4. Stormstrike damage model, dagger. Settled 2026-10-12, sim changed: daggers 1.8,
  one-handers 2.7, two-handers 3.6. The user called the one-hander's 2.7 verified after 74
  fist Stormstrikes to 01:59 (2.6 is at least 2.5 standard errors off, beta_results.txt).
  The model is settled (2026-10-10): 30 Stormstrikes with Rage of the Storm fit the sim's
  normalized 3.6, and the other two models each had hits outside their range. Only the dagger
  is left. Rage of the Storm's +10% is off the list: the user said to assume it works
  (2026-10-10), because it only matters at level 30 and the sims we care about most are level
  60. The client agrees (item spell 1309422, +10% to Stormstrike only). We count it in when we
  read the user's Stormstrikes with Rage of the Storm. In the same session, check Stormstrike
  under Blood Fury (item 18): the sim gives it 10% of the weapon's average, as white hits and
  Windfury attacks get on the beta.
  2026-10-11 23:24 (beta_results.txt): 14 Stormstrikes with Poniard (7 to 15, 1.3), raw 56 to
  61, all under the sim's 2.0 range (61.7 to 69.7). Fit 1.77 +- 0.03: 1.8 (the modern
  client's dagger speed) fits, 1.7 is 2.9 standard errors off. Asked for about 15 more to
  settle 1.8 against 1.7. One-hand 2.6 against 2.7 needs a one-hander that isn't a dagger.
  To 00:09 on 2026-10-12: 27 Stormstrikes fit 1.792 +- 0.016, so 1.8 (1.7 is 5.7 standard
  errors off). 7 with Blood Fury up lean toward its weapon part.
  2026-10-12 00:17 to 00:54, the fist (Bloody Brass Knuckles, 1.6): 45 Stormstrikes fit 2.72
  +- 0.03 at the sheet's 395 attack power, so 2.7 leads 2.6 (3.7 standard errors) and 2.4 is
  out. Tonight's white hits run 1.5 over the model (+3.2 standard errors), and read as
  attack power they'd give 2.64, so 2.6 isn't fully out. Blood Fury on Stormstrike fits its
  weapon part on both weapons. The user OK'd 1.8 for daggers only, and it's in the sim
  (StormstrikeSpeed). One-handers stay at 2.7.
- [x] 5. Flametongue procs and Elemental Devastation. Settled 2026-10-11 in the sim's favor:
  9 Flametongue Weapon crits on the fist (00:20 to 00:30) gave no buff, so no Flametongue
  crit triggers it (beta_results.txt). 2026-10-10 respec run up to 21:25: the
  talent works on direct spell crits (2 of 2 Flame Shock crits gave the buff). Flametongue
  Totem crits (3) and Flame Shock tick crits don't give it, as in the sim. Fire Nova crits
  (5) don't either. The sim gave them the buff until 620a81c2 (the user's OK, 2026-10-10).
  Up to 22:16 every direct shock crit gave the buff (9 of 9: Earth, Flame and Frost Shock),
  and no Fire Nova crit (7), Flametongue Totem crit (15) or Flame Shock tick crit did.
  Still open: Flametongue Weapon (about 150 landed swings with it,
  optional).
  Back on Enhancement with Elemental Devastation 3 (23:14:55 export), up to 23:49: no
  Flametongue Totem crit (24), Flame Shock tick crit (2), white crit (42) or Windfury Weapon
  attack crit (6) gave the buff, and the one Earth Shock crit did (tools/combat_log/
  devastation.py). Flametongue Weapon is next, about 150 landed swings on the fist.
- [x] 6. Weapon Mastery baseline. Settled 2026-10-10 in the sim's favor: 128 white hits in the
  15:07 log had raw 191 to 238, inside the sheet's 191.7 to 238.7, and +10% would put 55 of
  them too low. The sheet's damage percent is 1. The user said to assume Weapon Mastery no
  longer exists, at any level.
- [ ] 7. Spirit regen of the other classes. Saved for a later session (the user, 2026-10-11).
  Every class with mana matches under 50 Spirit (0.25 x Spirit at level 1, 2026-10-10). Over
  50 is only checked for the shaman and paladin, and it needs a caster with 50+ Spirit.
- [x] 8. Undead base stats. Settled 2026-10-10: Forever's Undead race is 1.12's + 3 Str + 1
  Agi - 5 Spi for every class. The level 1 rogue and priest match exactly against their 1.12
  rows, the paladin at levels 1 and 20 against the row the sim builds, and the level 1 mage
  once cmangos' swapped Int and Spi are put back. The user OK'd the sim change (generator
  shift, level 60 RaceOffsets, TestForeverUndeadBaseAttributes). Level 1 base health is off
  (paladin 10 under, mage and priest 1 over), and no preset uses it.
- [x] 10. Forever's other races. Settled 2026-10-10: at level 1 the Orc is 0 / 0 / -1 / +2 / -3
  off 1.12 (shaman and warlock), the Tauren -3 / +3 / 0 / +3 / -2 (hunter and druid), the
  Troll 0 / 0 / -1 / +1 / -1 (priest), and the Windshaper -1 / +1 / -1 / +1 / -1 off the
  sim's Human baseline (hunter). Each Forever race is 20 in every attribute plus an offset
  that adds up to 0 and leaves Spirit alone. The user OK'd the sim change (all levels, 60
  included, and the druid's flat attack power below 60). The warrior, hunter and warlock crit
  per Agility at level 1 are off (notes.md), not our sims.
- [x] 9. Can Lightning Shield's orbs miss (audit 5.1, added by the audit session 2026-10-10).
  It rides along with item 2's run: Lightning Shield up, part of the fights on level 33 mobs.
  Answered 2026-10-10: 14 of 71 orbs missed and none of 57 hits crit. The user OK'd it, and
  under Forever an orb now rolls spell hit and never crits (`lightning_shield.go`,
  `TestOrcShamanLightningShieldOrbOutcome`).
- [x] 11. Fire Nova's damage spell (audit 5.4, from notes.md). Settled 2026-10-10: the beta's
  log names SoD's 408424 on every rank 2 hit, not the old totem's 8502. The user OK'd the sim
  change: SoD's base damage and 21.4% at every rank (`fire_totems.go`, a Fire Nova case in
  `TestOrcShamanSpellPowerBeta`).
- [x] 12. Does Flametongue Totem's proc crit chance follow our crit (audit 5.3, notes.md)? The
  user wants it settled eventually (2026-10-10). Its rate fits our crit (12 of 127 at 12.3%
  spell crit) and a flat 5% is unlikely, but that doesn't show the rate moves with our crit.
  Count it again at a second crit chance, about 500 procs each. The Elemental respec without
  Thundering Strikes (5% less crit) is the cheapest way, together with item 5 (Elemental
  Devastation) and audit 5.6 (Call of Flame with Improved Fire Nova).
  The respec (given to the user 2026-10-10), 26 points: Elemental Convection 5, Elemental
  Warding 3, Call of Flame 3, Elemental Devastation 3, Elemental Focus 1 and Improved Fire
  Nova 2 (17, Improved Fire Nova's row needs 15), then Enhancement Ancestral Knowledge 5,
  Mental Dexterity 3 and Improved Ghost Wolf 1 (9, Mental Dexterity's row needs 5 in
  Enhancement, the user). The filler talents don't change damage. With no Thundering Strikes (all crit, 1% a point in the client), spell crit drops
  from 12.3% to about 7.3%. No Stormstrike or Flurry, because Enhancement's row 4 needs 15
  points. The same run shows whether Call of Flame touches Flametongue Totem (sim: no, raw
  18 would become 20) and Searing Totem (sim: yes). The 20:42 export after the respec has
  7.41% spell crit and 49 spell power (no Mental Quickness), and beta_results.txt has the
  expected Fire Nova, Searing and Flametongue Totem numbers at 49. The
  steps: a `/bayov export`, 5 to 10 Fire Novas into packs of 3 or more mobs, then about 500
  Flametongue Totem procs with Windfury Weapon (shocks are fine, Searing Totem is the same
  element), then optionally about 150 landed swings with Flametongue Weapon for item 5.
  First part, 20:42 to 21:02 (beta_results.txt): Fire Nova multiplies Call of Flame and
  Improved Fire Nova (3 of 17 hits over the add range, in the sim since ce6aeeb9 with the
  user's OK), Call of Flame doesn't touch Flametongue Totem, and Flametongue Totem crit 0 of 18.
  Second part, 21:02 to 21:10: Fire Nova 4 of 25 over the add range, and the average hit
  before and after the respec gives x1.377 +- 0.013 without the client's base. Flametongue
  Totem crit 0 of 29.
  Third part, 21:10 to 21:25: Fire Nova 5 of 41 over the add range. Flametongue Totem crit 3
  of 57 (5.3%) since the respec.
  Fist weapon from 21:31:52 (21:30 export: Bloody Brass Knuckles 1.6, spell crit 7.16): the
  user is leveling Unarmed and then keeps going for the 500. Flametongue Totem crit 5 of 83
  (6.0%) since the respec. The proc hits 8 on the fist (18 on Rage of the Storm).
  Up to 22:16: 18 of 284 (6.3%) since the respec, 13 of 209 on the fist.
  Both builds together favor our spell crit over a flat 5% (6.6 to 1), but a flat 7.3% fits
  as well: 9.4% and 6.3% are only 1.1 standard errors apart. The 127 procs at 12.3% are the
  weak side, so the next step is about 400 procs after the respec back to Enhancement (12%
  spell crit), not more at this build.
  New log from 22:18:51 (client restart), up to 22:33: 13 of 133 on the fist, so 31 of 417
  (7.4%) since the respec. Against a flat 5% our spell crit is now 48 to 1, but a flat 7.9%
  fits all three counts as well (1.3 to 1). The Enhancement 12% build is still the next step.
  Parked 2026-10-10: the user said to assume a flat 8% for now and test more later. The sim
  gives the proc a flat 8% under Forever since 79450996 (FlametongueTotemCritChance). When the
  user is back on the Enhancement build, count about 400 procs at 12% spell crit. Our spell
  crit predicts about 49 crits there and a flat 8% about 32. Near 12% means back to our spell
  crit (with the user's OK), near 8% settles it.
  Back on Enhancement (23:14:55 export, 12.02% spell crit), new log from 23:25:48. A weapon
  swap at 23:26:33 lowered max mana by 90 and max health by 60, so the spell crit is a bit
  under 12% (export pending). Up to 23:49, on the fist: 24 of 202 (11.9%), where our spell
  crit expects 24.2 +- 4.6, melee crit 21.0 and a flat 8% 16.2. Pooled with the earlier runs,
  our spell crit leads a flat 8% about 5 to 1 and the best flat rate (9%) about 3 to 1.
  At 00:09:59 (2026-10-11): 46 of 400 at 11.81% spell crit (23:54 export), where our spell
  crit expects 47.2 and a flat 8% 32.0. Our spell crit leads a flat 8% 15 to 1 pooled, and
  the rate moved with our crit (11.0% near 12%, 7.4% at 7.3%). Settled 2026-10-11: the user
  OK'd our spell crit, and the flat 8% (FlametongueTotemCritChance) is gone. The notes.md
  bullet is gone too.
- [x] 13. Glancing by mob level (audit 4.6). Parked 2026-10-10: the user called it good enough
  for now. Up to 20:25, +2 (25 of 72) and +3 (26 of 66) fit the sim's 30% and 40%, and also
  the rule on our real skill (32% and 42%), which would take about 2000 swings a level to
  tell apart. The -1 glance, the low +1 and +4 and +5 over the cap don't touch any sim we
  run. No sim change. Keep counting it on new logs (the recheck list).
  2026-10-10 21:31: with a fist weapon at Unarmed 85 (of 150), all 8 landed swings on a level
  29 mob glanced. The sim's rule uses our level times 5, not our skill, so it gives 0 there.
  So glancing goes by real skill when it's under the most for our level. That only matters
  with low skill, so still no sim change. Leave out fist swings from the glancing counts
  until Unarmed is 150.
- [ ] 14. Saved for a later session (the user, 2026-10-11). Frostbrand Weapon rank 2 at level
  30 (audit 7.5, notes.md, added by the audit session 2026-10-10). The sim gives it 9 procs a
  minute, so 49.5% a landed main hand hit on Rage of the Storm (3.3) and 24% on the 1.6 fist.
  It hits a flat 54 + 10% of spell power, times 1.15 with Elemental Weapons 3/3, with no
  weapon speed term. At 49 spell power and no Elemental Weapons that's 58.9. About 100 landed
  hits on Rage of the Storm show the rate, and the hits show whether rank 2 loses a flat
  amount like Flametongue Weapon ranks 2 and 3 (about 2 and 5). Rank 2's proc is spell 8037
  (the others are 8034, 10458, 16352 and 16353). Another shaman ("Szm" in the 15:07 log) had
  raw 63 on two rank 2 hits, which fits no cut, but we don't know their level or talents. No
  rush: fit it in when the user plays with Frostbrand.
- [x] 15. Does a shaman imbue stack with an oil or a sharpening stone (notes.md, added by the
  audit session 2026-10-11)? Settled 2026-10-11 in the sim's favor: the user says it stacks.
  The notes.md bullet is gone. The sim says yes under Forever. The client puts shaman imbues
  in a new kind of weapon enchant (effect 360), and oils and stones keep the old one (54).
  Test: put a stone or an oil on the weapon, then Rockbiter or Windfury Weapon, and check
  that both stay. The ENCHANT_APPLIED and ENCHANT_REMOVED lines name the enchant ("Windfury
  1") and the weapon. We already know a second shaman imbue replaces the first (Flametongue
  came off when Windfury went on at 19:28:26 on 2026-10-10), and an imbue lasts 60 min. No
  oil or stone shows in our logs so far. Low priority.
- [x] 16. Lightning Bolt rank 5 at level 30 (audit 7.12, notes.md, added by the audit session
  2026-10-11). Settled 2026-10-11 without a log. The user has seen a bolt with a cast time
  start the swing timer over, as in the sim (audit 3.2). An instant bolt leaving it alone
  stays the user's call from 2026-10-08 (Maelstrom Weapon needs level 34). The user said to
  assume the damage works as intended, so the sim's raw 78.3 to 89.7 plus 71.4% of spell
  power stands. The 2.5 sec cast and 85 mana match the client (70338). The notes.md bullet is
  gone. A bolt in a later log goes on the recheck list.
- [x] 17. Healing Stream's healing power (audit 7.28, notes.md). Settled 2026-10-11 from the
  exports, in the sim's favor. The sheet's healing is spell power plus 10: 101 at 91 spell
  power and 59 at 49. Naga Battle Gloves give +10 healing, and the sim's database has it.
  Rank 2 heals 6 + 2.2% of healing: 8.22 at 101, where 750 heals in the 15:07 log averaged
  8.21, and 7.30 at 59, where 404 heals in the 23:25 log averaged 7.29. No sim change.
- [x] 18. Blood Fury (audit 9.1, notes.md). Settled 2026-10-11, sim changed. The sim gives +10% attack power and spell power
  for 15 sec, from our totals when it starts, with the 1.5 sec GCD. wowhead's Forever tooltip
  says a flat 169 attack power and no spell power. Test: two `/bayov export`s with the same
  buffs, one before Blood Fury and one within its 15 sec. At the 23:54 export (387 attack
  power, 49 spell power) 10% gives about +39 and +5. With the combat log on, spam Lightning
  Shield right after Blood Fury: a gap of 1.5 sec or more between the two casts means Blood
  Fury uses the GCD. Whether the 10% follows our attack power during the 15 sec is left out
  (a new Strength of Earth would move it by about 4).
  2026-10-11 20:20 exports: attack power 381 to 419 and spell power 49 to 54, so +10% of
  both, as in the sim. Healing went up 10% of the healing (59 to 65), where the sim gives
  10% of spell power (heals only). The sheet's main hand damage went up 21.3, where 38
  attack power gives 9.0. Still open: the GCD (the 20:20 log came out empty) and whether
  white hits with Blood Fury up reach past 245.8 raw (the sheet says up to 258.1).
  20:25 log: Blood Fury went off inside Flame Shock's GCD and Lightning Shield came 1.42 sec
  after it, so it's off the GCD. White hits with it up had raw 255, 248, 225 and 248, so 3
  of 4 are past 245.8. The client gives it only the three 10% auras, so the server puts the
  10% on the weapon's damage too. Implied sim change, waiting for the user's OK: the whole
  weapon hit times 1.1 in place of +10% attack power, +10% spell power, and no GCD.
  Fist exports (20:43 and 20:44): the average main hand went 1.1000 times too (79.23 to
  87.15, where +10% attack power gives 83.65). Clean GCD try at 20:48:50: Lightning Shield
  went off 0.245 sec after Blood Fury, so no GCD (the earlier waits were the shocks' GCD).
  Unchecked: Stormstrike and Windfury attacks with Blood Fury up (fits the dagger
  Stormstrike session, item 4).
  Sim change OK'd by the user on 2026-10-11 and done: no GCD, and +10% of the healing-only
  stat too (`racials_forever.go`, test `blood_fury_test.go`). Worth +1.4% to +2% at level 60
  in a 60 sec fight and about +0.1 DPS on the Level 30 preset. Still open: the weapon part
  (+10% attack power plus 10% of the weapon's average damage). The user is collecting more
  fist hits first. At 22:05:09 the log had 81 fist hits with it up, ratio 1.099 +- 0.009.
  Final run to 22:58 (beta_results.txt): 163 white hits at 1.107 times, and 27 Windfury
  attacks with it up at mean raw 93.4, where +10% attack power plus 10% of the weapon's
  average gives 92.4 and +10% attack power alone 88.9. So Windfury attacks get the weapon
  part too. Windfury Weapon's bonus from every log is 50 +- 3 (rank 1 gives 46). To 23:08:
  187 white hits at 1.105 times, 34 Windfury attacks at 93.6. The user OK'd the weapon part
  and the sim has it: each weapon's range goes up by 10% of its average while Blood Fury is
  up (`racials_forever.go`), +0.5 to +1.1 DPS on the Level 30 preset. Stormstrike gets it
  too, unchecked (item 4).

- [x] Windfury Totem and Flametongue Totem together. Settled 2026-11-08 by the user on the
  beta: they don't stack, and the one placed last takes hold. The sim changed the same day
  (the weapon's totem slot holds the last one placed), and the presets lost the raid's
  Flametongue Totem. Open: whether a totem buff our imbue turns off still pushes the other one
  out (notes.md, Shaman).

## Recheck with every new log

The user wants the settled answers checked again as more data comes in, now and after
release (2026-10-10). Each one is a hypothesis that held on one run. When you read a new
combat log, run these checks on it too, and tell the user when one breaks.

- Lightning Shield orbs miss at the spell miss rate for the mob's level and never crit
  (item 9). A crit, or a miss rate far from the spell table, breaks it. Count only MISS. An
  IMMUNE is a mob immune to Nature, like Thundering Boulderkin.
- Stormstrike's raw damage stays inside (weapon roll + AP / 14 x 3.6) x the percent bonuses,
  with 2.7 for one-handers and 1.8 for daggers (item 4). Rage of the Storm's +10% is assumed. Read AP from the
  white hits in the same log, not the sheet. A hit outside the range breaks it.
- Blood Fury follows attack power while it's up (2026-10-12 00:59: a +18 scroll added 20 under
  it, beta_results.txt). The sim makes it a x1.1 multiplier since then.
- Blood Fury: white hits and Windfury attacks with it up average 1.1 times the ones without
  it (+10% attack power plus 10% of the weapon's average, item 18). A Stormstrike with it up
  should too. Both ends of the white range move up together, by about 8 on the fist.
- Flametongue Totem procs on every landed white swing (blocks and glancing blows too) and
  never on a miss, dodge, parry, Stormstrike or Windfury Weapon attack (items 1 and 2).
  Leave out swings where the totem wasn't up or in range, and swings where a Windfury Weapon
  attack or an orb killed the mob within 130 ms (the proc comes 0 to 10 or 90 to 127 ms
  after the swing). The buff stays a few seconds after we run 40 or more yards from the
  totem. tools/combat_log/ftt.py sorts every landed swing by the totem's state. Up to 19:52 all
  67 swings in range of a live totem on a mob that lived procced, and 63 of 63 from 20:09 to
  20:25.
- Flametongue Weapon procs on every landed swing and Stormstrike (blocks too) and never on a
  miss, dodge or parry (item 2). Leave out a hit that kills the mob, and the swing that
  breaks Ghost Wolf (it lands in the form, without the weapon).
- Flametongue Weapon rank 3 hits 5 below the client's points at level 30 (audit 7.3, in the
  sim since 74d6e639): 884 / 100 x weapon speed - 5 + about 10% of spell power, times
  Elemental Weapons when we have it. At 49 spell power and no Elemental Weapons that's 14.0
  on the 1.6 fist and 29.1 on Rage of the Storm. Average the normal unresisted hits on each
  weapon. An average more than about 0.5 off breaks it. The fist averaged 14.03 over 117 hits
  (2026-10-11).
- Fire Nova hits name damage spell 408424 at rank 2 and do 102.94 to 117.06 + 21.4% of spell
  power (item 11). The raw field drops the fraction. With Call of Flame 3 and Improved Fire
  Nova 2 that's times 1.15 x 1.2 (audit 5.6, 156.5 to 176.0 at 49 spell power). A hit over
  that range, or an average far off 1.38 times the base, breaks it.
- Searing Totem's bolts do 19 to 25 + 1.7% of spell power at rank 3 and use our spell hit
  and crit (audit 7.22). The log's raw damage drops the fraction.
- Searing Totem's bolt gap (audit 7.22, the user waits for more data). The cast takes 2.21
  sec, and the next cast starts about 0.22 sec after it, or about 0.6 sec in a quarter of
  the gaps. It doesn't wait for the bolt to land, which flies 19 yards a second: the gap is
  the same with the totem 2 or 19 yards away. Over 72 gaps up to 16:16 the mean is 2.527 sec,
  plus 21 gaps from 18:27 to 18:42 at 2.480, so 2.516 over 93 (sim 2.5), and a 40 sec totem fires 16 bolts. tools/combat_log/searing.py leaves out gaps
  where the mob moved or the totem switched mobs.
- Partial resists on our spells, by mob level (audit 5.2, the audit session proposed to drop
  the sim's level based partial resists under Forever). Count the landed hits of spells
  that can partially resist (Flametongue Weapon, Lightning Shield orbs, Searing Totem, Flame
  Shock, and Earth Shock under Forever since audit 7.8) and how many had a resisted amount. On SPELL_DAMAGE the resisted field is row[-7],
  because spell lines end with an extra "ST" field. Base total (the audit session, up to
  16:05): 0 of 257 on level 33 to 35 mobs, where the sim expects about 57. Plus 16:05 to
  16:16: 0 of 38 on level 33. Count dungeon bosses and elites apart from regular mobs
  (the audit session, notes.md Need to Verify), because Forever could keep the rule for
  them only. Under Classic rules about 24% of hits would be partly resisted at +4 and 12% at
  +2. The log has no elite flag, so tell them apart by name (Bloodmage Thalnos 34, Vishas 32)
  or by the max HP in the advanced fields. Leave out mobs with a school resistance: the
  level 29 Elder Cloud Serpent resisted 20% or 30% of every Nature hit and no Fire (19:30).
  Up to 19:32 no other mob of level 27 to 35 resisted any part of a hit.
- School resistance (notes.md Need to Verify, audits 5.2 and 7.8; the user wants it explored
  more later, 2026-10-11). Whenever a log has mobs that resist a school, count each school's
  resist steps per mob name: the share each hit lost, and full resists (RESIST, not MISS).
  recheck.py prints a "resisted:" line for each mob and school with any. The resisted field
  is a share of the raw field (before the Stormstrike mark), not of the amount. Up to
  2026-10-11 only the level 29 Elder Cloud Serpents (Nature: 5 hits at 20% off, 10 at 30%
  off, 3 Earth Shocks fully resisted) and one Crocolisk Lightning Shield orb (30% off) did,
  all in 10% steps where Classic uses 25%. Also watch whether Frost Shock and Frostbrand
  ever partly resist (they slow, so they might be binary).
- Lightning Bolt rank 5 (spell 943, audit 7.12, assumed by the user 2026-10-11), whenever a
  log has one. Raw on the normal hits should be 78.3 to 89.7 plus 71.4% of spell power. The
  spell power is the cast line's field plus Mental Quickness (15% of Intellect a point),
  because the field leaves Mental Quickness out: 143.3 to 154.7 at 49 plus 42, times
  Concussion if taken. The cast takes 2.5 sec from SPELL_CAST_START to SPELL_CAST_SUCCESS
  (without Elemental Alacrity). The cast success line logs the cost (85) right after our max
  mana. Our next Melee comes a full swing after the cast ends.
- Spell crits by spell and by mob level (audit 5.3, the audit session). Count crits out of
  landed hits, Lightning Shield left out because it never crits. On spell lines the crit flag
  is row[-4], because of the trailing "ST". Leave Windfury Weapon's attacks out, they're
  melee. tools/combat_log/crit.py counts by spell group and level. Base totals, the whole
  WoWCombatLog-101026_150733.txt up to 19:32:39 (12.3% spell crit on the sheet): Searing
  27/215, shocks 8/82, Fire Nova 4/23 (together 39/320, 12.2%), Flametongue Weapon 24/198
  (12.1%), Flametongue Totem 5/82 (6.1%), Flame Shock ticks 15/122 (at 1.5x, audit 5.7).
  Plus 19:32 to 19:52: Flametongue Totem 7/45, so 12/127 (9.4%). Both Flametongue procs
  started low by chance and came up, so the sim keeps the full chance for them (2026-10-10).
  Whether the totem's rate moves with our crit is item 12. A flat 5% for the totem is 1 time in 38, but 12.3% and 7.3% need about 500
  procs to tell apart. The sim lets every player DoT tick crit under Forever, at the crit
  chance of the moment (ruleset.go canCrit).
- Improved Stormstrike's regen buff (1238931) comes on every Stormstrike cast, missed,
  dodged and parried ones too (the audit session, 93 of 93 in the Shimmering Flats log, 17 of
  17 from 18:27). It comes with the cast, so a hit that lands late (105 ms once) shows it
  before the damage.
- The Stormstrike mark (aura 17364 on the mob) comes only with a landed Stormstrike, blocks
  too, and not with a killing blow, a miss, a dodge or a parry (55 of 55 landed non-killing
  ones up to 18:42, and none of the 30 misses, dodges and parries or the 8 killing blows).
- Healing Stream crits under Forever (the audit session's sim change). Our own totems' heals
  crit on 29 of 605 up to 19:52 (4.8%), well under the sheet's 12.3% spell crit, while
  Searing Totem's bolts crit at the full chance. The 23:25 log (2026-10-11) had 32 of 384
  (8.3%) at 11.81%, 3 standard errors over the sim's flat 5%, so 61 of 989 (6.2%) together.
  Heals on the totem itself count too (14 of the 32). Count only heals from our own totems: the
  log has other shamans' totems too.
- Stoneskin Totem (audit 7.29, the sim since 91217b13). Rank 3 takes 11 off each mob swing
  on us before armor at level 30. The old sim took 30 off after armor. Run
  tools/combat_log/stoneskin.py: it finds our armor from the hits outside Stoneskin, then
  counts the hits inside it that fit each reduction. Base: the 15:07 log (572 armor) had 66
  of 77 fit 11 before armor and 5 fit 11 after. The 23:25 log (1637 armor) had 132 of 221 fit
  11 before armor, and 86 fit nothing off (probably out of the totem's range). At high armor
  11 before armor looks the same as about 7 after it, so a low armor log tells them apart.
- After a Windfury Weapon proc from a Stormstrike, the next white swing comes on the old
  schedule, not a full swing after the proc (item 3). Skip procs with a Flurry change in
  between.
- Parry haste follows Classic's rule, for mobs and for us (audit 6.2, the audit session's sim
  change, 5740215a). With more than 60% of the swing left, the next swing comes 40% of the
  swing sooner. With 20 to 60% left, it comes 20% of the swing after the parry. With 20% or
  less left, nothing changes. Base counts up to the audit session's read: 58 of 58 mob
  parries within 0.1 sec, and 23 of our 25 within 0.16 sec (the other 2 waited on a cast).
  tools/combat_log/parry.py (from the audit session's enemy/fit.py) takes each mob's speed from
  its most common swing interval, so the 3.05 sec Boulderkin and the 1.2 sec Needles Cougar
  fit too. It breaks ties in the same ms by file order. The whole log up to 20:25: mobs 72
  of 73 within 0.1 sec (largest 0.11), us 23 of 29 within 0.1 sec, 3 more within 0.16
  (Flurry changed our speed), and 3 swings that were already late (19:49:02, 19:52:01 and
  20:21:01, the swing was held).
- Glancing by mob level (audit 4.6, parked as good enough with the sim's rule, 2026-10-10).
  Count our white swings that glanced out of all our white swings (misses, dodges and
  parries included), per target level. The mob's level is the field just before the damage
  suffix on the mob's own SWING_DAMAGE lines (row[-11]), matched to our target by GUID.
  Note our weapon skill from the latest `/bayov export` too (Two-Handed Maces was 149 of 150
  at 14:50 and still at 18:21 on 2026-10-10). Base totals (WoWCombatLog-101026_150733.txt up to 15:51, the
  audit session's count), plus 16:04 to 16:16: level 33 23/55 (42%), level 34 66/111 (59%),
  level 35 6/8. Plus 18:27 to 18:42: levels 27 to 29 0/61, where the sim gives 0. Plus 18:57
  to 19:06: level 34 10/21, so level 34 is 76/132 (58%). Plus 19:06 to 19:32: level 34
  26/55 and levels 27 to 29 0/68. So level 34 is 102/187 (55%) and levels 27 to 29 0/129.
  Whole log up to 20:09 by mob level: 0/175 at levels 24 to 28, 1/68 at 29 (a Thundering
  Boulderkin at 19:58, the first glance below our level), 0/7 at 30, 3/11 at 32, 23/57 at 33,
  102/187 at 34, 6/8 at 35. Plus 20:09 to 20:18: 1/9 at 31 and 20/50 at 32. Whole log up
  to 20:25: 3/33 at 31, 25/72 at 32 (35%), 26/66 at 33 (39%). tools/combat_log/glance.py counts by level, with the mob's level from its spell
  lines too. The level field on our own lines is our item level (33), not our level. Add
  each new log to these. Without the cap the sim would give 50% at +4 and 60% at
  +5. The glance at -1 fits glancing on our real weapon skill (149): 10% plus 2% a point of
  the mob's defense over 149 gives 2% at -1.
