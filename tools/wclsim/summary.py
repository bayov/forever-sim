"""Group tools/wclsim's results by spec: median log/sim DPS ratio, its IQR, n and the worst outliers.

    python3 tools/wclsim/summary.py results.json -o compare.md

The ratio is the log's DPS (boss and pet damage over the kill) over the sim's on the player's
own gear, with the report's raid buffs ("preset") and with the log's ("log buffs").
"""
import argparse
import json
import statistics
from collections import defaultdict


def quartiles(xs):
    xs = sorted(xs)
    if len(xs) < 2:
        return xs[0], xs[0], xs[0]
    q = statistics.quantiles(xs, n=4, method='inclusive')
    return q[0], q[1], q[2]


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('results')
    ap.add_argument('-o', '--out', default='/tmp/claude-0/s/770519810663/scratchpad/aod/compare.md')
    ap.add_argument('--outliers', type=int, default=2, help='lowest and highest ratios listed per spec')
    a = ap.parse_args()
    rows = json.load(open(a.results))
    ok = [r for r in rows if not r.get('error') and r['sim_preset_buffs']['dps'] > 0]
    failed = [r for r in rows if r not in ok]

    by = defaultdict(list)
    for r in ok:
        by[(r['class'], r['spec'])].append(r)

    out = ['# Ancient of Decay: Warcraft Logs players against the sim on their own gear', '',
           f'{len(ok)} players simmed ({len(failed)} failed). Ratio = log DPS / sim DPS: under 1 means the '
           'player did less than the sim does with their gear. "Preset" sims with the DPS Report\'s raid '
           'buffs, "log buffs" with the buffs and boss debuffs the log had up at least half the kill.', '',
           '| Spec | n | median ratio (preset) | IQR | median ratio (log buffs) | IQR | median log DPS | median sim DPS | presets | worst outliers |',
           '|---|---|---|---|---|---|---|---|---|---|']
    for (cls, spec), rs in sorted(by.items(), key=lambda kv: -len(kv[1])):
        rat = [r['ratio'] for r in rs]
        q1, med, q3 = quartiles(rat)
        lb = [r['ratio_log_buffs'] for r in rs if r.get('ratio_log_buffs')]
        lq1, lmed, lq3 = quartiles(lb) if lb else (0, 0, 0)
        presets = ', '.join(sorted({r['preset'] for r in rs}))
        srt = sorted(rs, key=lambda r: r['ratio'])
        picks = srt[:a.outliers] + [r for r in srt[-a.outliers:] if r not in srt[:a.outliers]]
        outl = '; '.join(f"{r['name']} {r['ratio']:.2f} ({r['log_dps']:.0f}/{(r['log_dps'] / r['ratio'] if r['ratio'] else 0):.0f})" for r in picks)
        owner = sum(r.get('compared_to') == 'owner' for r in rs)
        tag = f' (vs owner, no pets: {owner})' if owner else ''
        out.append(f"| {cls} {spec}{tag} | {len(rs)} | {med:.3f} | {q1:.2f}-{q3:.2f} | {lmed:.3f} | {lq1:.2f}-{lq3:.2f} | "
                   f"{statistics.median(r['log_dps'] for r in rs):.0f} | {statistics.median(r['sim_preset_buffs']['dps'] - (r['sim_preset_buffs'].get('pet_dps', 0) if r.get('compared_to') == 'owner' else 0) for r in rs):.0f} | {presets} | {outl} |")

    # What fell back, so a gap can be read against it.
    fb = defaultdict(int)
    missing = defaultdict(int)
    for r in ok:
        for f in r.get('fallbacks') or []:
            fb[f.split(':')[0].split(' (')[0]] += 1
        for m in r.get('missing_items') or []:
            missing[m.split(' ')[0]] += 1
    out += ['', '## Fallbacks', '', '| what | players |', '|---|---|']
    out += [f'| {k} | {v} |' for k, v in sorted(fb.items(), key=lambda kv: -kv[1])]
    if missing:
        out += ['', '## Items not in the sim\'s database', '',
                ', '.join(f'{k} ({v})' for k, v in sorted(missing.items(), key=lambda kv: -kv[1]))]
    if failed:
        out += ['', '## Failed', ''] + [f"- {r['name']} {r['class']} {r['spec']}: {r.get('error')}" for r in failed]
    open(a.out, 'w').write('\n'.join(out) + '\n')
    print(f'wrote {a.out}: {len(by)} specs, {len(ok)} players')


if __name__ == '__main__':
    main()
