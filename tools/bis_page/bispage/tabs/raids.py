"""The Raids tab: every raid drop of the spec's raid list that the spec can use, ranked by what it adds to
the user's own gear. Moved from the Enhancement page's combo_page/raids.py.

The candidates come from raidcands.py: boss and trash loot, and the items a dropped token, quest item or
pattern turns into, each under the boss that drops the start item. The gains are the raids_sim step's
swap sims against the user's gear export (it also takes the bulk step's rows), at the list's fight
length and use valuation, like the BiS list and the Plan tab.
"""
import datetime
import re

from bispage import sitbis, swapsim
from bispage.core import esc
from bispage.tabs.plan import TAB_SLOTS

HAND = {1: 'Main hand', 2: 'One-hand', 4: 'Two-hand'}
# proto Profession, for the crafts in the db's item sources.
PROFESSIONS = {1: 'Alchemy', 2: 'Blacksmithing', 3: 'Enchanting', 4: 'Engineering', 8: 'Leatherworking', 11: 'Tailoring'}

CSS = '''#raids .bw-bar { align-items: center; }
#raids .pl-st { font-size: 12px; color: var(--w-dim); font-variant-numeric: tabular-nums; }
#raids .pl-note { font-size: 11px; color: var(--w-dim); padding: 5px 12px; border-bottom: 1px solid var(--w-edge); }
#raids .rd-h { display: flex; justify-content: space-between; align-items: baseline; gap: 8px; margin: 18px 0 6px; padding: 7px 10px; font-size: 12.5px; font-weight: 700; letter-spacing: .08em; text-transform: uppercase; color: #7ab8ff; background: rgba(90, 166, 255, .12); border-left: 3px solid #5aa6ff; border-radius: 3px; }
#raids .rd-h:first-child { margin-top: 6px; }
#raids .rd-sz { font-size: 11px; font-weight: 400; letter-spacing: 0; text-transform: none; color: var(--w-dim); margin-left: 4px; }
#raids .rd-best { font-size: 12px; font-weight: 400; letter-spacing: 0; font-variant-numeric: tabular-nums; }
#raids .rd-best.good, #raids .gain.good { color: var(--w-good); }
#raids .rd-best.bad { color: var(--w-sub); }
#raids .br.er { grid-template-columns: 28px minmax(0, 1fr) 64px; }
#raids .br.rd-low { opacity: .5; }
#raids .rd-ns { white-space: nowrap; }
''' + sitbis.CSS


# ---------------------------------------------------------------- pure helpers
def with_state(c, sim, base):
    """A candidate with its sim result: state 'sim' (gain, se, idx), 'worn' or 'nosim'."""
    r = sim.get(str(c['id'])) if c['insim'] else None
    c = dict(c)
    if r == 'worn':
        c['state'], c['gain'] = 'worn', 0.0
    elif r:
        c['state'], c['gain'], c['se'], c['idx'] = 'sim', r[0] - base, r[1], r[2]
    else:
        c['state'], c['gain'] = 'nosim', None
    return c


def order(c, min_gain):
    """Upgrades first (best first), then worn items, then the ones that don't help, then the unsimmed."""
    if c['state'] == 'nosim':
        return (3, 0, c['name'])
    if c['state'] == 'worn':
        return (1, 0, c['name'])
    return (0 if c['gain'] >= min_gain else 2, -c['gain'], c['name'])


def pct_text(g, base, sign):
    """A gain as a percent, with no sign when it rounds to 0.0%."""
    return f'{sign if round(g / base * 100, 1) else ""}{g / base * 100:.1f}%'


# ---------------------------------------------------------------- the tab
class Raids:
    def __init__(self, ctx, tab_cfg):
        self.ctx = ctx
        self.cfg = ctx.spec['raids']
        self.unit = ctx.spec['loss']['unit']
        self.min_gain = ctx.spec['plan'].get('min_gain', 0.5)
        rs = ctx.step('raids_sim')
        self.cands, self.sim = rs['cands'], rs['sims']
        self.cur, self.cur_se = ctx.step('bulk')['current']
        self.player = swapsim.player(ctx)
        self.worn = self.player['player']['equipment']['items']
        self.entry = {e['id']: e for v in ctx.list['slots'].values() for e in v}
        self.bis_ids = sitbis.bis_ids(ctx.list, ctx.list_path)
        self.sit = {iid: sitbis.wins(e) for iid, e in self.entry.items() if iid not in self.bis_ids and sitbis.wins(e)}
        self.slot_names = {**TAB_SLOTS, **(ctx.spec['plan'].get('slot_names') or {})}
        padded = swapsim.padded(self.worn)
        self.off_hand_empty = not padded[swapsim.INDEXES['offhand'][0]].get('id')
        self.tips = {}

    def icon(self, iid, size=28):
        return (f'<img class="bi" src="icons/{self.ctx.item(iid)["icon"]}.jpg" alt="" loading="lazy" '
                f'width="{size}" height="{size}">')

    def slot_name(self, c):
        if c['slot'] == 'mainhand':
            return HAND.get((self.ctx.db.get(c['id']) or {}).get('handType'), 'Weapon')
        return self.slot_names[c['slot']]

    def worn_name(self, idx):
        w = self.worn[idx] if idx < len(self.worn) else {}
        return self.ctx.item(w['id'])['name'] if w.get('id') else 'an empty slot'

    def how(self, c):
        """How a candidate that needs another item becomes ours: a quest, a craft (the sim's db names the
        profession) or a token turn-in."""
        if not c['way'].startswith('From '):
            return 'Quest reward'
        for s in (self.ctx.db.get(c['id']) or {}).get('sources') or []:
            if isinstance(s, dict) and 'crafted' in s:
                prof = PROFESSIONS.get(s['crafted'].get('profession'))
                return f'Crafted with {prof}' if prof else 'Crafted'
        return 'Token turn-in'

    def row_html(self, c):
        iid = c['id']
        info = self.ctx.item(iid)
        key = f'rd:{iid}' + (f':{c["via"]}' if c.get('via') else '')
        chips = ''
        sit = self.sit.get(iid)
        if iid in self.bis_ids:
            chips += '<span class="ch ch-bis">BiS</span>'
        elif sit:
            chips += sitbis.chip()
        if c['state'] == 'worn':
            chips += '<span class="ch ch-set">Worn</span>'
        bits = [self.slot_name(c), esc(c['bosses'][0])]
        if c.get('way'):
            bits.append(esc(c['way']))
        # The conditions a Situational BiS item wins, and those of an item from a near BiS set (it keeps its BiS tag).
        e = self.entry.get(iid)
        wn = sit or ([] if (e or {}).get('bis') else sitbis.wins(e))
        if wn:
            bits.append(f'<span class="sitc">{sitbis.conds_text(wn)}</span>')
        low = c['state'] != 'sim' or c['gain'] < self.min_gain
        if c['state'] == 'sim':
            sign = '+' if c['gain'] >= 0 else '−'
            g = abs(c['gain'])
            right = (f'<b class="gain {"bad" if low else "good"}">{sign}{g:.1f}</b>'
                     f'<span class="sub2">{pct_text(g, self.cur, sign)}</span>')
        elif c['state'] == 'worn':
            right = '<span class="sub2">Worn</span>'
        else:
            right = '<span class="sub2 rd-ns">Not in sim</span>'
        if key not in self.tips:
            self.tips[key] = self.row_tip(c, e, sit)
        # A Situational BiS item stays lit even when it doesn't help our gear in general.
        return (f'<div class="br er{" rd-low" if low and not sit else ""}" data-tip="{key}">{self.icon(iid)}'
                f'<div class="nm"><div class="l1"><a class="q{info["q"]}" href="https://www.wowhead.com/forever/item={iid}" '
                f'target="_blank" rel="noopener">{esc(info["name"])}</a>{chips}</div>'
                f'<div class="l2">{" · ".join(bits)}</div></div><div class="rt">{right}</div></div>')

    def row_tip(self, c, e, sit):
        iid = c['id']
        t = self.ctx.item_tip(iid) + '<span class="tsep"></span>'
        if c['state'] == 'sim':
            t += f'{"+" if c["gain"] >= 0 else "−"}{abs(c["gain"]):.1f} {self.unit} over {esc(self.worn_name(c["idx"]))}'
            if c['slot'] == 'mainhand' and self.off_hand_empty and (self.ctx.db.get(iid) or {}).get('handType') in (1, 2):
                t += '<br><span class="dim">Simmed with an empty off hand.</span>'
        elif c['state'] == 'worn':
            t += 'You wear it now.'
        else:
            t += 'The sim has no data for this item yet.'
        # A pick's winning conditions are left out: "over BiS" means over itself there.
        wn = [] if (e or {}).get('bis') else sitbis.wins(e)
        if wn:
            t += '<br>' + sitbis.tip_html(wn, title=bool(sit))
        if c.get('via'):
            vi = self.ctx.item(c['via'])
            t += f'<br><span class="dim">{self.how(c)}: {esc(vi["name"])} from {esc(c["bosses"][0])}.</span>'
        return t

    def build(self):
        ctx, u = self.ctx, self.unit
        rows = {r['key']: [] for r in self.cfg['list']}
        for c in self.cands:
            rows.setdefault(c['raid'], []).append(with_state(c, self.sim, self.cur))
        body = ''
        phase = ctx.spec['plan'].get('phase', '')
        for r in self.cfg['list']:
            key, title, size = r['key'], r['name'], r.get('size')
            rs = sorted(rows[key], key=lambda c: order(c, self.min_gain))
            if not rs:
                continue
            gains = [c['gain'] for c in rs if c['state'] == 'sim']
            best = max(gains) if gains else None
            tip = f'rd:h:{key}'
            n_up = sum(g >= self.min_gain for g in gains)
            self.tips[tip] = (f'<b>{esc(title)}</b><br>{len(rs)} pieces you can use, {n_up} of them upgrades.'
                              + (f'<br><span class="dim">{esc(phase)} raid loot by item ID. No source names the raid yet.</span>'
                                 if key == '?' else ''))
            bs = (f'<span class="rd-best {"good" if best >= self.min_gain else "bad"}" data-tip="rd:best">'
                  f'{"+" if best >= 0 else "−"}{abs(best):.1f}</span>' if best is not None else '')
            body += (f'<div class="esg rd-h" data-tip="{tip}" tabindex="0"><span class="rd-t">{esc(title)}'
                     + (f' <span class="rd-sz">{size}</span>' if size else '') + f'</span>{bs}</div>')
            body += '<div class="rd-l">' + ''.join(self.row_html(c) for c in rs) + '</div>'
        date = self.player['date']
        dt = datetime.datetime.strptime(date, '%Y-%m-%d %H:%M:%S')
        self.tips['rd:best'] = '<b>Best gain</b><br>The best single swap from this raid.'
        self.tips['rd:status'] = (f'<b>Your gear</b><br>Each row swaps one piece into your gear and sims it at {ctx.dur}s, '
                                  f'uses at {ctx.use_dur}s.<br><span class="dim">±{self.cur_se:.1f} {u} per row · '
                                  f'gear from the {esc(date[:16])} export</span>')
        status = (f'<span class="pl-st" data-tip="rd:status" tabindex="0">{self.cur:.1f} {u} · gear {dt.strftime("%b")} {dt.day}, '
                  f'{dt.strftime("%H:%M")} · {ctx.dur}s</span>')
        section = f'''<section id="raids" role="tabpanel" aria-labelledby="tab-raids" hidden>
  <div class="bw">
    <div class="bw-bar"><span class="bw-title">Raids</span>{status}</div>
    <div class="pl-note">{esc(self.cfg.get("note", ""))}</div>
    <div class="bw-list">{body}</div>
  </div>
</section>'''
        ctx.log(f'raids: {len(self.cands)} candidates')
        return {'html': section, 'css': CSS, 'tips': self.tips, 'ranks': {}}


def build(ctx, tab_cfg):
    return Raids(ctx, tab_cfg).build()
