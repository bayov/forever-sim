#!/usr/bin/env python3
"""run_races.py: race scenario sims for the dashboard's Races tab.

For every preset and every race its class can be (the request's fight, seed 1, the preset's settings otherwise), on top of the race
sweep run_build.py already did, each against the race's sweep fights at the fights the racial luck goal needs
(adaptive.py: a 1k pilot, then up to 40k; a row's pse is its paired error against the race):
  off            the race's base stats only: every racial left out (DASH_RACIALS_OFF=all)
  off:<part>     one racial part left out, for races with more than one part that can count
  beast / elemental   the same fight against that creature type (presets fight the generic boss)
  humanoid       priests only: Chastise (Dwarf priests) works on Humanoids only
No racial depends on the weapon since client 70425 (Human Ruthless works with any weapon), so there is no weapon
swap variant any more. The 2026-10-26 racial pass replaced Dwarf Earth Fury with Artisan's Precision (precision, 1% hit)
and Orc Savage with Command (command, 5% pet damage, Hunters and Warlocks only).
Every scenario of a race other than the preset's sims that race's own rotation and gear where req/races/<id>.<Race>.json
gives them (race_override.py, standards 29), the "off" rows included. A race's own gear is tuned around one of its racials
(GEAR_PART: the Dwarf's trades the hit Artisan's Precision makes spare), so a sim with that racial off wears the
preset's gear: the trade counts in the racial, and "base stats" are the race's stats on the preset's gear. A faction
set (race_gear.py's `<gearSet>_horde` / `_alliance`, the race can't wear the other faction's rewards) is worn in every
scenario: it isn't tuned around a racial, so only the Dwarf's hit trade on top of it comes off.
Results append to rv/results.jsonl, one line per sim, so a rerun only does what is missing.
Needs $DASH_BIN/wowsimcli, which build_bins.py builds. It reads DASH_RACIALS_OFF (report switches, sim/core/report_switches.go).
"""
import json, os, subprocess, sys, tempfile, copy, math, threading
from concurrent.futures import ThreadPoolExecutor

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from dashpaths import D, BIN, TREE, RNG  # base dir, binaries, merged tree (env DASH_DIR / DASH_BIN / DASH_TREE)
CLI = os.path.join(BIN, 'wowsimcli')  # built by build_bins.py (main() stops without it)
RES = os.path.join(D, 'rv', 'results.jsonl')
os.makedirs(os.path.dirname(RES), exist_ok=True)
sys.path.insert(0, D)
from run_build import CLASS_RACES  # noqa: E402
import race_override  # noqa: E402
import adaptive  # noqa: E402
import build_bins  # noqa: E402


# Racial parts that can change DPS, by race.
PARTS = {
    'Human': ['spirit', 'ruthless'], 'Dwarf': ['precision', 'chastise'], 'NightElf': ['elune', 'shadowmeld', 'starshards'],
    'Gnome': ['mind', 'eureka'], 'Orc': ['command', 'bloodfury'], 'Undead': ['touch', 'darksacrifice'],
    'Tauren': ['endurance'], 'Troll': ['berserking', 'shadowguard'], 'SkyborneHighOrder': ['windblessed', 'leyline'], 'SkyborneWindshaper': ['windblessed'],
}
PRIEST_ONLY = {'chastise', 'starshards', 'darksacrifice', 'shadowguard'}
PET_ONLY = {'command'}  # Orc Command: Hunter and Warlock pets only
# The racial a race's own gear (a race override's bonusStats or equipment) is tuned around. A sim that leaves it out
# wears the preset's gear, so the racial's bar holds the gear trade too (user ruling, 2026-10-28).
GEAR_PART = {'Dwarf': 'precision'}
TARGETS = {'beast': 'MobTypeBeast', 'elemental': 'MobTypeElemental'}
CLASS_TARGETS = {'Priest': {'humanoid': 'MobTypeHumanoid'}}  # a racial that cares about Humanoids (Chastise)
# The races with a racial that depends on the target's creature type. Every other race fights a beast, elemental or
# humanoid boss exactly as it fights the generic one (the last full run: 378 of 476 target sims bit-identical to the
# race sweep), so those rows copy the sweep's result instead of simming. RACES_ALL_TARGETS=1 sims them all again.
TARGET_RACES = {'beast': {'Dwarf', 'Troll'}, 'elemental': {'SkyborneHighOrder', 'SkyborneWindshaper'}, 'humanoid': {'Dwarf'}}
ALL_TARGETS = os.environ.get('RACES_ALL_TARGETS') == '1'


def player(req):
    return req['raid']['parties'][0]['players'][0]


def parts_for(cls, race, req):
    return [p for p in PARTS.get(race, []) if (p not in PRIEST_ONLY or cls == 'Priest')
            and (p not in PET_ONLY or cls in ('Hunter', 'Warlock'))]


def gear_on(race, off):
    """Whether a sim with these racial parts left out wears the race's own gear: not when the racial it is tuned around
    is out."""
    return not off or (off != 'all' and GEAR_PART.get(race) not in off.split(','))


def scenario_req(req, race, off=None, mob=None, bid=None, meta=None):
    if bid:
        ov = race_override.load(bid, race, meta)
        if race_override.racial_gear(ov) and race not in GEAR_PART:
            raise RuntimeError(f'{bid} {race}: a gear override, and no GEAR_PART says which racial it is tuned around')
    req, _ = race_override.apply(req, bid, race, meta, gear=gear_on(race, off)) if bid else (copy.deepcopy(req), None)
    player(req)['race'] = 'Race' + race
    if mob:
        req['encounter']['targets'][0]['mobType'] = mob
    return req, ({'DASH_RACIALS_OFF': off} if off else {})


def fights(req, env, seed, count):
    """Per-fight DPS of `count` fights from `seed`."""
    req = copy.deepcopy(req)
    req['simOptions'] = {'iterations': count, 'randomSeed': str(seed), 'saveAllValues': True, **RNG}
    e = dict(os.environ)
    e.pop('DASH_NAMES', None)
    e.pop('DASH_RACIALS_OFF', None)
    e.update(env)
    with tempfile.TemporaryDirectory() as d:
        i, o = os.path.join(d, 'i.json'), os.path.join(d, 'o.json')
        json.dump(req, open(i, 'w'))
        subprocess.run([CLI, 'sim', '--infile', i, '--outfile', o], check=True, capture_output=True, cwd=TREE, env=e)
        r = json.load(open(o))
    if r.get('error'):
        raise RuntimeError(r['error']['message'][:500])
    return r['raidMetrics']['parties'][0]['players'][0]['dps'].get('allValues', [])


def sim(req, race, off=None, mob=None, bid=None, meta=None):
    """A scenario against the race's sweep, at the fights the racial luck goal needs (adaptive.py): a pilot of PILOT fights
    of both, then both topped up to N from the pilot's paired spread. The DPS is the sweep's plus the paired difference
    (so a scenario that changes nothing is the sweep's DPS exactly); pse is the difference's error."""
    sreq, env = scenario_req(req, race, off, mob, bid, meta)
    breq = race_override.apply(req, bid, race, meta)[0]  # the sweep's request (run_build.py's race_sweep)

    def both(n):
        return (adaptive.values(bid, breq, None, n, lambda s, c: fights(breq, {}, s, c)),
                adaptive.values(bid, sreq, env, n, lambda s, c: fights(sreq, env, s, c)))

    vb, vs = both(adaptive.PILOT)
    d, spread, _ = adaptive.paired(vb, vs)
    n = adaptive.fights(spread, adaptive.goal('racial', d), adaptive.PILOT)
    if n > adaptive.PILOT:
        vb, vs = both(n)
    d, _, pse = adaptive.paired(vb, vs)
    base = sweep_result(bid, race) or (adaptive.mean(vb), adaptive.sd(vb) / math.sqrt(len(vb)))
    return {'dps': round(base[0] + d, 3), 'se': round(math.hypot(base[1], pse), 3), 'pse': round(pse, 3), 'iters': n,
            'same': all(x == y for x, y in zip(vb, vs))}


def sweep_result(bid, race):
    """The race sweep's (dps, se) for this race from out/<bid>.json (run_build.py), or None."""
    try:
        o = json.load(open(os.path.join(D, 'out', bid + '.json')))
    except (OSError, ValueError):
        return None
    t = os.path.getmtime(os.path.join(D, 'out', bid + '.json'))
    if any(t < os.path.getmtime(p) for p in [os.path.join(D, 'req', bid + '.json')] + race_override.files(bid)):
        return None  # simmed before the request or a race override last changed
    r = next((r for r in o.get('races', []) if r['race'] == race), None)
    if r and r.get('override') != race_override.summary(race_override.load(bid, race)):
        return None  # simmed with another race override than the current one
    return (round(r['dps'], 3), round(r['se'], 3), r.get('iters')) if r else None


def tasks(bid):
    req = json.load(open(os.path.join(D, 'req', bid + '.json')))
    meta = json.load(open(os.path.join(D, 'req', bid + '.meta.json')))
    cls = meta['class']
    for race in CLASS_RACES[cls]:
        yield (bid, race, 'off'), lambda race=race: sim(req, race, off='all', bid=bid, meta=meta)
        ps = parts_for(cls, race, req)
        if len(ps) > 1:
            for p in ps:
                yield (bid, race, 'off:' + p), lambda race=race, p=p: sim(req, race, off=p, bid=bid, meta=meta)
        for t, mob in {**TARGETS, **CLASS_TARGETS.get(cls, {})}.items():
            same = None if ALL_TARGETS or race in TARGET_RACES[t] else sweep_result(bid, race)
            if same:
                yield (bid, race, t), lambda same=same: {'dps': same[0], 'se': same[1], 'pse': 0.0, 'iters': same[2], 'same': True}
            else:
                yield (bid, race, t), lambda race=race, mob=mob: sim(req, race, mob=mob, bid=bid, meta=meta)


def main(ids):
    build_bins.require(CLI)
    done = set()
    if os.path.exists(RES):
        for line in open(RES):
            x = json.loads(line)
            done.add((x['build'], x['race'], x['variant']))
    todo = [(k, f) for b in ids for k, f in tasks(b) if k not in done]
    print(len(todo), 'sims to run', flush=True)
    lock = threading.Lock()
    n = [0]

    def go(kf):
        (b, race, v), f = kf
        try:
            row = f()
        except Exception as e:
            print('FAIL', b, race, v, str(e)[:300], flush=True)
            return
        with lock:
            with open(RES, 'a') as fh:
                fh.write(json.dumps({'build': b, 'race': race, 'variant': v, **row}) + '\n')
            n[0] += 1
            if n[0] % 50 == 0:
                print(n[0], 'done', flush=True)

    with ThreadPoolExecutor(int(os.environ.get("PAR", "4"))) as ex:  # PAR: sims at a time
        list(ex.map(go, todo))
    print('finished', n[0], flush=True)


if __name__ == '__main__':
    ids = sys.argv[1:] or sorted(p[:-5] for p in os.listdir(os.path.join(D, 'req')) if p.endswith('.json') and not p.endswith('.meta.json'))
    ids = [i.replace('.json', '') for i in ids if not i.endswith('.meta')]
    # the encounter presets (a creature-type boss) get only run_build's race sweep
    ids = [i for i in ids if not json.load(open(os.path.join(D, 'req', i + '.meta.json'))).get('encounter')]
    main(ids)
