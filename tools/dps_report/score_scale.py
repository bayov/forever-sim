"""score_scale.py: each role's score scale, the one fixed multiplier that turns a bench's raw unit into the report's
score points, read from where the sim keeps it, so the report's own scores (bench_races.py's race and racial rows)
and its luck goals (adaptive.py's BENCH_GOALS) are in the same unit as the benches' scores.

  tank   tankscore.ScoreScale (tools/tankscore): the score's raid DPS times it (docs/tank_sim.md, The scale). tankbench
         scores, gaps and errors come out scaled already; the report scales what it works out itself from the
         per-fight vectors.
  heal   1: the report's healing scores are still the damage carried, healbench's own unit. The healing scale is
         tools/rotopt/heal_scale.json's pointsPerCarry (one number for every healing spec). When the report's healing
         scores turn into points, set it here (and scale what tankheal.py reads from healbench the same way, unless
         healbench comes to print points itself): the healing goals follow.

A role's scale is frozen once picked (docs/user_rulings.md), so it changes scores only by unit, never their order.
"""
import glob, os, re

HERE = os.path.dirname(os.path.abspath(__file__))


def go_consts(names, src=os.path.join(HERE, '..', 'tankscore')):
    """tools/tankscore's numeric constants (`const Name [float64] = 1_030`), read from its Go source so the objective has
    one source: a constant gone or no longer a plain number stops the import."""
    found = {}
    for path in sorted(glob.glob(os.path.join(src, '*.go'))):
        if not path.endswith('_test.go'):
            for k, v in re.findall(r'^const (\w+)(?: float64)? = ([0-9_.]+)\s*(?://.*)?$', open(path).read(), re.M):
                found[k] = float(v.replace('_', ''))
    miss = [n for n in names if n not in found]
    if miss:
        raise SystemExit(f'score_scale.py: {os.path.relpath(src, os.path.join(HERE, "..", ".."))} has no plain numeric constant {", ".join(miss)}')
    return [found[n] for n in names]


# score points per unit of each bench's raw score: raid DPS for a tank, damage carried for a healer
SCALE = {'tank': go_consts(['ScoreScale'])[0], 'heal': 1.0}
