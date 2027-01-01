<!--
The Healing mode's player-facing text, read by tankheal.py build. Written for players, not converted from the docs:
docs/healing_*.md are the facts behind it, for developers. Short sentences, everyday words, normal WoW terms only. No
tool, file or process names: the build's leak check fails on them (tankheal.py LEAK).

Sections (# level), each a list of ## entries:
  Presets   ## <preset id>: one short paragraph, the banner line of its Specs page (what it's for, what it trades)
  Notes     ## <Class or preset id, comma separated>: <title>, then Markdown; shown under "Good to know" on the
            Specs page of every preset it names (a class: all of its presets)
  Bosses    ## <boss file name>: a line or two on what the fight has and what it leaves out
  Utility   ## <Class>: one line, what the class brings that the score leaves out (shown under each of its presets)
  Method    ## <card title>, then Markdown; a line {bosses} becomes the list of bosses from the Bosses section, and
            {tank_line}, {raid_line} and {heal_points...} the score's own numbers (tankheal.py heal_line_text, heal_scale_text)
  Rotation  from: <regex> / to: <replacement> pairs, applied in order to the rotation's notes (the requests' own)
Every preset and boss needs its entry: the build stops when one is missing.
-->

# Presets

## paladin__holy
Holy Light at the tank, with Flash of Light between casts at whoever is most hurt. Oath of Light kept on the tank,
Divine Favor before a big Holy Light, Holy Shock and Flash of Light when someone drops low. Holy Light only while
you're above half mana, so you don't run dry in a long fight.

## paladin__holy_raid
The tank healer's setup without Oath of Light, every heal going to whoever is most hurt.

## druid__restoration
Rejuvenation kept on the tank, Healing Touch in the rank that fits the damage, Swiftmend and Regrowth when the tank
drops low, and Rejuvenation on the rest of the raid when it fits.

## druid__restoration_raid
Wild Growth and Rejuvenation on whoever is hurt, Swiftmend and Regrowth for anyone who drops low, and Healing Touch
for big gaps.

## shaman__restoration
Riptide kept on the tank, Lesser Healing Wave while you're above half mana and Healing Wave below it, Nature's
Swiftness when the tank drops low. Chain Heal on the raid when the tank is topped. Water Shield, Mana Spring and Mana
Tide Totem for mana.

## shaman__restoration_raid
Riptide on whoever is hurt and Chain Heal as the main heal, Healing Wave for one big gap. Lesser Healing Wave when
someone drops low.

## priest__discipline
Power Word: Shield, Penance, Flash Heal and Greater Heal at whichever tank is more hurt (the tanks trade the boss),
each heal in the rank that fits the damage, and Renew kept on the main tank. Flash Heal first while you have lots of
mana. Power Infusion and Inner Focus for the big heals.

## priest__holy
Renew and Prayer of Mending kept on the main tank, Flash Heal or Greater Heal at whichever tank is more hurt (the
tanks trade the boss), in the rank that fits the damage, Flash Heal first while you have lots of mana. Inner Focus for
the big heals.

## priest__holy_raid
Prayer of Mending on whoever is most hurt whenever it's ready, Power Word: Shield on anyone under 60% health, and
top-rank Flash Heal on whoever is most hurt once they're missing about half of one. No Renew, Prayer of Healing or
Greater Heal: each lost to Flash Heal alone in the sim.

# Notes

## Paladin: Why Human
Human is the best race here, a little ahead of Dwarf and Undead: The Human Spirit's extra Spirit keeps your mana up
in long fights.

## Paladin: Free talent points
Every Holy talent that helps healing is taken, so 7 points sit in Retribution talents that don't heal. Spend them as
you like.

## Druid, Shaman: Why Windshaper
Windshaper is the best race for both. Its edge over the other races is small.

## Druid: Swiftmend keeps your HoT
On Forever, Swiftmend doesn't use up the Rejuvenation or Regrowth it eats. That's why Swiftmend comes up so often in
these rotations.

## druid__restoration_raid: Overhealing
The raid druid overheals a lot, about 60% of its healing, as HoTs land on people who are already full. It doesn't
run out of mana, so it doesn't matter much.

## Shaman: Riptide
Riptide here only puts the heal over time on the target, not the instant heal: Forever's patch notes don't mention
one. If Riptide does heal up front in game, the raid shaman would score a bit higher (about 60 points).

## Priest: What's left out
Shadowfiend and Lightwell aren't used.

## priest__discipline, priest__holy: Holy or Discipline
On the tank, Holy and Discipline heal about the same. Discipline runs tighter on mana in long fights.

## priest__holy_raid: Prayer of Healing
This rotation has no Prayer of Healing. In the sim, it lost or broke even wherever it went: first in line, after
Flash Heal, or after Inner Focus. Flash Heal and Prayer of Mending already heal what it would. Raid logs show priests
casting it about once a fight, after Inner Focus, but in the sim that did no better than leaving it out.

# Bosses

## gharalis
Vicious Bite's big hit and bleed on the tank, and Boiling Scream on everyone: a hit, then damage over time. Raids
trade him between the tanks, and so do ours.

## kathris
Shrouding Bolt's big Shadow hits on the tank. The raid takes little: Haunt on everyone now and then, and Tortured
Mind on a third of the raid.

## dusksong
The longest fight, so mana matters most: the main tank holds her for about 4 minutes of a 5 minute kill, with
Rupture's bleed. On the raid, big random hits: Ricochet, Storm Leap and Shoot. Ruination (about 10,000 on one player,
which no healer keeps anyone through) is left out, and so are the 11 players it killed in 6 kills from the deaths a
raid healer is measured against.

## anara
Arcane and Shadow hits on the tank. On the raid, Lunar Cascade hits nearly everyone every few seconds, and Lunar
Mark burns a few at a time.

# Utility

## Paladin
Blessings (every team here has the same ones), Cleanse (poisons, diseases and magic).

## Druid
Innervate on another healer (a raid healer's goes to the team's priest, and that's in the score; a tank healer,
alone, keeps it), Remove Curse and Abolish Poison, Mark of the Wild
(every team here has it).

## Shaman
Totems for the other groups (Mana Tide and Mana Spring reach the healers' group, and are in the score), Cure Poison
and Cure Disease.

## Priest
Power Infusion on someone else (the Discipline priest casts it on itself, and that is in the score), Fortitude (every
team here has it), Dispel Magic and Abolish Disease.

# Method

## How healers are scored
We turn the boss's damage up until the team starts losing more players than a fixed line. The score is how far it
got, in points: **{heal_points}** is the damage real raids took on that boss, **{heal_points_120}** means the team holds the line at 20%
more than that, and **{heal_points_80}** that it already loses more at 80% of it. So {heal_points_1pct} points are 1% of the boss's damage.
The scale makes a healer's score read like DPS. It is the same for every healer and boss and never changes, so a score
grows with gear. The line is the same on every boss and is set so
the score ranks healers well. It isn't a count of deaths that are fine: the aim is no deaths at all.

This counts everything that matters in a fight: how much you heal, how well your heals land where they're needed,
and whether your mana lasts.

## Tank healer and raid healer
Healers do two different jobs, so they're ranked apart. A 20-player raid here has four healers, split the way real
raids split their healing: about a quarter of it went on the tanks, so one healer heals the tanks and three heal the
raid. Each healer is scored in the same team for everyone, so only its own healing, and what it brings the team,
decides its score.

- **Tank healer**: one healer, alone, heals two Protection Warrior tanks who trade the boss as real raids did. The
  boss stops hitting the tanks for breaks as long and as often as in the real kills. The line is a number of tank
  deaths a fight.
- **Raid healer**: a team of three, this healer with a Holy Priest and a Restoration Shaman, all in one group so the
  shaman's Mana Tide and Mana Spring reach them, heals a raid of 18 through the boss's damage to the raid. The line is a number of deaths a fight of everyone
  but the tanks. The sim leaves out damage no healer could have saved (fire, one-shots, damage nobody can heal).

Every fight lasts as long as a typical real kill of that boss, not the DPS ranking's 2:50.

**Compare scores within a role.** One healer alone on the tanks and a team of three on the raid are different jobs with
different lines, so a raid healer's higher score doesn't make it better than a tank healer.

## The bosses
Four Hyjal Summit bosses, all scored, with the damage real 20-player raids took on them in their first kills
(Warcraft Logs of Forever, December 12 and 13). We picked the ones whose damage is of a kind of its own and left out
the plain ones.

{bosses}

## How the sim heals
- Healers react to damage in about 0.3 seconds, a bit faster or slower each time, like a player.
- Every healer plays as well as a good player would: potions and runes when its mana runs low, and a heal that would
  mostly overheal is cancelled before it lands (past half of it overhealing for most healers, three quarters for the
  Holy Paladin on the tanks).
- Every raid buff is up, and the druid's Innervate goes to the priest when the team has one.
- A healer picks the biggest rank of a heal that fits the missing health, so it doesn't waste mana.
- Shields count as healing as they soak damage, so a Discipline Priest's Power Word: Shield is in its healing a
  second and healing per mana.
- The tables per boss show HPS, overhealing and mana at the boss's normal damage, not at the turned-up damage.

## What the score leaves out
- **Dispels**: nobody dispels in the sim, so Cleanse, Dispel Magic, Abolish Poison and the like count for nothing.
  The bosses here are examples of kinds of damage, not tests of who dispels what.
- **Help for other healers**: Power Infusion on someone else, and totems for groups other than the healers'. A
  shaman's Mana Tide and Mana Spring do count, for the healers' group, and so does a druid's Innervate on the priest.
- **Buffs every team has**: Blessings, Fortitude, Mark of the Wild and Arcane Intellect are the same for every healer.
- **Where players stand**: the sim has no map. Chain Heal and Prayer of Mending only jump to players close enough,
  drawn at random at each boss's spacing, which comes from how close real raids stood.

## The exact math
On each boss, we find the biggest multiple of the damage real raids took there at which the team loses no more players
a fight than the line, the damage it carries:

- **Tank healer**: the tanks' deaths a fight, against {tank_line}.
- **Raid healer**: the deaths of everyone but the tanks a fight, against {raid_line}.

The lines are the same on every boss and set for how well they rank healers: low enough that the deaths come from
healing running short rather than from hits no healer could have stopped, and high enough that the ranking holds
from one set of fights to the next. They don't stand for an acceptable number of deaths. Real raids lost more (4 tank
deaths and 74 others in 22 kills over the four bosses), mostly to damage no healer can stop.

**Score = {heal_points} × damage carried**, averaged over the four bosses. The Ranking lists each healer's lowest boss next
to it. Every healer fights the very same fights, so the ± next to a number is how far it could move by luck, and two
healers whose gap is under twice the luck of that gap are about even (≈). Each boss is fought on fights of its own, so
the luck partly averages out over the four.

Five more columns describe the score without counting in it:

- **Slope**: how fast the deaths climb with the damage where the score is set, in percent more deaths for each
  percent more damage (read from the damage 5% under and over the score, on the same fights). Steep is a cliff: the
  team holds until its mana runs out, then loses many at once. Gentle is spikes: a few players die at any damage, to
  hits that land between two heals.
- **Scares**: how often a fight someone drops under 20% health and lives, at the score's damage.
- **Safe**: the damage at which only 2% of fights have a death (a tank's for tank healers, anyone's for raid healers),
  on the score's scale: how far the team is from deathless. It is information, not part of the score.
- **Mana at score**: the healer's mana at the end of the fight, as a share of its mana at the start, at the score's
  damage. A healer that ends with a lot left isn't held back by mana there, but by spikes or cast time.
- **Casting at score**: the share of the fight the healer spends casting, at the score's damage (a cancelled heal
  counts its whole cast).

# Rotation

from: \bwhoever in my assignment is
to: anyone you're healing who is

from: ^Someone in my assignment is under (\d+)% health: the fast heal\.
to: Anyone you're healing under \1% health: the fast heal.

from: \bhas my HoT\b
to: has your HoT

from: all my mana
to: all your mana

from: \bon ourselves\b
to: on yourself

from: \bon myself\b
to: on yourself

from: ,? the biggest (?:that|whose heal \d+% of) what (?:it|they|is) miss(?:es|ing)? covers(?: \(\d+% of the heal\))?
to: , the biggest rank that fits what's missing

from: : each rank, biggest first, once what is missing covers (?:\d+% of )?its Expected Healing
to: : the biggest rank that fits what's missing

from: once what is missing covers \d+% of its Expected Healing
to: once enough health is missing

from: when what it misses covers (?:100% of )?(?:the heal|it)
to: when enough health is missing

from: and what it misses covers the heal
to: and enough health is missing

from: only once what is missing covers 100% of a Greater Heal 5
to: only once it's missing a full Greater Heal

from: ^Penance once what is missing covers its 3 bolts\.
to: Penance once the more hurt tank is missing enough health for all 3 bolts.

from: the most hurt of my assignment \(either tank as they trade the boss\)
to: whichever tank is more hurt (the tanks trade the boss)

from: the most hurt of my assignment
to: whichever tank is more hurt

from: , whatever it misses
to:

from: \(below 50% mana first\)
to: (first once you're below 50% mana)

from: \bmisses 20% of the HoT\b
to: is missing at least a fifth of the HoT

from: is under (\d+)%:
to: is under \1% health:

from: \s*In the bench that is the tanks, who trade the boss, so the most hurt is the one he hits\.
to: 
