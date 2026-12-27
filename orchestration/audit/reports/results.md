# Results pass 138 (master 092384d94, 2026-12-27)

Read the re-sim's outputs (builds.json and raw packs, old = fa9a1d54a). No second full sims; one A/B for results-20261227-1.
Not run: the published-vs-own-run check, drift and unread-field checks (they need their own run).

## Moves over 1%, from the per-action breakdowns

| Builds | Move | Cause |
|---|---|---|
| Enhancement (4) | -4.0 to -4.2% | Shadow Oil -21.4, Dragonbreath Chili -18.6 DPS (aa73820ae, no spell power); Stormstrike -4.7 (9b2bf8b73 weapon speed) |
| Ret, Sub Holy (7) | -4.1 to -4.5% | Oil -22 to -24, chili -20 to -22; Judgement-side rules (1fc3cd6c6, eb1802fc6) |
| Shock Ret (3) | -3.5% | Oil -17, chili -14 |
| Subtlety | -2.9% | Death Mark -27.6 (abef05501, Coup de Grace counted once, no Windfury) |
| Fury (3) | -2.0 to -2.3% | Heroic Strike 29.8 -> 22.5 casts (9f18ca9cf, f1ce54791 Rage); Windfury aura rule |
| Arms | -1.3 to -1.4% | Windfury aura rule, Rage |
| Feral | -1.5% | form specials roll no procs (790380430): Crusader uptime, weapon proc |
| Balance Wrath, Smite | -1.4 to -1.5% | top-rank damage (c26a35e07) |
| Shadow | -1.4% | Mind Flay wait (a52c7907a), fewer casts |
| Affliction | -1.4% | Bane of Agony -14.3 (a3bce45df, f467f5867) |
| Demonology | +1.2% | Succubus melee +12 (demon attack power, ae9a3f79b) |
| Beast Mastery | +1.1% | pet melee +8, new weapon proc 1309005 +7 |
| Arcane, Fire, Frostfire | +5.3, +4.8, +2.0% | Dec 22 hotfix damage (492e8298f), hits +5 to 6% |

The Stormstrike hold and the Arcanum change are not what moved Enhancement.

## Tanking and Healing

Boss cuts (eaf415a17): DTPS -6 to -10%, healing needed -9 to -29%, tank healer carry +26 to +37% with HPS down, raid healer carry +11 to +12%.
Protection Paladin DPS -5% and Safe DPS -4 to -5%: it takes chili (presets.ts:178), which lost its spell power, plus the Holy Shield rules (no per-action data in the bench pack, so inferred).
Warrior tank DPS -0.3 to -1.1%, Safe DPS -1.5 to -2.3%. Warden moved to Tauren (9a0d28a2f, first regeneration since).
