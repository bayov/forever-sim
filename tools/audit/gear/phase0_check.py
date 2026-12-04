#!/usr/bin/env python3
"""The gear pass's mechanical checks on the Phase 0 lists (orchestration/standards.md 43, passes/gear.md).

Run from the repo root: python3 tools/audit/gear/phase0_check.py [--noise 1.0] [--max-gpd 30] [--max-gold-per-pct 3000]

For every spec in tools/rotopt/phase0_specs.json it reads the list (ui/<dir>/bis/...), its gear set and the content
checks (tools/rotopt/phase0_content.json, phase0_enchants.json), and for every DPS request in tools/dps_report/req
and every race override in req/races the gear the report sims. Each line starting with '!' is a finding to read:

  - a pick or enchant the content check doesn't list, marks "out" or "infeasible", or puts over the gold line;
  - a pick or enchant of the other faction (the content check's "faction" against the list's faction, or a race
    override's race);
  - the gear set not matching the list's picks and enchants;
  - an open item more than --noise DPS above the slot's pick: the search stopped short there. An item tagged
    "infeasible" or "out" (by the content check today or on the list's own row) or over the gold line ranks but is
    never a pick, so it may sit above the pick (Nacreous Shell Necklace above the casters' neck picks);
  - a request whose gearSet isn't a Phase 0 set, has a hit-trade step (_hit), or whose equipment isn't that set's.

A tank or healer row (bench in phase0_specs.json, 2026-11-25) is scored in its report's score, not DPS, so its line
is bis_phase0.sh's: --max-gold-per-pct (3000g) per 1% of the row's scoreRef, 3000 * 100 / scoreRef gold per point of
score, against its own goldPerDps. Its request (the row's reqFile) must wear its gear set, like a DPS request.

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


def faction_of(race):
    race = re.sub(r'^Race', '', race or '').replace(' ', '')
    return 'Alliance' if race in ALLIANCE else 'Horde' if race in HORDE else None


# The bench ranks run at 1000 iterations, and their noise is far above 0.1% of scoreRef: about 2 standard errors is
# 0.5% of scoreRef on tankbench (warrior 17, paladin 14 points) and 1.5% on healbench (about 2 points at 130),
# as measured in the 2026-11-25 Phase 0 tank and healer round.
BENCH_NOISE_PCT = {'tank': 0.5, 'heal': 1.5}


# How far a healer list's score may sit from the Healing report's bench, in percent of the bench score (see above).
LIST_BENCH_PCT = {'heal': 1.0}
HEAL_PACK = 'tools/dps_report/raw/bench/heal.tgz'


def heal_tables(pack):
    """The carries in a Healing pack's healbench tables: {(role, boss): {request stem: carry}}."""
    out = {}
    with tarfile.open(pack) as tf:
        for m in tf.getmembers():
            name = os.path.basename(m.name)
            if not re.fullmatch(r'(tank|raid)_\w+\.txt', name):
                continue
            role, boss = name[:-len('.txt')].split('_', 1)
            for line in tf.extractfile(m).read().decode().splitlines():
                cells = [c.strip() for c in line.strip().strip('|').split('|')]
                if line.startswith('| ') and cells[0] != 'Healer' and len(cells) > 2:
                    out.setdefault((role, boss), {})[cells[0]] = float(cells[-2])
    return out


def heal_bench_score(row, tables):
    """A healer row's score on the bench: 100 x the mean over its roles (healRoles) of its request's mean carry over
    the bosses, the tank role on reqFile and the raid role on raidReqFile. None when a role has no carries."""
    means = []
    for role in row.get('healRoles', 'tank').split(','):
        req = row.get('raidReqFile') if role == 'raid' else row.get('reqFile')
        stem = os.path.basename(req or '')[:-len('.json')]
        carries = [v[stem] for (r, _), v in tables.items() if r == role and stem in v]
        if not carries:
            return None
        means.append(sum(carries) / len(carries))
    return 100 * sum(means) / len(means)


def noise_of(row, noise):
    """The noise an open item may sit above the pick: noise DPS, or for a bench row noise * BENCH_NOISE_PCT% of scoreRef."""
    if row.get('bench'):
        return noise * row['scoreRef'] * BENCH_NOISE_PCT[row['bench']] / 100
    return noise


def gold_line(row, max_gpd, max_gold_per_pct):
    """The most gold a spec's list may pay per unit it adds: max_gpd per DPS, or for a tank or healer row (bench)
    max_gold_per_pct per 1% of its scoreRef, as bis_phase0.sh's nopick_of has it."""
    if row.get('bench'):
        return max_gold_per_pct * 100 / row['scoreRef']
    return max_gpd


def unit_of(row):
    return 'point of score' if row.get('bench') else 'DPS'


def load(p):
    with open(p) as f:
        return json.load(f)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--noise', type=float, default=1.0, help='DPS an open item may sit above the pick (default 1.0). A tank or healer row (bench) is scored in '
                    'points of score, and its 1000-iteration rank is noisier: --noise * 0.5%% of scoreRef on a tank '
                    '(17 points on the 3454 warrior), --noise * 1.5%% on a healer (about 2 points at 130)')
    ap.add_argument('--max-gpd', type=float, default=float(os.environ.get('MAX_GOLD_PER_DPS', 30)))
    ap.add_argument('--max-gold-per-pct', type=float, default=float(os.environ.get('MAX_GOLD_PER_PCT', 3000)),
                    help="a tank or healer list's line: gold per 1%% of its scoreRef (default 3000)")
    a = ap.parse_args()
    specs = load('tools/rotopt/phase0_specs.json')['specs']
    content = load('tools/rotopt/phase0_content.json')
    enchants = load('tools/rotopt/phase0_enchants.json')
    bad = 0

    def flag(msg):
        nonlocal bad
        bad += 1
        print('! ' + msg)

    def gpd(c, spec):
        # goldPerDps is one number per spec's list (phase0_prices.py)
        g = c.get('goldPerDps')
        return (g.get(spec) if isinstance(g, dict) else None) or 0

    def line(spec):
        return gold_line(specs.get(spec) or {}, a.max_gpd, a.max_gold_per_pct)

    classes = {}

    def class_of(spec):
        # The class of a spec, as the content check's owned field has it ("shaman"), from its request (bis_phase0.sh)
        if spec not in classes:
            row = specs.get(spec) or {}
            rp = row.get('reqFile') or f"tools/dps_report/req/{row.get('req')}.json"
            try:
                cls = load(rp)['raid']['parties'][0]['players'][0]['class']
                classes[spec] = cls.removeprefix('Class').lower()
            except (OSError, KeyError, IndexError):
                classes[spec] = None
        return classes[spec]

    def item_ok(where, iid, faction, spec):
        c = content.get(str(iid))
        if c is None:
            return flag(f'{where}: item {iid} is not in phase0_content.json')
        # An item one of our characters of the class already holds is open on that class's lists, whatever its
        # avail or price (user, 2026-12-02; owned_items.py writes the field, bis_phase0.sh reads it)
        owned = class_of(spec) in (c.get('owned') or {})
        if c.get('avail') in ('out', 'infeasible') and not owned:
            flag(f"{where}: {c.get('name')} ({iid}) is {c['avail']}: {c.get('note', '')}")
        if gpd(c, spec) > line(spec) and not owned:
            flag(f"{where}: {c.get('name')} ({iid}) costs {gpd(c, spec)}g per {unit_of(specs.get(spec) or {})}, "
                 f"over the {line(spec):g}g line")
        if faction and c.get('faction') and c['faction'] != faction:
            flag(f"{where}: {c.get('name')} ({iid}) is {c['faction']} only, the build is {faction}")

    def ench_ok(where, e, faction):
        t = enchants.get(str(e.get('spell') or e.get('id')))
        if t is None:
            return flag(f"{where}: enchant {e.get('name')} (spell {e.get('spell')}) is not in phase0_enchants.json")
        if t.get('avail') == 'out':
            flag(f"{where}: enchant {e.get('name')} is out: {t.get('note', '')}")
        if faction and t.get('faction') and t['faction'] != faction:
            flag(f"{where}: enchant {e.get('name')} is {t['faction']} only, the build is {faction}")

    tables = heal_tables(HEAL_PACK) if os.path.exists(HEAL_PACK) else {}
    sets = {}  # gear set name -> its items
    for p in glob.glob('ui/*/gear_sets/level60_phase0*.gear.json'):
        sets[os.path.basename(p)[:-len('.gear.json')]] = load(p)['items']
    set_spec = {}  # gear set name -> the spec whose list it wears, for the spec's goldPerDps
    for spec, row in specs.items():
        gp = row.get('gearOut') or f"ui/{row['dir']}/gear_sets/level60_phase0_{spec}.gear.json"
        set_spec[os.path.basename(gp)[:-len('.gear.json')]] = spec
    for spec, row in sorted(specs.items()):
        lp = row.get('out') or f"ui/{row['dir']}/bis/level60_phase0_{spec}.bis.json"
        gp = row.get('gearOut') or f"ui/{row['dir']}/gear_sets/level60_phase0_{spec}.gear.json"
        if not os.path.exists(lp):
            flag(f'{spec}: no list at {lp}')
            continue
        lst = load(lp)
        fac = lst.get('faction')
        picks, ench = {}, {}
        for slot, rows in lst['slots'].items():
            pk = [r for r in rows if r.get('bis')]
            picks[slot] = sorted(r['id'] for r in pk)
            for r in pk:
                item_ok(f'{spec} {slot}', r['id'], fac, spec)
            best = min((r['loss'] for r in pk), default=0)
            for r in rows:
                c = content.get(str(r['id'])) or {}  # today's tag, and the one the list copied when it ran
                # an item tagged infeasible (Exalted reputation, or over the gold line when the list ran) ranks but is
                # never a pick, by design (bis_phase0.sh -gear-no-pick): sitting above the pick is not a finding
                if (r.get('bis') or c.get('avail') in ('infeasible', 'out') or r.get('avail') in ('infeasible', 'out')
                        or gpd(c, spec) > line(spec)):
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
            print(f"{spec}: {lst.get('race')} {fac}, list score {lst.get('dps')}, line {line(spec):.1f}g per point of score, "
                  f"made {lst.get('made')} on sim {lst.get('sim')}")
        else:
            print(f"{spec}: {lst.get('race')} {fac}, list dps {lst.get('dps')}, made {lst.get('made')} on sim {lst.get('sim')}")

    for mp in sorted(glob.glob('tools/dps_report/req/*.meta.json')):
        bid = os.path.basename(mp)[:-len('.meta.json')]
        meta = load(mp)
        gs = meta.get('gearSet') or ''
        if not gs.startswith('level60_phase0') or '_hit' in gs:
            flag(f'{bid}: gearSet {gs} is not a Phase 0 set')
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
        mp = f'tools/dps_report/req/{bid}.meta.json'
        spec = set_spec.get(load(mp).get('gearSet')) if os.path.exists(mp) else None
        for it in ov['equipment'].get('items') or []:
            if it and it.get('id'):
                item_ok(f'{bid} as {race}', it['id'], fac, spec)
    print(f'{bad} finding(s)')


if __name__ == '__main__':
    main()
