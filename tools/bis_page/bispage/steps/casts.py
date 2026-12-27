"""Uses per fight of the one-use consumables, for the Consumables tab's gold per fight.

The jobs are the cons_sims jobs that an item or slot names in its "uses" (the job whose casts count for
it). Each runs on wowsimcli at the list's fight length (casts_iters iterations, a fixed seed), and we
count each item's casts per fight from the player's actions. An item with no item action in the sim
output (Juju Flurry) names the spell to count instead ("spell"), kept as "spell:<id>". The result is
{job: {"<item id>" or "spell:<id>": casts per fight, "_dps": the run's DPS}}.
"""
import json
import os
import subprocess
from concurrent.futures import ThreadPoolExecutor

from bispage.steps import cons_sims


def cast_jobs(data):
    """The jobs whose casts the tab reads, in config order."""
    names = []
    for s in data['slots']:
        for u in [s.get('uses')] + [it.get('uses') for it in s['items']]:
            if u and u.get('job') and u['job'] not in names:
                names.append(u['job'])
    return names


def spells(data):
    return sorted({it['uses']['spell'] for s in data['slots'] for it in s['items'] if (it.get('uses') or {}).get('spell')})


def inputs(ctx):
    cfg = cons_sims.cfg_of(ctx)
    return [ctx.list_path, ctx.path(ctx.spec['request']), ctx.path(cfg['slots']), ctx.binary('wowsimcli'),
            ctx.spec.get('race'), ctx.spec.get('professions'), ctx.dur, cfg.get('casts_iters', 2000)]


def run(ctx, work):
    data = cons_sims.slots_data(ctx)
    iters = cons_sims.cfg_of(ctx).get('casts_iters', 2000)
    req = cons_sims.bis_request(ctx)
    count_spells = set(spells(data))
    cli = ctx.binary('wowsimcli')

    def one(name):
        d = cons_sims.apply_job(req, data['jobs'][name])
        d['encounter']['duration'] = ctx.dur
        d['simOptions'] = {'iterations': iters, 'randomSeed': '5'}
        fi, fo = os.path.join(work, name + '.json'), os.path.join(work, name + '.out.json')
        json.dump(d, open(fi, 'w'))
        subprocess.run([cli, 'sim', '--infile', fi, '--outfile', fo], check=True, capture_output=True)
        pl = json.load(open(fo))['raidMetrics']['parties'][0]['players'][0]
        res = {}
        for a in pl['actions']:
            n = sum(t.get('casts', 0) for t in a['targets'])
            if 'itemId' in a['id']:
                res[str(a['id']['itemId'])] = res.get(str(a['id']['itemId']), 0) + n / iters
            elif a['id'].get('spellId') in count_spells:
                k = f'spell:{a["id"]["spellId"]}'
                res[k] = res.get(k, 0) + n / iters
        res['_dps'] = pl['dps']['avg']
        return name, res

    with ThreadPoolExecutor(min(ctx.jobs, cons_sims.MAX_PARALLEL)) as ex:
        return dict(ex.map(one, cast_jobs(data)))
