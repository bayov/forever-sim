# Results pass 116 (master 9c69e1c64)

Trigger: sim/common/enchant_effects.go (Revelation hotfix of 2026-11-25: area spells roll once per wave, a channel's first tick spends the charge).

Shared run (68 builds, 20k, seed 1) vs published: only Revelation casters move.

| Build | published | run | move |
|---|---|---|---|
| priest__shadow | 861.7 | 845.1 | -16.6 (-1.9%) |
| priest__shadow-holy | 819.3 | 803.8 | -15.5 (-1.9%) |
| mage__arcane | 834.0 | 826.0 | -8.0 (-1.0%) |
| warlock__affliction (and duties) | 945.1 | 940.4 | -4.7 (-0.5%) |

Paired check: binary e1d0bdad9 (parent) on the same requests gives 861.3, 819.1, 833.3, 945.5, all within 0.7 of published, so the commit explains the whole move. Direction fits the rule: fewer channel ticks crit. Everything else within 1.6 of published (noise). Needs the report re-sim; no finding.
