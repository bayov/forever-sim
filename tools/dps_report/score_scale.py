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

It also reads what a tank is scored on. tankscore's Go source has the setups (Setups: Max threat, Balanced, ...) and the
weights of each goal's name (AllGoals, Presets), and tools/rotopt/phase0_specs.json says which goals a spec uses at each
of its setups (tankPreset), for the BiS lists, tankbench and this report alike: a spec changes goals in that one file.
"""
import glob, json, os, re
from typing import NamedTuple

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


class TankGoals(NamedTuple):
    """What a tank is scored on next to threat, which counts once (tankscore.Weights)."""
    name: str  # the goals' name, as tankPreset has it: balanced+dps
    survival: float
    own_dps: float = 0.0
    floors: bool = False


def _go_table(name, src):
    """The lines of tankscore's table `var <name> = ...{`, its comments left out."""
    for path in sorted(glob.glob(os.path.join(src, '*.go'))):
        if not path.endswith('_test.go') and (m := re.search(rf'^var {name} = (?:map\[string\]|\[\])\w+\{{(.*?)\}}$', open(path).read(), re.M | re.S)):
            return re.sub(r'//.*', '', m[1]).strip()
    raise SystemExit(f'score_scale.py: {os.path.relpath(src, os.path.join(HERE, "..", ".."))} has no table {name}')


def _go_number(x, what):
    """A Go number or a fraction of two: 3, 1.0 / 3."""
    m = re.fullmatch(r'([\d.]+)(?:\s*/\s*([\d.]+))?', x.strip())
    if not m:
        raise SystemExit(f'score_scale.py: tankscore\'s {what} is no plain number: {x.strip()}')
    return float(m[1]) / float(m[2] or 1)


def go_goals(src=os.path.join(HERE, '..', 'tankscore')):
    """{name: TankGoals} of tankscore's AllGoals and Presets. An entry this can't read stops the import."""
    out = {}
    for entry in _go_table('Presets', src).split(','):
        if entry.strip():
            m = re.fullmatch(r'"([^"]+)":(.*)', entry.strip())
            if not m:
                raise SystemExit(f'score_scale.py: an entry of tankscore.Presets it can\'t read: {entry.strip()}')
            out[m[1]] = TankGoals(m[1], _go_number(m[2], f'Presets {m[1]}'))
    for line in _go_table('AllGoals', src).splitlines():
        if not line.strip():
            continue
        m = re.fullmatch(r'"([^"]+)":\s*\{(.*)\},', line.strip())
        f = dict(tuple(w.strip() for w in kv.split(':')) for kv in m[2].split(',')) if m else {}
        if not m or 'Survival' not in f or set(f) - {'Survival', 'OwnDps', 'Floors'} or f.get('Floors', 'false') not in ('true', 'false'):
            raise SystemExit(f'score_scale.py: an entry of tankscore.AllGoals it can\'t read: {line.strip()}')
        out[m[1]] = TankGoals(m[1], _go_number(f['Survival'], f'AllGoals {m[1]}'), _go_number(f.get('OwnDps', '0'), f'AllGoals {m[1]}'), f.get('Floors') == 'true')
    return out


def go_setups(src=os.path.join(HERE, '..', 'tankscore')):
    """{'max_threat': 'Max threat', ...}: tankscore's Setups, in its order."""
    out = {}
    for line in _go_table('Setups', src).splitlines():
        if line.strip():
            m = re.fullmatch(r'\{"(\w+)", "([^"]+)"\},', line.strip())
            if not m:
                raise SystemExit(f'score_scale.py: an entry of tankscore.Setups it can\'t read: {line.strip()}')
            out[m[1]] = m[2]
    return out


SETUPS = go_setups()  # a tank's setups: {the end of its builds' names: the name players read}
# each setup's score in the report's rows: scoreMaxThreat, scoreBalanced, ... (ui/dps_report/report.js TANK_W has them too)
SCORE_KEY = {k: 'score' + ''.join(w.capitalize() for w in k.split('_')) for k in SETUPS}
SPECS = 'tools/rotopt/phase0_specs.json'


def setup_of(stem):
    """The setup a tank build's name ends in (tankscore.SetupOf)."""
    return next(k for k in SETUPS if stem.endswith('_' + k))


def tank_specs(tree):
    """The tank specs' rows of the tree's phase0_specs.json: {spec: row}."""
    return {k: v for k, v in json.load(open(os.path.join(tree, SPECS)))['specs'].items() if isinstance(v, dict) and v.get('bench') == 'tank'}


def class_goals(tree, src=os.path.join(HERE, '..', 'tankscore')):
    """What each tank class is scored on at each setup it has: {'warrior': {'max_threat': TankGoals, ...}}, the setups in
    their order (tankscore.LoadClassGoals)."""
    goals, out = go_goals(src), {}
    for spec, row in tank_specs(tree).items():
        k = next((k for k in SETUPS if spec.endswith('_' + k)), None)
        g = goals.get(row.get('tankPreset'))
        if not k or not g:
            raise SystemExit(f'score_scale.py: {SPECS}: the tank spec {spec} (tankPreset {row.get("tankPreset")}) has no setup or goals of tankscore\'s')
        if out.setdefault(spec.split('_')[0], {}).setdefault(k, g) != g:
            raise SystemExit(f'score_scale.py: {SPECS}: two goals for {spec.split("_")[0]} at {k}')
    return {c: {k: gs[k] for k in SETUPS if k in gs} for c, gs in out.items()}


def heal_points(src=os.path.join(HERE, '..', 'rotopt', 'heal_scale.json')):
    """Points per damage carried, from the one file that holds it: a file without it stops the import."""
    v = json.load(open(src)).get('pointsPerCarry')
    if not isinstance(v, (int, float)) or v <= 0:
        raise SystemExit(f'score_scale.py: {os.path.basename(src)} has no pointsPerCarry')
    return float(v)


# score points per unit of each bench's raw score: raid DPS for a tank, damage carried for a healer
SCALE = {'tank': go_consts(['ScoreScale'])[0], 'heal': heal_points()}
