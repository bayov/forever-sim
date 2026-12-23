# Warrior

Source: wowforevertalents.com dataset (BlizzCon 2026 footage overlaid on Classic Era 1.15.9 client tables), data version 2026-09-13/14. See [../README.md](../README.md) for caveats. Numbers on new talents were read off level 38 demo characters, so absolute damage and mana values are not level 60 values.

Talents: 54 total, 11 new, 31 changed, 12 unchanged (verified).

Row N needs 5*(N-1) points spent in that tree. Row 1 is the top row. Rows 3, 4, 5 and 7 hold the 11, 16, 21 and 31 point talents.

Warning on multi-rank NEW and CHANGED talents: the footage showed rank 1 only. The dataset scaled the other ranks linearly from rank 1, which sometimes produces nonsense (for example Maelstrom Weapon rank 5 reading 'stacks up to 25 times'). Treat rank 1 as observed and the rest as a guess until the beta client is out. The [ranks 2+ unverified] tag marks every multi-rank new or changed talent. Read the Note line, it says when a higher rank was actually seen on a BlizzCon slide. Since 2026-10-12 every such tag is replaced: the client 70338 trait curves (listed in the next section) settle all ranks.

## November 2 development notes (2026-11-03, client 1.60.1.70753)

Blizzard's development notes post 9 (2026-11-02) rework the warrior for launch. Client 70753 and its hotfixes (none for
70753 on 2026-11-03) carry none of it: Slam is still 18 sec, the trees keep the old ranks, there is no Reckless Swings
spell. The sim takes the notes' values (standards 37), gated under Forever, and the tree comes from
`tools/forever_talents/notes/warrior.json`, laid over the client tree on every import. The sections below this one predate it.

- Slam: 15 sec cooldown (18). Improved Slam takes 2.5 / 5 sec off it (3 at either rank).
- Arms: Improved Tactical Mastery is 3 points, 5 / 10 / 15 Rage (5 points of 3). Two-Handed Weapon Specialization is
  2 / 4 / 6% (1 / 2 / 3%). Bloodthrill is 2 points, 10 / 20% (5 points of 4%).
- Fury: Flurry is 3 points, 10 / 20 / 30% for 3 swings (5 points of 5%), and no longer needs Death Wish; Bloodthirst
  needs Death Wish again. Enrage moves to row 3 (column 4 guessed), Gore Drinker to row 5 under Blood Craze (column 3
  guessed; Blood Craze and Gore Drinker no longer make threat), and Booming Voice also cuts Piercing Howl's cost 5-25%.
- New: Reckless Swings (Fury row 4, 1 point; hotfix push 113539 puts it in Raging Blows' old place, column 2): 15 sec
  cooldown, a 1 sec GCD, costs 25% of base health, the next 4 melee attacks within 8 sec generate 5 more Rage (spells
  1329555 and 1329554). The 4 attacks are the melee auto attack proc type (Heroic Strike and Cleave included), 5 flat
  Rage a crit doesn't double; the health cost isn't modelled (it doesn't matter to a DPS). Still an assumption: only
  landed swings use a charge.
- New: Improved Whirlwind (Fury row 6, 2 points, column 3 guessed): 1 / 2 sec off Whirlwind's cooldown and 15 / 30% more
  damage to the closest enemy (the sim's first target; both weapons' hits).
- Defensive Stance's threat 80% (30%) and Defiance 7 / 13 / 20% are the tank's.
- The Level 60 presets took Reckless Swings on every build (on cooldown; worth about 29 DPS to Fury), Improved Whirlwind
  2 on both Fury builds, and Enrage 5 everywhere. Numbers: `orchestration/round_70753/warrior.md`.
- 2026-11-04 follow-up: two-hand Fury and its duty presets move Furious Precision's 3 points (nothing with a
  two-hander) to Unbridled Wrath 5/5 and Blood Craze (`30313113032-250500150122100231`): 1214.5 / 1173.3 / 1135.3 at
  120 / 180 / 300 sec (Orc; +2.8 / +3.4 / +1.9). Dual wield Fury puts Bloodthirst ahead of Whirlwind, queues Heroic
  Strike from 60 Rage and Hamstrings from 20, both only when Bloodthirst and Whirlwind are 1 sec away or more, and
  Bloodrages under 50: 1196.2 / 1153.0 / 1128.7 (+2.0 / +0.4 / +3.9). Each won at 120, 160, 180, 200 and 300 sec on
  both seed sets at 20,000 iterations.
- Hotfix push 113539 (2026-11-04; `orchestration/round_70753/hotfix_113539_warrior.md`): Raging Blows is gone (Cleave 20,
  Whirlwind 25 Rage), Reckless Swings (spell 1329555) takes a 1 sec GCD, Spearing Strike is 75% weapon damage plus 75%
  on Giants and Dragonkin. Every preset now casts Reckless Swings below its main strikes, just ahead of Heroic Strike,
  so its GCD only goes when no strike is ready; two-hand Fury and Arms (and their duties but Arms' Sunder duty) only
  under 20 Rage. Dual wield Fury puts Raging Blows' point in Improved Bloodrage (`30313113002-050530055120100231-1`);
  two-hand Fury's remapped string left Bloodthirst a point short of its row, and no point in reach adds damage, so it
  goes to Booming Voice (`30313113032-350500150122100231`). Arms keeps its talents, Reckless Swings included. At 120 /
  180 / 300 sec (Orc, 20,000 iterations, seed 1): Fury 1179.5 / 1136.0 / 1111.6, two-hand Fury 1192.5 / 1151.0 /
  1117.1, Arms 1101.0 / 1088.0 / 1062.3, Arms vs Dragonkin 1160.8 / 1147.0 / 1120.6. Orc stays best on all three.
- Blizzard's November 16 hotfix: Heroic Strike and Cleave no longer spend a Flurry charge. Fury +0.2% at 180s,
  two-hand Fury +0.1%.
- 2026-11-15 (Windfury Totem rolls on every main-hand hit, Bloodthirst, Mortal Strike and Whirlwind's main-hand strike
  included): the rotation search moved nothing on Fury, two-hand Fury or Arms. Arms and its Sunder and Battle Shout duty
  presets now hold Mortal Strike, Overpower, Rend, Execute and Hamstring out of the 0.1 sec after a main-hand swing, so a
  Windfury proc from the swing (100 ms cooldown) doesn't take their roll: +0.2 to +2.0 DPS at 120 / 180 / 300 sec on
  both seed sets. It doesn't help Fury, two-hand Fury or Arms vs Dragonkin, and neither does waiting out the 0.1 sec
  before a swing. The Protection tank's Balanced and Max survival presets take Heroic Strike from 40 Rage, Revenge
  ahead of Shield Slam and Thunder Clap refreshed under 8 sec (`docs/tank_warrior.md`).

## Beta client 1.60.1.70338 (2026-10-12)

The beta client's warrior tree and spells, read from wago.tools (the Trait tables for the tree, SpellEffect, SpellMisc, SpellCooldowns, SpellPower and TraitDefinitionEffectPoints for the numbers), against the BlizzCon data below. `tools/forever_talents/client/warrior.json` and `data/warrior.json` in the sim repo are regenerated from it, so the per-talent text below is superseded where it differs. Blizzard's 1 October development notes ("Warrior Updates in Today's Beta Build") and ForeverChanges' patch notes explain most of the changes. The sim follows the client.

Tree:

- Arms is as at BlizzCon: 17 talents, Mortal Strike needs Sweeping Strikes, Impale needs Deep Wounds.
- Fury (1 October): Lingering Rage (row 2, 2 to 10 sec before Rage decays after a fight) takes Iron Will's place, Furious Precision (row 3, 4 / 7 / 10% off hand hit) takes Boundless Rage's, Gore Drinker (row 6, under Enrage, which it needs: the next 3 melee attacks heal 0.5 / 1% of max health after Enrage, Berserker Rage, Bloodrage, Death Wish or Bloodthirst) is new. Improved Cleave, Boundless Rage and Precision are gone. Improved Berserker Rage moves to row 5, Flurry needs Death Wish and sits under it, Bloodthirst needs nothing.
- Protection: Iron Will moves to row 1, Improved Bloodrage to row 1, Anticipation, Improved Revenge and Improved Thunder Clap to row 2, Improved Disarm to row 3, Improved Shield Bash to row 4, Focused Rage to row 5 and Bastion to row 6. Toughness and Vitality are gone, Last Stand needs nothing.

Ranks the BlizzCon data guessed wrong:

- Enrage is a flat 30% chance for 2 / 4 / 6 / 8 / 10% Physical damage (the guess was 30% a point for a flat 2%).
- Unbridled Wrath is 12% a point, 1 Rage whatever the weapon (two-handers no longer get 2). In play it procs only on landed white swings, Windfury Totem swings, Heroic Strike and each target a Cleave lands on, about 0.6 a roll, and not on Bloodthirst, Execute, Hamstring, Overpower, Mortal Strike or Slam (the user's logs, 2026-12-09).
- Dual Wield Specialization is 5% off hand damage a point, no hit. Its tooltip's 10% off hand Rage a point isn't given in the logs through Dec 22 (0/5 and 5/5 off hands read the same; forever-sim notes.md NtV-1, 2026-12-23). The off hand's own white-hit Rage is half the main hand's for the same speed (a beta combat log with advanced logging (Arlewow's gist https://gist.github.com/Arlewow/a622100ad149f4fc31ddf95f9b3aab2c, linked from magey/forever-warrior issue 3, 20 September, level 13 warrior with a 1.8 sec main hand and 1.6 sec off hand dagger) shows 6.2 to 6.3 Rage a main hand swing (3.46 × 1.8) and 2.7 to 2.8 an off hand swing (3.46 × 1.6 × 0.5), glancing blows included, on about 50 and 60 clean swings (assumptions audit, 2026-10-16)).
- Bloodthrill is 4% a point (2% before 24 September), from main hand white swings (extra attacks included), Heroic Strike and Cleave only: wowsims/forever's logs show no proc from the off hand (0/200), Hamstring (0/99), Overpower, Execute or Thunder Clap, though the row's proc types also name melee abilities (788f62ce0f; the sim since 2026-10-23). The Overpower window it opens is spell 1282733, 5 sec (since client 70009; it was 1289681, 6 sec).
- Slam is no longer pushed back by damage (development notes, 15 October, build 70425), and Weaponmaster's sword extra attack can't come from Shield Bash or Shield Slam (same notes).
- Improved Rend is 12 / 23 / 35%, Improved Execute 3 / 5 Rage.
- Booming Voice widens every shout by 10% a point and takes 5% a point off their Rage cost.
- Raging Blows takes 3 Rage off Cleave and Whirlwind, and Whirlwind strikes with both weapons without it.
- Improved Slam takes 0.25 / 0.5 sec off Slam's cast and GCD, stops it delaying the swing, and takes 3 sec off its cooldown (no rank curve on that effect, so 3 sec at either rank; ForeverChanges reads 3 a rank).
- Master of Defense is 50 / 100% for 5 Rage. Improved Bloodrage is 25 / 50% of all of Bloodrage's Rage. Weaponmaster, Bastion and Focused Rage scale linearly as guessed (1% crit, 3% armor, 1% extra attack; 2%; 1 Rage). Bastion's and Two-Handed Weapon Specialization's damage effects (16538, 12163) name the Physical school only, so neither raises Fire or other magic damage, and Two-Handed Weapon Specialization raises every Physical attack with a two-hander, Rend and Thunder Clap included (the sim since 2026-10-23).

Every talent's per-rank values, from TraitDefinitionEffectPoints (these override the rank 1 spell's base points, which are sometimes Classic leftovers). The sim was checked against each modeled one on 2026-10-12 and matches:

- Arms: Improved Heroic Strike 1 / 2 / 3 Rage, Deflection 1-5% parry, Improved Rend 12 / 23 / 35%, Improved Charge 3 / 6 Rage, Improved Tactical Mastery 3-15 Rage, Improved Overpower 25 / 50% crit, Deep Wounds 20 / 40 / 60%, Two-Handed Weapon Specialization 1 / 2 / 3%, Impale 10 / 20%, Bloodthrill 4-20%, Weaponmaster 1-5% crit, 3-15% armor and 1-5% extra attack, Improved Slam 0.25 / 0.5 sec cast and GCD, Improved Hamstring 5 / 10 / 15%.
- Fury: Booming Voice 10-50% area and 5-25% Rage cost, Lingering Rage 2-10 sec, Furious Precision 4 / 7 / 10%, Dual Wield Specialization 5-25% damage and 10-50% Rage, Improved Berserker Rage 5 / 10 Rage and 50 / 100%, Flurry 5-25%, Cruelty 1-5%, Unbridled Wrath 12-60%, Blood Craze 1 / 2 / 3%, Enrage 2-10%, Improved Execute 3 / 5 Rage, Improved Intercept 5 / 10 sec, Gore Drinker 0.5 / 1%.
- Protection: Improved Bloodrage 25 / 50%, Shield Specialization 1-5% block and 20-100% for Rage, Iron Will 3-15%, Anticipation 4-20 defense, Improved Revenge 20 / 40 / 60% damage, Improved Thunder Clap 2 / 4 / 6 Rage, Master of Defense 50 / 100%, Improved Disarm 7 / 13 / 20 sec, Defiance 5 / 10 / 15%, Improved Sunder Armor 1 / 2 / 3 Rage, Improved Shield Bash 50 / 100%, Improved Shield Wall 5.5 / 11 min, Focused Rage 1 / 2 / 3 Rage, Bastion 2-10%.
- Improved Slam's 3 sec off the cooldown has no curve, so it is 3 sec at either rank.

Spells at level 60:

- Slam: 18 sec cooldown on every rank (15 before 24 September), weapon damage plus 87, 1.5 sec cast.
- Mortal Strike rank 4: weapon damage plus 160 (ranks at 40, 48, 54, 60: 85, 110, 135, 160).
- Bloodthirst rank 4: 45% of attack power plus 48 (ranks: plus 30, 37, 43, 48), 6 sec, 30 Rage.
- Battle Shout rank 7: 139 attack power for 3 min. Demoralizing Shout rank 5: 204 for 45 sec.
  - Raid duties in the sim (standards 23): every warrior preset spends its first GCD after the pull on one Sunder Armor. The Battle Shout duty presets shout 3 sec before the pull, with a Bloodrage for the Rage, and again when 35 sec of it are left, unless it lasts the fight. Booming Voice no longer lengthens it, so a fight over about 177 sec refreshes it once, at about 142 sec, before the execute phase. The base presets leave Battle Shout to the raid.
- Recklessness: 100% crit for 15 sec, 30 min. Death Wish: 20% Physical damage, 5% more damage taken, 3 min, 10 Rage.
- Charge rank 3 (11578): 15 Rage (Improved Charge 3 / 6 more), Battle Stance (and Defensive with Vanguard), not in combat. The sim casts it before the pull (standards 13); every Level 60 warrior APL opens with it since 2026-10-23, Fury from Battle Stance and back to Berserker Stance before 0, as wowsims/forever's APLs do.
- Tactical Mastery is a trainer spell at 14 that keeps 10 Rage, and Improved Tactical Mastery adds 3 a point. Berserker Rage is trained at 30 and makes no Rage of its own without the talent.
- Thunder Clap rank 6: 103 damage plus 7% of attack power, 20% slow, 6 sec cooldown, Battle or Defensive Stance. The row states no attack power; wowsims/forever measured floor(10 + 0.07 × attack power) on rank 1 in a log (1172f1c745), and the sim gives every rank that share since 2026-10-23. Last Stand: 3 min.
- Protection at 60 (client 70425/70450 rows, in the sim since 2026-10-23): Shield Wall (871) 60% less damage taken for 12 sec, 15 min cooldown, on the GCD, Defensive Stance and a shield; Improved Shield Wall takes 5.5 / 11 min off it. Shield Block (2565) 75% block for 2 blocks over 7 sec, 10 Rage, 5 sec cooldown. Shield Slam rank 4 (23925) 625 to 685 (655 ± 4.57%) plus the block value once, no attack power, 20 Rage, 6 sec. Revenge rank 5 (11601) 97 to 145 (121 ± 19.7%) plus 28% of attack power, 5 Rage, 5 sec; the share is wowsims/forever's log fit (3a6c7df46e: 0.277 ± 0.009 over 254 rank 1 hits), and its threat is 2.25 times its damage with nothing on top (913a5bcf69, measured in game). Rank 6 (25288) comes from an Ahn'Qiraj book, so the sim uses rank 5.
- The tank preset (`ui/tank_warrior`) holds a sword and a shield since 2026-10-23 (Mirah's Song and Draconian Deflector on the Pre-BiS Valor armor) with a Protection rotation (Shield Block, Shield Slam, Revenge, Sunder Armor, Heroic Strike), and its Elemental Sharpening Stone is on the main hand: a shield can't hold a stone, and under Forever the stone crits only its own hand. The DPS Level 60 sets carry 8% hit, the yellow cap with no hit suppression, except dual wield Fury's, which carry 10% since 2026-10-24: the extra hit for the white swings sims a little ahead of the Strength it replaces (sim-status.md, Level 60 presets).
- The Level 60 DPS presets were re-searched at flat Rage on 2026-10-25 (sim-status.md, Warrior), since a white hit now gives the level 30 Rage at 60 and the builds are short of it: dual wield Fury queues Heroic Strike from 80 Rage (55) and holds Death Wish and the trinket for the end of the fight, two-hand Fury uses Berserker Rage for its Rage with Improved Berserker Rage 2/2, and Arms Bloodrages and Hamstrings later. At 180 sec (Orc): Fury 972.5 → 986.6, two-hand Fury 958.4 → 965.6, Arms 903.3 → 906.6, Arms (vs Dragonkin) 946.1 → 948.4 (1068.7, 1033.7, 957.4 and 1000.1 at the old ×1.5 Rage). Crit rating now sims a little ahead of Strength on every build (Rage from crits), but not by enough to regear.
- Knob re-search after the two-hand Rage crit fix (2026-11-02; 120, 180 and 300 sec searched together, each change kept only at 2 standard errors at 20,000 iterations on two seed sets): two-hand Fury takes Berserker Rage only under 10 Rage (30) and Slams from 60 (45), since Berserker Rage takes a GCD a Hamstring would use and the crits' Rage leaves both needed less often: 1083.9 / 1044.4 / 1009.0 at 120 / 180 / 300 sec (Orc; +5.6 / +5.5 / +3.8), and its duty presets follow. Dual wield Fury no longer drinks its Mighty Rage Potion at the pull in fights too short for a second one: the pull potion's 2 min cooldown outlasted the fight and cost the one with Death Wish and Recklessness (+2.4 / +1.3 at 120 sec on the two seed sets, the same at 180 and 300 sec, 1078.4 / 1041.5 / 1017.7). Arms keeps every knob (1022.5 / 1008.7 / 986.4); its Sunder duty preset puts Slam ahead of Mortal Strike, since the duty's Sunders cost Slam's 15 sec cooldown more than Mortal Strike's 6 sec (968.0 → 970.4 at 180 sec). Orc stays the best race for both Fury builds (two-hand: Undead 3.6 behind, High Order Skyborne the best Alliance race, 5.2 behind, at 180 sec).
- Race re-pick (2026-10-27, orchestration/standards.md items 29 and 16): Arms, its Battle Shout duty and Arms (vs Dragonkin) are Undead (Arms 900.9 at 180 sec, 2.2 ahead of the Orc); the Fury builds stay Orc.
- Shield Slam (and Shield Bash) is struck with the shield, so it is an off-hand special: no Windfury Totem or main hand weapon procs, and none of the off-hand weapon modifiers (wowsims/forever b6ce30c972; the sim since 2026-10-23). Shield Block recast while up refreshes both charges.
- Threat (wowsims/forever 913a5bcf69, the owner's in-game measurements; the sim since 2026-10-23): Rage gained makes 5 threat a Rage times the stance's (and Defiance's) threat multiplier, split between the targets in combat; Charge's Rage makes none (6067c8469d, ATTR_EX_1_NO_THREAT), nor does Rage from hits or refunds. Cleave's flat threat is split between the targets it lands on. Revenge makes 2.25 times its damage.
- Sweeping Strikes copies the first hit's final damage (the first target's armor taken out, the second's applied), so the damage multipliers count once (wowsims/forever talents_arms.go; the sim since 2026-10-23).
- A critical white hit gives 100% more Rage. Blizzard's 1 October beta development notes (https://us.forums.blizzard.com/en/wow/t/2360696 post 4) say "Additional Rage generated from landing Critical Strikes increased to 100% increased Rage (was 75%)", as does Kaivax's 2 October post (t/2369360); Bear Form got the same 100% on 8 October. Settled from the notes (assumptions audit, 2026-10-16), no longer a report assumption. The bonus doubles the swing's whole Rage, two-handers too: Forever combat logs show a two-hand white crit at exactly twice the swing's Rage (wowsims/forever 7c28cfa731; sim since 2026-11-01, it added only the one-hand share, (4.5 + 3.46) × speed, from 2026-10-23). Rage from white hits is normalized to weapon speed (standards 21), the same k at every level (3.46 a second of weapon speed for a one-hander, 4.5 for a two-hander: a level 13 log gives the k testers measured at level 30, and wowsims/forever has no level scaling either; user ruling 2026-10-25, the sim used ×1.5 at 60 before), and misses, dodges and parries give none (wowsims/forever f9f9f21883, level 8 and 9 logs). A hit or periodic tick taken gives 2.5 × (1 − A) × damage / the Rage conversion at the attacker's level, with A the armor assumed by the attacker's level (20% to 42, 40% at 63), doubled under Berserker Rage (wowsims/forever ee2d69b16a, 73b317c7cf, de550b7df9; sim rules since 2026-10-23); the other Rage rules are assumptions until the beta test in orchestration/followups.md ("Rage needs a beta test"). A queued Heroic Strike no longer raises the off hand's hit chance.
- Battlegear of Glory (set 2102, Helm, Shoulders, Breastplate, Gauntlets, Legplates and Greaves of Glory, item level 65) is the Arms and Fury tier set (its icon is a Hyjal helm, and which raid drops it in Forever is not confirmed): 2 pieces 1% attack and cast speed, 3 Intimidating Shout 30 sec sooner, 4 +36 attack power against Humanoids, 5 Recklessness 30 sec sooner. Battleplate of Glory (set 2103) is the Protection one.

Checked against client 70338, wowhead's Forever tooltips (dataEnv 17) and Blizzard's posts on 13 October:

- Deep Wounds doesn't scale with attack power on either hand and is a rolling DoT: a crit while it is up adds the damage not yet ticked to the new one. The 8 October notes fixed it "scaling with attack power for your Offhand weapon" and add "Deep Wounds does not scale with Attack Power but is a rolling DoT compared to Classic/Vanilla" (https://us.forums.blizzard.com/en/wow/t/2360696, post 5). The sim follows this since 13 October. Since 2026-10-23, from wowsims/forever's logs: either hand's crit takes the main hand's average weapon damage (3281b13bbe, a 1.60.1 dual-wield log), the damage modifiers count once, at the tick (36cfc58328; Classic counted them twice), and a crit while the bleed is up keeps its 3 sec tick timer, with 4 ticks from the next one (c4a5402aa9).
- Windfury Totem is a party buff, not a weapon enchant (Mage & Shaman deep dive, https://news.blizzard.com/en-us/article/24302097), so a warrior keeps a sharpening stone on the main hand with it. It doesn't stack with Grace of Air.
- Rend "now gains significant damage scaling from Attack Power" (Priest & Warrior deep dive, https://news.blizzard.com/en-us/article/24301514), but neither the client nor the tooltip (147 over 21 sec) gives a coefficient. The sim gives each tick 2% of attack power under Forever, about 14% over a full Rend (report assumption warr_rend_ap, user ruling 2026-10-15); wowsims/forever measured 2% on rank 2 from logs (1172f1c745), and on ranks 1, 3 and 6 later (EV-0019, EV-0203), which settled it on 2026-12-09. Since 2026-10-23 each tick reads attack power and the damage modifiers when it lands (cancelling Battle Shout mid-Rend lowers the next ticks, 1172f1c745), its ticks crit (Periodic Can Crit on the rows, 872e6def91) and Impale raises those crits.
- Spearing Strike: the client tooltip reads 40% weapon damage plus 80% more against Giants, Dragonkin and mounted targets. The deep dive's "damage is doubled" is older.
- Intercept is still in the game (spell 20617, Berserker Stance), so it is not removed. Whirlwind (both weapons), Berserker Rage (level 30) and Bloodrage (no longer keeps you in combat) did change. Recklessness is 100% crit and 20% more damage taken for 15 sec on a 30 min cooldown that no longer shares with Shield Wall and Retaliation.
- The sections below are the BlizzCon transcription. Where they disagree with the top of this page (Thunder Clap's 6 sec cooldown, Slam's 18 sec cooldown and +87, Victory Rush's 1 + 15% of attack power, and the talents), the top is right.

## Spellbook changes (trainer abilities)

32 of 36 trainer abilities confirmed from footage. Abilities not listed below are either verified unchanged or still Classic placeholders (unverified).

### New abilities

- **Tactical Mastery** (arms, Passive)
  - You retain up to 10 Rage when you change Stances.
  - Note: Baseline Arms passive, the Improved Tactical Mastery talent adds 3 Rage per rank on top. In Classic this was a five-rank talent keeping 5 Rage per rank.
- **Victory Rush** (arms, Melee Range, Instant, 30 sec cooldown)
  - Instantly attack the target causing 133 damage and healing you for 10% of your maximum health. Only useable within 20 sec after you kill a non-trivial enemy.
  - Note: Baseline Arms ability without ranks. The level 38 tauren's tooltip read 133 damage, the damage presumably scales with the character.

### Changed abilities

- **Thunder Clap** (arms, Level 38, 20 Rage, Instant, 4 sec cooldown)
  - Blasts nearby enemies with thunder, increasing the time between their attacks by 20% for 22 sec and doing 55 damage to them. Will affect up to 4 targets.
  - Classic: Blasts nearby enemies with thunder increasing the time between their attacks by 10% for 30 sec and doing 103 damage to them. Will affect up to 4 targets.
  - Note: The attack-speed slow doubled to 20% and the ability is now usable in Defensive Stance as well as Battle Stance. Rank 4 tooltip on a level 38 warrior, damage matches Classic.
- **Retaliation** (arms, Level 20, Instant, 15 min cooldown)
  - Instantly counterattack any enemy that strikes you in melee for 15 sec. Melee attacks made from behind cannot be counterattacked. A maximum of 30 attacks will cause retaliation.
  - Note: Cooldown halved to 15 minutes, the effect text is unchanged.
- **Battle Shout** (fury, Level 32, 10 Rage, Instant)
  - The warrior shouts, increasing the melee attack power of all party members within 20 yards by 54. Lasts 3 min.
  - Classic: The warrior shouts, increasing the melee attack power of all party members within 20 yards by 232. Lasts 2 min.
  - Note: Rank 4 read 54 attack power for 3 min on the level 38 tauren, the Classic client gives 91 attack power for 2 min at that level. Other ranks not seen.
- **Demoralizing Shout** (fury, Level 34, 10 Rage, Instant)
  - Reduces the melee attack power of all enemies within 10 yards by 103 for 45 sec.
  - Classic: Reduces the melee attack power of all enemies within 10 yards by 146 for 30 sec.
  - Note: Rank 3 read 103 attack power for 45 sec on the level 38 tauren, the Classic client gives 74 for 30 sec at that level. Other ranks not seen.
- **Slam** (fury, Level 30, 15 Rage, Melee Range, 1.5 sec cast, 15 sec cooldown)
  - Slams the opponent, causing weapon damage plus 43.
  - Classic: Slams the opponent, causing weapon damage plus 87.
  - Note: Rank 3 is already known at level 38 (Classic teaches it at 46) and Slam now has a 15 sec cooldown. The rank 3 tooltip read weapon damage plus 43 with a 1.5 sec cast.
- **Defensive Stance** (protection, Level 10, Instant, 1 sec cooldown)
  - A defensive combat stance. Decreases damage taken by 10% and damage caused by 10%. Increases all threat generated by 30%.
  - Classic: A defensive combat stance. Decreases damage taken by 10% and damage caused by 10%. Increases threat generated.
  - Note: The tooltip now states the 30% threat bonus, damage taken and dealt are still 10% each way.
- **Taunt** (protection, Level 10, Melee Range, Instant, 8 sec cooldown)
  - Taunts the target to attack you, but has no effect if the target is already attacking you.
  - Note: Cooldown is 8 sec instead of 10, the effect text is unchanged.
- **Revenge** (protection, Level 34, 5 Rage, Melee Range, Instant, 5 sec cooldown)
  - Instantly counterattack an enemy for 43 to 53 damage and a high amount of threat. Revenge must follow a block, dodge or parry.
  - Classic: Instantly counterattack an enemy for 81 to 99 damage and a high amount of threat. Revenge must follow a block, dodge or parry.
  - Note: Rank 3 read 43 to 53 damage on the level 38 tauren, the Classic client gives 25 to 31. Other ranks not seen.
- **Shield Block** (protection, Level 16, 10 Rage, Instant, 5 sec cooldown)
  - Increases chance to block by 75% for 7 sec, but will only block 2 attacks.
  - Classic: Increases chance to block by 75% for 5 sec, but will only block 1 attack.
  - Note: Now blocks 2 attacks over 7 sec (Classic: 1 attack over 5 sec), which is what the old Improved Shield Block talent used to add.
- **Shield Wall** (protection, Level 28, Instant, 15 min cooldown)
  - Reduces the damage taken from all attacks by 60% for 12 sec.
  - Classic: Reduces the damage taken from melee attacks, ranged attacks and spells by 75% for 10 sec.
  - Note: Now 60% damage reduction for 12 sec on a 15 minute cooldown (Classic: 75% for 10 sec every 30 minutes). Requires Defensive Stance and a shield.

### Removed abilities

None. Intercept was missing from the level 38 demo, but the client and ForeverChanges still have it.

- **Intercept** (fury, Level 30, 10 Rage, 25 yd range, Instant, 30 sec cooldown)
  - Charge an enemy, causing 65 damage and stunning it for 3 sec.
  - Note: Not in the level 38 demo warrior's Fury tab, which lists every other Classic Fury spell of that level. Charge gained stance flexibility through the Vanguard talent.

### Verified unchanged

Battle Stance, Heroic Strike, Charge, Rend, Hamstring, Overpower, Mocking Blow, Cleave, Intimidating Shout, Execute, Challenging Shout, Berserker Stance, Berserker Rage, Whirlwind, Pummel, Bloodrage, Sunder Armor, Shield Bash, Disarm

### Not yet verified (Classic text assumed)

Mortal Strike, Bloodthirst, Recklessness, Shield Slam

## Talents

### Arms

17 talents, 3 new. 31-point talent: Mortal Strike.

#### Row 1 (0 points)

- **Improved Heroic Strike** (3 ranks, column 1) [unchanged]
  - Rank 1: Reduces the cost of your Heroic Strike ability by 1 Rage.
  - Rank 2: Reduces the cost of your Heroic Strike ability by 2 rage points.
  - Rank 3: Reduces the cost of your Heroic Strike ability by 3 rage points.
- **Deflection** (5 ranks, column 2) [unchanged]
  - Rank 1: Increases your Parry chance by 1%.
  - Rank 2: Increases your Parry chance by 2%.
  - Rank 3: Increases your Parry chance by 3%.
  - Rank 4: Increases your Parry chance by 4%.
  - Rank 5: Increases your Parry chance by 5%.
- **Improved Rend** (3 ranks, column 3) [CHANGED] [ranks set by the client 70338 trait curves, see above]
  - Rank 1: Increases the Bleed damage done by your Rend ability by 12%.
  - Rank 2: Increases the bleed damage done by your Rend ability by 25%.
  - Rank 3: Increases the bleed damage done by your Rend ability by 35%.
  - Classic (3 ranks):
    - Rank 1: Increases the bleed damage done by your Rend ability by 15%.
    - Rank 2: Increases the bleed damage done by your Rend ability by 25%.
    - Rank 3: Increases the bleed damage done by your Rend ability by 35%.

#### Row 2 (5 points)

- **Improved Charge** (2 ranks, column 1) [CHANGED] [ranks set by the client 70338 trait curves, see above]
  - Rank 1: Increases the Rage generated by your Charge ability by 3.
  - Rank 2: Increases the amount of rage generated by your Charge ability by 6.
  - Classic (2 ranks):
    - Rank 1: Increases the amount of rage generated by your Charge ability by 3.
    - Rank 2: Increases the amount of rage generated by your Charge ability by 6.
- **Improved Tactical Mastery** (5 ranks, column 2) [CHANGED] [ranks set by the client 70338 trait curves, see above]
  - Rank 1: Tactical Mastery lets you retain up to an additional 3 Rage when you change stances.
  - Rank 2: Rank 2 values not yet captured from footage.
  - Rank 3: Rank 3 values not yet captured from footage.
  - Rank 4: Rank 4 values not yet captured from footage.
  - Rank 5: Rank 5 values not yet captured from footage.
  - Classic (5 ranks):
    - Rank 1: You retain up to 5 of your rage points when you change stances.
    - Rank 2: You retain up to 10 of your rage points when you change stances.
    - Rank 3: You retain up to 15 of your rage points when you change stances.
    - Rank 4: You retain up to 20 of your rage points when you change stances.
    - Rank 5: You retain up to 25 of your rage points when you change stances.
  - Note: Only rank 1 has been read from footage, ranks 2-5 previously showed the Classic Tactical Mastery talent text.
- **Improved Overpower** (2 ranks, column 4) [CHANGED] [ranks set by the client 70338 trait curves, see above]
  - Rank 1: Increases the critical strike chance of your Overpower ability by 25%.
  - Rank 2: Increases the critical strike chance of your Overpower ability by 50%.

#### Row 3 (10 points)

- **Anger Management** (1 rank, column 2) [CHANGED]
  - Requires: Improved Tactical Mastery (5/5)
  - Generates 1 Rage every 3 sec while in combat, and reduces Rage loss while out of combat by 30%.
  - Classic: Increases the time required for your rage to decay while out of combat by 30%.
- **Deep Wounds** (3 ranks, column 3) [CHANGED] [ranks set by the client 70338 trait curves, see above]
  - Requires: Improved Rend (3/3)
  - Rank 1: Your critical strikes cause your opponent to Bleed, dealing 20% of your melee weapon's average damage over 12 sec.
  - Rank 2: Your critical strikes cause your opponent to Bleed, dealing 40% of your melee weapon's average damage over 12 sec.
  - Rank 3: Your critical strikes cause your opponent to Bleed, dealing 60% of your melee weapon's average damage over 12 sec.
  - Note: Higher-rank values taken from the nikftw dataset.

#### Row 4 (15 points)

- **Spearing Strike** (1 rank, column 1) [NEW]
  - Cost: 15 Rage, Melee Range, Instant, 20 sec cooldown
  - A brutal attack that deals 40% weapon damage. Deals an additional 80% weapon damage against Giants, Dragonkin, and mounted targets. Mounted targets are dismounted.
  - Note: Filled the question-mark placeholder with the vanilla spear icon, no WotLK talent matches this ability.
- **Two-Handed Weapon Specialization** (3 ranks, column 2) [CHANGED] [ranks set by the client 70338 trait curves, see above]
  - Rank 1: Increases the damage you deal with two-handed melee weapons by 1%.
  - Rank 2: Increases the damage you deal with two-handed melee weapons by 2%.
  - Rank 3: Increases the damage you deal with two-handed melee weapons by 3%.
  - Classic (5 ranks):
    - Rank 1: Increases the damage you deal with two-handed melee weapons by 1%.
    - Rank 2: Increases the damage you deal with two-handed melee weapons by 2%.
    - Rank 3: Increases the damage you deal with two-handed melee weapons by 3%.
    - Rank 4: Increases the damage you deal with two-handed melee weapons by 4%.
    - Rank 5: Increases the damage you deal with two-handed melee weapons by 5%.
- **Impale** (2 ranks, column 3) [CHANGED] [ranks set by the client 70338 trait curves, see above]
  - Rank 1: Increases the critical strike damage bonus of your abilities by 10%.
  - Rank 2: Increases the critical strike damage bonus of your abilities by 20%.
  - Classic (2 ranks):
    - Rank 1: Increases the critical strike damage bonus of your abilities in Battle, Defensive, and Berserker stance by 10%.
    - Rank 2: Increases the critical strike damage bonus of your abilities in Battle, Defensive, and Berserker stance by 20%.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.

#### Row 5 (20 points)

- **Bloodthrill** (5 ranks, column 1) [NEW] [ranks set by the client 70338 trait curves, see above]
  - Rank 1: Your melee attacks against targets afflicted by your Rend have a 2% chance to activate your Overpower ability for 1 attack on your current target. Lasts 6 sec.
  - Note: Filled the question-mark placeholder with the WotLK Taste for Blood icon (Rend enabling Overpower).
- **Sweeping Strikes** (1 rank, column 2) [CHANGED]
  - Cost: 30 Rage, Instant, 30 sec cooldown
  - Your next 5 melee attacks strike an additional nearby opponent.
  - Note: lasts 20 sec (client row 12292, DurationMs 20000; Wowhead's Forever buff tooltip "20 seconds remaining"), Era 10. The sim since 2026-10-23.
  - Since the hotfixes of November 10 a hit with no second target to strike keeps the charge. The sim uses a charge only on a hit it copies.
- **Weaponmaster** (5 ranks, column 3) [NEW] [ranks set by the client 70338 trait curves, see above]
  - Rank 1: Gives your melee weapon attacks a benefit depending on the weapon. Axe/Polearm: Increases your critical strike chance by 1%. Mace/Staff: Your attacks ignore 3% of your target's armor. Sword: Your successful melee attacks have a 1% chance to trigger an extra attack on the target.
  - Note: Filled the question-mark placeholder with the WotLK Weapon Mastery icon.

#### Row 6 (25 points)

- **Improved Slam** (2 ranks, column 1) [CHANGED] [ranks set by the client 70338 trait curves, see above]
  - Rank 1: Reduces the global cooldown and cast time of your Slam ability by 0.25 sec. In addition, Slam no longer interrupts your melee swing time.
  - Rank 2: Reduces the global cooldown and cast time of your Slam ability by 0.5 sec. In addition, Slam no longer interrupts your melee swing time.
  - Classic (5 ranks):
    - Rank 1: Decreases the casting time of your Slam ability by 0.1 sec.
    - Rank 2: Decreases the casting time of your Slam ability by 0.2 sec.
    - Rank 3: Decreases the casting time of your Slam ability by 0.3 sec.
    - Rank 4: Decreases the casting time of your Slam ability by 0.4 sec.
    - Rank 5: Decreases the casting time of your Slam ability by 0.5 sec.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.
- **Improved Hamstring** (3 ranks, column 3) [unchanged]
  - Rank 1: Gives your Hamstring ability a 5% chance to immobilize the target for 5 sec.
  - Rank 2: Gives your Hamstring ability a 10% chance to immobilize the target for 5 sec.
  - Rank 3: Gives your Hamstring ability a 15% chance to immobilize the target for 5 sec.

#### Row 7 (30 points)

- **Mortal Strike** (1 rank, column 2) [CHANGED]
  - Requires: Sweeping Strikes (1/1)
  - Cost: 30 Rage, Melee Range, Instant, 6 sec cooldown
  - A vicious strike that deals weapon damage plus 85 and wounds the target, reducing the effectiveness of any healing by 50% for 10 sec.

### Fury

18 talents, 3 new. 31-point talent: Bloodthirst.

#### Row 1 (0 points)

- **Booming Voice** (5 ranks, column 2) [CHANGED] [ranks set by the client 70338 trait curves, see above]
  - Rank 1: Increases the radius of your Battle Shout and Demoralizing Shout abilities by 10%.
  - Rank 2: Increases the radius of your Battle Shout and Demoralizing Shout abilities by 20%.
  - Rank 3: Increases the radius of your Battle Shout and Demoralizing Shout abilities by 30%.
  - Rank 4: Increases the radius of your Battle Shout and Demoralizing Shout abilities by 40%.
  - Rank 5: Increases the radius of your Battle Shout and Demoralizing Shout abilities by 50%.
  - Classic (5 ranks):
    - Rank 1: Increases the area of effect and duration of your Battle Shout and Demoralizing Shout by 10%.
    - Rank 2: Increases the area of effect and duration of your Battle Shout and Demoralizing Shout by 20%.
    - Rank 3: Increases the area of effect and duration of your Battle Shout and Demoralizing Shout by 30%.
    - Rank 4: Increases the area of effect and duration of your Battle Shout and Demoralizing Shout by 40%.
    - Rank 5: Increases the area of effect and duration of your Battle Shout and Demoralizing Shout by 50%.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.
- **Cruelty** (5 ranks, column 3) [unchanged]
  - Rank 1: Increases your chance to get a critical strike with melee attacks by 1%.
  - Rank 2: Increases your chance to get a critical strike with melee weapons by 2%.
  - Rank 3: Increases your chance to get a critical strike with melee weapons by 3%.
  - Rank 4: Increases your chance to get a critical strike with melee weapons by 4%.
  - Rank 5: Increases your chance to get a critical strike with melee weapons by 5%.

#### Row 2 (5 points)

- **Iron Will** (5 ranks, column 2) [CHANGED] [ranks set by the client 70338 trait curves, see above]
  - Rank 1: Reduces the duration of Stun and Fear effects inflicted on you by 3%.
  - Rank 2: Reduces the duration of Stun and Fear effects inflicted on you by 6%.
  - Rank 3: Reduces the duration of Stun and Fear effects inflicted on you by 9%.
  - Rank 4: Reduces the duration of Stun and Fear effects inflicted on you by 12%.
  - Rank 5: Reduces the duration of Stun and Fear effects inflicted on you by 15%.
  - Classic (5 ranks):
    - Rank 1: Increases your chance to resist Stun and Charm effects by an additional 3%.
    - Rank 2: Increases your chance to resist Stun and Charm effects by an additional 6%.
    - Rank 3: Increases your chance to resist Stun and Charm effects by an additional 9%.
    - Rank 4: Increases your chance to resist Stun and Charm effects by an additional 12%.
    - Rank 5: Increases your chance to resist Stun and Charm effects by an additional 15%.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.
- **Unbridled Wrath** (5 ranks, column 3) [CHANGED] [ranks set by the client 70338 trait curves, see above]
  - Rank 1: Gives you a 12% chance to generate 1 additional Rage when you deal melee damage with a weapon. This effect is increased to 2 Rage for two-handed weapons.
  - Rank 2: Gives you a 24% chance to generate 1 additional Rage when you deal melee damage with a weapon. This effect is increased to 2 Rage for two-handed weapons.
  - Rank 3: Gives you a 36% chance to generate 1 additional Rage when you deal melee damage with a weapon. This effect is increased to 2 Rage for two-handed weapons.
  - Rank 4: Gives you a 48% chance to generate 1 additional Rage when you deal melee damage with a weapon. This effect is increased to 2 Rage for two-handed weapons.
  - Rank 5: Gives you a 60% chance to generate 1 additional Rage when you deal melee damage with a weapon. This effect is increased to 2 Rage for two-handed weapons.
  - Classic (5 ranks):
    - Rank 1: Gives you a 8% chance to generate an additional Rage point when you deal melee damage with a weapon.
    - Rank 2: Gives you a 16% chance to generate an additional Rage point when you deal melee damage with a weapon.
    - Rank 3: Gives you a 24% chance to generate an additional Rage point when you deal melee damage with a weapon.
    - Rank 4: Gives you a 32% chance to generate an additional Rage point when you deal melee damage with a weapon.
    - Rank 5: Gives you a 40% chance to generate an additional Rage point when you deal melee damage with a weapon.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.

#### Row 3 (10 points)

- **Improved Cleave** (3 ranks, column 1) [CHANGED] [not in client 70338]
  - Rank 1: Reduces the Rage cost of your Cleave ability by 1.
  - Rank 2: Reduces the Rage cost of your Cleave ability by 2.
  - Rank 3: Reduces the Rage cost of your Cleave ability by 3.
  - Classic (3 ranks):
    - Rank 1: Increases the bonus damage done by your Cleave ability by 40%.
    - Rank 2: Increases the bonus damage done by your Cleave ability by 80%.
    - Rank 3: Increases the bonus damage done by your Cleave ability by 120%.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.
- **Piercing Howl** (1 rank, column 2) [unchanged]
  - Cost: 10 Rage, Instant
  - Causes all nearby enemies to be Dazed, reducing movement speed by 50% for 6 sec.
- **Blood Craze** (3 ranks, column 3) [CHANGED] [ranks set by the client 70338 trait curves, see above]
  - In the sim since 2026-11-02 (`applyBloodCraze`): client 70707's talent 16487 holds the 20% and triggers 16488, a heal every 2 sec, so 1 / 2 / 3% of max health in 3 ticks over 6 sec, restarted by the next trigger: a crit taken, a hit over 20% of max health (after mitigation), or Bloodthirst dealing damage. Healing taken modifiers apply (Mortal Strike's cut). Gore Drinker stays out: it needs Enrage 5/5 (row 6 of Fury), out of a tank's reach, and no DPS preset takes it.
  - Rank 1: Regenerates 1% of your total Health over 6 sec after being the victim of a critical strike, dealing damage with Bloodthirst, or suffering more than 20% of your maximum Health from a single attack.
  - Rank 2: Regenerates 2% of your total Health over 6 sec after being the victim of a critical strike, dealing damage with Bloodthirst, or suffering more than 20% of your maximum Health from a single attack.
  - Rank 3: Regenerates 3% of your total Health over 6 sec after being the victim of a critical strike, dealing damage with Bloodthirst, or suffering more than 20% of your maximum Health from a single attack.
  - Classic (3 ranks):
    - Rank 1: Regenerates 1% of your total Health over 6 sec after being the victim of a critical strike.
    - Rank 2: Regenerates 2% of your total Health over 6 sec after being the victim of a critical strike.
    - Rank 3: Regenerates 3% of your total Health over 6 sec after being the victim of a critical strike.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.
- **Boundless Rage** (3 ranks, column 4) [NEW] [not in client 70338]
  - Rank 1: Increases your maximum Rage by 10.
  - Note: Filled the question-mark placeholder with the WotLK Endless Rage icon (same max-rage / rage-generation talent).

#### Row 4 (15 points)

- **Dual Wield Specialization** (5 ranks, column 1) [CHANGED] [ranks set by the client 70338 trait curves, see above]
  - Rank 1: Increases your off-hand weapon damage by 5%, off-hand Rage generation by 20%, and chance to hit with off-hand attacks by 2%.
  - Rank 2: Increases your off-hand weapon damage by 10%, off-hand Rage generation by 40%, and chance to hit with off-hand attacks by 4%.
  - Rank 3: Increases your off-hand weapon damage by 15%, off-hand Rage generation by 60%, and chance to hit with off-hand attacks by 6%.
  - Rank 4: Increases your off-hand weapon damage by 20%, off-hand Rage generation by 80%, and chance to hit with off-hand attacks by 8%.
  - Rank 5: Increases your off-hand weapon damage by 25%, off-hand Rage generation by 100%, and chance to hit with off-hand attacks by 10%.
  - Classic (5 ranks):
    - Rank 1: Increases the damage done by your offhand weapon by 5%.
    - Rank 2: Increases the damage done by your offhand weapon by 10%.
    - Rank 3: Increases the damage done by your offhand weapon by 15%.
    - Rank 4: Increases the damage done by your offhand weapon by 20%.
    - Rank 5: Increases the damage done by your offhand weapon by 25%.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.
- **Raging Blows** (1 rank, column 2) [NEW]
  - Causes your Whirlwind to also strike with your off-hand weapon, and reduces the Rage cost of your Cleave ability by 2.
  - Note: Filled the question-mark placeholder with the WotLK Improved Whirlwind icon.
- **Enrage** (5 ranks, column 3) [CHANGED] [ranks set by the client 70338 trait curves, see above]
  - Rank 1: Gives you a 30% chance to deal 2% increased Physical damage for 12 sec after being the victim of any damaging attack.
  - Rank 2: Gives you a 10% melee damage bonus for 12 sec up to a maximum of 12 swings after being the victim of a critical strike.
  - Rank 3: Gives you a 15% melee damage bonus for 12 sec up to a maximum of 12 swings after being the victim of a critical strike.
  - Rank 4: Gives you a 20% melee damage bonus for 12 sec up to a maximum of 12 swings after being the victim of a critical strike.
  - Rank 5: Gives you a 25% melee damage bonus for 12 sec up to a maximum of 12 swings after being the victim of a critical strike.
  - Classic (5 ranks):
    - Rank 1: Gives you a 5% melee damage bonus for 12 sec up to a maximum of 12 swings after being the victim of a critical strike.
    - Rank 2: Gives you a 10% melee damage bonus for 12 sec up to a maximum of 12 swings after being the victim of a critical strike.
    - Rank 3: Gives you a 15% melee damage bonus for 12 sec up to a maximum of 12 swings after being the victim of a critical strike.
    - Rank 4: Gives you a 20% melee damage bonus for 12 sec up to a maximum of 12 swings after being the victim of a critical strike.
    - Rank 5: Gives you a 25% melee damage bonus for 12 sec up to a maximum of 12 swings after being the victim of a critical strike.
- **Improved Execute** (2 ranks, column 4) [CHANGED] [ranks set by the client 70338 trait curves, see above]
  - Rank 1: Reduces the Rage cost of your Execute ability by 3.
  - Rank 2: Reduces the Rage cost of your Execute ability by 5.
  - Classic (2 ranks):
    - Rank 1: Reduces the Rage cost of your Execute ability by 2.
    - Rank 2: Reduces the Rage cost of your Execute ability by 5.

#### Row 5 (20 points)

- **Precision** (3 ranks, column 1) [NEW] [not in client 70338]
  - Rank 1: Increases your chance to hit with all abilities and attacks by 1%.
  - Note: Filled the question-mark placeholder with the WotLK talent icon.
- **Death Wish** (1 rank, column 2) [CHANGED]
  - Cost: 10 Rage, Instant, 3 min cooldown
  - When activated, increases your Physical damage done by 20% and makes you immune to Fear effects, but increases all damage you take by 5%. Lasts 30 sec.
  - Classic: When activated, increases your physical damage by 20% and makes you immune to Fear effects, but lowers your armor and all resistances by 20%. Lasts 30 sec.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Improved Intercept** (2 ranks, column 4) [unchanged]
  - Rank 1: Reduces the cooldown of your Intercept ability by 5 sec.
  - Rank 2: Reduces the cooldown of your Intercept ability by 10 sec.

#### Row 6 (25 points)

- **Improved Berserker Rage** (2 ranks, column 1) [CHANGED] [ranks set by the client 70338 trait curves, see above]
  - Rank 1: Your Berserker Rage ability will instantly generate 5 Rage and has a 50% chance to remove all movement impairing effects when activated.
  - Rank 2: The Berserker Rage ability will generate 10 rage when used.
  - Classic (2 ranks):
    - Rank 1: The Berserker Rage ability will generate 5 rage when used.
    - Rank 2: The Berserker Rage ability will generate 10 rage when used.
- **Flurry** (5 ranks, column 3) [CHANGED] [ranks set by the client 70338 trait curves, see above]
  - Requires: Enrage (5/5)
  - Rank 1: Increases your melee attack speed by 5% for your next 3 swings after dealing a melee critical strike.
  - Rank 2: Increases your melee attack speed by 10% for your next 3 swings after dealing a melee critical strike.
  - Rank 3: Increases your melee attack speed by 15% for your next 3 swings after dealing a melee critical strike.
  - Rank 4: Increases your melee attack speed by 20% for your next 3 swings after dealing a melee critical strike.
  - Rank 5: Increases your melee attack speed by 25% for your next 3 swings after dealing a melee critical strike.
  - Classic (5 ranks):
    - Rank 1: Increases your attack speed by 10% for your next 3 swings after dealing a melee critical strike.
    - Rank 2: Increases your attack speed by 15% for your next 3 swings after dealing a melee critical strike.
    - Rank 3: Increases your attack speed by 20% for your next 3 swings after dealing a melee critical strike.
    - Rank 4: Increases your attack speed by 25% for your next 3 swings after dealing a melee critical strike.
    - Rank 5: Increases your attack speed by 30% for your next 3 swings after dealing a melee critical strike.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.

#### Row 7 (30 points)

- **Bloodthirst** (1 rank, column 2) [CHANGED]
  - Requires: Death Wish (1/1)
  - Cost: 30 Rage, Melee Range, Instant, 6 sec cooldown
  - Instantly attack the target causing damage equal to 35% of your Attack Power plus 30 and increasing your movement speed by 10% for 10 sec.
  - Classic: Instantly attack the target causing damage equal to 45% of your attack power. In addition, the next 5 successful melee attacks will restore 10 health. This effect lasts 8 sec.
  - Note: The arrow into Bloodthirst comes from Death Wish.

### Protection

19 talents, 5 new. 31-point talent: Shield Slam.

#### Row 1 (0 points)

- **Shield Specialization** (5 ranks, column 2) [CHANGED] [ranks set by the client 70338 trait curves, see above]
  - Rank 1: Increases your chance to Block attacks with your shield by 1% and grants you a 20% chance to generate 5 Rage when you Block.
  - Rank 2: Increases your chance to block attacks with a shield by 2% and has a 40% chance to generate 1 rage when a block occurs.
  - Rank 3: Increases your chance to block attacks with a shield by 3% and has a 60% chance to generate 1 rage when a block occurs.
  - Rank 4: Increases your chance to block attacks with a shield by 4% and has a 80% chance to generate 1 rage when a block occurs.
  - Rank 5: Increases your chance to block attacks with a shield by 5% and has a 100% chance to generate 1 rage when a block occurs.
  - Classic (5 ranks):
    - Rank 1: Increases your chance to block attacks with a shield by 1% and has a 20% chance to generate 1 rage when a block occurs.
    - Rank 2: Increases your chance to block attacks with a shield by 2% and has a 40% chance to generate 1 rage when a block occurs.
    - Rank 3: Increases your chance to block attacks with a shield by 3% and has a 60% chance to generate 1 rage when a block occurs.
    - Rank 4: Increases your chance to block attacks with a shield by 4% and has a 80% chance to generate 1 rage when a block occurs.
    - Rank 5: Increases your chance to block attacks with a shield by 5% and has a 100% chance to generate 1 rage when a block occurs.
- **Anticipation** (5 ranks, column 3) [CHANGED] [ranks set by the client 70338 trait curves, see above]
  - Rank 1: Increases your Defense Skill by 4.
  - Rank 2: Rank 2 values not yet captured from footage.
  - Rank 3: Increases your Defense skill by 6.
  - Rank 4: Increases your Defense skill by 8.
  - Rank 5: Increases your Defense skill by 10.
  - Classic (5 ranks):
    - Rank 1: Increases your Defense skill by 2.
    - Rank 2: Increases your Defense skill by 4.
    - Rank 3: Increases your Defense skill by 6.
    - Rank 4: Increases your Defense skill by 8.
    - Rank 5: Increases your Defense skill by 10.

#### Row 2 (5 points)

- **Improved Bloodrage** (2 ranks, column 1) [CHANGED] [ranks set by the client 70338 trait curves, see above]
  - Rank 1: Increases all the Rage generated by your Bloodrage ability by 25%.
  - Rank 2: Increases all the Rage generated by your Bloodrage ability by 50%.
  - Classic (2 ranks):
    - Rank 1: Increases the instant Rage generated by your Bloodrage ability by 2.
    - Rank 2: Increases the instant Rage generated by your Bloodrage ability by 5.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.
- **Toughness** (5 ranks, column 3) [unchanged]
  - Rank 1: Increases your armor value from items by 2%.
  - Rank 2: Increases your armor value from items by 4%.
  - Rank 3: Increases your armor value from items by 6%.
  - Rank 4: Increases your armor value from items by 8%.
  - Rank 5: Increases your armor value from items by 10%.
- **Improved Thunder Clap** (3 ranks, column 4) [CHANGED] [ranks set by the client 70338 trait curves, see above]
  - Rank 1: Reduces the Rage cost of your Thunder Clap ability by 2.
  - Rank 2: Reduces the cost of your Thunder Clap ability by 2 rage points.
  - Rank 3: Reduces the cost of your Thunder Clap ability by 4 rage points.
  - Classic (3 ranks):
    - Rank 1: Reduces the cost of your Thunder Clap ability by 1 rage point.
    - Rank 2: Reduces the cost of your Thunder Clap ability by 2 rage points.
    - Rank 3: Reduces the cost of your Thunder Clap ability by 4 rage points.

#### Row 3 (10 points)

- **Last Stand** (1 rank, column 1) [unchanged]
  - Requires: Improved Bloodrage (2/2)
  - Cost: Instant, 3 min cooldown
  - When activated, this ability temporarily grants you 30% of your maximum health for 20 sec. After the effect expires, the health is lost.
- **Master of Defense** (2 ranks, column 2) [NEW] [ranks set by the client 70338 trait curves, see above]
  - Requires: Shield Specialization (5/5)
  - Rank 1: Grants you a 50% chance to generate 5 Rage when you Dodge or Parry while a shield is equipped.
  - Rank 2: Grants you a 100% chance to generate 5 Rage when you Dodge or Parry while a shield is equipped.
  - Note: Filled the question-mark placeholder with the WotLK Improved Defensive Stance icon (dodge/parry/block proc).
- **Improved Revenge** (3 ranks, column 3) [CHANGED] [ranks set by the client 70338 trait curves, see above]
  - Rank 1: Increases damage dealt by your Revenge ability by 20%.
  - Rank 2: Increases damage dealt by your Revenge ability by 40%.
  - Rank 3: Increases damage dealt by your Revenge ability by 60%.
  - Classic (3 ranks):
    - Rank 1: Gives your Revenge ability a 15% chance to stun the target for 3 sec.
    - Rank 2: Gives your Revenge ability a 30% chance to stun the target for 3 sec.
    - Rank 3: Gives your Revenge ability a 45% chance to stun the target for 3 sec.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.
- **Defiance** (3 ranks, column 4) [CHANGED] [ranks set by the client 70338 trait curves, see above]
  - Rank 1: Requires Defensive Stance. Increases all threat generated in Defensive Stance by an additional 5% while a shield is equipped.
  - Rank 2: Requires Defensive Stance. Increases all threat generated in Defensive Stance by an additional 10% while a shield is equipped.
  - Rank 3: Requires Defensive Stance. Increases all threat generated in Defensive Stance by an additional 15% while a shield is equipped.
  - Classic (5 ranks):
    - Rank 1: Increases the threat generated by your attacks by 3% while in Defensive Stance.
    - Rank 2: Increases the threat generated by your attacks by 6% while in Defensive Stance.
    - Rank 3: Increases the threat generated by your attacks by 9% while in Defensive Stance.
    - Rank 4: Increases the threat generated by your attacks by 12% while in Defensive Stance.
    - Rank 5: Increases the threat generated by your attacks by 15% while in Defensive Stance.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.

#### Row 4 (15 points)

- **Improved Sunder Armor** (3 ranks, column 1) [unchanged]
  - Rank 1: Reduces the Rage cost of your Sunder Armor ability by 1.
  - Rank 2: Reduces the cost of your Sunder Armor ability by 2 rage points.
  - Rank 3: Reduces the cost of your Sunder Armor ability by 3 rage points.
- **Improved Disarm** (3 ranks, column 2) [CHANGED] [ranks set by the client 70338 trait curves, see above]
  - Rank 1: Reduces the cooldown of your Disarm ability by 7 secs.
  - Rank 2: Reduces the cooldown of your Disarm ability by 14 secs.
  - Rank 3: Reduces the cooldown of your Disarm ability by 21 secs.
  - Classic (3 ranks):
    - Rank 1: Increases the duration of your Disarm ability by 1 secs.
    - Rank 2: Increases the duration of your Disarm ability by 2 secs.
    - Rank 3: Increases the duration of your Disarm ability by 3 secs.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.
- **Vanguard** (1 rank, column 3) [NEW]
  - Your Charge ability is now usable while in Defensive Stance.
  - Note: Filled the question-mark placeholder with the WotLK Warbringer icon (Charge usable in any stance).

#### Row 5 (20 points)

- **Improved Shield Wall** (2 ranks, column 1) [CHANGED] [ranks set by the client 70338 trait curves, see above]
  - Rank 1: Reduces the cooldown of your Shield Wall ability by 5.5 min.
  - Rank 2: Reduces the cooldown of your Shield Wall ability by 11 min.
  - Classic (2 ranks):
    - Rank 1: Increases the effect duration of your Shield Wall ability by 3 secs.
    - Rank 2: Increases the effect duration of your Shield Wall ability by 5 secs.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.
- **Concussion Blow** (1 rank, column 2) [unchanged]
  - Cost: 10 Rage, Melee Range, Instant, 45 sec cooldown
  - Stuns the target for 5 sec.
- **Improved Shield Bash** (2 ranks, column 3) [unchanged]
  - Rank 1: Gives your Shield Bash ability a 50% chance to silence the target for 3 sec.
  - Rank 2: Gives your Shield Bash ability a 100% chance to silence the target for 3 sec.
- **Vitality** (5 ranks, column 4) [NEW] [not in client 70338]
  - Rank 1: Increases your Stamina and Strength by 2%.
  - Note: Filled the question-mark placeholder with the WotLK talent icon.

#### Row 6 (25 points)

- **Focused Rage** (3 ranks, column 1) [NEW] [ranks set by the client 70338 trait curves, see above]
  - Rank 1: Reduces the Rage cost of your offensive abilities by 1.
  - Note: Filled the question-mark placeholder with the WotLK talent icon.
- **Bastion** (5 ranks, column 3) [NEW] [ranks set by the client 70338 trait curves, see above]
  - Rank 1: Increases all damage you deal by 2% while a shield is equipped.
  - Rank 2: Increases all damage you deal by 4% while a shield is equipped.
  - Rank 3: Increases all damage you deal by 6% while a shield is equipped.
  - Rank 4: Increases all damage you deal by 8% while a shield is equipped.
  - Rank 5: Increases all damage you deal by 10% while a shield is equipped.
  - Note: Filled the question-mark placeholder with the WotLK Shield Mastery icon. The client row (16538) raises Physical damage only.

#### Row 7 (30 points)

- **Shield Slam** (1 rank, column 2) [CHANGED]
  - Requires: Concussion Blow (1/1)
  - Cost: 20 Rage, Melee Range, Instant, 6 sec cooldown
  - Slam the target with your shield, causing 421 to 439 damage, increased by your Block Value, and has a 50% chance of dispelling 1 magic effect on the target. Causes a very high amount of threat.
  - Classic: Slam the target with your shield, causing 225 to 235 damage, modified by your shield block value, and has a 50% chance of dispelling 1 magic effect on the target. Also causes a high amount of threat.
  - Note: 421 to 439 is the level 38 demo's tooltip. Rank 4 at 60 is 625 to 685 plus the block value (see the top of this page).
