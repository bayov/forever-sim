#!/usr/bin/env python3
"""The gear pass's mechanical checks on the Phase 0 lists (orchestration/standards.md 43, passes/gear.md).

Run from the repo root: python3 tools/audit/gear/phase0_check.py [--noise 1.0] [--phase 0]

For every spec in tools/rotopt/phase0_specs.json it reads the list (ui/<dir>/bis/...), its gear set, the item pool
(tools/rotopt/item_pool.json) and the hand checks (tools/rotopt/phase0_content.json, phase0_enchants.json), and for
every DPS request in tools/dps_report/req and every race override in req/races the gear the report sims. Each line
starting with '!' is a finding to read:

  - a pick the hand check doesn't list, or that the pool doesn't have at --phase (PHASE, 0 by default): an item of a
    later phase or one the pool excludes (not in Forever);
  - an enchant phase0_enchants.json doesn't list or marks "out";
  - a pick or enchant of the other faction (the pool's faction, or the hand check's, against the list's faction, or
    a race override's race);
  - the gear set not matching the list's picks and enchants;
  - an item of the phase more than --noise DPS above the slot's pick: the search stopped short there. There is no
    acquisition budget (user ruling 2026-12-06), so no item the phase has may sit above the pick, Exalted rewards and
    costly items included. An item the phase lacks today may, on a list made before it went.
  - a request whose gearSet isn't a Phase 0 set, has a hit-trade step (_hit), or whose equipment isn't that set's;
  - a list, gear set or race override wearing more items of a unique-equip category (the pool's uniqueCategory) than
    its limit: 1, or --artisan-cap (ARTISAN_TIER_CAP, 2 by default with Rousing Seed Pod) for Artisan's Tier (708),
    the crafted Tier 1 pieces of Phase 1 (bis_phase0.sh).

A tank or healer row (bench in phase0_specs.json, 2026-11-25) is scored in its report's score, not DPS. Its request
(the row's reqFile) must wear its gear set, like a DPS request.

A healer row's list score must also match the Healing report's bench (the main carries in
tools/dps_report/raw/bench/heal.tgz: the mean over its roles of the mean over the bosses) within LIST_BENCH_PCT['heal']
(1%) of the bench score. The list scores at 5000 iterations on the bench's seeds and the report at 1000, so the two
agree to 0.1 to 0.4% when they sim the same thing. A wider gap means one of them is stale: the Holy priest list sat
1.4% over the bench (2026-11-27) because it was ranked before the bench's Frost mage fillers changed gear.

It doesn't check sources against the game, set bonuses, hit or a DPS list's dps: the pass does those by hand.
"""
import argparse
import glob
import json
import os
import re
import tarfile

ALLIANCE = {'Human', 'Dwarf', 'Gnome', 'NightElf', 'SkyborneHighOrder'}
HORDE = {'Orc', 'Troll', 'Tauren', 'Undead', 'SkyborneWindshaper'}
ARTISANS_TIER = 708  # the client's ItemLimitCategory for Phase 1's crafted Tier 1 pieces


def over_unique(ids, categories, artisan_cap):
    """The unique-equip categories ids wear more items of than their limit, as [(category, count, limit)]."""
    counts = {}
    for i in ids:
        c = categories.get(i)
        if c:
            counts[c] = counts.get(c, 0) + 1
    out = []
    for c, n in sorted(counts.items()):
        limit = artisan_cap if c == ARTISANS_TIER else 1
        if n > limit:
            out.append((c, n, limit))
    return out


def faction_of(race):
    race = re.sub(r'^Race', '', race or '').replace(' ', '')
    return 'Alliance' if race in ALLIANCE else 'Horde' if race in HORDE else None


# The bench ranks run at 1000 iterations, and their noise is far above 0.1% of scoreRef: about 2 standard errors is
# 0.5% of scoreRef on tankbench (warrior 17, paladin 14 points) and 1.5% on healbench (about 17 points at 1100),
# as measured in the 2026-11-25 Phase 0 tank and healer round.
BENCH_NOISE_PCT = {'tank': 0.5, 'heal': 1.5}


# How far a healer list's score may sit from the Healing report's bench, in percent of the bench score (see above).
LIST_BENCH_PCT = {'heal': 1.0}
HEAL_PACK = 'tools/dps_report/raw/bench/heal.tgz'
# A healer's score per 1.0 of damage carried, the scale rotopt's lists are on.
with open(os.path.join(os.path.dirname(os.path.abspath(__file__)), '../../rotopt/heal_scale.json')) as _f:
    HEAL_POINTS = json.load(_f)['pointsPerCarry']


def heal_tables(pack):
    """The carries in a Healing pack's healbench tables: {(role, boss): {request stem: carry}}."""
    out = {}
    with tarfile.open(pack) as tf:
        for m in tf.getmembers():
            name = os.path.basename(m.name)
            if not re.fullmatch(r'(tank|raid)_\w+\.txt', name):
                continue
            role, boss = name[:-len('.txt')].split('_', 1)
            carry = None  # the Carry column, found by its header: the table gains columns
            for line in tf.extractfile(m).read().decode().splitlines():
                cells = [c.strip() for c in line.strip().strip('|').split('|')]
                if not line.startswith('| ') or len(cells) <= 2:
                    continue
                if cells[0] == 'Healer':
                    if 'Carry' not in cells:
                        break  # the tables after the first one (a healer by healer matrix) hold no carries
                    carry = cells.index('Carry')
                elif carry is not None:
                    out.setdefault((role, boss), {})[cells[0]] = float(cells[carry])
    return out


def heal_bench_score(row, tables):
    """A healer row's score on the bench: HEAL_POINTS x the mean over its roles (healRoles) of its request's mean carry over
    the bosses, the tank role on reqFile and the raid role on raidReqFile. None when a role has no carries."""
    means = []
    for role in row.get('healRoles', 'tank').split(','):
        req = row.get('raidReqFile') if role == 'raid' else row.get('reqFile')
        stem = os.path.basename(req or '')[:-len('.json')]
        carries = [v[stem] for (r, _), v in tables.items() if r == role and stem in v]
        if not carries:
            return None
        means.append(sum(carries) / len(carries))
    return HEAL_POINTS * sum(means) / len(means)


def noise_of(row, noise):
    """The noise an open item may sit above the pick: noise DPS, or for a bench row noise * BENCH_NOISE_PCT% of scoreRef."""
    if row.get('bench'):
        return noise * row['scoreRef'] * BENCH_NOISE_PCT[row['bench']] / 100
    return noise


def load(p):
    with open(p) as f:
        return json.load(f)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--noise', type=float, default=1.0, help='DPS an open item may sit above the pick (default 1.0). A tank or healer row (bench) is scored in '
                    'points of score, and its 1000-iteration rank is noisier: --noise * 0.5%% of scoreRef on a tank '
                    '(17 points on the 3454 warrior), --noise * 1.5%% on a healer (about 2 points at 130)')
    ap.add_argument('--phase', type=int, default=int(os.environ.get('PHASE', 0)),
                    help="the phase the lists are for, as bis_phase0.sh's PHASE (default 0): its lists, sets and request gearSets are level60_phase<N>")
    ap.add_argument('--artisan-cap', type=int, default=int(os.environ.get('ARTISAN_TIER_CAP') or 2),
                    help="how many Artisan's Tier items a set may wear, as bis_phase0.sh's ARTISAN_TIER_CAP (default 2)")
    a = ap.parse_args()
    specs = load('tools/rotopt/phase0_specs.json')['specs']
    content = load('tools/rotopt/phase0_content.json')
    pool = load('tools/rotopt/item_pool.json')
    pool_rows = {r['id']: r for r in pool['items']}
    excluded = {r['id']: r for r in pool['excluded']}
    categories = {r['id']: r['uniqueCategory'] for r in pool['items'] if r.get('uniqueCategory')}

    cur = {'character': False}  # the spec being checked

    def gone(iid):
        """Why the phase doesn't have the item, or None when it does."""
        if iid in excluded:
            return f"excluded from the pool: {excluded[iid]['reason']}"
        r = pool_rows.get(iid)
        if r is None:
            return 'not in the item pool'
        if r['phase'] > a.phase:
            return f"phase {r['phase']} ({r['phaseWhy']}), the lists are phase {a.phase}"
        # The user skips some items for their own character (avail "skipped"): its list
        # ("character": true in phase0_specs.json) ranks them but never picks them. The report's
        # lists count them as available (user, 2026-12-07).
        if cur['character'] and (content.get(str(iid)) or {}).get('avail') == 'skipped':
            return "skipped for the user's character (ranked, never picked)"
        return None
    enchants = load('tools/rotopt/phase0_enchants.json')
    bad = 0

    def flag(msg):
        nonlocal bad
        bad += 1
        print('! ' + msg)

    def item_ok(where, iid, faction):
        c = content.get(str(iid))
        if c is None:
            flag(f'{where}: item {iid} is not in phase0_content.json')
        why = gone(iid)
        name = (pool_rows.get(iid) or excluded.get(iid) or c or {}).get('name')
        if why:
            flag(f"{where}: {name} ({iid}) is {why}")
        only = (pool_rows.get(iid) or {}).get('faction') or (c or {}).get('faction')
        if faction and only and only != 'both' and only != faction:  # "both" opens an item to both factions
            flag(f"{where}: {name} ({iid}) is {only} only, the build is {faction}")

    def ench_ok(where, e, faction):
        t = enchants.get(str(e.get('spell') or e.get('id')))
        if t is None:
            return flag(f"{where}: enchant {e.get('name')} (spell {e.get('spell')}) is not in phase0_enchants.json")
        if t.get('avail') == 'out':
            flag(f"{where}: enchant {e.get('name')} is out: {t.get('note', '')}")
        if faction and t.get('faction') and t['faction'] != faction:
            flag(f"{where}: enchant {e.get('name')} is {t['faction']} only, the build is {faction}")

    def unique_ok(where, ids):
        for c, n, limit in over_unique(ids, categories, a.artisan_cap):
            flag(f'{where}: {n} items of unique-equip category {c}, the limit is {limit}')

    tables = heal_tables(HEAL_PACK) if os.path.exists(HEAL_PACK) else {}
    sets = {}  # gear set name -> its items
    pre = f'level60_phase{a.phase}'  # a later phase's files (bis_phase0.sh PHASE): level60_phase<N> for level60_phase0
    for p in glob.glob(f'ui/*/gear_sets/{pre}*.gear.json'):
        sets[os.path.basename(p)[:-len('.gear.json')]] = load(p)['items']
    for spec, row in sorted(specs.items()):
        lp = (row.get('out') or f"ui/{row['dir']}/bis/level60_phase0_{spec}.bis.json").replace('level60_phase0', pre, 1)
        gp = (row.get('gearOut') or f"ui/{row['dir']}/gear_sets/level60_phase0_{spec}.gear.json").replace('level60_phase0', pre, 1)
        if not os.path.exists(lp):
            flag(f'{spec}: no list at {lp}')
            continue
        lst = load(lp)
        cur['character'] = bool(row.get('character'))
        fac = lst.get('faction')
        picks, ench = {}, {}
        for slot, rows in lst['slots'].items():
            pk = [r for r in rows if r.get('bis')]
            picks[slot] = sorted(r['id'] for r in pk)
            for r in pk:
                item_ok(f'{spec} {slot}', r['id'], fac)
            best = min((r['loss'] for r in pk), default=0)
            for r in rows:
                if r.get('bis') or gone(r['id']):
                    continue
                if r['loss'] < best - noise_of(row, a.noise):
                    flag(f"{spec} {slot}: open {r['name']} ({r['id']}) sits {best - r['loss']:.2f} above the pick")
        for slot, rows in (lst.get('enchants') or {}).items():
            for r in rows:
                if r.get('bis'):
                    ench[slot] = r['id']
                    ench_ok(f'{spec} {slot}', r, fac)
        if not os.path.exists(gp):
            flag(f'{spec}: no gear set at {gp}')
            continue
        items = load(gp)['items']
        have = sorted(it['id'] for it in items if it and it.get('id'))
        want = sorted(i for v in picks.values() for i in v)
        unique_ok(f'{spec} list', want)
        unique_ok(f'{spec} gear set {gp}', have)
        if have != want:
            flag(f'{spec}: gear set {gp} differs from the list picks: only in set {sorted(set(have) - set(want))}, only in list {sorted(set(want) - set(have))}')
        set_ench = {it.get('enchant') for it in items if it and it.get('enchant')}
        missing = sorted(set(ench.values()) - set_ench)
        if missing:
            flag(f'{spec}: gear set {gp} lacks the list enchants {missing}')
        # a tank or healer request (the row's reqFile) wears its gear set, as the DPS requests below do
        rq = row.get('reqFile') if row.get('bench') else None
        if rq and os.path.exists(rq):
            eq = load(rq)['raid']['parties'][0]['players'][0].get('equipment', {}).get('items') or []
            if [(i or {}).get('id') for i in eq] != [(i or {}).get('id') for i in items]:
                flag(f'{spec}: its request {rq} does not wear {gp}')
        if row.get('bench') == 'heal' and tables and lst.get('dps') is not None:
            bench = heal_bench_score(row, tables)
            if bench is not None and abs(lst['dps'] - bench) > LIST_BENCH_PCT['heal'] * bench / 100:
                flag(f"{spec}: list score {lst['dps']} is {100 * (lst['dps'] - bench) / bench:+.1f}% off the Healing "
                     f"bench's {bench:.2f} ({HEAL_PACK}): re-rank the list or re-sim the preset")
        if row.get('bench'):
            print(f"{spec}: {lst.get('race')} {fac}, list score {lst.get('dps')}, made {lst.get('made')} on sim {lst.get('sim')}")
        else:
            print(f"{spec}: {lst.get('race')} {fac}, list dps {lst.get('dps')}, made {lst.get('made')} on sim {lst.get('sim')}")

    for mp in sorted(glob.glob('tools/dps_report/req/*.meta.json')):
        bid = os.path.basename(mp)[:-len('.meta.json')]
        meta = load(mp)
        gs = meta.get('gearSet') or ''
        if not gs.startswith(pre + '_') or '_hit' in gs:
            flag(f'{bid}: gearSet {gs} is not a Phase {a.phase} set')
            continue
        rq = load(mp.replace('.meta.json', '.json'))
        eq = rq['raid']['parties'][0]['players'][0].get('equipment', {}).get('items') or []
        if gs in sets and [(i or {}).get('id') for i in eq] != [(i or {}).get('id') for i in sets[gs]]:
            flag(f'{bid}: its equipment is not {gs}')
    for op in sorted(glob.glob('tools/dps_report/req/races/*.json')):
        ov = load(op)
        if not ov.get('equipment'):
            continue
        bid, race = os.path.basename(op)[:-len('.json')].rsplit('.', 1)
        fac = faction_of(race)
        for it in ov['equipment'].get('items') or []:
            if it and it.get('id'):
                item_ok(f'{bid} as {race}', it['id'], fac)
        unique_ok(f'{bid} as {race}', [it['id'] for it in ov['equipment'].get('items') or [] if it and it.get('id')])
    print(f'{bad} finding(s)')


if __name__ == '__main__':
    main()
