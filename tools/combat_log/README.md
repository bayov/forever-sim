# Combat log helpers

Scripts that read a WoW Forever combat log: the parser, damage and proc counts, glancing,
parry haste, partial resists and gear swaps. They started in the beta verification session
(`beta_handoff.md` has the tests and the recheck list they served), but they work on any log
from the beta or the live game. They moved here from a session scratchpad when `/tmp` was
wiped on 2026-10-10.

## Reading the log

The user turns logging on with `/combatlog` in the game, and the file lands in the client's
`Logs` directory as `WoWCombatLog-MMDDYY_HHMMSS.txt`. For the beta that is
`/mnt/d/Gaming/World of Warcraft/_classic_beta_/Logs/`.

The client holds lines in memory and writes them in pieces (measured 2026-10-11 and 12).
While we fight it writes every 4 to 8 sec, and the newest line in each piece is about 1 sec
old. When we stop fighting it can hold lines for minutes: nothing from 00:01:12 to 00:04:18,
then 31 KB at once. So the end of a test may only show up after the next fight. Read the
file's own write time (`stat -c %y`) against the last line's time. WSL's `date` ran about 7
sec ahead of the Windows clock that the log uses.

Each client start begins a new file (on 2026-10-10, `WoWCombatLog-101026_150733.txt` up to
22:16 and `WoWCombatLog-101026_221851.txt` after a restart), so take the newest one.

The file grows while the user plays. Copy it to a scratch file first and run every script on
that copy, or two scripts can read different data:

```sh
cp "/mnt/d/Gaming/World of Warcraft/_classic_beta_/Logs/WoWCombatLog-101026_150733.txt" /tmp/log.txt
python3 -I tools/combat_log/recheck.py /tmp/log.txt 21:32:25 [22:16:00]
```

Every script takes the log and an optional window, as `HH:MM:SS` strings compared against
each line's time of day. They import `cl.py` from their own directory, so `python3 -I` works.

The raw damage field is the hit before the target's armor, the crit and any damage taken
modifier on the target, and the amount has all of them. A marked Earth Shock (the Stormstrike
mark) logs raw 120 and amount 145, and a plain one logs the same raw and amount (the audit
session, 2026-10-11). So raw compares straight to the sim's damage before the target's
modifiers. On a killing Earth Shock the server removes the mark 1 ms before the damage line,
so a script that checks the mark at the damage line calls those hits unmarked.

## The archive

`~/wow-combat-logs` is the only archive of our combat logs, as `<client>/WoWCombatLog-*.txt.xz`.
The wow repo's `/sync` adds the new ones (its `archive.py`) and deletes the game's raw logs it
holds once they are a week old. Read one with `xz -dc`. A `/sync` can be a week after we
played, so `archive.sh` copies the game's logs that the archive doesn't hold in full yet into
`~/.cache/forever-sim/live-logs/<client>/`, and drops each copy once the archive has it.
`tools/logcheck` runs it before it reads a log, and reads both (`tools/logcheck/logs.go`).
`FLAVORS` in the script lists the game folders it copies from (`_forever_`).

The `/bayov export` JSONs go in `~/forever-logs/exports/` as `export-<date>_<time>.json`,
named after their `when.date`. `tools/logcheck` pairs each log window with the export taken
closest before it.

`archive.sh` also runs `history.py`, which copies BayovCore's character history out of the
game's saved variables (`SavedVariables/BayovExportHistory.lua` since 2026-10-22, and
`BayovCore.lua` before that) into `~/forever-logs/history/`. The addon records each
gear swap, talent change, level up and skill up as it happens, and keeps the last 7 days. We
keep every record, so `~/forever-logs/history/` is the only full copy. That's why an audit has
to run at least once a week, or the oldest records are gone before we copy them. The wow repo's
`/sync` backs the folder up into `~/wow-combat-logs/history/` once a month. `tools/logcheck` rebuilds an export
for each record (its README has the details).

Some scripts hold numbers from one character and one day, like the weapon models in
`recheck.py` and the fist weapon cutoff in `glance.py`. The last section lists them.

## The scripts

- `cl.py` parses the log (plain or .xz) into events. `cl.dmg(e)` reads a damage line's tail (amount, raw,
  overkill, school, resisted, blocked, absorbed, crit, glancing, crushing), and `cl.miss(e)`
  reads a miss type. `e.me_src` and `e.me_dst` say a line's source or target is our own
  character. They come from the unit flags the client writes ("mine" is 0x511), never from the
  name, because the game changes how it writes names and we play more than one character.
- `recheck.py` runs most of the recheck list over a window: white and Stormstrike raw against
  the weapon models, Lightning Shield orbs, Flametongue procs per trigger, Searing bolts,
  glancing and partial resists by mob level, resist steps per mob and school, Fire Nova's
  spell id and raw, the Stormstrike buff and mark, and Healing Stream crits.
- `ftt.py` sorts every landed white swing by the Flametongue Totem's state (in range, a kill,
  the mob dying within 130 ms, the totem down, past its 5 minutes or over 30 yards) and
  whether it procced.
- `crit.py` counts spell crits by group (Flametongue Totem, Flametongue Weapon, orbs, the
  rest) and mob level.
- `glance.py` counts glancing blows by mob level. It leaves out fist weapon swings from
  21:31:52 on 2026-10-10 (`FIST_FROM`), because the user leveled Unarmed then.
- `fistglance.py` splits white swings by weapon (a raw under 150 is the fist) and mob level,
  with glances, crits and miss types.
- `parry.py` checks the mob's next swing after each parry against Classic's parry haste rule.
- `pushback.py` times every player's casts and channels that took hits, in any number of logs
  (plain or .gz), against a few pushback rules. The sim's rule (1 sec, then 0.8, 0.6 and so on,
  never back past the cast's start) fits 243 of 285 casts within 0.1 sec on the 10-10 to 10-16
  logs. Too few channels took hits to check them.
- `respec.py` reports the Elemental respec run (item 12): each fire and shock spell's hits,
  crits and raw, the auras on us, and the auras that came with each of our spell crits.
- `devastation.py` checks which of our crits give Elemental Devastation (aura 30165): for
  each source, the crits followed by the buff within 0.2 sec, and each buff event with the
  crits before it.
- `searing.py` times Searing Totem's bolts against the totem to mob distance.
- `resists.py` lists partial and full resists of our spells on one mob name.
- `stoneskin.py` counts how much our Stoneskin Totem takes off mob swings on us: before or
  after armor, and how much, with our armor fitted from the hits outside the totem.
- `gear.py` prints our logged max health, spell power, armor, max mana and item level from
  our casts whenever they change, which shows gear swaps and stat buffs or debuffs.
- `threat.py` reads the threat BayovCore recorded during a log (`<log>.threat*.jsonl.xz`, which
  wow-combat-logs' `archive.py` writes next to the archived log): our threat, our pet's and two
  group members' on every mob, which the combat log doesn't have. It groups each player's lines
  into actions (a cast with its landing, an AoE's hit on each mob, a buff with its auras, their
  totems' lines, the energizes they gain; procs and combo points threaten nobody), fits the lag
  that makes the most threat rises cover exactly one action, and takes those rises as samples.
  Per player and ability it prints how many, the median threat and the threat per point of
  damage. Actions not aimed at a mob (heals, buffs, shouts) are split over the mobs the player
  is on, so they're scaled back up ("x mobs"). Falls, drops off the list and a first reading
  after earlier hits are never samples. The game's raw threat is Classic's x 100, and the white
  hits say so. `--rows` prints every change with the actions it covers, `--who` keeps one
  player. It takes the log plain, .xz or .gz, so it runs on the archive directly:
  `python3 -I tools/combat_log/threat.py ~/wow-combat-logs/forever/WoWCombatLog-<date>.txt.xz`.
- `client_spell.py` prints the client's rows for spell IDs from a directory of wago.tools
  CSVs (SpellName, SpellAuraOptions, SpellClassOptions, SpellEffect). Fetch each table from
  `https://wago.tools/db2/<Table>/csv?build=1.60.1.70338` with a desktop user agent.

## Things that are fixed in the code

- The weapon models in `recheck.py`: Rage of the Storm (3.3) at 389 and 392 attack power,
  and Bloody Brass Knuckles (1.6, 24 to 46) at 397 and 387. Update them from a new `/bayov export`.
- The mob's level is the level field on lines the mob is the source of (`f[-11]` on
  SWING_DAMAGE, `f[-12]` on SPELL_DAMAGE). On our own lines that field is our item level.
