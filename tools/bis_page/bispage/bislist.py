"""What the BiS, Trinkets and Enchants tabs share: the list's picks, the near BiS sets, rank and loss
text, the short source lines and the item and enchant rows.

The pure helpers (picks_of, rank_text, dps_right, fix_note, src_line, prio_entries and so on) take plain
values, so tests can call them without a build context. Rows that draw icons and qualities go through
`Rows`, which holds the context.

The rows mirror BayovCore's windows (Modules/UpgradesBiSUI.lua, UpgradesEnchantsUI.lua in the wow repo).
"""
import functools
import html
import json
import os
import re

from bispage import mats, sitbis

# The sim's equipment slots in proto order (ItemSlot), the order a request's equipment.items has.
EQUIP_SLOTS = ['head', 'neck', 'shoulder', 'back', 'chest', 'wrist', 'hands', 'waist', 'legs', 'feet', 'finger1',
               'finger2', 'trinket1', 'trinket2', 'mainhand', 'offhand', 'ranged']
# The list has one slot for both rings and one for both trinkets.
LIST_SLOT = {'finger1': 'finger', 'finger2': 'finger', 'trinket1': 'trinket', 'trinket2': 'trinket'}
SAME = 0.005  # a loss this small is a tie with the pick


def esc(s):
    return html.escape(str(s), quote=True)


def list_slot(cell):
    return LIST_SLOT.get(cell, cell)


@functools.lru_cache(maxsize=None)
def swap_ids():
    """Ids of the items we only swap in when a condition holds, so no list picks one even when it ranks
    first ("noPick" in tools/rotopt/phase0_content.json, docs/user_rulings.md 2027-01-01)."""
    repo = os.path.dirname(os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))))
    with open(os.path.join(repo, 'tools/rotopt/phase0_content.json')) as f:
        return frozenset(int(k) for k, v in json.load(f).items() if isinstance(v, dict) and v.get('noPick'))


def slot_count(slot):
    """How many items of a list slot are worn at once."""
    return 2 if slot in ('finger', 'trinket') else 1


# ---------------------------------------------------------------- picks and sets
def picks_of(slot, lst):
    """The BiS picks of a list slot: the entries marked bis, topped up with ties when the list marks
    fewer than the slot wears."""
    n = slot_count(slot)
    p = [x for x in lst if x.get('bis')]
    if len(p) < n:
        p += [x for x in lst if abs(x['loss']) < SAME and x not in p][:n - len(p)]
    return p[:n]


def ench_picks(lst):
    """The pick of an enchant list: the entry marked bis, or else the first tie."""
    return [x for x in lst if x.get('bis')] or [x for x in lst if abs(x['loss']) < SAME][:1]


def doll_cells(lst):
    """The BiS set slot by slot in proto order: [{'cell', 'slot', 'id', 'name', 'suffix', 'enchant', 'enchantName'}].
    A cell the picks don't fill (the off hand next to a two hand) has no id."""
    ename = {e['id']: e['name'] for v in lst['enchants'].values() for e in v}
    taken, out = {}, []
    for cell in EQUIP_SLOTS:
        slot = list_slot(cell)
        picks = picks_of(slot, lst['slots'].get(slot) or [])
        n = taken.get(slot, 0)
        taken[slot] = n + 1
        c = {'cell': cell, 'slot': slot}
        if n < len(picks):
            e = picks[n]
            c.update(id=e['id'], name=e['name'])
            if e.get('suffix'):
                c['suffix'] = e['suffix']
            if e.get('enchant'):
                c.update(enchant=e['enchant'], enchantName=ename.get(e['enchant']))
        out.append(c)
    return out


def set_ids(s, slot):
    v = s['items'].get(slot)
    return [] if v is None else list(v) if isinstance(v, list) else [v]


def best_sets(sets):
    """{(slot, item id): index of the highest DPS near BiS set that has the item}."""
    out = {}
    for i, s in enumerate((sets or {}).get('sets') or []):
        for slot in s['items']:
            for iid in set_ids(s, slot):
                j = out.get((slot, iid))
                if j is None or s['dps'] > sets['sets'][j]['dps']:
                    out[(slot, iid)] = i
    return out


def set0_mismatches(lst, sets):
    """Slots where the sets file's set 0 isn't the list's picks (it should always be)."""
    out = []
    if not sets:
        return out
    for slot, v in lst['slots'].items():
        picks = sorted(x['id'] for x in v if x.get('bis'))
        if v and picks != sorted(set_ids(sets['sets'][0], slot)):
            out.append(slot)
    return out


# ---------------------------------------------------------------- text
def note_fixes(ctx):
    """The spec's note fixes. The auction prices are in the notes already (build.py, ahprice.Prices)."""
    return list((ctx.spec.get('bis') or {}).get('note_fixes') or [])


def fix_note(s, fixes):
    """A list note with the spec's note fixes applied (config bis.note_fixes: [regex, replacement]).
    They fix notes the list carries over from Phase 0 or from before a hotfix."""
    s = s or ''
    for pat, rep in fixes or []:
        s = re.sub(pat, rep, s)
    return s


def src_line(x, fixes=()):
    """A row's second line: where the item comes from, with the list's caveat dim after it
    ("Barrow Deeps - Umbrinoth · unconfirmed").

    tools/rotopt/bis_source.py cuts `source`, `caveat` and `detail` out of the note (user, 2026-12-22:
    the whole note was far too long). An entry without them has only the note, so its first part
    stands in."""
    if x.get('source'):
        cav = f' <span class="dim" style="opacity:.75">· {esc(x["caveat"])}</span>' if x.get('caveat') else ''
        return esc(x['source']) + cav
    return esc(fix_note(x.get('note') or 'No known source', fixes).split(' · ')[0])


def src_tip(x):
    """The list's bookkeeping for the tooltip, dim: "revealed 2026-12-15 · stats from client build 71427"."""
    return f'<div class="tt-src dim" style="margin-top:5px;font-size:11px">{esc(x["detail"])}</div>' if x.get('detail') else ''


def rank_text(n, loss, is_pick, unit='DPS'):
    """A row's rank and how far it is from BiS in DPS. Gains and losses never show as a percent
    (docs/user_rulings.md, 2026-12-31)."""
    if is_pick:
        return 'BiS'
    if abs(loss) < SAME:
        return f'#{n}'
    if loss < 0:
        return f'#{n} · {-loss:.1f} {unit} over BiS'
    return f'#{n} · {loss:.1f} {unit} behind'


def cond_word(c):
    """A condition's rank: BiS when the item is the best there, else its rank."""
    return 'BiS' if c.get('bis') or c['loss'] <= 0 else f'#{c.get("rank", "?")}'


def dps_right(dl, is_pick, unit='DPS', same='Same'):
    """The right column of a row: BiS, Same, or the gain or loss in DPS. With same=None a tie shows as a
    loss of 0."""
    if is_pick:
        return '<b class="gain gold">BiS</b>'
    if dl < -SAME:
        return f'<b class="gain good">+{-dl:.1f} {unit}</b>'
    if abs(dl) < SAME and same:
        return f'<b class="gain">{same}</b>'
    return f'<b class="gain bad">−{dl:.1f} {unit}</b>'


def dps_text(dl, unit='DPS'):
    """A DPS delta as plain text, for the dim second line in the Score sort."""
    if dl < -SAME:
        return f'+{-dl:.1f} {unit}'
    if abs(dl) < SAME:
        return 'Same'
    return f'\u2212{dl:.1f} {unit}'


def vcode(view):
    """A view's short name in the page's classes and data attributes: "u" for "under", "uo" as is."""
    return view[0] if view in ('under', 'over') else view


def per_view(views, f, same=False):
    """One value per cap view, in .vu / .vo spans (.vuo and so on with an expertise cap) the toggles show
    one at a time. With one view, or when every view gives the same text (same=True), it is the bare
    value."""
    texts = [f(v) for v in views]
    if len(views) == 1 or (same and len(set(texts)) == 1):
        return texts[0]
    return ''.join(f'<span class="v{vcode(v)}">{t}</span>' for v, t in zip(views, texts))


def sort_right(views, dls, sc, is_pick, unit='DPS'):
    """A BiS tab row's right column, once for each sort. The Sim sort (.bys) shows the DPS delta big and
    the Score under it. The Score sort (.byc) shows the Score big and the DPS delta under it. The page
    shows the one that matches the Sort toggle (.bw[data-sort])."""
    def score(v):
        return f'{sc[v]:.1f}'
    sc_txt = f'Score {per_view(views, score, same=True)}' if sc else None
    sim = (per_view(views, lambda v: dps_right(dls[v], is_pick, unit))
           + f'<span class="sub2 sc">{sc_txt or "no score"}</span>')
    big = f'<b class="gain{" gold" if is_pick else ""}">{sc_txt or "No score"}</b>'
    small = '' if is_pick else f'<span class="sub2 sc">{per_view(views, lambda v: dps_text(dls[v], unit), same=True)}</span>'
    return f'<span class="bys">{sim}</span><span class="byc">{big}{small}</span>'


def sort_places(keys, tie):
    """Each row's place (1, 2, ...) in a Score sort: by key, highest first, then the rows without a key
    (None). Ties and the rows without a key keep the order of `tie` (each row's sim rank)."""
    order = sorted(range(len(keys)), key=lambda i: (keys[i] is None, -(keys[i] or 0), tie[i]))
    out = [0] * len(keys)
    for n, i in enumerate(order, 1):
        out[i] = n
    return out


def by_sort(sim, bis, mine=None):
    """One text for each sort, in spans the page shows one at a time: .bys in the Sim sort, .byc in the
    Score sort, and in the Score sort .bb (over the BiS pick) or .bm (over My gear) when the two differ.
    Without mine (no user's gear) the Score text is bis. Equal texts are the bare text."""
    score = bis if mine is None or mine == bis else f'<span class="bb">{bis}</span><span class="bm">{mine}</span>'
    return sim if sim == score else f'<span class="bys">{sim}</span><span class="byc">{score}</span>'


def fmt_hit(h):
    return ('%.1f' % h).rstrip('0').rstrip('.') + '% hit'


def fight_text(ctx):
    """What a list's score is measured on: its fight lengths, or the spec's "fight" words (a tank's bosses)."""
    return ctx.spec.get('fight') or f'{secs(ctx.dur)}, uses valued on a {secs(ctx.use_dur)} fight'


def secs(s):
    """A duration for page text: 170s."""
    return f'{s:g}s'


# ---------------------------------------------------------------- Auto Swap order (trinkets)
def prio_entries(lst, n_slots=2):
    """Auto Swap's BiS profile for a list, by BayovCore's rule (GearSwapProfiles buildKind,
    GearTrinkets cutOf) on the list's own order, with every item we can get on us.

    Answers (entries, cut). Each entry is {x, loss, when, sure}. The profile has an entry per item, one
    per condition that beats it, and one for "while on CD" when that ranks. An entry always counts
    (sure) when it has no condition and no use, or is the "while on CD" one. From `cut` on nothing ever
    goes on, because n_slots items above always count."""
    base, extra = [], []
    for x in lst:
        if x.get('avail') in ('out', 'skipped'):
            continue
        cd = x.get('cooldown')
        use = cd or x['id'] in swap_ids()  # a tank list measures no cooldown line, and a swap is worn for its use
        base.append({'x': x, 'loss': x['loss'], 'when': 'use ready' if use else 'always', 'sure': not use})
        for c in x.get('conditional') or []:
            if c['loss'] < x['loss']:
                extra.append({'x': x, 'loss': c['loss'], 'when': c['label'], 'sure': False})
        if cd and cd.get('rank') and cd['loss'] > x['loss']:
            extra.append({'x': x, 'loss': cd['loss'], 'when': 'while on CD', 'sure': True})
    extra.sort(key=lambda e: e['loss'])
    entries, k = [], 0
    for e in base:
        while k < len(extra) and extra[k]['loss'] < e['loss']:
            entries.append(extra[k])
            k += 1
        entries.append(e)
    entries += extra[k:]
    got, cut = set(), None
    for i, e in enumerate(entries):
        if len(got) >= n_slots:
            cut = i
            break
        if e['sure']:
            got.add(e['x']['id'])
    return entries, cut


def never_on(lst, n_slots=2):
    """Ids of the items Auto Swap can never put on: all their entries are below the cut."""
    entries, cut = prio_entries(lst, n_slots)
    above = {e['x']['id'] for e in entries[:cut]}
    return {x['id'] for x in lst} - above


# ---------------------------------------------------------------- rows that need the context
class Rows:
    """Row and chip HTML for one spec's list. Holds the context for item icons and qualities, the near
    BiS sets and the tooltips the rows use (self.tips: item and enchant tooltips by key)."""

    def __init__(self, ctx):
        self.ctx = ctx
        self.cfg = ctx.spec['bis']
        self.lst = ctx.list
        self.dps = ctx.list['dps']
        self.sets = ctx.sets
        self.best_set = best_sets(self.sets)
        self.fixes = note_fixes(ctx)
        self.mats = mats.Mats.load(ctx)
        self.set_words = self.cfg.get('set_words') or []
        self.rank_label = f'{ctx.spec["spec_label"]} {ctx.list.get("level", 60)} · {ctx.list["name"]}'
        self.unit = (ctx.spec.get('loss') or {}).get('unit', 'DPS')
        self.tips = {}
        for slot in set0_mismatches(self.lst, self.sets):
            ctx.log(f'WARNING: sets file set 0 {slot} is not the list picks')

    def ico(self, name):
        return f'icons/{name}.jpg'

    def item_icon(self, iid, size=28, tip=True):
        """An item's icon. With tip, the item's tooltip goes into self.tips (the row has its data-tip)."""
        if tip:
            self.item_tip(iid)
        return f'<img class="bi" src="{self.ico(self.ctx.item(iid)["icon"])}" alt="" loading="lazy" width="{size}" height="{size}">'

    def item_tip(self, iid):
        k = str(iid)
        if k not in self.tips:
            self.tips[k] = self.ctx.item_tip(iid)

    def q(self, iid):
        return self.ctx.item(iid)['q']

    def link(self, x):
        return (f'<a class="q{self.q(x["id"])}" href="https://www.wowhead.com/forever/item={x["id"]}" target="_blank" '
                f'rel="noopener">{esc(x["name"])}</a>')

    def src_line(self, x):
        return src_line(x, self.fixes)

    def sit_of(self, slot, x, is_pick):
        """The conditions a Situational BiS item wins (sitbis.py), or [] for one that is BiS already."""
        if is_pick or self.best_set.get((slot, x['id'])) is not None:
            return []
        return sitbis.wins(x)

    def chips(self, x, is_pick, slot=None, sit=None):
        out = []
        bset = self.best_set.get((slot, x['id'])) if slot else None
        if bset is not None:
            out.append(f'<button type="button" class="ch ch-bis bsb" data-set="{bset}" data-id="{x["id"]}" '
                       f'aria-haspopup="dialog" aria-expanded="false">BiS</button>')
        elif is_pick:
            out.append('<span class="ch ch-bis">BiS</span>')
        elif sit:
            out.append(sitbis.chip())
        if x['id'] in swap_ids():
            out.append('<span class="ch ch-swap">Swap</span>')
        av = x.get('avail')
        if av == 'doubtful':
            out.append('<span class="ch ch-doubt">Doubtful</span>')
        elif av == 'out':
            out.append('<span class="ch ch-out">Unavailable</span>')
        elif av == 'skipped':
            out.append('<span class="ch ch-skip">Skipped</span>')
        if any(w in x['name'] for w in self.set_words):
            out.append('<span class="ch ch-set">Set</span>')
        return ''.join(out)

    # ------------------------------------------------------------ enchants
    def ench_icon(self, x):
        """An enchant's icon: its item's (Arcanums, armor kits), else its spell's on Wowhead Forever.
        Wowhead's placeholder "temp" and a missing spell fall back to an armor kit or an engraving."""
        if x.get('item'):
            ic = self.ctx.item(x['item'])['icon']
            if ic != 'inv_misc_questionmark':
                return ic
        j = self.ctx.wowhead_spell(x['spell']) if x.get('spell') else None
        ic = (j or {}).get('icon')
        if ic and ic != 'temp':
            return ic
        return 'inv_misc_armorkit_18' if 'Armor Kit' in x['name'] else 'trade_engraving'

    def ench_tip(self, x):
        """An enchant's tooltip: Wowhead Forever's for its item (Arcanums, armor kits) or else its spell,
        with its reagents and the list's note dim under it. Without either, its name and effect."""
        note = '<br>'.join(esc(t) for t in self.mats.lines(x.get('spell'))
                           + [self.mats.tip_note(x.get('spell'), fix_note(x.get('note'), self.fixes))] if t)
        j = self.ctx.wowhead_item(x['item']) if x.get('item') else None
        if not (j and j.get('tooltip')) and x.get('spell'):
            j = self.ctx.wowhead_spell(x['spell'])
        if j and j.get('tooltip'):
            return j['tooltip'] + (f'<div class="dim" style="margin-top:6px">{note}</div>' if note else '')
        return (f'<b class="q1">{esc(x["name"])}</b><br><span class="q2">{esc(x.get("effect", ""))}</span>'
                + (f'<br><span class="dim">{note}</span>' if note else ''))

    def ench_rows(self, slot, lst, limit=None, score=None, worn=(), views=('under',)):
        """An enchant list's rows (the BiS tab's Enchants view and the Enchants tab). With a limit, rows
        past it start hidden under a "+N more" button.

        The BiS tab passes `score` (Scorer.enchant_score) and `worn` (the enchant IDs we wear in the slot),
        as BayovCore's Enchants pane has them. Each row then carries its list rank and its score
        and its place in the Score sort (data-ru, data-cu for each cap view), so the Sim and Score toggle
        reorders it like the items and its "#N" follows, and the enchant we wear gets a Worn badge. A row
        with no score (a proc) goes after the scored ones in Score order."""
        pk = ench_picks(lst)
        rows = []
        scores = [score(x) for x in lst] if score else None
        by_score = sort_places(scores, list(range(1, len(lst) + 1))) if score else None
        for n, x in enumerate(lst, 1):
            is_pick = x in pk
            tipkey = f'e:{slot}:{n - 1}'
            self.tips[tipkey] = self.ench_tip(x)
            delta = f'+{-x["loss"]:.1f} {self.unit}' if x['loss'] < 0 else f'−{x["loss"]:.1f} {self.unit}'
            place = '' if is_pick else (by_sort(f'#{n} · {delta}', f'#{by_score[n - 1]} · {delta}') if score else f'#{n} · {delta}')
            bits = [esc(x.get('effect', '')), place, esc(self.mats.row_note(x.get('spell'), fix_note(x.get('note'), self.fixes)))]
            right = dps_right(x['loss'], is_pick, self.unit, same=None)
            av = '<span class="ch ch-doubt">Doubtful</span>' if x.get('avail') == 'doubtful' else ''
            more = ' more' if limit is not None and n > limit and not is_pick else ''
            href = f'item={x["item"]}' if x.get('item') else f'spell={x["spell"]}'
            attrs = ''
            if score:
                sc = scores[n - 1]
                attrs = ''.join(f' data-r{vcode(v)}="{n}" data-c{vcode(v)}="{by_score[n - 1]}"' for v in views)
                right += f'<span class="sub2 sc">{f"Score {sc:.1f}" if sc is not None else "no score"}</span>'
            wc = '<span class="ch ch-worn">Worn</span>' if x['id'] in worn else ''
            rows.append(f'''<div class="br er{" pk" if is_pick else ""}{more}" data-tip="{tipkey}"{attrs}{" hidden" if more else ""}>
  <img class="bi" src="{self.ico(self.ench_icon(x))}" alt="" loading="lazy" width="28" height="28">
  <div class="nm"><div class="l1"><a class="q1" href="https://www.wowhead.com/forever/{href}" target="_blank" rel="noopener">{esc(x["name"])}</a>{'<span class="ch ch-bis">BiS</span>' if is_pick else ''}{av}{wc}</div><div class="l2">{' · '.join(b for b in bits if b)}</div></div>
  <div class="rt">{right}</div>
</div>''')
        hidden = sum(1 for r in rows if ' more"' in r)
        if hidden:
            rows.append(f'<button type="button" class="more-btn" aria-expanded="false">+{hidden} more</button>')
        return ''.join(rows)
