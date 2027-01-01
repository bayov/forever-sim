"""score_scale.py: each role's score scale, the one fixed multiplier that turns a bench's raw unit into the report's
score points, read from where the sim keeps it, so the report's own scores (bench_races.py's race and racial rows)
and its luck goals (adaptive.py's BENCH_GOALS) are in the same unit as the benches' scores.

  tank   tankscore.ScoreScale (tools/tankscore): the score's raid DPS times it (docs/tank_sim.md, The scale). tankbench
         scores, gaps and errors come out scaled already; the report scales what it works out itself from the
         per-fight vectors.
  heal   tools/rotopt/heal_scale.json's pointsPerCarry (one number for every healing spec): the damage carried times it.
         healbench prints and caches the raw carry, so the report scales what it reads from it (tankheal.heal_rows,
         heal_pse) and what it works out from the per-fight vectors (bench_races.HealSide).

A role's scale is frozen once picked (docs/user_rulings.md), so it changes scores only by unit, never their order.
"""
import glob, json, os, re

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


def heal_points(src=os.path.join(HERE, '..', 'rotopt', 'heal_scale.json')):
    """Points per damage carried, from the one file that holds it: a file without it stops the import."""
    v = json.load(open(src)).get('pointsPerCarry')
    if not isinstance(v, (int, float)) or v <= 0:
        raise SystemExit(f'score_scale.py: {os.path.basename(src)} has no pointsPerCarry')
    return float(v)


# score points per unit of each bench's raw score: raid DPS for a tank, damage carried for a healer
SCALE = {'tank': go_consts(['ScoreScale'])[0], 'heal': heal_points()}
