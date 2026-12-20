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
    for key in ('ratio', 'ratio_active', 'ratio_log_buffs', 'ratio_coverage'):
        m, iqr = med_iqr(r.get(key) for r in rs)
        cells += [m, iqr]
    return cells


def talent_names():
    names = set()
    for f in glob.glob(os.path.join(os.path.dirname(__file__), '../../ui/core/talents/trees/*.json')):
        for tree in json.load(open(f)):
            names |= {t['name'].lower() for t in tree['talents']}
    return names


def med(xs, fmt='{:.2f}'):
    xs = [x for x in xs if x]
    return fmt.format(statistics.median(xs)) if xs else '-'


def swing_section(ok):
    """Windfury Totem from the log's strikes, and the swing uptime against the log-buffs sim."""
    phys = [r for r in ok if r.get('log_swings')]
    if not phys:
        return []
    out = ['', '## Windfury Totem and swing uptime (physical specs, log-buffs sim)', '',
           'From each player\'s DamageDone table by ability. "WF" = the player has Windfury Totem strikes; '
           'the log-buffs sim then has Windfury, Strength of Earth and Grace of Air on, and all three off '
           'without (Forever\'s log writes no aura for them). Uptime = the log\'s swing slots (white swings, '
           'all outcomes, plus Heroic Strike, Cleave, Maul and Raptor Strike) over the log-buffs sim\'s, '
           'Windfury Totem\'s strikes left out on both sides (players with 10 or more swing slots); "white" is '
           'the white swings alone. Auto Shot: a hunter\'s Auto Shots over the sim\'s. WF/hit: Windfury Totem strikes per landed hit that '
           'rolls it (main hand white swings and main hand specials, Execute twice; the log\'s off hand share of its Melee from the sim\'s '
           'swings per slot), log and sim, players with WF only. WF uptime: the log\'s strikes over 20% of those hits, capped at 1; the '
           'log-buffs sim is weighed between Windfury on and off by it. Grace of Air is on only in kills with two or more shamans.', '',
           '| Spec | n 95+ / 90+ | WF share 95+ | ratio log buffs 95+ | with WF | without WF | uptime 95+ | uptime 90+ '
           '| white 95+ | Auto Shot 95+ | Auto Shot 90+ | WF/hit log | WF/hit sim | WF uptime |',
           '|---|---|---|---|---|---|---|---|---|---|---|---|---|---|']
    by = defaultdict(list)
    for r in phys:
        by[spec_name(r)].append(r)
    for spec, rs in sorted(by.items(), key=lambda kv: -len(kv[1])):
        top = [r for r in rs if (r.get('parse_pct') or 0) >= 95]
        hunter = rs[0]['class'] == 'Hunter'

        def melee(rs, key='melee_uptime'):
            # A hunter who swung fewer than 10 times (the sim's may melee weave) has no melee uptime.
            return med(r.get(key) for r in rs if sum((r['log_swings'][k] for k in ('melee', 'next_swing'))) >= 10)
        wf = [r for r in top if r.get('wf_totem')]
        nowf = [r for r in top if r.get('wf_totem') is False]
        wfall = [r for r in rs if r.get('wf_totem')]
        share = f'{len(wf)}/{len(top)}' if top else '-'
        out.append(f'| {spec} | {len(top)} / {len(rs)} | {share} | {med(r["ratio_log_buffs"] for r in top)} '
                   f'| {med(r["ratio_log_buffs"] for r in wf)} ({len(wf)}) | {med(r["ratio_log_buffs"] for r in nowf)} ({len(nowf)}) '
                   f'| {melee(top)} | {melee(rs)} | {melee(top, "white_swing_ratio")} '
                   f'| {med(r.get("ranged_uptime") for r in top) if hunter else "-"} | {med(r.get("ranged_uptime") for r in rs) if hunter else "-"} '
                   f'| {med((r.get("log_wf_per_hit") for r in wfall), "{:.3f}")} | {med((r.get("sim_wf_per_hit") for r in wfall), "{:.3f}")} '
                   f'| {med((r.get("wf_uptime") for r in wfall), "{:.2f}")} |')
    return out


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

    ratio_hdr = 'ratio kill | IQR | ratio active | IQR | ratio log buffs | IQR | ratio at coverage | IQR'
    out = ['# Ancient of Decay: Warcraft Logs players against the sim on their own gear', '',
           f'{len(ok)} players simmed ({len(failed)} failed). Ratio = log DPS / sim DPS on the player\'s gear, '
           'with the DPS Report\'s raid buffs and consumables. "Kill" is the log\'s DPS over the kill, '
           '"active" over the player\'s active time, "log buffs" against the sim with the buffs and '
           'consumables the player had at the pull (or up half the kill) and the debuffs the boss had. '
           '"(vs owner)": the log has no pet damage, so the sim\'s pets are left out. '
           '"At coverage" is the log-buffs ratio at the player\'s time on the boss (coverage.py): a melee '
           'spec\'s sim spends the same share out of melee range, a caster\'s or hunter\'s ratio is divided '
           'by its coverage. The sims have no raid damage (Ancient of Decay hits no DPS warrior), and '
           'Windfury Totem is weighed by its uptime in the log.', '']

    # The per-spec table at 95+.
    hi = [r for r in ok if (r.get('parse_pct') or 0) >= 95]
    by95 = defaultdict(list)
    for r in hi:
        by95[spec_name(r)].append(r)
    out += [f'## Per spec, parses 95+ ({len(hi)} players)', '',
            'Medians. Coverage: the share of the kill on the boss. WF uptime: Windfury Totem\'s strikes over 20% of '
            'the landed main hand hits that roll it, among the physical players with any strike (n with WF).', '',
            '| Spec | n | ratio | ratio log buffs | coverage | ratio at coverage | WF uptime (n) | presets |',
            '|---|---|---|---|---|---|---|---|']
    for spec, rs in sorted(by95.items(), key=lambda kv: -len(kv[1])):
        wf = [r['wf_uptime'] for r in rs if r.get('wf_uptime')]
        out.append(f"| {spec} | {len(rs)} | {med((r['ratio'] for r in rs), '{:.3f}')} | {med((r['ratio_log_buffs'] for r in rs), '{:.3f}')} "
                   f"| {med((r.get('coverage') for r in rs), '{:.3f}')} | {med((r.get('ratio_coverage') for r in rs), '{:.3f}')} "
                   f"| {med(wf, '{:.2f}')} ({len(wf)}) | {', '.join(sorted({r['preset'] for r in rs}))} |")
    out += ['']

    # Headline: top parses only.
    top = [r for r in ok if (r.get('parse_pct') or 0) >= a.min_parse]
    by = defaultdict(list)
    for r in top:
        by[spec_name(r)].append(r)
    all_n = Counter(spec_name(r) for r in ok)
    out += [f'## Parses {a.min_parse:g}+ ({len(top)} players)', '',
            f'| Spec | n ({a.min_parse:g}+ / all) | {ratio_hdr} | median log DPS | median sim DPS | presets | outliers |',
            '|---|---|---|---|---|---|---|---|---|---|---|---|---|---|']
    for spec, rs in sorted(by.items(), key=lambda kv: -len(kv[1])):
        srt = sorted(rs, key=lambda r: r['ratio'])
        picks = srt[:a.outliers] + [r for r in srt[-a.outliers:] if r not in srt[:a.outliers]]
        outl = '; '.join(f"{r['name']} {r['ratio']:.2f} (p{r.get('parse_pct')})" for r in picks)
        out.append(f"| {spec} | {len(rs)} / {all_n[spec]} | " + ' | '.join(ratio_cells(rs)) +
                   f" | {statistics.median(r['log_dps'] for r in rs):.0f} | {statistics.median(sim_dps(r) for r in rs):.0f}"
                   f" | {', '.join(sorted({r['preset'] for r in rs}))} | {outl} |")

    # Brackets overall.
    out += ['', '## By parse bracket, all specs', '', f'| Parse | n | {ratio_hdr} |', '|---|---|---|---|---|---|---|---|---|---|']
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

    out += swing_section(ok)

    # The log's talents the sim's tree doesn't have, by class, and the talents a preset lacks.
    um, um_names = Counter(), defaultdict(Counter)
    for r in ok:
        for t in r.get('unmapped_talents') or []:
            um[r['class']] += 1
            um_names[r['class']][t] += 1
    out += ['', '## Log talents not in the sim\'s tree', '']
    if um:
        out += ['| Class | entries | talents |', '|---|---|---|']
        out += [f"| {c} | {n} | {', '.join(f'{k} ({v})' for k, v in um_names[c].most_common())} |" for c, n in um.most_common()]
    else:
        out += ['None: every talent in the logs maps onto the sim\'s tree.']
    lack = defaultdict(Counter)
    for r in ok:
        for f in r.get('fallbacks') or []:
            if f.startswith('rotation: '):
                preset, _, names = f[len('rotation: '):].partition("'s talents lack the log's ")
                for n in names.split(', '):
                    lack[(spec_name(r), preset)][n] += 1
    if lack:
        out += ['', '## Ability talents the log has and the picked preset lacks', '',
                'The preset\'s rotation can\'t use them. Players per spec and preset.', '',
                '| Spec | preset | talents (players) |', '|---|---|---|']
        out += [f"| {s} | {p} | {', '.join(f'{k} ({v})' for k, v in c.most_common())} |" for (s, p), c in sorted(lack.items())]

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
