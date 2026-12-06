# Spec assumptions: inventory for the dashboard's assumption scenarios

Step 1 ("Inventory") of [dashboard_next_round.md](dashboard_next_round.md), 2026-10-13. For each Level 60 preset, this lists the assumptions where Forever's real value is unknown or estimated and that move the preset's DPS by about 0.5% or more, or could change a ranking. Each one gets three settings (Low / Expected / High) for the dashboard's segmented control.

Sources, all read-only:
- The merged tree `/home/user/w-dash`, branch `dashdata` (head 7e06ebde6, all nine class branches). Every `file:line` below is in that tree.
- `notes.md` "Need to Verify", `forever-wiki/sim-status.md`, `shaman_audit.md`.
- `orchestration/rank_tuning.md`, `pet_buffs.md` and `standards.md` on this branch.
- The bodies of class PRs #1 to #9 (Priest, Warlock, Paladin, Warrior, Hunter, Mage, Shaman, Druid, Rogue).
- Code comments marked TODO, guess, assumed or placeholder.
- The web, for analogues: wowsims/sod's Maelstrom Weapon code and warcraft.wiki.gg's Season of Discovery rune page.

## Conventions

- **Page wording:** the report shows each assumption in plain words (a question-style label, one line on what's unknown, setting labels that say what each choice means). That wording lives in `tools/dps_report/assumptions_def.py` (rewritten 2026-10-14); the labels in this file are the inventory's working names, matched by key.
- **Groups:** each assumption names a topic (`group` in `assumptions_def.py`, like `swings` for Windfury Totem, extra attacks, Flurry and the swing timer, or the warrior's `rage`), and the definitions are ordered by topic. The page keeps a group together within its class: groups by their biggest row's DPS effect, then in file order (user request 2026-11-02). A new assumption takes its topic's group and goes next to it in the file.
- **Sim now** marks the setting the shipped presets use. Use it as the dashboard's default, so the default ranking matches the presets. "Expected" is our best guess for release; where it differs from Sim now, the entry says why.
- **Sensitivity:**
  - **PR**: measured by the class session and quoted from its PR, wiki or notes. The gear set is named when it isn't the final 1b set.
  - **est.**: my back-of-envelope estimate from damage shares and talent multipliers. No sim was run for this inventory. Step 3 replaces every est. with a measured delta.
  - Percentages are of the build's 180 s DPS on the final presets (Undead / Gnome / Night Elf / Orc as shipped).
- **High = Expected** means no evidence supports a third value; the dashboard can show two segments or a disabled third. These entries are listed in the summary at the end.
- **Knob:** the step 2 patch. These are dashboard-only patches in the local merged tree.
  - **Convention:** one helper in a new `sim/core/assumptions.go`, `core.Assume(key string, def float64) float64`. It parses the `DASH_ASSUME` environment variable once (`key=value,key=value`) and returns `def` when the key is absent.
  - **Precedent:** this follows the existing `DASH_NAMES` hook in `sim/core/environment.go:197`, and the rank tuning auditor's env-var hooks.
  - **Patch contents:** each patch replaces the constant at the listed line with `core.Assume("<key>", <constant>)`. A few need a second line or a branch, as noted.

## Summary

| Class | Assumptions | Keys |
|---|---|---|
| All classes | 7 | `wf_totem_offhand` (one value), `wf_totem_nodamage` (one value, 2026-11-02), `flurry_batch` (one value, 2026-11-02), `raid_hits`, `land_mine_swing` (one value, 2026-10-23), `natural_flask_zone` (2026-10-23), `bleed_tick_crit` (one value, resolved 2026-10-25) (`flat_bonus_inside_pct` settled 2026-10-16) |
| Priest | 2 | `priest_sf_tick_crit` and `priest_smite8_tuning` (one value each, resolved 2026-10-25) |
| Warlock | 6 | `lock_pet_scaling` and `lock_demon_melee` (one value each, resolved 2026-10-23), `lock_bod_coef` (one value, resolved 2026-10-25), `lock_incinerate_bonus` (one value, kept for reference), `lock_pet_crit` (one value), `lock_stone_with_oil` |
| Paladin | 3 | `pal_31plus_ranks` (one value, resolved 2026-10-25), `pal_soc_wf` (one value, Yes since 2026-12-01: wowsims/forever EV-0008's logs; No from 2026-11-17), `pal_soc_ppm` (`pal_2h_spec_holy` retired 2026-11-22: Blizzard's November 19 hotfix) |
| Warrior | 8 (+ shared) | `warr_exec_wf2` (two rolls by default since 2026-11-22: wowsims/forever's EV-0155 logs after push 114313), `warr_rage_k` (one value, flat, resolved 2026-10-25), `warr_uw_queued` (one value, 2026-11-02; every damaging ability but Whirlwind since push 114097, 2026-11-17; measured, and Shield Slam, Revenge and Shield Bash out, since 2026-11-22: wowsims/forever's EV-0148), `warr_rs_landed` (one value, user ruling 2026-11-04; measured 2026-11-22, EV-0138), `warr_rage_oh` (one value, 0.5: user ruling 2026-10-16), `warr_rend_ap` and `warr_dt_rage_k` (one value each, resolved 2026-10-25), `warr_dt_rage_mods` (one value: the stance's modifier since 2026-11-25, our Forever logs, orchestration/rage_taken_by_stance.md; None from 2026-10-23) (+ `wf_totem_offhand`, `land_mine_swing`, `natural_flask_zone`, `bleed_tick_crit` for Arms, `flurry_batch` for Fury); `warr_crit_rage` settled 2026-10-16 |
| Hunter | 7 (+ shared) | `hunter_pet_scaling` (one value, resolved 2026-10-23), `hunter_pet_speed` (one value, settled 2026-10-25), `hunter_cobra_damage`, `hunter_crit_per_agi` and `hunter_raptor_31plus` (one value each, resolved 2026-10-25), `hunter_tsa_hm_rank` (one value since 2026-10-28), `hunter_trap_ap` (one value, resolved 2026-10-23) (+ `wf_totem_offhand` for Survival, `land_mine_swing`, `natural_flask_zone`) |
| Mage | 5 | `mage_ice_lance_coef` (one value, 0.11, since 2026-11-22: wowsims/forever's logs), `mage_frostbolt10` and `mage_cone_of_cold` (one value each, resolved 2026-10-25), `mage_imbue_scrolls`, `mage_am_missile_barrage` (one value, 2026-10-27) |
| Shaman | 1 | `sham_mw_ppm` (one value since 2026-11-10: a stack on every landed melee hit, from our logs; `sham_ftt_stack` removed 2026-11-08, `sham_lb_31plus` and `sham_es7_tuning` retired 2026-11-03: the November 2 notes retune both spells) |
| Druid | 4 | `druid_ooc_rate` (one value, kept for reference; its rule checked against wowsims/forever 2026-10-23), `druid_rip_31plus`, `druid_wrath8_tuning` (one value, resolved 2026-10-25), `druid_predatory_discipline` (one value, added 2026-11-01) |
| Rogue | 0 (+ shared) | `wf_totem_offhand`, `land_mine_swing`, `natural_flask_zone`, `bleed_tick_crit` (Subtlety) |

That makes 53 assumptions in `assumptions_def.py` since round 70753 (2026-11-08: `level_partial_resist` and `sham_ftt_stack` removed as confirmed, user ruling; 2026-11-04: `warr_rs_landed` added as one value; 2026-11-03: `druid_rip_31plus`, `sham_lb_31plus` and `sham_es7_tuning` retired, the November 2 notes set those spells), none pending, 46 of them one-value reference rows (`mage_ice_lance_coef` collapsed to 0.11 by the user's ruling of 2026-11-22, wowsims/forever's EV-0171 logs; `flurry_batch`, `warr_uw_queued` and `wf_totem_nodamage` added as one value by the user's rulings of 2026-11-02, `mage_am_missile_barrage` collapsed to "No proc" by the user's ruling of 2026-10-27, `hunter_tsa_hm_rank` to rank 5 at 50 by the ruling of 2026-10-28). The user's rulings of 2026-10-25 collapsed 16 rows to one value: 14 to the sim's value (`priest_sf_tick_crit`, `priest_smite8_tuning`, `lock_bod_coef`, `pal_31plus_ranks`, `warr_rend_ap`, `hunter_cobra_damage`, `hunter_raptor_31plus`, `mage_frostbolt10`, `mage_cone_of_cold`, `sham_lb_31plus`, `sham_es7_tuning`, `bleed_tick_crit`, `warr_dt_rage_k`, `druid_wrath8_tuning`) and two to a new one the sim now uses (`warr_rage_k` flat, `hunter_crit_per_agi` Classic's at 60), and changed the settings of `hunter_tsa_hm_rank` (Trueshot Aura only) and `mage_ice_lance_coef` (Low 1/7); each section says why. The rows that still vary are `pal_soc_wf`, `pal_soc_ppm`, `mage_imbue_scrolls`, `raid_hits`, `natural_flask_zone`, `lock_stone_with_oil` and `druid_rip_31plus`. Earlier (2026-10-23: the six that were pending got their knobs on 2026-10-16; the alignment round with wowsims/forever resolved `lock_pet_scaling`, `lock_demon_melee`, `hunter_pet_scaling`, `hunter_trap_ap`, `pal_2h_spec_holy` and `warr_dt_rage_mods` to one value each, wired `mage_cone_of_cold`, and added `hunter_cobra_damage`, `natural_flask_zone` and the one-value `land_mine_swing`; see orchestration/alignment_round_2026-10-23.md) (PR #54 removed `pal_sor_sp_double`, `pal_sor_sp_speed` and `pal_consecration_coef`, and the assumptions audit, orchestration/assumptions_audit.md, removed `flat_bonus_inside_pct`, `druid_shred_flat` and `warr_crit_rage`, all settled 2026-10-16). The 2026-10-15 review removed `mage_ab_on_missiles`, `lock_decimation`, `oil_proc_damage` and `hunter_shot_ap_shares`, and added `pal_sor_sp_speed` (user rulings 2026-10-15). An assumption left with one value stays in the report as a reference row (user ruling 2026-10-15). The rogue has no material assumption of its own: the rank tuning audit found its spells Era-identical or client-tuned, and its open items are under 0.5% or client-sourced (see "Considered and left out"). Its two scenarios are the shared ones.

### The ones that matter most

1. **`mage_ice_lance_coef`.** Resolved 2026-11-22 to one value, 0.11 (wowsims/forever's EV-0171 logs, user ruling 2026-11-22; see its section). The history: Ice Lance's spell power coefficient is 0 in the client; Season of Discovery's client had 0 too, and its server gave the same spell 42.9%. The sim uses 42.9% and Frost and Frostfire cast Ice Lance on every Fingers of Frost charge (user ruling 2026-10-15, PR #21): Frost went from last among the mages to second. At half that, Frost lost 10.9% and Frostfire 7.3%; at the client's 0, where the better rotation never casts Ice Lance, Frost lost 19.1% and Frostfire 9.4% (assumption sims, 180 s, on the 2026-10-15 presets; −5.8 to −5.9% on the 2026-10-25 ones). Since 2026-10-25 (user ruling) the Low is The Burning Crusade's 1/7, wowsims/forever's value, and the 0 and half settings are gone.
2. **`lock_pet_scaling` + `lock_demon_melee`.** Both were Season of Discovery placeholders or 1.12 carry-overs. Resolved 2026-10-23 to one value each, wowsims/forever's measured shares and melee (see their sections; the numbers below are the old model's).
   - Without owner scaling, every warlock build loses about 4%; with the Succubus melee halved, another 4%; with both, 7% (PR).
   - Demonology leads the ranking (1109.8), and the other three builds sit just above Retribution (969 to 985 against 960 to 967). These decide that order.
3. **`lock_bod_coef`.** Bane of Doom's 4.0 coefficient is about 12% of every Shadow Bolt build's damage. At 2.0, every Shadow Bolt warlock loses 4.1% (PR), and Destruction and Affliction drop below the Retribution builds. Resolved 2026-10-25 to the client's 4.0 (the duration/15 rule; client 70532 still has it), one value.
4. **Seal of Righteousness and Consecration (settled 2026-10-16, PR #54).** Blizzard's 15 October beta notes fixed Seal of Righteousness "to gain almost twice as much benefit from Spell Damage than intended" and give Consecration 0.042. The sim counts the seal's spell power once (12% a hit with a two-hander, 7.65% with a one-hander) and Consecration at 4.2%, so `pal_sor_sp_double`, `pal_sor_sp_speed` and `pal_consecration_coef` left the report (see "Settled, not a scenario").
5. **`hunter_pet_speed` and `hunter_pet_scaling`** (`hunter_pet_scaling` resolved 2026-10-23).
   - Pet speed: the beta's fast pets hit as hard as a 2.0 sec pet. The presets treat that as a bug and use Classic's speed-scaled hit (user ruling 2026-10-15, PR #22); the beta's rule would add 6.1% to Beast Mastery and 3.2% to Marksmanship (assumption sims, 180 s).
   - Pet scaling: Season of Discovery's 22% scaling instead of the measured 10% would add 41 / 23 / 18 to Beast Mastery / Marksmanship / Survival (PR).

Close behind, until round 70753: `sham_lb_31plus` (−1.9% / +4.1% Elemental around the presets' ×1.12, assumption sims; one value, ×1.12, since 2026-10-25; retired 2026-11-03, the notes retune Lightning Bolt).

---

## All classes

| Key | Label | Builds | Sim now | Low | Expected | High | Sensitivity |
|---|---|---|---|---|---|---|---|
| `wf_totem_offhand` | Windfury Totem procs from off-hand hits | Fury (dual wield), all six rogue builds, Survival | no, main hand only (one value, user ruling 2026-10-16) | = Expected | main hand only | = Expected | none left (one value) |
| `land_mine_swing` | The Goblin Land Mine's cast resets the swing | every warrior, rogue, paladin and ranged hunter build (Enhancement and Survival dropped the Land Mine on 2026-10-23, standards 11: its reset cost them 7 to 9 DPS at 180 sec) | no since 2026-11-25: a throw keeps the swing (EV-0088, the user's ruling of 2026-11-25, replacing the ruling of 2026-10-23) | = Expected | yes | = Expected | none left (one value) |
| `wf_totem_nodamage` | A landed hit that deals no damage procs Windfury Totem | every warrior and rogue build | yes (one value, user ruling 2026-11-02) | = Expected | procs | = Expected | none left (one value; damage needed, wowsims/forever's rule: Arms −11.9, Subtlety −2.5 at 180 sec) |
| `flurry_batch` | Two white swings within 0.5 sec spend one Flurry charge | Fury, Fury two-hand, the four Enhancement builds | yes (one value, user ruling 2026-11-02) | = Expected | one charge in 0.5 sec | = Expected | none left (one value; one charge a swing, wowsims/forever's rule: Fury −11.4, Fury two-hand −3.4 at 180 sec) |
| `natural_flask_zone` | The fight is in a natural flask zone | every warrior, rogue and hunter build, Feral | yes (user decision 2026-10-23) | outside the zone | in the zone | = Expected | Low −3 to −6% (5k iterations, 180 s, old requests with the flask swapped in) |

### `land_mine_swing`: the Goblin Land Mine resets the swing (one value, added 2026-10-23)

- **Ruling (2026-10-23):** a single-value assumption. The user: "Goblin Land Mine resets swing: single-value assumption."
- **Replaced 2026-11-25** by the user's ruling of that day, adopting wowsims/forever's EV-0088: in 21 throws across five Forever logs (copper bombs, Iron Grenade, dynamite) the next swing kept its old schedule and swings landed inside the cast, never reset. Every explosive now keeps the swing timer under Forever (`SpellFlagKeepsSwingTimer` in `newBasicExplosiveSpellConfig`), and the Enhancement and Survival picks are due a re-check. The rest of this section is the history.
- **Sim from 2026-10-23 to 2026-11-25:** every explosive with a cast time reset the melee swing under Forever, like any cast with a cast time (wowsims/forever 4fb2849945, our 216d430cbf and c4ee6d3e9d). The sim gives the Land Mine a 1 sec cast, so the swing waits and restarts when it lands; the warrior, rogue and paladin rotations throw it just after a main hand swing.
- **Why uncertain:** client 70338's Land Mine (4100) is instant (cast time index 1), while Solid Dynamite (12419) takes 1000 ms. An instant mine would leave the swing alone (notes.md, explosives and the swing timer): the Survival golden lost 1.1 to 1.4% to the Land Mine's reset.
- **Settings:** Expected only, "resets the swing". **Knob:** none (one value).

### `wf_totem_nodamage`: a landed hit that deals no damage procs Windfury Totem (one value, added 2026-11-02)

- **Ruling (2026-11-02):** a single-value assumption, at Classic's behaviour.
- **Sim now:** any landed main-hand melee hit rolls the totem (`CreateExtraAttackAuraCommon` in sim/core/buffs.go checks `result.Landed()`), including Sunder Armor and the applications of Rend, Rupture and Garrote, which deal no damage.
- **Evidence:** Classic (2019) warrior testing lists Sunder Armor as proccing Windfury Totem (magey/classic-warrior issue 7; its wiki puts every single-target instant attack in, except Shield Slam and Shield Bash). A December 2019 Classic bug report has Sunder, Hamstring, Whirlwind and Bloodthirst briefly stop proccing it, reported as a bug. Rend's application wasn't tested there. wowsims/forever requires damage dealt, the default of their proc decoder, with a TODO to check it in game (`sim/core/buffs/drivers.go`); their own weapon-proc rule says a special that deals no damage, such as Sunder Armor, rolls a chance-on-hit proc. No Forever log either way.
- **Worth:** Arms 11.9 DPS (about 6.2 Rend applications and 0.9 Sunders a fight; the whole Arms gap in the warrior comparison), Subtlety 2.5 (Rupture and Garrote), others under 1.
- **Settings:** Expected only, "procs". **Knob:** none (one value).

### `flurry_batch`: two quick white swings spend one Flurry charge (one value, added 2026-11-02)

- **Ruling (2026-11-02):** a single-value assumption, found in the warrior comparison with wowsims/forever (2026-11-01).
- **Sim now:** Flurry's charge use has a 500 ms window for warriors and Enhancement shamans (`makeFlurryConsumptionTrigger` in sim/warrior/talents.go and sim/shaman/talents.go): a main-hand and an off-hand swing landing within 0.5 sec spend one charge, the Classic sims' rule. Since 2026-11-22 a warrior's Heroic Strike or Cleave spends a charge of its own a cast under Forever, landed or not, on one target or two, outside the window (wowsims/forever's EV-0138, 2026-11-16 after push 114115: 36 of 36 clean casts spent 1, a Cleave 26 ms after a white swing spent one of its own; user ruling 2026-11-22; test `TestForeverFlurrySpentByHeroicStrikeAndCleave`). It spent none under Forever from Blizzard's November 16 note until then.
- **Why uncertain:** no Forever log shows it. wowsims/forever spends a charge on every white swing, and one on a missed Heroic Strike or Cleave (0183e67d2f, no log cited). Their rule cost Fury 11.4 DPS and Fury two-hand 3.4 at 180 sec (20,000 iterations, the comparison's aligned requests). notes.md, Warrior, says what log settles it.
- **Settings:** Expected only, "one charge in 0.5 sec". **Knob:** none (one value).

### `natural_flask_zone`: the fight is in a natural flask zone (added 2026-10-23)

- **Builds:** the builds whose preset takes a natural flask: Fury, Fury two-hand, Arms, Arms vs Dragonkin (Precision or Aggression), the twelve rogue builds and Survival (Precision), Beast Mastery, Marksmanship, Lone Wolf and Feral (Aggression). The casters, Retribution and Enhancement keep the Flask of Supreme Power (b0f368e6ed), which no zone changes.
- **Sim now:** in the zone. The user decided the presets fight in Hyjal Summit or the Barrow Deeps (1bd41fea27: `Encounter.natural_flask_zone` on in every Level 60 encounter and in mksettings), where the natural flasks (1293740 to 1293743) add 5% hit, 4% crit, 5% expertise or 5% haste on top of 60 Stamina (f8557de17a, wowsims/forever's consumables_natural_flasks.go).
- **Settings:**
  - **Low, outside the zone.** The encounter's `naturalFlaskZone` off. The hunters and the cat take back the Flask of Distilled Wisdom they had before the zone (`NO_ZONE_FLASK` in `run_assumptions.py`); the warriors (Flask of the Titans before), rogues and Survival (none) keep the natural flask, whose 60 Stamina is worth as little as those.
  - **Expected, in the zone (Sim now, user decision 2026-10-23).**
- **Sensitivity (5,000 iterations, seed 1, 180 s, on the pre-round requests with the natural flask and zone put in):** Fury 1060.7 → 994.2 (−6.3%), Arms 952.6 → 920.3 (−3.4%), Combat Swords 761.4 → 733.7 (−3.6%), Beast Mastery 1136.4 → 1099.9 (−3.2%), Survival 1048.9 → 996.1 (−5.0%), Feral 805.2 → 781.9 (−2.9%). Remeasure on the regenerated requests.
- **Knob:** the request edit `no_flask_zone` in `run_assumptions.py`.

### `wf_totem_offhand`: Windfury Totem procs from off-hand hits

- **Ruling (2026-10-16):** main hand only, kept as a one-value row. Client 70425 edited the totem's description to "Each main hand hit has a 20% chance", and the user ruled: "Main hand only, and keep as assumption with only 1 value". `sim/core/buffs.go` (`WindfuryTotemBuffAura`) now uses `ProcMaskMeleeMH` under Forever too. The history below is kept for reference.

- **Builds:** Fury (dual wield), all six rogue builds, Survival. These are the dual wielders in a Windfury Totem group (`tools/rotopt/mksettings/spec_warrior.go:12`, `spec_rogue60.go:16`, `spec_hunter.go:38`). Two-hand Fury, Arms and Retribution have no off hand.
- **Sim now:** yes. Under Forever the totem's proc mask is `ProcMaskMelee`. `sim/core/buffs.go:1893-1896` (`WindfuryTotemBuffAura`).
- **Source:**
  - The Forever client (70291, 70338) makes the totem a party aura with ProcTypeMask 0x14 and nothing tying it to a weapon.
  - The user expects off-hand procs (notes.md, 2026-10-10).
  - Era put an enchant on the main hand, so only main-hand hits procced it.
- **Why uncertain:** the proc rules are server side and no log has checked them. The totem needs level 32, beyond the beta's cap.
- **Settings:**
  - **Low, "main hand only".** Era's behaviour, and the sim's own Classic ruleset.
  - **Expected, "any melee hit" (Sim now).** The client's party aura has no weapon condition, and the user expects it.
  - **High:** = Expected.
- **Sensitivity (est., at Low):** with the settled 1.5 sec ICD, off-hand hits add proc chances between main-hand swings.
  - About a third of the totem's procs on a dual wielder come from off-hand events.
  - The totem is worth about 45 DPS to a rogue (+24 over Grace of Air, PR), so main hand only costs rogues and dual-wield Fury about 2 to 3%, and Survival about 1.5%.
- **Knob:** `sim/core/buffs.go:1894-1896`, set `procMask = ProcMaskMelee` only when the key is 1.

---

## Priest

| Key | Label | Builds | Sim now | Low | Expected | High | Sensitivity |
|---|---|---|---|---|---|---|---|
| `priest_sf_tick_crit` | Shadowform's 200% crit on ticks | Shadow, Shadow + Holy | 200% on SW:P, Mind Flay, DP ticks (one value, resolved 2026-10-25) | = Expected | 200% | = Expected | none left (one value; Low 150% last measured −3.7 to −3.8%) |
| `priest_smite8_tuning` | Smite VIII 31+ tuning | Smite | ×1.09 (one value, resolved 2026-10-25) | = Expected | ×1.09 | = Expected | none left (one value; ×1.00 / ×1.18 last measured −1.1% / +1.1%) |

### `priest_sf_tick_crit`: Shadowform's double crit bonus on ticks (resolved 2026-10-25, one value)

- **Resolved 2026-10-25 (one value, user ruling 2026-10-25):** 200% on the ticks, the sim's value. Shadowform's client class mask lists Shadow Word: Pain, Mind Flay and Devouring Plague, and wowsims/forever reads the same client mask, so nothing is left for the 150% Low (last measured −3.7 to −3.8% on both builds, 180 s). The knob `priest_sf_tick_crit` stays in patch 0004 so a setting can come back without a rebase. The history below is kept for reference.

- **Builds:** Shadow, Shadow + Holy.
- **Sim now:** Shadowform adds +100% crit bonus (crits deal 200%) to Shadow Word: Pain, Mind Blast, Mind Flay and Devouring Plague. Their ticks crit under Forever, so the ticks get 200% crits. `sim/priest/talents.go:346-348` (the mask) and `:361-362`. The periodic crit rule is `sim/core/ruleset.go:15-16`.
- **Source:** Shadowform's client class mask covers the three periodic spells. That only matters if ticks crit, which the beta settled for Flame Shock (shaman PR #7, "Periodic crits: confirmed in the beta logs"). Forever's Inner Focus tooltip ("a non-periodic spell") agrees.
- **Why uncertain:** no priest log at level 30 shows a Shadow Word: Pain or Mind Flay tick crit, or its size (notes.md, Priest).
- **Settings:**
  - **Low, 150% on ticks.** The double bonus reaches only Mind Blast, the server treating it as a direct-damage modifier, as most crit-damage auras were in 1.12.
  - **Expected, 200% (Sim now).** The client's mask names the periodic spells; WotLK's Shadowform also let these periodic spells crit for double.
  - **High:** = Expected.
  - "Ticks never crit" is not offered: the beta showed periodic crits.
- **Sensitivity (est., at Low):** ticks are about 69% of Shadow's damage (Mind Flay 44%, Shadow Word: Pain 20%, Devouring Plague 5%; rank tuning audit), with about 10% crit. Halving their crit bonus costs about 0.69 × 0.10 × 0.5, about −3.5%; call it −3%, since Shadow Weaving and the other multipliers stay.
- **Knob:** `sim/priest/talents.go:361`. Give the periodic spells `CritDamageBonus += Assume(...)` (0.5 or 1) and keep Mind Blast at 1. That needs a split of `critSpell` into direct and periodic.

### `priest_smite8_tuning`: Smite VIII looks partly untuned (resolved 2026-10-25, one value)

- **Resolved 2026-10-25 (one value, user ruling 2026-10-25):** ×1.09, the sim's value; the client's ×1.00 and the full ×1.18 (last measured −1.1% / +1.1%) are dropped. The knob `priest_smite8_tuning` stays in patch 0004. The history below is kept for reference.

- **Builds:** Smite.
- **Sim now:** rank 8's base damage ×1.09 (`SmiteRank8DamageScale`, applied in `SmiteBaseDamageAt`, `sim/priest/smite.go`; user ruling 2026-10-15, PR #21). The client's rank 8 is 166.62 to 186.38 base.
- **Source:** client 1.60.1.70338.
- **Why uncertain:** Smite's ratio to Era is 0.51 at rank 4 (level 30) but 0.42 / 0.41 / 0.43 at ranks 6 to 8. Build 70291 retuned ranks 1 to 4 and no 31+ rank (rank tuning audit).
- **Settings:**
  - **Low, ×1.00.** The client as is: no 31+ rank has changed in 16 beta builds.
  - **Expected, ×1.09 (Sim now, user ruling 2026-10-15).** Halfway. Blizzard's level-curve passes have moved the top playable rank 0 to 12%, so a partial retune before release is likely but its size is not known.
  - **High, ×1.18.** Held at rank 4's 0.51 ratio to Era.
- **Sensitivity (assumption sims, 180 s, against the ×1.09 default):** Low −0.9%, High +0.9%.
- **Knob:** `core.Assume("priest_smite8_tuning", SmiteRank8DamageScale)` in `SmiteBaseDamageAt` (patch 0004); the setting is the whole multiplier on the client value.

---

## Warlock

| Key | Label | Builds | Sim now | Low | Expected | High | Sensitivity |
|---|---|---|---|---|---|---|---|
| `lock_pet_scaling` | Demon scaling from the warlock | all four | measured shares (one value, resolved 2026-10-23) | = Expected | measured | = Expected | none left (one value) |
| `lock_demon_melee` | Succubus melee damage | all four | measured, 66–103 (one value, resolved 2026-10-23) | = Expected | measured | = Expected | none left (one value) |
| `lock_bod_coef` | Bane of Doom coefficient | Demo, Destro, Aff | 4.0 (one value, resolved 2026-10-25) | = Expected | 4.0 | = Expected | none left (one value; 2.0 last measured −4.1 to −4.5%) |
| `lock_incinerate_bonus` | Incinerate's 25% with Immolate | Destruction Fire | whole hit | = Expected | whole hit | = Expected | one value, kept for reference |

### `lock_pet_scaling`: Warlock Pet Scaling coefficients (resolved 2026-10-23, one value)

- **Resolved 2026-10-23 (one value):** the sim takes wowsims/forever's measured shares (our a3eab2e207): 0.17 attack power and 0.10 spell damage a point of the warlock's spell damage, its spell hit whole and 8/17 of it as melee hit, 7.5 health a point of Stamina, 35% of its armor, MP5 from Intellect. Evidence: c3d9ea9516 (the level 30 tooltip "Increases your pet's Attack Power by 5 and Spell Damage by 3", and a Sayaad logged with 3 Spell Damage at the warlock's 30 and 9 at about 96, its Lash of Pain 17.28 = 16 + 0.429 × 3), 9ce48b6aba (the hit ratio, a Blizzard reply on forever-bugs #394), 19922b122e and 7097a63bc9 (health and armor), f5b2f7ef33 (MP5, level 30 pet panes). The Low setting (half of SoD) had no source left; the row stays as a one-value reference row and its knob is out of patch 0004. The Season of Discovery history below is kept for reference.

- **Builds:** Demonology, Destruction, Affliction, Destruction Fire (the Succubus is out for every build).
- **Sim now:** the demon gets:
  - 0.5 attack power and 0.25 spell damage per point of the warlock's highest-school spell power;
  - 100% of the warlock's spell hit as spell hit and 80% as melee hit;
  - no crit, Stamina or Intellect.
  
  `sim/warlock/pet.go:216-227` (values at `:222`, `:223`, `:225`).
- **Source:**
  - Blizzard's warlock deep dive (2026-10-07: "pets now scale from their summoner's stats") and the client's Warlock Pet Scaling aura 416189, every amount 0 (server side).
  - The numbers are Season of Discovery's: the 2024-12-04 hotfix for hit, and a 2024-01-06 player test for AP and spell damage (the tester was unsure of the spell damage). Details in `orchestration/pet_buffs.md` section 5.
- **Why uncertain:** no Forever measurement exists; the beta's 09-17 known issues say the sheet doesn't show the coefficient. PR #2 calls the demon "the least sourced input of any spec".
- **Settings:**
  - **Low, half of SoD.** Half of each Season of Discovery share (0.25 attack power and 0.125 spell damage a point of spell power, half the hit), if Forever toned the inherited shares down.
  - **Expected, SoD (Sim now).** Forever carried Season of Discovery's aura 416189 unchanged, so Season of Discovery's server values are the closest analogue.
  - **High:** = Expected. "Nothing" and "SoD plus the warlock's spell crit" were dropped (user ruling 2026-10-15).
- **Sensitivity (assumption sims, 180 s):** half of SoD gives Demonology −2.16%, Destruction −1.87%, Affliction −1.84%, Destruction Fire −1.87%. The dropped settings last measured −3.7 to −4.3% (nothing) and +2.1 to +2.4% (SoD plus crit) at 180 s.
- **Knob:** `sim/warlock/pet.go`, each inherited field scaled by `Assume("lock_pet_scaling", 1)` (0.5 for Low).

### `lock_demon_melee`: the Succubus's melee damage (resolved 2026-10-23, one value)

- **Resolved 2026-10-23 (one value):** the Succubus swings for 66 to 103 at 60 every 2.0 sec on its own fixed 186 attack power (our a3eab2e207). Evidence: wowsims/forever b207517048 read the Sayaad's weapon off naked-warlock sheets at levels 20 and 30, 12.05 and 17.1 dps, 0.704 and 0.692 of the level's creature auto attack dps (0.698 used), ±22.8% and ±20.7% around the average (±21.5% used), and its own attack power 66 at 20 and 96 at 30 (3 × level + 6). Not read at 60 yet. The 1.12 history below is kept for reference; the knob is out of patch 0004.

- **Builds:** all four (the Succubus is out in each).
- **Sim now:** 1.12's level 60 base melee, 95 to 131 every 2.0 sec. `sim/warlock/succubus.go:93-95`.
- **Source:** 1.12 creature data. Forever halved the demons' spells in the client (Lash of Pain 50, 1.12 99; Firebolt 43 to 48, 1.12 85 to 96), but melee is server side.
- **Why uncertain:** nothing gives Forever's demon melee (client 70338 DB2, wow.gg's Demonology guide, ForeverChanges; notes.md). If Blizzard halved the melee along with the spells to make room for the new scaling, the Succubus is over-valued. The sim's Succubus also beats the Imp by 55 to 60 DPS, where 1.12 had them closer.
- **Settings:**
  - **Low, halved (47.5 to 65.5).** Matches the client's halving of every demon spell.
  - **Expected, 1.12 (Sim now).** No source shows a change, and server creature data usually carries over.
  - **High:** = Expected.
- **Sensitivity (PR, first set):** Low gives Demonology −43 (−4.0%) and the other builds −38 to −39 (−3.9 to −4.0%). Combined with no owner scaling: −76 / −62 to −63 (−7.0%, −6.4%).
- **Knob:** `sim/warlock/succubus.go:93-94`, `BaseDamageMin/Max *= Assume("lock_demon_melee", 1)`.

### `lock_bod_coef`: Bane of Doom's spell power coefficient (resolved 2026-10-25, one value)

- **Resolved 2026-10-25 (one value, user ruling 2026-10-25):** 4.0, the client's value: client 70532's spell 603 still has 4.0, exactly duration / 15 sec, so the 2.0 Low (last measured −4.1 to −4.5%) is dropped. The knob `lock_bod_coef` stays in patch 0004. The history below is kept for reference.

- **Builds:** Demonology, Destruction, Affliction (Destruction Fire doesn't cast it).
- **Sim now:** 1742 Shadow plus 4.0 × spell power after 60 sec. `sim/warlock/curses.go:290` (coefficient) and `:292` (base).
- **Source:** client spell 603, Forever's own value (Era's client is 1.0).
- **Why uncertain:** it hasn't changed in any of the 16 beta builds, and the spell is learned at 60, so no player has cast it. Forever's other DoTs got 1.2 to 1.6× their Era coefficients; this one got 4×. The rank tuning audit rates it "Unclear (Forever design, untested)".
- **Settings:**
  - **Low, 2.0.** The rank tuning auditor's test value, half the client's. 1.0 (Era's client) is the extreme: −6.1%.
  - **Expected, 4.0 (Sim now).** The client value, and exactly Blizzard's DoT rule of duration / 15 sec (60 / 15).
  - **High:** = Expected.
- **Sensitivity (PR, rank tuning audit):** Low −4.1% on every Shadow Bolt build (Demonology 1087 → 1043, Destruction 985 → 945, Affliction 976 → 935). That puts Destruction and Affliction below Retribution twist and sub Holy.
- **Knob:** `sim/warlock/curses.go:290`, `BonusCoefficient: core.Assume("lock_bod_coef", 4)`.

### `lock_incinerate_bonus`: what Incinerate's 25% with Immolate covers

- **Builds:** Destruction Fire (Incinerate is its filler, about 52 casts a fight).
- **Sim now:** with the warlock's Immolate up, the whole hit (base and spell power) does 25% more. `sim/warlock/incinerate.go:39-46`.
- **Source:** the tooltip; the client's second effect is a script holding 25.
- **Why uncertain:** the script's meaning is server side, and Incinerate is a level 40 talent, beyond the beta cap (notes.md).
- **Settings:**
  - **Expected, whole hit (Sim now).** The tooltip reads "25% increased damage", and the client stores a percent. The only value, kept in the report as a reference row (user ruling 2026-10-15).
  - "25% of the base damage only" (WotLK's reading) was dropped; its last assumption sim gave −6.19% on the Fire build at 180 s.
- **Knob:** `sim/warlock/incinerate.go:43-46`. For Low, compute a separate flat add of `0.25 * rolled base` instead of the multiplier.

---

## Paladin

| Key | Label | Builds | Sim now | Low | Expected | High | Sensitivity |
|---|---|---|---|---|---|---|---|
| `pal_31plus_ranks` | Holy Strike and Consecration 31+ ranks | twist, sub Holy, Shock | client (one value, resolved 2026-10-25) | = Expected | client | = Expected | none left (one value; the ≤30 trend last measured −1.0 to −1.5%) |
| `pal_unsealed_wrath` | How Unsealed Wrath's stored seals fire | twist, sub Holy, sub Holy vs Undead | the hotfix data read literally (one value, 2026-11-01) | = Expected | literal | = Expected | not measured (one value) |

Retribution was also affected by `flat_bonus_inside_pct`, settled 2026-10-16 (Holy Strike; +3.6 to +4.2% at its Low, assumption sims). `pal_soc_wf` (Seal of Command and its Unsealed Wrath copies procing Windfury Totem, Twist of Light's Echo of Command before the October 30 hotfix) and `pal_soc_ppm` are rows too (see `pal_soc_ppm` below). Patch 0004's `pal_soc_wf` knob did nothing from 2026-10-16 to 2026-10-23 (the check in `CreateExtraAttackAuraCommon` had been lost in a rebase); it was back, and its Low measured −12.8 (−1.4%) on the old twist request (3,000 iterations, seed 1, 180 s). Since the Nov 13 hotfixes the seal proc never rolls the totem in the code (`SpellFlagNoWindfuryTotem`, sim/paladin/soc.go), so the knob did nothing again; on 2026-11-17 the row became one value, No, and the knob left patch 0004.

### `pal_2h_spec_holy`: Two-Handed Weapon Specialization on Holy damage (resolved 2026-10-23, one value; widened 2026-11-03; narrowed 2026-11-15; retired 2026-11-22)

- **Retired 2026-11-22 (standards 41):** Blizzard's November 19 hotfix (us.forums.blizzard.com/en/wow/t/2403040 post 13) says "Two-Handed Weapon Specialization now correctly increases all Holy Damage you deal while a two-handed weapon is equipped", which overrides the 2026-11-15 ruling (from logs before the fix). The sim puts the Holy part on the Holy school and takes it off the spells' own multipliers (`sim/paladin/talents.go` `applyWeaponSpecialization`, audit finding mechanics-20261120-1). The assumption leaves `assumptions_def.py`, and so does `pal_judge_weapon_spec`, which the same hotfix answers (every judgement takes it). 180s, 20k iterations, seed 1: Ret twist 1021.4 -> 1026.3, sub Holy 1009.1 -> 1014.1, Ret Shock 1007.8 -> 1017.1. The history below is kept for reference.

- **2026-11-15 user ruling:** adopt wowsims/forever's log-backed rule (their fca3d825d9, PR #1009, and 61607b27d7, PR #982; their `docs/evidence/EV-0064` and `EV-0022`). Under Forever the Holy part follows the defense type, not the school: the Holy hits that roll on melee defense take it (Seal of Righteousness, Seal of Command and Seal of Fury hits, Holy Strike, Judgement of Command: 1.062, n = 109, 2026-11-13), and so does Consecration, the one magic-defense exception. The judgements that roll on ranged defense since the November 11 hotfix take none (Judgement of Righteousness 1.003, n = 93, after; 1.050, n = 192, while it was melee; Judgement of Fury by the same rule), nor do Hammer of Wrath (0.991, n = 77), Exorcism, Retribution Aura and Holy Forgefire; Holy Wrath and Holy Shock, unmeasured, follow the rule. Physical stays school-wide; threat and Era unchanged. Sim: `applyWeaponSpecialization` in `sim/paladin/talents.go` no longer touches the Holy school; `getWeaponSpecializationModifier` is on the spells (`sor.go`, `soc.go`, `seal_of_fury.go`, `holy_strike.go`) and `consecration.go` takes it under Forever; test `TestTwoHandedSpecializationHolyReach`. A second ruling the same day makes our Judgement of Command a melee special on the main hand's table again, as the client's SpellCategories and theirs have it (Righteousness and Fury stay ranged).

- **Hotfix 113542 (2026-11-03, cited 2026-11-04):** the launch realms' hotfix sets spell 20111 effect 0's school mask to Physical and Holy (was Physical) and its tooltip to "Physical and Holy damage", so the value below is no longer notes-only; nothing in the sim moves.

- **Round 70753 (2026-11-03):** the November 2 development notes make Two-Handed Weapon Specialization raise all Holy damage with a two-handed weapon, so Exorcism, Consecration, Holy Shock, Holy Wrath and Hammer of Wrath join the seals, judgements and Holy Strike. Client 70753 still has spell 20111 as Physical only; the sim takes the notes' value (standards 37, a notes-only value in `orchestration/round_70753/paladin.md`). The row's one value now reads "All Holy damage".

- **Resolved 2026-10-23 (one value):** wowsims/forever d35afca4da states that in game One- and Two-Handed Weapon Specialization "also raise Seal and Judgement of Righteousness, Seal and Judgement of Fury and Holy Strike: all Holy, all melee defense", and the magic-defense Holy spells (Exorcism, Consecration, Holy Wrath) stay out. Our 9b7228699b follows it for Judgement of Righteousness. That is the sim's Expected, so the client-mask Low is dropped and its knob is out of patch 0004. The history below is kept for reference.

- **Builds:** all three (the synthetic axe is a two-hander, 3/3 in every build).
- **Sim now:** 2 / 4 / 6% on white hits, Holy Strike, the Seal of Righteousness and Seal of Command procs, and Judgement of Command. `sim/paladin/talents.go:228-233`, used as `DamageMultiplier` in `sor.go` and `soc.go`.
- **Source:** the Era sim's choice. Client 20111 is aura 79 misc 1 (Physical), the same as Era.
- **Why uncertain:** the client mask says Physical, which would leave out the Holy seal damage; the Era sim applies it because the seals roll as melee (PR #3, "open assumption").
- **Settings (until 2026-10-23):**
  - **Low, Physical only.** The client mask taken at its word.
  - **Expected, yes (Sim now).** The Era servers' behaviour on the identical aura, as the Era sim models it.
  - **High:** = Expected.
- **Sensitivity (PR):** Low gave twist about −11 (−1.1%). Sub Holy is similar; Shock was not measured.
- **Knob:** none (one value).

- **2026-11-01, the October 30 hotfix:** the tooltip of 20111 now reads "Increases the physical damage you deal by 6%, and reduces all threat you generate by 20% while a two-handed melee weapon is equipped" (1.60.1.70707+hf). Its damage effect is the row it was (effect 0, aura 79 misc 1), and only a threat effect was added, so the in-game finding above still describes it; the one value stands. The threat cut is in the sim (`applyWeaponSpecialization`).

### `pal_unsealed_wrath`: how Unsealed Wrath's stored seals fire (added 2026-11-01, one value)

- **Builds:** the twisting presets (Level 60, sub Holy, their duty copies, sub Holy vs Undead).
- **Sim now:** `sim/paladin/unsealed_wrath.go`. A landed white swing (extra attacks included) under a seal with an Echo stores a copy of it: a stack more, up to 3, and 15 sec again. A landed white swing under a seal first spends every other Echo's stacks, one roll of the stored seal's own chance a stack, with the rank that stored the last copy. Seal of Righteousness's chance is every swing; Seal of Command's is its 7 procs a minute on the main hand's speed (`pal_soc_ppm`), and its 1 sec proc cooldown neither stops nor starts the rolls. Holy Strike and the other abilities store and spend nothing; a miss, dodge or parry neither; a swing with no seal up spends nothing. Seal of the Crusader and Seal of Wisdom have no Echo, so they store nothing (and spend the others). The 20% seal cost cut is gone.
- **Source:** the launch realms' hotfix rows for build 70707 (wago.tools hotfixes, region 91; `tools/sources/hotfixes.py`, the cached 1.60.1.70707+hf). Unsealed Wrath (1310735): "Your melee attacks store a copy of your active Seal for 15 sec, stacking up to 3 times. Landing an attack with a different Seal consumes all stacks, giving the stored Seal its normal chance to activate once per stack." It keeps Twist of Light's one aura options row, 100% on done melee auto attacks (proc type 4), and its cost effect at 0. The Echoes of Command (1311703), Righteousness (1311704), Fury (1311701) and Justice (1311705) went to 15 sec (duration index 8), CumulativeAura 3, no charges and no proc flags: "Empowers your next melee attack without Seal of Command active with $s3 instances of Seal of Command" ($s3 = 1). foreverchanges.pro's calculator has the same text.
- **Why uncertain:** the server's script does the work and no log has shown it. The tooltip says "melee attacks", the proc row says auto attacks; the Echo says "without Seal of Command active", the talent "with a different Seal"; neither says whether Seal of Command's proc cooldown holds between the stacks.
- **Settings:** one value, the reading above (each choice is the proc row's or the talent tooltip's). The twist rotations are built on it (`tools/rotopt/paladin_ret.go`: the seal's copies build to `twistStacks`, the other seal goes up for the swing that spends them).
- **Knob:** none.

### `pal_31plus_ranks`: Holy Strike's flat part and Consecration's 31+ ranks (resolved 2026-10-25, one value)

- **Resolved 2026-10-25 (one value, user ruling 2026-10-25):** the client's ranks, the sim's value; the ≤30-trend Low (last measured −1.0 to −1.5%) is dropped. The knobs `pal_hs_flat31` and `pal_cons31` stay in patch 0004. The history below is kept for reference.

- **Builds:** all three.
- **Sim now:** client values: Holy Strike rank 8 flat 93 (+3.2 a level), Consecration rank 5 312. `sim/paladin/holy_strike.go:48-51` and `sim/paladin/consecration.go:27-30`.
- **Source:** client 1.60.1.70338 and wowhead Forever.
- **Why uncertain** (rank tuning audit):
  - Holy Strike's flat part grows 0.1 to 0.3 a level up to 30, then 1.0 to 3.2 a level, a jump right past the beta cap.
  - Consecration goes from 0.67× Era at 30 to 0.81× at 60, with Era mana costs.
  - Both look stale-shaped, generous at 60.
- **Settings:**
  - **Low, held to the ≤30 trend.** Holy Strike flat ×0.52, Consecration 31+ ranks ×0.82.
  - **Expected, client (Sim now).** No 31+ rank changed in any beta build; Blizzard's later passes typically moved the top rank only 0 to 3%.
  - **High:** = Expected.
- **Sensitivity (PR):** Low gives −1.2% on every build (twist 962 → 951, sub Holy 957 → 946, Shock 936 → 925 on the audit's set), split −0.4% Holy Strike and −0.8% Consecration.
- **Knob:** scale `holy` and `scale` for ranks 5 to 8 (`holy_strike.go`) and Consecration's `baseTick` / `extraTick` for ranks 3 to 5 (`consecration.go`; since 2026-10-23 the extra goes to four enemies, 9b7228699b) by the key (patch 0004, `pal_hs_flat31` and `pal_cons31`).

---

## Warrior

| Key | Label | Builds | Sim now | Low | Expected | High | Sensitivity |
|---|---|---|---|---|---|---|---|
| `warr_rage_k` | How normalised Rage grows with level | Fury, Fury two-hand, Arms, Arms vs Dragonkin | flat k (×1 at 60) (one value, resolved 2026-10-25, standards 21) | = Expected | flat | = Expected | none left (one value; the warrior goldens lost 5.2 to 9.1% going from the midpoint to flat) |
| `warr_uw_queued` | A queued Heroic Strike or Cleave procs Unbridled Wrath, and since push 114097 every landed damaging melee ability but Whirlwind | all four | yes (one value, user ruling 2026-11-02; push 114097, 2026-11-17) | = Expected | procs | = Expected | none left (one value, measured: wowsims/forever's EV-0138 and EV-0148 logs; Shield Slam, Revenge and Shield Bash left out since 2026-11-22) |
| `warr_rs_landed` | Only landed white swings use a Reckless Swings charge | all four | yes (one value, user ruling 2026-11-04; measured, EV-0138, 2026-11-22; an avoided Heroic Strike or Cleave uses one too) | = Expected | landed only | = Expected | none left (one value; misses using a charge for no Rage measured −2.6 ± 0.3 on Fury, 0 on Fury 2H and Arms) |
| `warr_rend_ap` | Rend's attack power share | Arms, Arms vs Dragonkin | 2% of attack power a tick (one value, resolved 2026-10-25) | = Expected | 2% a tick | = Expected | none left (one value; none / 5% last measured −2.2 to −2.4% / +3.4 to +3.5%) |
| `warr_dt_rage_k` | Rage from a hit taken (the 2.5 factor) | all four | 2.5 (melee fit) (one value, resolved 2026-10-25) | = Expected | 2.5 | = Expected | none left (one value; 3.0 last measured 0 to +0.2%) |
| `warr_dt_rage_mods` | Our damage taken modifiers in that Rage | all four | the stance's only (one value, since 2026-11-25; none from 2026-10-23) | = Expected | none | = Expected | none left (one value) |
| `warr_exec_wf2` | How often Execute rolls Windfury Totem | all four | twice, the cast then the landed damage (since 2026-11-22) | once (Blizzard's Nov 16 fix) | twice, as logs show | = Expected | Low: Fury −13.3, Fury 2H −22.6, Arms −22.8, Arms vs Dragonkin −19.8 (twice against once, measured 2026-11-15) |

Dual-wield Fury is also affected by `wf_totem_offhand` (est. −2 to −3% at its Low).

### `warr_rage_k`: how normalised Rage grows with level (resolved 2026-10-25, one value: flat)

- **Resolved 2026-10-25 (one value, user ruling 2026-10-25):** flat, s = 0: a landed white hit gives k30 × weapon speed at every level, no level scaling. Evidence: Arlewow's level 13 log (gist a622100ad149f4fc31ddf95f9b3aab2c, magey/forever-warrior issue 3) gives 6.2 to 6.3 Rage a 1.8 sec main hand swing, 3.46 × 1.8, the same k testers measured at level 30, so k didn't move from 13 to 30; wowsims/forever uses the flat constants (their sim/core/rage.go BaseRageHitFactor 3.46 / 4.5, no level scaling). The sim changed with it (`core.ForeverNormalizedRageScaling` 0, Forever ruleset only; standards 21): the warrior goldens lost 5.2 to 9.1% (dual wield and two-hand Fury, Arms; the Rage-limited DPS) and the tank warrior's 0.2 to 6.3%; the assumption sims had flat at −5.4 to −9.0% against the midpoint. The knob `warr_rage_s` stays in patch 0004, now defaulting to 0. The midpoint history below is kept for reference.

- **Builds:** Fury, Fury two-hand, Arms.
- **Sim now (standards 21):** a landed white hit gives k(L) × weapon swing speed in Rage; misses, dodges and parries give none (since 2026-10-23, wowsims/forever f9f9f21883). k30 is 3.46 for a one-hander and 4.5 for a two-hander, and k(L) = k30 × (1 + s × (L − 30) / 30) above level 30, with s = 0.5 (Expected). Dual Wield Specialization multiplies on top; a crit doubles the swing's whole Rage (settled; since 2026-11-01 a two-hander crit gives 9 × speed, from Forever logs in wowsims/forever 7c28cfa731; from 2026-10-23 it was (4.5 + 3.46) × speed, after their 5ac4ffbcb6). The code is `sim/core/rage.go`, behind `Env.IsForever()`; only the warrior enables it.
- **Source:** Blizzard's Priest & Warrior deep dive ("fully-normalized ... based on the speed of the weapon that dealt the damage"), tier 3. The constants are beta testers' measurements at level 30 or below (forum thread 2355684; Icy Veins and wowforeverbuilds repeat them), tier 5.
- **Why uncertain:** the beta stopped at level 30, and Blizzard gives no formula. At 30 the measured k gives about Classic's Rage per swing; flat at 60 it gives about half (a 2.6 s main hand: 9.0 against Classic's 18.6 for an average swing). Nobody knows whether Blizzard scales it with level. The full test plan is under "Rage needs a beta test" in orchestration/followups.md.
- **Settings (user ruling 2026-10-13):**
  - **Low, flat (s = 0).** The level 30 constants unchanged at 60.
  - **Expected, midpoint (s = 0.5).** ×1.5 at 60.
  - **High, Classic-like (s = 1).** ×2 at 60, close to Classic's Rage per average swing.
- **Sensitivity:** with flat k, Fury is 950.6 at 180 s (it was 1055.0 under Classic's damage-based Rage), Fury two-hand 835.0 and Arms 861.4. The warrior re-measures all three settings.
- **Knob:** a package variable for the level slope s, next to `core.ForeverNormalizedRageK` (which multiplies k). The dashboard sets it with `DASH_ASSUME`.

### `warr_dt_rage_k` and `warr_dt_rage_mods`: Rage from damage taken (both one value: `warr_dt_rage_k` resolved 2026-10-25, `warr_dt_rage_mods` to the stance rule 2026-11-25)

- **`warr_dt_rage_mods` resolved 2026-11-25 to the stance rule (one value; the user's ruling of 2026-11-22 that a rule measured from a Forever log wins, and their ask to act on orchestration/rage_taken_by_stance.md):** the Rage from a hit taken is the formula below on the attacker's unmitigated hit, times the stance's damage taken modifier: Defensive Stance 0.9, Berserker Stance 1.1, Battle Stance 1 (`core.ForeverDamageTakenRageModsStance`, the default; None, All and Increases stay in `sim/core/rage.go` as the alternatives, with no knob). Our 38 Forever logs (2026-10-21 to 11-24) give 0.878, 1.109 and 1.017 of the formula over 2,306 plain melee hits from 157 warriors (1,995, 195 and 99 hits), about 1 each once the stance's share of the damage is taken out (0.989, 1.005, 1.006); 373 blocked hits in Defensive Stance give 0.856, and armor from 20 to 60% doesn't move it. No other modifier of ours counts (Shield Wall, Death Wish, Recklessness, talents, debuffs on us: unmeasured), and the rule covers every hit taken that gives Rage, the raid damage model's Fire spell hits (standards 24) included, though only melee hits were measured (To Verify, notes.md, Warrior). Moved at 3,000 iterations, the stance rule alone: Fury +1.1 DPS (1008.4 to 1009.5), Fury two-hand +0.1, Arms 0 (Battle Stance); the Protection presets' Rage from hits taken -10% and their TPS -0.8 to -0.9% (tankbench). The same day, by the same ruling, wowsims/forever's two log rules for the kind of hit came in (`core.ForeverSpellDamageTakenRageMultiplier`): a hit of a school other than Physical and every periodic tick give twice a melee hit's Rage on the same damage (EV-0052: Arcane and Fire swings 3.85 and 3.83, Poison and Rend ticks 3.75 and 3.76, against 1.96 for Physical swings, Defensive Stance divided out), and any other Physical direct hit gives twice it on the damage that landed, before absorbs (EV-0118: 3.83 on 166 hits from 34 attackers at every armor level). So the report's raid hits (Fire, standards 24) give 18.5 Rage in Battle Stance, 20.3 in Berserker: Fury +5.0 more (1009.5 to 1014.5, +6.1 in all), Fury two-hand +5.1 (+5.2), Arms +2.9; the Protection presets' default fight has no special or spell, so they move under 0.1%. Their logs come from Rage-using mobs; mana and energy users gave about half (EV-0048, EV-0052), which neither sim models (To Verify, notes.md). This supersedes the None of 2026-10-23 and the user's ruling of 2026-10-16 that being more defensive won't penalize Rage. The status below is kept for reference.

- **`warr_dt_rage_k` resolved 2026-10-25 (one value, user ruling 2026-10-25):** 2.5, the melee fit, for the raid's spell hits too (since 2026-11-25 those give twice the melee rule's Rage, wowsims/forever's EV-0052, above; the factor stays 2.5); the 3.0 High (spells at about 1.2 times it, last measured 0 to +0.2%) is dropped. The knob `warr_dt_rage_k` stays in patch 0004. The status below is kept for reference.

- **Status 2026-10-23 (Phase A):** `warr_dt_rage_mods` is resolved to one value, None: wowsims/forever's logs (ee2d69b16a, 73b317c7cf) fit the Rage on the hit before any of the defender's mitigation, geared and naked, with the defender's health and armor not moving the rate, so nothing supports our modifiers counting. Its knob is out of patch 0004. `warr_dt_rage_k` stays a two-setting row: the same logs measured melee hits only, and their spell TODO has ticks giving about twice the Rage and a direct Fireball about 1.2 times, which is what the report's raid hits are (Fire spells, standards 24). Its knob (`warr_dt_rage_k`, the factor) is in patch 0004.

- **Sim now (standards 21, since 2026-10-23):** a hit or periodic tick taken gives 2.5 × (1 − A) × D / c(attacker level) Rage (`core.ForeverDamageTakenRage`). c is the Rage conversion at the attacker's level (230.6 at 60, 243.6 at 63) and A the armor assumed by the attacker's level: 20% to 42, 30% at 44, 36% at 46, 38% at 50, 40% at 63, interpolated. Our level, health and armor don't count. Berserker Rage doubles it. A 1500 raid hit from the level 63 boss gives 9.2 Rage (it was 3.4).
- **What changed on 2026-10-23 (user-approved alignment with wowsims/forever):** `warr_dt_rage_k` was K = 20 × (1 − a(our level)) × D / a normal mob's health at our level, with K fitted on pre-fix level 8 to 9 logs (magey/forever-warrior issue 3), and a High of K = 48. Both are superseded: wowsims/forever ee2d69b16a, 73b317c7cf and de550b7df9 fit the rule above on post-8 October logs (warriors at 18 and 20 and bears at 30, attackers 16 to 60, 187 melee hits at 16 to 42, geared and naked: health and armor don't move the rate). The key stays, now for the factor 2.5 (`core.ForeverDamageTakenRageFactor`): it is measured on melee hits, and their logs show spells landing at about 1 to 2 times it (Fireball about 1.2), which matters because the raid damage hits (standards 24) are Fire spells. `warr_dt_rage_mods` keeps its question and its None default: D is still the attacker's hit before any of our modifiers, times the crit or crushing blow multiplier, which is also what wowsims/forever counts (their pre-mitigation damage leaves out the defender's damage taken modifiers). Only the formula it feeds changed, and Berserker Rage now doubles the Rage instead of adding a flat 2 a melee hit.

### `warr_uw_queued`: a queued Heroic Strike or Cleave procs Unbridled Wrath (one value, added 2026-11-02; measured 2026-11-22)

- **Ruling (2026-11-02):** a single-value assumption, found in the warrior comparison with wowsims/forever (2026-11-01).
- **Sim now (2026-11-17):** hotfix push 114097 changed Unbridled Wrath's proc type (SpellAuraOptions 124699) from 4, the melee auto attack, to 20, which adds melee abilities. Under Forever a landed melee ability that deals damage procs it as a white hit does, Whirlwind excepted (`applyUnbridledWrath` in sim/warrior/talents.go, test `TestForeverUnbridledWrathOnAbilities`). Heroic Strike's and Cleave's queued swing still carries the main-hand auto attack proc mask (sim/warrior/heroic_strike_cleave.go).
- **Whirlwind:** wowsims/forever's EV-0138 log (build 70938) shows Unbridled Wrath on 70% of Heroic Strikes, 67% of Cleaves and 59% of totem strikes, but 2 of 425 Whirlwind hits. No client flag explains it (Whirlwind 1680's attributes match Bloodthirst's), so the exception comes from the log.
- **Measured (2026-11-22):** wowsims/forever's EV-0148 (2026-11-17 to 18, push 114122, a level 60 Protection warrior with 5/5) reads isolated landed white swings 58.8%, Heroic Strike 61.7%, totem swings 59.3% and Cleave 0.60 a target, and none on Shield Slam (0 of 977), Revenge (0 of 601), Thunder Clap (0 of 2,238), Retaliation, Victory Rush and Shield Bash. Since 2026-11-22 the sim leaves Shield Slam, Revenge and Shield Bash out too (user ruling 2026-11-22: a rule measured from a Forever log wins). Bloodthirst, Mortal Strike, Execute, Slam, Overpower and Hamstring have no count in either log and keep the row's reading, a proc as for a white hit (To Verify, notes.md, Warrior).
- **Why it was uncertain:** before push 114097 no Forever log showed it, and wowsims/forever counted only plain white swings.
- **Settings:** Expected only, "procs". **Knob:** none (one value).

### `warr_rs_landed`: only landed white swings use a Reckless Swings charge (one value, added 2026-11-04; measured 2026-11-22)

- **Ruling (2026-11-04):** a single-value assumption, from the warrior hotfix 113539 session (orchestration/round_70753/hotfix_113539_warrior.md).
- **Sim now:** each of the 4 charges is used by a white melee swing that lands, Windfury Totem's included, or by a Heroic Strike or Cleave cast, landed or not, once however many targets Cleave hits; each gives 5 Rage (sim/warrior/reckless_swings.go, tests `TestForeverRecklessSwingsHeroicStrikeAvoided` and `TestForeverRecklessSwingsCleaveOnce`). Until 2026-11-22 an avoided Heroic Strike or Cleave used none.
- **Source:** hotfix push 113539 gives Reckless Swings (1329555) 4 charges and proc type 4, the melee auto attack, as for Flurry and Unbridled Wrath. The hit mask, which says whether a miss, dodge or parry triggers it, is server side. Push 114097 (2026-11-17) made the proc type 20, adding melee abilities; in wowsims/forever's EV-0138 log only Heroic Strike and Cleave of them use a charge, once a cast however many targets Cleave hits, as the sim now does.
- **Measured (2026-11-22):** wowsims/forever's EV-0138 (2026-11-16, push 114115, a level 60 Fury warrior): landed white swings used a charge 106 of 106 times, missed ones 0 of 22; Cleave (19 casts) and Heroic Strike (3) one a cast, on 1 or 2 targets; Whirlwind, Bloodthirst and Hamstring none; totem swings 14.
- **Why it was uncertain:** no Forever log showed it before EV-0138. The other reading, where a swing that doesn't land uses a charge and gives no Rage, measured −2.58 ± 0.27 DPS on dual-wield Fury, −0.005 ± 0.05 on Fury 2H and −0.06 ± 0.04 on Arms (180 s, 20,000 iterations, paired, labeled random streams, 2026-11-04).
- **Settings:** Expected only, "landed swings only". **Knob:** none (one value).

### `warr_exec_wf2`: how often Execute rolls Windfury Totem (back 2026-11-22, two rolls by default)

- **Sim now (2026-11-22):** under Forever an Execute's cast rolls Windfury Totem on its own, whatever its damage does, and its landed damage rolls it again (`RollWindfuryTotemOnCast` in sim/core/buffs.go, called from sim/warrior/execute.go; tests `TestForeverExecuteRollsWindfuryTotemTwice` and the tank's `TestForeverWindfuryTotemMainHandAbilities`). Both rolls come within the totem's 100 ms cooldown, so 1 − 0.8 × (1 − 0.2 × landed) of casts proc it, about 34%, 1.8 times one roll. The cast's strike rolls no weapon proc (push 114313 sets Suppress Weapon Procs on Execute's cast rows 5308, 20658, 20660, 20661 and 20662) and can't be avoided (client 71037 makes those rows Always Hit).
- **Source:** wowsims/forever EV-0155 (their 56473177e7), Windfury Totem hits off Execute against the same warriors' other abilities, where two rolls read about 1.81: after hotfix push 114313 (build 1.60.1.71037, 2026-11-20 23:47 UTC to 11-21 08:05 UTC) 1.68 [1.38, 1.98] on 39 warriors with ranks 1-4 and 2.09 [1.89, 2.31] on 50 with rank 5; avoided Executes drew a totem hit 28 of 171 times. Their EV-0002 (2026-11-14) read 31.6% of 846 landed Executes, and 1.73 on 2026-11-14 to 15 in EV-0155.
- **It flips with Blizzard's pushes:** Blizzard's Nov 16 hotfixes call the extra roll a bug ("Fixed an issue where Mutilate and Execute would have an extra attempt to activate Windfury Totem", t/2403040/11), and on 2026-11-20 before push 114313 the logs read one roll (1.01 and 1.05 on 112 warriors, avoided Executes 0 of 188). After the push it reads two again. Hence the `bug` tag and the Low setting.
- **History:** added 2026-11-15 with one roll as the default (user ruling: probably a bug; "only a log showing two would change that"), made one value and dropped with its knob on 2026-11-17 after Blizzard's Nov 16 post. Back 2026-11-22 with two rolls as the default: EV-0155's logs after push 114313 meet the user's bar.
- **Settings:**
  - **Low, once.** A landed Execute rolls the totem once, as between Blizzard's Nov 16 fix and push 114313.
  - **Expected, twice (Sim now).** The cast, then the landed damage.
- **Sensitivity (twice against once, 180 s, measured 2026-11-15 on that day's presets):** Fury +13.3, Fury 2H +22.6, Arms +22.8, Arms vs Dragonkin +19.8.
- **Knob:** `core.Assume("warr_exec_wf2", 1)` when Execute is set up; 0 rolls once.

### `warr_rend_ap`: Rend's attack power share (resolved 2026-10-25, one value)

- **Resolved 2026-10-25 (one value, user ruling 2026-10-25):** 2% of attack power a tick, the sim's value, which wowsims/forever 1172f1c745 measured on rank 2 (level 13 and 14 logs, 7 + 0.02 × attack power a tick). The none and 5% settings (last measured −2.2 to −2.4% and +3.4 to +3.5%) are dropped. The knob `warr_rend_ap` stays in patch 0004. The history below is kept for reference.

- **Builds:** Arms and Arms vs Dragonkin (the two-hand builds that keep Rend up).
- **Sim now:** each Rend tick adds 2% of attack power (`ForeverRendAPPerTick`, `sim/warrior/rend.go`; user ruling 2026-10-15, PR #22), about 14% of attack power over a full Rend. Since 2026-10-23 (user-approved) the tick reads attack power and the damage modifiers when it lands, not at the application, its crits take Impale, and it crits as before (wowsims/forever 1172f1c745, 36cfc58328, 872e6def91).
- **Source:** Blizzard's warrior development notes say Rend now "scales significantly" with attack power; client 70338 holds no coefficient. wowsims/forever 1172f1c745 measured 2% a tick on rank 2 (level 13 and 14 combat logs, 99 to 154 attack power: 7 + 0.02 × attack power, read on every tick), which backs Expected.
- **Why uncertain:** the share is server side, measured on rank 2 only, and Rend at 60 is untested.
- **Settings:**
  - **Low, none.** The client as it is.
  - **Expected, 2% a tick (Sim now).** A modest share.
  - **High, 5% a tick.** About 35% of attack power over a full Rend.
- **Sensitivity (assumption sims, 180 s, against 2%):** Low −2.0%, High +3.0% on both builds.
- **Knob:** `core.Assume("warr_rend_ap", ForeverRendAPPerTick)` in Rend's tick (patch 0004; in its snapshot until 2026-10-23).

---

## Hunter

| Key | Label | Builds | Sim now | Low | Expected | High | Sensitivity |
|---|---|---|---|---|---|---|---|
| `hunter_pet_scaling` | Pet scaling from the hunter | BM, MM, SV | 10% RAP + 1:1 hit (17/8 as spell hit) (one value, resolved 2026-10-23) | = Expected | 10% RAP + hit | = Expected | none left (one value) |
| `hunter_pet_speed` | Pet hits normalized to a 2.0 sec pet | BM, MM | no: Classic, the hit scales with speed | = Expected | Classic | the beta's same hit | High +6.1% BM, +3.2% MM (assumption sims, 180 s, before the 2026-10-23 pet changes) |
| `hunter_cobra_damage` | Cobra Reflexes' damage cut | BM, MM, SV | hits shrink with the 30% faster swing (one value, resolved 2026-10-25) | = Expected | shrink with speed | = Expected | none left (one value; TBC's 15% cut last measured +0.8 to +1.4%) |
| `hunter_tsa_hm_rank` | Trueshot Aura's top rank at 60 (one value since 2026-10-28: the launch-realm hotfix) | LW, MM, BM | 90 (rank 5, Blizzard 2026-12-04 class tuning; was 100, hotfix 113534 of 2026-11-03) | = Expected | 90 | = Expected | Low to measure (the old Mid, 75 / 98, was −1.3 to −1.8%, 2026-10-25) |
| `hunter_crit_per_agi` | Crit per Agility at 60 | all four | Classic's at 60, Forever's table by level (one value, resolved 2026-10-25) | = Expected | Classic's | = Expected | none left (one value; the hunter goldens lost 1.5 to 3.3% going from ×1.22) |
| `hunter_raptor_31plus` | Raptor Strike 31+ flat bonuses | Survival | 96 at rank 8 (one value, resolved 2026-10-25) | = Expected | 96 | = Expected | none left (one value; 70 / 123 last measured −0.5% / +0.5%) |
| `hunter_trap_ap` | Fire traps' attack power share | Survival | 10% of ranged attack power over a trap (one value, resolved 2026-10-23) | = Expected | 10% over the trap | = Expected | none left (one value) |

Survival is also affected by `wf_totem_offhand` (est. about −1.5% at its Low).

### `hunter_pet_scaling`: Hunter Pet Scaling (attack power and hit) (resolved 2026-10-23, one value)

- **Resolved 2026-10-23 (one value):** the 10% of attack power was read on a level 17 pet sheet at two gear states, and the hit comes from Blizzard: the hunter's ranged hit as melee hit and 17/8 of it as spell hit (wowsims/forever 9ce48b6aba, forever-bugs #394; their pets.go:108-131; our 972736c67b). With the pet's own attack power fixed at 254 and its crit all the hunter's (643d636345, e56aaeb1a9, 684209eb0a), nothing is left to support Low (no hit) or High (Season of Discovery's 22%). The row stays as a one-value reference; its `hunter_pet_ap` / `hunter_pet_hit` knob is out of patch 0004. Their own TODO says the hit is not yet read on a pet sheet. The history below is kept for reference.

- **Builds:** Beast Mastery (pet 26% of the damage), Marksmanship (14%), Survival. Lone Wolf has no pet.
- **Sim now:** the pet takes 10% of the hunter's ranged attack power, all of the hunter's melee crit (the higher of its melee and ranged crit, which is the melee crit in the sim) and its melee hit 1:1, plus 17/8 of that hit as spell hit since 2026-10-23 (forever-bugs #394, wowsims/forever 9ce48b6aba). `makeStatInheritance` in `sim/hunter/pet.go`. Since 2026-11-22 the attack power is the hunter's at the summon, kept while the pet is out (`keepSummonStats`; wowsims/forever 8223020463, EV-0072: in the Nov 7 and 8 logs it held through 20 Aspect of the Hawk toggles and a gear swap); the pet is summoned at the reset, and since 2026-11-23 with the hunter's usual Aspect of the Hawk up (the user's ruling of 2026-11-23, a sensible default, notes.md To Verify): a prepull Aspect of the Hawk raises the snapshot by 10% of the aspect's ranged attack power (`summonedWithHawk`). Since 2026-10-23 the pet's own attack power is a fixed 254 (30% of the level 60 creature dps as attack power) with none from Strength, its swing is the creature dps over the swing ±20%, and it has no crit from Agility (wowsims/forever 643d636345, e56aaeb1a9, 684209eb0a): the earlier sensitivities below predate that.
- **Source:**
  - Attack power and crit: beta measurements (ForeverChanges' hunter pets page, the forever-hunter wiki).
  - Hit: Season of Discovery's Hunter Pet Scaling 415429 as a placeholder. Blizzard's 09-17 known issues say pet hit takes "the master's scaling coefficient" without giving it.
- **Why uncertain:** the 10% was measured at levels 20 to 30, and the hit share is unmeasured.
- **Settings:**
  - **Low, 10% RAP, no hit inheritance.** Only what the beta measured.
  - **Expected, 10% RAP plus 1:1 hit (Sim now).** The measured attack power, plus the hit slot the known issue confirms exists.
  - **High, Season of Discovery's full scaling.** 22% of RAP plus hit, the same aura 415429 at Season of Discovery's server values.
- **Sensitivity (PR, 2026-10-12 gear):** Low −17 BM (−1.8%), −10 MM (−1.0%), −10 SV (−1.2%). High +41 BM (+4.2%), +23 MM (+2.3%), +18 SV (+2.1%).
- **Knob:** `sim/hunter/pet.go:232` coefficient `Assume("hunter_pet_ap", 0.1)` and `:234` factor `Assume("hunter_pet_hit", 1)`. The setting sets both.

### `hunter_pet_speed`: a fast pet hits as hard as a 2.0 sec pet

- **Builds:** Beast Mastery (a 1.0 sec cat) and Marksmanship (a cat; check that its speed option is the same).
- **Sim now:** Classic's rule: a pet's hit scales with its attack speed, so every pet has the same white damage a second (`ForeverPetHitScalesWithSpeed`, `sim/hunter/pet.go`; user ruling 2026-10-15, PR #22). On the beta every pet's auto attack hits the size of a 2.0 sec pet's (97 to 145 at 60 since 2026-10-23, the creature dps over 2 sec ±20%; Classic's 18.17 to 27.66 × 2 before) at any attack speed, so the fastest pet deals the most.
- **Source:** beta players, gathered on ForeverChanges' hunter pets page and the forever-hunter wiki. The code comment says "nobody knows yet whether that is intended".
- **Why uncertain:** it could be a beta bug that Blizzard fixes, which would bring back Classic's hit size scaling with the swing.
- **Reconfirmed 2026-10-16:** the assumptions audit found the beta behaviour still standing: EU forum thread 632244 (level 16 Tallstriders, a 1.3 sec pet hitting 27 to 38 against 31 to 42 for a 2.0 sec pet), forever-bugs #31 still open, and no fix in any note through 15 October. Asked again, the user ruled "Keep treating it as a bug", so Classic's speed scaling stays the default.
- **Extended 2026-10-23 (user ruling):** Cobra Reflexes (25076, 30% attack speed "but reduces damage", no number; the presets have it on since 2026-10-23) takes the same reading: the pet's hits shrink with the speed, so it adds only Pet Aggression's 8 a hit on the extra swings and the procs (+6 Beast Mastery). The swing is the passive's client row since then (Faster Attack I 17%, 1.71 sec; Slower Attack III -26%, 2.7 sec). Under High a Cobra Reflexes pet's hits stay a 2.0 sec pet's too (wowsims/forever keeps TBC's 15% cut instead).
- **Settled 2026-10-25 (user decision, assumption audit against wowsims/forever):** their 643d636345 level 17 Cat sheet at 1.5 sec fits (creature dps + attack power / 14) × 1.5 × 1.1, so a faster pet's hits are smaller, as ours are. The "Same hit (beta)" High is retired and the row is one value.
- **Settings:**
  - **Expected, Classic (Sim now).** The hit scales with attack speed (the level 17 pet sheet).
- **Sensitivity (assumption sims, 180 s, the retired High):** it was +6.1% Beast Mastery, +3.2% Marksmanship.
- **Knob:** none. `hunter_pet_same_hit` is out of patch 0004 since 2026-10-25.

### `hunter_cobra_damage`: how much Cobra Reflexes cuts a pet's hits (added 2026-10-23; resolved 2026-10-25, one value)

- **Resolved 2026-10-25 (one value, user ruling 2026-10-25):** the hits shrink with the speed, the sim's value; The Burning Crusade's 15% cut (wowsims/forever, last measured +0.8 to +1.4%) is dropped. The knob `hunter_cobra_damage` stays in patch 0004. The history below is kept for reference.

- **Builds:** Beast Mastery, Marksmanship, Survival (the presets' pets have Cobra Reflexes since 22eb80d0a4).
- **Sim now:** the 30% faster swing (25076, A_MOD_ATTACKSPEED 30) shrinks each hit by the same factor, the `hunter_pet_speed` reading (user decision 2026-10-23: "Cobra Reflexes: hits shrink with speed (like hunter_pet_speed)"). It adds only Pet Aggression's 8 a hit on the extra swings and the procs: +6 Beast Mastery, +3 Marksmanship and Survival. Since 2026-11-01 the pet has no Pet Aggression (no trainer teaches it), so Cobra Reflexes ties: -0.8 to +0.9 at 180 sec.
- **Source:** the tooltip's "but reduces damage" has no number and the client row has only the speed. wowsims/forever (pets.go, "TBC's 15% kept", a TODO for in-game testing) multiplies each hit by 0.85 on top of the faster swing, so the pet's white damage a second rises 10.5%.
- **Settings:** Expected, hits shrink with the speed (Sim now). High, The Burning Crusade's 15% cut (wowsims/forever). No Low: nothing suggests a bigger cut than the speed.
- **Sensitivity (3,000 iterations, seed 1, 180 s, the old Beast Mastery request with Cobra Reflexes on):** High 1100.3 → 1115.5 (+1.4%).
- **Knob:** `core.AssumeOk("hunter_cobra_damage")` in `applyForeverRules` (patch 0004): with Cobra Reflexes on, the hit is the value times the hit the pet has without it. Under `hunter_pet_same_hit` = 1 it is the value times a 2.0 sec pet's hit.

### `hunter_trap_ap`: the Fire traps' attack power share (resolved 2026-10-23, one value)

- **Builds:** Survival (Immolation Trap on its cooldown, about 5% of its damage).
- **Was:** Low none (the client, no coefficient), Expected Wrath's 2% a tick, High 4% a tick.
- **Resolved 2026-10-23 (one value):** wowsims/forever 3993d79540 gives both Fire traps 10% of ranged attack power over their ticks and Explosive Trap's hit 10% more, their reading of Blizzard's 15 October notes ("The Hunter's Fire traps now correctly scale with Attack Power"); our 22eb80d0a4 adds the Explosive Trap half. That is the Expected 2% a tick, and Low is ruled out by the notes, so the row keeps one value. It is a reading, not a log: their commit cites none. The knob `hunter_trap_ap` stays in patch 0004 (one line) so a setting can come back without a rebase. Beta: an Immolation Trap's ticks at a known attack power.

### `hunter_tsa_hm_rank`: Trueshot Aura's top rank at level 60 (Hunter's Mark settled 2026-10-25; one value since 2026-10-28)

- **Changed 2026-12-05 (Blizzard 2026-12-04 class tuning, t/2438971, live Dec 4):** Trueshot Aura 90 at max rank (was 100) and Hunter's Mark 90 (was 143), lower ranks in proportion: 15 / 30 / 45 / 65 / 90 and 15 / 35 / 60 / 90 (hotfix push 114597's rows, checked 2026-12-06; `sim/core/buffs.go`, `sim/core/debuffs.go`). This retires the 2026-10-23 ruling on 143 and the 2026-11-03 values below; the report text in `tools/dps_report/assumptions_def.py` still says 100 and 143 until the re-sim (step 2).

- **Round 70753 (2026-11-03):** the launch realms' hotfix 113534 of 2026-11-03 carries the November 2 notes' hunter lines: Trueshot Aura 20 / 35 / 50 / 75 / 100 and Aspect of the Hawk rank 6 110 (client 70753 still 15 / 22 / 30 / 40 / 50 and 55). The sim gives rank 5 100 (`foreverTrueshotAuraRAP`, sim/core/buffs.go), and the row's one value is **Rank 5 at 100**.

- **Changed 2026-10-28 (user ruling 2026-10-28, "Adopt both"):** the launch realms' server hotfix of 2026-10-28 (foreverchanges.pro, read from the realms' hotfix cache; not in Blizzard's notes, client 70658 or Wowhead yet) lowers Trueshot Aura ranks 1-4 to 15 / 22 / 30 / 40, which puts the client's rank 5 (50) on the curve, and Aspect of the Hawk ranks 1-5 to 15 / 22 / 30 / 38 / 47, which makes rank 6 (55) the best. The sim now gives rank 5 50 and casts Hawk rank 6 at 55 (`ForeverTrueshotAuraRank5RAP`, sim/hunter/aspects.go), and the row is one value, **Rank 5 at 50**: a reference row. This replaces the 2026-10-15 ruling of 100. Measured before the change (180 s, 20k, paired): Trueshot Aura at 50 −0.94% BM, −1.28% LW, −1.12% MM; Hawk rank 6 −0.66% to −0.90% (findings client_update-20261028-1 and -2, ledger HUN-HF-01 and -02). The knob `hunter_tsa60` stays in patch 0004 for a setting to come back without a rebase.

- **Changed 2026-10-25 (user ruling 2026-10-25):** Hunter's Mark is settled at 143 (the 2026-10-21 server hotfix), so no setting changes it any more, and the row is about Trueshot Aura's top rank alone. Settings: Low, "cast rank 4", Trueshot Aura +75 (the old Mid, now setting only `hunter_tsa60` = 75), and Expected (default), "fixed onto the curve", +100. The 50 / 71 Low ("top ranks as written") is dropped. The knob `hunter_hm60` stays in patch 0004, set by no setting. The history below is kept for reference.

- **Builds:** Lone Wolf, Marksmanship, Beast Mastery, each casting its own Hunter's Mark (standards 23). Both are ranged attack power only, so Survival is unaffected.
- **Sim now:** the top ranks cast directly, Trueshot Aura rank 5 +100 RAP (fixed onto the curve, user ruling 2026-10-15, PR #22) and Hunter's Mark rank 4 +143 RAP (`ForeverTrueshotAuraRank5RAP`, `ForeverHuntersMarkRank4` in sim/core; standards 8a). Hunter's Mark was +140 by the 2026-10-15 ruling; on 2026-10-23 the user took the +143 of the server hotfix foreverchanges.pro saw on 2026-10-21 (client 70532 still reads 71), so only Trueshot Aura's rank is still assumed.
- **Source:**
  - Client 70338: Trueshot Aura ranks 30 / 40 / 50 / 75 / 50, Hunter's Mark 26 / 59 / 98 / 71. Both top ranks sit below the rank before them.
  - Standards 8a: use the strongest learned rank. The hunter branch implements it (PR #5), worth +10.7 to +14.3 DPS.
- **Why uncertain:** a top rank weaker than the one before is either a client data error Blizzard fixes, or a value players work around by casting the lower rank.
- **Settings:**
  - **Low, 50 / 71, top ranks as written.** If only the weaker top ranks count.
  - **Mid, 75 / 98, best older rank.** A player casts the stronger lower rank (the presets' setting before PR #22).
  - **Expected, 100 / 143 (Sim now).** Blizzard fixes the top ranks onto the curve of the ranks before them: Trueshot Aura +25 a rank (user ruling 2026-10-15). Hunter's Mark was taken at about +40 a rank (140, Forever's ranks 1 to 3 running about 1.3× Classic's 20 / 45 / 75 / 110); the 2026-10-21 server hotfix put it at 143 (user, 2026-10-23).
  - **High:** = Expected.
- **Sensitivity (assumption sims, 180 s, 2026-10-25, with the hunter's own Hunter's Mark):** Low −2.2% BM, −3.1% LW, −2.6% MM; Mid −1.3% BM, −1.8% LW, −1.5% MM. Trueshot Aura is a raid buff in 38 of the 46 report requests (and in every hunter request since client 70425 made it a raid aura, 2026-10-16: the sensitivity above predates that and now covers Survival too), but it gives ranged attack power only, so only the hunters move.
- **Knob:** `Assume("hunter_tsa60", …)` and `Assume("hunter_hm60", …)` override the level 60 values `bestLearnedRank` returns (patch 0004); the settings set 75 / 98 and 50 / 71. Since 2026-10-25 every hunter preset casts its own Hunter's Mark with the raid's off (standards 23, Mark duty assumed), so `hunter_hm60` sets the hunter's own mark (`ForeverHuntersMarkAura`) as well as the raid debuff.

### `hunter_crit_per_agi`: the hunter's crit per point of Agility (resolved 2026-10-25, one value: Classic at 60)

- **Resolved 2026-10-25 (one value, user ruling 2026-10-25):** Classic's 0.0189% a point at 60. Forever's game files, PlayerExpectedStat as wowsims/forever generates its `CritPerAgiMaxLevel` from it (their sim/core/base_stats_auto_gen.go: Hunter 0.0189, the other classes Classic too), give Classic's value at 60. The table has a row per level (client 1.60.1.70532 on wago.tools), and its level 1 hunter is 0.2174, exactly the beta's level 1 sheet; it is ×1.22 Classic's at 1, ×1.18 at 10, ×1.05 at 20, ×1.015 at 30 and within half a percent of Classic from 40. So the ×1.22 was the low-level end of Forever's table, not a ratio that carries to 60. The sim now follows the table level by level under Forever (`ForeverCritPerAgiScale(level)`, sim/hunter/hunter.go; 1 at 60, so no stat dependency there). The table also explains the beta's level 1 warrior (0.25) and warlock (0.15); both are Classic's at 60, so the sim leaves their Classic tables. The hunter goldens lost 1.5 to 3.3% (Beast Mastery −1.8 to −2.7% with or without the hawks, Marksmanship −2.2 to −3.3%, Lone Wolf −2.2 to −3.3%, Survival −1.5 to −2.6%); the assumption sims had Classic at −2.5 to −2.8%. The knob `hunter_crit_per_agi` stays in patch 0004, now the whole scale over Classic at the hunter's level (1 for Classic). The history below is kept for reference.

- **Builds:** all four. Lone Wolf, Marksmanship and Beast Mastery stack Agility; the pets inherit the hunter's melee crit.
- **Sim now:** Classic's table ×1.22 at every level (`ForeverCritPerAgiScale`, a stat dependency in `sim/hunter/hunter.go` on top of Classic's 0.0189% a point at 60; user ruling 2026-10-15, PR #22), about 43 Agility a 1%.
- **Source:** Classic base stats.
- **Why uncertain:** at level 1 the beta's hunter gets 0.2174 crit a point where the sim has 0.1783 (dodge 0.4348 against 0.3567), 22% more (notes.md, All classes, 2026-10-10). The paladin, rogue, priest, mage and druid match the sim at level 1, so Forever changed the hunter's table; how that carries to 60 is unknown.
- **Settings:**
  - **Low, Classic.** The level 1 difference stays a level 1 quirk.
  - **Expected, ×1.22 at every level (Sim now).** The beta's measured level 1 ratio, carried to 60.
  - **High:** = Expected; no data above level 1.
- **Sensitivity (assumption sims, 180 s, at Low):** −2.6 to −2.8% on all four builds.
- **Knob:** `core.Assume("hunter_crit_per_agi", ForeverCritPerAgiScale)` in the stat dependency (patch 0004). The warrior's level 1 difference is −3% and its Agility is small, so it isn't worth a knob.

### `hunter_raptor_31plus`: Raptor Strike's level 31+ flat bonuses (resolved 2026-10-25, one value)

- **Resolved 2026-10-25 (one value, user ruling 2026-10-25):** 96, the sim's value; the client's 70 and the full 123 (last measured −0.5% / +0.5%) are dropped. The knob `hunter_raptor8` stays in patch 0004. The history below is kept for reference.

- **Builds:** Survival (Raptor Strike 11% of its damage).
- **Sim now:** rank 8 adds 96 (`RaptorStrikeRank8BaseDamage`, `sim/hunter/raptor_strike.go`; user ruling 2026-10-15, PR #22); ranks 5 to 7 keep the client's 35 / 40 / 55.
- **Source:** client 70338.
- **Why uncertain:** level 24's flat is 0.88 of Era, but the 32 to 56 ranks sit at 0.50 to 0.70, so the playable ratio isn't kept (rank tuning audit, "stale-shaped").
- **Settings:**
  - **Low, 70.** The client.
  - **Expected, 96 (Sim now).** Halfway: a partial retune of the kind Blizzard has made to the ≤30 ranks.
  - **High, 123.** Held at 0.88 of Era's 140, ×1.76.
- **Sensitivity (assumption sims, 180 s, against 96):** Low −0.5%, High +0.5%.
- **Knob:** `core.Assume("hunter_raptor8", …)` on rank 8's base damage (patch 0004); the preset casts rank 8 only.

---

## Mage

| Key | Label | Builds | Sim now | Low | Expected | High | Sensitivity |
|---|---|---|---|---|---|---|---|
| `mage_ice_lance_coef` | Ice Lance spell power coefficient | Frostfire, Frost | 0.11, cast on every Fingers of Frost charge (one value, resolved 2026-11-22) | = Expected | 0.11 | = Expected | none left (one value; 0.429 to 0.11 moved the frostfire goldens −2 to −8%) |
| `mage_frostbolt10` | Frostbolt X gets 70291's raise | Frost | ×1.04 (one value, resolved 2026-10-25) | = Expected | ×1.04 | = Expected | none left (one value; ×1.00 / ×1.08 last measured −0.5% / +0.5%) |
| `mage_imbue_scrolls` | Mage staff imbue scrolls | all four mages | used | not available | used | = Expected | −0.8 to −1.5% at Low (assumption sims, 180 s) |
| `mage_cone_of_cold` | Frost at melee range with Cone of Cold | Frost | 30 yards (25 before 2026-11-02), no Cone of Cold (one value, resolved 2026-10-25) | = Expected | 30 yards | = Expected | none left (one value; 10 yards with the cone last measured +0.1%) |

### `mage_ice_lance_coef`: Ice Lance's spell power coefficient (resolved 2026-11-22, one value)

- **Resolved 2026-11-22 (one value, user ruling 2026-11-22: log-confirmed rules from wowsims/forever override our earlier rulings):** 0.11 on every rank under Forever (`IceLanceSpellCoeff`, `sim/mage/ice_lance.go`; other rulesets keep SoD's 0.429), wowsims/forever's value since 543cc309aa (`tools/database/overrides/spell_overrides.go`). Their EV-0171: one level 60 mage, builds 70959 and 71037, 2026-11-20/21; 28 rank 6 hits at 0 spell power read 147.1 ± 1.4 before modifiers (the game files' 136 to 161), 255 at 228.5 mean spell power 173.3, so 0.115 ± 0.007 (0.108 against the game files' mean); 1/7 and 0.429 are ruled out. The 1/7 Low and its `no_ice_lance` edit are gone; the 0.429 Expected (the user's ruling of 2026-10-15) is replaced. The same logs show Draconic Infused Emblem's +35 spell damage not raising Ice Lance (+0.2 ± 1.0 on 53 hits, where 0.11 gives +3.5); neither sim models that. Whether casting Ice Lance on every Fingers of Frost charge still pays at 0.11 is a rotation question left open. The history below is kept for reference.

- **Changed 2026-10-25 (user ruling 2026-10-25):** two settings. Low, 0.143: The Burning Crusade's 1/7, which wowsims/forever uses (their tools/database/overrides/spell_overrides.go, "TBC's 1/7 until measured", noting that "the spell scales with spell power in game", which argues against the client's 0). It keeps the `no_ice_lance` request edit, so each build takes the better of its Ice Lance rotation and the one that never casts Ice Lance (`tools/dps_report/asm_apls/`), since at 0.143 Ice Lance may not pay. Expected (default), 0.429. The 0 (client) and 0.2145 (half of SoD) settings are dropped. The history below is kept for reference.

- **Builds:** Frostfire and Frost. Fire and Arcane don't take Ice Lance.
- **Sim now:** 0.429 on all six ranks (`IceLanceSpellCoeff`, `sim/mage/ice_lance.go`), with ×4 against Frozen targets, and the Frost and Frostfire Level 60 rotations cast Ice Lance on every Fingers of Frost charge (user ruling 2026-10-15, PR #21). Since 2026-10-23 Ice Lance is not binary (row 1240047 has no slow; 6bfbc6d1bd), and Fingers of Frost is spent a spell batch after the cast as wowsims/forever's logs show (91387ae545), so a Frostbolt and an Ice Lance can both read one charge (a rotation question for the Frost worker).
- **Source:** client 70338 has 0. Season of Discovery's client had 0 on the same spell too (1.15.9 spell 400640 on wago.tools), and its server gave it 42.9%. Every other new Forever damage spell carries a client coefficient (Frostfire Bolt 0.814, Arcane Blast 0.714).
- **Why uncertain:**
  - Forever's server could add a different value, or none.
  - Forever also lowered the Frozen bonus (client 300 where Season of Discovery's was 400), so Blizzard did touch the spell.
  - The talent is reachable on the beta (20 Frost points), but no test has been posted.
- **Settings:**
  - **Low, 0 (the client).** The client's value, which means never casting Ice Lance: each build takes the better of its Level 60 rotation and one that never casts Ice Lance (`tools/dps_report/asm_apls/`: the build's rotopt template with the preset's knobs and `iceLance=0`, less the finisher's Ice Lance; regenerated 2026-10-25 for the current presets), and both builds keep the no-Ice-Lance rotation (user ruling 2026-10-15).
  - **Mid, 0.2145 (half of SoD).** If the server adds less than Season of Discovery's. It uses the Ice Lance rotation.
  - **Expected, 0.429 (Sim now).** Season of Discovery's server value for the same client data.
  - **High:** = Expected. WotLK's 0.143 was dropped (user ruling 2026-10-15); it is the Low since 2026-10-25.
- **Sensitivity (assumption sims, 180 s):** Low Frost −19.12% (−181.3 DPS), Frostfire −9.42% (−95.3); Mid Frost −10.86%, Frostfire −7.34%.
- **Knob:** `core.Assume("mage_ice_lance_coef", IceLanceSpellCoeff)` (patch 0004).

### `mage_frostbolt10`: does build 70291's Frostbolt raise reach rank 10? (resolved 2026-10-25, one value)

- **Resolved 2026-10-25 (one value, user ruling 2026-10-25):** ×1.04, the sim's value; ×1.00 and ×1.08 (last measured −0.5% / +0.5%) are dropped. The knob `mage_frostbolt10` stays in patch 0004. The history below is kept for reference.

- **Builds:** Frost (Frostbolt 98% of its damage).
- **Sim now:** rank 10's base damage ×1.04 (`FrostboltRank10DamageScale` in `FrostboltBaseDamageAt`, `sim/mage/frostbolt.go`; user ruling 2026-10-15, PR #21). The client's rank 10 is 382 to 413 at 60.
- **Source:** client 70338.
- **Why uncertain:** 70291 raised the level 20 and 26 Frostbolt ranks (+8% at 26's cap) and left 31+ alone. The 31+ ratios to Era already sit above the playable one, so it's unclear whether the raise should carry (rank tuning audit, "mild lag").
- **Settings:**
  - **Low, ×1.00.** The client.
  - **Expected, ×1.04 (Sim now, user ruling 2026-10-15).** Halfway; the evidence points both ways.
  - **High, ×1.08.** 70291's raise applied to rank 10.
- **Sensitivity (assumption sims, 180 s, against ×1.04):** Low −1.0%, High +1.0%.
- **Knob:** `core.Assume("mage_frostbolt10", FrostboltRank10DamageScale)` in `FrostboltBaseDamageAt` (patch 0004); the setting is the whole multiplier on the client value.

### `mage_imbue_scrolls`: the mage staff imbue scrolls

- **Builds:** all four mages.
- **Sim now:** each preset takes its best scroll on top of Wizard Oil, as the class option `staffImbue`: Greater Flame for Frostfire and Fire, Greater Frost for Frost, Precision for Arcane (user ruling 2026-10-15, PR #21).
- **Source:** the scrolls are mage-only items (277500 to 277502); foreverchanges lists them as hidden.
- **Why uncertain:** hidden items may not be in the game at launch.
- **Settings:**
  - **Low, not available.** No scroll.
  - **Expected, available (Sim now).**
  - **High:** = Expected.
- **Sensitivity (assumption sims, 180 s):** Low Frost −1.48%, Fire −1.23%, Frostfire −1.03%, Arcane −0.75%.
- **Knob:** a request edit (`no_staff_imbue` in `run_assumptions.py`) that takes the option off.

### `mage_cone_of_cold`: a Frost mage standing in Cone of Cold range (added 2026-10-23; resolved 2026-10-25, one value)

- **Resolved 2026-10-25 (one value, user ruling 2026-10-25):** at range, no Cone of Cold, the preset's value; the 10-yard High (last measured +0.1%) is dropped. It had no knob in patch 0004 (a request edit), and `asm_apls/mage__frost.cone_of_cold.apl.json` stays for reference. The history below is kept for reference.

- **Builds:** Frost.
- **Sim now:** the preset stands at 25 yards like every caster and never casts Cone of Cold (user decision 2026-10-23: keep the Frost preset at range).
- **Source:** Cone of Cold and Winter's Chill are simulated since 2026-10-23 (`sim/mage/cone_of_cold.go`, the 2026-10-20 hotfix push 112694: 5% damage taken and 7% of spell power on the cone per Winter's Chill stack, up to 5). Cone of Cold only reaches 10 yards, so the mage has to stand that close. wowsims/forever's Frost preset does (41214cc8d0: 10 yards, Cone of Cold on cooldown, Cold Snap when it has 5 sec or more left, talents `05022050011003--053500030100331251`).
- **Why uncertain:** whether a raid Frost mage can stand within 10 yards of the boss: melee cleaves, frontal and point-blank boss abilities, and the cone has to face the boss.
- **Settings:**
  - **Expected (Sim now):** at range, no Cone of Cold.
  - **High, at 10 yards:** two request edits. Rotation `tools/dps_report/asm_apls/mage__frost.cone_of_cold.apl.json` (the preset's rotation, the mage_frost template with its knobs, plus one Cone of Cold line right after the Missile Barrage line, ahead of the finisher and Frostbolt) and `distanceFromTarget` 10, on the preset's own talents (29 Arcane / 22 Frost, no Winter's Chill, Improved Cone of Cold or Cold Snap), so the row compares the preset with itself.
- **Sensitivity (180 s, 20k iterations, seeds 1 / 1000003, on the 2026-10-23 Frost request, 946.6 / 947.1):** High 947.9 / 947.6 (+1.3, +0.1%), about 12.6 Cone of Cold casts a fight. The preset at 10 yards without the cone is 950.7 / 950.9 (the bolts land sooner), so the cone itself costs about 3. The template's own placement (`coneOfCold=1,coldSnapCone=5`: Cold Snap, then Cone of Cold, right after the Ice Lance line) is 934.6 on the preset's talents. wowsims/forever's talents `05022050011003--053500030100331251` (Winter's Chill 5, Improved Cone of Cold 3, Cold Snap) with the cone are 898.7 on the preset's knobs and 913.4 on the row's earlier rotation; the preset's Frost points plus the three cone talents in place of Presence of Mind, Arcane Mind and Arcane Instability (`05522020031--053500030100331250`) are 887.4. Against the earlier deep Frost preset (820.7) wowsims/forever's build with the cone was +10.9%; the hybrid preset passes it at range.
- **Knob:** the request edit `apl=cone_of_cold;distance=10` (`run_assumptions.py`: an edit can set several request fields, `;`-separated).

### `mage_am_missile_barrage`: Arcane Missiles' missiles procing Missile Barrage (added 2026-10-25, one value since 2026-10-27)

- **Builds:** Arcane, Frost and Fire (Missile Barrage 2/2; Frostfire has none).
- **Sim now:** the missiles never proc Missile Barrage under Forever (`sim/mage/talents.go` applyMissileBarrage, OnSpellHitDealt returns under `IsForever()`).
- **Source:** client 70630's Missile Barrage tooltip (400588) drops "your Arcane Missile hits a ${$m1/4}% chance"; wowsims/forever 58fb6c0273 had turned the proc off on a developer's unlinked word. User ruling 2026-10-27: "Missile Barrage should collapse to a single value assumption, doesn't proc."
- **Settings:** one value, **No proc**. A reference row.
- **Sensitivity before the ruling (180 s, 3,000 iterations, seed 1):** no proc was Arcane −7.9% (982.3 → 904.4), Frost −3.0%, Fire −0.2% against the old 5%-a-missile setting.
- **Knob:** none (patch 0004's `mage_am_mb` is gone).

---

## Shaman

| Key | Label | Builds | Sim now | Low | Expected | High | Sensitivity |
|---|---|---|---|---|---|---|---|
| `sham_mw_ppm` | Maelstrom Weapon procs a minute (5/5) | all four Enhancement builds | every landed melee hit (2026-11-10) | | every hit | | settled by our logs (2026-11-10), one value |
| `sham_lb_31plus` (retired 2026-11-03) | Lightning Bolt 31+ ranks | Elemental, Elemental Mana Tide, Enhancement | ×1.12 (one value, resolved 2026-10-25) | = Expected | ×1.12 | = Expected | none left (one value; ×1.00 / ×1.38 last measured −0.2 to −1.9% / +0.5 to +4.2%) |
| `sham_es7_tuning` (retired 2026-11-03) | Earth Shock VII tuning | all four Enhancement builds, both Elemental builds | ×1.08 (one value, resolved 2026-10-25) | = Expected | ×1.08 | = Expected | none left (one value; ×1.00 / ×1.16 last measured 0 to −0.5% / 0 to +0.5%) |

### `sham_ftt_stack` (removed 2026-11-08; confirmed, user ruling)

**Removed 2026-11-08 (confirmed, user ruling).** The user tested on the beta (2026-11-08) that Windfury and Flametongue Totem replace each other, and the sim already does that. Before this, the row had one value ('stacks', user ruling 'assume it works') and later 'No raid shaman has it'.

### `sham_mw_ppm`: Maelstrom Weapon's proc rate

- **Round 70753 (2026-11-03):** the November 2 notes double Maelstrom Weapon's chance to trigger (spell 408498 still has no rate, so it stays server side). The sim now gives 4 a minute a point, 20 at 5/5, and the settings move to Low 10 (SoD's, the sim's before the notes), Expected 20, High 30. The text below is the history.

- **Builds:** Enhancement Level 60, Imp GW, Water Shield, Mana Tide (all 5/5). Lightning Bolt goes out only at 5 stacks and is about 7% of the damage.
- **Sim now:** 2 procs a minute a point, 10 PPM at 5/5, on any landed melee hit. `sim/shaman/talents.go:497-499` (TODO: "The tooltip has no proc rate, beta testing will have to measure it").
- **Source:** our guess (shaman_audit.md 2.7: "2 a minute a point, a guess"). The client leaves the rate to the server.
- **Why uncertain:** the talent needs level 34+, and no beta character can test it.
- **Weak evidence (2026-10-25, assumption audit):** wowsims/forever's efff659194 gives two proc-per-hit rates, 0.61 on a 3.6 sec weapon (about 10 PPM) and 0.27 on a 2.4 sec one (about 6.75 PPM), with no sample sizes or log. A plain PPM doesn't fit both points, so they don't settle the rate, and the row stays open (user decision 2026-10-25).
- **Settings:**
  - **Low, 5 PPM.** Half the analogues, for a Forever that spreads a weaker proc over its five ranks (1 a point). This is the weakest-grounded value in the inventory.
  - **Expected, 10 PPM (Sim now).** Season of Discovery's rune base rate (wowsims/sod `sim/shaman/runes.go`: "Base PPM is 10") and the 2-a-rank rate of the talent this one copies.
  - **High, 15 PPM.** As far above the base rate as Low is below it. Season of Discovery's 20 PPM (its 2024-02-20 hotfix for Windfury Weapon on a two-hander) was dropped: it was a rune hotfix that doesn't carry over (user ruling 2026-10-15).
- **Sensitivity (assumption sims, 180 s):** Low −2.9 to −3.2%, High +2.5 to +3.1%.
- **Knob:** `sim/shaman/talents.go:499`. Change `2*float64(...)` to `Assume("sham_mw_ppm", 10)/5*float64(...)`.

### `sham_lb_31plus`: Lightning Bolt's level 31+ ranks (resolved 2026-10-25, one value; retired 2026-11-03)

- **Retired 2026-11-03 (round 70753):** the November 2 notes put Lightning Bolt ranks 4 to 10 at 0.78 of Era's base, so the sim's rank 10 scale is 1.0 and the row and its patch 0004 knob are gone.

- **Resolved 2026-10-25 (one value, user ruling 2026-10-25):** ×1.12, the sim's value; ×1.00 and ×1.38 (last measured −0.2 to −1.9% and +0.5 to +4.2%) are dropped. The knob `sham_lb_31plus` stays in patch 0004. The history below is kept for reference.

- **Builds:** Elemental (Lightning Bolt about 65% of its damage with overloads), Elemental Mana Tide, and all four Enhancement builds (their Maelstrom Weapon Lightning Bolts are rank 10).
- **Sim now:** rank 10's base damage ×1.12 (`LightningBoltRank10DamageScale` in `LightningBoltBaseDamageAt`, `sim/shaman/lightning_bolt.go`; user ruling 2026-10-15, PR #21). The client's rank 10 is 189.92 to 211.68 plus 1.2 a level to 60.
- **Source:** client 70338 (the ForeverChanges downrank calculator reads the same).
- **Why uncertain** (rank tuning audit, "stale-shaped"):
  - Lightning Bolt is 0.61× Era at levels 26, 32 and 38, then 0.54 / 0.48 / 0.44 at 44 / 50 / 56.
  - At 60 it does 78 base a cast-second against 84 to 158 for the other classes' nukes.
  - Build 70291 raised the top playable rank 12% and no 31+ rank.
- **Settings:**
  - **Low, ×1.00.** The client.
  - **Expected, ×1.12 (Sim now, user ruling 2026-10-15).** 70291's raise on the same spell, applied to rank 10.
  - **High, ×1.38.** Held at the 0.61 ratio of levels 26 to 38.
- **Sensitivity (assumption sims, 180 s, against ×1.12):** Elemental Low −1.9%, High +4.1%; Enhancement Low −0.2 to −0.3%, High +0.5 to +0.6%. Elemental stays in the bottom third either way.
- **Knob:** `core.Assume("sham_lb_31plus", LightningBoltRank10DamageScale)` in `LightningBoltBaseDamageAt` (patch 0004).

### `sham_es7_tuning`: Earth Shock VII (resolved 2026-10-25, one value; retired 2026-11-03)

- **Retired 2026-11-03 (round 70753):** the November 2 notes make the shocks Era's, so the sim's rank 7 scale is 1.0 and the row and its patch 0004 knob are gone.

- **Resolved 2026-10-25 (one value, user ruling 2026-10-25):** ×1.08, the sim's value; ×1.00 and ×1.16 (last measured 0 to −0.5% and 0 to +0.5%) are dropped. The knob `sham_es7_tuning` stays in patch 0004. The history below is kept for reference.

- **Builds:** all four Enhancement builds (Earth Shock about 10% of the damage), and both Elemental builds, whose rotation casts no Earth Shock (0 change).
- **Sim now:** rank 7's base damage ×1.08 (`EarthShockRank7DamageScale` in `EarthShockBaseDamageAt`, `sim/shaman/earth_shock.go`; user ruling 2026-10-15, PR #21). The client's rank 7 is 293.07 to 308.93.
- **Source:** client 70338.
- **Why uncertain:** 0.66× Era at level 24, then 0.57 / 0.55 / 0.57 from 36 to 60 (rank tuning audit, "stale-shaped, mild").
- **Settings:**
  - **Low, ×1.00.** The client.
  - **Expected, ×1.08 (Sim now, user ruling 2026-10-15).** Halfway.
  - **High, ×1.16.** Held at 0.66.
- **Sensitivity (assumption sims, 180 s, against ×1.08):** Enhancement Low −0.3 to −0.4%, High +0.3 to +0.4%.
- **Knob:** `core.Assume("sham_es7_tuning", EarthShockRank7DamageScale)` in `EarthShockBaseDamageAt` (patch 0004).

---

## Druid

| Key | Label | Builds | Sim now | Low | Expected | High | Sensitivity |
|---|---|---|---|---|---|---|---|
| `druid_ooc_rate` | Omen of Clarity proc rate | Feral, Balance, Balance Wrath | 2 PPM at the swing speed; spells 2 × cast / 60 | = Expected | 2 PPM | = Expected | one value, kept for reference |
| `druid_rip_31plus` | Rip's level 31+ ranks | Feral | client | = Expected | client | Era; ≤30 trend ×1.13 (Higher) | +1.2% Era, +1.6% ≤30 trend (assumption sims, 180 s) |
| `druid_wrath8_tuning` | Wrath VIII tuning | Balance Wrath, Balance | ×1.085 (one value, resolved 2026-10-25) | = Expected | ×1.085 | = Expected | none left (one value; ×1.00 / ×1.17 last measured −0.2 to −0.8% / +0.2 to +0.8%) |
| `druid_predatory_discipline` | Predatory Discipline's Bite (added 2026-11-01) | Feral | the extra Energy's damage, none of it spent (one value) | = Expected | the tooltip, literally | = Expected | one value, kept for reference |

### `druid_ooc_rate`: Omen of Clarity's proc chance

- **Builds:** Feral (each Clearcasting is a free Shred), Balance and Balance Wrath (free Starfires; the Wrath build casts Starfire only on Clearcasting).
- **Sim now:**
  - Melee: 2 PPM (`sim/druid/talents.go:449`). Under Forever specials roll at the swing speed like white hits, 1.0 sec in Cat Form (`:468-469`); until 2026-10-23 they rolled at the equipped weapon's speed, 11.7% a special on a 3.5 sec weapon. Changed on wowsims/forever ca7b3ab462 and af6df6c0e4 (their issue #225: the weapon speed "is a game bug fixed in the next beta build"): Feral 8.49 to 6.16 Clearcasts a 180 sec fight, -10.4 DPS.
  - Spells: 2 × max(cast time, 1.5 sec) / 60 a cast (`:474`), an instant at 1.5 sec, as in wowsims/forever. Under Forever caster Faerie Fire rolls it too, though it deals no damage, and Faerie Fire (Feral) does not (`:496`, since 2026-10-23 on wowsims/forever 1a2f22fe3f and a51a807bf4: their logs list Faerie Fire in 23 of 365 procs).
  - Moonkin Form doubles the chance and halves the 10 sec cooldown (`:475-477`, `:482-484`).
- **Source:**
  - Melee: 1.12's rate, with Forever's specials at the swing speed (above).
  - Spells: our own guess (`:390-392`); wowsims/forever uses the same rate.
  - The Moonkin modifiers and the cooldown are the client's (16864).
- **Why uncertain:** the client leaves the chance to the server (notes.md, Druid).
- **Settings:**
  - **Expected, the sim's rate (Sim now).** 1.12's 2 PPM, the version Forever's baseline passive was ported from. The only value, kept in the report as a reference row (user ruling 2026-10-15).
  - WotLK's flat 6% a spell and the later expansions' 3.5 PPM were dropped. In the last assumption sims they moved the three druid builds −0.06 to +0.17% (6% a spell) and +0.24 to +1.44% (3.5 PPM), at 180 s.
- **Checked 2026-10-23:** wowsims/forever uses the same 2 PPM and spell formula, and rolls specials at the swing speed (ca7b3ab462, af6df6c0e4; our 25747a3950). Nothing argues for another rate, so the row stays one value.
- **Knob:** none since 2026-10-23 (the `druid_ooc_rate` knob for the dropped settings is out of patch 0004).

### `druid_rip_31plus`: Rip's level 31+ ranks

- **Retired 2026-11-03 (round 70753, standards 37):** the November 2 development notes raise Rip's base points and attack power part by about 25% on every rank (rank 6 to 18.75 + 31.9 a combo point a tick, above Era's 28), which settles the question. The assumption and its `druid_rip_scale` knob in patch 0004 are dropped. The history below is kept for reference.

- **Builds:** Feral (Rip 22 to 25% of the damage, at 4 combo points).
- **Sim now:** client per-combo-point values 8.5 / 12.7 / 18.2 / 25.5 at ranks 3 to 6. `sim/druid/rip.go:22-25`.
- **Source:** client 70338.
- **Why uncertain:** Forever's ranks up to level 30 sit above Era per combo point (4.4 / 7.2 against 4 / 7), but the 31+ ranks sit 6 to 9% below (rank tuning audit).
- **Settings:**
  - **Expected, the client (Sim now).** Expected moved to the client value (user ruling 2026-10-15).
  - **High, Era's per-combo-point values** (9 / 14 / 20 / 28). Forever's own ≤30 ranks are at or above Era, so Era is the floor of that design.
  - **Higher, the ≤30 trend, ×1.13.**
- **Sensitivity (assumption sims, 180 s):** Era +1.2%, the ≤30 trend +1.6%.
- **Knob:** `druid_rip_scale` scales `dmgTickPerCombo` of the ranks from level 36 in Rip's `tickDamage` (patch 0004; the ticks read attack power live since 2026-10-23, 20e6ce9f0f). ×1.13 gives +13.3 (+1.7%) on the old Feral request (3,000 iterations, seed 1, 180 s).

### `druid_wrath8_tuning`: Wrath VIII (resolved 2026-10-25, one value)

- **Resolved 2026-10-25 (one value, user ruling 2026-10-25):** ×1.085, the sim's value; ×1.00 and ×1.17 (last measured −0.2 to −0.8% and +0.2 to +0.8%) are dropped. The knob `druid_wrath8_tuning` stays in patch 0004. The history below is kept for reference.

- **Builds:** Balance Wrath (Wrath 59% of the damage) and Balance (14%).
- **Sim now:** rank 8's base damage ×1.085 (`WrathRank8DamageScale` in `WrathBaseDamageAt`, `sim/druid/wrath.go`; user ruling 2026-10-15, PR #21). The client's rank 8 is 91.57 to 102.43.
- **Source:** client 70338.
- **Why uncertain:** build 70009 multiplied every Wrath rank by 1.5, then 70291 retuned only ranks 1 to 5. Forever over Era is 0.42 at level 30 and then 0.36 / 0.34 / 0.36 (rank tuning audit).
- **Settings:**
  - **Low, ×1.00.** The client.
  - **Expected, ×1.085 (Sim now, user ruling 2026-10-15).** Halfway.
  - **High, ×1.17.** Held at 0.42.
- **Sensitivity (assumption sims, 180 s, against ×1.085):** Low −0.8% Balance Wrath, −0.2% Balance, High +0.8% / +0.2%.
- **Knob:** `core.Assume("druid_wrath8_tuning", WrathRank8DamageScale)` in `WrathBaseDamageAt` (patch 0004).

### `druid_predatory_discipline`: what Predatory Discipline does to Ferocious Bite (added 2026-11-01, one value)

- **Builds:** Feral (the cat takes it for Shifting Power, the row 7 talent under it). The duty build takes its base build's.
- **Sim now:** a Bite with Predatory Discipline deals its rank's damage a point of extra Energy (2.5 at rank 5, 22829) as without the talent, and spends only its 35 Energy (`keepsExtraEnergy`, `sim/druid/ferocious_bite.go`).
- **Source:** the launch realms' 2026-10-30 hotfix (wago.tools hotfixes, region 91, build 70707): spell 1328613, "Your Ferocious Bite ability no longer converts extra Energy into damage, but still deals extra damage based on your excess Energy." foreverchanges.pro: "Ferocious Bite no longer spends your extra Energy, but still deals extra damage for it." wowsims/forever reads it the same way (their `keepsEnergy`).
- **Why uncertain:** the talent's one effect is a dummy aura (aura 4) with base points 20, which only the server reads, and the tooltip names no number. The 20 could be a cap on the Energy counted, a share of the damage or something else; nothing says which.
- **Settings:**
  - **Expected, the tooltip read literally (Sim now).** The only value: any other reading would need a number no source gives (task rule: don't invent numbers). Kept in the report as a reference row.
- **Knob:** none.

---

## Rogue

No assumptions of its own. The rogue's scenarios are the shared ones:
- `flat_bonus_inside_pct` (Backstab, Ambush, Mutilate) was settled 2026-10-16 (see "Settled, not a scenario").
- **`wf_totem_offhand`:** every build dual wields in the Windfury Totem group. Est. −2 to −3% at its Low.

---

### `level_partial_resist` (added 2026-10-16 by the assumptions audit; resolved, one value)

**Removed 2026-11-08 (confirmed, user ruling).** The Nov 5-8 live logs had 0 partial resists in 1,389 hits on dungeon bosses (154 at +3 levels or more), 1,168 on dungeon trash above our level and 2,691 on world mobs above our level. Every partial came from mobs with a school resistance, in 10% steps. The sim has no level partials under Forever (`sim/core/spell_resistances.go`). The history below stays.

- **Builds:** every caster and hybrid (mage, warlock, priest, Elemental, Enhancement, Balance, Retribution); not the rogues, warriors or hunters.
- **Sim now:** Classic's 2% average partial resist per level above the caster on every non-binary spell, 6% against the level 63 boss (`AverageMagicPartialResistPerLevelMultiplier`, `sim/core/spell_resistances.go`, `spell.go`). notes.md said the sim drops it under Forever, but the code keeps it.
- **Evidence:** 0 partial resists in about 520 landed non-binary hits on normal beta mobs 3 to 5 levels up (shaman_audit.md 5.2 and beta_results.txt; the earlier "313" counted only part of the log). Classic predicts 18 to 30% of such hits partly resisted, WotLK's model about 75%. Mobs with a school resistance do partly resist, in 10% steps: Elder Cloud Serpents (Nature 58) took 20% or 30% off all 15 Nature hits. No boss or elite data, and no Blizzard note or bug report on level resists (research 2026-10-16, orchestration/assumptions_audit.md section 7).
- **Settings:** Low (the sim now) is Classic's 6% at +3, relabelled "bosses keep it", the only reading the beta leaves room for. Expected is none (the beta). A 10%-step setting isn't needed: step size changes the variance, not the mean, and WotLK's 5 resistance a level would give 4.5% at +3, close to Low. The default stays on the sim's value: the user asked for more verification (Q1, 2026-10-16), with the settling test in notes.md.
- **Sensitivity (10k iterations, seed 1, 180 s, None against 6%):** Fire +7.1%, Arcane +6.3%, Elemental +6.4%, Balance +5.4%, Destruction +5.2%, Affliction +5.3%, Ret +4.2%, Shadow +3.8%, Enhancement +3.0%, Frost 0 (Frostbolt is binary).
- **Knob:** none (one value; the knob was removed from patch 0004 on 2026-10-16, 44ae6ed56c).
- **Update 2026-10-23 (resolved):** settled as none (user ruling 2026-10-16), and wowsims/forever's logs agree (ed4b4e93e5: no level-based partial resist in thousands of hits on mobs 1 to 9 levels up). The resist from school resistance now follows wowsims/forever's model (R / (|R| + 9L), 10% steps, Spell Penetration adding damage past the resistance; see notes.md). Against the 0-resistance boss it moves only builds with Spell Penetration.

### Rows added 2026-10-16 (assumptions audit, orchestrator's request)

These were pending when added; c3c8167f20 (2026-10-16) gave them their knobs. `lock_pet_crit` is one value (the user's ruling on forever-bugs #331; wowsims/forever does the same, pets.go, with a TODO that it is not live yet). REPLACED 2026-11-25 by the user's ruling of that day, adopting wowsims/forever's EV-0081: the demon's spell crit is the warlock's, its melee crit its own 0.7% plus the warlock's "+X% critical strike" gear (three level 30 Succubus logs, 12 crits in 1,718 swings).

- **`lock_pet_crit`: do demons inherit the warlock's spell crit?** (all four warlocks)
  - Source: AidanZMoon on forever-bugs #331 (13 to 14 October). Demons "should be getting their master's spell crit as their own melee AND spell crit chance", and the scaling stays off until the demons' wrong base crit is removed.
  - The sim gives the demon no crit from the warlock. Low (default): no crit, the beta today. Expected: the warlock's spell crit, Blizzard's intent.
  - Swing: +2.1 to +2.4% at 180 s ("SoD plus crit", the last assumption sims before the 2026-10-15 review dropped that setting).
  - Knob: `sim/warlock/pet.go`, `makeStatInheritance`. When `core.AssumeOk("lock_pet_crit")`, add the owner's SpellCrit to the demon's MeleeCrit and SpellCrit.
- **`lock_stone_with_oil`: do Firestone or Spellstone and Wizard Oil stack?** (all four warlocks)
  - The sim stacks them (`sim/warlock/talents.go`: the stones use the shaman imbue and rogue poison enchant effect in client 70338). No beta test.
  - Low: one or the other. Expected (default): both. Swing: about −16 DPS a build (−1.5%) at Low (sim-status.md).
  - Knob: a request edit `no_weapon_oil` in `run_assumptions.py` that takes the Wizard Oil off the main hand consume.
- **`bleed_tick_crit`: how hard bleed ticks crit** (Feral, Arms, Arms vs Dragonkin, Subtlety and Subtlety vs Humanoid; resolved 2026-10-25, one value)
  - **Resolved 2026-10-25 (one value, user ruling 2026-10-25):** 200%, the sim's value. Client 70425's periodic-crit flag is on the bleeds, and wowsims/forever's OutcomeTickPhysicalCrit uses the physical crit multiplier, as the sim does. The 150% Low (last measured −0.6 to −6.3%) is dropped. The knob `bleed_tick_crit` stays in patch 0004. The history below is kept for reference.
  - Client 70425 gives Rip, Rake, Rend, Rupture and Garrote the periodic-crit attribute (SpellMisc Attributes_8 0x200). The sim crits them as melee, at 200%.
  - The only tick crits measured are spell ticks, at 1.5x (the shaman's Flame Shock).
  - Low: 150%. Expected (default): 200%.
  - Measured at Low (10k iterations, seed 1, 180 s): Feral 713.8 → 690.9 (−3.2%), Subtlety 634.6 → 624.9 (−1.5%), Arms 944.4 → 940.7 (−0.4%), Arms vs Dragonkin 982.4 → 978.7 (−0.4%).
  - Knob: `sim/core/spell_outcome.go`, `Dot.OutcomeTick`. For a Physical dot, multiply by `1 + (CritMultiplier − 1) × core.Assume("bleed_tick_crit", 1)` (0.5 for Low).

### `pal_soc_ppm` (added 2026-10-16 by the assumptions audit)

- **2026-11-01:** Unsealed Wrath's stored Seal of Command copies roll the same rate (`pal_unsealed_wrath`), so the twist builds lean on it more than before; not re-measured.
- **Builds:** the twisting presets (Level 60, sub Holy, the sub Holy Crusader duty copy and sub Holy vs Undead; the vs Undead twist build and the twist Crusader duty copy went on 2026-10-24). The Shock builds never use Seal of Command.
- **Sim now:** 7 procs a minute with a 1 sec cooldown (`SealOfCommandPPM`, `sim/paladin/soc.go`).
- **Source:** the client (1.60.1.70425, the aura options of 20375 and 20915 to 20920) gives the aura a 100% chance on melee hits, a 1 sec recovery and no procs-per-minute entry, so the server's script sets the rate, as in Classic. Classic and Season of Discovery use 7 a minute. No Forever beta log has counted the procs.
- **Settings:** Low 5 a minute, Expected 7 (Classic), High 9. Low and High are a symmetric bracket two procs either side, not measurements.
- **Sensitivity (paired 20k, 180 s, seeds 1 and 1000003):** Low −36 (−3.9 to −4.4%), High +35 (+3.8 to +4.3%) on every twist build. Shock 0. At Low, Shock's lead over twist at 180 s grows from 2.9% to 7.6%; at High twist is 1.2% ahead.
- **Knob:** `core.Assume("pal_soc_ppm", SealOfCommandPPM)` in `registerSealOfCommand` (patch 0004). wowsims/forever also uses 7 a minute, but on white hits only (seal_of_command.go `NewLegacyPPMManager(7, ProcMaskMeleeWhiteHit)`), not on every melee hit as the sim does; no log backs either.

## Settled, not a scenario

- **Off-hand factor of normalised Rage: ×0.5** (`warr_rage_oh`, Expected ×1.0 until 2026-10-16; the user ruled "Use 0.5, and remove other assumption values (keep assumption but locked to one value, 0.5)", so it stays in the report as a one-value row). Standards 21 kept 1.0 "until a test shows otherwise": a beta combat log with advanced logging (Arlewow's gist https://gist.github.com/Arlewow/a622100ad149f4fc31ddf95f9b3aab2c, linked from magey/forever-warrior issue 3, 20 September, level 13 warrior with a 1.8 sec main hand and 1.6 sec off hand dagger) shows 6.2 to 6.3 Rage a main hand swing (3.46 × 1.8) and 2.7 to 2.8 an off hand swing (3.46 × 1.6 × 0.5), glancing blows included, on about 50 and 60 clean swings (assumptions audit, 2026-10-16). The sim's `core.ForeverNormalizedRageOffHand` is 0.5 now; Dual Wield Specialization's 10% a point stays on top. Dual wield Fury 1055.0 → 961.1 at 180 sec (20k, seed 1; −94.4 on seed 1000003), the other warrior builds unchanged.
- **Extra Rage from critical white hits: +100%** (was `warr_crit_rage`, removed 2026-10-16 by the assumptions audit, orchestration/assumptions_audit.md).
  - Blizzard's 1 October beta development notes (us.forums.blizzard.com/en/wow/t/2360696, post 4, Warrior): "Players now generate 75% increased Rage when landing a critical strike with a basic attack", then in the same post "Additional Rage generated from landing Critical Strikes increased to 100% increased Rage (was 75%)". Kaivax's 2 October post (t/2369360) says the same.
  - The 8 October notes (post 5, Druid) raised Bear Form's crit Rage to the same 100% ("Was 75%").
  - The 75% Low was Blizzard's own superseded first number, so nothing is left to support it. The sim already gives +100% (`sim/warrior/warrior.go`, `AddCritDealtRageMultiplier(2)`), so no DPS moves.
- **Flat strike bonuses go inside the weapon percent** (was `flat_bonus_inside_pct` and `druid_shred_flat`, removed 2026-10-16 by the assumptions audit). Backstab, Ambush, Mutilate and Holy Strike carry their flat part on a normalized weapon damage effect (121), Shred and Claw on a weapon damage effect (58), each followed by a weapon percent effect (31); the server sums the flat part into the weapon damage and then takes the percent, which is what the sim does.
  - Measured: forever-bugs #208 (https://github.com/ClassicWoWCommunity/forever-bugs/issues/208, 2 to 7 October). A level 22 druid's rank 1 Shred hit 56 to 65 next to white hits of 19 to 24 on the same level 22 mob. Shred rank 1 is 155% weapon damage plus 24 in client 70338 (22 in 70425): (white + 24 × armor) × 1.55 gives about 56 to 64 at the mob's ~28% armor reduction, while 1.55 × white + 24 × armor tops out at 54. AidanZMoon (Blizzard) answered "it's a tooltip bug for the flat damage".
  - Blizzard's own text: Forever's Mutilate tooltip (1310707 and its ranks, unchanged in 70425) computes the flat part as `${$1310706m1*$1310706m2/100}`, the flat times the 75%. Client 70425 replaced Shred's stale "plus 180" (1.12's 80 × 2.25) with the raw `$s1`, and the 15 October notes call the Shred tooltip fix "just a visual bug. The damage is unchanged." So Forever's "plus N" tooltips print the flat part before the percent and aren't the damage rule.
  - Removed settings: Backstab / Ambush / Mutilate / Holy Strike "added after (tooltip)", and Shred +80 after and +180. The +180 has no source left now that the tooltip reads 80.
- **Seal of Righteousness's spell power: once, 12% a hit with a two-hander and 7.65% with a one-hander, flat per swing** (was `pal_sor_sp_double` and `pal_sor_sp_speed`, removed 2026-10-16, PR #54). Changed 2026-10-23 for the one-hander: 10%, and a weapon factor of 0.85 - 0.2 x max(0, 2.0 - speed), as wowsims/forever measured (49f94c9326: one-handers at 1.8, 2.2 and 2.8 fit 0.096 to 0.101 at 0 and 50 spell power, so the tooltip's 7.65% is wrong; 18 weapons from 1.7 to 3.7 for the factor). The presets hold two-handers, so no report number moves.
  - Blizzard's 15 October beta notes: "Fixed an issue causing Seal of Righteousness to gain almost twice as much benefit from Spell Damage than intended."
  - The client 70425 seal tooltip agrees: description variables 1023, `$2h = 0.12*$SPH` and `$1h = 0.0765*$SPH`, added once to the s3/87 to s3/25 base. Wowhead's Forever tooltip reads "(2068/87 + 0.0765 × SP) to (2068/25 + 0.12 × SP)".
  - It depends on one hand or two, not on the weapon's speed. Improved Seals multiplies all of it, and the target's damage taken bonus counts once.
  - The sim used to count 2 × 11% (Season of Discovery's tests). That was 46 to 51 DPS more at 180 s, and the proc spell's 0 would be 53 to 59 less.
- **Consecration's coefficient: 4.2% a tick** (was `pal_consecration_coef`, removed 2026-10-16, PR #54). Client 70425's damage spells (1280345 to 1280353) and Blizzard's 15 October notes both give 0.042. The 9.5% from 70338 and the old tooltip was a bug.
- **Windfury Totem's internal cooldown: 1.5 sec.**
  - User ruling 2026-10-13, standards 17; the sim already uses it (`sim/core/buffs.go:1827`).
  - The Forever client's 100 ms and Era's no cooldown are closed.
  - Its off-hand question stays open, as `wf_totem_offhand`.
- **Rage of the Farseer's cooldown: 3 min.** It was a guess in sim-status, but the client (1.60.1.70291) and Blizzard's 2026-10-07 deep dive both give 3 minutes (`sim/shaman/talents.go:553-555`).
- **Lava Burst's cast time and cooldown.** These are the client's 2.5 sec and 10 sec now, not WotLK's (shaman_audit.md 7.14). Its Flame Shock 20% is below the threshold; see the next section.
- **One +2% crit elixir a character** (standards 10). A second one would add 10 to 36 a build (Enhancement +36, warrior +11 to +15, Ret +12 to +15, warlock +20, the casters +10 to +21). Since 2026-10-23 the sim enforces the crit part (wowsims/forever 2c0fd57e68): only one elixir's 2% crit counts, so a second crit elixir adds only its 25 of a stat, and those numbers are what the crit would add if Forever let it stack.
- **No Ahn'Qiraj book ranks** (standards 8a). With them: Frost +50, Arcane +30, Fire +17, warlocks +7 to +13, rogues +13 to +18, Fury +22.6, Balance +13. A scenario would be `env.IncludeAQRanks()` flipped, if the orchestrator reopens it.
- **Pets and demons take no player buffs** (standards 14; client flag SPELL_ATTR3 0x100, forever-bugs #27).
- **Windfury Weapon rank 4: 333 attack power at 60.** wowhead's 433 is its level 68 value (`sim/shaman/windfury_weapon.go:16-22`).

## Considered and left out

These are below the 0.5% threshold, client-sourced, or have no sensible range.
- **Ferocious Bite on a miss** (added 2026-10-23, settled 2026-11-15). An avoided Bite gives back 80% of its 35 Energy and keeps the extra Energy and the combo points, as the client's ATTR_EX_1_DISCOUNT_POWER_ON_MISS on every Bite rank says and wowsims/forever's 0384d8f98c measured on a 1.60.1.70862 log (five avoided Bites cost 6.1 to 6.7 Energy). From 2026-10-23 to 2026-11-15 the sim refunded nothing (their c742250b22, then c91498c01). The two differ by well under 1 DPS on the Feral preset, so it is no row.
- **Twist of Light keeps one Echo at a time** (added 2026-10-23). wowsims/forever's a9392a4b5c and e7f7cad34e are a modelling reading, and the tooltip (1310735) reads the same way (8e7a7c9639). Only the Crusader duty rotations hold two Echoes, and they lose 2.7 to 3.0 (0.3%); the other presets don't move.
- **Shadow Weaving on the target** (checked 2026-10-23). Not an assumption: 5d38d2ca10 put the stacks on the target, counted on each hit and tick, as wowsims/forever's talents_shadow.go does (aura 270 on 15258). It moved the Shadow golden by +0.1%.
- **Lava Burst's Flame Shock 20%: add or multiply with Call of Flame** (1.35 or 1.38; `sim/shaman/lava_burst.go:9`, `:67-69`).
  - This is one of the round's examples, but it is about 0.3%: Lava Burst is about 14% of Elemental's damage, and the difference is 2.2% of that.
  - Season of Discovery's sure crit is not a candidate: Forever's tooltip says 20% more damage.
- **Rip and Ferocious Bite attack power** (server side; `sim/druid/rip.go`, `ferocious_bite.go:118`): no sensible spread. Since 2026-10-23 Rip's ticks read attack power live (wowsims/forever's rip.go). Since 2026-11-22 Rip's share is measured: 0.0114 of attack power a tick a combo point, the fifth counted as the fourth, outside the Nov 2 scale (wowsims/forever's EV-0031 to EV-0036 logs, 2026-11-07 to 12, ranks 1 to 5; user ruling 2026-11-22), where the sim had 0.01 × 1.25. Rake's tick takes their measured 0.065 the same way (was 0.055 × 1.25). Bite is 7% of the damage.
- **Ignite: no cap (Season of Discovery) or a stop after 5 crits (Era).** Five crits inside one 4 sec window is rare at the presets' crit, under 0.5% for Fire and Frostfire.
- **Premeditation out of Stealth** (Subtlety, −7.7 if it needed Stealth). Client 14183 dropped the stealth-only attribute, and ForeverChanges reads it the same way. Preparation's reset list is Classic's.
- **Deadly Poison re-snapshot on each application.** It measured +6.3 on an old Mutilate set, but what still feeds it on the final builds is unclear. Likely under 0.5%.
- **Percent talent modifiers: add or multiply** (rogue Improved Eviscerate × Aggression, Opportunity × Aggression; the warlock adds). +0.7 on Sinister Strike; under 0.5% everywhere.
- **Whirlwind's off-hand strike.** Blizzard's 1 October notes made it baseline; only its exact form (normalized off hand, 50%, Dual Wield Specialization) is server side, about 1% of Fury in total.
- **Weaponmaster's 200 ms internal cooldown, Heroic Strike counting for Unbridled Wrath.** All small or unknowable without a log. (Deep Wounds' tick timer was on this list until 2026-10-23: wowsims/forever's log, c4a5402aa9, shows a refresh keeps it.)
- **Dark Sacrifice's mana** (Undead priests). Shadow never runs out of mana; it only moves the Smite race table, where Undead leads the Gnome by 5.5.
- **Shadow Word: Death, Demonic Pact, Wrack, Incinerate's base, Sniper Shot, Light's Vigil, the other 31-point capstones.** Forever's own values, untested, with no analogue to give a range.
- **Arcane Shot and Aimed Shot cooldown sharing, Auto Shot through casts, Expose Prey, Lacerate, Lacerating Strikes.** Beta-tested or client data, or under the threshold.
- **Elemental Focus on low ranks, Searing Totem's reach from range, Elemental Devastation's size** (the client curve). All under 0.5%.
- **Downrank penalty size at 60** (was `downrank_penalty`, removed 2026-10-15). Forever cuts the spell power of a rank learned more than 17 levels below you (foreverchanges' 5% a level, measured on heals to level 30). Only Smite's and Elemental's low-rank fallbacks could feel it, and all three settings (10% a level, 5%, none) gave the same DPS on all three builds at 120, 180 and 300 s. Smite's fallback is rank 7, learned at 46, inside the 17 levels. The priest's spells keep the 5% rule (`downrankCoefficient`, `sim/priest/priest.go`). Reopen it if a preset starts casting a rank learned before level 43.
- **Tiger's Fury's scope** (was `druid_tf_scope`, removed 2026-10-15). Forever removed Tiger's Fury (Blizzard's Druid deep dive; nothing in client 70338 grants it).
- **Arcane Blast's stack bonus on Arcane Missiles** (was `mage_ab_on_missiles`, removed, user ruling 2026-10-15). The sim keeps the tooltip's 10% a stack on Missiles (`ArcaneBlastStackBonus`, `sim/mage/arcane_blast.go`). The client's stack buff 400573 leaves Missiles out, and Season of Discovery's 400586 (15% a stack) is still in the client; the scenario's settings were 0 / 10% / 15% (−9.48% / 0 / +4.74% on Arcane in its last assumption sims).
- **Decimation's damage part** (was `lock_decimation`, removed, user ruling 2026-10-15). The sim keeps the tooltip's 3% a point under 35% health (`sim/warlock/talents.go`); the client's effect holds 0, which measured −1.08% on Demonology in the last assumption sims. Since 2026-10-23 it is a factor on the two spells' hits from the moment the fight reaches 35% (the SPELLMOD_DAMAGE row wowsims/forever reads, 3 / 6% in the 70338 trait curve), the same numbers as the target-side multiplier it was.
- **Settings dropped in the same review** (user ruling 2026-10-15): Ice Lance's 0.143 (WotLK; the client's 0 came back as Low in a later ruling the same day; 0.143, The Burning Crusade's 1/7 that wowsims/forever uses, replaced the 0 as Low on 2026-10-25), the demon's "Nothing" and "SoD plus crit" scaling, Incinerate's "base damage only", and Omen of Clarity's 6% a spell and 3.5 PPM. `lock_incinerate_bonus` and `druid_ooc_rate` stay as one-value reference rows.
- **Shadow Oil and Frost Oil proc damage** (was `oil_proc_damage`, removed, user ruling 2026-10-15). The sim keeps Forever's tooltip damage (Shadow Oil 63 to 71, Frost Oil 39 to 43; `sim/core/consumes.go`). Era's ranges, which the server formula with the spells' unchanged SpellLevel would give, measured −0.06 to −0.08% on the Retribution and Enhancement builds.
- **Arcane Shot and Serpent Sting attack power shares** (was `hunter_shot_ap_shares`, removed, user ruling 2026-10-15). Since round 70753 (2026-11-03) the sim uses the November 2 notes' 15% and 5% a tick (`sim/hunter/arcane_shot.go`, `serpent_sting.go`): no client or hotfix row shows the shares, which are server side, so they are notes-only values (`orchestration/round_70753/hunter.md`). Before that, the forever-hunter wiki's 10% and 3% a tick (PR #22); the combat-log fit's 11% / 3.5% was within the fit's ±10%.
- **Settings dropped in the same pass** (user ruling 2026-10-15): Consecration's "split parts" 10.55% and Maelstrom Weapon's 20 PPM (replaced by 15 PPM).
- **The encounter itself** (level 63, 3731 armor, Humanoid). This moves every spec, but it is an encounter setting, not a spec assumption.

## Where no sensible range was found

These entries have only two sensible settings (High = Expected): either the evidence gives two readings and nothing beyond them, or the higher value is the sim's own.
- Two settings, a Low and Expected: `mage_imbue_scrolls`, `lock_stone_with_oil`, `natural_flask_zone`. `druid_rip_31plus` has no Low (the client is Expected) and two above.
- One value (reference rows): `wf_totem_offhand`, `pal_soc_wf` (No since 2026-11-17, matching the code; its knob is gone), `warr_rage_oh`, `lock_incinerate_bonus`, `lock_pet_crit`, `druid_ooc_rate`, `land_mine_swing`, the six resolved 2026-10-23 (`lock_pet_scaling`, `lock_demon_melee`, `hunter_pet_scaling`, `hunter_trap_ap`, `pal_2h_spec_holy` (retired 2026-11-22), `warr_dt_rage_mods` (the stance rule since 2026-11-25)), `hunter_pet_speed` (settled 2026-10-25), and the 16 resolved by the user's rulings of 2026-10-25: `priest_sf_tick_crit`, `priest_smite8_tuning`, `lock_bod_coef`, `pal_31plus_ranks`, `warr_rage_k` (flat), `warr_rend_ap`, `warr_dt_rage_k`, `hunter_cobra_damage`, `hunter_crit_per_agi` (Classic's at 60), `hunter_raptor_31plus`, `mage_frostbolt10`, `mage_cone_of_cold`, `sham_lb_31plus` and `sham_es7_tuning` (both retired 2026-11-03), `bleed_tick_crit`, `druid_wrath8_tuning`; and `mage_ice_lance_coef` (0.11, wowsims/forever's logs, user ruling 2026-11-22).

Weakly grounded values:
- `sham_mw_ppm` Low (5 PPM) until 2026-11-03: no analogue below 10. Since then Low is SoD's 10.
- The halfway values of the rank-tuning entries (`priest_smite8_tuning`, `hunter_raptor_31plus`, `mage_frostbolt10`, `sham_es7_tuning`, `druid_wrath8_tuning`): a judgement between "client as is" and "held at the ≤30 ratio", kept as their one value by the user's ruling of 2026-10-25.

No sensible range at all: Ferocious Bite attack power (Rip's measured since 2026-11-22), and the untested 31-point capstones (listed above).
