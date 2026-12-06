# Mechanics pass 126 (2026-12-06, master d7ac19d25, client 1.60.1.71309)

Why due: gate, master 6 watched files changed since 001cdfc3c. Quiet: no new finding.

## Get current

| Source | Newest | New? |
|---|---|---|
| Client (gate) | 1.60.1.71309 | no (TASKS.md notes 71319 hotfix rows in regions 1-5 only, no build on wago.tools) |
| Dev notes t/2360696 | 8 posts, last 2026-11-04 19:35Z | no |
| Hotfixes t/2403040 | post 17 in JSON, last 2026-12-05 02:13Z (December 4) | no; Dec 7 wave not posted |
| Blue post t/2438971 | staff posts #1 (edited 21:11Z) and #537 only | no |
| Blue tracker | Kaivax 2026-12-05 02:13Z; later Forever-unrelated (Midnight) | no |
| Daily update | e0a496a4d TASKS.md: 71309 pull, ledger DW Spec rows, Dec 7 checks; no forever-update merge | nothing for shared mechanics |

## Commits triaged (`001cdfc3c..d7ac19d25`, sim Go and mksettings)

| Commit | Change | Verdict |
|---|---|---|
| d3a6d1874 | Shadowmeld no longer counts as stealth (rogue IsStealthed, druid Stealthed, racials_forever.go comment) | Correct, tier 1. 71309 SpellShapeshift: Ambush 11267 / Garrote 11290 / Cheap Shot 1833 need ShapeshiftMask 0x20000000 (Stealth form 30, Stealth 1787 #0 aura 36 misc 30); Shadowmeld 20580 has only aura 16 and 103. Ravage 9866 / Pounce 9827 (mask 1, cat) settled by the 2026-11-10 hotfix. No other IsShadowmelded user on master. Verdicts row updated. |
| b02ddefd1 | Set bonuses forced on / off (Player.set_bonuses_on/off) for BiS effects files; item_sets.go, character.go | Tooling only: with both lists empty applyItemSetBonusEffects applies the worn bonuses as before; no formula moves. |

## Open findings

All six open findings unchanged (no commit touches Maelstrom Weapon, consumes.go Healthstones, judgement.go,
Talisman 22678, Sayge's fortunes, cast.go hasSpellGCD, or druid tuning_70753.go). -4 waits on the Dec 7 hotfix post.
