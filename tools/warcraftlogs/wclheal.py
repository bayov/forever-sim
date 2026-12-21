"""What real healers do on a boss, from Warcraft Logs: the healer side of the healing bench.

    python3 tools/warcraftlogs/wclheal.py fetch --encounter 3345 --budget 100 -o heal_logs.json
    python3 tools/warcraftlogs/wclheal.py summary heal_logs.json -o heal_logs.md

`fetch` takes the kills an encounter file was mined from (the raid pull files' `reports`, by default
tools/encounters/logs/forever_hyjal_raid.json; `--raid` for another, `--fight CODE:ID` by hand), finds their
healers (Warcraft Logs' healer role) and reads two queries a healer (about 1 point each, cached forever):
every event of the healer with includeResources (casts carry the healer's mana and each cast's cost), and the
auras on the healer (the Buffs type reads sourceID as the aura's holder). The kill's own data (fights, damage
taken, deaths, roles, Healing table) is what `wclraid.raid_fight` reads, mostly cached by the raid pull.

Per healer and kill it keeps (docs/healing_sim.md, the healers against the logs):

- healing: raw, effective, overheal, absorbs (a shield's `absorbed` events), by spell and by rank, crits on
  direct heals, and the effective healing on the tanks (the bosses' swing targets), on the healer and on the rest
- casts: by spell and rank, a minute, and Warcraft Logs' active time (the Healing table's `activeTime`)
- mana: the first and last reading, the lowest, the time under 10%, the costs of the casts, the logged gains
  by source (Blessing of Wisdom, Mana Spring, potions, runes, Innervate's ticks...) and what is left
  unlogged (Spirit, mp5 and the like: last - first + spent - logged gains)
- HoTs: the healer's HoT-seconds a second by spell (the average count up) and the share of the kill each tank
  had one of the healer's HoTs
- dispels, the auras on the healer (Innervate, Power Infusion...) with their uptime, deaths of the kill
- the combatant info: stats, gear and talents, in the form tools/wclsim's records take (gear, talents_raw)

`compare` sets the log's healers beside tools/wclsim's healer mode (`wclsim heal`: each log healer on its own
gear and talents in the healing bench, and the presets as they ship): per spec and role, the same numbers from
both, and the spell mix side by side.

`summary` prints per spec (and per role when the healer's healing went mostly on the tanks or on the raid) the
median and quartiles of each number, the spell mix and the ranks.
"""
import argparse, collections, json, os, re, statistics, sys

sys.path.insert(0, os.path.dirname(__file__))
import wcl, wclraid

RAID = 'tools/encounters/logs/forever_hyjal_raid.json'
MANA = 0
DISPELS = {'Cleanse', 'Purify', 'Dispel Magic', 'Abolish Disease', 'Cure Disease', 'Abolish Poison', 'Cure Poison',
           'Remove Curse', 'Cleanse Spirit', 'Purge'}


def bench_fights(path, encounters):
    d = json.load(open(path))
    out = []
    for enc in encounters:
        for rf in d.get(str(enc), {}).get('reports', []):
            c, f = rf.split(':')
            out.append((int(enc), c, int(f)))
    return out


def healer_events(code, fight, hid, buffs=True):
    own = wcl.events(code, fight, source_id=hid, resources=True)
    if not buffs:
        return own, []
    return own, [e for e in wcl.events(code, fight, data_type='Buffs', source_id=hid) if e.get('targetID') == hid]


def light_fight(code, fid):
    """What analyze needs of a kill without its damage taken (the costly part of wclraid.raid_fight): the
    tanks are Warcraft Logs' tank role, not the bosses' swing targets."""
    meta = wcl.report_meta(code)
    fight = next(f for f in meta['fights'] if f['id'] == fid)
    if not fight.get('encounterID'):
        return None
    actors = {x['id']: x for x in meta['masterData']['actors']}
    players = {i for i in fight.get('friendlyPlayers') or [] if actors.get(i, {}).get('type') == 'Player'}
    roles = wclraid.player_details(code, fid)
    deaths = [e for e in wcl.events(code, fid, data_type='Deaths') if e['type'] == 'death' and e.get('targetID') in players]
    return {'code': code, 'fight': fid, 'encounter': fight['encounterID'], 'actors': actors, 'roles': roles,
            'tanks': {t['id'] for t in roles.get('tanks', [])}, 'deaths': deaths,
            'heal_sources': wclraid.table(code, fid, 'Healing').get('entries', []),
            # Some reports name their abilities with the rank ("Flash Heal (Rank 7)"): the spell's name is the
            # name without it, the rank being in the ranks count by spell ID.
            'names': {x['gameID']: re.sub(r' \(Rank \d+\)$', '', x['name']) for x in meta['masterData']['abilities']}}


def intervals(evs, key, start, end):
    """Seconds an aura was up per key, from apply/refresh/remove events."""
    up, since = collections.defaultdict(float), {}
    for e in evs:
        k = key(e)
        if k is None:
            continue
        t = e['timestamp']
        if e['type'] in ('applybuff', 'applydebuff'):
            since.setdefault(k, t)
        elif e['type'] in ('refreshbuff', 'applybuffstack', 'refreshdebuff'):
            since.setdefault(k, t)
        elif e['type'] in ('removebuff', 'removedebuff'):
            up[k] += (t - since.pop(k, start)) / 1000
    for k, t in since.items():
        up[k] += (end - t) / 1000
    return up


def analyze(rf, h, own, buffs, enc):
    """One healer's numbers on one kill."""
    code, fid = rf['code'], rf['fight']
    meta = wcl.report_meta(code)
    f = next(x for x in meta['fights'] if x['id'] == fid)
    start, end = f['startTime'], f['endTime']
    secs = (end - start) / 1000
    hid = h['id']
    actors = rf['actors']
    mine = {hid} | {a for a, x in actors.items() if x.get('petOwner') == hid}
    names = rf['names']
    tanks = rf['tanks']

    def nm(i):
        return names.get(i, str(i))

    spells = collections.defaultdict(lambda: collections.Counter())
    ranks = collections.defaultdict(collections.Counter)
    eff_by = collections.Counter()
    tick_ids = set()
    mana = []
    cost = 0.0
    gains = collections.Counter()
    waste = 0.0
    dispels = collections.Counter()
    for e in own:
        t = e['type']
        src, dst = e.get('sourceID'), e.get('targetID')
        ab = e.get('abilityGameID')
        if t == 'cast' and src == hid:
            n = nm(ab)
            spells[n]['casts'] += 1
            ranks[n][ab] += 1
            for r in e.get('classResources') or []:
                if r.get('type') == MANA:
                    cost += r.get('cost', 0) or 0
                    mana.append((e['timestamp'], r['amount'], r['max']))
            if n in DISPELS:
                dispels[n] += 1
        elif t == 'heal' and src in mine:
            n = nm(ab)
            s = spells[n]
            amt, over, absd = e.get('amount', 0), e.get('overheal', 0), e.get('absorbed', 0)
            s['raw'] += amt + over + absd
            s['eff'] += amt + absd
            s['over'] += over
            if e.get('tick'):
                s['ticks'] += 1
                tick_ids.add(ab)
            else:
                s['hits'] += 1
                if e.get('hitType') == 2:
                    s['crits'] += 1
            grp = 'tank' if dst in tanks else 'self' if dst == hid else 'raid'
            s['eff_' + grp] += amt + absd
            eff_by[grp] += amt + absd
        elif t == 'absorbed' and src in mine:
            n = nm(ab)
            s = spells[n]
            s['raw'] += e.get('amount', 0)
            s['eff'] += e.get('amount', 0)
            s['absorb'] += e.get('amount', 0)
            grp = 'tank' if dst in tanks else 'self' if dst == hid else 'raid'
            s['eff_' + grp] += e.get('amount', 0)
            eff_by[grp] += e.get('amount', 0)
        elif t == 'resourcechange' and dst == hid and e.get('resourceChangeType') == MANA:
            gains[nm(ab)] += e.get('resourceChange', 0) - e.get('waste', 0)
            waste += e.get('waste', 0)
            for r in e.get('classResources') or []:
                if r.get('type') == MANA:
                    mana.append((e['timestamp'], r['amount'], r['max']))
        elif t == 'dispel' and src == hid:
            dispels[nm(ab)] += 1

    # HoTs: the healer's own buffs on others whose heal ticks.
    hot_evs = [e for e in own if e.get('sourceID') == hid and e.get('abilityGameID') in tick_ids
               and e['type'] in ('applybuff', 'refreshbuff', 'removebuff', 'applybuffstack')]
    hot_up = intervals(hot_evs, lambda e: (e['abilityGameID'], e['targetID']), start, end)
    hot_secs = collections.Counter()
    for (ab, tgt), s in hot_up.items():
        hot_secs[nm(ab)] += s
    tank_cover = {}
    for tk in tanks:
        evs = [e for e in hot_evs if e['targetID'] == tk]
        if evs:
            u = intervals(evs, lambda e: 1, start, end)
            tank_cover[str(tk)] = round(min(u.get(1, 0) / secs, 1), 3)
        else:
            tank_cover[str(tk)] = 0.0

    aura_up = intervals(sorted(buffs, key=lambda e: e['timestamp']),
                        lambda e: nm(e['abilityGameID']) if e['type'].endswith('buff') or 'stack' in e['type'] else None,
                        start, end)
    aura_src = collections.defaultdict(set)
    for e in buffs:
        if e['type'] == 'applybuff':
            aura_src[nm(e['abilityGameID'])].add('self' if e.get('sourceID') == hid else 'other')

    mana.sort()
    m = {}
    if mana:
        mx = max(x[2] for x in mana)
        first, last = mana[0][1], mana[-1][1]
        low = min(x[1] for x in mana)
        under = 0.0
        first_under = None
        for (t0, a0, _), (t1, _, _) in zip(mana, mana[1:] + [(end, 0, 0)]):
            if a0 < 0.1 * mx:
                under += (t1 - t0) / 1000
                if first_under is None:
                    first_under = (t0 - start) / 1000
        logged = sum(gains.values())
        m = {'max': mx, 'first': first, 'last': last, 'low': low, 'last_pct': last / mx if mx else None,
             'low_pct': low / mx if mx else None, 'secs_under_10': under, 'first_under_10': first_under,
             'spent': cost, 'logged_gain': logged, 'waste': waste,
             'unlogged_gain': last - first + cost - logged, 'gains': dict(gains.most_common())}

    ci = next((e for e in own if e['type'] == 'combatantinfo' and e.get('sourceID') == hid), None)
    hs = next((x for x in rf['heal_sources'] if x.get('id') == hid), {})
    raw = sum(s['raw'] for s in spells.values())
    eff = sum(s['eff'] for s in spells.values())
    out = {
        'encounter': enc, 'report': code, 'fight': fid, 'secs': secs, 'id': hid, 'name': h.get('name'),
        'class': h.get('type'), 'spec': (h.get('specs') or [{}])[0].get('spec'),
        'healers': len(rf['roles'].get('healers', [])), 'tanks': len(tanks),
        'deaths_tanks': sum(1 for d in rf['deaths'] if d['targetID'] in tanks),
        'deaths_others': sum(1 for d in rf['deaths'] if d['targetID'] not in tanks),
        'hps_raw': raw / secs, 'hps_eff': eff / secs, 'overheal': (raw - eff) / raw if raw else 0,
        'eff_tank': eff_by['tank'], 'eff_self': eff_by['self'], 'eff_raid': eff_by['raid'],
        'tank_share': eff_by['tank'] / eff if eff else 0,
        'active': (hs.get('activeTime') or 0) / 1000 / secs,
        'casts_per_min': sum(s['casts'] for s in spells.values()) * 60 / secs,
        'spells': {k: dict(v) for k, v in spells.items()},
        'ranks': {k: {str(a): n for a, n in v.items()} for k, v in ranks.items()},
        'hot_avg_up': {k: v / secs for k, v in hot_secs.items()}, 'tank_hot_cover': tank_cover,
        'mana': m, 'dispels': dict(dispels),
        'auras': {k: {'up': round(min(v / secs, 1), 3), 'from': sorted(aura_src.get(k, []))} for k, v in aura_up.items()},
    }
    if ci:
        out['stats'] = {k: ci.get(k) for k in ('strength', 'agility', 'stamina', 'intellect', 'spirit', 'critSpell',
                                               'hasteSpell', 'armor')}
        out['gear'] = [{'slot': i, 'id': g.get('id', 0), 'enchant': g.get('permanentEnchant', 0),
                        'temp_enchant': g.get('temporaryEnchant', 0), 'gems': g.get('gems') or [],
                        'bonusIDs': g.get('bonusIDs') or []} for i, g in enumerate(ci.get('gear') or [])]
        out['talents_raw'] = ci.get('talentTree') or []
        out['auras_at_pull'] = [{'id': a.get('ability'), 'name': a.get('name')} for a in ci.get('auras') or []]
    return out


def cmd_fetch(a):
    fights = [(a.encounter[0] if a.encounter else 0, *x.split(':')) for x in a.fight] if a.fight else \
        bench_fights(a.raid, a.encounter)
    old = {}
    if a.append and os.path.exists(a.o):
        for r in json.load(open(a.o)):
            old[(r['report'], r['fight'], r['id'])] = r
    out = dict(old)
    try:
        for enc, code, fid in fights:
            fid = int(fid)
            rf = light_fight(code, fid) if a.light else wclraid.raid_fight(code, fid)
            if rf is None:
                print(f'{code}:{fid}: not a boss fight', file=sys.stderr)
                continue
            enc = enc or rf['encounter']
            for h in rf['roles'].get('healers', []):
                if (code, fid, h['id']) in out:
                    continue
                own, buffs = healer_events(code, fid, h['id'], not a.no_buffs)
                out[(code, fid, h['id'])] = analyze(rf, h, own, buffs, enc)
                r = out[(code, fid, h['id'])]
                print(f'{enc} {code}:{fid} {r["class"]} {r["spec"]} {r["name"]}: {r["hps_eff"]:.0f} EHPS, '
                      f'{100 * r["overheal"]:.0f}% overheal, {100 * r["tank_share"]:.0f}% on tanks', file=sys.stderr)
    except wcl.BudgetError as e:
        print(f'stopped: {e}', file=sys.stderr)
    json.dump(list(out.values()), open(a.o, 'w'), indent=1, ensure_ascii=False)
    print(f'{len(out)} healers in {a.o}', file=sys.stderr)
    print(wcl.summary(), file=sys.stderr)


def q(xs):
    xs = sorted(x for x in xs if x is not None)
    if not xs:
        return '-'
    if len(xs) < 4:
        return f'{statistics.median(xs):.3g}'
    qs = statistics.quantiles(xs, n=4)
    return f'{qs[1]:.3g} ({qs[0]:.3g}-{qs[2]:.3g})'


def role_of(r, cut):
    return 'tank' if r['tank_share'] >= cut else 'raid' if r['tank_share'] <= 1 - cut else 'mixed'


def cmd_summary(a):
    rs = json.load(open(a.file))
    groups = collections.defaultdict(list)
    for r in rs:
        groups[(r['class'], r['spec'])].append(r)
        groups[(r['class'], r['spec'], role_of(r, a.cut))].append(r)
    lines = [f'# Healers in the logs: {len(rs)} healer-kills', '',
             f'Role: tank when {100 * a.cut:.0f}%+ of the effective healing went on the tanks, raid when '
             f'{100 * (1 - a.cut):.0f}% or less, mixed between. Medians (quartiles).', '']
    for k in sorted(groups, key=lambda k: (k[0], str(k[1]), len(k), k[2:] if len(k) > 2 else ())):
        g = groups[k]
        lines.append(f'## {" ".join(str(x) for x in k)} (n={len(g)}, bosses {dict(collections.Counter(r["encounter"] for r in g))})')
        lines.append('')
        for label, fn in [('EHPS', lambda r: r['hps_eff']), ('HPS raw', lambda r: r['hps_raw']),
                          ('overheal', lambda r: r['overheal']), ('share on tanks', lambda r: r['tank_share']),
                          ('active time', lambda r: r['active']), ('casts a minute', lambda r: r['casts_per_min']),
                          ('mana last %', lambda r: r['mana'].get('last_pct')),
                          ('mana low %', lambda r: r['mana'].get('low_pct')),
                          ('secs under 10% mana', lambda r: r['mana'].get('secs_under_10')),
                          ('mana spent /s', lambda r: r['mana'].get('spent', 0) / r['secs']),
                          ('logged mana gain /s', lambda r: r['mana'].get('logged_gain', 0) / r['secs']),
                          ('unlogged mana gain /s', lambda r: (r['mana'].get('unlogged_gain') or 0) / r['secs']),
                          ('max mana', lambda r: r['mana'].get('max')),
                          ('int', lambda r: (r.get('stats') or {}).get('intellect')),
                          ('spirit', lambda r: (r.get('stats') or {}).get('spirit')),
                          ('spell crit (sheet)', lambda r: (r.get('stats') or {}).get('critSpell'))]:
            lines.append(f'- {label}: {q([fn(r) for r in g])}')
        tot_eff = sum(r['hps_eff'] * r['secs'] for r in g)
        mix = collections.defaultdict(collections.Counter)
        for r in g:
            for n, s in r['spells'].items():
                for kk, v in s.items():
                    mix[n][kk] += v
        lines += ['', '| Spell | Share of eff. healing | Casts a fight | Overheal | Crit (direct) | On tanks | Ticks a fight |',
                  '|---|---|---|---|---|---|---|']
        for n, s in sorted(mix.items(), key=lambda x: -x[1]['eff']):
            if s['eff'] < 0.005 * tot_eff and s['casts'] < len(g):
                continue
            raw = s['raw'] or 1
            crit = f'{100 * s["crits"] / s["hits"]:.0f}%' if s['hits'] else '-'
            lines.append(f'| {n} | {100 * s["eff"] / tot_eff:.1f}% | {s["casts"] / len(g):.1f} | {100 * s["over"] / raw:.0f}% '
                         f'| {crit} | {100 * s["eff_tank"] / (s["eff"] or 1):.0f}% | {s["ticks"] / len(g):.0f} |')
        rk = collections.defaultdict(collections.Counter)
        for r in g:
            for n, v in r['ranks'].items():
                for ab, c in v.items():
                    rk[n][ab] += c
        lines += ['', 'Ranks (spell ID: casts): ' + '; '.join(
            f'{n} ' + ', '.join(f'{ab}:{c}' for ab, c in v.most_common())
            for n, v in sorted(rk.items(), key=lambda x: -sum(x[1].values())) if sum(v.values()) >= len(g))]
        gain = collections.Counter()
        for r in g:
            for n, v in (r['mana'].get('gains') or {}).items():
                gain[n] += v / r['secs']
        lines.append('Logged mana gains a second: ' + ', '.join(f'{n} {v / len(g):.1f}' for n, v in gain.most_common(8)))
        hot = collections.Counter()
        for r in g:
            for n, v in r['hot_avg_up'].items():
                hot[n] += v
        if hot:
            lines.append('HoTs up on average: ' + ', '.join(f'{n} {v / len(g):.2f}' for n, v in hot.most_common()))
        cover = [c for r in g for c in r['tank_hot_cover'].values()]
        if any(cover):
            lines.append(f'Each tank under one of the healer\'s HoTs: {q(cover)}')
        aur = collections.Counter()
        for r in g:
            for n, v in r['auras'].items():
                aur[n] += v['up']
        lines.append('Auras on the healer (mean uptime): ' + ', '.join(f'{n} {v / len(g):.2f}' for n, v in aur.most_common(14)))
        disp = collections.Counter()
        for r in g:
            disp.update(r['dispels'])
        if disp:
            lines.append('Dispels a fight: ' + ', '.join(f'{n} {v / len(g):.1f}' for n, v in disp.most_common()))
        lines.append('')
    text = '\n'.join(lines)
    if a.o:
        open(a.o, 'w').write(text)
    else:
        print(text)


ITEMS = {13444: 'Major Mana Potion', 12662: 'Demonic Rune', 20520: 'Dark Rune', 13443: 'Superior Mana Potion'}


def spell_names():
    """Spell names from the client tables tools/sources/wago.py caches (the newest build there)."""
    root = os.path.expanduser('~/.cache/wow-data/wago')
    names = {}
    try:
        build = sorted(os.listdir(root))[-1]
        import csv
        with open(os.path.join(root, build, 'SpellName.csv'), newline='') as f:
            for r in csv.DictReader(f):
                names[int(r['ID'])] = r['Name_lang']
    except (OSError, IndexError):
        pass
    return names


def sim_name(a, names):
    if a.get('spell_id'):
        return names.get(a['spell_id'], str(a['spell_id']))
    if a.get('item_id'):
        return ITEMS.get(a['item_id'], f'item {a["item_id"]}')
    return a.get('other_id', '?')


def sim_numbers(s, names):
    """A wclsim heal sim's numbers in the log's terms."""
    d = s['duration'] or 1
    spells = collections.defaultdict(collections.Counter)
    for a in s['actions']:
        n = sim_name(a, names)
        sp = spells[n]
        # A spell whose cast and heal are two actions (Holy Shock) counts its casts once: the actions
        # with cast time (the GCD counts) when it has any.
        sp['casts_timed' if a['cast_secs'] > 0 else 'casts_untimed'] += a['casts']
        sp['raw'] += a['raw']
        sp['over'] += a['over']
        sp['eff'] += a['raw'] - a['over']
        sp['eff_tank'] += a['eff_tank']
        sp['ticks'] += a['ticks']
        # The sim's hits leave its crits out; the log's direct heals count both. A cast that heals
        # through another action (Prayer of Mending's cast books a hit) counts none.
        if a['raw'] > 0:
            sp['hits'] += a['hits'] + a['crits']
            sp['crits'] += a['crits']
        sp['cast_secs'] += a['cast_secs']
    for sp in spells.values():
        sp['casts'] = sp.pop('casts_timed', 0) or sp.pop('casts_untimed', 0)
        sp.pop('casts_untimed', None)
    raw = sum(x['raw'] for x in spells.values())
    eff = sum(x['eff'] for x in spells.values())
    gains = collections.Counter()
    for g in s['mana_gains']:
        if g['actual'] > 0:
            gains[sim_name(g, names)] += g['actual']
    st = s.get('stats') or {}
    mana_max = st.get('final_mana') or 0
    return {'hps_eff': eff / d, 'hps_raw': raw / d, 'overheal': (raw - eff) / raw if raw else 0,
            'tank_share': sum(x['eff_tank'] for x in spells.values()) / eff if eff else 0,
            'casts_per_min': sum(x['casts'] for x in spells.values() if x['raw'] or x['cast_secs']) * 60 / d,
            'busy': sum(x['cast_secs'] for x in spells.values()) / d,
            'mana_spent': s['mana_spent'] / d, 'mana_end': s['mana_end'], 'mana_end_pct': s['mana_end'] / mana_max if mana_max else None,
            'secs_oom': s['seconds_oom'], 'healers': s['healers'], 'gains': gains, 'gain_total': sum(gains.values()) / d, 'spells': spells,
            'int': st.get('final_int'), 'spirit': st.get('final_spirit'), 'mp5': st.get('final_mp5'),
            'healing': st.get('final_healing'), 'spell_crit': st.get('final_spell_crit'), 'mana_max': mana_max,
            'team_share': eff / d / s['team']['ehps'] if s['team'].get('ehps') else None,
            'team_ehps': s['team'].get('ehps'), 'team_on_tanks': s['team'].get('ehps_on_tanks'),
            'deaths': s['team'].get('tank_deaths', 0) + s['team'].get('other_deaths', 0)}


def mix_table(groups, total_of):
    """Rows of the spells' share of effective healing (and casts a fight, overheal) per group."""
    tot = {k: sum(total_of(r) for r in g) or 1 for k, g in groups.items()}
    agg = {}
    for k, g in groups.items():
        m = collections.defaultdict(collections.Counter)
        for r in g:
            for n, sp in r['spells'].items():
                for kk, v in sp.items():
                    m[n][kk] += v
        agg[k] = m
    names = sorted({n for m in agg.values() for n in m}, key=lambda n: -max(agg[k][n]['eff'] / tot[k] for k in agg))
    rows = []
    for n in names:
        if max(agg[k][n]['eff'] / tot[k] for k in agg) < 0.01:
            continue
        cells = []
        for k, g in groups.items():
            sp = agg[k].get(n)
            if not sp or not (sp['eff'] or sp['casts']):
                cells.append('-')
                continue
            crit = f', crit {100 * sp["crits"] / sp["hits"]:.0f}%' if sp['hits'] else ''
            cells.append(f'{100 * sp["eff"] / tot[k]:.0f}% ({sp["casts"] / len(g):.1f} casts, OH {100 * sp["over"] / (sp["raw"] or 1):.0f}%{crit})')
        rows.append(f'| {n} | ' + ' | '.join(cells) + ' |')
    return rows


def cmd_compare(a):
    logs = {(r['report'], r['fight'], r['id']): r for r in json.load(open(a.logs))}
    sims = json.load(open(a.sims))
    presets = json.load(open(a.presets)) if a.presets else []
    names = spell_names()
    lines = ['# The logs\' healers against the sim', '',
             f'Log: {len(logs)} healer-kills. Sim: each on its own gear and talents in the bench (wclsim heal), the '
             'presets as they ship. Medians (quartiles) over healer-kills; the spell mix pools the healing.', '']
    # A healer's share of the kill's healers' effective healing, where every healer of the kill was read.
    fight_eff, fight_n = collections.Counter(), collections.Counter()
    for r in logs.values():
        fight_eff[(r['report'], r['fight'])] += r['hps_eff']
        fight_n[(r['report'], r['fight'])] += 1
    for r in logs.values():
        k = (r['report'], r['fight'])
        r['team_share'] = r['hps_eff'] / fight_eff[k] if fight_n[k] == r['healers'] and fight_eff[k] else None
    by_spec = collections.defaultdict(list)
    for s in sims:
        r = logs.get((s['report'], s['fight'], s['id']))
        if r:
            by_spec[(r['class'], r['spec'])].append((r, s))
    for (cls, spec), pairs in sorted(by_spec.items()):
        for role in a.role:
            logr = [r for r, _ in pairs]
            simr = [sim_numbers(x, names) for _, s in pairs for x in s['sims'] if x['role'] == role and not x.get('error')]
            pre = [sim_numbers(x, names) for p in presets if p['class'] == cls and p['spec'] == spec
                   for x in p['sims'] if x['role'] == role and not x.get('error')]
            if not simr:
                continue
            lines += [f'## {cls} {spec}, sim role {role} (log n={len(logr)}, sim n={len(simr)}, presets n={len(pre)})', '',
                      '| | Log | Sim (own gear) | Presets |', '|---|---|---|---|']
            rows = [('share of the healers\' EHPS', lambda r: r['team_share'], 'team_share'),
                    ('healers in the kill', lambda r: r['healers'], 'healers'),
                    ('EHPS', lambda r: r['hps_eff'], 'hps_eff'), ('HPS raw', lambda r: r['hps_raw'], 'hps_raw'),
                    ('overheal', lambda r: r['overheal'], 'overheal'), ('share on tanks', lambda r: r['tank_share'], 'tank_share'),
                    ('casts a minute', lambda r: r['casts_per_min'], 'casts_per_min'),
                    ('active / busy', lambda r: r['active'], 'busy'),
                    ('mana spent /s', lambda r: r['mana'].get('spent', 0) / r['secs'], 'mana_spent'),
                    ('mana gained /s (log: logged + unlogged)', lambda r: (r['mana'].get('logged_gain', 0) + (r['mana'].get('unlogged_gain') or 0)) / r['secs'], 'gain_total'),
                    ('mana at end, share', lambda r: r['mana'].get('last_pct'), 'mana_end_pct'),
                    ('secs under 10% (log) / OOM (sim)', lambda r: r['mana'].get('secs_under_10'), 'secs_oom'),
                    ('max mana', lambda r: r['mana'].get('max'), 'mana_max'),
                    ('intellect', lambda r: (r.get('stats') or {}).get('intellect'), 'int'),
                    ('spirit', lambda r: (r.get('stats') or {}).get('spirit'), 'spirit')]
            for label, lf, sk in rows:
                lines.append(f'| {label} | {q([lf(r) for r in logr])} | {q([x[sk] for x in simr])} | {q([x[sk] for x in pre])} |')
            lines.append(f'| spell crit (sim sheet) | - | {q([x["spell_crit"] for x in simr])} | {q([x["spell_crit"] for x in pre])} |')
            lines.append(f'| healing power (sim sheet) | - | {q([x["healing"] for x in simr])} | {q([x["healing"] for x in pre])} |')
            lines.append(f'| mp5 (sim sheet) | - | {q([x["mp5"] for x in simr])} | {q([x["mp5"] for x in pre])} |')
            ratio = [r['hps_eff'] / x['hps_eff'] for r, s in pairs for x0 in s['sims'] if x0['role'] == role and not x0.get('error')
                     for x in [sim_numbers(x0, names)] if x['hps_eff']]
            lines += ['', f'Log EHPS over its own sim: {q(ratio)}', '']
            groups = {'log': [{'spells': {n: collections.Counter(sp) for n, sp in r['spells'].items()}} for r in logr],
                      'sim': [{'spells': x['spells']} for x in simr]}
            if pre:
                groups['presets'] = [{'spells': x['spells']} for x in pre]
            lines += ['| Spell | ' + ' | '.join(groups) + ' |', '|---' * (len(groups) + 1) + '|']
            lines += mix_table(groups, lambda r: sum(sp['eff'] for sp in r['spells'].values()))
            sg = collections.Counter()
            for x in simr:
                for n, v in x['gains'].items():
                    sg[n] += v / len(simr)
            lines += ['', 'Sim mana gains a fight: ' + ', '.join(f'{n} {v:.0f}' for n, v in sg.most_common(8)), '']
    text = '\n'.join(lines)
    if a.o:
        open(a.o, 'w').write(text)
    else:
        print(text)


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument('--site', default='forever')
    ap.add_argument('--budget', type=float, default=50)
    sub = ap.add_subparsers(dest='cmd', required=True)
    s = sub.add_parser('fetch')
    s.add_argument('--raid', default=RAID, help='a raid pull file whose encounters list their reports')
    s.add_argument('--encounter', type=int, action='append', default=[])
    s.add_argument('--fight', action='append', default=[], help='CODE:FIGHT by hand')
    s.add_argument('--append', action='store_true', help='keep the healers already in -o')
    s.add_argument('--light', action='store_true', help="skip the kill's damage taken: tanks by Warcraft Logs' role")
    s.add_argument('--no-buffs', action='store_true', help='skip the auras on the healer (a query less a healer)')
    s.add_argument('-o', required=True)
    s = sub.add_parser('compare')
    s.add_argument('logs')
    s.add_argument('sims', help="wclsim heal's results for the logs' healers")
    s.add_argument('--presets', help="wclsim heal -presets' results")
    s.add_argument('--role', action='append', default=None, help='sim roles to show (default both and raid)')
    s.add_argument('-o')
    s = sub.add_parser('summary')
    s.add_argument('file')
    s.add_argument('--cut', type=float, default=0.6)
    s.add_argument('-o')
    a = ap.parse_args()
    wcl.SITE, wcl.BUDGET = a.site, a.budget
    if a.cmd == 'compare' and not a.role:
        a.role = ['both', 'raid']
    {'fetch': cmd_fetch, 'summary': cmd_summary, 'compare': cmd_compare}[a.cmd](a)


if __name__ == '__main__':
    main()
