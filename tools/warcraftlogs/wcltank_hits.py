"""Per-hit audit of the tanks' abilities: Warcraft Logs against the sim on the same tank's own gear (TB2).

    W=tools/warcraftlogs/wcltank_hits.py
    python3 $W extract log_tanks.json -o hits_logs.json         # cache only, no points
    python3 $W compare hits_logs.json LOGSIMDUMP_DIR -o hits.md  # tankbench -dump of the tanks on their own gear

`extract` reads, for every log tank of a wcltanks.py measure file, its own cached events on the bosses
(never the network: a missing page stops that tank) and writes, by ability, the sizes of the normal hits (no
crit, not blocked), crits, glances, blocked hits and ticks, with the unmitigated amount of the normal hits (how
much armor and the target's debuffs took), and the casts.

`compare` lines each tank up with its own-gear sim (the dump's file `boss__Name_report_fight_boss.json`) and
prints per ability: the normal hit's size (log, sim), the ratio log/sim, and the ratio after armor. A physical
hit's armor kept is what the log shows (amount / unmitigated of the same hits) against the sim's rule
(`GetArmorDamageModifier`: 1 - A / (A + 400 + 85 * level), the boss's armor less the bench's Sunder 5 x 450,
the one minor armor slot 505: Faerie Fire and Curse of Recklessness share it). The crit rate, the crit's multiple of a normal hit, the glance
rate and the damage a cast are beside them. An ability is FLAGGED when its after-armor ratio is outside 1 +- tol
(5%) over at least --min-n log hits.
"""
import argparse, collections, glob, json, math, os, re, statistics, sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import wcl
import wclcli
import wcltanks as T

# Armor the bench's raid debuffs take off a boss (sim/core/debuffs.go): Sunder 5 x 450 = 2250 and the minor armor
# slot's 505. Faerie Fire and Curse of Recklessness share that slot (minorArmorReductionEffectCategory, 505 each), so
# the bench's CoR takes nothing off while FF is up (a dump's Curse of Recklessness uptime reads 0). They do not stack on
# Forever (client 11717 and 9907 are both -505 on one armor aura; no 640 rank exists, that is Classic's tooltip). The logs
# show both on the boss at once, but the same kill's hits keep the same armor with or without CoR (R-AUDIT.md item 1).
BENCH_ARMOR_TAKEN = 2250 + 505
TANK_LEVEL = 60

HIT, CRIT, GLANCE, BLOCK, BLOCK_CRIT = 1, 2, 6, 4, 5


class _NotCached(Exception):
    pass


def _refuse(*a, **k):
    raise _NotCached()


def armor_kept(armor, level=TANK_LEVEL):
    return 1 - armor / (armor + 400 + 85 * level) if armor > 0 else 1.0


def new_stat():
    return {'n': 0, 'sum': 0.0, 'unmit': 0.0, 'sq': 0.0}


def add(st, amount, unmit=0.0):
    st['n'] += 1
    st['sum'] += amount
    st['unmit'] += unmit
    st['sq'] += amount * amount


def extract_tank(rec):
    """{ability name: {...}} of one log tank's damage on the bosses, from cached events only."""
    code, fid, tid = rec['report'], rec['fight'], rec['actor_id']
    f = wclcli.tank_fight(code, fid)
    if f is None:
        return None
    names, actors = f['names'], f['actors']
    bosses = {e['sourceID'] for e in f['boss']}
    own = [e for e in wcl.events(code, fid, data_type='All', source_id=tid) if e.get('sourceID') == tid]
    out = collections.defaultdict(lambda: {k: new_stat() for k in ('hit', 'crit', 'glance', 'block', 'tick', 'crit_tick')}
                                  | {'attempts': 0, 'casts': 0, 'damage': 0.0, 'other': 0, 'ids': set()})
    for e in own:
        ab = e.get('abilityGameID')
        n = names.get(ab, str(ab))
        o = out[n]
        o['ids'].add(ab)
        if e['type'] == 'cast':
            o['casts'] += 1
            continue
        if e['type'] != 'damage':
            continue
        if e.get('targetID') not in bosses:
            continue
        amt = e.get('amount', 0) + e.get('absorbed', 0)
        un = e.get('unmitigatedAmount') or 0.0
        ht = e.get('hitType')
        if e.get('tick'):
            add(o['crit_tick' if ht == CRIT else 'tick'], amt, un)
            o['damage'] += amt
            continue
        o['attempts'] += 1
        o['damage'] += amt
        if ht == HIT or (ht == 16):
            # A "normal" hit that the target blocked part of is a block for us.
            add(o['block' if e.get('blocked') else 'hit'], amt, un)
        elif ht == CRIT:
            add(o['crit'], amt, un)
        elif ht == GLANCE:
            add(o['glance'], amt, un)
        elif ht in (BLOCK, BLOCK_CRIT):
            add(o['block'], amt, un)
        else:
            o['other'] += 1  # miss, dodge, parry, immune
    res = {}
    for n, o in out.items():
        if not o['damage'] and not o['casts']:
            continue
        o = dict(o)
        o['ids'] = sorted(o['ids'])
        res[n] = o
    return res


def cmd_extract(a):
    wcl.SITE = 'forever'
    wcl._post = _refuse
    logs = json.load(open(a.log))
    out = []
    for i, r in enumerate(logs):
        try:
            ab = extract_tank(r)
        except _NotCached:
            print(f'not cached: {r["report"]}:{r["fight"]}:{r["name"]}', file=sys.stderr)
            continue
        if ab is None:
            continue
        out.append({k: r[k] for k in ('report', 'fight', 'boss', 'class', 'name', 'actor_id', 'kill_secs', 'tanking_secs')}
                   | {'abilities': ab})
        print(f'{i + 1}/{len(logs)} {r["class"]} {r["name"]} {r["boss"]}: {len(ab)} abilities', file=sys.stderr)
    json.dump(out, open(a.out, 'w'))
    print(f'{len(out)} tanks, 0 points spent (cache only)', file=sys.stderr)


# The sim side.

def sim_abilities(path, names):
    """{ability name: stats} of the tank player of one dump file, in the log's shape (per hit, not per action)."""
    d = json.load(open(path))
    p = d['raidMetrics']['parties'][0]['players'][0]
    iters = d.get('iterationsDone') or 1
    dur = d.get('avgIterationDuration') or 1
    out = {}
    for act in p['actions']:
        aid = act['id']
        if aid.get('otherId') == 'OtherActionAttack':
            # Tag 1 is the main-hand swing; tag 3 the extra attacks (Windfury), booked by the logs as Windfury Totem.
            n = {1: 'Melee', 3: 'Windfury Totem'}.get(aid.get('tag'), 'Melee')
        elif 'spellId' in aid:
            # A tagged action is the same spell's hit or tick beside the cast (Maul's hit, Holy Shield's damage).
            n = names.get(aid['spellId'], str(aid['spellId']))
        else:
            n = T.action_name(aid, names)
        st = out.setdefault(n, {'hit': new_stat(), 'crit': new_stat(), 'glance': new_stat(), 'block': new_stat(),
                                'tick': new_stat(), 'crit_tick': new_stat(), 'attempts': 0, 'casts': 0,
                                'damage': 0.0, 'other': 0, 'school': act.get('spellSchool', 0)})
        for t in act.get('targets', []):
            if len(t) <= 1:
                continue
            g = lambda k: t.get(k, 0) or 0
            tick_d, ctick_d = g('tickDamage'), g('critTickDamage')
            normal = (g('damage') - tick_d - (g('critDamage') - ctick_d) - g('glanceDamage') - g('blockDamage')
                      - g('blockedCritDamage') - g('crushDamage'))
            crit_d = g('critDamage') - ctick_d
            st['hit']['n'] += g('hits')
            st['hit']['sum'] += normal
            st['crit']['n'] += g('crits')
            st['crit']['sum'] += crit_d
            st['glance']['n'] += g('glances')
            st['glance']['sum'] += g('glanceDamage')
            st['block']['n'] += g('blocks') + g('blockedCrits')
            st['block']['sum'] += g('blockDamage') + g('blockedCritDamage')
            st['tick']['n'] += g('ticks')
            st['tick']['sum'] += tick_d - ctick_d
            st['crit_tick']['n'] += g('critTicks')
            st['crit_tick']['sum'] += ctick_d
            st['casts'] += g('casts')
            st['damage'] += g('damage')
    # Per fight, so n is a fight's count like the log's.
    for st in out.values():
        for k in ('hit', 'crit', 'glance', 'block', 'tick', 'crit_tick'):
            st[k]['n'] /= iters
            st[k]['sum'] /= iters
        st['casts'] /= iters
        st['damage'] /= iters
    return out, dur


def sim_boss_armor(boss):
    root = os.path.join(os.path.dirname(os.path.abspath(__file__)), '../encounters', boss + '.json')
    return json.load(open(root))['encounter']['targets'][0]['stats'][26]


def norm(s):
    return re.sub(r'[^a-z0-9]', '', s.lower())


def mean_of(st):
    return st['sum'] / st['n'] if st['n'] else None


def pooled(rows, key):
    """The log's and the sim's mean over (log n)-weighted pairs: (log mean, sim mean, n, ratio SE)."""
    num = den = 0.0
    nn = 0
    ratios = []
    for r in rows:
        l, s = r[key]
        if l is None or not s or not r["n_" + key]:
            continue
        w = r['n_' + key]
        num += l * w
        den += s * w
        nn += w
        ratios.append(l / s)
    if not nn or not den:
        return None
    se = statistics.stdev(ratios) / math.sqrt(len(ratios)) if len(ratios) > 2 else None
    return num / nn, den / nn, nn, se, len(ratios)


def cmd_compare(a):
    names = T.spell_names()
    logs = json.load(open(a.logs))
    files = {}
    for p in glob.glob(os.path.join(a.dump, '*.json')):
        m = re.match(r'(\w+?)__(.+)_([A-Za-z0-9]{16})_(\d+)_(\w+)\.json$', os.path.basename(p))
        if m:
            files[(m.group(3), int(m.group(4)), norm(m.group(2)))] = p
    sims, pairs = {}, []
    for r in logs:
        p = files.get((r['report'], r['fight'], norm(r['name'])))
        if not p:
            continue
        if p not in sims:
            sims[p] = sim_abilities(p, names)
        pairs.append((r, sims[p][0], sim_boss_armor(r['boss'])))
    print(f'{len(pairs)} log tanks paired with their own-gear sim of {len(logs)}', file=sys.stderr)
    by_class = collections.defaultdict(lambda: collections.defaultdict(list))
    kept_cl = collections.defaultdict(list)
    for r, sim, armor in pairs:
        sim_kept = armor_kept(max(0, armor - BENCH_ARMOR_TAKEN))
        for n, lo in r['abilities'].items():
            so = sim.get(n)
            if so and so['tick']['n'] + so['crit_tick']['n'] > 0 and so['hit']['n'] + so['crit']['n'] == 0 \
                    and lo['tick']['n'] == 0 and lo['hit']['n'] > 0:
                # The logs book some pulses (Consecration) as plain damage events: ticks, as the sim's.
                lo = dict(lo, tick=lo['hit'], hit=new_stat(), crit_tick=lo['crit'], crit=new_stat())
            row = {'tank': f'{r["name"]}/{r["boss"]}'}
            lh, lc = lo['hit'], lo['crit']
            if lh['n'] >= 2 and lh['unmit']:
                kept = lh['sum'] / lh['unmit']
                row['kept'] = kept
                if n == 'Melee':
                    kept_cl[r['class']].append(kept)
            else:
                row['kept'] = None
            row['sim_kept'] = sim_kept
            for key, k in (('hit', 'hit'), ('crit', 'crit'), ('glance', 'glance'), ('tick', 'tick')):
                lm = mean_of(lo[k])
                sm = mean_of(so[k]) if so else None
                row[key] = (lm, sm)
                row['n_' + key] = lo[k]['n']
            # Per-hit after armor: the log's hit before armor against the sim's.
            row['phys'] = bool(so and so['school'] == 2)
            if row['kept'] and row['kept'] < 0.99 and row['hit'][0] and row['hit'][1] and row['phys']:
                row['hit_adj'] = (lh['unmit'] / lh['n'], row['hit'][1] / sim_kept)
            else:
                row['hit_adj'] = (row['hit'][0], row['hit'][1])
            row['n_hit_adj'] = lo['hit']['n']
            lt = lo['tick']
            tk = lt['sum'] / lt['unmit'] if lt['n'] >= 2 and lt['unmit'] else None
            row['tick_kept'] = tk
            if tk and tk < 0.99 and row['phys'] and row['tick'][0] and row['tick'][1]:
                row['tick_adj'] = (lt['unmit'] / lt['n'], row['tick'][1] / sim_kept)
            else:
                row['tick_adj'] = row['tick']
            row['n_tick_adj'] = lt['n']
            # Rates over landed unblocked swings (hit + crit + glance).
            ls = sum(lo[k]['n'] for k in ('hit', 'crit', 'glance'))
            ss = sum(so[k]['n'] for k in ('hit', 'crit', 'glance')) if so else 0
            row['ls'], row['ss'] = ls, ss
            row['crit_rate'] = (lo['crit']['n'] / ls if ls else None, so['crit']['n'] / ss if so and ss else None)
            row['glance_rate'] = (lo['glance']['n'] / ls if ls else None, so['glance']['n'] / ss if so and ss else None)
            row['crit_mult'] = (mean_of(lo['crit']) / mean_of(lo['hit']) if lo['crit']['n'] >= 3 and lo['hit']['n'] >= 3 else None,
                                mean_of(so['crit']) / mean_of(so['hit']) if so and so['crit']['n'] >= 1 and so['hit']['n'] >= 1 else None)
            row['n_crit_mult'] = min(lo['crit']['n'], lo['hit']['n'])
            att = lo['casts'] or lo['attempts']
            sane = att and (lo['casts'] == 0 or lo['attempts'] <= 1.5 * lo['casts'])
            row['cast'] = (lo['damage'] / att if sane else None, so['damage'] / so['casts'] if so and so['casts'] else None)
            row['n_cast'] = att if sane else 0
            row['casts_log'] = att
            row['casts_sim'] = so['casts'] if so else 0
            by_class[r['class']][n].append(row)
    lines = []
    p = lines.append
    p('# TB2: per-hit audit of the tanks\' abilities, logs against the sim on the same gear\n')
    p(f'{len(pairs)} log tanks, each against its own-gear sim. Log numbers are normal hits (no crit, not blocked), pooled over '
      'the tanks weighted by the log hits; the sim side is the same tanks\' sims weighted the same way. `adj` = after armor: '
      'the log hit divided by its own armor kept (amount / unmitigated), the sim hit divided by the rule\'s kept '
      f'(boss armor less Sunder 5 and the 505 of the minor slot; tank level {TANK_LEVEL}). Flag: |adj ratio - 1| > {a.tol:.0%} with at least '
      f'{a.min_n} log hits.\n')
    flags = []
    for cls in sorted(by_class):
        p(f'\n## {cls}\n')
        p('| ability | n log hits | log hit | sim hit | log/sim | kept log (sim) | log/sim adj | crit % log (sim) | crit x log (sim) | glance % log (sim) | glance hit log/sim | tick log/sim | per-cast log/sim (casts a fight log, sim) | flag |')
        p('|' + '---|' * 14)
        rows = by_class[cls]
        order = sorted(rows, key=lambda n: -sum((r['hit'][0] or 0) * r['n_hit'] for r in rows[n]))
        for n in order:
            rs = rows[n]
            hit = pooled(rs, 'hit')
            adj = pooled(rs, 'hit_adj')
            tick = pooled(rs, 'tick_adj')
            cast = pooled(rs, 'cast')
            nhit = sum(r['n_hit'] for r in rs)
            if not (hit or tick or cast):
                continue
            if (hit and hit[2] < 5) and not (tick and tick[2] >= 20) and not (cast and cast[2] >= 20):
                continue
            kl = [r['kept'] for r in rs if r['kept']]
            kept_s = f'{statistics.median(kl):.3f} ({rs[0]["sim_kept"]:.3f})' if kl else '-'
            cr = [(r['crit_rate'][0], r['crit_rate'][1], r['ls'], r['ss']) for r in rs if r['crit_rate'][0] is not None and r['crit_rate'][1] is not None]
            if cr:
                lw = sum(x[2] for x in cr)
                crit_s = f'{100 * sum(x[0] * x[2] for x in cr) / lw:.1f} ({100 * sum(x[1] * x[2] for x in cr) / lw:.1f})'
            else:
                crit_s = '-'
            gr = [(r['glance_rate'][0], r['glance_rate'][1], r['ls']) for r in rs if r['glance_rate'][0] is not None and r['glance_rate'][1] is not None]
            if gr and sum(x[2] for x in gr):
                lw = sum(x[2] for x in gr)
                gl_s = f'{100 * sum(x[0] * x[2] for x in gr) / lw:.1f} ({100 * sum(x[1] * x[2] for x in gr) / lw:.1f})'
                if gl_s.startswith('0.0 (0.0'):
                    gl_s = '-'
            else:
                gl_s = '-'
            cm = pooled(rs, 'crit_mult')
            cm_s = f'{cm[0]:.2f} ({cm[1]:.2f})' if cm else '-'
            casts_l = statistics.mean([r['casts_log'] for r in rs]) if rs else 0
            casts_s = statistics.mean([r['casts_sim'] for r in rs]) if rs else 0
            flag = ''
            if adj and adj[2] >= a.min_n:
                ratio = adj[0] / adj[1]
                if abs(ratio - 1) > a.tol:
                    flag = f'**{ratio:.2f}**'
                    flags.append((cls, n, ratio, adj[2], adj[3], adj[4], hit[0] / hit[1] if hit else None))
            elif tick and tick[2] >= a.min_n:
                ratio = tick[0] / tick[1]
                if abs(ratio - 1) > a.tol:
                    flag = f'**tick {ratio:.2f}**'
                    flags.append((cls, n + ' (ticks)', ratio, tick[2], tick[3], tick[4], ratio))
            p('| {} | {} | {} | {} | {} | {} | {} | {} | {} | {} | {} | {} | {} |'.format(
                n, nhit, f'{hit[0]:.0f}' if hit else '-', f'{hit[1]:.0f}' if hit else '-',
                f'{hit[0] / hit[1]:.2f}' if hit else '-', kept_s,
                f'{adj[0] / adj[1]:.2f} ±{adj[3] / (adj[1] / adj[0]) if adj[3] else 0:.2f}' if adj and adj[3] is not None else (f'{adj[0] / adj[1]:.2f}' if adj else '-'),
                crit_s, cm_s, gl_s,
                (lambda g: f'{g[0] / g[1]:.2f} (n {g[2]})' if g else '-')(pooled(rs, 'glance')),
                f'{tick[0] / tick[1]:.2f} (n {tick[2]})' if tick else '-',
                f'{cast[0] / cast[1]:.2f} ({casts_l:.0f}, {casts_s:.0f})' if cast and cast[1] else '-', flag))
    p('\n## Log abilities the sim\'s tank doesn\'t cast or hit with (>= 30 log events)\n')
    p('| class | ability | log events | tank-kills using it | casts a kill (those) | normal hit | note |')
    p('|---|---|---|---|---|---|---|')
    gone = collections.defaultdict(lambda: collections.defaultdict(list))
    for r, sim, armor in pairs:
        for n, lo in r['abilities'].items():
            so = sim.get(n)
            if so and (so['casts'] or so['hit']['n'] or so['tick']['n']):
                continue
            ev = lo['attempts'] + lo['tick']['n'] + lo['crit_tick']['n']
            if ev:
                gone[r['class']][n].append((ev, lo['casts'], mean_of(lo['hit'])))
    for cls in sorted(gone):
        for n, v in sorted(gone[cls].items(), key=lambda kv: -sum(x[0] for x in kv[1])):
            tot = sum(x[0] for x in v)
            if tot < 30:
                continue
            hits = [x[2] for x in v if x[2]]
            p(f'| {cls} | {n} | {tot} | {len(v)} | {statistics.mean([x[1] for x in v]):.1f} | '
              f'{statistics.mean(hits) if hits else 0:.0f} | {"weapon or item proc" if tot > 0 and not any(x[1] for x in v) else ""} |')
    p('\n## Flagged\n')
    p('| class | ability | log/sim after armor | n log hits | SE | pairs | log/sim raw |')
    p('|---|---|---|---|---|---|---|')
    for cls, n, r, nn, se, k, raw in sorted(flags):
        p(f'| {cls} | {n} | {r:.2f} | {nn} | {se if se is None else round(se, 2)} | {k} | {raw if raw is None else round(raw, 2)} |')
    p('\n## White swing armor kept per tank-kill (log Melee, normal hits: amount / unmitigated)\n')
    p('The sim\'s bench: %.3f (Sunder 5 + the minor slot\'s 505; CoR adds nothing), %.3f if CoR stacked at 640 (it does not on Forever), %.3f with neither. '
      'Rule: 1 - A / (A + 400 + 85 x %d), boss armor 3625.\n' % (armor_kept(3625 - BENCH_ARMOR_TAKEN),
                                                           armor_kept(3625 - BENCH_ARMOR_TAKEN - 640), armor_kept(3625), TANK_LEVEL))
    p('| class | tank-kills | median kept | < 0.80 | 0.80 to 0.90 | >= 0.90 (a boss with less armor, not CoR) |')
    p('|---|---|---|---|---|---|')
    for cls, ks in sorted(kept_cl.items()):
        p(f'| {cls} | {len(ks)} | {statistics.median(ks):.3f} | {sum(k < 0.8 for k in ks)} | '
          f'{sum(0.8 <= k < 0.9 for k in ks)} | {sum(k >= 0.9 for k in ks)} |')
    out = '\n'.join(lines) + '\n'
    if a.out:
        open(a.out, 'w').write(out)
    else:
        print(out)
    if a.flags_json:
        json.dump(flags, open(a.flags_json, 'w'), indent=1)


def cmd_stacks(a):
    """The Lacerate stacks a bear's hits used, from its cached aura events (the hit adds a stack, to 5)."""
    wcl.SITE = 'forever'
    wcl._post = _refuse
    tot = collections.Counter()
    for r in json.load(open(a.log)):
        if r['class'] != 'Druid':
            continue
        f = wclcli.tank_fight(r['report'], r['fight'])
        own = [e for e in wcl.events(r['report'], r['fight'], data_type='All', source_id=r['actor_id'])
               if e.get('sourceID') == r['actor_id']]
        ids = {i for i, n in f['names'].items() if n == 'Lacerate'}
        cur, used = 0, []
        for e in sorted((e for e in own if e.get('abilityGameID') in ids), key=lambda e: e['timestamp']):
            t = e['type']
            if t == 'applydebuffstack':
                cur = e['stack']
            elif t == 'applydebuff':
                cur = 1
            elif t == 'removedebuff':
                cur = 0
            elif t == 'damage' and not e.get('tick') and e.get('hitType') in (1, 2):
                used.append(min(cur + 1, 5) if cur else 1)
        if used:
            print(f'{r["name"]} {r["boss"]}: {len(used)} hits, mean stacks {sum(used) / len(used):.2f}')
            tot.update(used)
    n = sum(tot.values())
    print(f'all: {n} hits, mean stacks {sum(k * v for k, v in tot.items()) / n:.2f}, by stack {dict(sorted(tot.items()))}')


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    sub = ap.add_subparsers(dest='cmd', required=True)
    s = sub.add_parser('extract', help="every log tank's damage on the bosses by ability, from the cache")
    s.add_argument('log', help='wcltanks.py measure output')
    s.add_argument('-o', '--out', required=True)
    s = sub.add_parser('stacks', help="the Lacerate stacks the log bears' hits used")
    s.add_argument('log', help='wcltanks.py measure output')
    s = sub.add_parser('compare', help='the log tanks against their own-gear sims')
    s.add_argument('logs', help='extract output')
    s.add_argument('dump', help="tankbench -dump folder of the log tanks on their own gear (wclsim -tank-requests)")
    s.add_argument('-o', '--out')
    s.add_argument('--tol', type=float, default=0.05)
    s.add_argument('--min-n', type=int, default=30)
    s.add_argument('--flags-json')
    a = ap.parse_args()
    if a.cmd == 'extract':
        cmd_extract(a)
    elif a.cmd == 'stacks':
        cmd_stacks(a)
    else:
        cmd_compare(a)


if __name__ == '__main__':
    main()
