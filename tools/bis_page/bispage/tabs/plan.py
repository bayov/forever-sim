"""The Plan tab: where to go next for the pieces that help the user's own gear most, in three views
(Dungeons, Quests, Buy), like the Plan tab of BayovCore's Upgrades window (Modules/UpgradesPlan.lua and
UpgradesPlanUI.lua in the wow repo). Moved from the Enhancement page's combo_page/plan.py.

The gains are the bulk step's swap sims against the user's gear export: each row is the export with that
one slot changed. A group's gain counts the best piece of each slot in it (two for rings and trinkets),
as in-game, since we can wear only one belt.

Where a piece comes from is BayovCore's own data: the dungeon and raid loot of BayovWikiDungeons (Data.lua,
in-game boss names and drop chances) and the BiS data's sources, turn-ins, Reals and AH prices
(UpgradesBiSData.lua). The ranks and notes are the BiS list's.
"""
import datetime
import re

from bispage import bislist, luatab, sitbis, swapsim
from bispage.core import esc

TAB_SLOTS = {'head': 'Head', 'neck': 'Neck', 'shoulder': 'Shoulder', 'back': 'Back', 'chest': 'Chest', 'wrist': 'Wrist',
             'hands': 'Hands', 'waist': 'Waist', 'legs': 'Legs', 'feet': 'Feet', 'finger': 'Ring', 'trinket': 'Trinket',
             'mainhand': 'Main hand', 'offhand': 'Off hand', 'ranged': 'Ranged'}
# Battleground factions come in pairs: we take the one of the user's side.
FACTION_SIDE = {'Frostwolf Clan': 'Horde', 'Stormpike Guard': 'Alliance', 'Warsong Outriders': 'Horde',
                'Silverwing Sentinels': 'Alliance', 'The Defilers': 'Horde', 'The League of Arathor': 'Alliance'}
# Raids the wiki has no size for.
DUNGEON_SIZE = {'UpperBlackrockSpire': 10}
LAST_BOSSES = ('Trash', 'Boss unknown')
BUY = [('reals', 'Reals', 'Gear from Pix Xizzix in Booty Bay, for Tarnished Undermine Reals.'),
       ('rep', 'Reputation', 'Gear a faction sells once you reach its standing.'),
       ('ah', 'Auction House', 'Gear to buy, at the list\'s saved prices.'),
       ('craft', 'Crafts', 'Gear a profession makes.'),
       ('vendor', 'Vendors', 'Gear a vendor sells.'),
       ('world', 'World drops', 'Gear that drops from mobs out in the world.')]

CSS = '''#plan .bw-bar { align-items: center; }
#plan .pl-st { font-size: 12px; color: var(--w-dim); font-variant-numeric: tabular-nums; }
#plan .pl-note { font-size: 11px; color: var(--w-dim); padding: 5px 12px; border-bottom: 1px solid var(--w-edge); }
#plan .esh { grid-template-columns: 14px auto minmax(0, 1fr) auto; }
#plan .pl-n { font-size: 11px; color: var(--w-faint); margin-left: 4px; }
#plan .pl-gain, #plan .pl-sg { color: var(--w-good); font-size: 12px; font-variant-numeric: tabular-nums; }
#plan .esb { padding-left: 10px; }
#plan .pl-sub { display: flex; justify-content: space-between; align-items: baseline; font-size: 12px; color: var(--w-sub); padding: 6px 4px 2px 6px; border-bottom: 1px solid rgba(255,255,255,.06); }
#plan .pl-sub .pl-sg { font-size: 11px; opacity: .85; }
#plan .br.er { grid-template-columns: 28px minmax(0, 1fr) 64px; }
#plan .pl-empty { font-size: 12px; color: var(--w-dim); padding: 12px 6px; margin: 0; }
#plan .pl-v[hidden] { display: none; }
''' + sitbis.CSS + '''@media (max-width: 480px) { #plan .esb { padding-left: 4px; } }
'''

JS = '''(function () {
  var bw = document.querySelector('#plan .bw'), KEY = 'planView';
  var segs = Array.prototype.slice.call(bw.querySelectorAll('.pl-seg button'));
  function pick(v) {
    if (!bw.querySelector('.pl-v[data-v="' + v + '"]')) v = 'dungeons';
    segs.forEach(function (b) { var on = b.dataset.view === v; b.classList.toggle('on', on); b.setAttribute('aria-pressed', on); });
    bw.querySelectorAll('.pl-v').forEach(function (l) { l.hidden = l.dataset.v !== v; });
    try { localStorage.setItem(KEY, v); } catch (e) {}
  }
  segs.forEach(function (b) { b.addEventListener('click', function () { pick(b.dataset.view); }); });
  var v = 'dungeons';
  try { v = localStorage.getItem(KEY) || v; } catch (e) {}
  pick(v);
})();'''


# ---------------------------------------------------------------- pure helpers
def gain_pieces(rows, base, min_gain, entry):
    """The upgrades: each item's best bulk row that gains at least min_gain over base, best first.
    entry maps an id to (slot, rank from 1, list entry)."""
    pieces = {}
    for r in rows:
        if r['dps'] is None:
            continue
        g = r['dps'] - base
        if g < min_gain:
            continue
        p = pieces.get(r['id'])
        if p and p['gain'] >= g:
            continue
        pieces[r['id']] = dict(id=r['id'], name=r['name'], slot=r['slot'], idx=r['idx'], rank=r['rank'] + 1, gain=g,
                               dps=r['dps'], se=r['se'], avail=r['avail'], owned=r['owned'], e=entry[r['id']][2])
    return pieces


def add_situational(pieces, rows, base, sit, entry):
    """Situational BiS items are farm targets even when they don't help our gear in general. They go in
    with no gain (so a group's gain counts only real upgrades), and `gen` keeps their swap sim when there
    is one. Ones we already have stay out: there is nothing to farm."""
    gen = {}
    for r in rows:
        if r['id'] in sit and r['dps'] is not None and (r['id'] not in gen or r['dps'] - base > gen[r['id']]['gen']):
            gen[r['id']] = dict(gen=r['dps'] - base, idx=r['idx'], owned=r['owned'], avail=r['avail'])
    for iid in sit:
        if iid in pieces:
            continue
        g = gen.get(iid, {})
        if g.get('owned') or entry[iid][2].get('avail') in ('out', 'skipped'):
            continue
        slot, n, e = entry[iid]
        pieces[iid] = dict(id=iid, name=e['name'], slot=slot, idx=g.get('idx', -1), rank=n, gain=0.0, gen=g.get('gen'),
                           sit_only=True, avail=g.get('avail'), owned=False, e=e)
    return pieces


def rank_text(p, unit='DPS'):
    """"#3 · 4.4 DPS behind", "#2" (level with BiS), or None for a pick (its BiS badge says it)."""
    e = p['e']
    if e.get('bis'):
        return None
    return f'#{p["rank"]} · {e["loss"]:.1f} {unit} behind' if e['loss'] >= 0.05 else f'#{p["rank"]}'


def chance_text(w):
    c = w.get('chance') or 0
    if c <= 0:
        return None
    return f'{c:.1f}% drop' if c < 1 else f'{round(c)}% drop'


def price_text(w):
    if w['kind'] == 'reals':
        return f'{w["cost"]} Reals'
    if w.get('gold'):
        return f'{"~" if w["kind"] == "ah" else ""}{w["gold"]:.0f}g'
    return None


def signed(x):
    return f'{"+" if x >= 0 else "−"}{abs(x):.1f}'


# ---------------------------------------------------------------- sources
class Sources:
    """Every way to a piece, from BayovCore's data, as in UpgradesPlan.lua's P.ways."""

    def __init__(self, ctx, entry):
        cfg = ctx.spec['plan']
        rcfg = ctx.spec['raids']
        self.entry = entry
        self.side = cfg.get('side', 'Horde')
        wiki = luatab.parse_assign(ctx.wow_path(rcfg['wiki_data']), 'BayovWikiDungeonsData')
        bd = luatab.parse_assign(ctx.wow_path(rcfg['bis_data']), 'NS.UpgradesBiSData')
        game = next(l for l in bd['lists'] if l['id'] == cfg['game_list'])
        self.game_e = {e['id']: e for v in game['slots'].values() for e in v}
        # BayovCore's auction prices are from its last build. The newest scan's go first.
        for e in self.game_e.values():
            if not e.get('ah') or not ctx.prices or (e.get('sfx') and not e.get('bonus')):
                continue
            got = ctx.prices.of(e['id'], e.get('bonus') if e.get('sfx') else None)
            if got:
                e['ah'] = int(round(got[0] * 10000))
        self.sources = bd['sources']
        self.turnins = bd['turnins']
        done = cfg.get('turnins_done')
        # turnins_done true: the user did every turn-in, so the turn-in NPC sells the pieces now.
        self.done_quests = ({t['quest'] for t in self.turnins.values()} if done is True else set(done or []))
        self.vendor_gold = cfg.get('turnin_vendor_gold')
        self.dungeons, self.drops_by, self.byname = {}, {}, {}
        for key, src in wiki['dungeons'].items():
            dg = luatab.parse(src)
            self.dungeons[key] = dg
            self.byname[dg['name']] = key
            self.byname[re.sub(r'^The ', '', dg['name'])] = key
            for b in dg.get('bosses') or []:
                for l in b.get('loot') or []:
                    self.drops_by.setdefault(l[0], []).append(dict(kind='drop', key=key, boss='Trash' if b.get('trash') else b['name'],
                                                                   trash=bool(b.get('trash')), chance=l[1] or 0))
        for v in self.drops_by.values():
            v.sort(key=lambda w: -w['chance'])
        self.quest_steps = {k: luatab.parse(v) for k, v in wiki['questSteps'].items()}
        from bispage import raidcands
        self.raid_re = re.compile(raidcands.raid_note_re(rcfg['list']) + r'\b')

    def drops(self, iid):
        """Where an item drops: the wiki's loot, or else the BiS data's drop source in a wiki dungeon."""
        out = [dict(w) for w in self.drops_by.get(iid, [])]
        if out:
            return out
        named = [s for s in self.sources.get(iid, []) if s[0] == 'drop' and len(s) > 2 and s[2] in self.byname]
        if any(s[1] for s in named):
            named = [s for s in named if s[1]]
        for s in named:
            key = self.byname[s[2]]
            boss = s[1] or 'Trash'
            # The BiS data says "Tribute", the game says "Gordok Tribute".
            for b in self.dungeons[key].get('bosses') or []:
                if boss != 'Trash' and b['name'].endswith(boss):
                    boss = b['name']
            out.append(dict(kind='drop', key=key, boss=boss, trash=boss == 'Trash', chance=0))
        return out

    def starts_of(self, quest):
        """The items that start a quest's chain in a dungeon: Head of Onyxia for "For All To See"."""
        out = []
        for key, dg in self.dungeons.items():
            for q in dg.get('quests') or []:
                frm = q.get('from') or {}
                if frm.get('kind') != 'item' or q.get('side') not in (None, 'B', self.side[0]):
                    continue
                names, after = [q['name']], False
                for qid in q.get('chain') or []:
                    if after and qid in self.quest_steps:
                        names.append(self.quest_steps[qid].get('name'))
                    if qid == q['id']:
                        after = True
                if quest in names:
                    giver = next((self.quest_steps[qid].get('from') for qid in q.get('chain') or []
                                  if self.quest_steps.get(qid, {}).get('name') == quest), None)
                    out.append(dict(item=frm['id'], name=frm.get('name'), starts=q['name'], giver=giver))
        return out

    def ways(self, iid):
        """Every way to a piece. Drops of an item it needs carry `via`."""
        out = self.drops(iid)
        in_dungeon = {w['key'] for w in out}
        e = self.game_e.get(iid, {})
        sold = set()
        for base in sorted(b for b, t in self.turnins.items() if iid in t.get('into', [])):
            t = self.turnins[base]
            if t['quest'] in self.done_quests:
                if t['npc'] not in sold:
                    sold.add(t['npc'])
                    out.append(dict(kind='vendor', npc=t['npc'], zone=t.get('zone'), gold=self.vendor_gold))
            else:
                out.append(dict(kind='turnin', base=base, quest=t['quest'], npc=t['npc'], zone=t.get('zone')))
                for d in self.drops(base):
                    out.append(dict(d, via=base))
        if e.get('reals'):
            out.append(dict(kind='reals', cost=e['reals']))
        reps = [s for s in self.sources.get(iid, []) if s[0] == 'rep']
        rep = next((s for s in reps if FACTION_SIDE.get(s[1], self.side) == self.side), reps[0] if reps else None)
        if rep:
            out.append(dict(kind='rep', faction=rep[1], need=rep[2]))
        if e.get('ah'):
            out.append(dict(kind='ah', gold=e['ah'] / 10000))
        for s in self.sources.get(iid, []):
            k = s[0]
            if k == 'quest' and s[1] not in self.done_quests:
                out.append(dict(kind='quest', name=s[1]))
                for st in self.starts_of(s[1]):
                    for d in self.drops(st['item']):
                        out.append(dict(d, via=st['item'], quest=s[1]))
            elif k == 'token':
                # A raid token we hand in for the piece: its drops count as the piece's.
                for d in self.drops(s[4]):
                    out.append(dict(d, via=s[4], token=True))
            elif k == 'craft':
                out.append(dict(kind='craft', prof=s[1]))
            elif k == 'vendor' and not e.get('reals') and not rep:
                # A rep vendor (Kelm Hargunth for the Warsong Outriders) is the Reputation way.
                out.append(dict(kind='vendor', npc=s[1], zone=s[2] if len(s) > 2 and s[2] else None))
            elif k == 'drop' and s[1] and not e.get('reals') and not in_dungeon and not (len(s) > 2 and s[2] in self.byname):
                # An NPC with no dungeon (Meilosh) sells or gives it. A boss the wiki knows is a drop.
                out.append(dict(kind='vendor', npc=s[1], zone=s[2] if len(s) > 2 and s[2] else None))
            elif k == 'world' and not any(w['kind'] == 'drop' for w in out):
                out.append(dict(kind='world'))
        if not out:
            # Raid loot with no boss in anyone's data yet, and no other way: the list's note names the
            # raid, or only says it's raid loot.
            note = self.entry[iid][2].get('note', '') if iid in self.entry else ''
            m = self.raid_re.match(note)
            if m:
                out.append(dict(kind='drop', key=self.byname[re.sub(r'^The ', '', m.group(1))], boss='Boss unknown',
                                unknown=True, chance=0))
            elif 'raid loot' in note:
                out.append(dict(kind='drop', key='?', boss=None, unknown=True, chance=0))
        return out

    def way_text(self, w):
        k = w['kind']
        if k == 'drop':
            name = self.dungeons[w['key']]['name']
            return f'{name} - {w["boss"]}' if w.get('boss') else name
        if k == 'reals':
            return f'Pix Xizzix, {w["cost"]} Reals'
        if k == 'rep':
            return f'{w["faction"]} {w["need"]}'
        if k == 'vendor':
            return f'{w["npc"]}, {w["zone"]}' if w.get('zone') else w['npc']
        if k == 'craft':
            return w['prof']
        if k == 'ah':
            return 'Auction House'
        if k == 'world':
            return 'World drop'
        return ''


# ---------------------------------------------------------------- the tab
class Plan:
    def __init__(self, ctx, tab_cfg):
        self.ctx = ctx
        self.cfg = ctx.spec['plan']
        self.unit = ctx.spec['loss']['unit']
        bulk = ctx.step('bulk')
        self.player = swapsim.player(ctx)
        self.worn = swapsim.base(ctx)
        self.cur, self.cur_se = bulk['current']
        self.bis = bulk['bis'][0]
        self.entry = {e['id']: (slot, n, e) for slot, v in ctx.list['slots'].items() for n, e in enumerate(v, 1)}
        # BiS is a pick or any item of a near BiS set (user, 2026-12-18). Situational BiS (user, 2026-12-21)
        # is an item that isn't BiS but beats the picks with a condition met (sitbis.py).
        self.bis_ids = sitbis.bis_ids(ctx.list, ctx.list_path)
        self.sit = {iid: sitbis.wins(e) for iid, (_, _, e) in self.entry.items()
                    if iid not in self.bis_ids and sitbis.wins(e)}
        self.slot_names = {**TAB_SLOTS, **(self.cfg.get('slot_names') or {})}
        self.src = Sources(ctx, self.entry)
        pieces = gain_pieces(bulk['rows'], self.cur, self.cfg.get('min_gain', 0.5), self.entry)
        # The gear we compare with has the two best trinkets owned, so another owned one that gains is noise.
        pieces = {i: p for i, p in pieces.items() if not (p['owned'] and p['slot'] == 'trinket')}
        have = swapsim.owned(ctx)
        pieces = add_situational(pieces, bulk['rows'], self.cur, {i: w for i, w in self.sit.items() if i not in have}, self.entry)
        self.pieces = sorted(pieces.values(), key=lambda p: -p['gain'])
        self.tips = {}

    # ---- pieces of a row
    def icon(self, iid, size=28):
        return (f'<img class="bi" src="icons/{self.ctx.item(iid)["icon"]}.jpg" alt="" loading="lazy" '
                f'width="{size}" height="{size}">')

    def wname(self, iid):
        return self.entry[iid][2]['name'] if iid in self.entry else self.ctx.item(iid)['name']

    def worn_name(self, p):
        w = self.worn[p['idx']] if 0 <= p['idx'] < len(self.worn) else {}
        return self.wname(w['id']) if w.get('id') else 'an empty slot'

    def note_of(self, p):
        # The list's caveat and bookkeeping (bis_source.py in forever-sim), or an old list's note.
        e = p['e']
        if e.get('source'):
            return ' · '.join(x for x in (e.get('caveat'), e.get('detail')) if x)
        return bislist.fix_note(e.get('note'), bislist.note_fixes(self.ctx))

    def row_html(self, p, w, view):
        """One row: the item (or the item we need for it), its badges, slot, rank and way, and its gain."""
        via = w.get('via') if w else None
        shown = via or p['id']
        info = self.ctx.item(shown)
        key = f'pl:{p["id"]}' + (f':{via}' if via else '')
        chips = ''
        sit = self.sit.get(p['id'])
        if not via and p['id'] in self.bis_ids:
            chips += '<span class="ch ch-bis">BiS</span>'
        elif not via and sit:
            chips += sitbis.chip()
        if p['avail'] == 'doubtful' or p['e'].get('avail') == 'doubtful':
            chips += '<span class="ch ch-doubt">Doubtful</span>'
        bits = []
        if via:
            bits.append(f'For {esc(p["name"])}')
        bits.append(self.slot_names[p['slot']])
        rt = rank_text(p, self.unit)
        if rt:
            bits.append(rt)
        # The conditions a Situational BiS item wins, and those of an item from a near BiS set (it keeps its BiS tag).
        wn = sit or ([] if p['e'].get('bis') else sitbis.wins(p['e']))
        if wn and not via:
            bits.append(f'<span class="sitc">{sitbis.conds_text(wn)}</span>')
        if view == 'buy' and w:
            bits.append(esc(self.src.way_text(w)))
        if view == 'dungeons' and w:
            c = chance_text(w)
            if c:
                bits.append(c)
        price = price_text(w) if (w and view == 'buy') else None
        if p.get('sit_only'):
            # No general gain over our gear: the best condition's gain over BiS instead, in the tag's color.
            right = f'<b class="gain sitc">+{sit[0][1]:.1f}</b><span class="sub2">{esc(sit[0][0])}</span>'
        else:
            right = f'<b class="gain good">+{p["gain"]:.1f} {self.unit}</b>'
        if price:
            right += f'<span class="sub2">{esc(price)}</span>'
        if key not in self.tips:
            self.tips[key] = self.row_tip(p, w, via, info, sit)
        return (f'<div class="br er" data-tip="{key}">{self.icon(shown)}'
                f'<div class="nm"><div class="l1"><a class="q{info["q"]}" href="https://www.wowhead.com/forever/item={shown}" '
                f'target="_blank" rel="noopener">{esc(info["name"])}</a>{chips}</div>'
                f'<div class="l2">{" · ".join(bits)}</div></div><div class="rt">{right}</div></div>')

    def row_tip(self, p, w, via, info, sit):
        u = self.unit
        if p.get('sit_only'):
            gen = p.get('gen')
            gl = f'{signed(gen)} {u} over {esc(self.worn_name(p))}' if gen is not None else ''
        else:
            gl = f'+{p["gain"]:.1f} {u} over {esc(self.worn_name(p))}'
        # Every winning condition, for an item of a near BiS set too. A pick's are left out: "over BiS"
        # means over itself there.
        wn = [] if p['e'].get('bis') else sitbis.wins(p['e'])
        if wn:
            gl += ('<br>' if gl else '') + sitbis.tip_html(wn, title=bool(sit))
        if via:
            what = (f'Hand it in for {esc(p["name"])}.' if w.get('token') else
                    f'Starts the quests for {esc(p["name"])}.' if w.get('quest') else f'Turn it in for {esc(p["name"])}.')
            return f'<b class="q{info["q"]}">{esc(info["name"])}</b><br>{what}<span class="tsep"></span>{gl}'
        n = self.note_of(p)
        return (self.ctx.item_tip(p['id']) + f'<span class="tsep"></span>{gl}'
                + (f'<br><span class="dim">{esc(n)}</span>' if n else ''))

    @staticmethod
    def head_html(title, count, extra, gain, body, tip=None, cls=''):
        t = f' data-tip="{tip}"' if tip else ''
        return (f'<div class="es pl-g{cls}"><button type="button" class="esh" aria-expanded="true"{t}><span class="arw"></span>'
                f'<span class="est">{esc(title)} <span class="pl-n">{count}</span></span><span class="esn">{esc(extra or "")}</span>'
                f'<span class="esr pl-gain" data-tip="pl:gsum">{f"+{gain:.1f}" if gain >= 0.05 else ""}</span></button>'
                f'<div class="esb">{body}</div></div>')

    @staticmethod
    def sub_html(title, gain, tip=None):
        t = f' data-tip="{tip}" tabindex="0"' if tip else ''
        return (f'<div class="pl-sub"><span{t}>{esc(title)}</span>'
                f'<span class="pl-sg" data-tip="pl:gsum">{f"+{gain:.1f}" if gain >= 0.05 else ""}</span></div>')

    # ---- the views
    def equip_now(self):
        own = [p for p in self.pieces if p['owned']]
        if not own:
            return ''
        body = ''.join(self.row_html(p, None, 'equip') for p in own)
        return self.head_html('Equip now', len(own), None, swapsim.group_gain(own), body, 'pl:h:equip')

    def dungeons_view(self):
        places = {}
        for p in self.pieces:
            if p['owned']:
                continue
            placed = set()
            for w in self.src.ways(p['id']):
                if w['kind'] != 'drop':
                    continue
                shown = w.get('via') or p['id']
                if (w['key'], shown) in placed:
                    continue
                placed.add((w['key'], shown))
                d = places.setdefault(w['key'], {})
                cur = d.get(shown)
                if not cur or p['gain'] > cur[0]['gain']:
                    d[shown] = (p, w)
        out = []
        for key, d in places.items():
            bosses = {}
            for p, w in d.values():
                bosses.setdefault(w.get('boss') or '', []).append((p, w))
            ps = [p for p, w in d.values()]
            gain = swapsim.group_gain(ps)
            blist = []
            for b, rows in bosses.items():
                rows.sort(key=lambda r: -r[0]['gain'])
                blist.append((b in LAST_BOSSES, -swapsim.group_gain([r[0] for r in rows]), b, rows))
            blist.sort(key=lambda x: x[:3])
            body = ''
            for _, ng, b, rows in blist:
                if b:
                    body += self.sub_html(b, -ng, 'pl:h:bossunknown' if b == 'Boss unknown' else None)
                body += ''.join(self.row_html(p, w, 'dungeons') for p, w in rows)
            if key == '?':
                title, extra, tip = 'Raid unknown', None, 'pl:h:raidunknown'
            else:
                dg = self.src.dungeons[key]
                title, tip = dg['name'], None
                size = dg.get('raid') or DUNGEON_SIZE.get(key)
                extra = f'{size}-man' if size else None
            count = len({p['id'] for p in ps})
            out.append((key == '?', -gain, title, self.head_html(title, count, extra, gain, body, tip)))
        out.sort(key=lambda x: x[:3])
        return ''.join(x[3] for x in out)

    def quests_view(self):
        qs = {}
        for p in self.pieces:
            if p['owned']:
                continue
            for w in self.src.ways(p['id']):
                if w['kind'] == 'quest':
                    q = qs.setdefault(w['name'], dict(rows={}, giver=None, starts=None))
                    for st in self.src.starts_of(w['name']):
                        q['starts'] = st
                        if st['giver']:
                            q['giver'] = f'{st["giver"]["name"]}, {st["giver"]["zone"]}'
                    q['rows'].setdefault(p['id'], (p, w))
                elif w['kind'] == 'turnin':
                    q = qs.setdefault(w['quest'], dict(rows={}, giver=f'{w["npc"]}, {w["zone"]}', starts=None))
                    q['rows'].setdefault(p['id'], (p, w))
        out = []
        for name, q in qs.items():
            rows = sorted(q['rows'].values(), key=lambda r: -r[0]['gain'])
            gain = swapsim.group_gain([r[0] for r in rows])
            tip = None
            if q['starts']:
                st = q['starts']
                boss = next((w['boss'] for w in self.src.drops(st['item'])), None)
                tip = f'pl:q:{st["item"]}'
                self.tips[tip] = f'<b>{esc(name)}</b><br>Starts with {esc(st["name"])}' + (f' from {esc(boss)}' if boss else '') + '.'
            body = ''.join(self.row_html(p, w, 'quests') for p, w in rows)
            out.append((-gain, name, self.head_html(name, len(rows), q['giver'], gain, body, tip)))
        out.sort(key=lambda x: x[:2])
        return ''.join(x[2] for x in out)

    def buy_view(self):
        groups = {k: {} for k, _, _ in BUY}
        for p in self.pieces:
            if p['owned']:
                continue
            for w in self.src.ways(p['id']):
                if w['kind'] in groups:
                    groups[w['kind']].setdefault(p['id'], (p, w))
        out = []
        for k, title, tip in BUY:
            rows = sorted(groups[k].values(), key=lambda r: -r[0]['gain'])
            if not rows:
                continue
            self.tips[f'pl:h:{k}'] = f'<b>{esc(title)}</b><br>{esc(tip)}'
            gain = swapsim.group_gain([r[0] for r in rows])
            body = ''.join(self.row_html(p, w, 'buy') for p, w in rows)
            out.append((-gain, title, self.head_html(title, len(rows), None, gain, body, f'pl:h:{k}')))
        out.sort(key=lambda x: x[:2])
        return ''.join(x[2] for x in out)

    def build(self):
        ctx, u = self.ctx, self.unit
        eq = self.equip_now()
        views = [('dungeons', 'Dungeons', 'Each dungeon or raid with the pieces it drops, the best first.', self.dungeons_view(),
                  'No dungeon drops a piece you need.'),
                 ('quests', 'Quests', 'Quests that give a piece, the best first.', self.quests_view(), 'No quest gives a piece you need.'),
                 ('buy', 'Buy', 'Pieces from vendors, the Auction House and crafters.', self.buy_view(), 'Nothing to buy for your plan.')]
        t = self.tips
        t['pl:gsum'] = '<b>Gain</b><br>The best piece of each slot here, added up.'
        t['pl:h:equip'] = '<b>Equip now</b><br>Upgrades already in your bags or bank.'
        t['pl:h:bossunknown'] = '<b>Boss unknown</b><br>This raid\'s loot, but no source says which boss drops it.'
        t['pl:h:raidunknown'] = (f'<b>Raid unknown</b><br>{esc(self.cfg.get("phase", ""))} raid loot by its item ID. '
                                 'No source names the raid or boss yet.').replace('<br> ', '<br>')
        date = self.player['date']
        t['pl:status'] = (f'<b>Your gear vs BiS</b><br>Each row swaps one piece into your gear and sims it at {ctx.dur}s, '
                          f'uses at {ctx.use_dur}s. {swapsim.TRINKET_NOTE}<br><span class="dim">±{self.cur_se:.1f} {u} · gear from the {esc(date[:16])} export</span>')
        for k, label, tip, _, _ in views:
            t[f'pl:v:{k}'] = f'<b>{label}</b><br>{esc(tip)}'
        segs = ''.join(f'<button type="button" data-view="{k}" data-tip="pl:v:{k}" class="{"on" if i == 0 else ""}" '
                       f'aria-pressed="{"true" if i == 0 else "false"}">{label}</button>' for i, (k, label, _, _, _) in enumerate(views))
        lists = ''.join(f'<div class="bw-list pl-v" data-v="{k}"{"" if i == 0 else " hidden"}>{eq}'
                        f'{body or f"<p class=pl-empty>{esc(empty)}</p>"}</div>' for i, (k, _, _, body, empty) in enumerate(views))
        dt = datetime.datetime.strptime(date, '%Y-%m-%d %H:%M:%S')
        status = (f'<span class="pl-st" data-tip="pl:status" tabindex="0">{self.cur:.1f} {u} · {self.bis:.1f} BiS · '
                  f'<span class="good">+{self.bis - self.cur:.1f} to gain</span> · gear {dt.strftime("%b")} {dt.day}, {dt.strftime("%H:%M")}</span>')
        section = f'''<section id="plan" role="tabpanel" aria-labelledby="tab-plan" hidden>
  <div class="bw">
    <div class="bw-bar"><span class="bw-title">Plan</span><span class="seg pl-seg" role="group" aria-label="View">{segs}</span>{status}</div>
    <div class="pl-note">{esc(self.cfg.get("note", ""))}</div>
    {lists}
  </div>
  <script>{JS}</script>
</section>'''
        gaps = [p['name'] for p in self.pieces if all(w.get('unknown') for w in self.src.ways(p['id']))]
        ctx.log(f'plan: {len(self.pieces)} pieces, no known source: {gaps}')
        return {'html': section, 'css': CSS, 'tips': self.tips, 'ranks': {}}


def build(ctx, tab_cfg):
    return Plan(ctx, tab_cfg).build()
