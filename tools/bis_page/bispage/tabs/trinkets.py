"""The Trinkets tab: the list's trinkets ranked with their conditions (BayovCore's UpgradesBiSUI.lua
trinket list), and Auto Swap's priority order on the list's numbers (GearSwapProfiles, GearTrinkets).

Each row's second line has the trinket's rank with its use never pressed ("on cooldown") and with each
condition met, then the short source line from the list (bis_source.py). Trinkets that Auto Swap can never
put on are dimmed. The rank tooltips are "trinket:<n>".
"""
from bispage import bislist
from bispage.bislist import esc

SLOT = 'trinket'


def cond_line(x):
    """The conditions part of a row's second line: "on cooldown #22 · vs Orcs BiS", gold where BiS."""
    bits = []
    cd = x.get('cooldown')
    if cd:
        bits.append(f'on cooldown {"#" + str(cd["rank"]) if cd.get("rank") else ""}')
    for c in x.get('conditional') or []:
        word = bislist.cond_word(c)
        bits.append(f'<span class="{"gold" if word == "BiS" else ""}">{esc(c["label"])} {word}</span>')
    return ' · '.join(bits)


def rank_block(R, n, x, is_pick):
    """A trinket's tooltip rank rows: its rank, on cooldown and each condition."""
    rows = [f'<tr><td class="q">{esc(R.rank_label)}</td><th class="{"gold" if is_pick else ""}">'
            f'{esc(bislist.rank_text(n, x["loss"], is_pick, R.dps))}</th></tr>']
    cd = x.get('cooldown')
    if cd:
        rk = f'#{cd["rank"]} · ' if cd.get('rank') else ''
        rows.append(f'<tr><td class="dim indent">on cooldown</td><th class="dim">{rk}{R.pct(cd["loss"]):.1f}% behind</th></tr>')
    for c in x.get('conditional') or []:
        word = bislist.cond_word(c)
        rows.append(f'<tr><td class="dim indent">{esc(c["label"])}</td><th class="{"gold" if word == "BiS" else "dim"}">{word}</th></tr>')
    return '<div class="tt-rk"><table>' + ''.join(rows) + '</table></div>'


def never_text(n_slots):
    return f'Never goes on: {n_slots} trinkets above always count'


def item_rows(R, lst, ranks, n_slots):
    pk = bislist.picks_of(SLOT, lst)
    never = bislist.never_on(lst, n_slots)
    rows = []
    for n, x in enumerate(lst, 1):
        is_pick = x in pk
        key = f'{SLOT}:{n}'
        block = rank_block(R, n, x, is_pick)
        if x['id'] in never:
            block = block.replace('</table>', f'<tr><td class="dim" colspan="2">{never_text(n_slots)}</td></tr></table>')
        ranks[key] = block + bislist.src_tip(x)
        cond = cond_line(x)
        line2 = (f'<span class="cnd">{cond}</span><br>' if cond else '') + R.src_line(x)
        dim = ' out' if x.get('avail') in ('out', 'skipped') else ' never' if x['id'] in never else ''
        rows.append(f'''<div class="br{dim}{" pk" if is_pick else ""}" data-tip="{x["id"]}|{key}">
  <span class="rk">#{n}</span>{R.item_icon(x["id"])}
  <div class="nm"><div class="l1">{R.link(x)}{R.chips(x, is_pick)}</div><div class="l2">{line2}</div></div>
  <div class="rt">{bislist.gain_html(x["loss"], R.dps, is_pick, unit=R.unit)}</div>
</div>''')
    return ''.join(rows)


def prio_rows(R, lst, n_slots):
    entries, cut = bislist.prio_entries(lst, n_slots)
    rows = []
    for n, e in enumerate(entries, 1):
        x = e['x']
        if cut is not None and n - 1 == cut:
            rows.append(f'<div class="pcut">Nothing below goes on: {n_slots} trinkets above always count</div>')
        right = ('<b class="gain gold">BiS</b>' if abs(e['loss']) < bislist.SAME
                 else bislist.gain_html(e['loss'], R.dps, False, unit=R.unit))
        cls = ' never' if cut is not None and n - 1 >= cut else ''
        when = esc(e['when'])
        line2 = when if e['when'] == 'always' else f'<span class="cnd">{when}</span>'
        rows.append(f"""<div class="br{cls}" data-tip="{x["id"]}">
  <span class="rk">#{n}</span>{R.item_icon(x["id"])}
  <div class="nm"><div class="l1">{R.link(x)}{R.chips(x, False)}</div><div class="l2">{line2}</div></div>
  <div class="rt">{right}</div>
</div>""")
    return ''.join(rows)


def build(ctx, tab_cfg):
    R = bislist.Rows(ctx)
    lst = ctx.list['slots'][SLOT]
    n_slots = bislist.slot_count(SLOT)
    ranks = {}
    picks = ''.join(f'<div class="pn">BiS: <span class="q{R.q(p["id"])}">{esc(p["name"])}</span></div>'
                    for p in bislist.picks_of(SLOT, lst))
    status = f'{len(lst)} ranked · {n_slots} picks · ' + (
        ctx.spec.get('fight') or f'uses valued on a {bislist.secs(ctx.use_dur)} fight')
    page = f'''<section id="trinkets" role="tabpanel" aria-labelledby="tab-trinkets" hidden>
  <div class="bw">
    <div class="bw-bar"><span class="bw-title">Trinkets</span><span class="bw-status">{status}</span><div class="seg tseg" role="group" aria-label="View"><button type="button" class="on" data-view="items">Trinkets</button><button type="button" data-view="prio">Priority</button></div></div>
    <div class="bw-list">
      {picks}
      <div class="blist" data-view="items">{item_rows(R, lst, ranks, n_slots)}</div>
      <div class="blist" data-view="prio" hidden>{prio_rows(R, lst, n_slots)}</div>
    </div>
  </div>
  <p class="bw-foot">Line 2 gives each trinket's rank with its use never pressed (on cooldown) and with each condition met. Gold is BiS there. Dimmed trinkets never go on: {n_slots} trinkets above them always count. Priority is Auto Swap's order on the list's numbers. It wears the first {n_slots} whose condition holds.</p>
</section>'''
    return {'html': page, 'css': '', 'tips': R.tips, 'ranks': ranks}
