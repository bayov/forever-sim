"""Situational BiS (user, 2026-12-21), shared by the BiS, Plan and Raids tabs.

An item that beats or ties the BiS picks with one of its conditions met (a list entry's
`conditional` with loss <= 0, like Hand of Justice vs Dwarves) gets a "Sit. BiS" tag of its own.
The BiS tag and the BiS sets stay on the normal rank, because we can't know what we'll fight.
Items that are BiS already (a pick, or in a near BiS set) keep the BiS tag, and their winning
conditions show only in their rank lines.

The tag text, its color and the condition lines match BayovCore (UpgradesBiS.lua B.situational,
B.sitLine, B.SIT_COLOR).
"""
import html, json, os

TAG = 'Sit. BiS'
TITLE = 'Situational BiS'
CSS = ('.ch-sit { color: #d6a6ff; background: rgba(214,166,255,.14); }\n'
       '.sitc { color: #d6a6ff; }\n'
       '.gain.sitc { color: #d6a6ff; }\n')

esc = lambda s: html.escape(str(s), quote=True)


def wins(e):
    """The conditions an entry wins, as [(label, gain over the picks)], best first."""
    out, seen = [], set()
    for c in (e or {}).get('conditional') or []:
        if c.get('label') and c.get('loss') is not None and c['loss'] <= 0 and c['label'] not in seen:
            seen.add(c['label'])
            out.append((c['label'], -c['loss']))
    out.sort(key=lambda c: (-c[1], c[0]))
    return out


def line(c):
    label, gain = c
    return f'{label} · as good as BiS' if gain < 0.05 else f'{label} · +{gain:.1f} DPS over BiS'


def bis_ids(lst, list_path):
    """Ids that are BiS: the list's picks and every item of a near BiS set (<list>.sets.json)."""
    out = {x['id'] for v in lst['slots'].values() for x in v if x.get('bis')}
    sf = list_path.replace('.bis.json', '.sets.json')
    if sf.endswith('.sets.json') and os.path.exists(sf):
        for s in json.load(open(sf))['sets']:
            for v in s['items'].values():
                out |= set(v if isinstance(v, list) else [v])
    return out


def chip():
    return f'<span class="ch ch-sit">{TAG}</span>'


def conds_text(cs):
    """The conditions alone, for a row's second line: "vs Demons, vs Undead"."""
    return ', '.join(esc(c[0]) for c in cs)


def tip_html(cs, title=True):
    """Tooltip lines: the tag's name, then one line per condition."""
    head = f'<span class="sitc">{TITLE}</span><br>' if title else ''
    return head + '<br>'.join(esc(line(c)) for c in cs)
