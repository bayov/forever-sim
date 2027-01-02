"""The Consumables tab: consumables by slot for the BiS set, what each adds and what it costs.

Values: a pure stat consumable is its stats times the spec's stat weights (BayovCore's statweights.json, the
spec's weights_run). One with a proc, a use, damage or mana is simmed (the cons_sims step: the BiS request
with that slot changed). Uses per fight of one-use items come from the casts step, or from the config.

The gold model is BayovCore's (Goals.lua byGold and byBurst, Checklist.lua buffShare). A buff's hour costs
price x 3600 / (its length x the share of it we use), and it gains +DPS / base DPS x 100 %. A one-use
item's use is worth its extra damage / (base DPS x 36) hours of 1% DPS. The tab's slider is the gold one
1% DPS for an hour is worth to the reader, and each slot's sweet spot is the row with the most net gold.

Config (the spec's "consumables" object): slots (the slots, items and sim jobs file), items (the committed
research: sources, availability, prices; a file or a list of them, later ones on top), iters and casts_iters, hit_weight (the weights run's field for
Hit, when the set sits at the hit cap), zone_label, share (buff lengths and how much of a long buff we use),
gold_default (the slider's start), weights_file (in the wow repo).

For a list that isn't scored in DPS, or with presets: ah_prices (true: the build's auction prices for every
item sold there, so the research needs none), gold_points (the slider's gold is for this many points, not 1%
of a score whose zero is arbitrary), min_gain (the least gain that counts as one, over the sims' noise). In the
slots file, a slot's "lock" is the item the user settled on: it's the slot's sweet spot at any gold.
cur_from_request marks the consumables the preset's own request has, in place of each item's "cur".
"""
import json
import math
import re

from bispage import bench, core
from bispage.steps import casts as casts_step, cons_sims

esc = core.esc
AV_RANK = {'now': 0, 'doubtful': 1, 'out': 2}
KIND_WORD = {'ah': '', 'mats': ' mats', 'farm': ' farmed'}
CHIP = {'doubtful': '<span class="ch ch-doubt">Doubtful</span>', 'out': '<span class="ch ch-out">Out</span>'}
TICK = '<span class="tick" title="The list has it">✓</span>'
SHOWN = 5  # rows a slot shows before its "+N more" button


# ---------------------------------------------------------------- pure helpers

def stat_value(stats, weights, dps_per):
    """The DPS of a stat bundle by the stat weights (EP per stat, and DPS per EP)."""
    return sum(v * weights.get(k, 0) for k, v in stats.items()) * dps_per


def sim_value(sims, pair):
    """(DPS gained, its standard error) between two sims, the one with the item and the one without."""
    a, b = sims[pair[0]], sims[pair[1]]
    return a['dps'] - b['dps'], (a['se'] ** 2 + b['se'] ** 2) ** .5


def buff_secs(tooltip):
    """How long an item's buff lasts, from its tooltip's Use: and Equip: lines, or None."""
    use = ' '.join(re.sub(r'<[^>]+>', '', u) for u in re.findall(r'(?:Use|Equip): .*?</span>', tooltip or ''))
    unit = {'sec': 1, 'min': 60, 'minutes': 60, 'hour': 3600, 'hours': 3600, 'hr': 3600, 'hrs': 3600}
    m = [float(n) * unit[u] for n, u in re.findall(
        r'(?:[Ll]asts?(?: for)?|for(?: the next)?) (\d+(?:\.\d+)?) (sec|minutes|min|hours|hour|hrs|hr)\b', use)]
    return max(m) if m else None


def game_tip(tooltip):
    """(quality, lines) of an item's in-game tooltip (Wowhead Forever's tooltip HTML), without the name,
    item level, stack size and sell price."""
    import html as h
    q = re.search(r'<b class="q(\d)">', tooltip)
    t = re.sub(r'<div class="whtt-[^"]*">.*?</div>', '', tooltip, flags=re.S)
    t = re.sub(r'<span class="q whtt-extra[^"]*">.*?</span>', '', t, flags=re.S)
    t = re.sub(r'<!--nstart-->.*?<!--nend-->', '', t, flags=re.S)
    lines = []
    for part in re.split(r'<br ?/?>|</td></tr></table><table><tr><td>', t):
        txt = re.sub(r'\s+', ' ', h.unescape(re.sub(r'<[^>]+>', '', re.sub(r'<!--.*?-->', '', part))).replace('\xa0', ' ')).strip()
        if not txt:
            continue
        cls = 'q2' if 'class="q2"' in part else ('q' if 'class="q"' in part else '')
        lines.append(f'<span class="{cls}">{esc(txt)}</span>' if cls else esc(txt))
    return (int(q.group(1)) if q else 1), lines


def gold_line(gain, base, price, uses=None, secs=None, share=1.0, fight=None):
    """A row's line on the gold chart: net gold = worth x slope - cost, for worth the gold that 1% DPS for an
    hour is worth. A buff's slope is its gain in % and its cost is gold an hour. A one-use item's slope is
    the hours of 1% DPS one use is worth and its cost is its price. "needs" is the worth it pays from.
    None when it gains nothing or has no price."""
    if gain <= 0 or price is None:
        return None
    if uses is not None:
        gp = dict(slope=gain * fight / uses / (base * 36), cost=price, fight=price * uses)
    else:
        gp = dict(slope=gain / base * 100, cost=price * 3600 / (secs * share))
    gp['needs'] = gp['cost'] / gp['slope']
    return gp


def rate(g):
    """Gold for 1% DPS an hour as BayovCore writes it (Goals.lua rateText): rounded up, "0.37g", "14g"."""
    if g <= 0:
        return '0g'
    if g >= 100:
        return f'{math.ceil(g - 1e-9)}g'
    step = 10 if g >= 10 else 100
    return f'{math.ceil(g * step - 1e-6) / step:g}g'


def fmt_dps(x):
    return '+0' if abs(x) < 0.05 else f'{x:+.1f}'


def fmt_dpg(v):
    if v < 0.1:
        return '&lt;0.1'
    return f'{v:,.0f}' if v >= 10 else f'{v:.1f}'


def fmt_dur(secs):
    if secs >= 3600 and secs % 3600 == 0:
        return f'{secs // 3600:.0f}h'
    return f'{secs / 60:g} min' if secs >= 60 else f'{secs:g}s'


def fmt_g(g):
    if g is None:
        return None
    if g < 0.1:
        return '~0.1g'
    return f'~{g:.1f}g' if g < 10 else f'~{round(g)}g'


def short(name):
    """An elixir's short name for a slot line ("Elixir of the Mongoose" -> "Mongoose")."""
    return re.sub(r'^Elixir of (the )?', '', name)


def blocker_pick(blocker, stat_slots, best_row, min_gain=0.05):
    """The blocking slot's pick (say the 2% crit elixirs, each also its stat's elixir, so the one we pick takes
    that stat's slot): the row h (or None) with the most DPS from h plus the best picks of the stat slots it
    leaves open. Totals within 0.1 DPS count as tied, and the cheapest set wins."""
    def option(h):
        picked = [r for r in blocker['rows'] if r['id'] == h] + [best_row(stat_slots[k]) for k in stat_slots
                                                              if k != blocks.get(h)]
        picked = [r for r in picked if r]
        return (sum(r['dps'] for r in picked),
                sum(r['price_exact'] if r['price_exact'] is not None else math.inf for r in picked))

    blocks = {r['id']: r['blocks'] for r in blocker['rows']}
    opts = {h: option(h) for h in [None] + [r['id'] for r in blocker['rows'] if r['avail'] == 'now' and r['dps'] >= min_gain]}
    top = max(v[0] for v in opts.values())
    return min((h for h in opts if opts[h][0] >= top - 0.1), key=lambda h: (opts[h][1], -opts[h][0]))


# ---------------------------------------------------------------- data

def weights_of(ctx, cfg):
    run = json.load(open(ctx.wow_path(cfg.get('weights_file', 'bayovui/generated/statweights.json'))))[ctx.spec['weights_run']]
    w = dict(run['weights'])
    if cfg.get('hit_weight'):
        w['Hit'] = run[cfg['hit_weight']]
    return w, run['dpsPer']


def uses_of(it, slot, casts, fights):
    """(uses a fight, where the number comes from) of a one-use item, the mean over the list's fight lengths."""
    u = it.get('uses') or slot.get('uses')
    if not u:
        return 1.0, 'guess'
    if u.get('every'):
        return round(sum(math.ceil(f / u['every']) for f in fights) / len(fights), 2), u['src']
    key = f'spell:{u["spell"]}' if u.get('spell') else str(u.get('id', it['id']))
    return round(casts[u['job']].get(key, 0), 2), u.get('src', 'sim')


def research(ctx, cfg, ids):
    """{id: source, availability, price} from the research files, with the build's auction prices on top when
    ah_prices is on: every item the auction house sells takes its newest scan, and the rest keep their price."""
    info = {}
    for f in core.as_list(cfg['items']):
        info.update(json.load(open(ctx.path(f))))
    if cfg.get('ah_prices') and ctx.prices is not None:
        for i in ids:
            got = ctx.prices.of(i)
            if got:
                info[str(i)] = {**info.get(str(i), {}), 'price_g': round(got[0], 1), 'price_exact': got[0], 'price_date': got[1],
                                'price_kind': 'ah', 'price_how': ''}
    return info


def slot_rows(ctx, cfg, data):
    """Every slot with its rows valued and sorted, the picks made, and each row's gold line."""
    sims = ctx.step('cons_sims')
    casts = ctx.step('casts') if casts_step.cast_jobs(data) else {}
    by_weights = any(it.get(k) for s in data['slots'] for it in s['items'] for k in ('stats', 'zone_stats'))
    w, dps_per = weights_of(ctx, cfg) if by_weights else ({}, 0)
    info = research(ctx, cfg, [it['id'] for s in data['slots'] for it in s['items']])
    reqs = [r for r in (cons_sims.bis_request(ctx), bench.raid_request(ctx)) if r] if data.get('cur_from_request') else []
    min_gain = cfg.get('min_gain', 0.05)
    share = {'full_secs': 600, 'kept': 0.95, 'lost': 0.80, **cfg.get('share', {})}
    fights = bench.lengths(ctx)
    fight = sum(fights) / len(fights)
    base = cfg['gold_points'] * 100 if cfg.get('gold_points') else sims['base']['dps']

    def value(it, k):
        if it.get(k + 'sim'):
            return sim_value(sims, it[k + 'sim'])
        if k + 'stats' in it:
            return stat_value(it[k + 'stats'], w, dps_per), None
        return None, None

    slots = []
    for s in data['slots']:
        rows = []
        for it in s['items']:
            inf = info.get(str(it['id']), {})
            meta = ctx.item(it['id'])
            val, se = value(it, '')
            zone = value(it, 'zone_')[0]
            pg = inf.get('price_g')
            rows.append(dict(
                id=it['id'], name=meta['name'], icon=meta['icon'], what=it['what'], dps=round(val, 2),
                se=round(se, 2) if se is not None else None, zone=round(zone, 2) if zone is not None else None,
                method='sim' if it.get('sim') else 'weights', avail=inf.get('avail', 'doubtful'), why=inf.get('why', ''),
                source=inf.get('source', ''), price=pg,
                price_exact=(inf.get('price_exact') or pg or 0.01) if pg is not None else None,
                price_date=inf.get('price_date'), price_kind=inf.get('price_kind') or 'ah',
                price_how=inf.get('price_how', ''), note=it.get('note', ''),
                cur=any(cons_sims.in_request(r, data['jobs'][it['sim'][0]]) for r in reqs) if reqs and it.get('sim') else bool(it.get('cur')),
                blocks=it.get('blocks'), _it=it))
        rows.sort(key=lambda r: (-round(r['dps'], 1), AV_RANK[r['avail']]))
        now = sorted([r for r in rows if r['avail'] == 'now'], key=lambda r: (-round(r['dps'], 1), not r['cur'], r['price'] or 0))
        slots.append(dict(key=s['key'], title=s['title'], note=s.get('note', ''), rows=rows, use=bool(s.get('use')),
                          kept=bool(s.get('kept')), cfg=s, blocked_by=None,
                          best=now[0]['id'] if now and now[0]['dps'] >= min_gain else None))

    by_key = {d['key']: d for d in slots}
    blockers = [d for d in slots if any(r['blocks'] for r in d['rows'])]
    if len(blockers) > 1:
        raise SystemExit('consumables: only one slot may block others')
    blocker = blockers[0] if blockers else None
    if blocker:
        stat_slots = {k: by_key[k] for k in sorted({r['blocks'] for r in blocker['rows']})}
        pick = blocker_pick(blocker, stat_slots, lambda d: next((r for r in d['rows'] if r['id'] == d['best']), None), min_gain)
        blocker['best'] = pick
        if pick:
            bd = by_key[next(r['blocks'] for r in blocker['rows'] if r['id'] == pick)]
            bd['best'], bd['blocked_by'] = None, pick
    for d in slots:
        b = next((r for r in d['rows'] if r['id'] == d['best']), None)
        d['best_dps'] = round(b['dps'], 2) if b else 0
        d['blocked_name'] = next(r['name'] for r in blocker['rows'] if r['id'] == d['blocked_by']) if d['blocked_by'] else None
        cur = next((r for r in d['rows'] if r['cur']), None)
        d['cur'] = cur['id'] if cur else None
        d['differs'] = d['cur'] != d['best']
        for r in d['rows']:
            if d['use']:
                r['uses'], r['uses_src'] = uses_of(r['_it'], d['cfg'], casts, fights)
                r['gp'] = gold_line(r['dps'], base, r['price_exact'], uses=r['uses'], fight=fight)
            else:
                tip = (ctx.wowhead_item(r['id']) or {}).get('tooltip', '')
                secs = buff_secs(tip)
                r['secs'], r['secs_src'] = (secs, 'Forever tooltip') if secs else (3600, 'guess')
                r['share'] = 1 if r['secs'] < share['full_secs'] else (share['kept'] if d['kept'] else share['lost'])
                r['gp'] = gold_line(r['dps'], base, r['price_exact'], secs=r['secs'], share=r['share'])
    return slots, base


def order(slots, data):
    """The slots in the order of BayovCore's consumes checklist (groups): its sections, and its rows in each. A
    slot it has no row for goes after its group's rows (extra), or into the last group."""
    pos = {k: (gi, ri) for gi, (_, keys) in enumerate(data['groups']) for ri, k in enumerate(keys)}
    last = len(data['groups']) - 1
    for i, d in enumerate(slots):
        d['group'], d['_o'] = pos[d['key']] if d['key'] in pos else (data['extra'].get(d['key'], last), 1000 + i)
        d['title'] = data.get('bc_names', {}).get(d['key'], d['title'])
    return sorted(slots, key=lambda d: (d['group'], d['_o']))


# ---------------------------------------------------------------- page

def head_sub(d):
    best = next((r for r in d['rows'] if r['id'] == d['best']), None)
    cur = next((r for r in d['rows'] if r['id'] == d['cur']), None)
    if best:
        sub = f'<span class="gold">{esc(best["name"])}</span> {fmt_dps(best["dps"])}'
        if cur and cur is not best:
            sub += f' · list has {esc(cur["name"])}'
        elif not cur:
            sub += ' · not in the list'
    elif d['blocked_name']:
        sub = 'Taken by ' + esc(short(d['blocked_name'])) + (f' · list has {esc(cur["name"])}' if cur else '')
    else:
        sub = 'Nothing worth it' + (f' · list has {esc(cur["name"])}' if cur else '')
    return sub


def gain_html(g, is_best, pe, unit):
    h = f'<b class="gain {"gold" if is_best else "" if g >= 0.05 else "bad"}">{fmt_dps(g)}</b>'
    if pe and g >= 0.05:
        h += f'<span class="dpg">{fmt_dpg(g / pe)} {unit}/g</span>'
    return h


def row_tip(ctx, d, r, by_key, unit, zone_label, goal_txt):
    j = ctx.wowhead_item(r['id'])
    if j and j.get('tooltip'):
        q, lines = game_tip(j['tooltip'])
        # The in-game tooltip first, then what the page measured.
        tip = (f'<b class="q{q}">{esc(r["name"])}</b>' + ''.join('<br>' + x for x in lines)
               + f'<span class="tsep"></span><span class="q">{esc(r["what"])}</span>')
    else:
        tip = f'<b class="q1">{esc(r["name"])}</b><br><span class="q">{esc(r["what"])}</span>'
    val = f'{fmt_dps(r["dps"])} {unit} by ' + ('sim' + (f' ±{r["se"]:.1f}' if r['se'] else '') if r['method'] == 'sim'
                                              else 'stat weights')
    if r['zone'] is not None:
        val += f' · {zone_label} {fmt_dps(r["zone"])}'
    tip += f'<br>{val}'
    why = [x for x in (r['note'], f'Blocks {by_key[r["blocks"]]["title"]}' if r['blocks'] else '') if x]
    if why:
        tip += '<br><span class="dim">' + esc(' · '.join(why)) + '</span>'
    src = [x for x in (r['source'], r['why'] if r['avail'] != 'now' else '') if x]
    if src:
        tip += '<br><span class="dim">' + esc(' · '.join(src)) + '</span>'
    if r['price'] is not None:
        if r['price_kind'] == 'ah':
            tip += f'<br><span class="dim">AH {fmt_g(r["price"])} on {esc(r["price_date"])}</span>'
        else:
            tip += (f'<br><span class="dim">{fmt_g(r["price"])}{KIND_WORD[r["price_kind"]]} · {esc(r["price_how"])}'
                    + (f' · AH on {esc(r["price_date"])}' if r['price_date'] else '') + '</span>')
    if r['gp']:
        if d['use']:
            m = f'{r["uses"]:g} uses a fight ({r["uses_src"]}) · ~{r["gp"]["fight"]:.2f}g a fight'
        else:
            m = f'Lasts {fmt_dur(r["secs"])} · {r["share"] * 100:.0f}% of it used · ~{r["gp"]["cost"]:.2f}g an hour'
        tip += f'<br><span class="dim">Pays from {rate(r["gp"]["needs"])} for {goal_txt} an hour · {m}</span>'
    elif r['price'] is None and r['dps'] >= 0.05:
        tip += '<br><span class="dim">No price, so never the sweet spot</span>'
    return tip


def slot_html(ctx, sid, d, by_key, tips, unit, zone_label, goal_txt):
    best = next((r for r in d['rows'] if r['id'] == d['best']), None)
    hicon = (best or d['rows'][0])['icon']
    sub = head_sub(d) + '<span class="ssn"></span>'
    tick = TICK if not d['differs'] else ''
    rows_html = []
    for i, r in enumerate(d['rows']):
        key = f'c:{d["key"]}:{r["id"]}'
        price = fmt_g(r['price'])
        l2 = [esc(r['what'])]
        if r['zone'] is not None and abs(r['zone']) >= 0.05:
            l2.append(f'{zone_label} {fmt_dps(r["zone"])} {unit}')
        if r['blocks']:
            l2.append(f'Blocks {by_key[r["blocks"]]["title"]}')
        if price:
            l2.append(price + KIND_WORD[r['price_kind']])
        l2 = ' · '.join(l2)
        if r['gp']:
            l2 += f' · <span class="pf">Pays from {rate(r["gp"]["needs"])}</span>'
        chips = CHIP.get(r['avail'], '')
        if r['id'] == d['best']:
            chips += '<span class="ch ch-bis">Best</span>'
        if r['cur']:
            chips += '<span class="ch ch-set">In list</span>'
        if r['gp'] and r['avail'] == 'now':
            chips += f'<span class="ch ch-ss" hidden>{"Locked" if r["id"] == d["cfg"].get("lock") else "Sweet spot"}</span>'
        gain = gain_html(r['dps'], r['id'] == d['best'], r['price_exact'], unit)
        cls = 'br er' + (' out' if r['avail'] == 'out' else '') + (' more' if i >= SHOWN else '')
        rows_html.append(f'<div class="{cls}" data-tip="{key}" data-id="{r["id"]}"{" hidden" if i >= SHOWN else ""}>\n'
                         f'  <img class="bi" src="icons/{r["icon"]}.jpg" alt="" loading="lazy" width="28" height="28">\n'
                         f'  <div class="nm"><div class="l1"><a class="q1" href="https://www.wowhead.com/forever/item={r["id"]}" target="_blank" rel="noopener">{esc(r["name"])}</a>{chips}</div><div class="l2">{l2}</div></div>\n'
                         f'  <div class="rt">{gain}</div>\n</div>')
        tips[key] = row_tip(ctx, d, r, by_key, unit, zone_label, goal_txt)
    more = len(d['rows']) - SHOWN
    if more > 0:
        rows_html.append(f'<button type="button" class="more-btn" aria-expanded="false">+{more} more</button>')
    note = f'<div class="cnote2">{esc(d["note"])}</div>' if d['note'] else ''
    tb = f' data-tb="{esc(short(d["blocked_name"]))}"' if d['blocked_name'] else ''
    return f'''<div class="es{' blk' if d['blocked_by'] else ''}" data-slot="{d["key"]}"{tb}>
  <button type="button" class="esh" aria-expanded="true"><span class="arw"></span><img class="bi" src="icons/{hicon}.jpg" alt="" loading="lazy" width="18" height="18"><span class="est">{esc(d["title"])}</span><span class="esn">{sub}</span><span class="esr">{tick}</span></button>
  <div class="esb">{note}{"".join(rows_html)}</div>
</div>'''


def gp_data(slots):
    """What the slider's script needs: each slot's priced rows on the gold chart (s slope, c cost, f gold a
    fight), its Best row, and the DPS each row adds. Rows of the blocking slot carry the stat slot they block
    (b) and a short name (sn) for that slot's line."""
    out = []
    for d in slots:
        rows = []
        for r in d['rows']:
            if not r['gp']:
                continue
            x = dict(id=r['id'], name=r['name'], now=r['avail'] == 'now', d=round(r['dps'], 2), s=r['gp']['slope'],
                     c=r['gp']['cost'], f=r['gp'].get('fight', 0))
            if r['blocks']:
                x.update(b=r['blocks'], sn=short(r['name']))
            rows.append(x)
        out.append(dict(key=d['key'], use=d['use'], best=d['best'], rows=rows,
                        **({'lock': d['cfg']['lock']} if d['cfg'].get('lock') else {})))
    return dict(slots=out)


def goal(cfg, unit):
    """What the slider's gold buys: "1% DPS", or "10 pts" with gold_points."""
    return f'{cfg["gold_points"]} {unit}' if cfg.get('gold_points') else f'1% {unit}'


def scoped(js, sid, preset):
    """The tab's script for one preset of several: its ids get the preset's name, it finds rows only in the
    preset's part of the page, and a new gold value reaches the other presets."""
    if not preset:
        return js
    js = js.replace(f"'#{sid} .", f"'#{sid} .preset[data-preset=\"{preset}\"] .")
    for i in ('cs-gp-data', 'cs-range', 'cs-val', 'cs-live'):
        js = js.replace(f"'{i}'", f"'{i}-{preset}'")
    return js.replace('  set(w);\n', '''  set(w);
  range.addEventListener('input', tell); box.addEventListener('change', tell);
  function tell() { document.dispatchEvent(new CustomEvent('cs-gold', { detail: { w: w, from: range } })); }
  document.addEventListener('cs-gold', function (e) { if (e.detail.from !== range) set(e.detail.w); });
''')


def build(ctx, tab_cfg):
    sid = tab_cfg['id']
    cfg = {**ctx.spec['consumables'], **{k: v for k, v in tab_cfg.items() if k not in ('id', 'label')}}
    unit = ctx.spec.get('loss', {}).get('unit', 'DPS')
    zone_label = cfg.get('zone_label', 'Zone')
    preset = ctx.spec.get('key')
    data = json.load(open(ctx.path(cfg['slots'])))
    slots, _ = slot_rows(ctx, cfg, data)
    by_key = {d['key']: d for d in slots}
    slots = order(slots, data)
    tips, blocks, shown = {}, [], None
    for d in slots:
        if d['group'] != shown:
            shown = d['group']
            blocks.append(f'<div class="esg">{esc(data["groups"][shown][0])}</div>')
        blocks.append(slot_html(ctx, sid, d, by_key, tips, unit, zone_label, goal(cfg, unit)))
    total = sum(d['best_dps'] for d in slots)
    n_diff = sum(1 for d in slots if d['differs'] and d['best'])
    status = f'{len(slots)} slots · most {unit} +{total:.0f} · {n_diff} picks differ from the list'
    gold = cfg.get('gold_default', 4)
    lbl = f'Gold per {goal(cfg, unit)} an hour'
    gp = json.dumps(gp_data(slots), separators=(',', ':')).replace('</', '<\\/')
    js = JS.replace('#consumables', '#' + sid).replace('__GOLD__', json.dumps(gold)).replace('__UNIT__', unit)
    js, at = scoped(js, sid, preset), f'-{preset}' if preset else ''
    html = f'''<section id="{sid}" role="tabpanel" aria-labelledby="tab-{sid}" hidden>
  <div class="bw">
    <div class="bw-bar"><span class="bw-title">{esc(cfg.get('title', tab_cfg.get('label', 'Consumables')))}</span><span class="bw-status" id="cs-live{at}"></span><span class="bw-status">{status}</span></div>
    <div class="cs-gp"><label for="cs-range{at}">{lbl}</label><input type="range" id="cs-range{at}" min="0" max="1000" step="1" aria-label="{lbl}"><span class="cs-boxw"><input class="cs-box" id="cs-val{at}" type="text" inputmode="decimal" aria-label="{lbl}, in gold" value="{gold:g}"><span>g</span></span></div>
    <div class="bw-list">{"".join(blocks)}</div>
  </div>
  <script type="application/json" id="cs-gp-data{at}">{gp}</script>
  <script>{js}</script>
</section>'''
    return {'html': html, 'css': CSS.replace('#consumables', '#' + sid), 'tips': tips, 'ranks': {}}


JS = '''(function () {
  var D = JSON.parse(document.getElementById('cs-gp-data').textContent);
  // The reader's value is kept by the start value, so a new start reaches a page they had open before.
  var KEY = 'consGoldPer1Dps:__GOLD__', LO = 0.05, HI = 50, range = document.getElementById('cs-range'), box = document.getElementById('cs-val');
  var live = document.getElementById('cs-live');
  function toT(v) { return Math.round(1000 * Math.log(v / LO) / Math.log(HI / LO)); }
  function nice(v) { return Number(v.toPrecision(2)); }
  function gold(g) { return g < 10 ? g.toFixed(1) + 'g' : Math.round(g) + 'g'; }
  function sweet(sl, w) {
    var best = null, bn = 0, bs = 0, lk = sl.lock && sl.rows.find(function (r) { return r.id === sl.lock && r.s != null; });
    if (lk) return { r: lk, net: w * lk.s - lk.c, c: lk.c };
    sl.rows.forEach(function (r) {
      if (!r.now || r.s == null) return;
      var net = w * r.s - r.c;
      if (net >= 0 && (!best || net > bn || (net === bn && r.s > bs))) { best = r; bn = net; bs = r.s; }
    });
    return best ? { r: best, net: bn, c: best.c } : null;
  }
  // The blocking slot (the crit elixirs) takes its stat's elixir slot. For each of its rows that pays (or
  // none), add its net to the best nets of the stat slots it leaves open. The most net wins, ties to the
  // least gold.
  var bySlot = {}, blkSl = null, statKeys = {};
  D.slots.forEach(function (sl) { bySlot[sl.key] = sl; if (sl.rows.some(function (r) { return r.b; })) blkSl = sl; });
  if (blkSl) blkSl.rows.forEach(function (r) { statKeys[r.b] = 1; });
  function blockPick(w) {
    if (!blkSl) return { r: null, blk: null };
    var cands = [null], best = null, bn = 0, bc = 0;
    blkSl.rows.forEach(function (r) { if (r.now && r.s != null && w * r.s - r.c >= 0) cands.push(r); });
    cands.forEach(function (h) {
      var net = h ? w * h.s - h.c : 0, cost = h ? h.c : 0;
      Object.keys(statKeys).forEach(function (k) {
        if (h && h.b === k || !bySlot[k]) return;
        var ss = sweet(bySlot[k], w);
        if (ss) { net += ss.net; cost += ss.c; }
      });
      if (best === null || net > bn + 1e-9 || (Math.abs(net - bn) <= 1e-9 && cost < bc)) { best = { r: h, blk: h ? h.b : null }; bn = net; bc = cost; }
    });
    return best;
  }
  function update(w) {
    var dps = 0, hour = 0, fight = 0, cp = blockPick(w);
    D.slots.forEach(function (sl) {
      var el = document.querySelector('#consumables .es[data-slot="' + sl.key + '"]');
      if (!el) return;
      var blocked = cp.blk === sl.key, ss = sl === blkSl ? cp.r : blocked ? null : (sweet(sl, w) || {}).r || null;
      var byId = {}, best = sl.best;
      el.classList.toggle('blk', blocked);
      sl.rows.forEach(function (r) { byId[r.id] = r; });
      if (ss) { dps += ss.d; if (sl.use) fight += ss.f; else hour += ss.c; }
      el.querySelectorAll('.br[data-id]').forEach(function (row) {
        var r = byId[row.dataset.id], on = !!(ss && r === ss);
        var chip = row.querySelector('.ch-ss'); if (chip) chip.hidden = !on;
        row.classList.toggle('ssk', on);
        row.querySelectorAll('.pf').forEach(function (pf) {
          if (!r || r.s == null) return;
          var ok = r.c / r.s <= w; pf.classList.toggle('pf-ok', ok); pf.classList.toggle('pf-no', !ok);
        });
        row.classList.toggle('cs-ss', on);
      });
      var hn = el.querySelector('.ssn');
      if (hn) {
        if (blocked) hn.textContent = best === null && el.dataset.tb === cp.r.sn ? '' : ' · sweet spot taken by ' + cp.r.sn;
        else if (ss && sl.lock === ss.id) hn.innerHTML = ' · <span class="ssg">locked</span>';
        else if (ss) hn.innerHTML = ss.id === best ? ' · <span class="ssg">sweet spot too</span>' : ' · sweet spot <span class="ssg"></span>';
        else hn.textContent = sl.rows.some(function (r) { return r.now; }) && best ? ' · nothing pays' : '';
        if (!blocked && ss && ss.id !== best) hn.querySelector('.ssg').textContent = ss.name;
      }
      var btn = el.querySelector('.more-btn');
      if (btn && btn.getAttribute('aria-expanded') !== 'true') {
        var hid = 0;
        el.querySelectorAll('.br.more').forEach(function (row) { row.hidden = !row.classList.contains('cs-ss'); if (row.hidden) hid++; });
        btn.textContent = '+' + hid + ' more'; btn.hidden = hid === 0;
      }
    });
    live.textContent = 'Sweet spots +' + Math.round(dps) + ' __UNIT__ · ~' + gold(hour) + ' an hour' + (fight > 0 ? ' + ~' + gold(fight) + ' a fight' : '');
  }
  var w = __GOLD__;
  try { var sv = parseFloat(localStorage.getItem(KEY)); if (sv >= LO && sv <= HI) w = sv; } catch (e) {}
  function set(v, from) {
    w = Math.min(HI, Math.max(LO, v));
    if (from !== 'range') range.value = toT(w);
    if (from !== 'box') box.value = w;
    try { localStorage.setItem(KEY, String(w)); } catch (e) {}
    update(w);
  }
  range.addEventListener('input', function () { set(nice(LO * Math.pow(HI / LO, range.value / 1000)), 'range'); box.value = w; });
  box.addEventListener('change', function () { var v = parseFloat(box.value); if (v > 0) set(nice(v)); else box.value = w; });
  document.querySelectorAll('#consumables .more-btn').forEach(function (b) { b.addEventListener('click', function () { update(w); }); });
  set(w);
})();'''

CSS = '''/* consumables */
.dpg { font-size: 10px; color: var(--w-dim); font-variant-numeric: tabular-nums; white-space: nowrap; }
.cnote2 { font-size: 11px; color: var(--w-dim); padding: 0 0 3px 6px; }
#consumables .esn { white-space: normal; }
.cs-gp { display: flex; flex-wrap: wrap; align-items: center; gap: 6px 10px; padding: 8px 12px; border-bottom: 1px solid var(--w-edge); font-size: 12px; color: var(--w-sub); }
.cs-gp input[type=range] { flex: 1 1 100px; min-width: 90px; max-width: 360px; margin: 0; accent-color: var(--w-gold); }
.cs-boxw { display: inline-flex; align-items: center; gap: 3px; color: var(--w-dim); }
.cs-box { width: 56px; font: inherit; font-variant-numeric: tabular-nums; color: var(--w-fg); background: var(--w-panel); border: 1px solid var(--w-box); border-radius: 2px; padding: 2px 5px; text-align: right; }
.cs-box:focus-visible { outline: 2px solid var(--w-accent); outline-offset: 1px; }
.pf { white-space: nowrap; }
.pf-ok { color: var(--w-good); }
.pf-no { color: var(--w-bad); opacity: .7; }
.ch-ss { color: var(--w-good); background: rgba(92,219,143,.12); }
#consumables .br.ssk { background: rgba(92,219,143,.07); box-shadow: inset 3px 0 0 var(--w-good); }
.ssg { color: var(--w-good); }
#consumables .es.blk .br { opacity: .45; }
#consumables .esg { margin: 18px 0 6px; padding: 7px 10px; font-size: 12.5px; font-weight: 700; letter-spacing: .08em; text-transform: uppercase; color: #7ab8ff; background: rgba(90, 166, 255, .12); border-left: 3px solid #5aa6ff; border-radius: 3px; }
#consumables .esg:first-child { margin-top: 6px; }
'''
