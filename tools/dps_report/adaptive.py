"""adaptive.py: fight counts sized to the report's luck goals, and the per-fight DPS they are measured on.

A comparison the report shows (a race against the next race, a racial left out against the race, an assumption against
the build) sims a pilot of PILOT fights for each side, then measures how far apart the two sides' fights land: every
sim uses seed 1, and fight i of a seed-1 run is the fight a one-fight run with seed 1+i sims, so the two sides of a
comparison fight the same fights and the error of their difference is the paired one, sd(b_i - a_i) / sqrt(N). With
labeled random streams (dashpaths.RNG) that is far smaller than two independent runs' error. From the pilot's paired sd
it picks N = SAFETY x (sd / goal)^2 fights, rounded up to a whole number of pilots, up to CEIL, and tops every side up to N once:
fights PILOT+1..N are a run with seed 1+PILOT, so the topped-up values are exactly a seed-1 run of N fights.

The Tanking and Healing modes (bench_races.py) size their race and racial sims the same way, on their own scores, with
BENCH_GOALS: the DPS goals' floors made BENCH_LOOSE (2.5) times looser, put in each score's raw unit (user ruling,
2026-11-04: these modes may be 2 to 3 times less precise than DPS), then in points by the role's score scale
(score_scale.SCALE: a fixed multiplier, so the goals scale with the score and every fight count stays what it was). The
racial goal keeps the DPS one's 10% of the difference, so a racial that does something real still reads as above or
below the noise (its error is at most a tenth of it) however loose the floor; only racials smaller than the floor can
read as noise.
  tank   the raw score is raid DPS (2 x SafeDPS less the DPS of the healer slots the tank's healing needs, plus the tank's
         own DPS at its setup's weight, less the floors' price; tankscore), so the floors are the DPS ones times
         BENCH_LOOSE, in raid DPS: a race 0.875, a racial max(0.625, 10%), times tankscore.ScoreScale in points, the
         same for every setup. Before own DPS counted (2027-01-02) the raw score's paired spread between two races was
         about 130 to 300 raid DPS a fight (healing needed is a 95th percentile), so a race comparison mostly stops at
         CEIL fights (an error of 0.7 to 1.5 raid DPS); a racial's spread is far smaller (about 16 raid DPS), so most
         racials need only the pilot. Past a floor a point costs tankscore.FloorPrice times as much and so does its
         luck: those comparisons run to CEIL too.
  heal   the raw score is the damage carried, a scale of the encounter's damage (about TYPICAL_CARRY for the typical
         preset), so the floors keep the loosened DPS floors' relative precision at the report's typical DPS: a race
         0.875 / TYPICAL_DPS of TYPICAL_CARRY, a racial max(0.625 / TYPICAL_DPS of TYPICAL_CARRY, 10%), times
         heal_scale.json's pointsPerCarry in points. The raw carry's
         paired spread is about 0.2 a fight (whether a fight dies at a given scale), so even those goals would need some
         50k fights; healing sims stop at HEAL_CEIL instead (an error of about 0.0025 of carry, a quarter of a percent
         of the damage), the most the full run's time allows (about 1.3 ms a fight over seven bosses and two lattice scales).
         That still reads the racials that matter (a 1% one is four errors). The errors shown are the ones reached,
         and the report's ties use them.

N is set from the paired sd, not from the error, so it comes out the same at a tenth of the fights (probe.py's runs).

Goals (orchestration/followups.md, "DPS report luck goals"), one standard error of the difference the reader compares:
  race      a race against another race of the same build: 0.35 DPS
  racial    a racial or every racial left out, or another target type, against the race: max(0.25 DPS, 10%)
  asm       an assumption setting against the build: max(0.25 DPS, 5%)

Vectors: each sim's per-fight DPS is kept in $DASH_DIR/vec/<build>/<key>.f64 (and .json: the fights it asked for), the
key a hash of the request and the switches it ran with, so any step asking for the same sim reads the same fights and
tops them up. run_build.py clears a build's vectors when it sims the build again; a missing vector is simmed again
(the same fights, bit for bit). They aren't packed: only the numbers made from them are.
"""
import array, fcntl, hashlib, json, math, os

from dashpaths import D, RNG
from score_scale import SCALE

PILOT = int(os.environ.get('ADAPT_PILOT', 1000))
RACE_PILOT = int(os.environ.get('ADAPT_RACE_PILOT', 2000))
CEIL = int(os.environ.get('ADAPT_MAX', 40000))
SAFETY = 1.2
GOALS = {'race': (0.35, 0.0), 'racial': (0.25, 0.10), 'asm': (0.25, 0.05)}  # (DPS floor, share of the difference)
TYPICAL_DPS = 1047  # the median DPS of the report's generic-boss presets (2026-11-04)
TYPICAL_CARRY = 1.26  # the median damage carried of the healing presets (2026-11-04 run; that run's sizes used 1.15, a goal 9% tighter)
HEAL_CEIL = int(os.environ.get('ADAPT_HEAL_MAX', 6000))
BENCH_LOOSE = 2.5  # the Tanking and Healing goals' floors against the DPS ones (user ruling, 2026-11-04)
# each role's floors in its raw unit (raid DPS, damage carried), then in points by its score scale
BENCH_RAW = {'tank': 1.0, 'heal': TYPICAL_CARRY / TYPICAL_DPS}
BENCH_GOALS = {
    role: {'race': (GOALS['race'][0] * BENCH_LOOSE * raw * SCALE[role], 0.0),
           'racial': (GOALS['racial'][0] * BENCH_LOOSE * raw * SCALE[role], GOALS['racial'][1]), **({'ceil': HEAL_CEIL} if role == 'heal' else {})}
    for role, raw in BENCH_RAW.items()
}


def goal(kind, diff=0.0):
    floor, share = GOALS[kind]
    return max(floor, share * abs(diff))


def fights(sd, g, pilot, ceil=CEIL):
    """Fights to ask for so a paired sd of `sd` gives an error under the goal `g`: a whole number of pilots."""
    need = SAFETY * (sd / g) ** 2
    return min(ceil, max(pilot, pilot * math.ceil(need / pilot)))


def paired(a, b):
    """(mean, sd, se) of b_i - a_i over the fights both have."""
    n = min(len(a), len(b))
    if n < 2:
        return (b[0] - a[0] if n else 0.0), 0.0, 0.0
    d = [b[i] - a[i] for i in range(n)]
    m = sum(d) / n
    sd = math.sqrt(max(0.0, sum((x - m) ** 2 for x in d) / (n - 1)))
    return m, sd, sd / math.sqrt(n)


def mean(v):
    return sum(v) / len(v)


def sd(v):
    m = mean(v)
    return math.sqrt(max(0.0, sum((x - m) ** 2 for x in v) / max(1, len(v) - 1)))


def key(req, env=None):
    """The identity of a sim's fights: the request less its simOptions, the random stream options, and the switches."""
    r = {k: v for k, v in req.items() if k != 'simOptions'}
    blob = json.dumps([r, RNG, sorted((env or {}).items())], sort_keys=True, separators=(',', ':'))
    return hashlib.sha1(blob.encode()).hexdigest()[:20]


def clear(bid):
    d = os.path.join(D, 'vec', bid)
    if os.path.isdir(d):
        for f in os.listdir(d):
            os.remove(os.path.join(d, f))


def values(bid, req, env, n, sim, have=None, width=1):
    """Per-fight DPS of the first n fights of this sim (seed 1), from the stored vector topped up as needed.

    width: values a fight (the benches keep several, fight by fight: tankheal.py); sim then returns width values a fight.

    sim(seed, count) runs `count` fights from `seed` and returns their DPS. `have` seeds the store with values a step
    already simmed (the first len(have) fights asked as `have[0]` fights: (asked, values)). Under probe_cli.py a sim
    returns fewer fights than it asks for, so the result can be shorter than n; the store keeps what was asked."""
    d = os.path.join(D, 'vec', bid)
    os.makedirs(d, exist_ok=True)
    base = os.path.join(d, key(req, env))
    with open(base + '.lock', 'w') as lk:
        fcntl.flock(lk, fcntl.LOCK_EX)
        asked, vals = 0, array.array('d')
        if os.path.exists(base + '.json') and os.path.exists(base + '.f64'):
            asked = json.load(open(base + '.json'))['asked']
            with open(base + '.f64', 'rb') as fh:
                vals.frombytes(fh.read())
        if have and have[0] > asked:
            asked, vals = have[0], array.array('d', have[1])
            save = True
        else:
            save = False
        if asked < n:
            vals.extend(sim(1 + asked, n - asked))
            asked = n
            save = True
        if save:
            with open(base + '.f64', 'wb') as fh:
                vals.tofile(fh)
            json.dump({'asked': asked, 'fights': len(vals)}, open(base + '.json', 'w'))
        # under probe_cli.py each run returned a fraction of what it asked; keep the share of fights n asks for
        got = len(vals) // width
        cut = got if asked <= n else max(1, round(got * n / asked))
        return list(vals[:cut * width])
