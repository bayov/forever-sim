"""Group tools/wclsim's results by spec and by parse bracket.

    python3 tools/wclsim/summary.py results.json -o compare.md

The ratio is the log's DPS over the sim's on the player's own gear: the log's over the kill
("kill"), over the player's active time ("active"), and against the sim with the log's buffs,
debuffs and consumables ("log buffs"). The sim plays perfectly, so the headline table takes only
the players who parsed 90 or better; the bracket tables show how the ratio climbs with skill.
"""
import argparse
import glob
import json
import os
import statistics
from collections import Counter, defaultdict

BRACKETS = [('95+', 95, 101), ('90-95', 90, 95), ('75-90', 75, 90), ('<75', -1, 75)]


def bracket(r):
    p = r.get('parse_pct')
    if p is None:
        return 'unknown'
    for name, lo, hi in BRACKETS:
        if lo <= p < hi:
            return name
    return 'unknown'


def med_iqr(xs):
    xs = sorted(x for x in xs if x)
    if not xs:
        return '-', '-'
    if len(xs) < 2:
        return f'{xs[0]:.3f}', f'{xs[0]:.2f}'
    q = statistics.quantiles(xs, n=4, method='inclusive')
    return f'{q[1]:.3f}', f'{q[0]:.2f}-{q[2]:.2f}'


def sim_dps(r):
    return r['log_dps'] / r['ratio'] if r['ratio'] else 0


def spec_name(r):
    owner = ' (vs owner)' if r.get('compared_to') == 'owner' else ''
    return f"{r['class']} {r['spec']}{owner}"


def ratio_cells(rs):
    cells = []
    for key in ('ratio', 'ratio_active', 'ratio_log_buffs'):
        m, iqr = med_iqr(r.get(key) for r in rs)
        cells += [m, iqr]
    return cells


def talent_names():
    names = set()
    for f in glob.glob(os.path.join(os.path.dirname(__file__), '../../ui/core/talents/trees/*.json')):
        for tree in json.load(open(f)):
            names |= {t['name'].lower() for t in tree['talents']}
    return names


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('results')
    ap.add_argument('-o', '--out', default='/tmp/claude-0/s/770519810663/scratchpad/aod/compare.md')
    ap.add_argument('--min-parse', type=float, default=90, help='the headline table takes players who parsed at least this')
    ap.add_argument('--outliers', type=int, default=2, help='lowest and highest ratios listed per spec')
    a = ap.parse_args()
    rows = json.load(open(a.results))
    ok = [r for r in rows if not r.get('error') and r['sim_preset_buffs']['dps'] > 0]
    failed = [r for r in rows if r not in ok]

    head = ['median', 'IQR'] * 3
    hdr = '| ' + ' | '.join(['kill', '', 'active', '', 'log buffs', '']) + ' |'
    ratio_hdr = 'ratio kill | IQR | ratio active | IQR | ratio log buffs | IQR'
    out = ['# Ancient of Decay: Warcraft Logs players against the sim on their own gear', '',
           f'{len(ok)} players simmed ({len(failed)} failed). Ratio = log DPS / sim DPS on the player\'s gear, '
           'with the DPS Report\'s raid buffs and consumables. "Kill" is the log\'s DPS over the kill, '
           '"active" over the player\'s active time, "log buffs" against the sim with the buffs and '
           'consumables the player had at the pull (or up half the kill) and the debuffs the boss had. '
           '"(vs owner)": the log has no pet damage, so the sim\'s pets are left out.', '']

    # Headline: top parses only.
    top = [r for r in ok if (r.get('parse_pct') or 0) >= a.min_parse]
    by = defaultdict(list)
    for r in top:
        by[spec_name(r)].append(r)
    all_n = Counter(spec_name(r) for r in ok)
    out += [f'## Parses {a.min_parse:g}+ ({len(top)} players)', '',
            f'| Spec | n ({a.min_parse:g}+ / all) | {ratio_hdr} | median log DPS | median sim DPS | presets | outliers |',
            '|---|---|---|---|---|---|---|---|---|---|---|---|']
    for spec, rs in sorted(by.items(), key=lambda kv: -len(kv[1])):
        srt = sorted(rs, key=lambda r: r['ratio'])
        picks = srt[:a.outliers] + [r for r in srt[-a.outliers:] if r not in srt[:a.outliers]]
        outl = '; '.join(f"{r['name']} {r['ratio']:.2f} (p{r.get('parse_pct')})" for r in picks)
        out.append(f"| {spec} | {len(rs)} / {all_n[spec]} | " + ' | '.join(ratio_cells(rs)) +
                   f" | {statistics.median(r['log_dps'] for r in rs):.0f} | {statistics.median(sim_dps(r) for r in rs):.0f}"
                   f" | {', '.join(sorted({r['preset'] for r in rs}))} | {outl} |")

    # Brackets overall.
    out += ['', '## By parse bracket, all specs', '', f'| Parse | n | {ratio_hdr} |', '|---|---|---|---|---|---|---|---|']
    names = [b[0] for b in BRACKETS] + ['unknown']
    for b in names:
        rs = [r for r in ok if bracket(r) == b]
        if rs:
            out.append(f'| {b} | {len(rs)} | ' + ' | '.join(ratio_cells(rs)) + ' |')

    # Brackets per spec: the kill ratio's median (n).
    by_all = defaultdict(list)
    for r in ok:
        by_all[spec_name(r)].append(r)
    out += ['', '## By parse bracket and spec (median kill ratio, n)', '',
            '| Spec | ' + ' | '.join(names) + ' |', '|---' * (len(names) + 1) + '|']
    for spec, rs in sorted(by_all.items(), key=lambda kv: -len(kv[1])):
        cells = []
        for b in names:
            xs = [r['ratio'] for r in rs if bracket(r) == b]
            cells.append(f'{statistics.median(xs):.2f} ({len(xs)})' if xs else '')
        out.append(f'| {spec} | ' + ' | '.join(cells) + ' |')

    # What fell back, so a gap can be read against it.
    fb = Counter()
    missing = Counter()
    for r in ok:
        for f in r.get('fallbacks') or []:
            fb[f.split(':')[0].split(' (')[0]] += 1
        for m in r.get('missing_items') or []:
            missing[m.split(' ')[0]] += 1
    out += ['', '## Fallbacks', '', '| what | players |', '|---|---|']
    out += [f'| {k} | {v} |' for k, v in fb.most_common()]

    # Auras the log-buffs sim couldn't place (talent names left out).
    talents = talent_names()
    unmapped, nodata = Counter(), Counter()
    for r in ok:
        for u in r.get('log_buffs_unmapped') or []:
            if u.startswith('no data'):
                nodata[u] += 1
                continue
            name = u.rsplit(' (', 1)[0]
            if name.lower() not in talents and not name.startswith('1.60'):
                unmapped[name] += 1
    out += ['', '## Auras at the pull or up half the kill that the log-buffs sim left out', '',
            'Counted per player, talents left out (some of the rest are procs or class spells).', '',
            ', '.join(f'{k} ({v})' for k, v in unmapped.most_common())]
    if nodata:
        out += [''] + [f'- {k}: {v} players' for k, v in nodata.most_common()]
    if missing:
        out += ['', '## Items not in the sim\'s database', '', ', '.join(f'{k} ({v})' for k, v in missing.most_common())]
    if failed:
        out += ['', '## Failed', ''] + [f"- {r['name']} {r['class']} {r['spec']}: {r.get('error')}" for r in failed]
    open(a.out, 'w').write('\n'.join(out) + '\n')
    print(f'wrote {a.out}: {len(by_all)} specs, {len(ok)} players, {len(top)} at {a.min_parse:g}+')


if __name__ == '__main__':
    main()
