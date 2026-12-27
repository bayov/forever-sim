# Mechanics pass 134 (2026-12-27, master b0fbf9381, client 1.60.1.71619+hf)

Result: findings (5 new: 1 medium, 4 low). 5 earlier open findings resolved on master; 9 stay open.

## Get current

| Source | Read | New |
|---|---|---|
| Client build | state 71346; gate reports 1.60.2.71567 (PTR, excluded); live 1.60.1.71619 + pushes 115234 / 115238 | 71346 -> 71619+hf diffed by spell, shared rows below |
| Sim Go / mksettings commits since bdc5bc098 | `git log` by sha, `sim/core sim/common tools/rotopt/mksettings` | 87 commits; b0fbf9381's five and every Dec 22+ shared one read; Dec 9-21 ones checked for their source |
| Daily update | TASKS.md / update_ledger.md since bdc5bc098 | 71619 inputs (eff10ebd8), SHR-71619-08 (aura 65), Dec 15 class tuning, "Check the 71619 spell changes" still open in TASKS.md |
| Forum t/2403040 | posts 22-29 (Dec 9 to Dec 18, Kaivax; newest 2026-12-19T01:17Z) | shared lines below |
| Forum t/2457893 | Mage Tuning Incoming - December 22 (Kaivax 2026-12-21T18:54Z, edited 18:59Z) | mage only (class auditors) |
| Forum t/2455660 | A Letter From the WoW Forever Team (2026-12-19) | no mechanics |
| Forum t/2360696 | the development notes thread now answers "not found" | none readable |
| Blue tracker | forum search for Kaivax posts after Dec 18 | the three threads above |

## b0fbf9381 (client 71619)

| Change | Client 71619+hf | Verdict |
|---|---|---|
| Arcanum of Rapidity 1% casting haste (d2f7cc984) | 22841 aura 319/140 -> 342/65, bp 1 | right |
| Minor Haste casting haste (43f2904bd) | 13928 aura 65 bp 1 | right |
| Aura 65 doesn't stack (43f2904bd) | the aura type's name, no Forever log | reading; Spellstone, Nature's Grace, Warchief's Blessing left stacking: mechanics-20261227-2 |
| Item swaps: enchant cast speed apart | itemCastSpeed item only, enchants via AddCastSpeedNotStack | consistent |
| Eureka! on Arcane Wrath (1799a38f6, becd6682f) | 1259817 mask word 1 4096 -> 36864; Arcane Wrath word 1 0x8000; percents -10 / +10 / +10 | right; notes.md:334 stale (mechanics-20261227-5) |
| Zulian Slicer casts 24251 with no spell power (f18470164) | bp 84, Variance 0.2857, coefficient 1 -> 0; ItemEffect 102799 | right |

Aura 65 A/B (Troll, Berserking, 10k iterations, seed 1, `$AUDIT_WORK/mechanics/aura65_rest_not_stack.patch`):

| Request | master | patch |
|---|---|---|
| warlock__destruction (Troll) | 1015.83 | 1014.06 |
| druid__balance (Troll) | 978.52 | 974.72 |
| warlock__affliction (Troll) | 987.29 | 987.29 |

## Client 71346 -> 71619+hf, shared rows

| Row | Sim |
|---|---|
| Touch of the Grave 1260189 / 1260198 / 1260201 bp 5 -> 4, heal amplitude 1.25 | 4% since the Dec 8 hotfix |
| Mana Tide 88/133/197/290 -> 110/166/246/363 | ManaTideTotemDec15ManaRestore |
| Power Infusion 10060 effects 2 / 3 on the caster (post 26) | not modelled: mechanics-20261227-4 |
| Tier 1 4P aura 131 (ranged AP vs creature type) bp 36 (post 29) | melee only: mechanics-20261227-3 |
| Dragonbreath Chili, Blessing of Shahram, Bloodfang, Zulian Slice coefficient 1 -> 0 | aa73820ae, f18470164, already 0 |
| Elixir durations 30 -> 60 min; blessings / buffs Attributes_2 0x100 | no fight effect |
| Forever Warchief's Blessing / Might of Stormwind 1304594 / 1304678 aura 342 + 65 | ranged haste missing: mechanics-20261227-1 |

Warchief's Blessing ranged A/B (outside_raid, buff on, 5k iterations, seed 1, `$AUDIT_WORK/mechanics/wcb_ranged_haste.patch`):
Marksmanship 1140.91 -> 1224.51, Beast Mastery 1165.34 -> 1222.72.

## Hotfix posts 22-29: shared lines

| Post | Line | Sim |
|---|---|---|
| 22 (Dec 9) | world buffs in capitals; Lesser Deflection +5 | no fight effect; 2ceb89b47 |
| 24 (Dec 11) | elixirs 30 min -> 1 h | no fight effect |
| 26 (Dec 15) | Mana Tide +25%; Power Infusion on the priest too; Spirit of Eskhandar 4P fixed | sim; mechanics-20261227-4; b3e6fd160 |
| 28 (Dec 17) | Arcane Wrath and Eureka!; Rain of Fire no haste | 1799a38f6; Rain of Fire not hasted in the sim |
| 29 (Dec 18) | creature AP set bonuses reach ranged AP | mechanics-20261227-3 |

## Dec 22-27 shared code (log-sourced user rulings, checked for implementation)

9fd0576fa binary miss with penetration (resistance <= 0 only), 051386411 SpellFlagMagicGCD, f9ffe8063 Windfury AP
inside castExtraAttack, 38203a777 PI hold under Arcane Power, 20206af15 KeepsDurationUnderHaste (floor ticks, channel
waits for its end), d77cb9954 SpellFlagBinaryPartialTicks, 02999cb9d chili needs damage, 790380430 feral totem
hits flag restored by defer, 28b1da6b9 SpellFlagNoTouchOfTheGrave, 2d2b95ab4 OnAreaChannelCastHit. No bug found.

## Resolved this pass

| Finding | By |
|---|---|
| 20261118-2 hasted GCD by school | 051386411 |
| 20261204-1 Sanctified Judgement refund | 18a4b13be |
| 20261206-2 Improved Mind Flay 35% | aa459da50 (logs) |
| 20261206-3 rogue AP shares | 48de4da6f |
| 20261207-1 notes.md Windfury glance | b2875b804 |

## Open items left

- TASKS.md "Check the 71619 spell changes against the sim" (268 spells, class rows) is the client update / class
  auditors' work; this pass read only the shared rows.
- dacbe0710 (Hyjal bench bosses) is tank and healer data, not read.
