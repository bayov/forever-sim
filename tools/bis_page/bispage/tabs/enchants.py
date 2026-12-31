"""The Enchants tab: each enchantable slot's enchants ranked on the BiS set (BayovCore's
UpgradesEnchantsUI.lua). A slot opens to its pick and the next 3, the rest sit under "more". The header
shows the slot's BiS item and the gain of the best enchant over the pick (a tick when the pick is best).
The enchant tooltips are "e:<slot>:<n>" (shared with the BiS tab's Enchants views).
"""
from bispage import bislist
from bispage.bislist import esc

SHOWN = 3  # enchants shown under the pick before "more"


def build(ctx, tab_cfg):
    R = bislist.Rows(ctx)
    names = ctx.spec['bis']['slot_names']
    cells = {c['slot']: c for c in reversed(bislist.doll_cells(ctx.list)) if c.get('id')}
    secs = []
    for slot, lst in ctx.list['enchants'].items():
        c = cells.get(slot) or cells.get('mainhand')
        pk = bislist.ench_picks(lst)
        pkn = pk[0]['name'] if pk else ''
        best = min((x['loss'] for x in lst), default=0)
        right = f'<b class="gain good">+{-best:.1f} {R.unit}</b>' if best < -bislist.SAME else '<span class="tick" title="Best already">✓</span>'
        secs.append(f'''<div class="es">
  <button type="button" class="esh" aria-expanded="true"><span class="arw"></span>{R.item_icon(c["id"], 18, tip=False)}<span class="est">{names.get(slot, slot)}</span><span class="esn"><span class="q{R.q(c["id"])}">{esc(c["name"])}</span> · BiS {esc(pkn.replace("Enchant ", ""))}</span><span class="esr">{right}</span></button>
  <div class="esb">{R.ench_rows(slot, lst, limit=SHOWN)}</div>
</div>''')
    page = f'''<section id="enchants" role="tabpanel" aria-labelledby="tab-enchants" hidden>
  <div class="bw">
    <div class="bw-bar"><span class="bw-title">Enchants</span><span class="bw-status">{len(secs)} slots · ranked on the BiS set</span></div>
    <div class="bw-list">{''.join(secs)}</div>
  </div>
  <p class="bw-foot">Each slot shows the pick and the next {SHOWN}, the rest under "more". Green beats the pick.</p>
</section>'''
    return {'html': page, 'css': '', 'tips': R.tips, 'ranks': {}}
