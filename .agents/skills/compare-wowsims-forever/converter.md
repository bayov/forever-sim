# What the converter translates

`convert.py` (and `cmpsim`, `theirs/cmpsim/main.go.txt`) do all of these. Each one left out
gives a wrong result. A new class or rotation may need more of the same kind.

## Gear, enchants, stats

- **Synthetic gear.** Our items 990000 and up don't exist in theirs. `items.json` adds their
  stats (`cmpsim` and `cmpstats` load it); `cmpsim` registers what they do beyond stats: on-use
  trinkets 994202, 993016, 993117, 991018, 990015, 990115, 996032, 997022, 995034, 998015,
  998115, 992015, and the hunter, warrior, Enhancement, Feral and Retribution sets' 2 piece
  (1% attack speed; without it theirs ran 5 to 8 DPS low). A new synthetic effect goes in
  `cmpsim`.
- **Weapon DPS:** their Cat and Bear paw reads the item's `unroundedDps`, which `items.json` sets
  for our synthetic weapons (without it Feral is 164 DPS low).
- **Items theirs lacks** (Crystal Spiked Maul 20696, Rugged Mantle 227808, Knowledge of the
  Timbermaw 228190; 2026-12-01) go into `items.json` from ours, like the synthetic ones, and
  the converter prints `theirs lacks item`. Otherwise theirs drops the slot or cmpsim panics.
  A random suffix theirs lacks (ours' "of Shadow Wrath" 1851-1865, the synthetic "of Magic")
  becomes a synthetic item 970000 + slot with the suffix's flat stats added.
- **Percent stats on a real item.** Ours' `StatMeleeCrit` and `StatMeleeHit` are percents; theirs
  has ratings, so they go in at 14 crit and 10 hit rating a percent.
- **Set bonuses theirs doesn't register** go in as bonus stats (`SET_BONUS`), 1% hit as 10 hit
  rating: Grimstitch Armor, the Elemental set's The Spiritcaller's Storm, Manaflare, Demonheart
  Raiment, Raiments of Conviction (Shadow), Grovekeeper's Eclipse (Balance). Vestments of
  Conviction (Smite) gives 10 Spirit. Our synthetic priest sets name two pieces, so only the
  2 piece is live. **Only when the build wears a synthetic piece of that class's set**
  (`worn(lo, hi)`, ids 990000-999999 by class): requests wear real Phase 0 gear since
  77031b2e7, whose set bonuses theirs registers itself, and a stray 1% hit gave theirs 9.3 DPS on
  Elemental (2026-12-01). Every new `SET_BONUS` line checks the gear.
- **Improved Tracking:** with `--their-mob-type`, a hunter gets a prepull Track spell of that
  type (theirs needs it up, e26d635da4), so the talent counts on both sides.
- **Cooldowns:** `CD` names the on-use items' and spells' cooldowns, including real ones like
  Chained Essence of Eranikus (10455, 600 s); the converter stops on one it lacks.
- **Enchants:** ours keys Forever's spell ids, theirs enchant ids. Matched by effect id, else
  name and stats; `ENCH` holds hand picks. Theirs silently drops an unmapped enchant.
- **Stats:** their spell stats are `...Damage` where ours are `...Power`; their `SpellDamage` is
  our `SpellPower` plus our `SpellDamage`. `layers.py` and `align.py` compare them that way.
- **Races:** theirs spells Skyborne `RaceWindshaperSkyborne`. Ours keys every class's Eureka!
  as the rogue's 1259812, theirs each class's own (warrior 1259813, mage 1259817, warlock
  1259821, priest 1259823): `remap()` moves a rotation's 1259812 to the class's (2026-11-24;
  unmapped, theirs dropped the Gnome warlock's held Eureka! line and autocast it at the pull).
  The player's own `bonusStats` (a race override's) don't reach theirs: only `SET_BONUS` and
  `ALIGN` do. Stoneform is cast in neither (ours doesn't model it, theirs has it as a
  survival cooldown, which isn't autocast).
- **Their sheet leaves out talent crit applied per attack** (Cruelty, Weaponmaster's axe crit),
  so `layers.py` shows ours 5 to 10% crit higher on warriors. Compare crits per hit in
  `breakdown.py`.

## Consumables and buffs

- **Consumables:** our enum names to their item ids (`C`). A potion is their `resourcePotId`
  (mana or rage) or `offensivePotId`, and `OtherActionPotion` becomes
  `OtherActionResourcePotion` or `OtherActionOffensivePotion` to match. Theirs applies one
  explosive of a kind, so ours drops its filler (`--keep-filler` keeps it). Our Elixir of
  Greater Firepower on priests is Forever's Elixir of Holy Power (21546).
- **Stones:** theirs refuses a sharpening stone on a blunt weapon; a weightstone (same +8) goes
  in.
- **Buffs:** group buffs are on/off under the single-target names (`arcaneIntellect`,
  `markOfTheWild`, `powerWordFortitude`, `shadowProtection`). Ranked buffs are ints, 1 for the
  trainer rank and 2 for the book's (`strengthOfEarthTotem`, `graceOfAirTotem`,
  `greaterBlessingOfMight`, `greaterBlessingOfWisdom`); `battleShout` 1 is rank 6, 2 rank 7.
  Our raid Flametongue Totem is `flametongueTotem`. Mana Spring Totem is a party buff there.
  Their Battle Shout lands just after the pull's sheet, so `align.py` adds its 115 attack power.
  Our Improved Battle Shout and Gift of the Wild match their plain ones. Greater Blessing of
  Might and Wisdom don't: ours is rank 2's 133 attack power and 40 MP5, theirs rank 1's 112 and 36
  (standards 8a), so `align.py` adds attack power 21 and MP5 4 (the ALIGN line of most runs;
  warrior_arms, 2026-11-22).
- **Judgement of the Crusader:** theirs made it a TristateEffect (d09b43130c, 2026-11-20), with
  Improved as Libram of Fervor's 194. Ours gives 161 for Regular and Improved alike under Forever
  (`sim/core/debuffs.go:38-46`; our requests say Improved), so `convert.py` (:189-190) sends theirs
  `TristateEffectRegular`, or `TristateEffectMissing` when ours has none.
- **Natural flasks' zone:** theirs gives their zone bonus (crit, hit) only in its zones (616,
  16597, 16871; `consumables_natural_flasks.go`, since 824ed46039). Ours has only the
  `naturalFlaskZone` switch, so the converter sends `encounter.zoneId` 616 when it is on (the
  request's own `zoneId` if it has one). Without it theirs dropped the flask's 2% crit, 19 to 24
  DPS on every hunter (2026-12-22).
- **Sunder Armor:** both ramp the raid's copy to 5 stacks at 6 s, so ours keeps its ramp.
- **Raid damage taken:** theirs has none. `--no-raid-damage` turns ours off. For shamans their
  `shieldProcrate` is set to the same hits a minute, spending Lightning and Water Shield charges
  as ours does.

## Rotation

- **Summon Hawk's count:** our "fewer than 2 hawks" (`not(dotIsActive 1293527 tag 1 and tag 2)`)
  becomes their `hunterActiveHawks < 2`. Untranslated, theirs cast Summon Hawk on every cooldown
  it shares with Arcane Shot and Arcane Shot never (16.1 DPS on Beast Mastery, 2026-12-22).
- **Values theirs lacks:** `spellUsesRemaining` (also `<= k`) and `spellUsesLostByDelay` are
  rewritten from `remainingTime` with cooldowns in `CD`; `moveTime` and `inMeleeRange` from
  `unitDistance` and `unitMovementSpeed`. `autoTimeToNext` and `autoTimeSinceLast` take
  `MainHandAuto`, `OffHandAuto`, `RangedAuto` (`autoSwingTime` keeps `MainHand`).
- **A talent spell the build lacks:** ours reads a value naming it as false, theirs drops it
  from its `and`, making the `and` true. The converter turns such a value false (never ready) on
  their side for every rank of each talent our talent string leaves at 0
  (`ui/core/talents/trees/<class>.json`); `NOSPELLS=<id>,...` adds more. Before 2026-11-15 only
  `NOSPELLS` did, and `spellUsesRemaining(13750)>0` (Adrenaline Rush, 13877 Blade Flurry) on a
  build without it became `remainingTime>=15s`, true: Seal Fate Daggers ran theirs' 5-point
  Slice and Dice 3.2 times to ours' 1.2 and Cold Blood 0.3 to 1.0 (-30.4 DPS, now -13.7).
- **Vanish and Sweeping Strikes** are DPS cooldowns in theirs, so `autocastOtherCooldowns` would
  Vanish at the pull and Sweeping Strikes every 30 s (32 DPS on Arms). A never-true line names
  each.
- **Charge:** ours opens with it for 15 rage at any range; theirs moves in and needs 8 yd, so a
  rotation opening with it starts theirs at 20 yd. Their Charge also holds off-GCD items after
  the first GCD to 3 s (costs nothing measurable on Fury).
- **Totems:** ours asks by the buff on the shaman (`auraIsActive`) or, for a fire totem, as a DoT
  (`dotIsActive`). Theirs keys neither by the totem's spell, so the converter asks the
  element's slot (`totemRemainingTime`). Untranslated, theirs recasts Strength of Earth 50 times
  and goes OOM.
- **Off-GCD items:** theirs fires one only at the next GCD check, so a rotation using one in
  between (Thistle Tea at 10 energy) loses it there. Compare with care.
- **The next spell is picked before a hardcast completes** in theirs, so a line whose condition
  the ending cast changes reads the old state (untranslated: Fire 180 DPS from double
  Pyroblasts; extra Scorches, Arcane Blasts, Starfires on one Clearcasting). The converter adds
  `not spellIsCasting(X)` to such a line (`SELF_SPENT`) or counts the ending cast's stack
  (`STACKS`: one stack fewer needed, no refresh while casting). Ours' `spellInFlight` becomes
  `spellInFlight or spellIsCasting` for every class. A new class with a stacking or consumed buff
  in a condition needs the same.
- **Reaction time on auras:** ours sees a proc's aura and stacks a reaction time (200 ms) after
  they land in every `auraIsActive` and `auraNumStacks`; theirs only when the value sets
  `includeReactionTime`. The converter sets it on every aura the rotation never casts (since
  2026-12-07; Enhancement 0.7 DPS, the fifth Maelstrom Weapon stack). An aura the rotation puts up
  itself (a stance, Slice and Dice) shows at once in ours, so it gets no flag (since 2026-12-27;
  flagging those cost theirs up to 11 DPS on Subtlety). Stealth (1787) counts as cast when the rotation
  casts Vanish, which puts it up (since 2026-12-31; flagged, theirs lost the Stealth after Vanish, Subtlety's
  Ambush 1.00 casts to 0.61, 10.2 DPS). Theirs' random reaction and clip delays draw only with
  `reactionTimeMaxMs` and `channelClipDelayMaxMs`, which the converter leaves unset.
- **A channel and the wand:** their pass continues after a channel starts, so a wand line below it
  (Shoot has no GCD) fires and cancels the channel (Arcane 300, Shadow 330 DPS). Their wand line
  waits while Arcane Missiles, Evocation or any channel the rotation names is channeling.

## Spell ids and ranks

Theirs registers only some ranks; `remap()` moves ours.

- Rogue: Backstab VIII, Eviscerate VIII, Deadly Poison IV, Vanish rank 2, Mutilate's last rank,
  Berserking 20554.
- Hunter: top ranks only, the AQ books' (Aspect of the Hawk VII, Serpent Sting IX), so hunter
  runs use `ours_aq_cli` with our ids moved up (`OURS_AQ=0` runs ours on its own ranks; the
  difference is the AQ ranks' worth). Raptor Strike's queue is tag 3 in ours, tag 1 in theirs.
- Warrior: Whirlwind is cast as its main hand copy, tag 14 (untagged it never casts, about 100
  DPS on Fury). Charge has no rank. Berserking 20554.
- Shaman: Berserking 20554; every rank our rotations cast. Windfury Weapon's cooldown, which our Stormstrike line reads with `auraInternalCooldown` of 16362 (or another rank), is their 439431 (2026-12-20; unmapped, theirs cast Stormstrike off-cycle, 2.1 DPS). Their enchants keep stats in `unitStats.stats` since about 2026-12-19.
- Mage: Berserking 20554; only Frostfire Bolt's top rank, so a downranking line (about 1 DPS)
  never casts there.
- Warlock, priest, druid: every rank our rotations cast.
- Paladin: Holy Shock is keyed by its damage row (rank 4, 20930, is 25902).

## Class options

- **Hunter:** the quiver and pet speed enums, the Crocolisk spelling, and their Beast Mastery
  tree with Pathfinding and Improved Revive Pet swapped (5th and 6th).
- **Mage:** our armor enum to `defaultMageArmor`, staff imbue scrolls to `mhWeaponImbueId`
  277500 to 277502.
- **Warlock:** Spellstone and Firestone to `mhWeaponImbueId` 13603 and 13701, `sacrificedPet` to
  `sacrificedDemon`, 32 Soul Shards. Curse duty: their `curseOptions` names the warlock's own
  curse and turns its raid copy off. The converter sets `Elements` or `Recklessness` when our
  rotation casts that curse with the raid's copy off, else `NoCurse` (every raid curse on).
- **Priest:** our `shadowPriest` armor to their `dpsPriest` options. Ours doesn't count a DoT's
  hit roll in the hit columns, so `breakdown.py` shows misses on Shadow Word: Pain and Devouring
  Plague only in theirs. Compare ticks per cast instead.
- **Druid:** `balanceDruid` and `feralDruid` to their `balanceDruid` and `feralCatDruid`
  (Innervate's target, the cat's `prepullClearcasting`). Theirs never autocasts Innervate; ours
  does at low mana.
- **Paladin:** theirs plays the rotation only (seal and aura from it), so `retributionPaladin`
  carries empty options.

## Reading the results

- Row labels that differ (ours, theirs): Seal of Command hit 20947, 20424; its Judgement 20966,
  20968; theirs splits Seal of Righteousness and Seal of Command into the swing's and the stored
  copy (tags 1311704, 1311703); Shadow Oil 1382, 350026; Touch of the Grave 1260189, 1260198.
- Their idle pets (the warlock's four demons) have no average in their results: `run.py` and
  `breakdown.py` read it as 0. Theirs files a cast on the caster (a potion) under the caster's
  own target, so `breakdown.py` counts casts on every target.
- `breakdown.py`'s hit counts leave glances out, and it lists no parries: count those from the
  raw results.
- `align.py` prints the ALIGN line first on stdout (`head -1`) and the residual on stderr.
