"""A spec with presets (a tank's Balanced, Max threat and Max survival) on one page: each tab is built once per
preset, and a selector over the tabs shows one preset at a time.

The tab modules don't know about it. build() runs a module on each preset's own context, takes its section's
inside, and gives its tooltip keys the preset's prefix so two presets' "p:head:1" don't meet. Item tooltips
(plain IDs) are the same in every preset, so they stay shared.
"""
import re

from bispage.core import esc

KEY = re.compile(r'data-tip="(\d+\|)?([^"|\d][^"|]*)"')


def prefix(html, key):
    """The html with every tooltip key but the item IDs under the preset: "123|p:head:1" is "123|<key>/p:head:1"."""
    return KEY.sub(lambda m: f'data-tip="{m.group(1) or ""}{key}/{m.group(2)}"', html)


def inside(html):
    """(opening tag, contents) of a tab's <section>."""
    m = re.match(r'\s*(<section [^>]*>)(.*)</section>\s*$', html, re.S)
    if not m:
        raise ValueError('a tab with presets needs one <section> around its html')
    return m.group(1), m.group(2)


def build(ctx, tab, mod):
    tips, ranks, css, parts, head = {}, {}, '', [], ''
    for i, (p, c) in enumerate(ctx.presets()):
        r = mod.build(c, tab)
        head, body = inside(r['html'])
        parts.append(f'<div class="preset" data-preset="{esc(p["key"])}"{" hidden" if i else ""}>{prefix(body, p["key"])}</div>')
        for k, v in (r.get('tips') or {}).items():
            tips[k if str(k).isdigit() else f'{p["key"]}/{k}'] = v
        for k, v in (r.get('ranks') or {}).items():
            ranks[f'{p["key"]}/{k}'] = v
        css = r.get('css') or css
    return {'html': head + ''.join(parts) + '</section>', 'css': css, 'tips': tips, 'ranks': ranks}


def selector(ctx):
    btns = ''.join(f'<button type="button" data-v="{esc(p["key"])}" aria-pressed="{"false" if i else "true"}"'
                   f'{"" if i else " class=" + chr(34) + "on" + chr(34)}>{esc(p["label"])}</button>'
                   for i, (p, _) in enumerate(ctx.presets()))
    return f'<div class="seg presets" role="group" aria-label="Preset">{btns}</div>\n'


CSS = """/* presets */
.presets { align-self: flex-start; }
.preset { display: flex; flex-direction: column; gap: 12px; }
.preset[hidden] { display: none; }
"""

# The page's own script keeps the cap and sort choice on the first BiS window (data-hit, data-sort) and marks
# only the clicked doll cell. This copies both to the other presets, so the choices and the open slot stay
# when the preset changes.
SCRIPT = """
<script>
(function () {
  var seg = document.querySelector('.presets'), wins = document.querySelectorAll('#bis .bw');
  if (!seg) return;
  function show(v) {
    document.querySelectorAll('.preset').forEach(function (d) { d.hidden = d.dataset.preset !== v; });
    seg.querySelectorAll('button').forEach(function (b) {
      b.classList.toggle('on', b.dataset.v === v); b.setAttribute('aria-pressed', b.dataset.v === v);
    });
  }
  seg.addEventListener('click', function (e) { var b = e.target.closest('button'); if (b) show(b.dataset.v); });
  if (wins.length > 1) new MutationObserver(function () {
    for (var i = 1; i < wins.length; i++) ['hit', 'sort'].forEach(function (k) {
      if (wins[0].dataset[k]) wins[i].dataset[k] = wins[0].dataset[k];
    });
  }).observe(wins[0], { attributes: true, attributeFilter: ['data-hit', 'data-sort'] });
  function mark(at) {
    document.querySelectorAll('#bis .doll').forEach(function (d) {
      d.querySelectorAll('.cell[data-slot]').forEach(function (c, i) { c.classList.toggle('sel', i === at); });
    });
  }
  document.addEventListener('click', function (e) {
    var c = e.target.closest('#bis .doll .cell[data-slot]');
    if (c && !c.classList.contains('empty')) mark(Array.prototype.indexOf.call(c.closest('.doll').querySelectorAll('.cell[data-slot]'), c));
  });
  window.addEventListener('DOMContentLoaded', function () { mark(0); });
})();
</script>
"""
