#!/usr/bin/env python3
"""How much of each kill a player spent on the boss, from the log's events, for wclsim's
coverage-adjusted ratio (README, "Time off the boss").

    python3 tools/wclsim/coverage.py players.json -o players_cov.json --budget 100

For each kill in players.json it fetches every friendly's casts and begincasts and every
melee swing and Auto Shot, landed or avoided (one events query per kill, a point or three on
Forever; cached by tools/warcraftlogs/wcl.py), then gives each DPS player:

  - coverage: the share of the kill their events cover, 0 to 1;
  - coverage_kind: how it was measured:
      melee   - melee swings and casts, each covering the next max(2.5 s, 1.5 x their median
                swing gap) (a dual wielder's swings are under a second apart, a two-hander's
                about 3 s);
      ranged  - a hunter's Auto Shots, melee swings and casts, the same way with the median
                Auto Shot gap;
      cast    - casts: a begincast to its cast, an instant a 1.5 s GCD, a channel its length
                or up to the next cast; gaps under 1 s (latency, a player's own slack) count as
                covered, so only time off the boss is left out.

The kill's first moments are covered up to the first event's window, so a pull is no gap. A
player with no events gets none. Kills are fetched with the most 95+ parse players first; on
a BudgetError (the run's budget or the shared hour) it stops and writes what it has. It never
retries a 429.
"""
import argparse, collections, json, os, statistics, sys

sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', 'warcraftlogs'))
import wcl  # noqa: E402

SKIP = {'protection', 'restoration', 'holy', 'discipline', 'guardian', 'warden', 'justicar'}
MELEE = {('warrior', 'arms'), ('warrior', 'fury'), ('paladin', 'retribution'), ('shaman', 'enhancement'),
         ('druid', 'feral'), ('rogue', 'assassination'), ('rogue', 'combat'), ('rogue', 'subtlety')}
# Channels by name and length (sec): the cast event comes at their start and nothing at the end.
CHANNELS = {'Mind Flay': 3, 'Arcane Missiles': 5, 'Drain Life': 5, 'Drain Soul': 15, 'Drain Mana': 5,
            'Blizzard': 8, 'Hurricane': 10, 'Volley': 6, 'Rain of Fire': 8, 'Hellfire': 15,
            'Evocation': 8, 'Tranquility': 10, 'Health Funnel': 10, 'Wrack': 6}
SMALL_GAP = 1.0
SWING = ('damage', 'miss')  # a landed and an avoided swing or Auto Shot

Q = '''query($code:String!,$f:[Int],$start:Float,$end:Float,$fe:String){reportData{report(code:$code){
 events(fightIDs:$f,startTime:$start,endTime:$end,limit:10000,filterExpression:$fe){data nextPageTimestamp}}}}'''
# A swing or shot that misses, is dodged or parried is a 'miss' event, which a 'damage' filter drops:
# leaving them out stretched the swing gaps of players who rarely swing (batch 9, 2026-12-25).
FE = "type in ('cast', 'begincast') or (type in ('damage', 'miss') and ability.id in (1, 75))"


def kill_events(code, fight):
    meta = wcl.report_meta(code)
    f = next(x for x in meta['fights'] if x['id'] == fight)
    start, out = f['startTime'], []
    while start is not None:
        d = wcl.query(Q, {'code': code, 'f': [fight], 'start': start, 'end': f['endTime'], 'fe': FE})
        d = d['reportData']['report']['events']
        out += d['data']
        start = d['nextPageTimestamp']
    names = {a['gameID']: a['name'] for a in meta['masterData']['abilities']}
    return f['startTime'], f['endTime'], out, names


def union(intervals, dur):
    covered, last = 0.0, 0.0
    for s, e in sorted((max(0.0, s), min(dur, e)) for s, e in intervals):
        if e > last:
            covered += e - max(s, last)
            last = e
    return covered


def melee_coverage(times, swing_times, dur):
    gaps = [b - a for a, b in zip(swing_times, swing_times[1:]) if b > a]
    w = max(2.5, 1.5 * statistics.median(gaps)) if len(gaps) >= 5 else 2.5
    ts = sorted(times)
    if not ts:
        return None
    if ts[0] <= w:
        ts = [0.0] + ts
    return union([(t, t + w) for t in ts], dur) / dur


def cast_coverage(casts, names, dur):
    """casts: (time, type, ability) in the log's order. A cast and the next begincast often share
    a timestamp, so they mustn't be sorted by type."""
    acts, pending = [], {}
    for t, typ, ab in casts:
        if typ == 'begincast':
            pending[ab] = t
            continue
        acts.append((pending.pop(ab, t), t, ab))
    acts.sort()
    if not acts:
        return None
    iv = []
    for i, (s, c, ab) in enumerate(acts):
        nxt = acts[i + 1][0] if i + 1 < len(acts) else dur
        chan = CHANNELS.get(names.get(ab, ''))
        if chan:
            end = min(c + chan, max(nxt, c + 1.5))
        else:
            end = max(c, s + 1.5)
        iv.append((s, end))
    if iv[0][0] <= 1.5 + SMALL_GAP:
        iv.append((0.0, iv[0][0]))
    # Gaps under SMALL_GAP count as covered.
    iv = [(s, e + SMALL_GAP) for s, e in iv]
    return union(iv, dur) / dur


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('players')
    ap.add_argument('-o', '--out', required=True)
    ap.add_argument('--budget', type=int, default=100)
    ap.add_argument('--site', default='forever')
    args = ap.parse_args()
    wcl.SITE, wcl.BUDGET = args.site, args.budget
    players = json.load(open(args.players))
    dps = [p for p in players if (p.get('spec') or '').lower() not in SKIP and p.get('class') != 'Pet']
    order = collections.Counter((p['report'], p['fight']) for p in dps if (p.get('parse_pct') or 0) >= 95)
    for p in dps:
        order[(p['report'], p['fight'])] += 0
    by_kill = collections.defaultdict(list)
    for p in dps:
        by_kill[(p['report'], p['fight'])].append(p)
    got = 0
    try:
        for (code, fight), _ in order.most_common():
            start, end, events, names = kill_events(code, fight)
            dur = (end - start) / 1000
            per = collections.defaultdict(list)
            for e in events:
                per[e.get('sourceID')].append(e)
            for p in by_kill[(code, fight)]:
                ev = per.get(p.get('actor_id'), [])
                cls, spec = (p['class'] or '').lower(), (p['spec'] or '').lower()
                t = lambda e: (e['timestamp'] - start) / 1000
                casts = [(t(e), e['type'], e.get('abilityGameID')) for e in ev if e['type'] in ('cast', 'begincast')]
                if (cls, spec) in MELEE:
                    swings = [t(e) for e in ev if e['type'] in SWING and e.get('abilityGameID') == 1]
                    cov = melee_coverage(swings + [c[0] for c in casts if c[1] == 'cast'], swings, dur)
                    kind = 'melee'
                elif cls == 'hunter':
                    shots = [t(e) for e in ev if e['type'] in SWING and e.get('abilityGameID') == 75]
                    melee = [t(e) for e in ev if e['type'] in SWING and e.get('abilityGameID') == 1]
                    cov = melee_coverage(shots + melee + [c[0] for c in casts if c[1] == 'cast'], shots, dur)
                    kind = 'ranged'
                else:
                    cov = cast_coverage(casts, names, dur)
                    kind = 'cast'
                if cov is not None:
                    p['coverage'], p['coverage_kind'] = round(min(cov, 1.0), 4), kind
            got += 1
    except wcl.BudgetError as e:
        print('stopped:', e, file=sys.stderr)
    json.dump(players, open(args.out, 'w'))
    n = sum(1 for p in players if 'coverage' in p)
    print(f'{got} kills, {n} players with coverage; {wcl.summary()}', file=sys.stderr)


if __name__ == '__main__':
    main()
