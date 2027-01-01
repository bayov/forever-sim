"""Puts the tabs into template/page.html and writes the upload folder."""
import importlib
import json
import os
import re

from bispage import core, icons, presets


def status_line(ctx):
    """The header's status line: the spec's `status` with the list's numbers filled in. {presets} is each
    preset's name and number."""
    lst = ctx.list
    if ctx.spec.get('presets'):
        return ctx.spec['status'].format(presets=' · '.join(f'{p["label"]} {c.list["dps"]:.0f}' for p, c in ctx.presets()))
    return ctx.spec['status'].format(dps=f"{lst['dps']:.1f}", dur=ctx.dur, use_dur=ctx.use_dur)


def tab_button(t, first):
    return (f'    <button type="button" role="tab" id="tab-{t["id"]}" aria-controls="{t["id"]}" '
            f'aria-selected="{"true" if first else "false"}">{core.esc(t["label"])}</button>')


def build_tabs(ctx, only=None):
    """Runs every tab of the spec in order. Returns [(tab config, result)]. A tab sees the tips and
    ranks of the tabs before it in ctx.tips and ctx.ranks."""
    out = []
    for t in ctx.spec['tabs']:
        if only and t['id'] not in only:
            continue
        mod = importlib.import_module(f'bispage.tabs.{t.get("module", t["id"])}')
        ctx.log(f'tab {t["id"]}')
        r = presets.build(ctx, t, mod) if ctx.spec.get('presets') else mod.build(ctx, t)
        ctx.tips.update(r.get('tips') or {})
        ctx.ranks.update(r.get('ranks') or {})
        out.append((t, r))
    return out


def search_tag(ctx):
    """The artifact's search description, for a spec that has one ("search": what the page is, for its viewers)."""
    t = ctx.spec.get('search')
    return f'\n<meta name="claude:search" content="{core.esc(t)}">' if t else ''


def assemble(ctx, tabs):
    """The page HTML and tips.json for the tabs, icons still as icons/<name>.jpg."""
    tpl = open(os.path.join(core.TOOL, 'template', 'page.html')).read()
    title = ctx.spec['title']
    css = ''.join(r.get('css') or '' for _, r in tabs)
    sections = '\n'.join(r['html'] for _, r in tabs)
    if ctx.spec.get('presets'):
        css += presets.CSS
        sections = presets.selector(ctx) + sections + presets.SCRIPT
    buttons = '\n'.join(tab_button(t, i == 0) for i, (t, _) in enumerate(tabs))
    page = (tpl.replace('{{TITLE}}</title>', core.esc(title) + '</title>' + search_tag(ctx)).replace('{{H1}}', core.esc(title))
            .replace('{{STATUS}}', core.esc(status_line(ctx))).replace('{{TABS}}', buttons)
            .replace('{{TAB_CSS}}', css).replace('{{SECTIONS}}', sections))
    # the first tab is the open one
    first = tabs[0][0]['id']
    page = re.sub(rf'(<section id="{first}"[^>]*?) hidden>', r'\1>', page, count=1)
    return page, {'tips': ctx.tips, 'ranks': ctx.ranks}


def write(ctx, out_dir, page, tips, live_files=None):
    """Writes index.html, tips.json, icons.css and manifest.json into out_dir."""
    os.makedirs(out_dir, exist_ok=True)
    page, tips_s, css, used, missing = icons.pack(ctx, page, json.dumps(tips, ensure_ascii=False, separators=(',', ':')))
    page = page.replace('{{HEAD}}', '<link rel="stylesheet" href="icons.css">')
    open(os.path.join(out_dir, 'index.html'), 'w').write(page)
    open(os.path.join(out_dir, 'tips.json'), 'w').write(tips_s)
    open(os.path.join(out_dir, 'icons.css'), 'w').write(css)
    files = ['index.html', 'tips.json', 'icons.css']
    man = {'files': files, 'icons': len(used), 'missing_icons': missing}
    if live_files is not None:
        man['remove'] = sorted(set(live_files) - set(files))
        man['add'] = sorted(set(files) - set(live_files))
    json.dump(man, open(os.path.join(out_dir, 'manifest.json'), 'w'), indent=1)
    return man
