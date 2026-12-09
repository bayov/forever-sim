# Fairness between tanks

The tank_fairness auditor keeps this current (orchestration/audit/passes/tank_fairness.md): the tank ranking at each
preset weight, its reasons, and the open questions. Last pass: 2026-12-09, pass 56, master bdc5bc098 (Rage from hits taken now counts every damage taken modifier of ours, not the stance alone, and Heroic Strike / Cleave spend no Reckless Swings charge when they miss every target, 5d35304c4, the user's logs: warrior -58 / -85 / -32 at Max threat / Balanced / Max survival, TPS -46 / -54 / -40, about 2%; bear -0 / -17 / -18, TPS -4 to -5, from its damage reductions now cutting its Rage; paladin and Warden identical; ranking unchanged; each preset still wins its own weight except paladin Balanced; the new 0.57 mana-attacker factor is off on every bench boss by standards 23). Pass 55: 2026-12-09, master 53e763eba (docs only: standards 23, 27 and 28 now record seven report assumptions as settled by the user's logs, none a behaviour change; no tank input moved; ranking and numbers as pass 54). Pass 54: 2026-12-08, master 636fe9e6d (the bear's Max survival is a Night Elf on its legal Alliance Phase 0 set, the user's ruling of 2026-12-08, fed0a3a8c: 2614 -> 2641 at w 3, seed 1, -20261207-1 resolved; no other tank input changed; ranking unchanged; seed 1: MT 5327 / 5269 / 4881 / 3309, Bal 4406 / 4052 / 3834 / 2227, MS 3031 / 2641 / 2489 / -183). Pass 53: 2026-12-08, master a557c7f2e (an item's chance on hit strike returns no Judgement of Wisdom mana, 65cedfe2c, a logged equal rule: Warden -97 / -90 / 0 at Max threat / Balanced / Max survival, TPS -45 at Max threat, nearly all the mana; its proc-weapon picks predate the rule, so the shaman gear re-rank should re-check them; no spell miss floor and the Chili change move no other tank; Warden Balanced boots now Defiler's Chain Greaves, +14 ± 11; ranking unchanged; seed 1: MT 5327 / 5269 / 4881 / 3309, Bal 4406 / 4052 / 3834 / 2227, MS 3031 / 2614 / 2489 / -183). Pass 52: 2026-12-07, master 86100bc47 (shaman Flurry off item proc-strike crits, ec95bcc0e, and Maelstrom Weapon as its own factor, 86e2e0f32: Warden +12 / +2 / +2 at Max threat / Balanced / Max survival, seed 1, within about 2 sigma; other tanks untouched; ranking unchanged). Pass 51: 2026-12-07, master aae89c250 (the paladin re-ranked under standards 43, equipment only: +98 / -15 / +292 at Max threat / Balanced / Max survival on two-seed means, the Balanced loss from the Watchers signet and skip rulings; the paladin now first at all three weights, passing the bear at Max threat by 0.7%; every tank list is now searched under standards 43, -20261206-1 resolved; Righteousness still beats Fury on 5 of 6 bosses at w 1 on the Balanced gear, -20261206-2). Pass 50: 2026-12-07, master d20ea619b (the bear re-ranked under standards 43, equipment only: -20 / +183 / +504 at Max threat / Balanced / Max survival on two-seed means, the Max threat loss (0.4%) from the Watchers signet ruling; the bear passes the warrior at Max survival again and leads it at Balanced by 5%; paladin, warrior and Warden identical; only the paladin is still to re-search, -20261206-1). Pass 49: 2026-12-06, master ba4bd132d (warrior and Warden re-ranked under standards 43, paladin and bear not yet: warrior +54 / +165 / +582, now second at Max survival and tied with the bear at Balanced; Warden -16 / +159 / +98; paladin -7 / -59 / -71 from the Dec 7 exact values, 158e24386, after which Righteousness wins 5 of 6 bosses at w 1, so the most-bosses ruling now picks it for Balanced, finding -20261206-2). Pass 48: master 6069ef8be (no tank row moved; standards 43 now has no gold line or "infeasible", so every tank list holds back items it would now pick, Max survival most: 5 to 15% of the Balanced score, uneven by class, finding -20261206-1; Warden Five Thunders notes only). Pass 47: 2026-12-06, master d7ac19d25 (paladin Balanced takes Seal of Fury by the most-bosses ruling, f370c4102: 4490.5 -> 4475.0 at w 1, still first at Balanced by 17%; the bear Max threat template drops its dead Lacerate line, 9ae8506d7: rows identical; Shadowmeld stealth change is cat-only; order unchanged). Pass 46: 2026-12-05, master 001cdfc3c (the paladin and bear re-tunes for the Dec 7 tuning, 1756f280c and 92cb8bcfe: paladin Max threat on Seal of Righteousness +159, Balanced now Max threat's request byte for byte, Max survival on the old Balanced talents; bear Max threat times Primal Bite and Lacerate to Windfury Totem, +38; order unchanged, the bear's Max threat lead down to 1.5%). Pass 45: 2026-12-05, master dcd34ff4c (the Dec 4 / Dec 7 class tuning: Protection paladin 5f986aae7, Righteous Fury 80% threat, Improved Righteous Fury 4/8/12%, Seal of Fury absorbs 100%, its damage and Holy Shield x0.82: paladin +25% / +33% / +66%, now first at Balanced and Max survival; bear 6fe526031, Lacerate and Primal Bite threat cut, Natural Reaction and Thick Hide up: -7% / -6% / -0.5%, still first at Max threat; warrior and Warden identical). Pass 44: 2026-12-05, master fb177b9cb (no tank input moved: the tank lists' finger re-rank picked nothing new, Don Rodrigo's Band ranked but infeasible; standards 43's owned-item notes tag the Warden lists only, no owned pick; the paladin and Riptide hotfixes reach no tank preset; ranking unchanged). Pass 43: 2026-12-04, master bebbff3ab (Touch of the Grave no longer rolls on an area cast such as Consecration, a2fd6e654, EV-0115/0116: the three Undead paladin presets move +0.4 / +7.8 / +6.2 at Balanced / Max threat / Max survival, within about 2 sigma; Undead warriors cast no area dot, rows identical; Windfury Weapon change is a comment; ranking unchanged). Pass 42: 2026-12-04, master 30f899428 (warrior leveling plan only; no level 60 tank input changed, ranking as pass 41). Pass 41: 2026-12-03, master 39c0f8df0 (the Dec 1 hotfix, 08ddfa19d: Stamina gives 15 health a point, was 10; every tank's score rises with its health, TPS and DTPS unchanged; the bear gains most at Max survival, +1193, and passes the warrior there, 2086 against 1893; the +25% healing potions touch no tank request). Pass 40: 2026-12-02, master 1a6cd9c6e (every tank lost 400 health: the one-elixir-per-stat ruling of 2026-12-01, 98574786e, drops Greater Fortitude beside Phalanx; warrior and Warden lost Iceblade Hacker's talent procs, client Suppress Caster Procs bit; the Warden lost Windfury Weapon's totem rolls, TPS -56; paladin Balanced lost Crusader's Wrath rolls off Templar's Bulwark; all equal rules, ranking unchanged). Pass 39: 2026-12-01, master c4c24b0243 (weapon-swap imbue and PPM rules, gated on item swaps no tank request uses; all 72 preset-boss rows identical to b014dfa861; ranking unchanged). Pass 37: 2026-11-27, master f4c45c3f9 (docs only: standards 40 now rules Shield Slam stays at 2 x block value, as the sim already has it; ranking unchanged). Pass 35: 2026-11-26, master f9fa79917 (the Phase 0 tank batch merged: warrior requests now cast their worn on-use trinkets, +267 / +297 / +131, so the bear's Balanced lead over the warrior is 12% (was 21%); bear first at Max threat and Balanced, warrior at Max survival; paladin Max survival on Titans, 899; Warden on legal races, Troll / Troll / Tauren; the bear's and now the paladin's Max threat build beat their Balanced one at w 1, findings -20261125-1 and -20261126-3). Pass 34, branch phase0-tankheal 3e9748641 (the tanks wear their Phase 0 lists, standards 43: bear first at Max threat and Balanced, 21% over the warrior at Balanced; warrior first at Max survival; the paladin falls to third there, 8271 health, and Titans would give it +120, finding -20261126-1). Master's own pass 34 (same day, before the merge): master ab3fff7007 (warrior leveling batch: spell ranks by level, leveling-only stuns, swings from behind and Cannibalize; all 12 presets identical to pass 33, ranking unchanged). Pass 33: 2026-11-25, master 85691655a (wowsims/forever's logged tank threat batch, 2f42f4a44: bear Lacerate 10/3 and Primal Bite 3x threat lift bear TPS 46% and its scores +1408 / +1191 / +846, now first at Max threat and Balanced; warrior Shield Slam 2 x block value / 255 threat, Thunder Clap 1x and rage-gain threat cost it TPS 50 to 77 and -132 / -208 / -197; flat physical reduction capped at half the hit gives the paladin +43 / +65 / +97; Warden noise). Pass 32: 2026-11-25, master 0404484fb (Rage from hits taken now carries the warrior stance's 0.9 / 1.1 and twice the Rage from spells, ticks and Physical specials, b4cab8498: warrior -2.5 / -10.5 / -1.2, bear +1 / +21 / +108 at Max threat / Balanced / Max survival, the bear's gain on Onyxia, Broodlord, Magmadar and Vaelastrasz; Arcane Brilliance now overwrites the Warden's Elixir of Greater Intellect, f1942793d: Warden -28 / -38 / -54, TPS -1%; Windfury / Flametongue Totem raid scope and world-buff rules reach no tank score; paladin identical; ranking unchanged). Pass 29: 2026-11-24, master 566067a39 (warrior Unbridled Wrath off Shield Slam, Revenge and Shield Bash, and Heroic Strike / Cleave spending a Flurry charge, both from wowsims/forever's logs; druid Rip / Rake shares reach no bear preset: warrior -3.5 / -5.7 / -22.0 at Max threat / Balanced / Max survival, TPS -2 to -6, every other preset identical; ranking unchanged). Pass 27: 2026-11-23, master 5518f4873 (a guard in `sim/core/attack.go` so an empty weapon slot never swings; every tank wields a weapon, all 84 preset rows identical to pass 26). Pass 26: 2026-11-22, master 7a6d1beb9 (Judgement of Wisdom pays no mana off an avoided white swing under Forever: paladin TPS about -0.3%, Warden -0.2%, warrior identical; warrior Deep Wounds, Execute and Windfury talent rules reach no tank preset). Pass 25: master 8b5137c6d (paladin Two-Handed Weapon Specialization on all Holy damage, Nov 19 hotfix; standards 41; warrior push 114097 talents; no tank preset moves: all 12 presets identical to pass 24). Pass 24: 2026-11-20, master e07e8fdb8 (item conditions and target mob family, Tenets of the Silver Hand's
Undead condition, Totem of Rage's Forever 2%, a crit-against-target mark; no tank preset wears an affected item; all 12
presets identical to pass 23). Pass 23: 2026-11-19, master e671e881e (the least-HPS
search in `sim/core/tank_score.go` restarts replays from the last capped point; all 12 presets identical to pass 22).
Pass 22: master 8f388c7f3 (a Swiftmend refactor in `sim/druid/healing.go`; all 12 presets identical to pass 21). Pass 21: 2026-11-18, master a6677362f (spell GCD
haste, standards 27, and the healer reaction-time wake fix: the Warden -16 / +1 / +30, within about 2 sigma, the others
identical; ranking unchanged). Pass 19, master 2f7e255af: a Shieldsworn Holy Strike no longer rolls Windfury Totem
(paladin -29 / -38 / -22, TPS -1%). Last
full change: pass 16, master 25ce81de7, after the Nov 13 hotfixes (PR #130: Windfury Totem rolls on every landed main hand melee hit, standards 17;
Judgement of Command melee again) and the warrior's Balanced and Max survival re-tune (f2a5dfe25). The report has the details
(orchestration/audit/reports/tank_fairness.md); the table is in orchestration/audit/ref/tank_fairness/summary.tsv.

## Ranking (tankbench 3000 iterations, seeds 1 and 2 mean, six-boss mean, each spec's matching preset, Phase 0 gear)

| weight | order (best first) | scores |
|---|---|---|
| Max threat (w 1/3) | Paladin, Bear, Warrior, Warden | 5308 / 5272 / 4827 / 3389 (paladin lead 0.7%) |
| Balanced (w 1) | Paladin, Bear, Warrior, Warden | 4391 / 4021 / 3750 / 2310 |
| Max survival (w 3) | Paladin, Bear, Warrior, Warden | 3005 / 2611 / 2436 / -200 |

Pass 56 (master bdc5bc098): warrior and bear rows re-simmed on seeds 1 and 2 after the Rage rule of 5d35304c4; paladin
and Warden rows unchanged (their inputs didn't move).

Pass 51 (3,000 iterations, seeds 1 and 2): the paladin on its re-ranked Phase 0 sets (21f6386ae; equipment only).
All four tanks now wear lists searched under standards 43, so no place is provisional on gear. The paladin leads
every weight; its Balanced and Max survival leads (9% and 17% over the bear) rest on the block-value and
damage-reduction stack whose pricing waits on the user (-20261104-2). Open questions: those calls; the Balanced seal
(-20261206-2, Righteousness +70 at w 1); the paladin potion action (-20261105-1, decides no place now).
Pass 50 table: Bear, Paladin, Warrior, Warden at Max threat, 5272 / 5210 / 4877 / 3389; Balanced 4406 / 4023 / 3822 /
2310 (paladin first); Max survival 2713 / 2570 / 2470 / -200 (paladin first).

Pass 50 (3,000 iterations, seeds 1 and 2): the bear on its re-ranked Phase 0 sets (b7c5bcd2d, 4ad2f939d and the
weapon and idol re-ranks; equipment only). Bear old set -> new set, paired: Max threat 5304 / 5280 -> 5275 / 5270; the
whole loss is the rings (Watcher's and Tracker's Signets of Vigilance out by ruling; the round notes measure the rest
of the set level, and 10,000 iterations seeds 1-3 give -26 on average). TPS (Balanced) bear 2544 (was 2601), healing
needed 477 (was 589). The paladin is the one tank still not re-searched under standards 43 (its lists hold back
about 42 / 13 / 335 of summed ranked deltas, Max survival most), so the paladin's places are the provisional ones now.
Each bear preset wins its own weight: w 1/3 5275 / 4912 / 3750, w 1 3746 / 4040 / 3459, w 3 -841 / 1421 / 2583
(MT / Bal / MS, seed 1).

Pass 49 (3,000 iterations, seeds 1 and 2): warrior and Warden on re-ranked Phase 0 sets, paladin and bear not yet
re-searched under standards 43 (-20261206-1), so the bear / warrior places at Balanced and Max survival are provisional.
Pass 48: 5301 / 5224 / 4823 / 3409, 4491 / 3835 / 3658 / 2156, paladin 2787 / bear 2075 / warrior 1893 / -283.

Pass 46: paladin and bear 1,000 iterations seed 1 (bear Max survival pass 45), warrior and Warden pass 45's 3,000 seed 1
(identical to pass 41). Pass 45: 5267 / 5065 / 4823 / 3409, 4356 / 3841 / 3658 / 2156, 2745 / 2067 / 1893 / -283. Pass 44 (before the Dec 7
tuning): Bear, Warrior, Paladin, Warden at every weight, 5663 / 4823 / 4060 / 3409, 4082 / 3658 / 3290 / 2156,
2086 / 1893 / 1659 / -283.

Before that, paladin rows were pass 43's (seed 1), the rest pass 41's. Pass 41 is seed 1 only (TPS and DTPS identical to pass 40, so only health moved). Pass 40 (before 15 health a Stamina):
5541 / 4590 / 3864 / 3177, 3665 / 3207 / 2830 / 1777, warrior 978 / bear 856 / 717 / -1495.

Pass 35 (before the Dec 1 rulings): 5603 / 4720 / 3930 / 3413, 3775 / 3363 / 2952 / 1996, 1192 / 1047 / 899 / -1214.

Pass 34 (Phase 0, before the merge's fixes): 5603 / 4455 / 3913 / 3400, 3696 / 3058 / 2952 / 2024, 1079 / 1047 / 780 / -1401.

On the synthetic sets (pass 33) it was 4537 / 4097 / 3282 / 2606, 3342 / 3251 / 2863 / 1244 and paladin 1875, warrior
1617, bear 1301, Warden -2277. The history below is from the synthetic sets.

The Nov 13 Windfury rule (every landed main hand hit rolls the totem) gave the bear +328 / +260 / +129 (12% at Max
threat, TPS +163) and the Warden +88 / +61 at Max threat / Balanced; the paladin +38 at Balanced; the warrior nothing
(its rolling strikes already rolled; Shield Slam is a shield hit). Measured by building tankbench at b02b98c72 and
d4325b775 (PR #130's merge), same requests. The bear is now 5% behind the paladin at Max threat (was 14%). Max survival
was a tie within the error until the Nov 16 hotfix took Windfury Totem off the Shieldsworn Holy Strike (the game's fix,
so fair): two-seed means now warrior 1830 (1836.7 / 1822.3), paladin 1781 (1775.8 ± 14.0 / 1785.7 ± 14.0), the warrior
ahead by 49 (2.7%), outside the error. The paladin's open potion action (finding -20261105-1, +374 at Max survival in
pass 13) would still put the paladin first. Pass 29 (master 566067a39): warrior 1814.7 ± 12.2 against paladin 1778.0 ± 15.9 (seed 1), the lead down to 37 (2%) after Unbridled Wrath left Shield Slam and Revenge. Pass 32 (master 0404484fb): 1813.5 against 1778.0, unchanged by the stance Rage rule. Pass 33 (master 85691655a): the warrior threat batch cost the warrior 197 there, so the paladin leads, 1874.5 against 1617.0 (16%), with or without its open potion.

TPS (Balanced, Phase 0): bear 2600, paladin 2479, warrior 2193, Warden 1673. Healing needed (Balanced): warrior 389, paladin 387,
bear 585, Warden 598 (pass 46). Pass 47: paladin Balanced on Seal of Fury, TPS 2379, healing needed 320.

Pass 49: TPS (Balanced) bear 2601, paladin 2355, warrior 2188, Warden 1597; healing needed paladin 322, warrior 338, Warden 497, bear 589. Each preset wins its own weight except paladin Balanced: after 158e24386 the Max threat build (Righteousness) beats it at w 1 by 70 and wins 5 of 6 bosses (-20261206-2). Pass 46: each preset won its own weight. The paladin's Max survival build wins w 3 by 81 (-20261205-1 resolved by 1756f280c), and its Balanced preset is Max threat's request and gear with Seal of Fury (f370c4102, user ruling 2026-12-05: each preset keeps the seal that wins the most bosses; Fury wins 4 of 6). So the Max threat build scores +15.5 over the Balanced preset at w 1 (4490.5 against 4475.0, all of it Vaelastrasz), accepted by that ruling (-20261205-2 resolved). The bear's and the other specs' three builds are distinct. Every flask still wins
at its preset (pass 11).

## Why

- **Paladin first at Balanced and Max survival (pass 45):** Blizzard's Dec 4 class tuning, live Dec 7 (t/2438971,
  5f986aae7): Righteous Fury 80% threat (was 33%) lifts its TPS 22% (1862 -> 2267 at Balanced) despite Seal / Judgement
  of Fury and Holy Shield damage x0.82; Improved Righteous Fury 12% and Seal of Fury absorbing the whole hit cut DTPS 9%.
  Sourced; taken as real (the 0.82 is a Need to Verify for tank_mechanics). Leads the bear by 17% at Balanced and 34% at
  Max survival. The Anniversary logs (no paladin main tank) predate the tuning.
- **Bear (pass 45):** 6fe526031 cut Lacerate's threat to 1.5 hit / 2.3 ticks (was 10/3) and Primal Bite to 2.1, TPS -7 to
  -9%; Natural Reaction 2% dodge and Thick Hide's full Defense cut DTPS 5%. Still first at Max threat, by 1.5% since the paladin took Seal of Righteousness there (pass 46).
- **Warrior threat:** Forever's Revenge with Heroic Strike and Shield Slam, and since the main-hand Windfury rule
  Sunder Armor and Revenge rolling the totem (logged: standards 17). Sourced; taken as real.
- **Paladin survival:** it has about the warrior's armor, avoidance and block share, but takes much less damage. Every
  effect is checked against Forever's sources: block value ×1.6 from Shield Specialization and Steadfast, Templar's
  Bulwark, Improved Righteous Fury, Iron Creed and the Steadfast Libram. Three calls are left for the user (finding -2):
  - block value priced at 0.4 for a ×1.6 class;
  - Bulwark on a timer in a scored preset;
  - the Libram's +30 in game.
- **Warden:** last everywhere, a mail class with little block. A real class gap by user ruling (standards 40); not
  compensated. The full raid set narrowed it (healing needed about twice the others' mean, from up to 3.4×).
- **Bear threat (pass 33):** wowsims/forever's ThreatLog readings (EV-0034, EV-0037) put Lacerate at 10/3 of its damage and Primal Bite at 3x, both before the form's 2.15 (their rank 5 ticks read 10/3 x 2.15 a stack, so the stacking is right). Lacerate went 248 -> 825 TPS on Magmadar; the bear now out-threatens the warrior by 19%. Sourced; taken as real. The Anniversary logs give damage taken, not threat, so they neither confirm nor contradict it.
- **Bear at Max survival (pass 41):** the most Stamina of the four (Dire Bear Form, Heart of the Wild), so Blizzard's Dec 1
  15 health a Stamina gives it the most: 14987 health against the warrior's 13049 at Max survival, which now outweighs
  the warrior's lower DTPS (361 against 603) at w 3. Sourced (standards 41, 45); taken as real.
- **Bear:** most armor and health, no block. Since the Nov 13 Windfury rule its main hand specials roll the totem too,
  which is most of its +12% at Max threat (whether each bear ability counts as a main hand hit is tank_mechanics'). Third since the Natural flask cut, which took its Precision expertise and
  Stamina; the paladin, on Supreme Power at Max threat and Balanced, lost little.
- **Warden's drop:** besides the flask, Blizzard's Nov 10 tuning (Stormstrike 100% and 8 sec, Mental Dexterity 33/66/100%)
  cost it about 15% on Magmadar. That is real; the 2026-11-12 re-tune of its talents and APLs won back +20 / +13 / +342
at its three weights (most of it the Titans at Max survival).

## Unequal terms (open)

- The paladin never drinks its potion. `autocastOtherCooldowns` drinks no defensive potion in a tank score, and the
  paladin's requests have no explicit potion action as the other three tanks' do. Greater Stoneshield with the action
  gains +61 / +168 / +368 at the paladin's three weights (pass 12, on the new enchants; finding -20261105-1).
- Races: legal for every preset since 3ea8c0ecc (Warden Troll / Troll / Tauren; finding -20261105-2 resolved).
- Racial actives: the warrior's APLs name every racial (Blood Fury, Berserking, Elune's Light, Eureka!, and Stoneform
  from 20 s at Balanced and Max survival, 0f567e196 to dfd015925); the other three tanks rely on autocast, which fires
  the damage racials but never Stoneform (a survival cooldown) in a scoring run. So the paladin and Warden Dwarf race
  rows miss Stoneform, about +10 Balanced / +40 Max survival by the warrior's sweep (finding -20261124-1). No preset
  race moves: every preset is Undead, Night Elf or Tauren, and the warrior presets' new lines are Undead no-ops.
- The bear's Max survival race: Night Elf since fed0a3a8c (2026-12-08 ruling; +39.3 ± 2.5 over the Tauren on the Horde
  copy, paired over 40,000 fights), so all three bear presets are Night Elf; finding -20261207-1 resolved.
- Raid-only consumables: settled 2026-11-12 (user ruling, option a): no tank uses a raid-only stone, oil or elixir.
- Enchants and the bear's Max survival race: settled 2026-11-12 (findings -20261112-2, -3). Every preset carries the
  best legal Phase 1 enchant per slot for its own weight (10,000 iterations, seeds 1 and 2, paired): paladin +75 / +53 /
  +76 (Holy Power gloves, Voracity Agility, a spell power neck at Max threat and Balanced), Warden +20 / +28 / +87,
  warrior +21 / +9 / +14, bear Max survival +19 (gloves) and +21 (Tauren; superseded by the Night Elf, 2026-12-08).
- Checked and equal: the paladin has no Blessing of Wisdom (every other mana spec does), but Wisdom gains it nothing
  (-1 to -8, noise). Everything else matches: all four tanks have searched every slot of the full raid set
  (standards 40); the Warden's other mana consumables (Demonic Rune, Greater Intellect) are noise for the paladin.
  Since f1942793d the Warden's Elixir of Greater Intellect adds nothing under Arcane Brilliance (removing it: Balanced
  1234.2 both ways, seed 1); a dead slot, not an unequal term (consumables-20261125-2 owns the elixir picks).
- Rage from hits taken (5d35304c4, 2026-12-09, settled by the user's logs): every damage taken modifier of ours enters
  it (stance, Shield Wall, talents), before armor and the block, for the warrior and the bear alike, so each one's own
  damage reductions now cost it some Rage (warrior about -2% TPS, bear -0.2%). Spells, ticks and Physical specials give
  both rage tanks twice the Rage. A mana-using attacker gives 0.57 of it; standards 23 rules every bench boss gives the
  full amount. Open question: whether any of the six scoring bosses has a mana bar in Forever is not checked against a
  log; if one does, the warrior and bear lose Rage there that the paladin and Warden don't.

## Open questions

000. Gear under the no-budget rule (pass 48, standards 43 of 2026-12-06): all 15 tank lists predate it. The best
   unpicked items sum to about 1% at Balanced and Max threat but 173 / 231 / 58 / 197 at Max survival (paladin / bear /
   warrior / Warden), so the Max survival order may change after the re-search (finding -20261206-1).
00. The paladin presets after the Dec 7 re-tune (pass 47): Balanced shares Max threat's gear, only the seal differs; a
   Phase 0 gear re-search at w 1 under Seal of Fury may separate them (worker's open item). The potion action
   (-20261105-1) is still missing; it decides no place.
0. Gear after the Dec 1 rulings (pass 40): Iceblade Hacker, on every warrior and Warden preset, no longer feeds talent
   procs (warrior -42 / -111 / -188); the paladin Balanced's Crusader's Wrath pieces lost the Bulwark rolls (-64). Both
   picks want a re-search (tank_gear). Greater Fortitude is a dead slot beside Phalanx on all four tanks, equally. Since
   pass 41 Stamina is worth 15 health a point, so that re-search should re-weigh Stamina for every tank.

1. The paladin calls in finding -2 (user).
2. The paladin's TPS was about 18% under the others'. Since the flask cut it is second (1500, against the bear's 1425), so
   the question is mostly moot.
3. Answered 2026-11-12: the Warden was re-tuned for the Nov 10 shaman notes (talents, Searing / Fire Nova, Healing
   Stream at Max survival and Balanced); +37 / +50 / +356 since pass 9.
4. Answered 2026-11-12: enchants and the bear's Max survival race (findings -20261112-2, -3) fixed by the tank worker.

Answered:
- rotopt strips the tank's own debuffs through `tankscore.MakeTank` → `OwnDebuffs` (tools/rotopt/run.go:211), as tankbench does.
- The warrior is scored at queueDelay 0 on the bench and in the UI (88d044d).
- The DPS Report's Tanking data matches the requests' talents, races and scores (re-sim at 877bcec8c).
