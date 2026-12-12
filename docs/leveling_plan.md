# Leveling plan

The Leveling mode sims a character from one level to another, with the gear, talents and
rotation it has at each level, and scores the plan by the hours it takes. The plan is
`ui/core/leveling_plan.ts`, and the Leveling Plan tab edits it
(`ui/core/components/individual_sim_ui/leveling_plan_tab.tsx`).

The mode we had before, one grinding session at one level, is now called Grinding. It's the
same session (docs/leveling_sim.md). Its id is still `leveling` in the code, so the runs we
saved before stay in its history.

## The modes and the tabs

In the Leveling mode the Leveling Plan tab takes the place of the Gear, Talents, Rotation,
Batch, Results and Compare tabs, because those edit or show one character at one level. The
Settings tab stays, for the race, the professions and the world we grind in (the Encounter
part has the session's options). The mode comes from the encounter like the others:
`LevelingOptions.plan` is on in the Leveling mode, and the Go sim never reads it.

## The plan

- **Levels.** We sim each level from From level up to, but not including, To level (10 to 60
  by default). We grind up to 59, and 60 is where we stop. The gear plan, the XP table and the
  mob table go to 60. The stat weights are measured every 5 levels from 5 to 59
  (docs/leveling_gear.md).
- **Gear.** The leveling gear plan (docs/leveling_gear.md), as before. The Gear part shows the selected level's gear in the Gear tab's gear pane. A click
  on a slot opens the Gear tab's item list with the items that level can wear, sorted by the
  stat weights of that level, and the item we pick becomes one of ours from that level on.
- **Talents.** A build is the order we put its points in, and at each level we have as many of
  them as the level gives (one a level from 10, plus any extra points from 25, none by
  default). "First talent point at" moves the first point earlier for the Legacy perk Talented
  (`LevelingPlanSettings.first_talent_level`, 5 with all its 5 ranks). The cap stays 51 points,
  so a plan with a first point at 5 has them all at 55.
  The talent trees edit the order: a click puts the next point in a talent, and a right click
  takes its last point out. Each talent in the trees shows the level of its first point. The
  Order list has a row for each talent we put points in one after the other, with a pip for
  each rank, and the arrows move the row earlier or later. A point the tree doesn't allow yet
  (its row isn't open, or the talent it needs isn't full) shows red. Points after the plan's
  last level are dimmed, because we don't sim them.
  The sim itself takes each level's talents as they are, so a route with a red point would sim
  hours we can't play. Simulate doesn't run then, and the Overview names the first red point.
  `tools/levelingplan` refuses it for `-level-requests` and `-training` (a search still runs,
  since its routes keep the rules), and refuses a request whose talent trees aren't the repo's
  `ui/core/talents/trees` (one saved before a tree change). `TestShippedRoutesKeepTheRules`
  checks every shipped `ui/*/apls/leveling_plan*.json` route against today's trees.
- **Respecs.** A build after the first is a respec at its level. There we put all the points
  back by its own order. A run also sims the respec's levels with the build we had, on the
  same sessions, and says how many hours the respec saves. We weigh that against the price
  of the respec ourselves.
- **Rotations.** The plan has its own rotations (`LevelingPlanSettings.rotation_library`). They
  start as copies of the spec's presets, and we add more from the spec's presets or the
  Rotation tab, rename them and change them in the editor. A rotation with the name of a
  spec's preset that we changed is marked "edited", and "Spec's version" undoes our changes.
  The level ranges on top pick one of them for each range of levels, from the range's level
  until the next range's. A shaman's range also picks the weapon imbue, because Windfury
  Weapon only comes at 30. Plans saved before the library held each range's rotation in the
  range, and we move those into the library when we load them.
- **Ranks.** A rotation casts the highest rank we know of a spell when it names the spell's
  top rank, which is the "Highest rank" pick in the editor's rank menu. A rank picked by its
  number stays that rank, to downrank on purpose. So a range's rotation learns the new ranks
  as we level through the range: the Level 10 rotation casts Healing Wave rank 3 from 12 and
  Earth Shock rank 3 from 14. The spec's rotations name top ranks. Plans saved before
  2026-10-17 named the ranks of their level, and the tab moves them over once: each
  rotation's spells at the highest rank of its first range's level name the top rank.
- **The plan's character.** The rotation editor's spell lists come from the character's level
  and talents, and the gear pane's item list from its level and stat weights. So the Gear and
  Rotations parts each have a character of their own (`LevelingPlanCharacter`), made from the
  request of a level as the run sims it. The character of the settings never changes, so a
  reload or another mode always finds it as it was.
- **Solo.** We level without the Settings tab's buffs, debuffs and consumables, unless
  "Settings tab's buffs" is on. The Settings tab usually has a raid's, and Goblin Sapper
  Charges hurt a level 10 more than the mobs do.

## Talent search

The Talents part has a Talent search. It finds the order
of talent points that levels us the fastest over all the plan's levels, with the plan's gear
and rotations, and the best build to respec into at each respec level (20, 30, 40 and 50 by
default, the ones inside the plan count). Nothing in the plan changes until we click "Use this
route" or "Add this respec to the plan". We decide on a respec by the hours it saves against
its gold.

- **It runs in Go.** The search is `tools/levelingplan`, natively on all the cores, because the
  browser's wasm sims were too slow for a plan from 10 to 60. Search sends the plan to its local
  server, which we start with `go run --tags=with_db ./tools/levelingplan -serve localhost:3001`.
  It answers with progress lines and then the result, and Stop ends the search. The server makes
  each level's request the way the tab does, and the gear plan the way the Gear part does
  (`tools/levelingplan/gear.go`, a port of `ui/core/leveling_gear.ts`). The UI sends its own
  gear at each level too, and the search stops with an error when the two don't agree, so a
  change to one gear plan needs the same change in the other. The route search is a port of the
  browser's, and `route_test.go` checks it finds the same routes with the same sims on a made up
  problem. A 10 to 30 search takes 17s on 16 cores, where the browser took 3.5 minutes.
- **Whole routes, never one level at a time.** A route is the order of all our points, and its
  score is the hours of all the levels added up. Taking the best point at each level would be
  a greedy search, and it can be slower overall: the point that does the most at level 10 can
  keep us out of a row we want at 20. So a change to a route is kept only when the total goes
  down.
- **Starts.** A change at a time can't get from one kind of route to another, because the
  points in between are worse. So the search scores many starts: the plan's own build, one that
  fills each tree from the top, and one for each deeper talent that goes straight for it (like
  Stormstrike at 25). It searches from the best three.
- **Changes.** From a start we keep making the change that saves the most hours over all the
  levels, until none saves more than the noise of the levels it changes (or 0.05% of the hours
  when that's less, because two routes play the same sessions and most of the noise cancels).
  A change swaps two picks up to three points apart, moves a pick up to three places (the ones
  in between shift over), or takes the last point out of a talent and puts it in another one.
  There are too many of the last kind to sim each at every level, so we first guess each one
  from the build at the middle and the last level without the point and with the new one, and
  sim the best six at every level.
- **Bigger changes** (`tools/levelingplan/escape.go`). The small changes can't move several
  points far at once, like Tidal Focus 4 and 5 from 56 and 59 to 38 with Mindfulness after
  them, because each step on the way is worse. So once the best start stops improving, we sim a
  worth table: the hours at six levels with one point more in each talent we could take and one
  less in each we have, the tree rules ignored. By that table we price two kinds of change, all
  of a talent's points moved together to any place, and from any level going straight for a
  talent with the points its row needs. We sim only the best four at every level, take the one
  that saves the most, search on from it with the small changes, and do that up to three times.
  On 2026-10-19, a route search of the enhancement plan from the old searched route found the
  Restoration turn at 38 by itself: 104h 41m against 106h 20m without the bigger changes, in
  222s against 179s. With the audited rotations it found 102h 37m against 103h 4m, in 272s
  against 243s. The audited route is still 30 min faster than that.
- **The same sessions.** Each level is simmed on its own seed, so two routes with the same
  talents at a level get the same hours there, and we sim each level and talents once. A search
  of the 10 to 30 plan takes 600 to 1,800 sims of a level at 50 sessions each.
  Before 2026-10-30, two different builds with the same seed shared almost none of their rolls.
  Every roll came from one stream, so after the first roll that came out differently, every mob
  level, distance and crit after it differed too. Now each roll label has its own stream, and
  each search starts all of them again from the session's seed and its search count. So the k-th
  mob found is the same in both runs. Comparing two rotations over the same 400 sessions at 30
  now has half the spread it had (0.51 of unpaired, against 0.96 before), which is a quarter of
  the sessions for the same precision, for about 7% more time a session.
- **Respecs.** At a respec level all our points are free, and we search the levels from it on.
  A respec's build is also a route from the first level, and sometimes it's the better route
  (it only moves a point the route could have put there too). So we search the route again from
  the respec builds, and a respec then only shows what a respec saves.
- **The numbers we show** come from other sessions, at the run's iterations, so the search
  can't have picked a route by the luck of its own sessions. The search's own best is a few
  minutes lower than that.
- **Required talents.** Some talents we take whatever the sim says, like Improved Ghost Wolf
  for walking to quests and grind spots, which a grinding session doesn't sim. The plan's
  Required talents (`LevelingPlanSettings.required_talents`) say a talent, its points and the
  level we want them by, like `-require` in the DPS talent search (tools/rotopt). Every route the
  search looks at has them by then, and each respec has them from its level on. A new one
  starts at the earliest level its row allows. The enhancement shaman's plan requires Improved
  Ghost Wolf 2/2 by 27 and Spirit Weapons by 31.
- **Talents the sim gives nothing for** (`notSimulated`) get no points unless they're
  required. Threat isn't simmed either, and solo leveling doesn't need Spirit Weapons.
- **Rotations stay as they are.** A respec into another tree plays the plan's rotation for
  those levels, so it can look worse than it is.

The first search (2026-10-17, enhancement shaman, 10 to 30, the spec's plan) found a route
25 minutes faster than the plan's talents (19h 22m at 3000 sessions a level). It puts Improved
Lightning Shield and Elemental Weapons where the plan had Improved Ghost Wolf, and after
Stormstrike it takes Tidal Focus, Concussion and Elemental Weapons over Flurry. A respec at 20
saves nothing. With Improved Ghost Wolf 2/2 required by 20 (2026-10-18) the route takes
19h 30m, 8 minutes more, with Improved Ghost Wolf at 17 and 19. The spec's plan now requires it
by 16, as early as its row opens, and its own build takes it at 15 and 16. A search of that plan
finds 19h 11m, 13 minutes faster than its talents.

## Rotation search

With Rotations too (`rotation_search`), the search also tunes a rotation for each level range,
in turns with the route: the rotations with the plan's talents, then the route with them, then
the rotations of the ranges whose talents the route changed, until neither changes (at most 3
times). It's `tools/levelingplan/rotation.go`, on the leveling rotation template that the
leveling optimizer uses too. The templates are in `tools/rotopt/aplkit`, registered by name:
`shaman_enh_leveling` and `warrior_leveling`, which is only a start (rest, Charge, Battle Shout
and Heroic Strike). A request picks one with `rotation_template`, and without it gets the first
one that plays its spec. Only the shaman's has weapon imbues to tune (`ImbueTemplate`).

- **Ranges.** A range starts at each level that brings an ability the template can use (a
  spell like Chain Lightning at 32, a talent like Stormstrike, an imbue like Windfury Weapon)
  or a new rank of a spell it casts. For the shaman that's every even level and the talent
  levels. A range's rotation names the top ranks, so it casts each new rank as we learn it.
- **Knobs.** A range tunes only the knobs its levels can change. The first range, and a new
  ability 15 levels after we last did, tune every knob. A new ability tunes the rest and mana
  thresholds, the imbue and that ability's knobs (`Knob.Needs`). A new rank only tunes the thresholds,
  since the rank costs more mana. The other knobs carry over from the range before.
- **Elimination.** Each round tries every one-knob change of the range's knobs (a threshold
  only within 2 steps of where it is). All start at 50 sessions on up to 3 of the range's
  levels (only its first for a new rank), and the best quarter goes on to 200, then 800. A
  change wins when it saves more than its noise at 800. We take the best winner, or the best
  of each knob together when that saves more. A range makes up to 3 rounds (1 for a new rank).
  A knob whose worth depends on the imbue (`Knob.WithImbue`, the air totem) is also tried
  together with each other imbue. Windfury Totem does nothing next to Windfury Weapon, so
  from Windfury Weapon neither the totem alone nor Rockbiter alone wins, but the two together
  do.
- **Later passes** keep the knobs of a range whose levels and talents stayed the same, and
  start the others from the pass before.
- **The numbers we show** compare the route with its rotations against the plan's talents
  with the plan's rotations, and the plan's talents with the rotations found, on the confirm
  sessions. "Use this route and rotations" puts the rotations in the plan's library as
  "Searched 10" and so on, in place of an earlier search's, with the level ranges and imbues.

Template rules past 30 (2026-10-18), off by default so the Level 30 rotations stay as they
were: Lightning Bolt at a number of Maelstrom Weapon stacks, Chain Lightning with a number of
mobs on us, Grace of Air or Windfury Totem, Healing Stream Totem in place of Mana Spring Totem,
and Lava Burst for a route that takes the Elemental talent. Frost Shock has no rule, because
its slow does nothing in the sim: our mobs don't flee and we never kite.

The first run (2026-10-18, enhancement shaman, the spec's plan, 10 to 60, 3 passes, 20 min):
the plan's talents and rotations take 123h 42m. The rotations found take 112h 27m with the
same talents, and with the route 107h 48m, 15h 54m faster (±3m). Past 30 they take Windfury
Weapon at 32, then at 42 Flametongue Weapon with Windfury Totem in place of
Strength of Earth Totem, and Lightning Bolt at 5 Maelstrom Weapon stacks. The respecs save
nothing. A 10 to 30 run takes 6 min and saves 37 minutes, 31 of them the rotations'.

That run missed Rockbiter with Windfury Totem at 32, because it tried the imbue and the air
totem only one at a time, and it didn't tune the imbue at 32. With both fixed and the new rules
(2026-10-18, 28 min): the rotations found take 111h 2m with the plan's talents, and 105h 48m
with the route, 17h 55m faster than the plan (±3m). They take Healing Stream Totem from 20 to
24, Rockbiter with Windfury Totem from 32 (about 5% faster a level than Windfury Weapon there),
and Flametongue Weapon with Windfury Totem from 42, without Strength of Earth Totem. The
respecs still save nothing.

A third run (2026-10-19, 19 min) started from that plan, with the eat or heal knobs below.
The item data had changed since (the items seen in game), so the same plan took 107h 20m. The
search found 107h 5m (±2m), most of it from the route. It keeps Rockbiter Weapon past 42,
where Flametongue Weapon was less than 1% ahead before, and keeps Strength of Earth Totem.

Eat or heal (2026-10-19). Between pulls we heal below a threshold (now in 10% steps up to 80%),
only above a mana floor (`oocHealMana`), with Lesser Healing Wave or Healing Wave
(`oocHealSpell`, and `combatHealSpell` in combat). Healing Wave heals more for its mana, but
it loses everywhere: 1.5 min at 30 to 3.5 min at 58 between pulls, because a heal there stands
in for sitting down and its cast time is the whole cost. In combat it also dies more. The
search takes a mana floor of 20 to 60% from 32, which saves little.

Checks of the searched picks (2026-10-19). Chain Lightning stays off. Cast with one mob on us
it costs 20 to 25% a level, with two 4 to 6%, and with three it hardly ever casts. An instant
Chain Lightning at 5 Maelstrom Weapon stacks in place of Lightning Bolt loses 2 to 3% too,
because Forever's ranks do about as much over two mobs as a Lightning Bolt does to one, for
more mana. Fire Nova goes off 7 to 10 times a session (a pull is 1.5 to 1.8 mobs), so it hardly
matters. On it would save about a minute at 32 to 35, which the search misses because that
range doesn't tune Fire Nova.

## The audit

The searches only reach what the template's knobs and the route moves can reach. On
2026-10-19 we audited the searched enhancement plan (107h 5m) with agents instead: four read
sample sessions in a level band each (10 to 19, 20 to 31, 32 to 44, 45 to 59), wrote new
rules straight into the rotations and measured them, and one tried other talent routes. We
kept a change only when it held at 4000 sessions on two seeds far apart. Together they take
the plan to 102h 8m, 4h 57m less. The tools for it:

- `levelingplan -in <request> -level-requests <dir>` writes the plan's request at each level
  (its gear, talents, imbue and rotation), which `rotopt -settings <file> -apl <rotation>`
  reads for `-session` and `-eval -objective xp`.
- A script that runs that eval at every level and adds up the hours from the XP table. It
  reproduces the plan's own total.

What paid, by how much over its band:

- **Stoneskin Totem in place of Strength of Earth Totem** at every level. Strength of Earth
  does about nothing while leveling, and Stoneskin takes 4 to 7 points (more at higher ranks)
  off every mob swing. Deaths were most of the time lost at 13 to 24, mostly in pulls of two
  or three mobs. At 20 to 43 it pays from two mobs pulled, below and above that on every pull.
- **Restoration at 38** (the talent auditor): Tidal Focus 4 and 5 at 38 and 39 and Mindfulness
  at 40 to 42, before Maelstrom Weapon (43 to 47) and Rage of the Farseer (48). Mindfulness
  keeps half our Spirit regen going while we cast, so rests get shorter. 2h 38m over 38 to 59
  with the old rotations. The route search missed it for two reasons. Its moves reach only 3
  places, and Tidal Focus 4 and 5 sat at 56 and 59. And any route that took Maelstrom Weapon
  later broke the range rotations' Maelstrom line (Open).
- **Convection and Call of Flame after 48** (the 45 to 59 auditor) beat the route's
  Enhancement tail by 5 min, together with Flame Shock when its DoT is down from 55, which
  pays once Call of Flame has points.
- At 10 to 19: Earth Shock a rank under our highest at 14 to 19, and in combat we pull the
  mob we found only once our target is under 70%. With Stoneskin, 17.7 min.
- At 20 to 31: Flame Shock on a fresh target (above 70%), Searing Totem dropped again only
  past 20 yards (its reach) instead of 15, no Fire Nova once rank 2 is what we'd cast (22),
  Frost Shock rank 1 in place of Earth Shock at 22 to 24 (it hits harder than our Earth Shock
  rank, and Stormstrike's mark only helps Earth Shock from 25), and Stormstrike above the
  totems. With Stoneskin, 29 min. Frost Shock went back to Earth Shock on 2026-11-01, once
  Frost Shock was binary (below).
- At 32 to 44: Lightning Bolt at 5 Maelstrom Weapon stacks from the 4th point, not the 5th,
  and Searing Totem with one mob pulled only while our target has more than 40% of its health.
  With Stoneskin, 28 min.
- At 45 to 59: Searing Totem only while we stand, since one dropped as we walk to the next mob
  is left behind.

We checked the plan again on 2026-11-01, from level 1 (97.92h and 97.86h on the two seeds),
after the sim changes since the audit: casts reset the swing, Frost Shock is binary, the new
spell resists, Windfury Totem's cooldown and the training schedule. The talents came first,
with the gear kept. No search or check found more than half a mob a session, but a tidier
route we tried by hand is a little faster:

- The route search ends on the plan's own route, and no respec saves anything.
- A worth table at nine levels (one point more or less in each talent) has no point the tree
  allows that's worth more than the one it would replace.
- Maelstrom Weapon at 35 to 39, as early as its row opens, loses 16 to 19 minutes over 35 to 47
  even with Lightning Bolt 2 to 7 trained on time. Without them it loses about an hour, because
  the training schedule leaves the bolts at rank 1 until 44.
- Five other tails for 49 to 59 (Totemic Focus, Elemental Focus, Guardian Totems, more
  Anticipation) come out between 0.5 minutes faster and 21 minutes slower.
- A route that stays in one tree for longer (below) is 6 minutes faster than the searched
  one, so we took it: 97.80h and 97.75h from level 1, against 97.91h and 97.85h.
- Water Shield in place of Lightning Shield, even as a free talent point, is 6.1 hours slower
  over 30 to 59 (6 to 27 minutes a level). Mana stays high, but our rests start on health, and
  we lose Lightning Shield's damage on every mob hit.
- Each totem and Lightning Shield still pays, by 1 to 7.5 hours over 32 to 59. The rest
  thresholds are at their best within 2 minutes.
- Earth Shock in place of Frost Shock at 22 to 24 saves 0.7 minutes, now that Frost Shock is
  binary. That's small, but we took it: the plan no longer casts Frost Shock, so it's a utility
  spell only and the leveling rotation has one shock fewer to learn. The plan trains none of
  its ranks. BayovCore's route trains rank 1 for utility and skips the rest.

The route used to switch trees seven times, five of them at 49 to 59 (Convection 2,
Anticipation, Convection 3, Call of Flame 2, Improved Lightning Shield, Flurry, Call of Flame).
Now it switches four times: Enhancement to 34, Restoration at 35 to 42, Enhancement at 43 to 48,
Elemental at 49 to 56 (Convection 5, then Call of Flame 3) and Anticipation 1 to 3 at 57 to 59.
That tail is 0.7 minutes faster than the old one on both seeds. On the way we found that
Improved Lightning Shield 3/3 at 27, before Flurry 1 and 2, beats Flurry 3 there by 5 to 6
minutes over 27 to 59. Both talents add 5% a point, but the third shield point is worth more
at every level from 27. The search missed it, because it sims only the six moves of a last
point it guesses best. Other tidy tails cost a little: all Elemental from 49 (Elemental
Devastation 1 to 3 or Elemental Focus at the end) 1.3 to 3 minutes, and Enhancement before
Elemental 1.4 to 2.4. Elemental Devastation before Call of Flame costs 15 minutes, since Call of
Flame's 5% a point goes on Flame Shock's DoT, which runs all fight from 55. Ancestral Knowledge
loses to every point we swapped it for: 4 minutes for Anticipation at 57 to 59, 1 for Flurry 4
and 45 for Improved Lightning Shield. Its 2% Intellect a point is only 1 or 2 Intellect.

The numbers are in `orchestration/leveling_audit_log.md` (round 2).

Healing Stream Totem in place of Mana Spring Totem paid at 42 to 47 with Mindfulness and the
old totems, but not once Stoneskin was in. The template now has knobs for these rules
(`earthTotem`, `earthMinPulled`, `chainTargetBelow`, `searingStill`, `searingFreshAbove`,
`earthShockDownrank`), with defaults that keep the old rotation. The auditors' tried lists are
in `orchestration/leveling_audit_log.md`.

The audit also found two sim bugs, now fixed with tests. Dot Is Active and Dot Remaining Time
looked at the DoT on the target we had when the rotation was built, so in a session "Flame
Shock when its DoT is down" recast Flame Shock on every cooldown (the reason the search
turned the `flameShock` knob off). And Current Health and Current Health % of the Pull Target
gave up when the rotation was built, before any mob was found.

## Training

The plan says when we train each spell rank it casts (`LevelingTrainingSettings`). The sims of
a level leave out the ranks we train later (`Player.untrained_spells`), so the rotation casts
the rank below them, as it does with a rank named on purpose. A rank with no entry is trained
at its level. The Training part of the tab shows the schedule, with each rank's price and the
time it saves.

The training search makes the schedule:

    go run --tags=with_db ./tools/levelingplan -in request.json -training -out training.json

It takes the request the tab's talent search sends (the server's `-keep` file). It sims each
level with every rank, then again without our highest rank of each spell the level casts. The
gap is what that rank saves at that level. A rank's worth is the sum over the levels where it's
our highest. Both sims play the same sessions, and at 400 sessions a sim two seeds agree on
every rank within about half a minute. 1000 sessions take 5 min for 10 to 60 on 16 cores.

- **Ranks that save nothing.** For each spell we keep the ranks up to the last one that saves
  time on its own. The ranks after it are never trained.
  Most save nothing because the plan doesn't cast them there (Fire Nova after 22, Healing Wave
  next to Lesser Healing Wave). Windfury Totem 2 and 3 cost 7 and 11 min, because the
  rotation drops the totem every pull and the higher ranks' mana is worth more than their
  attack power.
- **Ranks bought later.** A rank the plan doesn't cast while it's our highest is bought with
  the next rank it does cast (Lightning Bolt 2 to 7 come with Lightning Bolt 8 at 44, for
  Maelstrom Weapon). A rank it casts waits until the level where the time it saved so far adds
  up to the least, but never past the next rank, because we measured each rank only against the
  one below it (Earth Shock 4 waited until 26 while Frost Shock had 22 to 24, its mana cost
  more than its damage at 24 and 25).
  It moves gold to later levels for the same hours.
- **The check.** Each rank's worth is against the rank below it with every other rank trained,
  so a change can cost more than it says: when it leaves us two ranks short (Earth Shock 4 in
  place of 6 at 48, or Flame Shock 1 in place of 3), or next to the other spells' changes, since
  they share our mana. So for each spell we sim the levels its changes touch with and without
  them, on the same sessions, and keep them only when they cost no more than the noise of those
  levels (one standard error, at least 15 s). When they cost more, we try keeping only its ranks
  the plan doesn't cast while they're our highest, before we buy them all at their levels. On
  2026-10-30 it bought Stoneskin Totem 5 at its level (its change cost 3.8 min) and kept Windfury
  Totem 2 and 3 out (21 min saved).
- **The gold budget.** The gold earned by a level is `gold_at_40` times (level / 40) to the
  power 3.5, net of food, water and repairs. 115g by 40 is what's left from "50 to 100g at 40
  to 45 before riding" (the user, 2026-10-30) plus about 50g of training. We keep Training's
  flight money, and riding takes `riding_gold` (90g: 100g less 10% at Honored) at
  `riding_level`. Prices are wowhead's trainer prices, also 10% off. Where we're short at a
  level, we train later the highest ranks bought by then that free the gold for the least time
  (a small knapsack over the spells), one level at a time. Then we measure the worth again
  under that schedule and schedule again, until it stays the same, because two missing ranks
  cost more than the two alone.

- **Spells the plan doesn't cast.** Some we train anyway (`always_spells`, ticked in the Other
  spells list): every rank at its level, and their gold counts in the budget. The enhancement
  shaman's are Ghost Wolf, Earthbind, Stoneclaw (to hold an add off while we kill a quest
  target), Tremor and Grounding Totem, Purge, the cures, Water Breathing and Walking, Astral
  Recall, Reincarnation, Ancestral Spirit and Totemic Recall (the user, 2026-10-30, not the Call
  spells). Ticking another one shows at once whether the gold still holds, and the search sees
  it the next time it runs (`-always` names them for a request without them).
- **Holds.** Ranks we choose not to train before a level, whatever the sim says (`holds`). The
  search keeps them and doesn't move them. They copy BayovCore Training's route profile by hand
  (`ROUTES` in Modules/Training.lua): our route reaches Sen'jin Village at 6 with just enough
  for the Walking Stick, so Healing Wave 2 and Earthbind wait for the trainer at 8. Change
  both together. A hold past 60 is a rank we never need, which BayovCore shows as Optional:
  Ancestral Spirit 2 to 5 (the user, 2026-10-31), since a higher rank only brings the player
  back with more health and mana.

The ranks the plan casts cost only about 21g by 40, so 115g never runs short, even with riding
at 40. The budget only matters with less gold. With 100g and riding at 40 it trains 8 ranks of
34 to 40 at 41, for 9 min. What the gold really buys is the spells the plan never casts (Ghost
Wolf, Water Breathing, the resistance totems), which are ours to choose.

The enhancement shaman's plan from level 1 (`ui/enhancement_shaman/leveling_training.json`,
2026-11-01, 1000 sessions, with the route's holds, the route of 2026-11-01 and Earth Shock at
22 to 24) never trains 16 of the 70 ranks it casts and buys 8 later than their level (Lightning
Bolt 2 to 7 with rank 8 at 44, and the two holds), which saves 22 min (98.23h to 97.86h). With
Healing Wave 2 held to 8, Healing Wave 3 and up save nothing, because Lesser Healing Wave takes
over from 20. The ranks worth the most are Rockbiter Weapon 5 and 6 (66 and 71 min), Windfury
Totem 1 (70 min), Lightning Shield 5 and 6 (30 and 27 min), Rockbiter Weapon 4 and 7 (27 min
each) and Earth Shock 1 (24 min at 4 to 7). The plan no longer casts Frost Shock, so the
schedule buys none of it. BayovCore's route trains rank 1 for utility (2026-11-01, the user).
Before the Earth Shock change, Frost Shock 1 was worth 24 min and Earth Shock 3 to 5 waited.
The schedule now comes from the 2026-11-04 plan (The enhancement shaman's plan), where every
rank at its level takes 80.32h and the schedule 79.94h (1000 sessions), so the worths above are
the old plan's.

Imbues and fire totems, 1000 paired sessions a level against the plan's Rockbiter Weapon
(2026-10-30, the plan's rotations, not tuned again): Flametongue Weapon is a little slower at
most levels, but faster just after each of its new ranks and before Rockbiter's next (2 min a
level at 39 to 41, about 17 min over 10 to 60). Windfury Weapon in place of Windfury Totem is 3
to 24 min a level slower from 32, and with Flametongue Totem in place of Searing it's slower
still (2 to 6 min a level more).

Still open: the search doesn't tune the rotation again for a rank we train later, so a missing
rank can look a bit worse than it is.

## A plan without the browser

The search, the training schedule and the two commands below take a request the UI sent, or a
short config file that stands for one. `tools/levelingplan/configs` has three undead warriors
(arms with a two-hander, fury with dual wield from 20, protection with a shield). Their talents
and rotations are only a place to start from. `undead_warrior_leveling_1_60.json` is our finished
warrior plan, and the other `undead_warrior_leveling_*.json` are the builds we compared it with
(docs/leveling_warrior.md, Leveling 1-60).
`undead_priest_leveling_holy.json` is the Holy priest's plan and `undead_priest_leveling_solo.json`
the solo build we compared it with (docs/leveling_priest.md).

    go run --tags=with_db ./tools/levelingplan -make tools/levelingplan/configs/undead_warrior_prot_shield.json -out request.json

A config has (`tools/levelingplan/config.go`, and a field it doesn't know is an error):

- `player`: the race, class and spec with its options, as a player's JSON. All warriors play
  `tankWarrior`. It's the same warrior as the DPS spec's, with Shield Block and Shield Wall on
  top, so one spec has every ability with a shield and with a two-hander.
- `leveling`: the session's options (mobs, searches, the death penalty), as `LevelingOptions`.
- `fromLevel`, `toLevel`, `firstTalentLevel` (5 with Talented) and `bonusTalentPoints`.
- `styles`: the weapon styles by level, `twoHand`, `dualWield`, `shield` or `free`
  (docs/leveling_gear.md).
- `talents`: builds with their points in order, like `"Cruelty:5"`. A later build is a respec at
  its level. `requiredTalents` are the ones the search must keep.
- `rotations`: from each level a template with the knobs that aren't at their default, or an APL
  `file`, with an `imbue` for a shaman. A template gets a new range at each level its rotation
  changes, like where we learn Charge.
- `planFile`: a saved plan, or a search's result, to start from. The fields above replace its own.
- `trainingFile`, `routeFile`, and `weights` by style (`free` is every style without its own).
  Paths go from the config's folder.
- `gearSeed`, `pins`, `seed`, and the search's `sessions`, `confirmSessions`, `respecLevels`,
  `rotationSearch` and `rotationTemplate`.

### Comparing plans

    go run --tags=with_db ./tools/levelingplan -hours -in arms.json,fury.json,prot.json -out hours.json

This plays each plan with 8 gear seeds (`-gear-seeds`) and 500 sessions a level and gear seed
(`-sessions`). One gear history isn't enough, because a lucky weapon moves a plan by more than
the sessions' noise. Every plan plays the same gear seeds and session seeds, so `againstFirst`
(the hours against the first plan) is paired by gear seed. The JSON has the hours with their
standard error, deaths, mobs a pull, XP an hour and the shares of the time, for the plan, for each
10 levels and for each level. `-levels 20-29` plays only those.

### Measuring stat weights

    go run --tags=with_db ./tools/levelingplan -weights -in prot.json -style shield -out weights_shield.json

This plays the plan at every 5th level (and the last) with a little more of each stat on the same
rolls, and writes what each is worth next to attack power. It's how we measured the shaman's
weights (docs/leveling_gear.md). `-style` levels with that one style from level 1. It takes 3
rounds (`-rounds`): the gear of the first by the config's weights, and of each later one by the
mean of the rounds before it. The result is the mean of them all. Strength is measured, and so are
Defense, Dodge and Parry, Block and Block Value with a shield, and off-hand DPS with two weapons.
Each weight comes with its standard error, the larger of the sessions' noise and how far the
rounds are apart. 8 gear seeds at 2000 sessions a probe are about 3 million sessions a round.

## The run

Simulate runs one grinding session request per level, each with the main iterations, then the
respec comparisons. A level's hours are the XP to the next level over the XP an hour of its
session, with Classic 1.12's XP table (notes.md, Need to Verify). Quests, dungeons and travel
are left out, so the total is the time of a plan that only grinds. It's a fair way to compare
plans, not a forecast of a real leveling time.

The Overview has the run's totals and a row per level, with the talents and the items we get
there, the rotation we play, and bars for the XP an hour and the hours. The grind button on a
row (and Grind in the Gear part) takes that level of the plan to the
Grinding mode, with its level, gear, talents, rotation and imbue, so we can look at its
session in the Results tab.

The last run stays in the browser's storage. The Leveling mode has no sim history yet.

## The enhancement shaman's plan

`DefaultLevelingPlan` in `ui/enhancement_shaman/presets.ts`, since 2026-10-19 the audited
plan (The audit): 102h 8m for 10 to 60 then. Since 2026-10-30 it starts at level 1 (the
"Leveling 1-60" preset), and with the route's gear and the training schedule it took 97.87h,
and 97.80h with the route and Earth Shock of 2026-11-01. The route and the ranges are in
`ui/enhancement_shaman/apls/leveling_plan_audited.json`, with a range only where the rotation
changes.

On 2026-11-04 we searched it again for client 70755's shaman changes (Stormstrike every 6s,
Maelstrom Weapon twice as often, stronger shocks, Lava Burst gone, Improved Ghost Wolf on row
4), on the item data with suffixes up to 60. All the numbers here are 2000 sessions a level, on
seeds 1 and 1000001:

- **The old plan breaks the new tree.** With Improved Ghost Wolf moved to 25 and 26, the old
  route put Shamanistic Focus at 18 and Stormstrike at 23, before their rows open. The sim
  doesn't check the tree, so that plan took 79.95h. Played in a legal order (Improved
  Lightning Shield 2 at 18 and 19, Stormstrike at 27) it takes 80.71h.
- **The route search** from the legal order, with Spirit Weapons required by 31, takes 80.50h.
  It moves Restoration earlier (Tidal Focus at 33 to 37, Mindfulness at 38 to 40, Mental
  Quickness after them at 41 and 42), and takes Anticipation at 48 to 50, Rage of the Farseer
  at 51, then Convection 3, Concussion 2 and Call of Flame 3 at 52 to 59.
- **The rotation search** loses overall. Its template rotations take 81.92h on that route, but
  they win at 1 to 4 (2 min), 20 to 26 (7 min) and 40 to 46 (22 min). At 47 and up they lose 7
  to 11 min a level, because the template doesn't use Maelstrom Weapon stacks (Open). So the
  plan plays "Searched 1", "Searched 4", "Searched 20" to "Searched 26" and "Searched 40" to
  "Searched 46" there, and the audited rotations everywhere else: 79.98h. The searched ones put
  Healing Stream Totem in the water slot from 20, and drop Fire Nova from 42. A route search
  with them found nothing more (one point moved, 0.01h).
- **Training** under that plan buys Searing Totem 3 and 4 at 38 and 41, Lesser Healing Wave 2
  to 4 at 35, 39 and 47, Healing Stream Totem 2 at 40, and never Healing Stream Totem 4 and 5.
  It keeps every Earth Shock rank at its level (14, 24 and 36), as we pinned them. The plan
  takes 79.93h with it (79.926h and 79.922h, ±0.007), 47 min faster than the legal old order
  and 1 min faster than the old plan's illegal one. The gear plan by the 2026-11-04 leveling
  weights lowers that to 79.55h (79.551h on both seeds, ±0.007).
- **Hotfix 113380** (stronger Lightning Bolt, Chain Lightning and shocks) came after that, and
  the same plan takes 79.00h (78.997h and 78.989h).
- **Improved Ghost Wolf may come after Stormstrike** (user, 2026-11-04), so the plan requires
  it by 27, not 26. The route search (518s) then takes Stormstrike at 25 and Improved Ghost
  Wolf at 26 and 27, which saves 17 min at 25 and 26. It also changes the end: Rage of the
  Farseer at 48, Anticipation at 49, 50 and 54, Flurry 3 to 5 at 51 to 53, Convection 3 at 55
  to 57 and Guardian Totems 2 at 58 and 59, in place of Concussion and Call of Flame. That
  saves 5 min more. The plan takes 78.63h (78.632h and 78.625h, ±0.007), 22 min faster.
- **Training** searched again on that route (414s) trains Searing Totem 3 and 4 and Lesser
  Healing Wave 2 to 4 at their levels, but that's 4 min slower at 2000 sessions (78.694h and
  78.688h, Searing Totem 3 at 30 costs time), so we keep the schedule above.
- **The end of the route by hand** (user, 2026-11-04). We tried other orders for 49 to 59 on
  that plan (2000 sessions, seeds 1 and 1000001). Anticipation 3/3 at 49 to 51 before Flurry 3
  to 5 at 52 to 54 ties the search's order (0.1 min faster). For the last 2 points, Guardian
  Totems 2 beats Convection 4 and 5 by 2 min and Concussion 2 by 1.7 min. Call of Flame 3 needs
  5 Elemental points first, so it costs Anticipation and Guardian Totems, and it's 6 to 8 min
  slower (with Convection 5 or Concussion 5 before it). The user picked Anticipation 3/3, then
  Flurry 3 to 5 and Convection 5, toward the level 60 build. That takes 78.66h (78.667h and
  78.659h, ±0.007), 2 min slower than Guardian Totems.

**The December 1, 2026 hotfix** (outdoor mobs deal 20% more, 15 health a point of Stamina, food
and drink 25% stronger). Numbers here are 4 gear seeds (21 to 24) at 500 sessions a level, seed 1,
unless they say otherwise, which is why they're higher than the ones above.

- The plan as it was takes 89.93h before the hotfix and 90.08h after (6.1 deaths), so the hotfix
  about cancels out for the shaman. The shield plan goes from 95.27h to 94.26h.
- A rotation search (2026-12-03, from the plan, 2 passes) wins at 27 to 35 and 42 to 46 and loses
  elsewhere, as before. The plan now plays its "Hotfix 26" to "Hotfix 34" at 27 to 35 (Windfury
  Weapon from 30) and "Hotfix 42" to "Hotfix 46" at 42 to 46 (Flametongue Weapon). Over 25 to 49
  on seed 1000001 and 1000 sessions that's 0.76h faster (±0.06h): 15 to 20 min at 27 to 35 and
  17 min at 42 to 46. The shield plan takes the 42 to 46 ones only (its own Flametongue Weapon
  rotations still win at 30 to 35): 0.17h faster (±0.03h) over 40 to 49 on seed 1.
- **Mobs a level below us** are now best: 0.49h (±0.07h) faster than mobs of our level over 10
  to 59, and 0.58h (±0.07h) on seed 1000001 and gear seeds 23 and 24, with 0.2 deaths in place of
  4.9. Two levels below is 0.98h slower than our level. The Leveling mode's preset plays
  `mobLevelOffset -1` now (it was our level), like the warrior's.
- A second rotation search with mobs a level below us (3 passes, 7361 s) again loses overall
  (87.84h against the plan's 87.07h), but its rotations win at 4 to 8, 32 to 35 and 44 to 46.
  The plan plays them there ("Hotfix2 4" and so on): 0.24h faster (±0.03h) over 4 to 46 on seed
  1000001 and 1000 sessions.
- The shield plan plays mobs a level below us too, since it shares the Leveling encounter: 0.88h
  faster than our level, with 0.4 deaths in place of 6.8. We didn't search its rotations at that
  level.
- Where that leaves them (the numbers of the first bullet): the plan 88.49h (0.7 deaths), 1.59h
  faster than it was after the hotfix, and the shield plan 93.21h (0.4 deaths), 1.05h faster.

The configs `tools/levelingplan/configs/orc_shaman_leveling_1_60.json` and
`orc_shaman_leveling_shield.json` make the same requests as the two presets.

The route: Thundering Strikes 5, Mental Dexterity 3, Improved Lightning Shield 2 at 18 and 19,
Shamanistic Focus, Elemental Weapons 3, Improved Lightning Shield 3/3 at 24, Stormstrike at 25,
Improved Ghost Wolf at 26 and 27 (required), Flurry 2, Improved Stormstrike, Spirit Weapons at
31 (required), Tidal Focus 5 and Mindfulness 3 at 33 to 40, Mental Quickness 2, Maelstrom
Weapon 5 at 43 to 47, Rage of the Farseer at 48, Anticipation 3 at 49 to 51, Flurry 5/5 at 52
to 54 and Convection 5 at 55 to 59. Rockbiter Weapon all the way, with Windfury Totem from 32 and Stoneskin
Totem for the earth totem. The respecs still save nothing.

The route before (2026-11-01, The audit) was Thundering Strikes, Improved Ghost Wolf at 15 and
16 (required), Mental Dexterity, Shamanistic Focus, Elemental Weapons, Improved Lightning
Shield, Stormstrike at 25, Improved Lightning Shield 3/3 at 27, Flurry 2, Improved Stormstrike,
Spirit Weapons and Mental Quickness, then Tidal Focus and Mindfulness at 35 to 42, Maelstrom
Weapon at 43 to 47, Rage of the Farseer at 48, Convection and Call of Flame at 49 to 56, and
Anticipation at 57 to 59.

Before the audit it was the route and rotations of the 10 to 60 rotation search (Rotation
search, the third run): 107h 5m, in `leveling_plan_searched.json` (removed, it's in the
history). Before that it was the Level 30 Leveling build into Elemental toward the Level 60 + Imp GW
build, and the "Level N Leveling Plan" rotations (the leveling optimizer's best at 10, 15, 20,
25 and 30, still in the rotation presets), with the Level 30 one up to 59. A run of 10 to 60
(2026-10-18, 200 sessions a level) took about 120 hours, 19.4 of them from 10 to 30.

## One-hand + shield

"Leveling 1-60 Shield" is the same plan in a one-hander and a shield from level 1, kept for future
reference. It takes 84.69h against 78.67h for the regular plan (seeds 1 and 1000001, 2000 sessions
a level, 2026-11-04). So the two-hander is 6h faster. The shield is only ahead at 4 and 7 to 11, by
under a minute a level.

| Levels | Two-hander | Shield | Difference |
|---|---|---|---|
| 1-9 | 1.95h | 1.93h | -1 min |
| 10-19 | 6.20h | 6.57h | +22 min |
| 20-29 | 9.62h | 10.50h | +53 min |
| 30-39 | 13.37h | 15.30h | +116 min |
| 40-49 | 20.29h | 21.55h | +76 min |
| 50-59 | 27.24h | 28.85h | +96 min |

The route (`apls/leveling_plan_shield.json`) comes from a route search with the shield and matches
the regular plan through 47. After that it takes Rage of the Farseer at 48, Flurry at 49 and 59,
Convection at 50 to 54, Call of Flame at 55 to 57 and Elemental Devastation at 58. It has no
Anticipation. The rotations are the regular plan's, except at 30 to 37 and 40 to 46, where the
rotation search's Flametongue Weapon ones were about 35 minutes faster in total. From 47 they were
slower, since that template never uses Maelstrom Weapon stacks. Training has its own schedule
(`leveling_training_shield.json`), and Earth Shock still comes at its own levels.

We didn't polish this one, because the gap is far bigger than what's left to gain. The stat weights
are the regular plan's, with block and block value added (`leveling_weights_shield.json`). We
measured real shield weights for one full round and most of a second, but the gear they picked took
85.62h against 84.69h. Block and block value changed no pick. So the usual three rounds never ran,
and a retest of Flametongue Weapon at 49 to 53 is still open. All of this is on one gear history,
so the exact levels can move with other finds. BayovCore doesn't show this plan, because it reads
only the regular plan and its weights.

## Open

- A sim history for the Leveling mode.
- Rotation templates for the other specs, and a real one for the warrior.
- Fleeing mobs in the leveling sim, which Frost Shock would be for.
- A rotation condition on an aura we don't have is dropped, so the line runs as if it had no
  condition. The Maelstrom line used to hard cast Lightning Bolt all fight without the talent
  for that reason. It now checks Talent Points (4 or more in Maelstrom Weapon) first, which
  any line can use, but other lines on missing auras still act this way.
- The rotation search should tune `maelstromStacks` again at the 4th Maelstrom Weapon point.
  Without it the searched rotations lose 7 to 11 min a level from 47 (2026-11-04).
- Ghost Wolf's run speed between pulls isn't simmed, so Improved Ghost Wolf is worth nothing
  in the sim.
- Forever's XP table.
