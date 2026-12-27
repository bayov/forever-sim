"""The BiS tab: BayovCore's BiS window (Modules/UpgradesBiSUI.lua). A paper doll of the BiS set with its
character sheet, and per slot the list ranked by the sim, with BayovCore's stat weight score and its two hit
views (under and over the hit cap), the slot's enchants, Situational BiS items and the near BiS sets.

Reads the list, its sets and effects files (ctx), the character sheet step (steps/struct.py) and the stat
weights (score.py). Config: the spec's "bis" object (see specs/enhancement_shaman.json).
"""
import json
import os

from bispage import bislist, score, sitbis
from bispage.bislist import esc

ASSETS = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), 'assets')


def asset(name):
    return open(os.path.join(ASSETS, name)).read()


class Tab:
    def __init__(self, ctx):
        self.ctx = ctx
        self.cfg = ctx.spec['bis']
        self.R = bislist.Rows(ctx)
        self.lst = ctx.list
        self.stats = ctx.step('struct')['stats']
        self.set_hit = self.stats.get(self.cfg.get('hit_stat', 'MeleeHit'), 0)
        self.SC = score.Scorer(ctx, self.set_hit)
        self.views = self.SC.views_list
        self.ranks = {}
        self.cells = {c['cell']: c for c in bislist.doll_cells(self.lst)}

    # ------------------------------------------------------------ tooltip rank blocks
    def scored_block(self, x, is_pick, sc, vw, i, view, sit=None):
        """The tooltip's rank rows in one hit view, as BayovCore's tooltip has them: the list's row with
        the view's rank and the score on that side of the cap, then the other side of the cap, on cooldown
        and each condition, each with its score."""
        R = self.R
        other = 'over' if view == 'under' else 'under'
        r = vw[view]['rank'][i]
        ro = vw[other]['rank'][i] if other in vw else r
        behind = R.pct(vw[view]['loss'][i] - vw[view]['ref'])
        if is_pick:
            main = 'BiS'
        elif behind >= 0.05:
            main = f'#{r} · {behind:.1f}% behind'
        elif behind <= -0.05:
            main = f'#{r} · {-behind:.1f}% over BiS'
        else:
            main = f'#{r}'
        s_main = sc[view] if sc else None
        tail = f' · {s_main:.1f}' if s_main is not None else ''
        rows = [f'<tr><td class="q">{esc(R.rank_label)}</td><th class="{"gold" if is_pick else ""}">{esc(main)}{tail}</th></tr>']
        if other in vw and sc and (sc['hit'] or (ro != r and not is_pick)):
            bits = ([f'#{ro}'] if ro != r and not is_pick else []) + [f'{sc[other]:.1f}']
            rows.append(f'<tr><td class="dim indent">{esc(self.SC.label(other))}</td><th class="dim">{" · ".join(bits)}</th></tr>')
        fx = sc and sc['fx']
        cd = x.get('cooldown')
        if cd or (fx and 'cooldown' in fx):
            bits = []
            if cd and cd.get('rank'):
                bits.append(f'#{cd["rank"]}')
            if cd:
                bits.append(f'{R.pct(cd["loss"]):.1f}% behind')
            if fx and 'cooldown' in fx:
                bits.append(f'{s_main - fx["points"] + fx["cooldown"]:.1f}')
            rows.append(f'<tr><td class="dim indent">on cooldown</td><th class="dim">{" · ".join(bits)}</th></tr>')
        conds = {c['label']: c for c in x.get('conditional') or []}
        for label in list(conds) + [lb for lb in (fx['conditional'] if fx else {}) if lb not in conds]:
            c = conds.get(label)
            word = bislist.cond_word(c) if c else None
            pts = fx['conditional'].get(label) if fx else None
            bits = ([word] if word else []) + ([f'{s_main - fx["points"] + pts:.1f}'] if pts is not None else [])
            rows.append(f'<tr><td class="dim indent">{esc(label)}</td><th class="{"gold" if word == "BiS" else "dim"}">{" · ".join(bits)}</th></tr>')
        st = f'<div class="tt-sit">{sitbis.tip_html(sit)}</div>' if sit else ''
        return '<div class="tt-rk"><table>' + ''.join(rows) + '</table>' + st + '</div>'

    def rank_key(self, key, view):
        """Rank keys carry the hit view ("p:head:1:under") when the spec has the hit toggle."""
        return f'{key}:{view}' if self.SC.hit_views else key

    # ------------------------------------------------------------ slot lists
    def scored_rows(self, slot, lst):
        """A slot's list with BayovCore's two rankings for hit and the stat weight score. Each row carries
        both views (.vu under the cap, .vo over it) and its ranks and scores, so the page's toggles
        reorder it without a rebuild."""
        R, SC, V = self.R, self.SC, self.views
        pk = bislist.picks_of(slot, lst)
        vw = SC.views(slot, lst, pk)
        rows = []
        for i, x in enumerate(lst):
            is_pick = x in pk
            key = f'p:{slot}:{i + 1}'
            sc = SC.score(x, slot)
            sit = R.sit_of(slot, x, is_pick)
            for view in V:
                self.ranks[self.rank_key(key, view)] = self.scored_block(x, is_pick, sc, vw, i, view, sit) + bislist.src_tip(x)
            rk = ''.join(f'<span class="v{v[0]}">#{vw[v]["rank"][i]}</span>' for v in V)
            right = ''.join(f'<span class="v{v[0]}">{bislist.dps_right(vw[v]["loss"][i] - vw[v]["ref"], is_pick, R.unit)}</span>' for v in V)
            if sc:
                two = len(V) > 1 and abs(sc['under'] - sc['over']) > 0.05
                scs = ''.join(f'<span class="v{v[0]}">{sc[v]:.1f}</span>' for v in V) if two else f'{sc["under"]:.1f}'
                hit = ' · ' + bislist.fmt_hit(sc['hit']) if sc['hit'] and SC.hit_views else ''
                sub = f'<span class="sub2 sc">Score {scs}{hit}</span>'
            else:
                sub = '<span class="sub2 sc">no score</span>'
            attrs = ' '.join(f'data-r{v[0]}="{vw[v]["rank"][i]}" data-s{v[0]}="{sc[v]:.2f}"' if sc else f'data-r{v[0]}="{vw[v]["rank"][i]}"' for v in V)
            dim = ' out' if x.get('avail') in ('out', 'skipped') else ''
            rows.append(f'''<div class="br{dim}{" pk" if is_pick else ""}" data-tip="{x["id"]}|{key}" {attrs}>
  <span class="rk">{rk}</span>{R.item_icon(x["id"])}
  <div class="nm"><div class="l1">{R.link(x)}{R.chips(x, is_pick, slot, sit)}</div><div class="l2">{R.src_line(x)}</div></div>
  <div class="rt">{right}{sub}</div>
</div>''')
        return ''.join(rows)

    def segs(self):
        SC, R = self.SC, self.R
        out = ''
        if SC.hit_views:
            worth = lambda h: h * SC.per / R.dps * 100
            out += (f'<div class="seg vseg" role="group" aria-label="Ranking for hit" data-ctl="hit">'
                    f'<button type="button" class="on" data-v="under" title="Ranked for {SC.label("under")}. 1% hit is worth {worth(SC.below):.1f}% {R.unit} here.">{esc(SC.label("under"))}</button>'
                    f'<button type="button" data-v="over" title="Ranked for {SC.label("over")}. Extra hit is worth {worth(SC.above):.1f}% {R.unit} here.">{esc(SC.label("over"))}</button></div>')
        out += ('<div class="seg vseg" role="group" aria-label="Sort" data-ctl="sort">'
                '<button type="button" class="on" data-v="sim" title="Sorted by the sim, best in the full BiS set.">Sim</button>'
                '<button type="button" data-v="score" title="Sorted by stat weights. Misses set bonuses and weapon speed.">Score</button></div>')
        return out

    def pane(self, slot, lst):
        R = self.R
        pk = bislist.picks_of(slot, lst)
        by_id = {c['id']: c for c in self.cells.values() if c.get('id')}
        notes = []
        for p in pk:
            en = (by_id.get(p['id']) or {}).get('enchantName')
            notes.append(f'<div class="pn">BiS: <span class="q{R.q(p["id"])}">{esc(p["name"])}</span>{" · " + esc(en.replace("Enchant ", "")) if en else ""}</div>')
        sits = [(x, R.sit_of(slot, x, x in pk)) for x in lst]
        sits = [(x, c) for x, c in sits if c]
        if sits:
            notes.append(f'<div class="pn"><span class="sitc">{sitbis.TAG}:</span> ' + ' · '.join(
                f'<span class="q{R.q(x["id"])}">{esc(x["name"])}</span> {sitbis.conds_text(c)}' for x, c in sits) + '</div>')
        el = self.lst['enchants'].get(slot)
        seg = ('<div class="seg" role="group" aria-label="List"><button type="button" class="on" data-view="items">Items</button>'
               '<button type="button" data-view="ench">Enchants</button></div>' if el else '')
        return f'''<div class="pane" data-slot="{slot}" hidden>
  <div class="ph"><h3>{self.cfg["slot_names"].get(slot, slot)}</h3><div class="ctl">{self.segs()}{seg}</div></div>
  {''.join(notes)}
  <div class="blist" data-view="items">{self.scored_rows(slot, lst)}</div>
  {f'<div class="blist" data-view="ench" hidden>{R.ench_rows(slot, el)}</div>' if el else ''}
</div>'''

    # ------------------------------------------------------------ paper doll
    def cell(self, name):
        R = self.R
        c = self.cells[name]
        label = self.cfg['cell_names'].get(name, self.cfg['slot_names'].get(c['slot'], c['slot']))
        if not c.get('id'):
            note = (self.cfg.get('empty_notes') or {}).get(name, '')
            return (f'<button type="button" class="cell empty" data-slot="{c["slot"]}"><span class="frame"></span><span class="ct">'
                    f'<span class="cn dim">{label}</span><span class="cnote dim">{esc(note)}</span></span></button>')
        en = c.get('enchantName')
        note = esc(en.replace('Enchant ', '')) if en else '<span class="dim">No enchant</span>'
        return (f'<button type="button" class="cell" data-slot="{c["slot"]}" data-tip="{c["id"]}"><span class="frame">{R.item_icon(c["id"], 34)}</span>'
                f'<span class="ct"><span class="cn q{R.q(c["id"])}">{esc(c["name"])}</span><span class="cnote">{note}</span></span></button>')

    def sheet(self):
        out = []
        for row in self.cfg['sheet']:
            key, label, dec = row[:3]
            suffix = row[3] if len(row) > 3 else ''
            out.append(f'<div class="ss"><span>{esc(label)}</span><b>{self.stats.get(key, 0):.{dec}f}{suffix}</b></div>')
        return ''.join(out)

    # ------------------------------------------------------------ near BiS sets
    def set_data(self):
        """The sets the BiS tags open, as compact JSON the page's script draws the popover from (bis_sets.js).
        Only sets that are some item's best set go in, with the item names, qualities and icons they need.
        Drawing 106 sets as HTML made the page 465 KB bigger, the JSON is about 30 KB."""
        R, S = self.R, self.ctx.sets
        names = {x['id']: x['name'] for v in self.lst['slots'].values() for x in v}
        used = sorted(set(R.best_set.values()))
        its, sets = {}, {}
        for i in used:
            s = S['sets'][i]
            for slot in s['items']:
                for iid in bislist.set_ids(s, slot):
                    it = self.ctx.item(iid)
                    R.item_tip(iid)
                    its[iid] = [names.get(iid) or it['name'] or str(iid), it['q'], R.ico(it['icon'])]
            lp = s.get('loss_pct', s['loss'] / S['top_dps'] * 100)
            sets[i] = {'dps': round(s['dps'], 1), 'loss': round(s['loss'], 2), 'pct': round(lp, 3), 'hit': s.get('hit'), 'items': s['items']}
        d = {'n': len(S['sets']), 'top': S['sets'][0]['items'], 'slots': self.cfg['set_slots'], 'items': its, 'sets': sets}
        return json.dumps(d, separators=(',', ':'), ensure_ascii=False).replace('</', '<\\/')

    # ------------------------------------------------------------ the section
    def status(self):
        ctx, R = self.ctx, self.R
        n = sum(1 for c in self.cells.values() if c.get('id'))
        race = self.lst.get('race') or (ctx.spec.get('race') or '').replace('Race', '')
        bits = [f'{n}/{n} slots', f'{R.dps:.1f} {R.unit}', race, ' + '.join(ctx.spec.get('professions') or [])]
        if self.SC.hit_views:
            bits.insert(0, f'{self.set_hit:.1f}% hit')
        if ctx.sets:
            bits.append(f'{len(ctx.sets["sets"])} BiS sets within {ctx.sets.get("threshold_pct", 0.5):g}%')
        return ' · '.join(b for b in bits if b)

    def foot(self):
        ctx, cfg = self.ctx, self.cfg
        t = (f"Click a slot for its ranked list. {self.R.unit} is behind the BiS pick, on the list's score "
             f"({bislist.secs(ctx.dur)}, uses valued on a {bislist.secs(ctx.use_dur)} fight). Hover a row for its tooltip and condition ranks."
             f"<br>Score is the item's value in {esc(cfg['score_unit'])} by the {esc(self.lst['name'])} stat weights, with its procs and use.")
        if ctx.sets:
            t += (f"<br>BiS marks every item of a set within {ctx.sets.get('threshold_pct', 0.5):g}% of the top set. "
                  "Click the tag for the best set with that item.")
        return t

    def html(self):
        cfg, doll = self.cfg, self.cfg['doll']
        panes = ''.join(self.pane(slot, lst) for slot, lst in self.lst['slots'].items() if lst)
        sets_l = ''.join(f'<div>{esc(x)}</div>' for x in self.set_bonuses())
        sets_html = ''
        if self.ctx.sets:
            sets_html = ('<script type="application/json" id="bis-sets">' + self.set_data() + '</script>'
                         + '<script>' + asset('bis_sets.js') + '</script>')
        hit = ' data-hit="under"' if self.SC.hit_views else ''
        return f'''<section id="bis" role="tabpanel" aria-labelledby="tab-bis">
  <div class="bw"{hit}>
    <div class="bw-bar"><span class="bw-title">BiS · {esc(self.R.rank_label)}</span><span class="bw-status">{self.status()}</span></div>
    <div class="bw-body">
      <div class="doll">
        <div class="dcol">{''.join(self.cell(s) for s in doll['left'])}</div>
        <div class="dmid"><div class="sheet-h">Character sheet</div>{self.sheet()}<div class="sets-h">Sets</div><div class="sets-l">{sets_l}</div></div>
        <div class="dcol">{''.join(self.cell(s) for s in doll['right'])}</div>
        <div class="dweap">{''.join(self.cell(s) for s in doll['weapons'])}</div>
      </div>
      <div class="panes">{panes}</div>
    </div>
  </div>
  <p class="bw-foot">{self.foot()}</p>
  {sets_html}
</section>'''

    def set_bonuses(self):
        """The doll's Sets list. The old bis_struct.py never filled it (setBonuses was always empty), so the
        live page shows the heading alone. Kept empty until we decide what it should list."""
        return []


def build(ctx, tab_cfg):
    t = Tab(ctx)
    page = t.html()
    css = sitbis.CSS + '#tt .tt-sit { margin-top: 4px; }\n' + (asset('bis_sets.css') if ctx.sets else '')
    return {'html': page, 'css': css, 'tips': t.R.tips, 'ranks': t.ranks}
