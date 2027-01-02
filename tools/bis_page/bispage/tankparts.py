"""What a tank list's items do to survival, threat and own damage (<list>.parts.json, tank_parts.py): a line
under each item, rows in its tooltip, and the set's own numbers in its stats. A list without the file, a DPS
list or a tank's that wasn't measured, shows none of it."""
import json
import os

from bispage.core import esc

# (the line's word, the tooltip's words, the set's label, whether more is better)
PARTS = [('Healing', 'Healing needed (HPS)', 'Healing needed', False),
         ('Threat', 'Safe raider DPS', 'Safe raider DPS', True),
         ('DPS', 'Your DPS', 'Your DPS', True)]


def key(e):
    return f'{e["id"]}:{e["suffix"]}' if e.get('suffix') else str(e['id'])


def load(ctx):
    """{'base': {...}, 'items': {key: [healing, safeDps, dps]}}, or None."""
    path = (getattr(ctx, 'list_path', None) or '').replace('.bis.json', '.parts.json')
    if not path.endswith('.parts.json') or not os.path.exists(path):
        return None
    d = json.load(open(path))
    return {'base': d['base'], 'items': {k: v for rows in d['slots'].values() for k, v in rows.items()}}


def signed(v):
    r = round(v)
    return f'+{r}' if r > 0 else f'\u2212{-r}' if r < 0 else '0'


def tone(v, more):
    return 'dim' if round(v) == 0 else 'good' if (v > 0) == more else 'bad'


def line(parts, e):
    v = parts and not e.get('bis') and parts['items'].get(key(e))
    if not v:
        return ''
    return '<div class="l2 pts">' + ' · '.join(
        f'{w} <span class="{tone(x, more)}">{signed(x)}</span>' for (w, _, _, more), x in zip(PARTS, v)) + '</div>'


def tip_rows(parts, e):
    """The tooltip's rows: each part's change against the BiS set."""
    v = parts and not e.get('bis') and parts['items'].get(key(e))
    return [f'<tr><td class="dim indent">{esc(w)}</td><th class="{tone(x, more)}">{signed(x)}</th></tr>'
            for (_, w, _, more), x in zip(PARTS, v)] if v else []


def sheet(parts):
    """The set's numbers, a mean over the bosses, first in its stats."""
    if not parts:
        return []
    return [f'<div class="ss"><span>{esc(label)}</span><b>{parts["base"][k]:.0f}{" HPS" if k == "healing" else ""}</b></div>'
            for (_, _, label, _), k in zip(PARTS, ('healing', 'safeDps', 'dps'))]


CSS = """/* A tank item's survival, threat and DPS */
.pts span { font-variant-numeric: tabular-nums; }
#tt .tt-rk th.good { color: #5cdb8f; } #tt .tt-rk th.bad { color: #ff8a80; }
"""
