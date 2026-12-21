"""Every tank of a boss kill, measured the same way from Warcraft Logs and from the tank bench's sim
results, to compare the sim's tanks with real ones (docs/tank_sim.md).

    W=tools/warcraftlogs/wcltanks.py
    python3 $W --site forever --budget 100 measure tools/encounters/logs/forever_hyjal_sample*.json \\
        --encounter 3345 --per-encounter 8 -o log_tanks.json
    tankbench -iters 1000 -labeled -dump DUMP -encounter tools/encounters/gharalis.json REQ...
    python3 $W sim DUMP -o sim_tanks.json
    python3 $W compare log_tanks.json sim_tanks.json -o compare.md

A tank is a player a boss swung at 10 times or more and for 5% or more of his swings (as wclcli's
swap_profile). Its tanking is the stretches of his swings on it (wclcli.tanking_windows). Per tank
and kill, `measure` reads (about 3 points a tank past the report's own, cached forever):

- the bosses' damage done (the query wclcli's tank_fight makes, so its cache serves both)
- every event on the tank (its damage taken, heals and absorbs on it, the auras on it)
- every event of the tank (its casts, its damage done, its debuffs on the boss, its combatantinfo)

and writes, over the tank's tanking: the boss's white swings by outcome, the landed hit before and after
armor and the blocked amounts, each boss ability's outcomes and size, damage taken a tanking second by
school and by kind (white, ability hit, tick), absorbs, healing taken, deaths; over the kill: its damage
done by ability, its casts a minute by ability, its white swings' outcomes on the boss, every aura's uptime
on it (over the kill and over its tanking), its debuffs on the boss, and its combatantinfo stats and gear.

`sim` reads tankbench -dump's results (an average fight's metrics) into the same shape. The sim's tanking
seconds are its boss swings on the tank times the encounter's swing time, so its per-second rates are a
tanking second's like the logs'. `compare` prints them by class and boss.
"""
import argparse, collections, glob, json, math, os, statistics, sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import wcl
import wclcli
from wclcli import WHITE, HIT_NAMES, LANDED, tanking_windows, median, pctl

ENCOUNTERS = {3345: 'gharalis', 3346: 'kathris', 3340: 'dusksong', 3341: 'anara'}
SCHOOLS = {1: 'physical', 2: 'holy', 4: 'fire', 8: 'nature', 16: 'frost', 32: 'shadow', 64: 'arcane'}
OUTCOMES = ('miss', 'dodge', 'parry', 'block', 'crit', 'crush', 'hit')
# hitType to the outcome on the boss's table (a crit block counts as a block, as the sim's tookShares).
OUTCOME_OF = {0: 'miss', 7: 'dodge', 8: 'parry', 4: 'block', 5: 'block', 2: 'crit', 15: 'crush', 1: 'hit',
              6: 'hit', 10: 'miss', 14: 'miss', 16: 'hit', 17: 'crit'}
MIN_UPTIME = 0.02


def school_name(mask):
    try:
        mask = int(mask)
    except (TypeError, ValueError):
        return 'unknown'
    names = [n for b, n in SCHOOLS.items() if mask & b]
    return '+'.join(names) if names else 'unknown'


def union(spans):
    out = []
    for s, t in sorted(spans):
        if out and s <= out[-1][1]:
            out[-1][1] = max(out[-1][1], t)
        else:
            out.append([s, t])
    return out


def aura_uptimes(evs, holder, start, end, windows=None, at_pull=()):
    """{aura id: (seconds up over [start, end), seconds up inside windows)} from the aura events on holder.

    Each source's copy is tracked on its own and the copies are merged (two druids' Leader of the Pack). An aura
    removed with no apply before it was up from the pull, as is one in at_pull (combatantinfo's auras) until its
    first event; one never removed is up to the end."""
    up = {}
    spans = collections.defaultdict(list)
    first = {}
    for e in sorted(evs, key=lambda e: e['timestamp']):
        if e.get('targetID') != holder or e['type'] not in wclcli.BUFF_TYPES:
            continue
        a = e.get('abilityGameID')
        key = (a, e.get('sourceID'))
        first.setdefault(a, e['type'])
        if e['type'] in ('applybuff', 'applydebuff'):
            up.setdefault(key, e['timestamp'])
        elif e['type'] in ('removebuff', 'removedebuff'):
            s = up.pop(key, start)
            spans[a].append((s, e['timestamp']))
        elif key not in up and e['type'] in ('refreshbuff', 'refreshdebuff', 'applybuffstack', 'applydebuffstack',
                                             'removebuffstack', 'removedebuffstack'):
            # A stack or refresh of an aura we never saw applied: up from the pull.
            if not any(s <= e['timestamp'] <= t for s, t in spans[a]):
                up[key] = start
    for (a, _), s in up.items():
        spans[a].append((s, end))
    for a in at_pull:
        # Up at the pull with no event at all: up the whole kill. With events, the first one says (a remove is
        # already counted from the pull above).
        if a not in first:
            spans[a].append((start, end))
    out = {}
    for a, ss in spans.items():
        ss = union(ss)
        total = sum(max(0, min(t, end) - max(s, start)) for s, t in ss)
        inw = 0
        for ws, we in windows or []:
            inw += sum(max(0, min(t, we) - max(s, ws)) for s, t in ss)
        out[a] = (total / 1000, inw / 1000)
    return out


def stack_average(evs, holder, aura, start, end):
    """The time-weighted mean stack count of a debuff (Sunder Armor) on holder."""
    stacks, last, area = 0, start, 0.0
    for e in sorted(evs, key=lambda e: e['timestamp']):
        if e.get('targetID') != holder or e.get('abilityGameID') != aura:
            continue
        t = min(max(e['timestamp'], start), end)
        area += stacks * (t - last)
        last = t
        if e['type'] in ('applydebuff', 'applybuff'):
            stacks = 1
        elif e['type'] in ('applydebuffstack', 'applybuffstack', 'removedebuffstack', 'removebuffstack'):
            stacks = e.get('stack', stacks)
        elif e['type'] in ('removedebuff', 'removebuff'):
            stacks = 0
    area += stacks * (end - last)
    return area / max(1, end - start)


def measure_kill(code, fid, min_swings=10):
    """[tank record] for one boss kill."""
    f = wclcli.tank_fight(code, fid)
    if f is None:
        return []
    meta = wcl.report_meta(code)
    names, schools, actors = f['names'], f['schools'], f['actors']
    start, end = f['start'], f['start'] + int(1000 * f['seconds'])
    bosses = {e['sourceID'] for e in f['boss']}
    swings = collections.Counter(e['targetID'] for e in f['boss'] if e.get('abilityGameID') == WHITE)
    total = sum(swings.values())
    tanks = [t for t, n in swings.most_common() if n >= max(min_swings, 0.05 * total)]
    out = []
    for rank, tid in enumerate(tanks):
        actor = actors.get(tid, {})
        times = [e['timestamp'] for e in f['boss'] if e['targetID'] == tid and e.get('abilityGameID') == WHITE]
        windows = tanking_windows(times)
        tanking = sum(e - s for s, e in windows) / 1000
        edge = [(s - wclcli.EDGE_MS, e + wclcli.EDGE_MS) for s, e in windows]
        on = [e for e in wcl.events(code, fid, data_type='All', target_id=tid) if e.get('targetID') == tid]
        own = [e for e in wcl.events(code, fid, data_type='All', source_id=tid) if e.get('sourceID') == tid]
        rec = {'report': code, 'fight': fid, 'boss': ENCOUNTERS.get(f['encounter'], f['name']), 'encounter': f['encounter'],
               'date': f['date'], 'kill_secs': f['seconds'], 'name': actor.get('name'), 'class': actor.get('subType'),
               'actor_id': tid, 'rank': rank, 'tanks': len(tanks), 'tanking_secs': tanking,
               'stretches': len(windows), 'boss_swing_share': swings[tid] / total}
        # The boss's white swings on it, inside its stretches.
        white = [e for e in f['boss'] if e['targetID'] == tid and e.get('abilityGameID') == WHITE
                 and wclcli.inside(e['timestamp'], windows)]
        oc = collections.Counter(OUTCOME_OF.get(e.get('hitType'), 'other') for e in white)
        gaps = [b - a for a, b in zip(sorted(times), sorted(times)[1:]) if b - a <= wclcli.TANKING_GAP_MS]
        normal = [e for e in white if e.get('hitType') == 1 and e.get('unmitigatedAmount')]
        blocks = [e for e in white if e.get('hitType') in (4, 5)]
        landed = [e for e in white if e.get('hitType') in LANDED]
        rec['white'] = {
            'swings': len(white), 'outcomes': dict(oc), 'swing_gap_ms': median(gaps),
            'landed_mean': sum(e.get('amount', 0) + e.get('absorbed', 0) for e in landed) / max(1, len(landed)),
            'per_swing': sum(e.get('amount', 0) + e.get('absorbed', 0) for e in white) / max(1, len(white)),
            'hit_raw_median': median([e['unmitigatedAmount'] for e in normal]),
            'hit_kept_median': median([(e.get('amount', 0) + e.get('absorbed', 0)) / e['unmitigatedAmount'] for e in normal]),
            'blocked_median': median([e.get('blocked', 0) for e in blocks]),
            'block_kept_median': median([(e.get('amount', 0) + e.get('absorbed', 0)) / e['unmitigatedAmount']
                                         for e in blocks if e.get('unmitigatedAmount')]),
        }
        # The boss's abilities on it (hits near its stretches, ticks inside them).
        abil = collections.defaultdict(lambda: {'hits': 0, 'ticks': 0, 'outcomes': collections.Counter(),
                                                 'damage': 0.0, 'raw': 0.0, 'school': None})
        taken = collections.Counter()
        for e in on:
            if e['type'] != 'damage' or e.get('sourceID') == tid:
                continue
            src = actors.get(e.get('sourceID'), {})
            from_boss = e.get('sourceID') in bosses or src.get('type') == 'NPC'
            if not from_boss:
                continue
            tick = bool(e.get('tick'))
            ws = windows if tick or e.get('abilityGameID') == WHITE else edge
            if not wclcli.inside(e['timestamp'], ws):
                continue
            dmg = e.get('amount', 0) + e.get('absorbed', 0)
            ab = e.get('abilityGameID')
            kind = 'white' if ab == WHITE else ('tick' if tick else 'ability')
            sch = school_name(schools.get(ab))
            taken[f'kind:{kind}'] += dmg
            taken[f'school:{sch}'] += dmg
            taken['all'] += dmg
            taken['absorbed'] += e.get('absorbed', 0)
            if ab == WHITE:
                continue
            a = abil[names.get(ab, str(ab))]
            a['school'] = sch
            a['ticks' if tick else 'hits'] += 1
            if not tick:
                a['outcomes'][OUTCOME_OF.get(e.get('hitType'), 'other')] += 1
            a['damage'] += dmg
            a['raw'] += e.get('unmitigatedAmount', 0) or 0
        rec['taken_per_tanking_sec'] = {k: v / max(1, tanking) for k, v in taken.items()}
        rec['abilities_taken'] = {k: {**v, 'outcomes': dict(v['outcomes'])} for k, v in abil.items()}
        # Healing on it: inside its stretches and over the kill, others' and its own.
        heal = collections.Counter()
        for e in on:
            if e['type'] not in ('heal', 'absorbed'):
                continue
            who = 'self' if e.get('sourceID') == tid else 'others'
            amt = e.get('amount', 0)
            heal[f'{who}_effective'] += amt
            heal[f'{who}_overheal'] += e.get('overheal', 0)
            if wclcli.inside(e['timestamp'], windows):
                heal[f'{who}_effective_tanking'] += amt
        rec['healing'] = {k: v / (max(1, tanking) if k.endswith('_tanking') else f['seconds']) for k, v in heal.items()}
        rec['deaths'] = sum(1 for e in on if e['type'] == 'death')
        rec['death_times'] = [(e['timestamp'] - start) / 1000 for e in on if e['type'] == 'death']
        # What it did: damage done to the bosses by ability, casts by ability, white swing outcomes on the boss.
        done, done_t = collections.Counter(), collections.Counter()
        casts, casts_t = collections.Counter(), collections.Counter()
        mine = collections.Counter()
        swings_t = 0
        for e in own:
            ab = names.get(e.get('abilityGameID'), str(e.get('abilityGameID')))
            tanking_now = wclcli.inside(e['timestamp'], windows)
            if e['type'] == 'damage' and e.get('targetID') in bosses:
                done[ab] += e.get('amount', 0) + e.get('absorbed', 0)
                if tanking_now:
                    done_t[ab] += e.get('amount', 0) + e.get('absorbed', 0)
                if e.get('abilityGameID') == WHITE:
                    mine[OUTCOME_OF.get(e.get('hitType'), 'other')] += 1
                    swings_t += tanking_now
            elif e['type'] == 'cast':
                casts[ab] += 1
                casts_t[ab] += tanking_now
        rec['damage_done_per_sec'] = {k: v / f['seconds'] for k, v in done.items()}
        rec['dps_boss'] = sum(done.values()) / f['seconds']
        rec['casts_per_min'] = {k: 60 * v / f['seconds'] for k, v in casts.items()}
        # The same while it holds the boss: its own stretches, where a tank's rotation is its tanking one.
        rec['dps_boss_tanking'] = sum(done_t.values()) / max(1, tanking)
        rec['casts_per_min_tanking'] = {k: 60 * v / max(1, tanking) for k, v in casts_t.items()}
        rec['own_white'] = dict(mine)
        rec['own_white_per_min'] = 60 * sum(mine.values()) / f['seconds']
        rec['own_white_per_min_tanking'] = 60 * swings_t / max(1, tanking)
        # Auras on it, and its own debuffs on the bosses.
        ci = next((e for e in own if e['type'] == 'combatantinfo'), None)
        pull = [x.get('ability') for x in (ci or {}).get('auras') or []]
        up = aura_uptimes(on, tid, start, end, windows, pull)
        rec['auras'] = {names.get(a, str(a)): [round(t / f['seconds'], 3), round(w / max(1, tanking), 3)]
                        for a, (t, w) in up.items() if t / f['seconds'] >= MIN_UPTIME}
        deb = {}
        for b in bosses:
            bev = [e for e in own if e.get('targetID') == b]
            for a, (t, _) in aura_uptimes(bev, b, start, end).items():
                n = names.get(a, str(a))
                deb[n] = max(deb.get(n, 0), round(t / f['seconds'], 3))
            sunder = [a for a, n in names.items() if n == 'Sunder Armor']
            for a in sunder:
                s = stack_average(bev, b, a, start, end)
                if s:
                    deb['Sunder Armor stacks'] = max(deb.get('Sunder Armor stacks', 0), round(s, 2))
        rec['debuffs_on_boss'] = {k: v for k, v in deb.items() if v >= MIN_UPTIME}
        if ci:
            rec['stats'] = {k: ci.get(k) for k in ('strength', 'agility', 'stamina', 'intellect', 'spirit', 'armor',
                                                    'dodge', 'parry', 'block', 'critMelee', 'specID')}
            rec['gear'] = [{'slot': i, 'id': g['id'], 'ilvl': g.get('itemLevel'), 'enchant': g.get('permanentEnchant'),
                            'temp_enchant': g.get('temporaryEnchant'), 'gems': g.get('gems', []),
                            'bonusIDs': g.get('bonusIDs', [])} for i, g in enumerate(ci.get('gear') or [])]
            rec['talents_raw'] = {'talentTree': ci.get('talentTree'), 'talents': ci.get('talents'),
                                  'specID': ci.get('specID')}
            rec['auras_at_pull'] = [{'id': a.get('ability'), 'name': names.get(a.get('ability'))}
                                    for a in ci.get('auras') or []]
        # Health: the hit points the log gives with the bosses' hits on it are a later query (includeResources);
        # the largest damage taken in 6 s is a burst proxy we can read here.
        hits = sorted((e['timestamp'], e.get('amount', 0) + e.get('absorbed', 0)) for e in on
                      if e['type'] == 'damage' and e.get('sourceID') != tid)
        burst, j, run = 0, 0, 0
        for i, (t, a) in enumerate(hits):
            run += a
            while hits[j][0] < t - 6000:
                run -= hits[j][1]
                j += 1
            burst = max(burst, run)
        rec['max_6s_taken'] = burst
        out.append(rec)
    return out


class _NotCached(Exception):
    pass


def cached_meta(code):
    """A report's fights and actors from the cache only, or None: listing a sample's kills spends nothing."""
    post = wcl._post

    def refuse(*args, **kw):
        raise _NotCached()
    wcl._post = refuse
    try:
        return wcl.report_meta(code)
    except _NotCached:
        return None
    finally:
        wcl._post = post


def boss_cached(code, fid):
    """Whether a kill's boss damage is in the cache (wclcli's tank profiles read many), so it costs less."""
    post = wcl._post

    def refuse(*args, **kw):
        raise _NotCached()
    wcl._post = refuse
    try:
        return wclcli.tank_fight(code, fid) is not None
    except _NotCached:
        return False
    finally:
        wcl._post = post


def cmd_measure(a):
    kills = []
    seen = set()
    uncached = set()
    for path in a.samples:
        for entry in wclcli.load_sample(path):
            meta = cached_meta(entry['code'])
            if meta is None and a.fetch_meta:
                try:
                    meta = wcl.report_meta(entry['code'])
                except wcl.BudgetError as err:
                    print(f'skipping {entry["code"]}: {err}', file=sys.stderr)
            if meta is None:
                uncached.add(entry['code'])
                continue
            for fg in meta['fights']:
                if entry['fight'] not in (None, fg['id']) or not fg.get('kill'):
                    continue
                if fg.get('encounterID') not in (a.encounter or ENCOUNTERS):
                    continue
                key = (entry['code'], fg['id'])
                if key in seen:
                    continue
                seen.add(key)
                date = (meta['startTime'] + fg['startTime']) / 1000
                if a.since and date < a.since_ts.get(fg['encounterID'], 0):
                    continue
                kills.append((fg['encounterID'], not boss_cached(entry['code'], fg['id']), -date, entry['code'], fg['id']))
    if uncached:
        print(f'{len(uncached)} reports left out: their fights are not cached (--fetch-meta reads them)', file=sys.stderr)
    if a.kills_from:
        keep = {(r['report'], r['fight']) for r in json.load(open(a.kills_from))}
        kills = [k for k in kills if (k[3], k[4]) in keep]
    kills.sort()
    done = collections.Counter()
    out = json.load(open(a.out)) if a.append and os.path.exists(a.out) else []
    have = {(r['report'], r['fight']) for r in out}
    for enc, _, _, code, fid in kills:
        if done[enc] >= a.per_encounter:
            continue
        if (code, fid) in have:
            done[enc] += 1
            continue
        try:
            recs = measure_kill(code, fid)
        except wcl.BudgetError as err:
            print(f'stopped: {err}', file=sys.stderr)
            break
        if recs:
            done[enc] += 1
            out += recs
            print(f'{ENCOUNTERS[enc]} {code}:{fid}: {len(recs)} tanks ({", ".join(r["class"] or "?" for r in recs)})',
                  file=sys.stderr)
    json.dump(out, open(a.out, 'w'), indent=1)
    print(f'{len(out)} tank records, kills {dict(done)}', file=sys.stderr)
    print(wcl.summary(), file=sys.stderr)


def boss_swings(code, fid):
    """(fight, the bosses' white swings, combatantinfo by player) of a boss kill, or None: the bosses' damage done
    (the query wclcli's tank_fight makes, so its cache serves both) and one CombatantInfo query for the raid."""
    meta = wcl.report_meta(code)
    fight = next(f for f in meta['fights'] if f['id'] == fid)
    actors = {x['id']: x for x in meta['masterData']['actors']}
    bosses = [n['id'] for n in fight.get('enemyNPCs') or [] if actors.get(n['id'], {}).get('subType') == 'Boss']
    if not bosses:
        return None
    swings = []
    for b in bosses:
        swings += [e for e in wcl.events(code, fid, data_type='DamageDone', source_id=b, hostility='Enemies')
                   if e.get('sourceID') == b and e['type'] == 'damage' and e.get('abilityGameID') == WHITE]
    if not swings:
        return None
    ci = {e['sourceID']: e for e in wcl.events(code, fid, data_type='CombatantInfo') if e['type'] == 'combatantinfo'}
    return fight, actors, swings, ci


def cmd_avoid(a):
    """Every tank's white swings taken on every boss kill of the samples (any Hyjal boss: each is level 63), with
    its gear and talents, for the sheet's chances against the logs' (wclsim -tank-requests, tankbench -dump)."""
    kills = []
    seen = set()
    for path in a.samples:
        for entry in wclcli.load_sample(path):
            meta = cached_meta(entry['code'])
            if meta is None:
                continue
            for fg in meta['fights']:
                if entry['fight'] not in (None, fg['id']) or not fg.get('kill'):
                    continue
                if not a.min_encounter <= (fg.get('encounterID') or 0) <= a.max_encounter:
                    continue
                if (entry['code'], fg['id']) in seen:
                    continue
                seen.add((entry['code'], fg['id']))
                kills.append((not boss_cached(entry['code'], fg['id']), entry['code'], fg['id'], fg['encounterID']))
    kills.sort()
    out = json.load(open(a.out)) if a.append and os.path.exists(a.out) else []
    have = {(r['report'], r['fight']) for r in out}
    n = 0
    for _, code, fid, enc in kills:
        if (code, fid) in have:
            continue
        if a.limit and n >= a.limit:
            break
        try:
            got = boss_swings(code, fid)
        except wcl.BudgetError as err:
            print(f'stopped: {err}', file=sys.stderr)
            break
        except RuntimeError as err:
            # An archived or private report keeps its fights but refuses its events.
            if 'archived' in str(err) or 'permission' in str(err):
                continue
            raise
        n += 1
        if not got:
            continue
        fight, actors, swings, ci = got
        count = collections.Counter(e['targetID'] for e in swings)
        total = sum(count.values())
        for tid, k in count.most_common():
            if k < max(10, 0.05 * total) or actors.get(tid, {}).get('type') != 'Player':
                continue
            c = ci.get(tid)
            rec = {'report': code, 'fight': fid, 'encounter': enc, 'boss': ENCOUNTERS.get(enc, fight['name']),
                   'name': actors[tid].get('name'), 'class': actors[tid].get('subType'), 'actor_id': tid,
                   'kill_secs': (fight['endTime'] - fight['startTime']) / 1000,
                   'white': {'swings': k, 'outcomes': dict(collections.Counter(
                       OUTCOME_OF.get(e.get('hitType'), 'other') for e in swings if e['targetID'] == tid))}}
            if c:
                rec['gear'] = [{'slot': i, 'id': g['id'], 'ilvl': g.get('itemLevel'), 'enchant': g.get('permanentEnchant'),
                                'temp_enchant': g.get('temporaryEnchant'), 'gems': g.get('gems', []),
                                'bonusIDs': g.get('bonusIDs', [])} for i, g in enumerate(c.get('gear') or [])]
                rec['talents_raw'] = {'talentTree': c.get('talentTree'), 'talents': c.get('talents'), 'specID': c.get('specID')}
                rec['stats'] = {x: c.get(x) for x in ('strength', 'agility', 'stamina', 'armor', 'specID')}
            out.append(rec)
    json.dump(out, open(a.out, 'w'), indent=1)
    print(f'{len(out)} tank records from {len({(r["report"], r["fight"]) for r in out})} kills', file=sys.stderr)
    print(wcl.summary(), file=sys.stderr)


def cmd_debuffs(a):
    """Every debuff's uptime on the bosses over each kill of a measure file, from all sources (one Debuffs table
    a kill, enemies: what the raid kept on him, as the sim's raid debuffs are)."""
    recs = json.load(open(a.log))
    out = json.load(open(a.out)) if os.path.exists(a.out) else {}
    for code, fid in sorted({(r['report'], r['fight']) for r in recs}):
        key = f'{code}:{fid}'
        if key in out:
            continue
        meta = wcl.report_meta(code)
        f = next(x for x in meta['fights'] if x['id'] == fid)
        try:
            d = wcl.query('''query($code: String!, $fights: [Int], $start: Float, $end: Float) {
                reportData { report(code: $code) {
                    table(fightIDs: $fights, dataType: Debuffs, hostilityType: Enemies, startTime: $start, endTime: $end)
                } } }''', {'code': code, 'fights': [fid], 'start': f['startTime'], 'end': f['endTime']})
        except wcl.BudgetError as err:
            print(f'stopped: {err}', file=sys.stderr)
            break
        t = d['reportData']['report']['table']
        t = t.get('data', t)
        secs = (f['endTime'] - f['startTime'])
        out[key] = {x['name']: round(x.get('totalUptime', 0) / secs, 3) for x in t.get('auras', [])}
    json.dump(out, open(a.out, 'w'), indent=1)
    print(f'{len(out)} kills', file=sys.stderr)
    print(wcl.summary(), file=sys.stderr)


# The sim side.

CLASS_OF = {'warrior': 'Warrior', 'paladin': 'Paladin', 'druid': 'Druid', 'shaman': 'Shaman'}


def action_name(aid, names):
    if 'spellId' in aid:
        return names.get(aid['spellId'], str(aid['spellId'])) + (f' ({aid["tag"]})' if aid.get('tag') else '')
    if 'otherId' in aid:
        return {'OtherActionAttack': 'Melee'}.get(aid['otherId'], aid['otherId'])
    if 'itemId' in aid:
        return f'item {aid["itemId"]}'
    return str(aid)


def spell_names():
    """Spell names by ID from every cached Forever report's abilities, for the sim's action IDs."""
    out = {}
    for path in glob.glob(os.path.join(wcl.CACHE_DIR, '*', '*.json')):
        try:
            d = json.load(open(path))
            abil = d['reportData']['report']['masterData']['abilities']
        except (KeyError, TypeError, ValueError, OSError):
            continue
        for x in abil:
            out.setdefault(x['gameID'], x['name'])
    return out


def sim_record(path, names, encounters, manifest):
    d = json.load(open(path))
    base = os.path.basename(path)[:-5]
    build, boss = base.rsplit('_', 1)
    enc = encounters[boss]
    log = manifest.get(build + '.json')
    swing = enc['encounter']['targets'][0].get('swingSpeed', 2.0)
    m = d['raidMetrics']['parties'][0]['players'][0]
    dur = d.get('avgIterationDuration') or enc['encounter'].get('duration', 180)
    target = d['encounterMetrics']['targets'][0]
    idx = m.get('unitIndex', 0)
    iters = d.get('iterationsDone') or 1
    rec = {'build': build, 'boss': boss, 'class': log['class'] if log else CLASS_OF[build.split('_')[0]],
           'kill_secs': dur, 'iterations': iters}
    if log:
        # A log tank on its own gear and talents (wclsim -tank-requests).
        rec.update({'log_tank': f'{log["report"]}:{log["fight"]}:{log["name"]}', 'base': log['base']})
    # The boss's actions on the tank: white swings by outcome, abilities by hit and tick.
    oc = collections.Counter()
    white_dmg = 0.0
    abil = {}
    taken = collections.Counter()
    for act in target.get('actions', []):
        aid = act['id']
        for t in act.get('targets', []):
            if t.get('unitIndex', 0) != idx:
                continue
            dmg = t.get('damage', 0)
            if aid.get('otherId') == 'OtherActionAttack':
                oc['miss'] += t.get('misses', 0)
                oc['dodge'] += t.get('dodges', 0)
                oc['parry'] += t.get('parries', 0)
                oc['block'] += t.get('blocks', 0) + t.get('blockedCrits', 0)
                oc['crit'] += t.get('crits', 0)
                oc['crush'] += t.get('crushes', 0)
                oc['hit'] += t.get('hits', 0) + t.get('glances', 0)
                white_dmg += dmg
                taken['kind:white'] += dmg
                taken['school:physical'] += dmg
            else:
                n = action_name(aid, names)
                sch = school_name(act.get('spellSchool', 0))
                ticks = t.get('ticks', 0)
                hits = t.get('hits', 0) + t.get('crits', 0) + t.get('blocks', 0) + t.get('crushes', 0)
                abil[n] = {'hits': hits, 'ticks': ticks, 'damage': dmg, 'school': sch,
                           'outcomes': {'miss': t.get('misses', 0), 'dodge': t.get('dodges', 0),
                                        'parry': t.get('parries', 0), 'block': t.get('blocks', 0),
                                        'crit': t.get('crits', 0), 'hit': t.get('hits', 0)}}
                taken['kind:tick' if ticks and not hits else 'kind:ability'] += dmg
                taken[f'school:{sch}'] += dmg
            taken['all'] += dmg
    swings = sum(oc.values())
    # His swing time is the file's under the debuffs the sim puts on him: Forever's Thunder Clap slows him 20%
    # (core.ThunderClapAura), the only attack speed debuff the bench's tanks bring.
    tc = max([x.get('uptimeSecondsAvg', 0) / dur for x in target.get('auras', [])
              if 'Thunder Clap' in action_name(x['id'], names)] or [0])
    tanking = swings * swing * (1 + 0.2 * min(1, tc))
    rec['tanking_secs'] = tanking / iters
    rec['white'] = {'swings': swings, 'outcomes': dict(oc), 'per_swing': white_dmg / max(1, swings),
                    'landed_mean': white_dmg / max(1, oc['block'] + oc['crit'] + oc['crush'] + oc['hit'])}
    rec['taken_per_tanking_sec'] = {k: v / max(1, tanking) for k, v in taken.items()}
    rec['abilities_taken'] = {k: {**v, 'hits': v['hits'] / iters, 'ticks': v['ticks'] / iters,
                                  'damage': v['damage'] / iters} for k, v in abil.items()}
    # Its own actions.
    done, casts, threat, mine = collections.Counter(), collections.Counter(), collections.Counter(), collections.Counter()
    for act in m.get('actions', []):
        n = action_name(act['id'], names)
        for t in act.get('targets', []):
            done[n] += t.get('damage', 0)
            casts[n] += t.get('casts', 0)
            threat[n] += t.get('threat', 0)
            if act['id'].get('otherId') == 'OtherActionAttack':
                for k, f in (('miss', 'misses'), ('dodge', 'dodges'), ('parry', 'parries'), ('crit', 'crits'),
                             ('hit', 'hits'), ('block', 'blocks')):
                    mine[k] += t.get(f, 0)
    per = dur * iters
    rec['damage_done_per_sec'] = {k: v / per for k, v in done.items() if v}
    rec['dps_boss'] = sum(done.values()) / per
    rec['tps'] = sum(threat.values()) / per
    rec['threat_per_sec'] = {k: v / per for k, v in threat.items() if v}
    rec['casts_per_min'] = {k: 60 * v / per for k, v in casts.items() if v}
    rec['own_white'] = dict(mine)
    rec['own_white_per_min'] = 60 * sum(mine.values()) / per
    rec['auras'] = {action_name(x['id'], names): [round(x.get('uptimeSecondsAvg', 0) / dur, 3), None]
                    for x in m.get('auras', []) if x.get('uptimeSecondsAvg', 0) / dur >= MIN_UPTIME}
    rec['debuffs_on_boss'] = {action_name(x['id'], names): round(x.get('uptimeSecondsAvg', 0) / dur, 3)
                              for x in target.get('auras', []) if x.get('uptimeSecondsAvg', 0) / dur >= MIN_UPTIME}
    rec['dtps'] = m.get('dtps', {}).get('avg')
    rec['deaths'] = m.get('chanceOfDeath')
    sheet = m.get('tankSheet', {})
    rec['stats'] = {'armor': sheet.get('armor'), 'health': sheet.get('health'), 'defense': sheet.get('defense'),
                    'block_value': sheet.get('blockValue')}
    rec['sheet'] = sheet
    return rec


def cmd_sim(a):
    names = spell_names()
    root = os.path.join(os.path.dirname(os.path.abspath(__file__)), '../encounters')
    encounters = {os.path.basename(p)[:-5]: json.load(open(p)) for p in glob.glob(os.path.join(root, '*.json'))}
    manifest = {}
    for m in a.manifest or []:
        manifest.update({x['file']: x for x in json.load(open(m))})
    out = [sim_record(p, names, encounters, manifest) for p in sorted(glob.glob(os.path.join(a.dump, '*.json')))]
    json.dump(out, open(a.out, 'w'), indent=1)
    print(f'{len(out)} sim records', file=sys.stderr)


# The comparison.

def share(oc, k):
    n = sum(oc.values())
    return oc.get(k, 0) / n if n else 0


def mean(xs):
    xs = [x for x in xs if x is not None]
    return sum(xs) / len(xs) if xs else None


def fmt(x, pct=False, d=0):
    if x is None:
        return '-'
    return f'{100 * x:.1f}%' if pct else f'{x:,.{d}f}'


def cmd_compare(a):
    logs = json.load(open(a.log))
    sims = json.load(open(a.sim)) if a.sim else []
    lines = []
    p = lines.append
    groups = collections.defaultdict(list)
    for r in logs:
        groups[(r['boss'], r['class'])].append(r)
    simg = collections.defaultdict(list)
    for r in sims:
        simg[(r['boss'], r['class'])].append(r)
    p('## White swings on the tank (pooled swings; sim: each preset)\n')
    p('| Boss | Class | Source | n | Swings | ' + ' | '.join(OUTCOMES) + ' | Avoid | Per swing | Landed |')
    p('|' + '---|' * (6 + len(OUTCOMES) + 3))
    for key in sorted(set(groups) | set(simg)):
        rs = groups.get(key, [])
        if rs:
            oc = collections.Counter()
            for r in rs:
                oc.update(r['white']['outcomes'])
            ps = sum(r['white']['per_swing'] * r['white']['swings'] for r in rs) / max(1, sum(r['white']['swings'] for r in rs))
            ld = mean([r['white']['landed_mean'] for r in rs])
            p(f'| {key[0]} | {key[1]} | logs | {len(rs)} | {sum(oc.values())} | ' +
              ' | '.join(fmt(share(oc, k), True) for k in OUTCOMES) +
              f' | {fmt(share(oc, "miss") + share(oc, "dodge") + share(oc, "parry"), True)} | {fmt(ps)} | {fmt(ld)} |')
        for r in simg.get(key, []):
            oc = r['white']['outcomes']
            p(f'| {key[0]} | {key[1]} | {r["build"]} | sim | {sum(oc.values())} | ' +
              ' | '.join(fmt(share(oc, k), True) for k in OUTCOMES) +
              f' | {fmt(share(oc, "miss") + share(oc, "dodge") + share(oc, "parry"), True)} | {fmt(r["white"]["per_swing"])} | {fmt(r["white"]["landed_mean"])} |')
    p('\n## Damage taken a tanking second (logs: median of tank-kills)\n')
    keys = ['all', 'kind:white', 'kind:ability', 'kind:tick', 'school:physical', 'school:shadow', 'school:nature',
            'school:arcane', 'school:fire', 'school:frost', 'absorbed']
    p('| Boss | Class | Source | n | ' + ' | '.join(keys) + ' |')
    p('|' + '---|' * (4 + len(keys)))
    for key in sorted(set(groups) | set(simg)):
        rs = groups.get(key, [])
        if rs:
            p(f'| {key[0]} | {key[1]} | logs | {len(rs)} | ' + ' | '.join(
                fmt(median([r['taken_per_tanking_sec'].get(k, 0) for r in rs])) for k in keys) + ' |')
        for r in simg.get(key, []):
            p(f'| {key[0]} | {key[1]} | {r["build"]} | sim | ' + ' | '.join(
                fmt(r['taken_per_tanking_sec'].get(k, 0)) for k in keys) + ' |')
    print('\n'.join(lines))
    if a.out:
        open(a.out, 'w').write('\n'.join(lines) + '\n')


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument('--site', default='forever')
    ap.add_argument('--budget', type=float, default=100)
    sub = ap.add_subparsers(dest='cmd', required=True)
    s = sub.add_parser('measure', help='every tank of the samples\' kills, from the logs')
    s.add_argument('samples', nargs='+')
    s.add_argument('-o', '--out', required=True)
    s.add_argument('--append', action='store_true', help='keep the records already in -o and skip their kills')
    s.add_argument('--encounter', type=int, action='append')
    s.add_argument('--per-encounter', type=int, default=8)
    s.add_argument('--kills-from', help="only the kills of this file's records (to measure them again from the cache)")
    s.add_argument('--fetch-meta', action='store_true', help="read the fights of the samples' reports not in the cache (about 3 points a report)")
    s.add_argument('--since', action='append', metavar='ENC:YYYY-MM-DD',
                   help='only kills of ENC from this date (UTC), e.g. 3345:2026-12-16 for after the Dec 15 hotfix')
    s = sub.add_parser('avoid', help="every tank's white swings taken on every boss kill, with its gear (cheap: no tank events)")
    s.add_argument('samples', nargs='+')
    s.add_argument('-o', '--out', required=True)
    s.add_argument('--append', action='store_true')
    s.add_argument('--limit', type=int, default=0, help='kills to read at most this run')
    s.add_argument('--min-encounter', type=int, default=3337)
    s.add_argument('--max-encounter', type=int, default=3349)
    s = sub.add_parser('debuffs', help="the raid's debuffs on the bosses over each kill of a measure file")
    s.add_argument('log')
    s.add_argument('-o', '--out', required=True)
    s = sub.add_parser('sim', help="tankbench -dump's results, measured like the logs")
    s.add_argument('dump')
    s.add_argument('--manifest', action='append', help="wclsim -tank-requests' manifest.json, for log tanks simmed on their gear")
    s.add_argument('-o', '--out', required=True)
    s = sub.add_parser('compare', help='the logs against the sim, by boss and class')
    s.add_argument('log')
    s.add_argument('sim', nargs='?')
    s.add_argument('-o', '--out')
    a = ap.parse_args()
    wcl.SITE = a.site
    wcl.BUDGET = a.budget
    if a.cmd == 'measure':
        import calendar, time
        a.since_ts = {}
        for x in a.since or []:
            enc, day = x.split(':')
            a.since_ts[int(enc)] = calendar.timegm(time.strptime(day, '%Y-%m-%d'))
        cmd_measure(a)
    elif a.cmd == 'debuffs':
        cmd_debuffs(a)
    elif a.cmd == 'avoid':
        cmd_avoid(a)
    elif a.cmd == 'sim':
        cmd_sim(a)
    else:
        cmd_compare(a)


if __name__ == '__main__':
    main()
