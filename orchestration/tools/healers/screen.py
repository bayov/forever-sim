"""Screen a healer preset's switches (variants.py) through healbench: each switch against the preset on the four
bosses in both scored roles, ranked by the carry's normalized gain with its paired error (HS3,
orchestration/tankheal_logs_plan/heal_score.md).

    python3 -I orchestration/tools/healers/screen.py PRESET [SWITCH|a+b|knob=value ...] [--roles tank,raid]
        [--bosses gharalis,kathris,dusksong,anara] [--iters 300] [--seed 101] [--out DIR] [--procs 2] [--hb "FLAGS"]

Run from the repo root. With no switch it screens every switch of the preset (`variants.py list PRESET`). Each
role and boss is one healbench -carry run of the base request and every variant together, so they fight the same
fights and healbench's paired SE of each carry gap holds the luck they share out. A variant's gain on a boss is its
carry over the base's, less 1; its error is the paired SE of the gap over the base's carry. The role's gain is the
mean over the bosses, its error the bosses' errors in quadrature over their count (the bosses are separate fights);
"Both" is the two roles' mean the same way. z is the gain over its error: the re-tunes keep a change only over 2
(a 300-fight screen, confirmed at 800 fights on another seed).

Healbench's own output goes to OUT/raw/ROLE_BOSS.txt, the requests to OUT/req, the table to stdout and
OUT/screen.json. The lattice search warm-starts from OUT/carry-cache.json, keyed on the request's name and the
iterations, so a rerun of the same screen is cheaper; give another --out for another seed.
"""
import argparse, json, math, os, re, subprocess, sys, tempfile

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import variants  # noqa: E402

BOSSES = 'gharalis,kathris,dusksong,anara'


def parse(out):
    """healbench's tables: {name: {column: cell}} and {(row, column): paired SE of the carry gap row less column}."""
    rows, pse, lines = {}, {}, out.splitlines()
    i = 0
    while i < len(lines):
        if lines[i].startswith('| Healer |'):
            head = [c.strip() for c in lines[i].strip('|').split('|')]
            i += 2
            table = []
            while i < len(lines) and lines[i].startswith('|'):
                table.append([c.strip() for c in lines[i].strip('|').split('|')])
                i += 1
            if 'Carry' in head:
                rows = {r[0]: dict(zip(head, r)) for r in table}
            else:
                for r in table:
                    for col, v in zip(head[1:], r[1:]):
                        if v != '-':
                            pse[(r[0], col)] = float(v)
        i += 1
    return rows, pse


def gains(rows, pse, base):
    """Each variant's normalized carry gain over the base on one boss, with its error, and a few diagnostics."""
    k0 = float(rows[base]['Carry'])
    out = {}
    for name, r in rows.items():
        if name == base:
            continue
        k = float(r['Carry'])
        e = pse.get((name, base), float('nan'))
        out[name] = {'gain': k / k0 - 1, 'err': e / k0, 'carry': k, 'base_carry': k0, 'capped': r.get('Capped', '-'),
                     'mana_left': r.get('Mana left'), 'base_mana_left': rows[base].get('Mana left'),
                     'overheal': r.get('Overheal'), 'base_overheal': rows[base].get('Overheal')}
    return out


def combine(per_boss):
    """The mean gain over the bosses and its error: the bosses' errors in quadrature over their count."""
    g = [b['gain'] for b in per_boss]
    e = [b['err'] for b in per_boss]
    n = len(g)
    return sum(g) / n, math.sqrt(sum(x * x for x in e)) / n


def stopcast_note():
    # HS1 makes the bench keep a request's own StopCast; before it, healscore gives every healer Options.StopCast.
    src = open('tools/healscore/healscore.go').read()
    if re.search(r'\n\t+player\.StopCastOverheal = b\.O\.StopCast\n', src):
        return ('note: tools/healscore still gives every healer healbench\'s -stopcast, so the stopcast switches '
                'screen nothing until HS1 lands')
    return None


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument('preset', choices=variants.PRESETS)
    ap.add_argument('switches', nargs='*')
    ap.add_argument('--roles', default='tank,raid')
    ap.add_argument('--bosses', default=BOSSES)
    ap.add_argument('--iters', type=int, default=300)
    ap.add_argument('--seed', type=int, default=101)
    ap.add_argument('--out')
    ap.add_argument('--procs', type=int, default=2, help='GOMAXPROCS for healbench (the machine is shared)')
    ap.add_argument('--hb', default='', help='extra healbench flags, e.g. "-healers 4"')
    a = ap.parse_args()
    out = a.out or os.path.join(tempfile.gettempdir(), 'healscreen', '%s_s%d' % (a.preset, a.seed))
    switches = a.switches or list(variants.SWITCHES[a.preset])
    if any(s.startswith('stopcast') or 'stopcast=' in s for s in switches) and stopcast_note():
        print(stopcast_note(), file=sys.stderr)
    paths = variants.write(a.preset, os.path.join(out, 'req'), switches)
    names = [os.path.basename(p)[:-5] for p in paths]
    base = names[0]
    os.makedirs(os.path.join(out, 'raw'), exist_ok=True)
    hb = os.path.join(out, 'healbench')
    subprocess.run(['go', 'build', '-tags=with_db', '-o', hb, './tools/healbench'], check=True)
    env = dict(os.environ, GOMAXPROCS=str(a.procs))
    roles, bosses = a.roles.split(','), a.bosses.split(',')
    result = {'preset': a.preset, 'iters': a.iters, 'seed': a.seed, 'roles': {}}
    for role in roles:
        per = {n: [] for n in names[1:]}
        for boss in bosses:
            cmd = [hb, '-role', role, '-encounter', 'tools/encounters/%s.json' % boss, '-iters', str(a.iters),
                   '-seed', str(a.seed), '-carry', '-safe=false', '-carry-cache', os.path.join(out, 'carry-cache.json')]
            cmd += a.hb.split() + paths
            print('%s %s: %d requests, %d fights...' % (role, boss, len(paths), a.iters), file=sys.stderr, flush=True)
            r = subprocess.run(cmd, capture_output=True, text=True, env=env)
            open(os.path.join(out, 'raw', '%s_%s.txt' % (role, boss)), 'w').write(r.stdout + '\n--- stderr\n' + r.stderr)
            if r.returncode:
                raise SystemExit('healbench failed (%s): %s' % (' '.join(cmd[:6]), r.stderr[-2000:]))
            rows, pse = parse(r.stdout)
            for n, g in gains(rows, pse, base).items():
                per[n].append(dict(g, boss=boss))
        result['roles'][role] = {n: {'per_boss': per[n], 'gain': combine(per[n])[0], 'err': combine(per[n])[1]}
                                 for n in per}
    both = {}
    for n in names[1:]:
        gs = [result['roles'][r][n] for r in roles]
        both[n] = {'gain': sum(g['gain'] for g in gs) / len(gs), 'err': math.sqrt(sum(g['err'] ** 2 for g in gs)) / len(gs)}
    result['both'] = both
    json.dump(result, open(os.path.join(out, 'screen.json'), 'w'), indent=1)

    short = {n: n[len(a.preset) + 2:] for n in names}
    print('%s, %d fights a sim, seed %d, %s; carry gain over the preset (%%), ± its paired error\n'
          % (a.preset, a.iters, a.seed, ', '.join(bosses)))
    head = ['Switch'] + ['%s %s' % (r.capitalize(), b[:4]) for r in roles for b in bosses] + \
           ['%s mean' % r.capitalize() for r in roles] + (['Both', 'z'] if len(roles) > 1 else ['z'])
    print('| ' + ' | '.join(head) + ' |')
    print('|' + '---|' * len(head))

    def cell(g, e, capped='-'):
        return '%+.1f ± %.1f%s' % (100 * g, 100 * e, '' if capped in ('-', None) else ' (%s)' % capped)

    order = sorted(names[1:], key=lambda n: -both[n]['gain'])
    for n in order:
        c = [short[n]]
        for r in roles:
            c += [cell(b['gain'], b['err'], b['capped']) for b in result['roles'][r][n]['per_boss']]
        c += [cell(result['roles'][r][n]['gain'], result['roles'][r][n]['err']) for r in roles]
        if len(roles) > 1:
            c.append(cell(both[n]['gain'], both[n]['err']))
        z = both[n]['gain'] / both[n]['err'] if both[n]['err'] > 0 else float('nan')
        c.append('%+.1f' % z)
        print('| ' + ' | '.join(c) + ' |')
    print('\nThe preset\'s carries: ' + '; '.join(
        '%s %s' % (r, ', '.join('%s %.3f' % (b['boss'][:4], b['base_carry']) for b in result['roles'][r][order[0]]['per_boss']))
        for r in roles))
    print('Raw tables in %s/raw, the numbers in %s/screen.json.' % (out, out))


if __name__ == '__main__':
    main()
