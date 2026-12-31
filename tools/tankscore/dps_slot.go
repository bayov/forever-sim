package tankscore

// DpsSlot is a raid DPS member's DPS: what a healer slot costs, since a healer on the tank takes the
// place of a DPS player (Objective.DpsSlot). It is the DPS Report's median DPS, 1,026 over its 37
// presets (builds.json less the duty and encounter variants; all 68 rows give 1,027), run
// 20261213-27010c8, measured 2026-12-14 and rounded to 1,030. It was 900 before, a guess. The
// tank tools' flags (tankbench -dps-slot, rotopt -tank-dps-slot), abtest, the DPS Report's tank
// pages (tools/dps_report: bench_races.py reads these constants from this package's source, and
// tankheal_text/tank.md shows them) all take it from here.
const DpsSlot float64 = 1030

// ThreatMembers is how many raid members are close to the tank's threat, whose DPS a point of
// SafeDPS frees (Objective.ThreatMembers; the user's ruling, 2026-11-02).
const ThreatMembers float64 = 2

// ScoreScale turns the score's raid DPS into score points, so a good tank set reads near the DPS numbers of
// a DPS spec (the user's ruling, 2026-12-31). It is one constant for every weight, class and boss, so scores stay
// comparable across them. Picked once, on the Phase 1 Balanced Protection Warrior set of 2026-12-31 (2,306 raid
// DPS, 1,153 points), and frozen: never fit it again to a new set, or a score would stop growing with gear.
// Rejected isn't scaled.
const ScoreScale float64 = 0.5
