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

`sheet` sets avoid's swings beside each log tank's own-gear tank sheet, by boss and class, and swing by swing with
the tank's buffs at that swing (its Agility, so its dodge, and its block auras), README "Every tank, log against sim":

    python3 $W avoid tools/encounters/logs/forever_hyjal_sample*.json -o avoid.json
    python3 $W debuffs avoid.json -o debuffs.json
    wclsim -tank-requests ... ; tankbench -dump ADUMP ... ; dashstats on each request into stats.json
    python3 $W --budget 150 sheet avoid.json --dump ADUMP --manifest AREQ/manifest.json --stats stats.json \\
        --debuffs debuffs.json --fetch-auras -o sheet.md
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


def aura_spans(evs, holder, start, end, at_pull=()):
    """{aura id: [[from, to], ...]} (merged, in time order) from the aura events on holder.

    Each source's copy is tracked on its own and the copies are merged (two druids' Leader of the Pack). An aura
    removed with no apply before it was up from the pull, as is one in at_pull (combatantinfo's auras) until its
    first event; one never removed is up to the end."""
    up = {}
    spans = collections.defaultdict(list)
    first = {}
    removed = set()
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
            # A stack or refresh of an aura we never saw applied: up from the pull, or, after this copy's remove,
            # from now (a lost apply).
            if not any(s <= e['timestamp'] <= t for s, t in spans[a]):
                up[key] = e['timestamp'] if key in removed else start
        if e['type'] in ('removebuff', 'removedebuff'):
            removed.add(key)
    for (a, _), s in up.items():
        spans[a].append((s, end))
    for a in at_pull:
        # Up at the pull with no event at all: up the whole kill. With events, the first one says (a remove is
        # already counted from the pull above).
        if a not in first:
            spans[a].append((start, end))
    return {a: union(ss) for a, ss in spans.items()}


def aura_uptimes(evs, holder, start, end, windows=None, at_pull=()):
    """{aura id: (seconds up over [start, end), seconds up inside windows)} from the aura events on holder
    (aura_spans)."""
    out = {}
    for a, ss in aura_spans(evs, holder, start, end, at_pull).items():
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
        mine, mine_t = collections.Counter(), collections.Counter()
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
                    if tanking_now:
                        # In front of the boss, so he can parry (behind him he can't): what the sim's tank sees.
                        mine_t[OUTCOME_OF.get(e.get('hitType'), 'other')] += 1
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
        rec['own_white_tanking'] = dict(mine_t)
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


def from_cache(fn, *args, missing=None, **kw):
    """fn(*args, **kw) answered from the cache only, or missing when it would send a query."""
    post = wcl._post

    def refuse(*args, **kw):
        raise _NotCached()
    wcl._post = refuse
    try:
        return fn(*args, **kw)
    except _NotCached:
        return missing
    finally:
        wcl._post = post


def cached_meta(code):
    """A report's fights and actors from the cache only, or None: listing a sample's kills spends nothing."""
    return from_cache(wcl.report_meta, code)


def boss_cached(code, fid):
    """Whether a kill's boss damage is in the cache (wclcli's tank profiles read many), so it costs less."""
    return from_cache(lambda: wclcli.tank_fight(code, fid) is not None, missing=False)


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
                # A glance counts as a hit, as the logs' hitType 6 does (OUTCOME_OF), so both share a denominator.
                for k, f in (('miss', 'misses'), ('dodge', 'dodges'), ('parry', 'parries'), ('crit', 'crits'),
                             ('hit', 'hits'), ('hit', 'glances'), ('block', 'blocks')):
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
            sim_miss = mean([share(r['white']['outcomes'], 'miss') for r in simg.get(key, [])])
            odd = ' (miss over 2x the sim\'s)' if sim_miss and share(oc, 'miss') > ODD_MISS_RATIO * sim_miss else ''
            p(f'| {key[0]} | {key[1]} | logs{odd} | {len(rs)} | {sum(oc.values())} | ' +
              ' | '.join(fmt(share(oc, k), True) for k in OUTCOMES) +
              f' | {fmt(share(oc, "miss") + share(oc, "dodge") + share(oc, "parry"), True)} | {fmt(ps)} | {fmt(ld)} |')
        for r in simg.get(key, []):
            oc = r['white']['outcomes']
            p(f'| {key[0]} | {key[1]} | {r["build"]} | sim | {sum(oc.values())} | ' +
              ' | '.join(fmt(share(oc, k), True) for k in OUTCOMES) +
              f' | {fmt(share(oc, "miss") + share(oc, "dodge") + share(oc, "parry"), True)} | {fmt(r["white"]["per_swing"])} | {fmt(r["white"]["landed_mean"])} |')
    p("\n## The tank's own white swings on the boss (logs: over the kill and while tanking, where the boss can "
      "parry; a glance counts as a hit on both sides)\n")
    own = ('miss', 'dodge', 'parry', 'block', 'crit', 'hit')
    p('| Boss | Class | Source | n | Swings | ' + ' | '.join(own) + ' | sheet parry |')
    p('|' + '---|' * (6 + len(own)))
    for key in sorted(set(groups) | set(simg)):
        rs = groups.get(key, [])
        for field, label in (('own_white', 'logs, kill'), ('own_white_tanking', 'logs, tanking')):
            oc = collections.Counter()
            for r in rs:
                oc.update(r.get(field) or {})
            if oc:
                p(f'| {key[0]} | {key[1]} | {label} | {len(rs)} | {sum(oc.values())} | ' +
                  ' | '.join(fmt(share(oc, k), True) for k in own) + ' | - |')
        for r in simg.get(key, []):
            oc = r.get('own_white') or {}
            bp = (r.get('sheet') or {}).get('bossParry')
            p(f'| {key[0]} | {key[1]} | {r["build"]} | sim | {sum(oc.values())} | ' +
              ' | '.join(fmt(share(oc, k), True) for k in own) + f' | {fmt(bp, True)} |')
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


# The sheet against the logs, kill by kill and swing by swing (`sheet`).

# The boss's table in the order the sim rolls it (newWeaponAttackTable, tank_sheet.go).
TABLE = ('miss', 'dodge', 'parry', 'block', 'crit', 'crush')
# What each class's Agility gives in dodge, a point (sim/core/base_stats.go DodgePerAgiAtLevel at 60).
DODGE_PER_AGI = {'Warrior': 0.0005, 'Paladin': 0.000506, 'Druid': 0.0005, 'Shaman': 0.000508}
# Insect Swarm or Scorpid Sting: 2% off the boss's hit (debuffs.go), which the tank requests keep up all fight.
HIT_DEBUFF = 0.02
HIT_DEBUFF_NAMES = ('Insect Swarm', 'Scorpid Sting')
# The raid buffs and consumables that move Agility. Kings multiplies; the rest add before it. Grace of Air is
# Forever's launch rank 2 (77, buffs.go graceOfAirTotemAgility); its totem leaves no aura event on Forever.
KINGS = {20217, 25898}
WILD = {1126, 5232, 6756, 5234, 8907, 9884, 9885, 21849, 21850}
WILD_AGI = 16  # Gift of the Wild as the requests have it (12, Improved: x1.35)
GRACE_OF_AIR = 77
AGI_AURAS = {17538: 25, 11334: 25}  # Elixir of the Mongoose, Elixir of Greater Agility (consumes.go)
MONGOOSE = 17538
# The auras that add block chance (warrior/shield_block.go, paladin/holy_shield.go, paladin/talents.go Redoubt).
SHIELD_BLOCK = {2565}
HOLY_SHIELD = {20925, 20927, 20928, 1239570}
REDOUBT = {20128}
BLOCK_AURAS = {**{a: 0.75 for a in SHIELD_BLOCK}, **{a: 0.30 for a in HOLY_SHIELD}}
STATES = {'Mongoose': {MONGOOSE}, 'Shield Block': SHIELD_BLOCK, 'Holy Shield': HOLY_SHIELD, 'Redoubt': REDOUBT}
# Bosses that miss tanks this much more than the sheet are left out of the class totals (dual wield or a debuff
# the sim doesn't know): over 2x the expected miss, or an excess over 4 standard errors.
ODD_MISS_RATIO, ODD_MISS_Z = 2.0, 4.0


def boss_crit(defense, rule):
    """The boss's crit chance on a tank: Classic's 5% + 0.04% a point under 315 Defense, or Forever's 0.6% less
    0.04% a point past 300 (nothing from 315)."""
    if rule == 'forever':
        return max(0.0, 0.006 - 0.0004 * (defense - 300))
    return max(0.0, 0.05 + 0.0004 * (315 - defense))


def fill_table(chances):
    """{outcome: chance} of one roll: each outcome its chance in TABLE's order, cut where the table fills; the
    rest is a hit."""
    out, left = {}, 1.0
    for k in TABLE:
        p = max(0.0, min(chances.get(k, 0.0), left))
        out[k] = p
        left -= p
    out['hit'] = left
    return out


def swing_table(sheet, cls, agi_delta=0.0, block_add=0.0, hit_debuff=1.0, crit_rule='classic', defense_block=True):
    """The boss's table on a tank whose sheet is tankbench's tankSheet, with agi_delta Agility more than the
    request's, block_add more block chance (Shield Block, Holy Shield, Redoubt), the boss's hit debuff up
    hit_debuff of the time (the sheet has it at 1), and crit_rule's boss crit at the sheet's Defense. With
    defense_block False, Defense past 300 adds no block chance (the sheet's 0.04% a point taken off)."""
    block = sheet.get('block', 0.0)
    if block > 0:
        block += block_add - (0 if defense_block else 0.0004 * max(0, sheet['defense'] - 300))
    c = {'miss': sheet['miss'] - HIT_DEBUFF * (1 - hit_debuff),
         'dodge': sheet['dodge'] + agi_delta * DODGE_PER_AGI.get(cls, 0.0005),
         'parry': sheet.get('parry', 0.0),
         'block': block,
         'crit': boss_crit(sheet['defense'], crit_rule),
         'crush': sheet.get('crush', 0.0)}
    return fill_table(c)


def up_at(spans, t):
    return any(s <= t <= e for s, e in spans)


class TankState:
    """A log tank's buff state on one kill: its Agility and added block chance at any moment, from its aura
    spans and its combatantinfo at the pull. Grace of Air: 'pull' holds it as it was at the pull, 'with' has it
    up all kill and 'without' never."""

    def __init__(self, spans, start, ci_agility, talents_agility, cls, redoubt_rank=0):
        self.spans, self.start, self.cls = spans, start, cls
        self.redoubt = 0.06 * redoubt_rank
        self.ci_agility = ci_agility
        self.k0 = self._kings(start)
        # Agility before Kings with no Grace of Air, at the pull.
        base = ci_agility / self.k0 - self._adds(start)
        # Grace of Air at the pull: the combatantinfo's Agility is about 77 x Kings above what the gear, talents
        # and the auras we see give (the logs split into two groups 85 apart, tank_rules.md).
        self.goa0 = talents_agility is not None and base - talents_agility > GRACE_OF_AIR / 2
        self.raw = base - (GRACE_OF_AIR if self.goa0 else 0)

    def _group(self, ids, t, default):
        have = [a for a in ids if a in self.spans]
        if not have:
            return default
        return any(up_at(self.spans[a], t) for a in have)

    def _kings(self, t):
        return 1.1 if self._group(KINGS, t, True) else 1.0

    def _adds(self, t):
        return (WILD_AGI if self._group(WILD, t, True) else 0) + \
            sum(v for a, v in AGI_AURAS.items() if a in self.spans and up_at(self.spans[a], t))

    def up(self, name, t):
        return self._group(STATES[name], t, False)

    def agility(self, t, goa='pull'):
        g = self.goa0 if goa == 'pull' else goa == 'with'
        return (self.raw + self._adds(t) + (GRACE_OF_AIR if g else 0)) * self._kings(t)

    def block_add(self, t):
        b = sum(v for a, v in BLOCK_AURAS.items() if a in self.spans and up_at(self.spans[a], t))
        return b + (self.redoubt if self._group(REDOUBT, t, False) else 0)


def redoubt_rank(talents):
    """Redoubt's rank from a paladin's talent string (Protection's second talent, ui/core/talents)."""
    try:
        return int(talents.split('-')[1][1])
    except (AttributeError, IndexError, ValueError):
        return 0


def tank_auras(code, fid, tid, fetch):
    """The aura events on a tank in one kill: measure's every-event query if it's cached, else the Buffs query
    (fetched only with fetch), else None."""
    on = from_cache(wcl.events, code, fid, data_type='All', target_id=tid)
    if on is None:
        q = (lambda: wcl.events(code, fid, data_type='Buffs', source_id=tid))
        on = q() if fetch else from_cache(q)
    if on is None:
        return None
    return [e for e in on if e.get('targetID') == tid and e['type'] in wclcli.BUFF_TYPES]


def load_sheets(dump, manifest):
    """{(report, fight, name): (tankSheet, its manifest entry)} from wclsim -tank-requests' dump of one boss."""
    man = {}
    for m in manifest:
        man.update({x['file'][:-5]: x for x in json.load(open(m))})
    out = {}
    for p in glob.glob(os.path.join(dump, '*.json')):
        base = os.path.basename(p)[:-5]
        x = man.get(base) or man.get(base.rsplit('_', 1)[0])
        if not x:
            continue
        sheet = json.load(open(p))['raidMetrics']['parties'][0]['players'][0].get('tankSheet')
        if sheet:
            out[(x['report'], x['fight'], x['name'])] = (sheet, x)
    return out


def hit_debuff_uptime(debuffs, code, fid):
    d = debuffs.get(f'{code}:{fid}')
    if d is None:
        return None
    return min(1.0, sum(d.get(n, 0) for n in HIT_DEBUFF_NAMES))


def sheet_swings(a):
    """One row a boss white swing on a tank of the avoid file, with what the sheet expects of it."""
    recs = json.load(open(a.avoid))
    sheets = load_sheets(a.dump, a.manifest)
    stats = json.load(open(a.stats)) if a.stats else {}
    stats_by = {}
    for path, v in stats.items():
        stats_by[os.path.basename(path)] = v
    debuffs = {}
    for path in a.debuffs or []:
        debuffs.update(json.load(open(path)))
    known = [u for u in (hit_debuff_uptime(debuffs, r['report'], r['fight']) for r in recs) if u is not None]
    default_is = median(known) if known else 1.0
    rows, cover = [], collections.Counter()
    for r in recs:
        got = sheets.get((r['report'], r['fight'], r['name']))
        if not got:
            cover['no sheet'] += 1
            continue
        sheet, man = got
        cls = r['class']
        bs = from_cache(boss_swings, r['report'], r['fight'])
        if not bs:
            cover['no cached swings'] += 1
            continue
        fight, actors, swings, ci = bs
        start = fight['startTime']
        st = stats_by.get(man['file'])
        final_agi = st['final']['Agility'] if st else None
        talents_agi = st['talents']['Agility'] if st else None
        c = ci.get(r['actor_id'])
        ci_agi = c.get('agility') if c else None
        try:
            auras = tank_auras(r['report'], r['fight'], r['actor_id'], a.fetch_auras)
        except wcl.BudgetError as err:
            print(f'stopped fetching: {err}', file=sys.stderr)
            a.fetch_auras = False
            auras = None
        pull = [x.get('ability') for x in (c or {}).get('auras') or []]
        state = None
        if auras is not None and ci_agi is not None and final_agi is not None:
            spans = aura_spans(auras, r['actor_id'], start, fight['endTime'], pull)
            state = TankState(spans, start, ci_agi, talents_agi, cls,
                              redoubt_rank(man.get('talents')) if cls == 'Paladin' else 0)
            cover['per swing'] += 1
        else:
            cover['snapshot only' if ci_agi is not None and final_agi is not None else 'sheet only'] += 1
        is_up = hit_debuff_uptime(debuffs, r['report'], r['fight'])
        row0 = {'boss': r['boss'], 'class': cls, 'kill': f'{r["report"]}:{r["fight"]}', 'name': r['name'],
                'defense': sheet['defense'], 'is_uptime': default_is if is_up is None else is_up,
                'is_known': is_up is not None, 'mongoose_pull': MONGOOSE in pull,
                'goa_pull': state.goa0 if state else None}
        for e in swings:
            if e['targetID'] != r['actor_id']:
                continue
            t = e['timestamp']
            row = dict(row0, outcome=OUTCOME_OF.get(e.get('hitType'), 'other'))
            row['sheet'] = swing_table(sheet, cls)
            row['sheet_is'] = swing_table(sheet, cls, hit_debuff=row['is_uptime'])
            if ci_agi is not None and final_agi is not None:
                row['pull'] = swing_table(sheet, cls, ci_agi - final_agi, hit_debuff=row['is_uptime'])
            if state:
                ba = state.block_add(t)
                row['states'] = {n: state.up(n, t) for n in STATES}
                row['up'] = sorted(x for x, ss in state.spans.items() if up_at(ss, t))
                row['agility'] = state.agility(t)
                for goa in ('pull', 'with', 'without'):
                    row[f'swing_{goa}'] = swing_table(sheet, cls, state.agility(t, goa) - final_agi, ba,
                                                      row['is_uptime'])
                row['swing_forever_crit'] = swing_table(sheet, cls, state.agility(t) - final_agi, ba,
                                                        row['is_uptime'], 'forever')
                row['swing_no_defense_block'] = swing_table(sheet, cls, state.agility(t) - final_agi, ba,
                                                            row['is_uptime'], defense_block=False)
                # Every buff as it was at the pull: must give the snapshot's numbers (the check of the method).
                row['swing_held'] = swing_table(sheet, cls, state.agility(start) - final_agi,
                                                state.block_add(start), row['is_uptime'])
            rows.append(row)
    return rows, cover


def tally(rows, model, outcomes=OUTCOMES):
    """(swings, {outcome: (observed, expected, variance of the expected count)}) over the rows that have model."""
    rs = [r for r in rows if model in r]
    out = {}
    for o in outcomes:
        obs = sum(1 for r in rs if r['outcome'] == o)
        exp = sum(r[model][o] for r in rs)
        var = sum(r[model][o] * (1 - r[model][o]) for r in rs)
        out[o] = (obs, exp, var)
    return len(rs), out


def cell(n, t, o, z=False):
    if not n:
        return '-'
    obs, exp, var = t[o]
    s = f'{100 * obs / n:.1f}/{100 * exp / n:.1f}'
    if z and var >= 0.5:
        s += f' ({(obs - exp) / math.sqrt(var):+.1f})'
    return s


def odd_bosses(rows):
    out = {}
    for boss in sorted({r['boss'] for r in rows}):
        n, t = tally([r for r in rows if r['boss'] == boss], 'sheet_is')
        obs, exp, var = t['miss']
        z = (obs - exp) / math.sqrt(var) if var else 0
        if obs > ODD_MISS_RATIO * exp or z > ODD_MISS_Z:
            out[boss] = (obs / n, exp / n, z)
    return out


def cmd_sheet(a):
    rows, cover = sheet_swings(a)
    odd = odd_bosses(rows) if not a.keep_odd else {}
    kept = [r for r in rows if r['boss'] not in odd]
    lines = []
    p = lines.append
    p(f'Tank-kills: {dict(cover)}; swings {len(rows)}, {sum(1 for r in rows if "swing_pull" in r)} with the buff '
      f'state. Each cell is logs/expected % (with z, the excess in standard errors of the expected count).\n')
    p('## Outcomes by boss (sheet: the request as simmed, its hit debuff up all fight)\n')
    p('| Boss | Swings | ' + ' | '.join(OUTCOMES) + ' | miss at the logs\' Insect Swarm | dodge at the pull\'s Agility | odd |')
    p('|' + '---|' * (len(OUTCOMES) + 5))
    for boss in sorted({r['boss'] for r in rows}):
        rs = [r for r in rows if r['boss'] == boss]
        n, t = tally(rs, 'sheet')
        n2, t2 = tally(rs, 'sheet_is')
        n3, t3 = tally(rs, 'pull')
        flag = 'over 2x' if boss in odd and odd[boss][0] > ODD_MISS_RATIO * odd[boss][1] else \
            (f'z {odd[boss][2]:.1f}' if boss in odd else '')
        p(f'| {boss} | {n} | ' + ' | '.join(cell(n, t, o) for o in OUTCOMES) +
          f' | {cell(n2, t2, "miss", True)} | {cell(n3, t3, "dodge", True)} | {flag} |')
    p(f'\n## By class{" (odd bosses left out: " + ", ".join(odd) + ")" if odd else ""}\n')
    models = [('sheet', 'sheet'), ('sheet_is', "sheet, the logs' Insect Swarm"),
              ('pull', "at the pull's Agility (snapshot)"), ('swing_held', 'per swing, buffs held at the pull'),
              ('swing_pull', 'per swing (Grace of Air as at the pull)'), ('swing_with', 'per swing, Grace of Air always'),
              ('swing_without', 'per swing, Grace of Air never'), ('swing_forever_crit', "per swing, Forever's crit"),
              ('swing_no_defense_block', 'per swing, no block from Defense')]
    p('| Class | Model | Swings | ' + ' | '.join(OUTCOMES) + ' |')
    p('|' + '---|' * (len(OUTCOMES) + 3))
    for cls in sorted({r['class'] for r in kept}):
        rs = [r for r in kept if r['class'] == cls]
        for m, label in models:
            n, t = tally(rs, m)
            if n:
                p(f'| {cls} | {label} | {n} | ' + ' | '.join(cell(n, t, o, True) for o in OUTCOMES) + ' |')
    p('\n## Per swing, by buff state (Grace of Air as at the pull)\n')
    p('| Class | State | Swings | miss | dodge | parry | block | crit | crush | hit |')
    p('|' + '---|' * 10)
    sw = [r for r in kept if 'swing_pull' in r]
    splits = []
    for cls in sorted({r['class'] for r in sw}):
        rs = [r for r in sw if r['class'] == cls]
        splits += [(cls, 'Mongoose up', [r for r in rs if r['states']['Mongoose']]),
                   (cls, 'Mongoose at the pull, fallen off', [r for r in rs if r['mongoose_pull'] and not r['states']['Mongoose']]),
                   (cls, 'no Mongoose', [r for r in rs if not r['mongoose_pull'] and not r['states']['Mongoose']]),
                   (cls, 'Grace of Air at the pull', [r for r in rs if r['goa_pull']]),
                   (cls, 'no Grace of Air at the pull', [r for r in rs if not r['goa_pull']])]
        for name in ('Shield Block', 'Holy Shield', 'Redoubt'):
            upn = [r for r in rs if r['states'][name]]
            if upn:
                splits += [(cls, f'{name} up', upn), (cls, f'{name} down', [r for r in rs if not r['states'][name]])]
    for cls, name, rs in splits:
        n, t = tally(rs, 'swing_pull')
        if n:
            p(f'| {cls} | {name} | {n} | ' + ' | '.join(cell(n, t, o, True) for o in OUTCOMES) + ' |')
    p("\n## Crits by Defense (per swing; expected: Classic's and Forever's)\n")
    p('| Class | Defense | Block aura | Swings | crit logs | Classic | Forever |')
    p('|' + '---|' * 7)
    for cls in sorted({r['class'] for r in sw}):
        for lo, hi in ((0, 350), (350, 400), (400, 440), (440, 999)):
            for blk in (None, True, False):
                rs = [r for r in sw if r['class'] == cls and lo <= r['defense'] < hi and
                      (blk is None or (r['states']['Shield Block'] or r['states']['Holy Shield']) == blk)]
                n, t = tally(rs, 'swing_pull', ('crit',))
                if not n:
                    continue
                _, tf = tally(rs, 'swing_forever_crit', ('crit',))
                obs = t['crit'][0]
                p(f'| {cls} | {lo}-{hi - 1 if hi < 999 else "+"} | {"all" if blk is None else ("up" if blk else "down")} | '
                  f'{n} | {100 * obs / n:.2f}% ({obs}) | {100 * t["crit"][1] / n:.2f}% | {100 * tf["crit"][1] / n:.2f}% |')
    p('\n## Auras on the tank against the residual (per swing; |z| of the up-minus-down excess >= 2.5)\n')
    p('| Class | Aura | Outcome | Up swings | Excess up | Down swings | Excess down | z |')
    p('|' + '---|' * 8)
    names = spell_names()
    for cls in sorted({r['class'] for r in sw}):
        rs = [r for r in sw if r['class'] == cls]
        for aura in sorted({x for r in rs for x in r['up']}):
            up = [r for r in rs if aura in r['up']]
            dn = [r for r in rs if aura not in r['up']]
            if len(up) < 50 or len(dn) < 50:
                continue
            for o in ('miss', 'dodge', 'block', 'crit'):
                nu, tu = tally(up, 'swing_pull', (o,))
                nd, td = tally(dn, 'swing_pull', (o,))
                eu = (tu[o][0] - tu[o][1]) / nu
                ed = (td[o][0] - td[o][1]) / nd
                se = math.sqrt(tu[o][2] / nu ** 2 + td[o][2] / nd ** 2)
                if se and abs(eu - ed) / se >= 2.5:
                    p(f'| {cls} | {names.get(aura, aura)} ({aura}) | {o} | {nu} | {100 * eu:+.1f} | {nd} | '
                      f'{100 * ed:+.1f} | {(eu - ed) / se:+.1f} |')
    print('\n'.join(lines))
    if a.out:
        open(a.out, 'w').write('\n'.join(lines) + '\n')
    if a.json:
        json.dump(rows, open(a.json, 'w'))
    print(wcl.summary(), file=sys.stderr)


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
    s = sub.add_parser('sheet', help="avoid's swings against the tank sheet of each log tank's own-gear sim, by boss, "
                                     'class and, swing by swing, its buff state')
    s.add_argument('avoid', help="avoid's output")
    s.add_argument('--dump', required=True, help="tankbench -dump of wclsim -tank-requests' requests (one boss)")
    s.add_argument('--manifest', action='append', required=True, help="the requests' manifest.json")
    s.add_argument('--stats', help="the requests' stat layers, {request path: tools/dashstats' JSON}")
    s.add_argument('--debuffs', action='append', help="debuffs' output (each kill's Insect Swarm uptime)")
    s.add_argument('--fetch-auras', action='store_true', help='read the auras on the tanks the cache lacks '
                   '(one Buffs query a tank and kill, within --budget)')
    s.add_argument('--keep-odd', action='store_true', help='keep the bosses that miss far more in the class totals')
    s.add_argument('-o', '--out')
    s.add_argument('--json', help='also write every swing with its expected table')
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
    elif a.cmd == 'sheet':
        cmd_sheet(a)
    else:
        cmd_compare(a)


if __name__ == '__main__':
    main()
