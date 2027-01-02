"""The BiS tab: BayovCore's BiS window (Modules/UpgradesBiSUI.lua). A paper doll of the BiS set with its
character sheet, and per slot the list ranked by the sim, with BayovCore's stat weight score and its cap
views (under and over the hit cap, and under and over the expertise cap when the weights have one, each with
its own toggle), the slot's enchants, Situational BiS items and the near BiS sets.

Like BayovCore, it also compares each row with the user's own gear (mygear.py): Worn, Bags and Bank badges,
a "Wearing:" line per worn item, the gain over what is worn, notes under each paper doll slot and the
gear's status line. The gains follow the hit toggle, like the rest of the tab (mygear.py says why). The "My gear | BiS" toggle in the window bar switches the rows' numbers, the doll's notes
and the status between that and the BiS pick. My gear is the default, as in game.

Reads the list, its sets and effects files (ctx), the character sheet step (steps/struct.py), the stat
weights (score.py), and for the user's gear the player export and the bulk step's swap sims (Plan's).
Config: the spec's "bis" object (see specs/enhancement_shaman.json).
"""
import json
import os

from bispage import bislist, mygear, score, sitbis, swapsim, tankparts
from bispage.bislist import esc, per_view, vcode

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
        self.SC = score.scorer(ctx, self.set_hit)
        self.views = self.SC.views_list
        self.ranks = {}
        self.cells = {c['cell']: c for c in bislist.doll_cells(self.lst)}
        self.G = mygear.MyGear(ctx, self.SC, ctx.step('bulk')) if ctx.spec.get('player') and ctx.spec.get('plan') else None
        self.vws = {}
        self.places = {}
        self.mine = {}
        self.parts = tankparts.load(ctx)

    # ------------------------------------------------------------ tooltip rank blocks
    def by_sort(self, f):
        """f(kind) for each place kind ('sim', 'bis', 'mine'), in the spans of the sort and the baseline
        it shows in (bislist.by_sort). 'mine' only with the user's gear."""
        return bislist.by_sort(f('sim'), f('bis'), f('mine') if self.G else None)

    def scored_block(self, x, is_pick, sc, vw, pl, i, view, sit=None):
        """The tooltip's rank rows in one cap view, as BayovCore's tooltip has them: the list's row with
        the view's rank and the score on that side of the caps, then the other side of each cap (the item's
        own capped stats, or one where its rank moves), on cooldown and each condition, each with its
        score. The ranks are the row's place in the sort the page shows (pl: self.places of the slot)."""
        R = self.R
        behind = vw[view]['loss'][i] - vw[view]['ref']

        def main(kind):
            r = pl[view][kind][i]
            if is_pick:
                return 'BiS'
            if behind >= 0.05:
                return f'#{r} · {behind:.1f} {R.unit} behind'
            if behind <= -0.05:
                return f'#{r} · {-behind:.1f} {R.unit} over BiS'
            return f'#{r}'
        s_main = sc[view] if sc else None
        tail = f' · {s_main:.1f}' if s_main is not None else ''
        rows = [f'<tr><td class="q">{esc(R.rank_label)}</td><th class="{"gold" if is_pick else ""}">{self.by_sort(main)}{tail}</th></tr>']
        rows += tankparts.tip_rows(self.parts, x)
        for stat in self.SC.caps:
            other = score.flip(view, stat)
            if other not in vw or not sc:
                continue
            kinds = ('sim', 'bis', 'mine') if self.G else ('sim', 'bis')
            moves = {k: pl[other][k][i] != pl[view][k][i] and not is_pick for k in kinds}
            if sc['hit' if stat == 'Hit' else 'exp'] or any(moves.values()):
                def bits(kind, other=other):
                    return ' · '.join(([f'#{pl[other][kind][i]}'] if moves.get(kind) else []) + [f'{sc[other]:.1f}'])
                rows.append(f'<tr><td class="dim indent">{esc(self.SC.side_label(stat, other))}</td><th class="dim">{self.by_sort(bits)}</th></tr>')
        fx = sc and sc['fx']
        cd = x.get('cooldown')
        if cd or (fx and 'cooldown' in fx):
            bits = []
            if cd and cd.get('rank'):
                bits.append(f'#{cd["rank"]}')
            if cd:
                bits.append(f'{cd["loss"]:.1f} {R.unit} behind')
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

    def mine_tip(self, g, view):
        """BayovCore's first tooltip line (Worn, In your bags, In your bank) and the gain over what we
        wear in one cap view, by score and by the swap sim in our gear."""
        if not g:
            return ''
        out = ''
        if g['have']:
            out += f'<div class="tt-have {"good" if g["have"] == "worn" else "hv"}">{mygear.HAVE_WORDS[g["have"]]}</div>'
        if not g['base'] and (g['gain'] is not None or g['sim'] is not None):
            bits = ([f'Score {mygear.delta_text(g["gain"][view], self.R.unit)}'] if g['gain'] is not None else []) + (
                [f'Sim {bislist.dps_text(-g["sim"][view], self.R.unit)}'] if g['sim'] is not None else ['not simmed'])
            out += (f'<div class="tt-rk"><table><tr><td class="q">Over {esc(self.G.worn_name(g["vs"]))}</td>'
                    f'<th>{" · ".join(bits)}</th></tr></table></div>')
        return out

    def rank_key(self, key, view):
        """Rank keys carry the cap view ("p:head:1:under" or "p:head:1:uo") when the spec has the hit
        toggle."""
        return f'{key}:{view}' if self.SC.hit_views else key

    # ------------------------------------------------------------ slot lists
    def scored_rows(self, slot, lst):
        """A slot's list with BayovCore's rankings for the caps and the stat weight score. Each row carries
        every view (.vu under the hit cap, .vo over it, or .vuu to .voo with expertise) and its ranks and
        scores, so the page's toggles
        reorder it without a rebuild. Its right column has the DPS delta and the Score, and the one the
        Sort toggle sorts by is the big number (bislist.sort_right). The item's hit is in its tooltip."""
        R, SC, V = self.R, self.SC, self.views
        pk = bislist.picks_of(slot, lst)
        vw = SC.views(slot, lst, pk)
        self.vws[slot] = vw
        scs = [SC.score(x, slot) for x in lst]
        gs = [self.G.entry(slot, x) if self.G else None for x in lst]
        pl = self.places[slot] = self.slot_places(vw, scs, gs)
        rows = []
        for i, x in enumerate(lst):
            is_pick = x in pk
            key = f'p:{slot}:{i + 1}'
            sc = scs[i]
            sit = R.sit_of(slot, x, is_pick)
            for view in V:
                self.ranks[self.rank_key(key, view)] = self.scored_block(x, is_pick, sc, vw, pl, i, view, sit) + bislist.src_tip(x)
            rk = per_view(V, lambda v: self.by_sort(lambda kind: f'#{pl[v][kind][i]}'))
            dls = {v: vw[v]['loss'][i] - vw[v]['ref'] for v in V}
            right = bislist.sort_right(V, dls, sc, is_pick, R.unit)
            attrs = ' '.join(f'data-r{vcode(v)}="{pl[v]["sim"][i]}" data-c{vcode(v)}="{pl[v]["bis"][i]}"'
                             + (f' data-m{vcode(v)}="{pl[v]["mine"][i]}"' if self.G else '') for v in V)
            dim = ' out' if x.get('avail') in ('out', 'skipped') else ''
            g = gs[i]
            self.mine[(slot, x['id'])] = g
            if g:
                for view in V:
                    k = self.rank_key(key, view)
                    self.ranks[k] = self.mine_tip(g, view) + self.ranks[k]
                right = (f'<span class="bb">{right}</span><span class="bm">'
                         f'{mine_right(g, sc, V, R.unit)}</span>')
            icon = R.item_icon(x["id"])
            if g and g['have']:
                icon = icon.replace('class="bi"', f'class="bi {"worn" if g["have"] == "worn" else "hv"}"', 1)
            rows.append(f'''<div class="br{dim}{" pk" if is_pick else ""}" data-tip="{x["id"]}|{key}" {attrs}>
  <span class="rk">{rk}</span>{icon}
  <div class="nm"><div class="l1">{R.link(x)}{R.chips(x, is_pick, slot, sit)}{have_chip(g)}</div><div class="l2">{R.src_line(x)}</div>{tankparts.line(self.parts, x)}</div>
  <div class="rt">{right}</div>
</div>''')
        return ''.join(rows)

    def slot_places(self, vw, scs, gs):
        """{view: {'sim', 'bis', 'mine'}}: each row's place in the slot's list for each sort, so the rank
        numbers follow the Sim | Score toggle (user, 2026-12-31). Sim is the list's rank in the cap view.
        Score is by the stat weight score (over the BiS pick), or with My gear by the gain over what we
        wear. What we wear counts as a gain of 0 there, so it sits among the rest. Rows with no score
        go after, in sim order. The page sorts the rows by these places too."""
        out = {}
        for v in self.views:
            sim = vw[v]['rank']
            out[v] = {'sim': sim, 'bis': bislist.sort_places([sc[v] if sc else None for sc in scs], sim)}
            if self.G:
                keys = [0.0 if g and g['base'] else g['gain'][v] if g and g['gain'] is not None else None
                        for g in gs]
                out[v]['mine'] = bislist.sort_places(keys, sim)
        return out

    def segs(self):
        """The slot pane's toggles: a thin one per capped stat (hit, then expertise when the run has its
        cap) and Sim | Score. Each cap option has its own tooltip."""
        SC = self.SC
        out = ''
        if SC.hit_views:
            for stat in SC.caps:
                ctl = 'hit' if stat == 'Hit' else 'exp'
                name = score.CAP_STATS[stat][1]
                vals = ('under', 'over') if len(SC.caps) == 1 else ('u', 'o')
                btns = ''
                for side, v in zip(('under', 'over'), vals):
                    self.R.tips[f'b:{ctl}:{side}'] = self.cap_tip(stat, side)
                    on = ' class="on"' if side == 'under' else ''
                    btns += (f'<button type="button"{on} data-v="{v}" '
                             f'data-tip="b:{ctl}:{side}">{esc(SC.label(stat, side))}</button>')
                out += f'<div class="seg vseg cseg" role="group" aria-label="{name} cap" data-ctl="{ctl}">{btns}</div>'
        out += ('<div class="seg vseg" role="group" aria-label="Sort" data-ctl="sort">'
                '<button type="button" class="on" data-v="sim" title="Sorted by the sim, best in the full BiS set.">Sim</button>'
                '<button type="button" data-v="score" title="Sorted by stat weights. Misses set bonuses and weapon speed.">Score</button></div>')
        return out

    def cap_tip(self, stat, side):
        """A cap option's tooltip: which side of the cap it ranks for, and what 1% of the stat is worth
        there. The expertise one adds the combat logs' doubt about its cap."""
        SC, R = self.SC, self.R
        name = score.CAP_STATS[stat][1]
        word = 'hit' if stat == 'Hit' else name
        cap = ('%.2f' % SC.caps[stat]['cap']).rstrip('0').rstrip('.')
        what = (f"Ranks items as if you're at the {cap}% {word} cap." if side == 'over'
                else f"Ranks items as if you're under the {cap}% {word} cap.")
        w = SC.worth(stat, side)
        if side == 'over' and w < 0.05:
            why = f'{name} past the cap adds no {R.unit}.'
        else:
            why = f'1% {word} is worth {w:.1f} {R.unit} here.'
        tip = f'<b>{esc(SC.label(stat, side))}</b><br>{esc(what)}<br>{esc(why)}'
        if stat == 'Expertise':
            tip += f'<br><span class="dim">{esc(score.EXP_NOTE)}</span>'
        return tip

    def wearing_lines(self, slot, lst):
        """BayovCore's wearingLines: "Wearing: <item> · #17 · 2.0% behind" for each worn item of the slot
        ("Your best:" for the two best trinkets we own), "not listed" for one the list doesn't have, and "Nothing worn"."""
        if not self.G:
            return []
        vw, pl, pk, out = self.vws[slot], self.places[slot], bislist.picks_of(slot, lst), []
        idx = {x['id']: i for i, x in enumerate(lst)}
        label = 'Your best' if slot == 'trinket' else 'Wearing'
        for iid in self.G.worn_ids(slot):
            i = idx.get(iid)
            if i is None:
                where = 'not listed'
            else:
                where = per_view(self.views, lambda v: self.by_sort(lambda kind: esc(bislist.rank_text(
                    pl[v][kind][i], vw[v]['loss'][i] - vw[v]['ref'], lst[i] in pk, self.R.unit))), same=True)
                if lst[i] in pk:
                    where = f'<span class="gold">{where}</span>'
            out.append(f'<div class="pn">{label}: <span class="q{self.R.q(iid)}">{esc(self.G.worn_name(iid))}</span> · {where}</div>')
        return out or ['<div class="pn">Nothing worn</div>']

    def pane(self, slot, lst):
        R = self.R
        rows = self.scored_rows(slot, lst)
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
        notes += self.wearing_lines(slot, lst)
        el = self.lst['enchants'].get(slot)
        worn = self.worn_enchants(slot)
        seg = ('<div class="seg" role="group" aria-label="List"><button type="button" class="on" data-view="items">Items</button>'
               '<button type="button" data-view="ench">Enchants</button></div>' if el else '')
        return f'''<div class="pane" data-slot="{slot}" hidden>
  <div class="ph"><h3>{self.cfg["slot_names"].get(slot, slot)}</h3><div class="ctl">{self.segs()}{seg}</div></div>
  {''.join(notes)}
  <div class="blist" data-view="items">{rows}</div>
  {f'<div class="blist" data-view="ench" hidden>{self.ench_wearing(el, worn)}{R.ench_rows(slot, el, score=self.SC.enchant_score, worn=worn, views=self.views)}</div>' if el else ''}
</div>'''

    def worn_enchants(self, slot):
        """The enchant IDs on what we wear in the slot (two for rings), as the sim has them. One the gear export
        only names in its notes (mygear.noted_enchants) has the game's ID when the list doesn't rank it."""
        if not self.G:
            return []
        sim_id = {x.get('game') or x['id']: x['id'] for x in self.lst['enchants'].get(slot) or []}
        out = []
        for i, iid in self.G.worn_in(slot):
            noted = self.G.noted.get(self.G.worn_name(iid)) if iid else None
            e = self.G.worn[i].get('enchant') or (noted and sim_id.get(noted[0], noted[0]))
            if e:
                out.append(e)
        return out

    def ench_wearing(self, el, worn):
        """BayovCore's line over its Enchants pane, for an enchant we wear that the list doesn't rank
        ("Wearing: Minor Speed · not ranked"), or that we wear none. A ranked one has its Worn badge."""
        if not self.G:
            return ''
        ranked = {x['id'] for x in el}
        names = {**dict(self.G.noted.values()), **{e['effectId']: e['name'] for es in self.SC.enchants.values() for e in es}}
        out = [f'<div class="pn">Wearing: {esc(names.get(e, f"enchant {e}").replace("Enchant ", ""))} · not ranked</div>'
               for e in worn if e not in ranked]
        if not worn:
            out.append('<div class="pn">Wearing: <span class="dim">No enchant</span></div>')
        return ''.join(out)

    # ------------------------------------------------------------ paper doll
    def cell_notes(self, slot):
        """BayovCore's cellNotes for a slot's doll cells, one per pick: a tick and "Worn" when we wear
        the pick ("Owned" for a best trinket that is in the bags), "Equip #N" for the best upgrade in our bags or bank, or else where the item we wear
        ranks ("#17", "Not listed", "Empty") and the best gain we could still get. Each note is in both
        hit views (per_view), since the ranks and gains follow the toggle."""
        by_view = [self.cell_notes_in(slot, v) for v in self.views]
        out = []
        for k in range(len(by_view[0])):
            cls = by_view[0][k][0]
            out.append((cls, per_view(self.views, lambda v: by_view[self.views.index(v)][k][1], same=True)))
        return out

    def cell_notes_in(self, slot, view):
        lst = self.lst['slots'].get(slot) or []
        pk = bislist.picks_of(slot, lst)
        worn = self.G.worn_ids(slot)
        pick_ids = {p['id'] for p in pk}
        others = [i for i in worn if i not in pick_ids]
        # The notes show only with My gear, so the Score sort's places are the ones over our gear.
        pl = self.places[slot][view]

        def rank_at(i):
            return bislist.by_sort(f'#{pl["sim"][i]}', f'#{pl["mine"][i]}')
        idx = {x['id']: i for i, x in enumerate(lst)}
        gain = lambda g: (g.get('gain') or {}).get(view)
        gains = [(self.mine.get((slot, x['id'])) or {}, i) for i, x in enumerate(lst)]
        own = [(g, i) for g, i in gains if g.get('have') in ('bags', 'bank', 'owned') and (gain(g) or 0) >= mygear.MIN_GAIN
               and lst[i].get('avail') not in ('out', 'skipped') and slot != 'trinket']
        own.sort(key=lambda t: -gain(t[0]))
        equip = own[0] if own else None
        best = sorted((gain(g) for g, i in gains if not g.get('have') and (gain(g) or 0) >= mygear.MIN_GAIN
                       and lst[i].get('avail') not in ('out', 'skipped')), reverse=True)
        notes, oi = [], 0
        for p in pk:
            if p['id'] in worn:
                word = 'Worn' if self.G.have.get(p['id']) == 'worn' else 'Owned'
                notes.append(('worn', f'<span class="good">\u2713 {word}</span>'))
            elif equip:
                notes.append(('', f'<span class="hv">Equip {rank_at(equip[1])}</span>'))
                equip = None
            else:
                iid = others[oi] if oi < len(others) else None
                i = idx.get(iid)
                where = ('Empty' if not iid else 'Not listed' if i is None else 'BiS' if lst[i] in pk or lst[i].get('bis')
                         else rank_at(i))
                g = best[oi] if oi < len(best) else None
                oi += 1
                notes.append(('', where + (f' · <span class="good">{mygear.delta_text(g, self.R.unit)}</span>' if g else '')))
        return notes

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
        frame = ''
        if self.G:
            k = 1 if name in ('finger2', 'trinket2') else 0
            notes = self.cell_notes(c['slot'])
            if k < len(notes):
                note = f'<span class="bm">{notes[k][1]}</span><span class="bb">{note}</span>'
            have = self.G.have.get(c['id'])
            frame = ' worn' if have == 'worn' else ' hv' if have else ''
        return (f'<button type="button" class="cell" data-slot="{c["slot"]}" data-tip="{c["id"]}"><span class="frame{frame}">{R.item_icon(c["id"], 34)}</span>'
                f'<span class="ct"><span class="cn q{R.q(c["id"])}">{esc(c["name"])}</span><span class="cnote">{note}</span></span></button>')

    def sheet(self):
        out = tankparts.sheet(self.parts)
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
            sets[i] = {'dps': round(s['dps'], 1), 'loss': round(s['loss'], 2), 'hit': s.get('hit'), 'items': s['items']}
        d = {'n': len(S['sets']), 'top': S['sets'][0]['items'], 'slots': self.cfg['set_slots'], 'items': its, 'sets': sets}
        return json.dumps(d, separators=(',', ':'), ensure_ascii=False).replace('</', '<\\/')

    # ------------------------------------------------------------ the section
    def sets_within(self):
        """How far a near set may be behind the top one, in DPS: the file's threshold is a percent of the top set."""
        return f'{self.R.dps * self.ctx.sets.get("threshold_pct", 0.5) / 100:.1f} {self.R.unit}'

    def status(self):
        ctx, R = self.ctx, self.R
        n = sum(1 for c in self.cells.values() if c.get('id'))
        race = self.lst.get('race') or (ctx.spec.get('race') or '').replace('Race', '')
        bits = [f'{n}/{n} slots', f'{R.dps:.1f} {R.unit}', race, ' + '.join(ctx.spec.get('professions') or [])]
        if self.SC.hit_views:
            bits.insert(0, self.caps_now(self.set_hit, self.SC.E))
        if ctx.sets:
            bits.append(f'{len(ctx.sets["sets"])} BiS sets within {self.sets_within()}')
        out = ' · '.join(b for b in bits if b)
        if not self.G:
            return out
        return f'<span class="bb">{out}</span><span class="bm" data-tip="b:gear" tabindex="0">{self.mine_status()}</span>'

    def mine_status(self):
        """BayovCore's status line for our gear: "8.0% hit · 9/14 slots · +38.4 DPS to gain · 2 to equip",
        and the date of the gear export. What there is to gain and to equip follows the hit toggle. The hit
        is our hit now, which the sim gains start from."""
        G, lst = self.G, self.lst['slots']
        done = total = 0
        equip = {v: 0 for v in self.views}
        pieces = {v: [] for v in self.views}
        worn_sc = {v: {} for v in self.views}
        for slot, v in lst.items():
            pk = bislist.picks_of(slot, v)
            if not v or not pk:
                continue
            total += 1
            done += all(p['id'] in G.worn_ids(slot) for p in pk)
            for view in self.views:
                worn_sc[view][slot] = G.worn_scores(slot, view)
                n_own = 0
                for x in v:
                    g = self.mine.get((slot, x['id'])) or {}
                    if g.get('gain') is None or x.get('avail') in ('out', 'skipped'):
                        continue
                    if g.get('have') in ('bags', 'bank', 'owned'):
                        n_own += slot != 'trinket' and g['gain'][view] >= mygear.MIN_GAIN
                    elif not g.get('have'):
                        pieces[view].append({'slot': slot, 'gain': g['gain'][view], 'score': g['score'][view]})
                equip[view] += min(n_own, bislist.slot_count(slot))
        tot = {v: mygear.total_gain(pieces[v], worn_sc[v], G.per) for v in self.views}
        def gains(v):
            return ' · '.join(b for b in [f'<span class="good">{mygear.delta_text(tot[v], self.R.unit)} to gain</span>' if tot[v] > 0 else '',
                                          f'{equip[v]} to equip' if equip[v] else ''] if b)
        bits = [self.caps_now(G.H, G.E) if self.SC.hit_views else '', f'{done}/{total} slots',
                per_view(self.views, gains, same=True) if any(gains(v) for v in self.views) else '',
                f'gear {gear_day(G.date)}' if G.date else '']
        u, d = self.R.unit, self.ctx
        if self.SC.hit_views and G.E is not None:
            how = (f'All hit and Exp count on the side of the caps the toggles show. Sim swaps the item into your gear '
                   f'at your {G.H:.1f}% hit and {G.E:.1f}% Exp ({bislist.secs(d.dur)}, uses at {bislist.secs(d.use_dur)}).')
        elif self.SC.hit_views:
            how = (f'All hit counts on the side of the cap the Hit toggle shows. Sim swaps the item into your gear '
                   f'at your {G.H:.1f}% hit ({bislist.secs(d.dur)}, uses at {bislist.secs(d.use_dur)}).')
        else:
            how = (f'Score by the stat weights at your {G.H:.1f}% hit, Sim swaps the item into your gear '
                   f'({bislist.secs(d.dur)}, uses at {bislist.secs(d.use_dur)}).')
        tip = (f'<b>Your gear</b><br>Gains are over what you wear. {swapsim.TRINKET_NOTE} {how}'
               + (f'<br>Your gear sims {G.cur:.1f} {esc(u)}.' if G.cur else '')
               + f'<br><span class="dim">Gear: {esc(G.source_text())}'
               + (f'<br>Bags and bank: {esc(G.owned_date)}' if G.owned_date else '') + '</span>')
        self.R.tips['b:gear'] = tip
        return ' · '.join(b for b in bits if b)

    def caps_now(self, hit, exp):
        """"7.8% hit", and "· 4.1% Exp" when expertise has a cap."""
        return f'{hit:.1f}% hit' + (f' · {exp:.1f}% Exp' if 'Expertise' in self.SC.caps else '')

    def foot(self):
        ctx, cfg = self.ctx, self.cfg
        t = (f"Click a slot for its ranked list. {self.R.unit} is behind the BiS pick, on the list's score "
             f"({bislist.fight_text(ctx)}). Hover a row for its tooltip and condition ranks."
             f"<br>Score is the item's value in {esc(cfg['score_unit'])} by the {esc(self.lst['name'])} stat weights, {esc(cfg.get('score_with', 'with its procs and use'))}.")
        if self.G:
            t += ("<br>My gear shows each row's gain over what you wear, or for trinkets over the two best you own. "
                  f"Sim swaps the item into your gear for the top {ctx.spec['plan'].get('bulk_ranks', 8)} of each slot "
                  f"and the items you have. Score is the stat weight gain. Both follow the {'Hit and Exp toggles' if len(self.SC.caps) > 1 else 'Hit toggle'}.")
        if ctx.sets:
            t += (f"<br>BiS marks every item of a set within {self.sets_within()} of the top set. "
                  "Click the tag for the best set with that item.")
        return t

    def html(self):
        cfg, doll = self.cfg, self.cfg['doll']
        panes = ''.join(self.pane(slot, lst) for slot, lst in self.lst['slots'].items() if lst)
        sets_html = ''
        if self.ctx.sets:
            sets_html = ('<script type="application/json" id="bis-sets">' + self.set_data() + '</script>'
                         + '<script>' + asset('bis_sets.js') + '</script>')
        hit = f' data-hit="{vcode(self.views[0])}"' if self.SC.hit_views else ''
        hit += ' data-sort="sim"'
        base_seg = ''
        if self.G:
            hit += ' data-base="mine"'
            base_seg = ('<div class="seg bseg" role="group" aria-label="Compare with">'
                        '<button type="button" class="on" aria-pressed="true" data-v="mine" title="Gains over the gear you wear, as in BayovCore.">My gear</button>'
                        '<button type="button" aria-pressed="false" data-v="bis" title="Gains over the BiS pick.">BiS</button></div>')
        return f'''<section id="bis" role="tabpanel" aria-labelledby="tab-bis">
  <div class="bw"{hit}>
    <div class="bw-bar"><span class="bw-title">BiS · {esc(self.R.rank_label)}</span>{base_seg}<span class="bw-status">{self.status()}</span></div>
    <div class="bw-body">
      <div class="doll">
        <div class="dcol">{''.join(self.cell(s) for s in doll['left'])}</div>
        <div class="dmid"><div class="sheet-h">Character sheet</div>{self.sheet()}</div>
        <div class="dcol">{''.join(self.cell(s) for s in doll['right'])}</div>
        <div class="dweap">{''.join(self.cell(s) for s in doll['weapons'])}</div>
      </div>
      <div class="panes">{panes}</div>
    </div>
  </div>
  <p class="bw-foot">{self.foot()}</p>
  {sets_html}
</section>'''


# ---------------------------------------------------------------- the user's gear
def gear_day(date):
    """"Dec 11" from the export's "2026-12-11 19:12:37"."""
    import datetime
    d = datetime.datetime.strptime(date[:10], '%Y-%m-%d')
    return f'{d.strftime("%b")} {d.day}'


def have_chip(g):
    """BayovCore's badge after the name: Worn in green, Bags or Bank in blue."""
    if not g or not g.get('have'):
        return ''
    h = g['have']
    return f'<span class="ch ch-{"worn" if h == "worn" else "hv"}">{mygear.BADGES[h]}</span>'


def mine_right(g, sc, views, unit):
    """A row's right column over our gear, once for each sort and in each hit view. Sim: the swap sim's
    DPS gain in our gear big ("Not simmed" past the bulk step's ranks), the Score under it. Score:
    BayovCore's gain by the stat weights big ("+6.8 DPS"), the Score under it. An item in
    the gear we compare with has no gain, as a worn one in game."""
    sc_txt = f'Score {per_view(views, lambda v: f"{sc[v]:.1f}", same=True)}' if sc else 'no score'
    small = f'<span class="sub2 sc">{sc_txt}</span>'
    if g['base']:
        return f'<span class="bys"><b class="gain"></b>{small}</span><span class="byc"><b class="gain"></b>{small}</span>'
    if g['sim'] is None:
        sim = '<b class="gain dim">Not simmed</b>'
    else:
        sim = per_view(views, lambda v: bislist.dps_right(-g['sim'][v], False, unit), same=True)

    def score(v):
        p = g['gain'][v] if g['gain'] is not None else None
        cls = '' if p is None else ' good' if p >= mygear.MIN_GAIN else ' bad' if p <= -mygear.MIN_GAIN else ''
        return f'<b class="gain{cls}">{mygear.delta_text(p, unit) if p is not None else "No score"}</b>'
    return f'<span class="bys">{sim}{small}</span><span class="byc">{per_view(views, score, same=True)}{small}</span>'


MINE_CSS = """/* The user's gear (BayovCore: Worn in green, Bags and Bank in blue) and the My gear | BiS toggle */
.bw[data-base="mine"] .bb, .bw[data-base="bis"] .bm { display: none !important; }
.rt .bb, .rt .bm, .cnote .bb, .cnote .bm { display: contents; }
.bw .hv { color: var(--w-accent); }
.ch-worn { color: var(--w-good); background: rgba(92,219,143,.12); }
.ch-hv { color: var(--w-accent); background: rgba(77,184,255,.12); }
.bi.worn, .frame.worn { border-color: var(--w-good); }
.bi.hv, .frame.hv { border-color: var(--w-accent); }
.bseg { align-self: center; }
.bw-status .bm[data-tip] { cursor: help; }
#tt .tt-have { margin-top: 6px; }
#tt .tt-have.good { color: #5cdb8f; } #tt .tt-have.hv { color: #4db8ff; }
"""


def build(ctx, tab_cfg):
    t = Tab(ctx)
    page = t.html()
    css = sitbis.CSS + (tankparts.CSS if t.parts else '') + '#tt .tt-sit { margin-top: 4px; }\n' + (asset('bis_sets.css') if ctx.sets else '') + (MINE_CSS if t.G else '')
    return {'html': page, 'css': css, 'tips': t.R.tips, 'ranks': t.ranks}
