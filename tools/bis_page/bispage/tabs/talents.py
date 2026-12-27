"""The Talents tab: the class's three trees with the list's talent build filled in.

The trees are the sim UI's (ui/core/talents/trees/<class>.json): names, positions, ranks, spell ids and
the rank text. Each tree's header icon comes from the vendored client trees
(tools/forever_talents/client/<class>.json), in the same order. The build is the request's talentsString,
or the config's "string" when there is one.

Config (the spec's "talents" object): trees, client_trees, string, request (default the spec's request),
title (default "Talents · {spec_label} {level}"), note (the line under the trees).
"""
import json
import os
import re

from bispage import core

esc = core.esc
BG_URL = 'https://wow.zamimg.com/images/wow/talents/backgrounds/classic/'


def parse_build(s, trees):
    """Points per talent for each tree, from a talent string like "053303102-0550301-02".

    A tree's part lists each talent's points in tree order, and trailing zeros may be left off (an empty
    part is a tree with no points). Returns one list of ints per tree, each as long as that tree's talents."""
    parts = s.split('-')
    parts += [''] * (len(trees) - len(parts))
    out = []
    for tree, part in zip(trees, parts):
        n = len(tree['talents'])
        if len(part) > n or not re.fullmatch(r'\d*', part):
            raise ValueError(f'talent string part {part!r} does not fit the {tree["name"]} tree ({n} talents)')
        out.append([int(c) for c in part.ljust(n, '0')])
    return out


def rank_text(t, rank):
    """The talent's description at a rank (1-based), with its {0}, {1} placeholders filled in."""
    vals = t['ranks'][rank - 1]
    return re.sub(r'\{(\d+)\}', lambda m: f'{vals[int(m.group(1))]:g}', t['description'])


def talent_tip(t, p):
    mx = t['maxPoints']
    tip = f'<b>{esc(t["name"])}</b><br>Rank {p}/{mx}'
    if p:
        tip += f'<br><span class="q">{esc(rank_text(t, p))}</span>'
    if p < mx:
        tip += f'<br><br>{"Next rank" if p else "Rank 1"}:<br><span class="q">{esc(rank_text(t, p + 1))}</span>'
    if t.get('notSimulated'):
        tip += '<br><br><span class="dim">Not in the sim</span>'
    return tip


def talent_string(ctx, cfg):
    if cfg.get('string'):
        return cfg['string']
    req = json.load(open(ctx.path(cfg.get('request') or ctx.spec['request'])))
    return req['raid']['parties'][0]['players'][0]['talentsString']


def tree_bg(ctx, url):
    """The tree's background image, put into the icon cache as tbg_<file> (it isn't a zamimg icon)."""
    name = 'tbg_' + os.path.basename(url)
    ctx.fetch(url, os.path.join(ctx.shared, 'icons', name), binary=True)
    return f'icons/{name}'


def build(ctx, tab_cfg):
    cfg = {**ctx.spec.get('talents', {}), **{k: v for k, v in tab_cfg.items() if k not in ('id', 'label')}}
    cls = ctx.spec['class']
    trees = json.load(open(ctx.path(cfg.get('trees', f'ui/core/talents/trees/{cls}.json'))))
    client = json.load(open(ctx.path(cfg.get('client_trees', f'tools/forever_talents/client/{cls}.json'))))['trees']
    build_s = talent_string(ctx, cfg)
    points = parse_build(build_s, trees)
    tips, trees_html, counts = {}, [], []
    for tree, ctree, pts in zip(trees, client, points):
        counts.append(sum(pts))
        bg = tree_bg(ctx, tree.get('backgroundUrl') or f'{BG_URL}{ctree["bg"]}.jpg')
        rank_at, cells, arrows = {}, [], []
        for t, p in zip(tree['talents'], pts):
            r, col, mx = t['location']['rowIdx'], t['location']['colIdx'], t['maxPoints']
            rank_at[(r, col)] = p
            state = 'max' if p == mx else 'some' if p else 'none'
            key = f'tal:{t["fieldName"]}'
            tips[key] = talent_tip(t, p)
            spell = t['spellIds'][max(p, 1) - 1]
            cells.append(f'<a class="tc {state}" style="--r:{r};--c:{col}" data-tip="{key}" '
                         f'href="https://www.wowhead.com/forever/spell={spell}" target="_blank" rel="noopener" '
                         f'aria-label="{esc(t["name"])} {p}/{mx}"><img src="icons/{t["icon"]}.jpg" alt="" width="36" '
                         f'height="36" loading="lazy"><span class="trk">{p}/{mx}</span></a>')
        for t in tree['talents']:
            pre = t.get('prereqLocation')
            if pre:
                r, col = t['location']['rowIdx'], t['location']['colIdx']
                on = ' on' if rank_at[(r, col)] > 0 else ''
                arrows.append(f'<div class="ta{on}" style="--c:{col};--r1:{pre["rowIdx"]};--r2:{r}"></div>')
        trees_html.append(f'''<div class="tt-tree">
  <div class="tth"><img src="icons/{ctree["icon"]}.jpg" alt="" width="22" height="22"><span class="ttn">{esc(tree["name"])}</span><span class="ttp">{sum(pts)}</span></div>
  <div class="tgrid" style="background-image:linear-gradient(rgba(5,5,5,.55),rgba(5,5,5,.75)),url({bg})">{''.join(arrows)}{''.join(cells)}</div>
</div>''')
    title = cfg.get('title', 'Talents · {spec_label} {level}').format(
        spec_label=ctx.spec.get('spec_label', ''), level=ctx.list.get('level', 60))
    status = f'{" / ".join(map(str, counts))} · {sum(counts)} points · {build_s}'
    note = f'\n  <p class="bw-foot">{esc(cfg["note"])}</p>' if cfg.get('note') else ''
    html = f'''<section id="{tab_cfg['id']}" role="tabpanel" aria-labelledby="tab-{tab_cfg['id']}" hidden>
  <div class="bw">
    <div class="bw-bar"><span class="bw-title">{esc(title)}</span><span class="bw-status">{esc(status)}</span></div>
    <div class="ttrees">{''.join(trees_html)}</div>
  </div>{note}
</section>'''
    return {'html': html, 'css': CSS, 'tips': tips, 'ranks': {}}


CSS = '''/* talents */
.ttrees { display: flex; flex-wrap: wrap; justify-content: center; gap: 14px; padding: 12px; }
.tt-tree { --p: 54px; --s: 40px; width: calc(4 * var(--p) + 12px); }
.tth { display: flex; align-items: center; gap: 7px; padding: 0 2px 6px; }
.tth img { border: 1px solid var(--w-box); border-radius: 2px; }
.ttn { color: var(--w-gold); font-size: 14px; flex: 1; }
.ttp { font-size: 15px; font-variant-numeric: tabular-nums; color: var(--w-fg); }
.tgrid { position: relative; height: calc(7 * var(--p) + 6px); background-size: cover; background-position: center top; border: 1px solid var(--w-edge); border-radius: 4px; }
.tc { display: block; position: absolute; left: calc(6px + var(--c) * var(--p) + (var(--p) - var(--s)) / 2); top: calc(6px + var(--r) * var(--p) + (var(--p) - var(--s)) / 2 - 4px); width: var(--s); height: var(--s); box-sizing: border-box; border: 2px solid #3a3a3a; border-radius: 4px; background: #000; cursor: default; }
.tc img { display: block; width: 100%; height: 100%; border-radius: 2px; }
.tc.none img { filter: grayscale(1) brightness(.45); }
.tc.some { border-color: var(--w-good); box-shadow: 0 0 6px rgba(92,219,143,.35); }
.tc.max { border-color: var(--w-gold); box-shadow: 0 0 6px rgba(255,209,51,.35); }
.trk { position: absolute; right: -9px; bottom: -9px; min-width: 22px; padding: 0 3px; font-size: 10px; line-height: 13px; text-align: center; background: #050505; border: 1px solid #555; border-radius: 3px; color: var(--w-dim); font-variant-numeric: tabular-nums; }
.tc.some .trk { color: var(--w-good); border-color: rgba(92,219,143,.6); }
.tc.max .trk { color: var(--w-gold); border-color: rgba(255,209,51,.6); }
.tc:hover, .tc:focus-visible { outline: 2px solid var(--w-accent); outline-offset: 1px; }
.ta { position: absolute; width: 4px; left: calc(6px + var(--c) * var(--p) + var(--p) / 2 - 2px); top: calc(6px + var(--r1) * var(--p) + (var(--p) + var(--s)) / 2 - 2px); height: calc((var(--r2) - var(--r1)) * var(--p) - var(--s) - 4px); background: #555; }
.ta::after { content: ""; position: absolute; left: -4px; bottom: -7px; border: 6px solid transparent; border-top-color: #555; border-bottom: 0; }
.ta.on { background: var(--w-gold); } .ta.on::after { border-top-color: var(--w-gold); }
'''
