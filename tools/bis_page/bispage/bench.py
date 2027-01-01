"""How a tank or healer list is scored: rotopt's flags and the bosses' fight lengths.

A list of a bench spec (tools/rotopt/phase0_specs.json, "bench") isn't scored in DPS on one fight length. A
tank's score is its preset's tank score, the mean over the tank report's bosses, each at its own length and
healing (tools/tankscore, docs/tank_sim.md). The preset is the spec's row in phase0_specs.json, and the
bosses are tankheal.py's BOSSES, so neither is written down here. The scale is tankscore's too: every number
rotopt prints already has it.

A healer's score is the damage carried in its roles on the same bosses (docs/healing_sim.md), scaled by
tools/rotopt/heal_scale.json inside rotopt. Small changes to a healer (a consumable, some of one stat) go
through heal_scores: one rotopt run scores them all on the base's fights, since a run of its own for each
would be far noisier than the change.
"""
import json
import os
import re
import subprocess

from bispage.core import REPO

SPECS = os.path.join(REPO, 'tools', 'rotopt', 'phase0_specs.json')
TANKHEAL = os.path.join(REPO, 'tools', 'dps_report', 'tankheal.py')


def row(ctx):
    """The list's row in phase0_specs.json when it's a bench spec's, or None for a DPS list."""
    r = json.load(open(SPECS))['specs'].get(ctx.list.get('spec') or '')
    return r if r and r.get('bench') else None


def bosses():
    """The bench's boss files, relative to the repo (tankheal.py's BOSSES)."""
    m = re.search(r'^BOSSES = \[(.*?)\]', open(TANKHEAL).read(), re.M | re.S)
    return [f'tools/encounters/{b}.json' for b in re.findall(r"'(\w+)'", m.group(1))]


def flags(ctx):
    """rotopt's scoring flags for the list, or None for a DPS list. The bosses set the fight lengths, and a
    tank's uses are simmed as they come."""
    r = row(ctx)
    if r is None:
        return None
    if r['bench'] == 'heal':
        raid = raid_request(ctx)
        return ['-use-dur', '0', '-heal-roles', r['healRoles'], '-heal-encounter', ','.join(bosses()),
                *(['-heal-raid-settings', write(raid, os.path.join(ctx.cache, 'bench'), 'raid')] if raid else [])]
    return ['-use-dur', '0', '-tank', r['tankPreset'], '-tank-encounter', ','.join(bosses())]


def healer(ctx):
    """Whether the list is scored as a healer's."""
    r = row(ctx)
    return bool(r) and r['bench'] == 'heal'


def write(req, work, name):
    """Writes a request and answers its path."""
    os.makedirs(work, exist_ok=True)
    path = os.path.join(work, name + '.json')
    with open(path, 'w') as f:
        json.dump(req, f, sort_keys=True)
    return path


def as_player(ctx, req):
    """The request with the spec's race and professions."""
    pl = req['raid']['parties'][0]['players'][0]
    if ctx.spec.get('race'):
        pl['race'] = ctx.spec['race']
    for i, p in enumerate(ctx.spec.get('professions') or [], 1):
        pl[f'profession{i}'] = p
    return req


def raid_request(ctx):
    """A healer's request for its raid slots, None when it only heals tanks. rotopt puts the set on it."""
    f = (row(ctx) or {}).get('raidReqFile')
    return as_player(ctx, json.load(open(os.path.join(REPO, f)))) if f else None


def heal_scores(ctx, base, variants, iters, work):
    """{name: {'dps': score, 'se': the error of its difference to base}} for a healer's base request and its
    variants {name: (request, raid request or None)}. base is under "base", with no error of its own."""
    settings = write(base, work, 'base')
    apl = write(base['raid']['parties'][0]['players'][0]['rotation'], work, 'apl')
    rows = [{'name': n, 'settings': write(req, work, n), **({'raid': write(raid, work, n + '.raid')} if raid else {})}
            for n, (req, raid) in variants.items()]
    out = os.path.join(work, 'scores.json')
    if os.path.exists(out):
        os.remove(out)
    o = subprocess.run([ctx.binary('rotopt'), '-apl', apl, '-settings', settings, *flags(ctx), '-confirm-iters', str(iters),
                        '-heal-variants', write({'variants': rows}, work, 'variants'), '-heal-variants-out', out],
                       capture_output=True, text=True, cwd=REPO)
    if not os.path.exists(out):
        raise SystemExit(f'healer sims failed in {work}:\n{(o.stdout + o.stderr)[-400:]}')
    return {r['name']: {'dps': r['score'], 'se': r['diffSe']} for r in json.load(open(out))}


def lengths(ctx):
    """The fight lengths in seconds the list is scored on: each boss's, or the list's one length."""
    if row(ctx) is None:
        return [ctx.dur]
    return [json.load(open(os.path.join(REPO, b)))['encounter']['duration'] for b in bosses()]


def inputs(ctx):
    """What a step's sims depend on beyond a DPS list's inputs."""
    f = flags(ctx)
    return [*f, *(os.path.join(REPO, b) for b in bosses())] if f else []
