#!/usr/bin/env python3
"""bench_races.py: the Tanking and Healing modes' race and racial sims, paired fight by fight (tankheal.py run).

For every tank and heal preset and every race its class can be (run_build.CLASS_RACES), on the bosses its score averages
(the four Hyjal Summit bosses, tankheal.py BOSSES, for both), it sims
  <race>         the preset with that race
  off            the race's base stats only: every racial left out (DASH_RACIALS_OFF=all)
  off:<part>     one racial part left out, for races with more than one part (PARTS, run_races.py's parts plus the
                 defensive ones a tank or healer can feel: Night Elf dodge)
DASH_RACIALS_OFF_CLASS keeps the switch on the preset's class, so the healing raid's tank and damage dealers keep theirs.

Every sim keeps its per-fight values (the benches' -vectors) in adaptive.py's vector store, seed 1 with labeled random
streams, so fight i of every race and racial is the same fight and a comparison's error is the paired one. Fight counts
follow adaptive.py's luck goals, put in each score's unit (GOALS, below): races get a pilot of RACE_PILOT fights, then all
of them the N the widest paired spread between races next to each other asks for; a racial left out gets a pilot of
PILOT fights against its race, then both the N its own spread asks for. Both skip what the pilots show changes
nothing. Healing: a racial whose fights at its race's own lattice scales come out exactly as the race's is the race (same), a race
whose pilot comes out exactly as an earlier race's is that race, and a racial whose pilot comes out exactly as an earlier
racial's against the same race takes that one's row (off:<part> when the race's other parts do nothing is off). Tanking
already stops an inert racial at its pilot (same() compares every fight), and takes twin races and racial rows the same
way (Skyborne High Order and Windshaper, off:windblessed and off).

The scores and their paired errors:
  tank   a preset's score on its own goals (score_scale.class_goals: s and d, and whether the floors count): TANK_SCALE x
         (THREAT_MEMBERS x f(SafeDPS) - s x DPS_SLOT x healing needed / HEALER_HPS + d x its own DPS - past_floors), in points as
         tankbench's (tankscore.ScoreScale, score_scale.py),
         f(x) = E[min(x, D)], D the threat the hungriest DPS members need (tools/tankscore/threat_need.json, threat_curve),
         averaged over the four bosses (tools/tankscore). SafeDPS is the 5th percentile of each fight's SafeDPS and
         healing needed the 95th percentile of each fight's least healing it lives through, and own DPS the fights' mean, so the paired error is a
         bootstrap: the same resampled fights for both sides, per boss.
  heal   HEAL_SCALE x the damage carried, in points (heal_scale.json, score_scale.py): the scale of all the damage at which the deaths reach their line (a fixed number of deaths
         a fight: the tanks' for tank healers, the others' for raid healers, docs/healing_sim.md The score), averaged over
         the four bosses. healbench's vectors hold each fight's failure (its deaths over the line), so the line is a
         mean failure of 1 whatever the role or line (-line fights gives the old 2% / 5% lines the same way). Each fight is
         simmed on a lattice of scales 1.03^j around the crossing, every race and racial on the same lattice, and the
         carry is read between the two lattice scales that bracket the line (healbench's interpolation). Its paired
         error is the same bootstrap, each boss's fights resampled apart (each boss has a seed base of its own, so the
         bosses are independent). HPS and useful HPS are at the encounter's own damage (scale 1).

A race of the other faction from the request's own race wears the spec's other-faction Phase 0 set when it exists
(faction_set: `<gearOut>_<horde|alliance>.gear.json` beside the spec's gearOut in tools/rotopt/phase0_specs.json, at the
phase whose set the request wears, phase_gear.py), as
race_gear.py's faction_set does for the DPS builds: the preset's list holds its faction's rewards, which that race can't
wear. Without the file the race wears the request's own gear, as before. The race's rows name the set (factionSet).

Results append to $DASH_DIR/<mode>/races.jsonl, one line a (preset, race, variant), so a rerun only does what is missing;
the vectors stay in $DASH_DIR/vec/bench_<mode>/ (keyed by the request as simmed, its equipment included, the switches
and the bench binary's hash).
"""
import functools, glob, hashlib, json, math, os, re, subprocess, sys, tempfile, threading

import numpy as np

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import adaptive  # noqa: E402
import build_bins  # noqa: E402
from dashpaths import D, RNG  # noqa: E402
from race_gear import FACTION  # noqa: E402
from score_scale import SCALE, SCORE_KEY, SPECS, go_consts  # noqa: E402

# SPECS: the Phase 0 specs: a bench spec's requests (reqFile, raidReqFile) and gearOut

# Racial parts a tank or healer can feel, by race: run_races.py's PARTS (the DPS ones) plus Night Elf dodge. The boss
# type parts (beast, insight) are left out: no tank or healing boss has a creature type.
PARTS = {
    'Human': ['spirit', 'ruthless'], 'Dwarf': ['precision', 'chastise', 'stoneform'], 'NightElf': ['dodge', 'elune', 'shadowmeld', 'starshards'],
    'Gnome': ['mind', 'eureka'], 'Orc': ['command', 'bloodfury'], 'Undead': ['touch', 'darksacrifice'],
    'Tauren': ['endurance'], 'Troll': ['berserking', 'shadowguard', 'regen'], 'SkyborneHighOrder': ['windblessed', 'leyline'], 'SkyborneWindshaper': ['windblessed'],
}
PRIEST_ONLY = {'chastise', 'starshards', 'darksacrifice', 'shadowguard'}
PET_ONLY = {'command'}

# The luck goals in each score's unit (adaptive.py's GOALS hold the DPS ones and say how these follow from them).
GOALS = adaptive.BENCH_GOALS
BOOT = 400  # bootstrap resamples: an error good to about 1 / sqrt(2 x 400), 4%
STEP = 1.03  # the healing lattice: scales 1.03^j
LINE = 1.0  # heal: the mean of the fights' failures (healbench -vectors 'failure', deaths over the role's line) at the line
DEATH = 0.05  # the tank's chance of death healing needed aims at (tankbench -death)


# tools/tankscore's objective, read from its source: one healer's HPS on the tank (HealerHPS), a raid DPS member's DPS
# that a healer slot costs (DpsSlot), the raid members close to the tank's threat (ThreatMembers), and the share of
# fights SafeDPS is the bad case of (SafeShare), and how many times its price a point past a floor costs (FloorPrice). The threat curve's D, the threat the hungriest DPS members need, is
# read from tankscore's own file (ThreatNeeds), its one source. The score's raid DPS is in points times ScoreScale
# (score_scale.SCALE, read from tankscore too), as tankbench's own scores are.
HEALER_HPS, DPS_SLOT, THREAT_MEMBERS, SAFE_SHARE, FLOOR_PRICE = go_consts(['HealerHPS', 'DpsSlot', 'ThreatMembers', 'SafeShare', 'FloorPrice'])
TANK_SCALE = SCALE['tank']
# A healer's score is its damage carried times heal_scale.json's pointsPerCarry. The lattice, the lines and the stored
# vectors stay raw; a side's score and resamples are in points, so every gap, error and goal is too.
HEAL_SCALE = SCALE['heal']
THREAT_NEED_FILE = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "tankscore", "threat_need.json")


def parts_for(cls, race):
    return [p for p in PARTS.get(race, []) if (p not in PRIEST_ONLY or cls == 'Priest') and p not in PET_ONLY]


def variants(cls, race):
    ps = parts_for(cls, race)
    return ['off'] + (['off:' + p for p in ps] if len(ps) > 1 else [])


def sha(path):
    return hashlib.sha1(open(path, 'rb').read()).hexdigest()[:12]


def real_exe(exe):
    """The bench binary itself: pipeline.sh run links tankbench and healbench to timing_cli.py (TIMING_REAL_BIN holds the
    real ones), and the result cache's key must follow the binary, not the shim (build_bins.real_bin)."""
    return build_bins.real_bin(exe)


# ---------------------------------------------------------------- the other faction's gear

def gear_out(tree, req_file, req=None):
    """The gear set a bench request wears (phase0_specs.json gearOut of the spec whose reqFile or raidReqFile it is,
    relative to the tree), or None. With req, the gearOut of a later phase (level60_phase<N>, phase_gear.py) whose
    items the request wears, if one does."""
    try:
        specs = json.load(open(os.path.join(tree, SPECS)))['specs']
    except (OSError, ValueError, KeyError):
        return None
    rel = os.path.relpath(os.path.abspath(req_file), os.path.abspath(tree))
    for sp in specs.values():
        if isinstance(sp, dict) and sp.get('bench') and rel in (sp.get('reqFile'), sp.get('raidReqFile')):
            return phase_set(tree, sp.get('gearOut'), req)
    return None


def phase_set(tree, out, req):
    """out at the phase whose set the request wears (out itself when none does or there is no request)."""
    if not out or req is None or 'level60_phase' not in out:
        return out
    eq = [(i or {}).get('id') for i in req['raid']['parties'][0]['players'][0].get('equipment', {}).get('items', [])]
    for f in sorted(glob.glob(os.path.join(tree, re.sub(r'level60_phase\d+', 'level60_phase*', out, count=1)))):
        rel = os.path.relpath(f, tree)
        if re.sub(r'level60_phase\d+', 'level60_phase0', rel, count=1) != re.sub(r'level60_phase\d+', 'level60_phase0', out, count=1):
            continue
        try:
            items = json.load(open(f)).get('items', [])
        except (OSError, ValueError):
            continue
        if [(i or {}).get('id') for i in items] == eq:
            return rel
    return out


def faction_set(tree, req_file, req, race):
    """{'name', 'faction', 'equipment'} of the other faction's copy of the request's Phase 0 set, for a race of the other
    faction from the request's own race; None when the race is the request's faction or the file doesn't exist."""
    mine = FACTION.get(req['raid']['parties'][0]['players'][0]['race'][4:])
    theirs = FACTION.get(race)
    out = gear_out(tree, req_file, req)
    if not mine or not theirs or mine == theirs or not out or not out.endswith('.gear.json'):
        return None
    f = os.path.join(tree, out[:-len('.gear.json')] + f'_{theirs.lower()}.gear.json')
    if not os.path.exists(f):
        return None
    return {'name': os.path.basename(f)[:-len('.gear.json')], 'faction': theirs, 'equipment': json.load(open(f))}


# ---------------------------------------------------------------- the benches

def fight_values(v, keys, count, what):
    """A bench's -vectors line as adaptive.values takes it: the values of `keys`, fight by fight, flat. A run can hand
    back fewer fights than it asked for (adaptive.values then keeps the share asked for, as under probe_cli.py), so the
    fights are as many as the vectors hold, not `count`: indexing up to `count` failed on a short vector. The vectors
    must agree on that number, and hold at least one fight and no more than asked."""
    lens = {k: len(v.get(k) or []) for k in keys}
    n = min(lens.values())
    if n == 0 or n > count or len(set(lens.values())) != 1:
        raise RuntimeError(f'{what}: vectors of {lens} fights, asked for {count}')
    if n < count:
        print(f'{what}: the bench returned {n} fights of {count}', file=sys.stderr, flush=True)
    return [v[k][i] for i in range(n) for k in keys]


class Bench:
    """Runs one bench binary on a preset at a race with racials left out, and keeps its per-fight values."""

    def __init__(self, mode, exe, tree, req_path, encounters):
        self.mode, self.exe, self.tree, self.req_path, self.enc = mode, exe, tree, req_path, encounters
        self.binsha = sha(real_exe(exe))
        self.lock = threading.Lock()

    def request(self, stem, race):
        """The request at this race: the race swapped in, and the other faction's set worn when there is one."""
        req = json.load(open(self.req_path(stem)))
        fs = faction_set(self.tree, self.req_path(stem), req, race)
        pl = req['raid']['parties'][0]['players'][0]
        if fs:
            pl['equipment'] = fs['equipment']
        pl['race'] = 'Race' + race
        return req, fs

    def gear_set(self, stem, race):
        """The name of the other faction's set this race wears on the preset, or None."""
        fs = self.request(stem, race)[1]
        return fs and fs['name']

    def _run(self, stem, race, off, args, seed, count):
        req = self.request(stem, race)[0]
        cls = req['raid']['parties'][0]['players'][0]['class'][5:]
        env = dict(os.environ, TIMING_STEP=os.environ.get('TANKHEAL_STEP') or self.mode + '_races')  # timing_cli.py's step (a probe's: <mode>_probe)
        for k in ('DASH_RACIALS_OFF', 'DASH_RACIALS_OFF_CLASS', 'DASH_NAMES'):
            env.pop(k, None)
        if off:
            env.update(DASH_RACIALS_OFF=off, DASH_RACIALS_OFF_CLASS=cls)
        with tempfile.TemporaryDirectory() as d:
            p, out = os.path.join(d, stem + '.json'), os.path.join(d, 'v.jsonl')
            json.dump(req, open(p, 'w'))
            r = subprocess.run([self.exe, '-iters', str(count), '-first-seed', str(seed), '-labeled', '-vectors', out] + args + [p],
                               cwd=self.tree, env=env, capture_output=True, text=True)
            if r.returncode or not os.path.exists(out):
                raise RuntimeError(f'{self.exe} {stem} {race} {off}: {r.stderr[-1500:]}')
            return [json.loads(l) for l in open(out)]

    def key(self, stem, race, off, boss, extra=None):
        req = self.request(stem, race)[0]  # with the equipment as worn: a race in the other faction's set keys apart
        return {'req': req, 'boss': boss, 'encounter': json.load(open(self.enc(boss))), 'extra': extra}, {'off': off or '', 'bin': self.binsha}

    def tank(self, stem, race, off, boss, n):
        """[(safeDps, surviveHps (inf: none), dtps, tps, own dps)] for the first n fights."""
        def sim(seed, count):
            v = self._run(stem, race, off, ['-encounter', self.enc(boss)], seed, count)[0]
            v['surviveHps'] = [x if x >= 0 else math.inf for x in v['surviveHps']]
            return fight_values(v, ('safeDps', 'surviveHps', 'dtps', 'tps', 'dps'), count, f'{stem} {race} {off} {boss}')
        k, e = self.key(stem, race, off, boss)
        return np.array(adaptive.values('bench_tank', k, e, n, sim, width=5)).reshape(-1, 5)

    def heal(self, stem, race, off, boss, role, scale, n):
        """[(failure, hps, useful hps, mana left)] for the first n fights at this damage scale: the failure is the fight's
        deaths over the role's line (healbench -vectors), whose mean is 1 on the line."""
        def sim(seed, count):
            v = self._run(stem, race, off, ['-carry=false', '-role', role, '-encounter', self.enc(boss), '-scales', repr(scale)], seed, count)[0]
            return fight_values(v, ('failure', 'hps', 'ehps', 'manaEnd'), count, f'{stem} {race} {off} {boss} x{scale}')
        k, e = self.key(stem, race, off, boss, {'role': role, 'scale': scale})
        return np.array(adaptive.values('bench_heal', k, e, n, sim, width=4)).reshape(-1, 4)


# ---------------------------------------------------------------- scores

def needed(surv, death=DEATH):
    """tankscore's healing needed (core.TankScoreSummary): the (1 - death) quantile of the fights' least healing it lives
    through, NaN past the death floor (more than `death` of the fights no healing saves). Along the last axis."""
    n = surv.shape[-1]
    floor = np.isinf(surv).mean(axis=-1)
    i = max(0, min(n - 1, math.ceil((1 - death) * n) - 1))
    q = np.partition(surv, i, axis=-1)[..., i]
    return np.where(floor > death, np.nan, q)


def low_safe(safe, share=SAFE_SHARE):
    """tankscore's SafeDPS: the `share` quantile (the k-th smallest, k = ceil(share x n)) of the fights' SafeDPS, along
    the last axis."""
    n = safe.shape[-1]
    i = max(0, min(n - 1, math.ceil(share * n) - 1))
    return np.partition(safe, i, axis=-1)[..., i]


@functools.lru_cache(maxsize=1)
def threat_need_quantiles():
    """D's percentiles 0 to 100 (tools/tankscore/threat_need.json)."""
    return np.asarray(json.load(open(THREAT_NEED_FILE))["quantiles"], dtype=float)


def threat_curve(x):
    """f(x) = E[min(x, D)], D linear between its percentiles (tankscore.ThreatCurve.Value)."""
    q = threat_need_quantiles()
    a, b = q[:-1], q[1:]
    x = np.asarray(x, dtype=float)[..., None]
    inside = ((x * x - a * a) / 2 + x * (b - x)) / np.where(b > a, b - a, 1)
    seg = np.where(x <= a, x, np.where(x >= b, (a + b) / 2, inside))
    return seg.mean(axis=-1)


def past_floors(safe, need):
    """What a tank past a floor pays in raid DPS (tankscore's pastFloors): SafeDPS under a raid DPS member's, and healing
    needed over one healer's."""
    return FLOOR_PRICE * (THREAT_MEMBERS * np.maximum(0, DPS_SLOT - np.asarray(safe)) + DPS_SLOT / HEALER_HPS * np.maximum(0, np.asarray(need) - HEALER_HPS))


def tank_score(safe, need, dps, g):
    """tankscore's Objective.Score on the goals g (score_scale.TankGoals) from SafeDPS's low quantile, healing needed and the
    tank's own DPS (arrays or floats): SafeDPS counts as f(x) = E[min(x, D)] (threat_curve), and the raid DPS is in
    points times ScoreScale (TANK_SCALE). tankscore's testdata/score_cases.json checks it against the Go one
    (test_tankheal.py TankScoreCases)."""
    raw = THREAT_MEMBERS * threat_curve(safe) - g.survival * DPS_SLOT / HEALER_HPS * need + g.own_dps * dps
    return TANK_SCALE * (raw - past_floors(safe, need) if g.floors else raw)


@functools.lru_cache(maxsize=4)
def _boot_idx(bosses, n):
    # Each boss's own resamples: both benches run every boss on its own iterations (tankscore.BossSeed; the heal bench's
    # healscore.Fight.SeedOffset), so fight i of one boss has nothing to do with fight i of another, and their scores are
    # independent.
    rng = np.random.default_rng(n)
    return {b: rng.integers(0, n, size=(BOOT, n), dtype=np.int32) for b in bosses}


def boot_idx(bosses, n):
    """The resampled fights, the same for every side of a comparison (fixed seed): {boss: (BOOT, n)}."""
    return _boot_idx(tuple(bosses), n)


class TankSide:
    """A race or racial of a tank preset on the scored bosses: {boss: (fights, 5) array}, scored on the goals g."""

    def __init__(self, per_boss, g):
        self.b, self.g = per_boss, g

    def n(self):
        return min(len(a) for a in self.b.values())

    def score(self, n=None, g=None):
        """{score, safeDps, healingNeeded, dtps, tps, dps}: means over the bosses of the first n fights (score None when no
        healing saves it on a boss)."""
        n, g = n or self.n(), g or self.g
        safe = [float(low_safe(self.b[b][:n, 0])) for b in self.b]
        need = [float(needed(self.b[b][:n, 1])) for b in self.b]
        dtps, tps, dps = ([float(self.b[b][:n, k].mean()) for b in self.b] for k in (2, 3, 4))
        sc = [float(tank_score(s, q, d, g)) for s, q, d in zip(safe, need, dps)]
        f = lambda xs: None if any(math.isnan(x) for x in xs) else float(np.mean(xs))  # noqa: E731
        return {'score': f(sc), 'safeDps': f(safe), 'healingNeeded': f(need), 'dtps': f(dtps), 'tps': f(tps), 'dps': f(dps),
                'none': sum(math.isnan(x) for x in need)}

    def boot(self, n):
        """The score over each resample of the first n fights (NaN where a resample has no score)."""
        if getattr(self, '_boot', (None,))[0] == n:
            return self._boot[1]
        idx = boot_idx(list(self.b), n)
        out = 0
        for b, a in self.b.items():
            ii = idx[b]
            out = out + tank_score(low_safe(a[:n, 0][ii]), needed(a[:n, 1][ii]), a[:n, 4][ii].mean(axis=1), self.g)
        self._boot = (n, out / len(self.b))
        return self._boot[1]


def crossing(ks, fs, line, cap=None):
    """The scale where the failure share reaches the line: linear between the two lattice scales (healbench's
    interpolation), and out along that line when a resample's share has moved past one of them, but never past the
    lattice's ends. A boss whose walk hit an end without crossing (cap 'floored' or 'saturated') is that end: the
    carry is only a bound there (healscore.Carry's Floored and Saturated)."""
    (k0, k1), (f0, f1) = ks, fs
    if cap == 'floored':
        return k0
    if cap == 'saturated':
        return k1
    if f1 <= f0:
        return k0 if f0 >= line else k1
    return min(max(k0 + (k1 - k0) * (line - f0) / (f1 - f0), lattice(-LATTICE_END)), lattice(LATTICE_END))


class HealSide:
    """A race or racial of a healing preset on the four bosses: per boss the fights at its two lattice scales around
    the line, and at the encounter's own damage. Its carry (score) and resamples (boot) are in points (HEAL_SCALE)."""

    def __init__(self, role, per_boss, at_one, caps=None):
        self.role, self.b, self.one = role, per_boss, at_one  # b: {boss: {scale: failures}}, one: {boss: (n, 4) array}
        self.line = LINE
        # {boss: 'floored' | 'saturated'} for a boss whose walk reached the lattice's end without crossing the line
        self.caps = caps or {}

    def n(self):
        return min(len(v) for pts in self.b.values() for v in pts.values())

    def _fails(self, boss, n):
        pts = sorted(self.b[boss].items())
        return [k for k, _ in pts], [np.asarray(v[:n], dtype=float) for _, v in pts]

    def score(self, n=None):
        n = n or self.n()
        cs = []
        for b in self.b:
            ks, fl = self._fails(b, n)
            cs.append(crossing(ks, [f.mean() for f in fl], self.line, self.caps.get(b)))
        one = list(self.one.values())
        hps, ehps = float(np.mean([a[:, 1].mean() for a in one])), float(np.mean([a[:, 2].mean() for a in one]))
        return {'carry': HEAL_SCALE * float(np.mean(cs)), 'carryBosses': {b: round(HEAL_SCALE * c, 2) for b, c in zip(self.b, cs)}, 'capped': {b: c for b, c in sorted(self.caps.items())} or None, 'hps': hps, 'ehps': ehps, 'overheal': 100 * (1 - ehps / hps) if hps else None,
                'manaLeft': float(np.mean([a[:, 3].mean() for a in one]))}

    def boot(self, n):
        if getattr(self, '_boot', (None,))[0] == n:
            return self._boot[1]
        idx = boot_idx(list(self.b), n)
        out = 0
        for b in self.b:
            ks, fl = self._fails(b, n)
            f0, f1 = fl[0][idx[b]].mean(axis=1), fl[1][idx[b]].mean(axis=1)
            d = np.where(f1 > f0, f1 - f0, np.nan)
            c = ks[0] + (ks[1] - ks[0]) * (self.line - f0) / d
            c = np.where(np.isnan(d), np.where(f0 >= self.line, ks[0], ks[1]), c)
            c = np.clip(c, lattice(-LATTICE_END), lattice(LATTICE_END))
            cap = self.caps.get(b)
            if cap:
                c = np.full_like(c, ks[0] if cap == 'floored' else ks[1])
            out = out + c
        self._boot = (n, HEAL_SCALE * out / len(self.b))
        return self._boot[1]


def value(side, n=None):
    s = side.score(n)
    return s['score'] if isinstance(side, TankSide) else s['carry']


def pse(a, b, n):
    """The paired error of b - a over their first n fights: the spread of the difference over the same resamples."""
    ra, rb = a.boot(n), b.boot(n)
    ok = ~(np.isnan(ra) | np.isnan(rb))
    if ok.mean() < 0.9:
        return None
    return float(np.std(rb[ok] - ra[ok]))


def same(a, b, n):
    """Whether two sides' first n fights came out exactly alike: the racial does nothing on this preset."""
    xs = [(a.b[k], b.b[k]) for k in a.b] if isinstance(a, TankSide) else [(a.b[k][s], b.b[k].get(s)) for k in a.b for s in a.b[k]]
    return all(y is not None and len(x) >= n and len(y) >= n and np.array_equal(x[:n], y[:n]) for x, y in xs)


def same_one(a, b, n):
    """Whether two healing sides' first n fights at the encounter's own damage (HPS, useful HPS, mana) came out alike."""
    return all(len(a.one[k]) >= n and len(b.one[k]) >= n and np.array_equal(a.one[k][:n], b.one[k][:n]) for k in a.one)


def twins(a, b, n):
    """Whether two healing sides' first n fights came out alike everywhere: on the lattice (same) and at scale 1."""
    return same(a, b, n) and (isinstance(a, TankSide) or same_one(a, b, n))  # a tank side is all in same()


def inert(bench, stem, race, off, base, n):
    """Whether leaving `off` out moves none of a healing race's first n fights at the lattice scales the race settled
    on (same(), but simmed one scale at a time until one differs). A racial pilot walked from the preset race's scales
    can settle on others, and same() then failed on a racial that does nothing, which ran to the ceiling. The fights at
    the encounter's own damage must come out alike too (Night Elf dodge moves a raid healer's HPS and mana, not its
    deaths), so they go first: the racial's pilot reads them back if it is simmed after all."""
    for boss, a in base.one.items():
        if not np.array_equal(bench.heal(stem, race, off, boss, base.role, 1.0, n), a[:n]):
            return False
    for boss, pts in base.b.items():
        for k, v in pts.items():
            if not np.array_equal(bench.heal(stem, race, off, boss, base.role, k, n)[:, 0], v[:n]):
                return False
    return True


# ---------------------------------------------------------------- the walk on the healing lattice

# The healing lattice's ends, j from -LATTICE_END to LATTICE_END: scales 0.17 to 5.9.
LATTICE_END = 60


def lattice(j):
    return round(STEP ** j, 6)


def heal_side(bench, stem, race, off, role, bosses, start, n, one_n):
    """A healer's side at n fights: per boss, the lattice scales from start[boss] (j of the lower of the preset race's
    two scales) out to the two around this side's line, so most sides of a preset compare at the very same scales.
    HPS, useful HPS and mana left at the encounter's own damage are from one_n fights (the pilot's)."""
    line = LINE
    per, one, js, caps = {}, {}, {}, {}
    for boss in bosses:
        j, pts = min(max(start[boss], -LATTICE_END), LATTICE_END - 1), {}

        def F(j):
            k = lattice(j)
            if k not in pts:
                pts[k] = bench.heal(stem, race, off, boss, role, k, n)[:, 0]
            return np.asarray(pts[k], dtype=float).mean()
        # Walk down until the lower scale is under the line, or up until the upper one is over it, never past the
        # lattice's ends: a walk that reaches an end without crossing is flagged, and its carry is that end, a bound.
        if F(j) >= line:
            while j > -LATTICE_END and F(j - 1) >= line:
                j -= 1
            if j > -LATTICE_END:
                j -= 1
            else:
                caps[boss] = 'floored'
        else:
            while j + 1 < LATTICE_END and F(j + 1) < line:
                j += 1
            if F(j + 1) < line:
                caps[boss] = 'saturated'
        F(j), F(j + 1)
        per[boss], js[boss] = {lattice(j): pts[lattice(j)], lattice(j + 1): pts[lattice(j + 1)]}, j
        one[boss] = bench.heal(stem, race, off, boss, role, 1.0, one_n)
    return HealSide(role, per, one, caps), js


# ---------------------------------------------------------------- a preset

def preset(mode, bench, stem, cls, own, races, bosses, goals=None, setup=None, role=None, start=None, log=print):
    """Every race of a preset and its racials left out, at the fights the luck goals ask for: result rows. A tank is scored on
    `goals`, its class's at each setup it has (score_scale.class_goals), its own score at `setup`."""
    g = GOALS[mode]
    ceil = adaptive.CEIL if mode == 'tank' else g['ceil']
    rows = []

    def side(race, off, n, at=None):
        if mode == 'tank':
            return TankSide({b: bench.tank(stem, race, off, b, n) for b in bosses}, goals[setup]), None
        return heal_side(bench, stem, race, off, role, bosses, at or start, n, adaptive.PILOT)

    # the preset race first: on the healing lattice its crossing is where every other side starts
    sides, js = {}, start
    s0, js = side(own, None, adaptive.RACE_PILOT)
    sides[own] = s0
    for rc in races:
        if rc != own:
            sides[rc] = side(rc, None, adaptive.RACE_PILOT, js)[0]
    order = sorted(races, key=lambda rc: -(value(sides[rc]) if value(sides[rc]) is not None else -1e18))
    spread = max([(pse(sides[a], sides[b], adaptive.RACE_PILOT) or 0) * math.sqrt(adaptive.RACE_PILOT) for a, b in zip(order, order[1:])] or [0.0])
    n = adaptive.fights(spread, g['race'][0], adaptive.RACE_PILOT, ceil)
    # a race whose pilot came out exactly as the preset race's or an earlier one's (Skyborne High Order and
    # Windshaper for a druid: the same base stats, and Leyline does nothing) is that race, so it is simmed once
    twin = {}
    for rc in races:
        if rc != own:
            twin[rc] = next((o for o in [own] + [o for o in races if o in twin and twin[o] == o]
                             if twins(sides[o], sides[rc], adaptive.RACE_PILOT)), rc)
    if n > adaptive.RACE_PILOT:
        sides[own], js = side(own, None, n, js)
        for rc in races:
            if rc != own:
                sides[rc] = sides[twin[rc]] if twin.get(rc, rc) != rc else side(rc, None, n, js)[0]
    log(f'{mode} {stem}: races at {n} fights (pilot spread {spread:.3g})')
    for rc in races:
        row = {'build': stem, 'race': rc, 'variant': 'race', 'iters': n, **sides[rc].score(n),
               'pse': {o: pse(sides[rc], sides[o], n) for o in races if o != rc}}
        if mode == 'tank':
            for k, gg in goals.items():
                row[SCORE_KEY[k]] = sides[rc].score(n, gg)['score']
        rows.append(row)

    # each race's racials left out, against the race
    pilots = []  # healing: (the race's side, the racial's pilot, its row) of each racial simmed past its pilot
    for rc in races:
        for v in variants(cls, rc):
            off = 'all' if v == 'off' else v[4:]
            p = adaptive.PILOT
            if mode != 'tank' and inert(bench, stem, rc, off, sides[rc], p):
                sv, d, alike = None, 0.0, True
            else:
                sv = pilot = side(rc, off, p, js)[0]
                d = value(sv, p) - value(sides[rc], p) if value(sv, p) is not None and value(sides[rc], p) is not None else None
                alike = same(sides[rc], sv, p)
                # a racial whose pilot came out exactly as an earlier one's against the same race (off:<part> when the
                # race's other parts do nothing is off, a twin race's racials are its twin's) takes that one's row
                like = next((r for b0, s0, r in pilots if b0 is sides[rc] and twins(s0, sv, p)), None)
                if like:
                    rows.append({**like, 'race': rc, 'variant': v})
                    continue
            if alike or d is None:
                m = p
            else:
                e = pse(sides[rc], sv, p) or 0
                floor, share = g['racial']
                m = adaptive.fights(e * math.sqrt(p), max(floor, share * abs(d)), p, ceil)
            base = sides[rc]
            if m > p:
                sv = side(rc, off, m, js)[0]
                if m > n:
                    base = side(rc, None, m, js)[0]
            k = min(m, base.n(), sv.n()) if sv else m
            # the race's numbers at its own fights plus the paired difference: a racial that changes nothing is the race
            race_row = next(r for r in rows if r['race'] == rc and r['variant'] == 'race')
            a = base.score(k)
            z = sv.score(k) if sv else a
            row = {'build': stem, 'race': rc, 'variant': v, 'iters': m, 'same': alike, 'pseBase': 0.0 if alike else pse(base, sv, k)}
            for key, x in race_row.items():
                if key in a and isinstance(x, float):
                    row[key] = None if alike is False and (a[key] is None or z[key] is None) else x + ((z[key] - a[key]) if not alike else 0.0)
            if mode == 'tank':
                row['none'] = z['none']
                for s, gg in goals.items():
                    key, za, zz = SCORE_KEY[s], base.score(k, gg)['score'], sv.score(k, gg)['score']
                    row[key] = race_row[key] + (zz - za) if None not in (za, zz, race_row[key]) else None
            row['diff'] = row.get('score' if mode == 'tank' else 'carry') - race_row['score' if mode == 'tank' else 'carry'] \
                if row.get('score' if mode == 'tank' else 'carry') is not None and race_row['score' if mode == 'tank' else 'carry'] is not None else None
            rows.append(row)
            if sv:
                pilots.append((sides[rc], pilot, row))
    gear = getattr(bench, 'gear_set', None)
    sets = {rc: gear(stem, rc) for rc in races} if gear else {}
    for row in rows:
        if mode == 'heal':
            row['scoreScale'] = HEAL_SCALE  # the unit of its carries and errors: rows without it are the raw carry (tankheal.race_results)
        row.pop('factionSet', None)  # a row taken from a twin keeps its own race's set
        if sets.get(row['race']):
            row['factionSet'] = sets[row['race']]
    return rows
