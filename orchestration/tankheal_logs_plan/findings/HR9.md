# HR9: Prayer of Mending and Prayer of Healing crit 1.6 times as often (measured, unexplained, provisional)

**Status: provisional.** The user's ruling (2026-12-21): "add the 1.6x rule but add it as something we need to
eventually verify and understand". The sim plays it under Forever (`priest.ForeverPrayerCritMultiplier`,
`sim/priest/healing.go`; test `TestForeverPrayerCrit` in `sim/priest/healing/prayer_crit_test.go`). It is listed under
"Open: verify and understand" in docs/healing_sim.md.

HR7 found Prayer of Mending (PoM) critting about 11 points more than the same priests' other heals. This follows it
up: more logs, other spells, the sheet's crit, the form of the boost, and every explanation we could test.

## The rule in the sim

Every heal of Prayer of Mending (each charge) and Prayer of Healing (every rank) rolls its crit when it lands at

    min(100%, 1.6 × (the crit chance the sim gives it without Inner Focus) + 25% if Inner Focus is up)

"Without Inner Focus" holds everything else the sim already gives the heal: Intellect, crit rating, Holy
Specialization, the school bonus, Renewed Hope on a Weakened Soul target. PoM keeps its amount from the cast and
rolls with the priest's mods at the heal (HR7). No other heal changes.

## Evidence

### PoM against the same priests' other heals

Crit-rate difference in points, PoM minus the same priests' other direct heals (paired by priest and fight).

| Source | Dates | PoM heals | PoM − other heals |
|---|---|---|---|
| Warcraft Logs (HR7 sets) | Dec 12-16 | 3,884 | +11.0 |
| Warcraft Logs (new fetch, `pomcheck/`) | Dec 17-21 | 6,642 | +10.2 ± 1.2, no trend by day |
| The user's own raw combat logs | Nov 8 - Dec 12 | 8,720 | +8.6 ± 0.9 (Dec 1-9 dips to +4.9) |

### Only the prayers

| Spell | Raw logs | Warcraft Logs |
|---|---|---|
| Prayer of Mending | +8.6 (n=8,720) | +10.2 to +11.0 (n=10,526) |
| Prayer of Healing | +7.9 (n=2,339) | +10.9 (n=942) |
| Renew ticks, Penance, Chain Heal, Riptide, Light's Vigil, Bloom, Libram proc heals, Holy Strength | ≈ 0 | ≈ 0 |

### Against each priest's sheet crit

The sheet: Intellect / 59.5 + crit rating / 7 + Holy Specialization (`pomwhy_talents/`, the priests' gear and talents
from the logs).

| Heals | Raw logs, measured − sheet | Warcraft Logs, measured − sheet |
|---|---|---|
| Direct heals | +2.5 (both sources together) | |
| Prayer of Mending | +10.6 | +14.7 |
| Prayer of Healing | +10.2 | +9.7 |

So the prayers are boosted; the direct heals aren't held down.

### The form

Per-heal likelihood over each priest's sheet crit (n=7,953 heals without Inner Focus, `pomwhy_talents/`, the
model fits from `an4.py` on):

| Model | Log-likelihood |
|---|---|
| × 1.625 (best multiplier) | −4036.7 |
| flat +8 points | −4047.1 |
| two independent rolls (1 − (1 − c)²) | −4061.0 |

Inner Focus (n=103 PoM heals with it up): 48.5% crit. Inner Focus's 25% added after the ×1.6 predicts 45.6%;
inside the multiplier (1.6 × (c + 25%)) predicts 61%. So the sim adds it after.

## Ruled out

| Hypothesis | Result |
|---|---|
| A logging artifact | crits sit at exactly 1.5× the heal (HR7) |
| One roll per cast | each heal rolls on its own (HR7, dispersion ≈ 1) |
| The bearer, the trigger, the jump number, buffs | no effect (HR7) |
| Client class masks and attributes | nothing touches the prayers' crit; Prayer of Healing's attributes equal Flash Heal's (`pomwhy_spells/`) |
| Talents | Holy Specialization by rank, Inner Focus, Holy Reach, Holy Binding: none explains it. Renewed Hope: every PoM priest has rank 0; it works as written on direct heals and Penance on Weakened Soul targets only, and the prayers show no Weakened Soul effect |
| Gear | no item text names either prayer's crit (`pomwhy_talents/b5.py`) |
| Web search | no mention for Forever, Season of Discovery or Wrath; SoD's February 2024 PoM fix was a healing double-dip, not crit |

## Open: verify and understand

- **The cause.** Likely a server script; no client field, talent, item or note explains it.
- **Flat or ×1.6.** The two fit only 10 log-units apart; they differ for priests far from the logs' ~15-20% crit.
- **Renewed Hope on Prayer of Healing.** A weak sign that rank 5 adds about +6 points to PoH (2σ, n=208).
- **The Dec 1-9 dip** in the raw logs (+4.9).

## Scripts

Copied from the analysis scratch (they read pickles and JSON left there, not committed):
- `HR9/pomcheck/`: the Dec 17-21 Warcraft Logs fetch (`list*.py`, `metas.py`, `fetch.py`, `raw.py`) and the paired
  rate (`stat.py`); `metas.json` lists the reports and kills.
- `HR9/pomwhy_spells/`: every heal's crit by spell and caster (`agg.py`, `an.py`, `cmp.py`, `b.py`).
- `HR9/pomwhy_talents/`: the raw logs' parse (`parse*.py`, `names.py`), talents and gear per priest (`wclci.py`,
  `wclpd.py`, `b*.py`), the sheet crit and the model fits (`an1-an12.py`, `c1.py`).
