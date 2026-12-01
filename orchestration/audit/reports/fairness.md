# Fairness pass 69 (2026-12-01, master 9c69e1c64)

Range 56d0bfbc..9c69e1c64: the Revelation hotfix (9c69e1c64, sim/common/enchant_effects.go: a channel's first
tick spends the charge and only that tick crits; an area spell rolls once per wave; Blizzard hotfix 2026-11-25),
a notes.md line (e1d0bdad9) and the mechanics audit commit. Scoped pass: the shared report run (20k, seed 1) plus
an enchant swap on the three channel casters; no race re-sweep (the change is a weapon enchant on six report
builds, not shared core code). Baseline stays 2af970d74. Two findings.

## Published against current (/tmp/audit-work/runs/vs_published.txt)

| Build | Published | Current | Move |
|---|---|---|---|
| priest__shadow | 861.7 | 845.1 | -16.6 (-1.93%) |
| priest__shadow-holy | 819.3 | 803.8 | -15.5 |
| mage__arcane | 834.0 | 826.0 | -8.0 |
| warlock__affliction-duty-recklessness | 929.6 | 924.7 | -4.9 |
| warlock__affliction-duty-curse | 935.3 | 930.5 | -4.8 |
| warlock__affliction | 945.1 | 940.4 | -4.7 |

Everything else within 1.6 (noise). All six are Revelation wearers with a channel (Mind Flay, Arcane Missiles,
Drain Life / Soul); Revelation builds without one (Destruction, Demonology, Balance, Smite) moved under 1.2. The
cause is the hotfix, not a leak. Ranking (base builds): Shadow 16 -> 18, Arcane 20 -> 21. fairness-20261201-1.

## Weapon enchant after the hotfix (20k, seed 1, report request with the enchant swapped)

| Build | Revelation | Mighty Intellect | None |
|---|---|---|---|
| priest__shadow | 845.1 | 841.1 | 838.1 |
| mage__arcane | 826.0 | 804.4 | 793.3 |
| warlock__affliction | 940.4 | 942.6 | 939.2 |

Affliction should now take Mighty Intellect (+2.2): fairness-20261201-2. Weapon - Spell Power (2504) is out (MC).

## Results auditor

findings/results.md has nothing open; no duplicate. mechanics-20261126-5 (the hotfix not modelled) is what
9c69e1c64 addresses; its owner should resolve it.

## Not done

Race sweep for the six moved builds (the Shadow and Arcane best-race findings, fairness-20261124-2 / -20261126-2,
may shift by a point).
