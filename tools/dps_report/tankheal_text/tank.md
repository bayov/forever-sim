<!--
The Tanking mode's player-facing text, read by tankheal.py build. Written for players, not converted from the docs:
docs/tank_*.md are the facts behind it, for developers. Short sentences, everyday words, normal WoW terms only. No
tool, file or process names: the build's leak check fails on them (tankheal.py LEAK).

Sections (# level), each a list of ## entries:
  Presets   ## <preset id>: one short paragraph, the banner line of its Specs page (what it's for, what it trades)
  Notes     ## <Class or preset id, comma separated>: <title>, then Markdown; shown under "Good to know" on the
            Specs page of every preset it names (a class: all of its presets)
  Bosses    ## <boss file name>: a line or two on what the fight has and what it leaves out
  Method    ## <card title>, then Markdown; a line {bosses} becomes the list of bosses from the Bosses section
            and {threat_members}, {dps_slot}, {healer_hps}, {score_scale}, {score_point_dps} and the threat curve's {threat_need_low}, {threat_need_high},
            {threat_need_median}, {threat_need_mean}, {threat_full}, {threat_examples} the score's numbers
            (tools/tankscore's constants and threat_need.json; tankheal.py objective_text), and {floor_price},
            {setup_weights}, {setup_classes} and {other_goals} what each setup is scored on (tankscore.AllGoals and the
            specs' tankPreset; tankheal.py goals_text)
  Rotation  from: <regex> / to: <replacement> pairs, applied in order to the rotation's notes (the requests' own)
Every preset and boss needs its entry: the build stops when one is missing.
-->

# Presets

## warrior__protection_max_threat
The most threat a Protection Warrior makes. Balanced's rotation with a point moved from Master of Defense to Improved
Bloodrage, R.O.I.D.S., the Flask of Natural Precision and threat gear. Your DPS can push harder, but you take more
damage and need more healing. Last Stand under 40% health and Shield Wall under 20%.

## warrior__protection_balanced
The all-round Protection Warrior: Deflection, Last Stand, 31 points in Protection with Shield Slam, Shield Block from 40
Rage, Thunder Clap kept up on the boss and Heroic Strike only from 70 Rage. Last Stand under 40% health and Shield Wall
under 20%.

## warrior__protection_max_survival
Balanced's plan with Rage saved for Shield Block: Shield Block from 40 Rage, Heroic Strike only from 70 and a spare
Sunder Armor only from 20, so a block is ready to push the boss's crits off. No Improved Bloodrage, a fourth point in
Anticipation, a Greater Stoneshield Potion and Bulwark of Lost Seasons for the shield. Last Stand under 40% health and
Shield Wall under 20%.

## warrior__protection_max_dps
The most damage a Protection Warrior deals while still tanking: your own damage counts three times as much here.
Balanced's rotation with Rage spent sooner, Heroic Strike from 60 Rage and a spare Sunder Armor from 10, with both
points in Improved Bloodrage, R.O.I.D.S., the Flask of Natural Precision and damage gear. You still keep enough threat
and health to stay within what one healer can handle on an average boss. Shield Block from 40 Rage, Last Stand under
40% health and Shield Wall under 20%.

## paladin__protection_max_threat
Seal of Righteousness and Righteous Fury, Holy Shield on cooldown (and once before the pull), Judgement and Holy Strike
on cooldown, and Consecration whenever it's ready. Templar's Bulwark when you drop under 25% health, and Elixir of Holy
Power with the Greater Arcane Elixir. With Righteous Fury at 80% more threat, Seal of Righteousness's damage beats Seal
of Fury's absorb here.

## paladin__protection_balanced
The same as Max threat: its talents, gear and rotation (Consecration whenever it's ready) also score best when survival
counts once, but with Seal of Fury: its absorb won on most of the bosses it was tuned on, and one seal stays up on every
boss.

## paladin__protection_max_survival
Seal of Fury and Righteous Fury, Holy Shield on cooldown (and once before the pull), Judgement and Holy Strike on
cooldown, and Consecration while you have mana to spare. Templar's Bulwark when you drop under 25% health. Anticipation
for Defense now that bosses crit, Flask of Supreme Power and Elixir of Holy Power. Seal of Fury's absorb is what keeps
you alive here.

## druid__bear_max_threat
Balanced without Frenzied Regeneration, Barkskin only under 70% health, Enrage under 80 Rage, and Primal Bite and Lacerate timed
just after a main hand swing and clear of the next one, so they can roll Windfury Totem.

## druid__bear_balanced
Primal Bite on cooldown, Lacerate to 5 stacks and as the filler, Maul from 20 Rage, Barkskin when you drop under 80%
health, Enrage under 40 Rage and Frenzied Regeneration at 100 Rage. No Demoralizing Roar. No Furor: shift into Bear Form just before the pull.

## druid__bear_max_survival
Lacerate kept at 5 stacks but not the filler, Maul from 40 Rage, Swipe as the filler at 80 Rage, Frenzied
Regeneration from 90 Rage, Barkskin when you drop under 80% health, Demoralizing Roar kept up, Nordrassil's Ward and a
Greater Stoneshield Potion on cooldown. Less threat for less healing needed.

## shaman__warden_max_threat
Maelstrom Weapon with Lightning Bolt at 5 stacks, Elemental Weapons, the attack power trinket, and Searing Totem and
Fire Nova all fight. A bit more threat, but you run low on mana sooner.

## shaman__warden_balanced
Tidal Focus for hit and Improved Reincarnation for 4% more health. Stoneskin Totem and Lightning Shield kept up,
Stormstrike and Earth Shock on cooldown, Lightning Bolt at 5 Maelstrom Weapon stacks, and Onyxia Blood Talisman with
Seed of Eternity for Defense.

## shaman__warden_max_survival
Balanced's rotation with Maelstrom Weapon in place of Elemental Warding and Guardian Totems, and Bulwark of Lost
Seasons with Seed of Eternity for Defense.

# Notes

## Warrior, Paladin: Why Undead
Undead does well here because of Touch of the Grave: a hit of yours that lands can drain the boss and heal you for 4%
of your maximum health, at most once every 15 seconds. Each hit rolls for it, and each target an area attack hits, as
Forever's combat logs show. The tooltip says "up to" 4%, but the drain itself says "equal to", so we count all of it.

## Warrior: Fears
None of these bosses fears its tank, so Will of the Forsaken, and Berserker Rage in Berserker Stance, aren't worth
anything here. Where a boss does fear, raids plan an immunity for it: Fear Ward, Tremor Totem or your own Berserker
Rage. Without one, a fear costs you seconds of threat and can let the boss loose, and Undead's Will of the Forsaken
covers one fear every 2 minutes on top of Berserker Rage. We can't put a fair number on that, so the race tables
leave it out.

## Warrior: Racial buttons
Blood Fury, Berserking, Elune's Light and Eureka! are used on cooldown from the pull. Waiting for the end of the fight
or a few seconds in always scored lower: early threat is what lets your DPS start. Stoneform is different: a Dwarf
saves it for when you drop under 60% health (35% for a Warden), as a low-health button, which beat using it on
cooldown for every tank that can be a Dwarf.

## Warrior: Low-health buttons
Last Stand and Shield Wall are used when you get low, as a careful player would: Last Stand under 40% health and
Shield Wall under 20%, each when it's ready. Health potions aren't used.

## Paladin: No bubbles
Divine Shield, Divine Protection and Lay on Hands aren't used: a tank under a bubble loses the boss to someone
else. Templar's Bulwark is your low-health button instead, used when you drop under 25% health, and it shares
Forbearance with them.

## Druid: Bear Form threat
Bear Form's threat bonus follows Blizzard's patch notes (+115%), not the older tooltip (+50%). If the notes are
wrong in game, bears make a lot less threat than shown here.

## Druid: Furor
Furor's Rage is wasted when you shift into Bear Form before the pull, so none of the setups take it.

## druid__bear_max_threat, druid__bear_balanced: Max threat and Balanced
These two share their talents, Lacerate filler and Maul at 20 Rage. Max threat drops Frenzied Regeneration and
Barkskin and times its attacks to Windfury Totem.

## Shaman: Earth Shock threat
Earth Shock counts as twice its damage in threat, as in Classic. Forever's tooltip only says it causes "a high amount
of threat". If it's less in game, the Warden loses most of its lead in Safe DPS.

## Shaman: More damage taken
The Warden has no plate and no Shield Block, so it takes more damage than the other tanks and needs the most
healing. Its threat comes early instead: Earth Shock with a full mana bar, Stormstrike and totems before the pull.

# Bosses

## gharalis
Vicious Bite: a hit of about 12,000 before armor, then a bleed, with Boiling Scream's damage over time on the tanks
too. Raids trade him between tanks, and so does the sim: he bites one tank for about 11 seconds at a time, then
pauses or turns to a second tank of the same setup, as real raids' tanks had him. The hardest boss here to keep a tank
alive on.

## kathris
Shrouding Bolt: a Shadow bolt of 6,000 to 7,000 about every 40 seconds while you hold him, so Shadow resistance helps.
Each bolt makes the next one hit you harder, and raids swap tanks to shed it: the bolts here hit as hard as they did
on real tanks who swapped. He hits one tank for about 10 seconds at a time, then pauses or turns to the other, as
real raids traded him.

## dusksong
The longest fight: one tank holds her storm form for about 4 minutes. Slow swings, Rupture's hits and its bleed
stacking twice, Lightning Aura's Nature pulses and Storm Leap.

## anara
Arcane and Shadow on the tank: Lunar Fire, Umbral Fire and the pulses of their burns, and Singularity's pull, so
resistance to both helps. Her two halves are mixed together here, and the bursts when the burns end are left out.
Raids trade her between two tanks too, and so does the sim.

# Method

## How tanks are scored
A tank has two jobs: hold aggro so your DPS can go all out, and stay alive. Its own damage helps kill the boss too. We
sim each tank on four Hyjal Summit bosses and measure all three:

- **Safe DPS**: how much DPS a damage dealer can do behind this tank without pulling aggro.
- **Healing needed**: how much healing per second the tank needs to stay alive.
- **Own damage**: the DPS the tank deals itself.

The score turns them into one number: the raid DPS they're worth, times {score_scale} so it reads like a DPS spec's
numbers. More threat lets the raid's top damage dealers go faster, up to
what they can actually do. Needing more healing costs the raid: each extra healer on the tank takes a slot that could
hold a DPS player. And the tank's own DPS counts like anyone's.

**Two limits.** A tank that needs more than {healer_hps} healing, all one healer can do, or whose Safe DPS is under {dps_slot}, an
average DPS player's, loses {floor_price} times as much for every point past the limit. Extra damage doesn't make up for a tank that
one healer can't keep up, or that the average DPS player pulls aggro from.

**Only the gaps count.** The score has no natural zero, so the Ranking shows each tank's gap to the best tank of its
setup: how many points you'd lose taking it instead, a point being {score_point_dps} raid DPS. The ± is how far that gap could move by luck, and tanks within
twice that of the best are marked about even (≈): the sim can't tell them apart.

The setups weigh these differently. **Balanced** counts all of them at their full value, **Max threat** cares most
about aggro, **Max survival** about needing less healing, and **Max DPS** about the tank's own damage. {setup_classes}

{other_goals}

## How the sim plays
- **As well as a good player can.** Every button is pressed on time, with nothing lost to moving, latency or
  mistakes. Real tanks deal less damage than this: in Forever's combat logs, warriors about nine tenths of it while
  they hold the boss, bears about three quarters and paladins about two thirds. The ranking is between tanks played
  this well.
- **Every raid buff and debuff is up**, all fight: the other raid members play well too.
- **Low-health buttons when you're low**: Last Stand, Shield Wall, Barkskin, Templar's Bulwark and Stoneform are
  pressed when your health drops under each setup's threshold and the button is ready, not on a timer.
- **Each boss lasts as long as a typical real kill of it**, not the DPS ranking's 2:50.
- **A steady healer**: the healing comes the way real raids healed their tanks, not from a healer who watches you.

## Safe DPS
Aggro trouble mostly comes in the first seconds of a pull, before the tank has built a lead. So Safe DPS isn't the
tank's average threat: it's the steady DPS a player can do, starting 2 seconds after the pull, without ever going
over the tank's threat, even at the worst moment of the fight. And it's a bad fight's, not an average one's: the
DPS you can keep up in all but 1 fight out of 20, the way healing needed is about the bad fights too. You pull aggro
at 110% of the tank's threat, as in melee range. Forever has no Blessing of Salvation, so every point of your damage
is a point of threat.

**Threat counts as often as the raid can use it.** We simmed the DPS Report's five hungriest damage dealers (two
Fury warriors, the Lone Wolf hunter, the Retribution paladin and the Enhancement shaman) for 1,000 fights on each boss
and took, in each fight, the most threat per second they ever needed from 2 seconds in, in Safe DPS terms (a hunter at
range gets 130%). Those needs run from about {threat_need_low} in a good fight to {threat_need_high} in a hungry one, {threat_need_median} in the middle.
Safe DPS counts for the share of those needs it covers on average: in full up to about {threat_full}, then less and less,
and never more than the average need, about {threat_need_mean}. So {threat_examples}.

## Healing needed
On each boss the tank is healed the way real raids healed their main tank: as often as they did, and as hard as
they did in each moment: more while it tanked the boss, more again while it bled, less while the other tank had the
boss. We scale all of that healing up or down together until the tank dies in 1 fight out of 20. That scale, times
the healing those raids gave on average over the fight, is the healing it needs, in HPS.

It counts everything that keeps a tank alive: armor, avoidance, health and blocks. Spiky damage counts too: a tank
that takes big hits needs more healing than one that takes the same damage in small ones.

Sometimes no amount of healing is enough, when the boss kills the tank between two heals too often. Then healing
needed shows **none** and the score drops far below the rest. A tank that dies in at least 2 fights out of 100
whatever the healing is marked **near the death floor**: its healing needed is steep there, and more healing barely
helps.

**Deaths per healing** says how fast a tank's deaths fall as the healing goes up, around the healing it needs: −5
means 1% more healing cuts its deaths by about 5%. A steep tank (−20 or so) is safe as soon as its healers reach
its healing needed; a flat one (near 0) keeps dying to spikes however much it gets. We read it from the healing that
lets the tank die in 1 fight out of 10 and the one that lets it die in 1 out of 40.

## More healing than real raids gave
A tank that needs a lot of healing pays for it in the healers it costs. But a raid has the healers it has. The scale above says it directly: 1 is the healing real raids gave their
main tank on that boss. A tank whose scale is over 1, by more than twice the sim's own error, is marked **needs X%
more healing than real raids gave (± Y%)**, on the boss it needs the most on. With that tank, plan on more healing
than those raids had.

## The bosses
Four Hyjal Summit bosses count toward the score, with the damage and healing real 20-player raids had on them in
their first kills (Warcraft Logs of Forever, December 12 and 13). We picked the ones that hit their tank in a way of
their own and left out the plain ones. Raids trade Gharalis, Kathris and Anara between tanks, and so does the sim,
over the whole kill: the boss hits one tank of the same setup for a stretch, then nobody for a while, then the next
stretch's tank, with stretches, pauses and the main tank's share as long as real raids' were. The tank off the boss
keeps getting healed and taking what the boss puts on every tank, and after a swap the new tank starts from the old
one's threat, as a taunt does.

{bosses}

## What the sim leaves out
- **Threat drops**: none of these four has one, but some Hyjal bosses do, like Old Gloomlurker's Mournful Blow.
- **Other buttons for when you're low**: health potions and Lay on Hands aren't used.
- **Healers reacting to you**: the heals come at a steady pace whatever your health.
- **Adds**: one boss at a time. A swap's taunt costs no global cooldown here.

## The exact math
On each boss:

**Score = {score_scale} × ({threat_members} × counted Safe DPS − healing weight × {dps_slot} × healing needed ÷ {healer_hps} + damage weight × own DPS − past the limits)**

- **{threat_members} × counted Safe DPS**: the {threat_members} DPS players closest to the tank's threat can all go that fast. Safe DPS
  counts as the average of min(Safe DPS, need) over the hungriest DPS players' fights, so each point more is worth
  the share of those fights that need more than that.
- **Healing needed ÷ {healer_hps}**: how many healers the tank needs. {healer_hps} is what one healer heals a tank for: the middle of
  our healing sim's tank healers, from about 575 to about 730. It's the same on every boss.
- **{dps_slot}**: the DPS a player would add in that healer's slot, the middle of the DPS Report's specs.
- **Own DPS**: the tank's average DPS over the fight, with the weight of its setup.
- **The weights**, next to threat, which always counts once:
{setup_weights}
- **Past the limits**: {floor_price} × ({threat_members} × the Safe DPS missing to {dps_slot} + {dps_slot} × the healing needed over {healer_hps} ÷ {healer_hps}). Nothing for a
  tank within both limits.
- **{score_scale}**: turns the raid DPS into points, so a good tank scores near a DPS spec's numbers. It is the same for
  every tank and setup and never changes, so a score grows with gear.

The score is the average over the four bosses, and what the pages show is each tank's gap to the best of its setup.
Every tank fights the same fights on a boss, so the luck in a gap is far smaller than the luck in either score. Each
boss has fights of its own, so the luck on one boss doesn't carry over to the next, and the average's luck is the
four bosses' put together. Next to a tank's gap, **worst** names the boss it is furthest behind the best on.

# Rotation

from: \s*\(on a timer: a scoring run reads no health\)
to:

from: ,? on a timer \(a scoring run reads no health\)
to:

from: \s*\(a scoring run reads no health\)
to:

from: \s*\(docs/tank_warrior\.md, Round 4 consumables\)
to:

from: : the tank applies its own \(the bench drops the raid's Roar and Shout\)
to: . Only your own counts here, not another player's Roar or Shout

from: ^The defensive on-use trinket on cooldown, on a timer\.
to: The defensive on-use trinket on cooldown.

from: \bour dodges and parries\b
to: your dodges and parries

from: : the tank applies its own slow\.
to: : apply your own slow.

from: \s*\(docs/[^)]*\)
to:
