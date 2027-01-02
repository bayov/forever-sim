// The DPS Report's page logic: reads the datasets through `dash` (see data.ts) and draws every tab with d3.
// It began as the script of a Claude dashboard artifact, hence the dash API and data-source marks.
/* global d3 */
import tippy from 'tippy.js';

export function startReport(dash, events) {
  const CLASSES = ['Warrior', 'Rogue', 'Hunter', 'Paladin', 'Shaman', 'Druid', 'Mage', 'Warlock', 'Priest'];
  const HORDE = new Set(['Orc', 'Undead', 'Tauren', 'Troll', 'Windshaper']);
  const ccol = (c) => `var(--fv-${String(c).toLowerCase()})`;
  const fcol = (r) => (HORDE.has(r) ? 'var(--fv-horde)' : 'var(--fv-alliance)');
  const fmt = d3.formatLocale({ decimal: '.', thousands: ',', grouping: [3], currency: ['', ''], minus: '-' }).format;
  const f1 = fmt('.1f'), f0 = fmt('.0f'), f2 = fmt('.2f');
  const sgn = (v, f = f1) => (v > 0 ? '+' : v < 0 ? '-' : '') + f(Math.abs(v));
  const $ = (s) => document.querySelector(s);
  const el = (tag, attrs = {}, ...kids) => {
    const n = document.createElement(tag);
    for (const [k, v] of Object.entries(attrs)) {
      if (v == null) continue;
      if (k === 'class') n.className = v;
      else if (k === 'style') n.style.cssText = v;
      else if (k === 'text') n.textContent = v;
      else if (k.startsWith('on')) n.addEventListener(k.slice(2), v);
      else n.setAttribute(k, v);
    }
    for (const c of kids) if (c != null) n.append(c);
    return n;
  };
  const enc = encodeURIComponent;
  let asmOn = false;
  const ASM_FIELDS = new Set(['dps', 'se', 'p1', 'p10', 'p25', 'p50', 'p75', 'p90', 'p99', 'stdev', 'dps120', 'dps300', 'rank', 'rankAll', 'bestRaceDps', 'hordeDps', 'allianceDps', 'cv']);
  const mark = (n, src, field, where) => {
    if (asmOn && ((src === 'builds' && ASM_FIELDS.has(field)) || src === 'pairs' || (src === 'lengths' && field === 'dps'))) {
      for (const a of ['data-source', 'data-field', 'data-where']) n.removeAttribute(a);
      return n;
    }
    n.setAttribute('data-source', src);
    if (field) n.setAttribute('data-field', field);
    if (where) n.setAttribute('data-where', where);
    return n;
  };
  // A file's cells can arrive as text: numbers, booleans and nested lists are typed back here.
  const normCache = new WeakMap();
  const normVal = (v) => {
    if (typeof v !== 'string') return v;
    if (v === 'true') return true;
    if (v === 'false') return false;
    if (/^-?\d+(\.\d+)?(e-?\d+)?$/.test(v)) return +v;
    if (/^[\[{]/.test(v)) { try { return JSON.parse(v); } catch { return v; } }
    return v;
  };
  const rowsOf = (id) => {
    const r = dash.data(id);
    if (r.status !== 'ok') return null;
    const d = r.data;
    if (!Array.isArray(d)) return d;
    if (!normCache.has(d)) normCache.set(d, d.map((row) => (row && typeof row === 'object' ? Object.fromEntries(Object.entries(row).map(([k, v]) => [k, normVal(v)])) : row)));
    return normCache.get(d);
  };
  const statusOf = (id) => dash.data(id).status;
  // encounter presets (the boss as a creature type) are listed only while "Advantaged" is on; Races always uses the generic boss
  const isEnc = (b) => !!(b && b.encounter && b.encounter !== 'null');
  // duty presets (the preset keeps a raid buff or debuff up itself, standards 23) are listed in the Ranking only, while "Duty"
  // is on; everywhere else their base preset stands for them
  // pet variants (the base preset with another pet, for what that pet gives the raid) are listed the same way
  const isPet = (b) => !!(b && b.pet && b.pet !== 'null');
  const isDuty = (b) => !!(b && b.duty && b.duty !== 'null') || isPet(b);
  // long-cooldown variants (the base preset with a cooldown of 30 min or more, like Recklessness, that a raider gets on
  // one boss a night, so the main presets go without it) are listed the same way, in the Ranking only, while "Long
  // cooldowns" is on. Its base can be an encounter preset (Arms · vs Dragonkin), and then it's listed only while
  // "Advantaged" is on too.
  const isLong = (b) => !!(b && b.longCd && b.longCd !== 'null');
  const isVar = (b) => isDuty(b) || isLong(b);
  const visB = () => { const r = rowsOf('builds'); return r && r.filter((b) => !isVar(b) && (st.enc || !isEnc(b))).map(adjB); };
  const rankB = () => { const r = rowsOf('builds'); return r && r.filter((b) => (st.showDuty || !isDuty(b)) && (st.showLong || !isLong(b)) && (st.enc || !isEnc(b))).map(adjB); };
  const genB = () => { const r = rowsOf('builds'); return r && r.filter((b) => !isEnc(b) && !isVar(b)); };
  const dutyBase = (id) => { const b = (rowsOf('builds') || []).find((x) => x.id === id); return isVar(b) ? b.baseBuild : id; };
  const rankOf = (b, list) => 1 + list.filter((x) => +x.dps > +b.dps).length;
  // ---------- luck: when a gap between two figures is only the sim's luck ----------
  // Every tie on the page, and the Changes tab's noise, comes from these, so the rule lives in one place. For now the
  // error of a difference treats the two figures as independent runs, hypot(se_a, se_b), except between two races of
  // one preset, which share their fights and use the paired error (raceSe).
  const seDiff = (sa, sb) => Math.hypot(+sa || 0, +sb || 0);
  // the gap luck alone can make: 2 standard errors of the difference
  const luckOf = (sa, sb) => 2 * seDiff(sa, sb);
  // two figures are tied when they're closer than that
  const isTie = (a, sa, b, sb) => a != null && b != null && Math.abs(a - b) < luckOf(sa, sb);
  // The error of the gap between two races of one preset. The race sweep sims every race on the same fights, so the
  // data carries the paired error of each two races' difference (pse, run_build.py's race_sweep), far smaller than
  // seDiff's. Pass it as the first error and 0 as the second: isTie(a.dps, raceSe(a, b), b.dps, 0).
  const raceSe = (a, b) => (a.build === b.build && !a.tag && !b.tag ? (a.pse?.[b.race] ?? b.pse?.[a.race]) : null) ?? seDiff(a.se, b.se);
  // A 10th or 90th percentile's error, from the mean's: on a normal curve it is sqrt(p(1 - p) / n) / φ(z_p) standard
  // deviations, sqrt(0.09) / φ(1.2816) = 1.71 times the mean's sd / sqrt(n). The fights' spread is close enough to
  // normal for a tie mark.
  const PCT_SE = 1.71;
  // What a tie mark says: who it's tied with, the gap, and the luck it's within.
  const tieText = (name, a, sa, b, sb, unit = 'DPS') => `Within the sim's luck of ${name}: ${f2(Math.abs(a - b))} ${unit} apart, error ±${f2(luckOf(sa, sb))}.`;
  // The ≈ on a row tied with the row above. A row only ever says so about its neighbour, so ties never chain into groups.
  const tieMark = (text, tip = true) => el('span', { class: 'fv-tie', title: tip ? text : null, 'aria-label': text, text: '≈' });
  // ---------- assumptions: each preset's DPS under the picked settings ----------
  const asmSel = () => Object.entries(st.asm || {}).filter(([, v]) => v).sort((p, q) => (p[0] < q[0] ? -1 : 1));
  const asmReady = () => statusOf('assumptions') === 'ok' && statusOf('assumption_dps') === 'ok';
  const asmIdxCache = new WeakMap();
  const asmIdx = () => {
    const d = rowsOf('assumption_dps');
    if (!asmIdxCache.has(d)) { const m = new Map(); for (const r of d) { if (!m.has(r.build)) m.set(r.build, new Map()); m.get(r.build).set(r.combo || '', r); } asmIdxCache.set(d, m); }
    return asmIdxCache.get(d);
  };
  const asmKeysOf = (bid) => new Set((rowsOf('assumptions') || []).filter((a) => arr(a.builds).includes(bid)).map((a) => a.key));
  // the exact combination where it was simmed, else the single settings multiplied. est says it's the latter: an
  // estimate, since settings that touch the same preset can add up to more or less than their product.
  // The length of the fight the main numbers come from (fightSecs in builds): 180s in reports from before 2026-12-21,
  // 170s since. The lengths rows and the dps<length> column of assumption_dps are named by it.
  const mainSecs = () => +(rowsOf('builds') || [])[0]?.fightSecs || 170;
  const asmCalc = (bid, L) => {
    const one = { x: 1, est: false };
    if (!asmOn) return one;
    bid = dutyBase(bid);
    const ks = asmKeysOf(bid), sel = asmSel().filter(([k]) => ks.has(k));
    const idx = asmIdx().get(bid);
    if (!sel.length || !idx) return one;
    const f = `dps${+L === 120 || +L === 300 ? +L : mainSecs()}`;
    const base = idx.get('');
    if (!base || !+base[f]) return one;
    const exact = idx.get(sel.map(([k, v]) => `${k}=${v}`).join('|'));
    if (exact && +exact[f]) return { x: +exact[f] / +base[f], est: false };
    let x = 1, n = 0;
    for (const [k, v] of sel) { const r = idx.get(`${k}=${v}`); if (r && +r[f]) { x *= +r[f] / +base[f]; n++; } }
    return { x, est: n > 1 };
  };
  const asmFactor = (bid, L) => asmCalc(bid, L).x;
  const asmEst = (bid) => asmCalc(bid, mainSecs()).est;
  const ASM_EST = 'Estimated from the single settings; not simmed together.';
  const adjB = (b) => {
    const { x, est } = asmCalc(b.id, mainSecs());
    if (x === 1) return b;
    const o = { ...b, asmF: x, asmEst: est };
    for (const k of ['dps', 'se', 'p1', 'p10', 'p25', 'p50', 'p75', 'p90', 'p99', 'stdev', 'bestRaceDps', 'hordeDps', 'allianceDps']) if (o[k] != null) o[k] = +o[k] * x;
    o.dps120 = +b.dps120 * asmFactor(b.id, 120); o.dps300 = +b.dps300 * asmFactor(b.id, 300);
    return o;
  };

  // ---------- calculations ----------
  dash.calc('overview', {
    inputs: ['builds'], title: 'Headline figures',
    description: 'Top, median and lowest preset DPS, how many presets and classes, and the top-to-bottom gap in percent.',
    fn: (builds) => {
      const s = builds.filter((b) => !(b.encounter && b.encounter !== 'null') && !(b.duty && b.duty !== 'null') && !(b.pet && b.pet !== 'null') && !(b.longCd && b.longCd !== 'null')).sort((a, b) => b.dps - a.dps);
      const n = (v) => +v;
      const top = s[0], bot = s[s.length - 1];
      return [{
        topLabel: top.label, topDps: n(top.dps), bottomLabel: bot.label, bottomDps: n(bot.dps),
        median: Math.round(d3.median(s, (b) => b.dps) * 10) / 10, count: s.length,
        classes: new Set(s.map((b) => b.class)).size, spreadPct: Math.round((top.dps / bot.dps - 1) * 1000) / 10,
      }];
    },
  });
  dash.calc('racespread', {
    inputs: ['race_variants'], title: 'Race spread',
    description: 'Per preset and race scenario, the gap between its best and worst race in percent, and which races those are.',
    fn: (race_variants) => d3.groups(race_variants, (r) => r.build, (r) => r.variant).flatMap(([build, vs]) => vs.map(([variant, rs]) => {
      const best = rs.reduce((x, y) => (+y.dps > +x.dps ? y : x)), worst = rs.reduce((x, y) => (+y.dps < +x.dps ? y : x));
      return { build, variant, spreadPct: Math.round((1 - worst.dps / best.dps) * 1000) / 10, best: best.race, worst: worst.race };
    })),
  });
  dash.calc('pairs', {
    inputs: ['builds'], title: 'Preset against preset',
    description: 'For every pair of presets, the second’s mean, 10th, 50th and 90th percentile, standard deviation and 120s / 300s DPS relative to the first, in percent.',
    fn: (builds) => {
      const out = [];
      for (const a of builds) for (const b of builds) {
        const r = (k) => (a[k] ? Math.round((b[k] / a[k] - 1) * 1000) / 10 : null);
        out.push({ a: a.id, b: b.id, dps: r('dps'), p10: r('p10'), p50: r('p50'), p90: r('p90'), stdev: r('stdev'), dps120: r('dps120'), dps300: r('dps300') });
      }
      return out;
    },
  });

  dash.calc('roles', {
    inputs: ['stats'], title: 'Role per preset',
    description: 'Ranged when ranged attack power beats attack power, caster when spell power does, melee otherwise; read from each preset’s character sheet.',
    fn: (stats) => {
      const by = {};
      for (const s of stats) (by[s.build] = by[s.build] || {})[s.stat] = Number(s.value) || 0;
      return Object.entries(by).map(([build, s]) => ({ build, role: (s.RangedAttackPower || 0) > (s.AttackPower || 0) ? 'Ranged' : (s.SpellPower || 0) > (s.AttackPower || 0) ? 'Caster' : 'Melee' }));
    },
  });

  // ---------- state ----------
  const store = (() => { try { return window.localStorage; } catch { return null; } })();
  const saved = (() => { try { return JSON.parse(store?.getItem('fv-state') || '{}'); } catch { return {}; } })();
  // "Duty" is off by default; it's showDuty rather than the old duty, which every earlier visit saved as on
  const st = Object.assign({ mode: 'dps', mt: {}, tab: 'ranking', cls: 'All', role: 'All', fac: 'All', topN: 'all', defaults: false, best: false, sort: 'dps', len: '', build: null, sample: 0, A: null, B: null, Ar: null, Av: null, Br: null, Bv: null, alwaysOn: true, hlLen: null, hlMana: null, distMode: 'bins', abilMetric: 'share', spreadSort: 'spread', auraOwner: 'All', rotRace: 'All', rsOpt: {}, rsFac: 'All', srFac: 'All', slFac: 'All', rrFac: 'All', rsRole: 'All', rsCls: 'All', rsSpec: 'All', setupHide: false, enc: false, showDuty: false, showLong: false, asm: {}, asmOpen: [], chUp: null, chCls: 'All', chVar: false, chSim: false }, saved);
  st.len = ''; // a picked fight length is never restored: the page always opens on the main numbers (drawRanking sets it)
  st.chUp = null; // nor an older update: the Changes tab opens on the newest unless a link names one
  st.mode = 'dps'; // nor another mode: an address without one is DPS's, as it always was
  if (!st.mt || typeof st.mt !== 'object') st.mt = {};
  const persist = () => { try { store?.setItem('fv-state', JSON.stringify(st)); } catch {} };

  // ---------- tooltip pieces ----------
  // Every tooltip is built from these, so they all look alike: a title, then the answer (a key figure or one short
  // line), then a grid of labelled values or a small table, signed deltas in the ok and bad colours, and a muted
  // footnote. Longer explanations live in the Method tab.
  const tipTitle = (text, sub, icon) => el('div', { class: 'fv-tip-title' }, icon || null, el('b', { text }), sub ? el('span', { text: sub }) : null);
  // the key figure: a big value, its unit, and what it is or how it compares
  const tipKey = (value, unit, after) => el('div', { class: 'fv-tip-key' }, el('b', {}, value), unit ? el('span', { class: 'u', text: unit }) : null,
    after == null || after === '' ? null : typeof after === 'string' ? el('span', { class: 'fv-tip-m', text: after }) : after);
  const tipDelta = (v, f = f1, unit = '%', eps = 0.05) => el('span', { class: 'fv-tip-d' + (Math.abs(v) < eps ? '' : v > 0 ? ' pos' : ' neg'), text: sgn(v, f) + unit });
  // rows of [label, value, 'txt' for a value that is words rather than a number]; null rows are left out
  const tipGrid = (rows) => {
    const rs = rows.filter(Boolean);
    return rs.length ? el('div', { class: 'fv-tip-grid' }, ...rs.flatMap(([k, v, kind]) => [el('span', { class: 'k' }, k), el('span', { class: 'v' + (kind === 'txt' ? ' txt' : '') }, v ?? '')])) : null;
  };
  // a small table: head is the column titles, rows the cells; the first column is the row's name
  const tipTable = (head, rows) => el('table', { class: 'fv-tip-table' },
    head ? el('thead', {}, el('tr', {}, ...head.map((h) => el('th', {}, h)))) : null,
    el('tbody', {}, ...rows.filter(Boolean).map((r) => el('tr', {}, ...r.map((c) => el('td', {}, c ?? ''))))));
  const tipText = (...kids) => el('div', { class: 'fv-tip-text' }, ...kids);
  const tipNote = (...kids) => el('div', { class: 'fv-tip-note' }, ...kids);
  // Game text inside one of our tooltips (a racial's or a talent's description) takes the game's tooltip gold.
  const GAME_TEXT = 'fv-tip-game';
  const racialText = (part) => !['base', 'swap', 'target'].includes(part);
  const tipSw = (color) => el('i', { class: 'sw', style: `background:${color}` });
  const tipChips = (items, more) => el('div', { class: 'fv-tip-chips' }, ...items.map((t) => el('span', { text: t })), more ? el('em', { text: more }) : null);

  // A chart whose bars start well above 0 makes small gaps look big, so we say so plainly above it. start is where the
  // bars start (null hides the warning), and what is what the gaps are between.
  const axisWarn = (node, start, what) => {
    node.hidden = !start;
    if (start) node.replaceChildren(el('i', { class: 'fas fa-triangle-exclamation', 'aria-hidden': 'true' }),
      el('span', {}, 'Bars start at ', el('b', { text: start }), `, not 0, so gaps between ${what} look bigger than they are.`));
  };

  // ---------- tooltip ----------
  // Chart tooltips: tap (or hover with a mouse) a mark for its exact values; the mark is highlighted; tap elsewhere to close.
  let tipEl = null, tipTippy = null, tipHl = [], tipPinned = false, tipCleanup = null, tipWait = null;
  const hideTip = () => {
    clearTimeout(tipWait);
    if (tipTippy) { tipTippy.destroy(); tipTippy = null; }
    tipEl = null;
    for (const n of tipHl) n.classList.remove('is-hl');
    if (tipCleanup) { tipCleanup(); tipCleanup = null; }
    tipHl = []; tipPinned = false;
  };
  // A tooltip with buttons (like "Open in Specs ›") stays up while the mouse is on it.
  //
  // When the mouse leaves its mark, or moves on to another mark, the hover handlers call tipHover with what to do
  // next (hide the tooltip, or show the other mark's). With buttons in the tooltip we wait a moment first, so the mouse
  // can cross over to the tooltip, and reaching the tooltip cancels it. Any other tooltip changes right away.
  const tipHover = (fn) => {
    clearTimeout(tipWait);
    if (tipEl && tipEl.classList.contains('act') && !tipPinned) tipWait = setTimeout(fn, 300);
    else fn();
  };
  // x and y are where the mark is in host, which the tooltip points at. head is a title (text, or tipTitle(...)), and
  // lines are the tooltip pieces above (plain text lines still work). With opts.end the tooltip ends at x instead of
  // starting there.
  const showTip = (host, x, y, head, lines, opts = {}) => {
    hideTip();
    try { hideTT(); } catch {}
    tipEl = el('div', { class: 'fv-tip' + (opts.open ? ' act' : ''), role: 'status' }, typeof head === 'string' ? tipTitle(head) : head,
      ...lines.filter((l) => l != null && l !== '').map((l) => (typeof l === 'string' ? el('span', { text: l }) : l)));
    const acts = [];
    if (opts.act) {
      const ba = el('button', { class: 'fv-tip-open', text: opts.act[0] });
      ba.addEventListener('click', (e) => { e.stopPropagation(); hideTip(); opts.act[1](); });
      acts.push(ba);
    }
    if (opts.open) {
      const bt = el('button', { class: 'fv-tip-open', text: 'Open in Specs ›' });
      bt.addEventListener('click', (e) => { e.stopPropagation(); hideTip(); openSpec(opts.open); });
      acts.push(bt);
    }
    if (acts.length) { tipEl.classList.add('act'); tipEl.append(el('div', { class: 'fv-tip-row' }, ...acts)); }
    const at = () => { const r = host.getBoundingClientRect(); const px = r.left + x, py = r.top + y; return { width: 0, height: 0, x: px, y: py, left: px, right: px, top: py, bottom: py }; };
    tipTippy = tippy(host, {
      content: tipEl, trigger: 'manual', interactive: acts.length > 0, appendTo: document.body, hideOnClick: false,
      placement: (opts.below ? 'bottom' : 'top') + (opts.end ? '-end' : '-start'), offset: [opts.end ? 0 : 10, 8], getReferenceClientRect: at, duration: 0,
    });
    tipTippy.show();
    if (acts.length) {
      tipTippy.popper.addEventListener('pointerenter', () => clearTimeout(tipWait));
      tipTippy.popper.addEventListener('pointerleave', (e) => {
        if (e.pointerType === 'mouse' && !tipPinned && !tipHl.some((n) => n.contains(e.relatedTarget))) tipHover(opts.onLeave || hideTip);
      });
    }
    tipHl = (Array.isArray(opts.hl) ? opts.hl : opts.hl ? [opts.hl] : []).filter(Boolean);
    for (const n of tipHl) n.classList.add('is-hl');
    tipCleanup = opts.onHide || null;
    tipPinned = opts.pinned !== false;
  };
  // bind a tooltip to d3 marks: fn(event, datum, node) shows it
  const tipOn = (sel, fn) => sel.attr('data-tip', '1').style('cursor', 'pointer')
    .on('click', function (e, d) { e.stopPropagation(); if (tipHl.includes(this) && tipPinned) { hideTip(); return; } fn(e, d, this); tipPinned = true; })
    .on('pointerenter', function (e, d) {
      if (e.pointerType !== 'mouse' || tipPinned) return;
      if (tipHl.includes(this)) { clearTimeout(tipWait); return; }
      tipHover(() => { fn(e, d, this); tipPinned = false; });
    })
    .on('pointerleave', function (e) { if (e.pointerType === 'mouse' && !tipPinned && tipHl.includes(this)) tipHover(hideTip); });
  document.addEventListener('click', (e) => { if (!e.target.closest('[data-tip]') && !e.target.closest('.fv-tip')) hideTip(); });

  // An advantaged preset's "vs Undead" badge says on hover how much it gains over its normal build, and why.
  //
  // The abilities and talents it names (advantageRefs) get their icon in front of their name in the line, and
  // their own game tooltip under it.
  const advTip = (b) => {
    const all = rowsOf('builds') || [];
    // a long-cooldown variant of an encounter preset (Arms · vs Dragonkin · with Recklessness) goes against the generic
    // boss's preset with the same cooldowns, or else the encounter preset's own base
    const encOf = isLong(b) ? all.find((x) => x.id === b.baseBuild) || {} : b;
    const base = (isLong(b) && all.find((x) => isLong(x) && x.longCd === b.longCd && x.baseBuild === encOf.baseBuild)) || all.find((x) => x.id === encOf.baseBuild);
    const ab = base ? adjB(base) : null;
    const specs = arr(b.advantageRefs).map((v) => { try { return specFor(v, b.id); } catch { return null; } }).filter(Boolean);
    return el('div', { class: 'fv-tip fv-advtip' }, tipTitle(`Advantaged vs ${b.encounter}`),
      ab && +ab.dps ? tipKey(tipDelta(100 * (b.dps / ab.dps - 1)), null, `vs ${ab.build} on the generic boss`) : null,
      tipText(...withIcons(b.advantageShort || b.advantage, specs)),
      specs.length ? el('div', { class: 'fv-advtip-cards' }, ...specs.map((sp) => ttCard(sp, true))) : null);
  };
  // text as nodes, with each spec's first mention as its icon and name
  const withIcons = (text, specs) => {
    let parts = [String(text)];
    for (const sp of specs) {
      const name = String(sp.title);
      const k = parts.findIndex((p) => typeof p === 'string' && p.includes(name));
      if (k < 0) continue;
      const [before, ...rest] = parts[k].split(name);
      parts.splice(k, 1, before, el('span', { class: 'fv-advtip-ref' }, sp.icon ? iconImg(sp.icon, 'fv-ico') : null, el('b', { text: name })), rest.join(name));
    }
    return parts.filter((p) => p !== '');
  };
  // A duty preset's badge on its ranking row, and what the duty costs against its base preset (the raid covers it there).
  // A pet variant's badge names its pet, and what the pet costs against the base preset's.
  // What the duty costs, signed, or "about the same" when it's within the sim's luck of its base (the tie rule), so a
  // duty that comes out a hair ahead isn't shown as a gain.
  const dutyTied = (b, base) => isTie(b.dps, b.se, base.dps, base.se);
  const dutyCostText = (b, base) => { const c = base.dps - b.dps; return dutyTied(b, base) ? 'about the same' : c > 0 ? `−${f1(c)}` : `+${f1(-c)}`; };
  const dutyLuck = (b, base) => `${sgn(b.dps - base.dps)} DPS, within the sim's luck (±${f1(luckOf(b.se, base.se))})`;
  const dutyCostEl = (b, list) => {
    const base = list.find((x) => x.id === b.baseBuild) || adjB((rowsOf('builds') || []).find((x) => x.id === b.baseBuild) || {});
    const what = isPet(b) ? b.pet : b.duty;
    if (!+base.dps) return what;
    return dutyTied(b, base) ? el('span', {}, `${what} · about the same `, el('span', { class: 'fv-tip-m', text: `(${sgn(b.dps - base.dps)} DPS, ±${f1(luckOf(b.se, base.se))})` }))
      : el('span', {}, `${what} · ${dutyCostText(b, base)} DPS `, tipDelta(100 * (b.dps / base.dps - 1)));
  };
  const dutyTip = (b, list) => {
    const base = list.find((x) => x.id === b.baseBuild) || adjB((rowsOf('builds') || []).find((x) => x.id === b.baseBuild) || {});
    return el('div', { class: 'fv-tip fv-advtip' }, tipTitle(isPet(b) ? `${b.pet} as the pet` : `On ${b.duty} duty`),
      !+base.dps ? null : dutyTied(b, base) ? tipKey('About the same', null, `as ${base.build}: ${dutyLuck(b, base)}`)
        : tipKey(dutyCostText(b, base), 'DPS', el('span', { class: 'fv-tip-m' }, tipDelta(100 * (b.dps / base.dps - 1)), ` vs ${base.build}`)),
      b.dutyDefensive === true ? tipText("It's defensive, so the raid gains no DPS from it.") : null,
      tipText(b.summary));
  };
  // A long-cooldown variant's badge names its cooldowns, and its tooltip what they add on the boss they're used on.
  const LONG_SHORT = { Recklessness: 'Reck', Inferno: 'Infernal' };
  const longBase = (b, list) => list.find((x) => x.id === b.baseBuild) || adjB((rowsOf('builds') || []).find((x) => x.id === b.baseBuild) || {});
  const longGainEl = (b, list) => {
    const base = longBase(b, list);
    if (!+base.dps) return b.longCd;
    return dutyTied(b, base) ? el('span', {}, `${b.longCd} · about the same `, el('span', { class: 'fv-tip-m', text: `(${sgn(b.dps - base.dps)} DPS, ±${f1(luckOf(b.se, base.se))})` }))
      : el('span', {}, `${b.longCd} · ${dutyCostText(b, base)} DPS `, tipDelta(100 * (b.dps / base.dps - 1)));
  };
  const longTip = (b, list) => {
    const base = longBase(b, list);
    return el('div', { class: 'fv-tip fv-advtip' }, tipTitle(`With ${b.longCd}`),
      !+base.dps ? null : dutyTied(b, base) ? tipKey('About the same', null, `as ${base.build}: ${dutyLuck(b, base)}`)
        : tipKey(dutyCostText(b, base), 'DPS', el('span', { class: 'fv-tip-m' }, tipDelta(100 * (b.dps / base.dps - 1)), ` vs ${base.build}, on the one boss it's used on`)),
      tipText(b.summary));
  };
  const longBadge = (b, list) => {
    const badge = el('span', { class: 'fv-duty fv-long', text: '+ ' + String(b.longCd).split(' and ').map((c) => LONG_SHORT[c] || c).join(' + ') });
    tippy(badge, { content: longTip(b, list), duration: 0, onShow: (t) => t.setContent(longTip(b, list)) });
    badge.addEventListener('click', (e) => { e.stopPropagation(); hideTip(); setTimeout(() => badge._tippy?.show()); });
    return badge;
  };
  // The badge's short name for each duty; its tooltip gives the full name, and says when the duty is defensive.
  const DUTY_SHORT = { 'Battle Shout': 'Shout', 'Curse of the Elements': 'Curse', 'Faerie Fire': 'FF', "Hunter's Mark": 'Mark', 'Judgement of the Crusader': 'Crusader', 'Scorpid Sting': 'Scorpid', 'Judgement of Wisdom': 'Wisdom', 'Sunder Armor': 'Sunder', 'Curse of Recklessness': 'Recklessness' };
  // A ranking row's name: a variant's is its base preset's, and its badges say what it changes.
  const rowName = (b) => {
    let n = String(b.build);
    if (isLong(b)) n = n.replace(/ · with [^·]*$/, '');
    if (isEnc(b)) return n.replace(/ · vs .*$/, '');
    if (isDuty(b)) return n.replace(isPet(b) ? / · [^·]*$/ : / · [^·]* duty$/, '');
    return n;
  };
  const dutyBadge = (b, list) => {
    const badge = el('span', { class: 'fv-duty' + (b.dutyDefensive === true ? ' def' : ''), text: isPet(b) ? b.pet : `${DUTY_SHORT[b.duty] || b.duty} duty` });
    tippy(badge, { content: dutyTip(b, list), duration: 0, onShow: (t) => t.setContent(dutyTip(b, list)) });
    badge.addEventListener('click', (e) => { e.stopPropagation(); hideTip(); setTimeout(() => badge._tippy?.show()); });
    return badge;
  };
  const encBadge = (b) => {
    const badge = el('span', { class: 'fv-enc', text: 'vs ' + b.encounter });
    if (b.advantage || b.advantageShort) {
      // We build the tooltip each time it shows, because the spell and talent tooltips load after the page.
      tippy(badge, { content: advTip(b), duration: 0, onShow: (t) => t.setContent(advTip(b)) });
      // a tap on the badge shows why, not the ranking row's own tooltip
      badge.addEventListener('click', (e) => { e.stopPropagation(); hideTip(); setTimeout(() => badge._tippy?.show()); });
    }
    return badge;
  };
  // Plain title tooltips become the sim UI's tooltips. We move each title into a tippy as it shows up, in the
  // layout or in anything we draw later.
  const tipTitles = (n) => {
    const t = n.getAttribute('title');
    n.removeAttribute('title');
    if (!t) return;
    const content = el('div', { class: 'fv-tip fv-tip-text', text: t });
    if (n._tippy) n._tippy.setContent(content);
    else tippy(n, { content, duration: 0 });
  };
  {
    const root = $('#fv');
    root.querySelectorAll('[title]').forEach(tipTitles);
    new MutationObserver((muts) => {
      for (const m of muts) {
        if (m.type === 'attributes') { if (m.target.hasAttribute('title')) tipTitles(m.target); continue; }
        for (const n of m.addedNodes) {
          if (n.nodeType !== 1) continue;
          if (n.hasAttribute('title')) tipTitles(n);
          n.querySelectorAll('[title]').forEach(tipTitles);
        }
      }
    }).observe(root, { subtree: true, childList: true, attributes: true, attributeFilter: ['title'] });
  }

  // ---------- game tooltips ----------
  // Anything with data-tt="<type>:<id>" gets a game-style tooltip: tap (data-tt-tap) or long-press on touch, hover with a mouse.
  // Types: k spell or item key, a aura key, g gear slot, su setup chip, tal talent, r race, c class, w stat weight.
  // data-tt-b on the element or an ancestor names the preset; otherwise it is the one on the Spec page.
  const QCOL = { poor: '#9d9d9d', common: '#ffffff', uncommon: '#1eff00', rare: '#0070dd', epic: '#a335ee', legendary: '#ff8000' };
  const CCOL = { Warrior: '#c79c6e', Rogue: '#fff569', Hunter: '#abd473', Paladin: '#f58cba', Shaman: '#2f8cff', Druid: '#ff7d0a', Mage: '#69ccf0', Warlock: '#9482c9', Priest: '#f2f2f2' };
  const GOLD = '#ffd100';
  const tt = (n, v, tap = true, b = null) => {
    if (!n || !v) return n;
    n.setAttribute('data-tt', v);
    if (tap) n.setAttribute('data-tt-tap', '');
    if (b) n.setAttribute('data-tt-b', b);
    return n;
  };
  const byKeyCache = new WeakMap();
  const byKey = (id, key = 'key') => {
    const r = rowsOf(id);
    if (!Array.isArray(r)) return null;
    if (!byKeyCache.has(r)) byKeyCache.set(r, new Map(r.map((x) => [String(x[key]), x])));
    return byKeyCache.get(r);
  };
  const ttFind = (m, key) => (m ? m.get(key) || m.get(key.replace(/t-?\d+$/, '')) || null : null);
  // a Tanking or Healing page looks in its own tooltips (tank_tooltips) first
  const ttRow = (key) => { const own = curDs().tips; return (own && ttFind(byKey(own), key)) || ttFind(byKey('tooltips'), key); };
  // a spell or item's name and icon, the same way (tank_names first)
  const nameRow = (key) => { const own = curDs().names; return (own && byKey(own)?.get(key)) || byKey('names')?.get(key); };
  const arr = (v) => (Array.isArray(v) ? v : []);
  // wowhead page for a real spell or item: Forever's database where it knows the id, else Classic's (labelled), as the sim UI links them
  const whLink = (path, dom) => {
    if (!/^(item|spell)=\d+$/.test(String(path || ''))) return null;
    const d = dom === 'classic' ? 'classic' : 'forever';
    return { href: `https://www.wowhead.com/${d}/${path}`, label: d === 'forever' ? 'Wowhead (Forever)' : 'Wowhead (Classic)', note: d === 'classic' ? 'Not in Forever’s database' : '' };
  };
  const rowLink = (r) => (r ? whLink(r.wh, r.whd) : null);
  const talFill = (t, r) => {
    const vals = arr(t.ranks)[Math.max(0, r - 1)] || [];
    return String(t.description || '').replace(/\{(\d+)\}/g, (m0, i) => (vals[+i] ?? m0)).replace(/\s*\[\[\d+\]\]/g, '');
  };
  const nums = (rows) => rows.filter(Boolean).map(([a, b]) => ['n', a, b]);

  const spellSpec = (key, b, aura) => {
    const bl = curBuild(b), dps = st.mode === 'dps';
    const r = (bl && ttRow(`${key}:${bl.class}`)) || ttRow(key), n = nameRow(key);
    const spec = {
      title: String(r?.title ?? n?.name ?? key), icon: r?.icon || n?.icon,
      color: r?.kind === 'item' ? QCOL[r.quality] || QCOL.common : GOLD,
      sub: r?.sub != null ? String(r.sub) : n?.rank ? `Rank ${n.rank}` : '', lines: arr(r?.lines), nums: [], link: rowLink(r),
    };
    const ab = dps ? (rowsOf('abilities') || []).find((a) => a.build === b && a.key === key) : null;
    if (ab) {
      spec.nums.push(...nums([
        ab.dps > 0 ? ['DPS', `${f1(ab.dps)} (${f1(ab.share)}% of total)`] : null,
        ab.casts > 0 ? ['Casts per fight', f1(ab.casts)] : null,
        ab.dps > 0 && ab.hits + ab.crits > 0 ? ['Crit', `${f1(ab.critPct)}%`] : null,
        ab.avgHit > 0 ? ['Average hit', f0(ab.avgHit)] : null,
        ab.avgCrit > 0 ? ['Average crit', f0(ab.avgCrit)] : null,
        ab.ticks > 0 && ab.avgTick > 0 ? ['Average tick', `${f0(ab.avgTick)} × ${f1(ab.ticks)}`] : null,
      ]));
    }
    const au = dps ? (rowsOf('auras') || []).filter((a) => a.build === b && a.key === key) : [];
    for (const a of au) {
      spec.nums.push(...nums([[a.owner === 'Self' ? 'Uptime' : 'Uptime on the boss', `${f1(a.uptime)}%`], a.procs > 0 ? ['Applied per fight', f1(a.procs)] : null]));
    }
    if (spec.nums.length && bl) spec.numsHead = bl.label;
    if (!spec.lines.length && !spec.nums.length && aura) spec.lines = [['m', 'No tooltip text.']];
    return spec;
  };

  const gearSpec = (slot, b) => {
    const gear = rowsOf(curDs().gear) || [];
    const g = gear.find((x) => x.build === b && x.slot === slot);
    if (!g) return null;
    const r = ttRow('i' + g.itemId);
    const lines = [...arr(r?.lines)];
    const ench = ttRow(`ench:${b}:${slot}`);
    if (ench || g.enchant) lines.push(['g', `Enchanted: ${ench?.title || g.enchant}`], ...arr(ench?.lines).map((l) => ['g', l[1]]));
    if (r?.set) {
      const have = gear.filter((x) => x.build === b && ttRow('i' + x.itemId)?.set === r.set).length;
      lines.push(['s'], ['y', `${r.set} (${have}/${r.setSize ?? have})`],
        ...arr(r.setBonuses).map(([n, t]) => [have >= n ? 'g' : 'm', `(${n}) Set: ${t}`]));
    }
    return { title: String(r?.title ?? g.item), icon: r?.icon || g.icon, color: QCOL[r?.quality || g.quality] || QCOL.common, sub: '', lines, link: rowLink(r) };
  };

  const setupSpec = (text, b) => {
    const r = ttRow('setup:' + text);
    const setup = (curDs().setup && rowsOf(curDs().setup)) || [];
    const s = setup.find((x) => x.item === text && (!b || x.build === b)) || setup.find((x) => x.item === text);
    const why = s && s.active === false && s.why ? 'No effect: ' + s.why : s?.note ? String(s.note) : '';
    return { title: String(r?.title ?? text), icon: s?.icon || r?.icon, color: r?.kind === 'item' ? QCOL[r.quality] || QCOL.common : GOLD, sub: String(r?.sub ?? s?.category ?? ''), lines: arr(r?.lines), why, link: rowLink(r) };
  };

  const talentSpec = (cls, tree, idx, b) => {
    const t = (rowsOf('talenttrees') || []).find((x) => x.class === cls && +x.tree === +tree && +x.idx === +idx);
    const bl = curBuild(b);
    if (!t) return null;
    const p = bl ? +((String(bl.talents).split('-')[t.tree] || '')[t.idx] || 0) : 0;
    const lines = [['m', `Rank ${p}/${t.maxPoints}`]];
    if (p > 0) lines.push(['y', talFill(t, p)]);
    if (p < t.maxPoints) lines.push(...(p > 0 ? [['s']] : []), ['t', 'Next rank:'], ['y', talFill(t, p + 1)]);
    const wh = String(arr(t.wh)[Math.max(0, p - 1)] || '').split(':');
    return { title: String(t.name), icon: t.icon, color: GOLD, sub: String(t.treeName || ''), lines, link: wh[1] ? whLink('spell=' + wh[1], wh[0]) : null };
  };

  const raceSpec = (race, cls, b) => {
    const r = (cls && ttRow(`race:${race}:${cls}`)) || ttRow(`race:${race}`);
    const rr = st.mode === 'dps' ? (rowsOf('races') || []).find((x) => x.race === race && (!b || x.build === b)) : null;
    const spec = { title: race, icon: rr?.raceIcon, color: HORDE.has(race) ? '#ff5a4a' : '#5aa2ff', sub: String(r?.sub ?? (HORDE.has(race) ? 'Horde' : 'Alliance')), lines: arr(r?.lines), nums: [] };
    if (b && rr && rr.build === b) {
      spec.numsHead = (rowsOf('builds') || []).find((x) => x.id === b)?.label;
      // the race next to it in the preset's order (the one after the best, else the one above) when within luck of it
      const order = (raceRows('') || []).filter((x) => x.build === b), k = order.findIndex((x) => x.race === race), nb = order[k === 0 ? 1 : k - 1];
      const tie = k >= 0 && nb && isTie(order[k].dps, raceSe(order[k], nb), nb.dps, 0) ? nb : null;
      spec.nums = nums([['DPS', `${f1(rr.dps)} ± ${f2(rr.se)}`], [rr.vsBest >= -0.005 ? 'Best race' : 'Behind the best race', rr.vsBest >= -0.005 ? '★' : `${f2(-rr.vsBest)}%`],
        tie ? ['≈ Tied with', `${tie.race} (${f2(Math.abs(order[k].dps - tie.dps))} apart, ±${f2(luckOf(raceSe(order[k], tie), 0))})`] : null, rr.isPreset ? ['Preset race', '✓'] : null]);
    }
    return spec;
  };

  const classSpec = (cls) => {
    if (st.mode !== 'dps') {
      const bs = (rowsOf(curDs().builds) || []).filter((x) => x.class === cls);
      return { title: cls, icon: 'classicon_' + cls.toLowerCase(), color: CCOL[cls] || '#fff', sub: `${bs.length} preset${bs.length === 1 ? '' : 's'} · ${curMode().label}`, lines: bs.map((x) => ['2', roleName(x), x.race]) };
    }
    const bs = (visB() || []).filter((x) => x.class === cls).sort((x, y) => y.dps - x.dps);
    return {
      title: cls, icon: 'classicon_' + cls.toLowerCase(), color: CCOL[cls] || '#fff', sub: `${bs.length} preset${bs.length === 1 ? '' : 's'} · DPS`,
      lines: bs.map((x) => ['2', x.build, f1(x.dps)]),
    };
  };

  const weightSpec = (stat, b) => {
    const w = (rowsOf('weights') || []).find((x) => x.build === b && x.stat === stat);
    if (!w) return null;
    const s = ttRow('stat:' + stat);
    const pct = w.unit === '1%';
    // The answer goes in the header (what a point is worth), the numbers behind it in the grid.
    const worth = pct ? w.ratingWorth : w.worth;
    const hit = stat === 'MeleeHit' ? 'hit' : 'crit';
    return { title: pct ? String(w.label).replace(' (1%)', ' rating') : String(w.label), color: GOLD, sub: worth == null ? '' : `${f2(worth)} ${w.primaryAbbr} a point`,
      // the stat's description is gold, as on the character sheet; our own notes stay grey
      lines: arr(s?.lines).map((l) => (l[0] === 'm' && !/^Losing hit:/.test(String(l[1])) ? ['y', l[1]] : l)),
      nums: nums(pct ? [[`+1% ${hit}`, `${f2(w.dpsPer)} DPS`], ['Rating for 1%', String(stat === 'MeleeHit' ? 10 : 14)], ['Error', `± ${fmt('.3f')(w.sePer)} DPS`]]
        : [['+1 point', `${fmt('.3f')(w.dpsPer)} DPS`], ['Error', `± ${fmt('.3f')(w.sePer)} DPS`]]) };
  };

  const ttSpec = (node) => specFor(node.getAttribute('data-tt') || '', node.closest('[data-tt-b]')?.getAttribute('data-tt-b') || curBuildId(), node);
  // The game tooltip for a data-tt ref like "k:s10314" or "tal:Rogue:0:4", for preset b.
  const specFor = (v, b, node = null) => {
    const i = v.indexOf(':');
    const type = v.slice(0, i), id = v.slice(i + 1);
    const [p0, p1, p2] = id.split(':');
    switch (type) {
      case 'k': return spellSpec(id, b, false);
      case 'a': return spellSpec(id, b, true);
      case 'g': return gearSpec(id, b);
      case 'su': return setupSpec(id, b);
      case 'rot': return rotSpec(p0, p1, b, p2);
      case 'tal': return talentSpec(p0, p1, p2, b);
      case 'r': return raceSpec(p0, p1, node?.closest('[data-tt-b]') ? b : null);
      case 'c': return classSpec(id);
      case 'w': return weightSpec(id, b);
      default: return null;
    }
  };

  const ttLine = (l) => {
    if (!Array.isArray(l)) return null;
    const [k, a, b] = l;
    if (k === 's') return el('div', { class: 'tt-sp' });
    // a detail kept out of the way: it opens on a tap without closing the tooltip
    if (k === '2' || k === 'h' || k === 'n') {
      return el('div', { class: 'tt-row' + (k === 'h' ? ' tt-h' : '') }, el('span', { class: k === 'n' ? 'c-m' : null, text: String(a ?? '') }),
        el('span', { class: 'c-t', text: String(b ?? '') }));
    }
    return el('div', { class: 'c-' + (['t', 'm', 'y', 'g'].includes(k) ? k : 't'), text: String(a ?? '') });
  };

  // A head row with an icon (a racial in a race's tooltip) starts an embedded card: a box with the icon, the head row
  // and the lines under it, up to the next head row or spacer.
  const ttLines = (lines) => {
    const out = [];
    let body = null;
    for (const l of arr(lines)) {
      const k = Array.isArray(l) ? l[0] : null;
      if (k === 'h' && l[3]) {
        body = el('div', { class: 'tt-body' }, ttLine(l));
        out.push(el('div', { class: 'tt-embed' }, iconImg(l[3], 'tt-ico'), body));
      } else if (body && k !== 'h' && k !== 's') body.append(ttLine(l));
      else { body = null; out.push(ttLine(l)); }
    }
    return out;
  };

  let ttEl = null, ttTippy = null, ttNode = null, ttPinned = false, ttAt = null;
  let ttHl = [], ttHideTimer = null;
  const hideTT = () => {
    clearTimeout(ttHideTimer);
    if (ttTippy) ttTippy.destroy();
    for (const n of ttHl) n.classList.remove('tt-on');
    ttHl = []; ttEl = null; ttTippy = null; ttNode = null; ttPinned = false;
  };
  // A game tooltip's card: the icon, then the title, its lines and its numbers. A compact card (one embedded in
  // another tooltip) is only the game's own text, without our numbers and the Wowhead link.
  const ttCard = (spec, compact = false) => {
    if (compact) spec = { ...spec, nums: [], link: null };
    const off = /^No effect: /.test(spec.why || '');
    const body = el('div', { class: 'tt-body' }, spec.why ? el('div', { class: 'tt-why' }, off ? el('b', { text: 'No effect' }) : null, off ? ' ' + spec.why.replace(/^No effect: /, '') : spec.why) : null,
      el('div', { class: 'tt-head' }, el('span', { class: 'tt-title', style: `color:${spec.color || GOLD}`, text: spec.title }), spec.sub ? el('span', { class: 'tt-sub', text: spec.sub }) : null),
      ...ttLines(spec.lines),
      ...(spec.nums && spec.nums.length ? [el('div', { class: 'tt-nums' }, spec.numsHead ? el('div', { class: 'c-m', text: spec.numsHead }) : null, ...spec.nums.map(ttLine))] : []),
      spec.link ? el('div', { class: 'tt-link' }, el('a', { href: spec.link.href, target: '_blank', rel: 'noopener noreferrer', text: spec.link.label + ' ↗' }), spec.link.note ? el('span', { text: spec.link.note }) : null) : null);
    return el('div', { class: 'fv-tt' + (compact ? ' tt-embed' : ''), role: 'tooltip' }, spec.icon ? iconImg(spec.icon, 'tt-ico') : null, body);
  };
  const showTT = (node, pt) => {
    let spec = null;
    try { spec = ttSpec(node); } catch (err) { console.error(err); }
    if (!spec) return;
    hideTT(); hideTip();
    const content = ttCard(spec);
    const r = node.getBoundingClientRect();
    // A wide target (a table row, a chart mark) gets the tooltip where the pointer was, not at its left edge.
    const wide = pt && (r.width > 160 || node instanceof SVGElement);
    const dx = wide ? pt.x - 12 - r.left : 0;
    ttTippy = tippy(node, {
      content, trigger: 'manual', interactive: true, appendTo: document.body, hideOnClick: false, placement: 'bottom-start', offset: [0, 6], duration: 0,
      getReferenceClientRect: wide ? () => { const q = node.getBoundingClientRect(); return { width: 0, height: q.height, x: q.left + dx, y: q.top, left: q.left + dx, right: q.left + dx, top: q.top, bottom: q.bottom }; } : null,
    });
    ttTippy.show();
    ttEl = ttTippy.popper;
    ttNode = node; ttAt = { x: r.left, y: r.top };
    const par = node.parentElement, v = node.getAttribute('data-tt');
    ttHl = par && par.classList.contains('fv-sbar') ? [...par.children].filter((c) => c.getAttribute('data-tt') === v) : [node];
    for (const n of ttHl) n.classList.add('tt-on');
  };

  {
    const root = $('#fv');
    let lpTimer = null, lpFired = false, lpStart = null;
    // The tooltip is in body, outside the report, so we watch the whole page. That way moving onto the tooltip
    // keeps it up.
    document.addEventListener('pointerover', (e) => {
      if (e.pointerType !== 'mouse') return;
      if (ttEl && ttEl.contains(e.target)) { clearTimeout(ttHideTimer); return; }
      const n = e.target.closest('[data-tt]');
      if (n && n === ttNode) clearTimeout(ttHideTimer);
      if (!n || n === ttNode) return;
      if (!ttPinned) showTT(n, { x: e.clientX, y: e.clientY });
    });
    document.addEventListener('pointerout', (e) => {
      if (e.pointerType !== 'mouse') return;
      const into = (x) => x && e.relatedTarget && x.contains(e.relatedTarget);
      // a short grace period lets the mouse cross over to the tooltip and its wowhead link
      if (ttEl && ttEl.contains(e.target)) { if (!ttPinned && !into(ttEl) && !into(ttNode)) { clearTimeout(ttHideTimer); ttHideTimer = setTimeout(hideTT, 250); } return; }
      const n = e.target.closest('[data-tt]');
      if (!n || into(n)) return;
      if (n === ttNode && !ttPinned && !into(ttEl)) { clearTimeout(ttHideTimer); ttHideTimer = setTimeout(hideTT, 250); }
    });
    root.addEventListener('pointerdown', (e) => {
      clearTimeout(lpTimer); lpFired = false;
      if (e.pointerType === 'mouse') return;
      const n = e.target.closest('[data-tt]');
      if (!n || n.hasAttribute('data-tt-tap')) return;
      lpStart = { x: e.clientX, y: e.clientY };
      lpTimer = setTimeout(() => { lpFired = true; showTT(n, lpStart); ttPinned = true; }, 450);
    });
    root.addEventListener('pointermove', (e) => { if (lpStart && Math.hypot(e.clientX - lpStart.x, e.clientY - lpStart.y) > 10) clearTimeout(lpTimer); });
    for (const ev of ['pointerup', 'pointercancel']) root.addEventListener(ev, () => { clearTimeout(lpTimer); lpStart = null; });
    root.addEventListener('contextmenu', (e) => { if (lpFired || lpStart) e.preventDefault(); });
    document.addEventListener('click', (e) => {
      if (lpFired) { lpFired = false; e.preventDefault(); e.stopPropagation(); return; }
      if (ttEl && ttEl.contains(e.target)) {
        // the wowhead link opens in a new tab; any other tap on the tooltip closes it
        if (e.target.closest('.tt-link a')) { e.stopPropagation(); setTimeout(hideTT, 0); return; }
        hideTT(); e.preventDefault(); e.stopPropagation(); return;
      }
      const n = e.target.closest ? e.target.closest('[data-tt]') : null;
      // A toggle, like a class icon in the class filter, does its job on click, so its tooltip closes instead of
      // staying pinned.
      if (n && n.hasAttribute('aria-pressed')) { hideTT(); return; }
      if (n && n.hasAttribute('data-tt-tap')) {
        if (n === ttNode && ttPinned) hideTT();
        else { showTT(n, { x: e.clientX, y: e.clientY }); ttPinned = true; }
        return;
      }
      if (n !== ttNode) hideTT();
      else if (n) ttPinned = true;
    }, true);
    document.addEventListener('keydown', (e) => { if (e.key === 'Escape') hideTT(); });
    // a scroll box that moves the tooltip's target away (the timeline, a wide table) closes it
    document.addEventListener('scroll', (e) => {
      if (!ttNode || e.target === document || !e.target.contains || !e.target.contains(ttNode)) return;
      const r = ttNode.getBoundingClientRect();
      if (Math.abs(r.left - ttAt.x) > 24 || Math.abs(r.top - ttAt.y) > 24) hideTT();
    }, true);
  }

  // ---------- modes and tabs ----------
  // The report's top level: DPS (the default), Tanking and Healing, each with its own tabs. A mode shows when
  // datasets.json has datasets for it ("mode": tank or heal; none means DPS), and each of its tabs when the dataset the
  // tab draws from is there. Raid can be one more entry here.
  //
  // DPS has the pages it always had, and the addresses it always had: #ranking, #spec, #<preset>, #changes/<update>.
  // Tanking and Healing share one set of pages (r-ranking, r-spec, r-races, r-method), drawn for the open mode, and
  // their addresses start with the mode: #tank (its Ranking), #tank/<tab>, #tank/<preset> (that preset's Specs page).
  const MODES = [
    { id: 'dps', label: 'DPS', title: 'DPS Report', tabs: [['ranking', 'Ranking'], ['spec', 'Specs'], ['races', 'Races'], ['compare', 'Compare'], ['changes', 'Changes'], ['method', 'Method']] },
    { id: 'tank', label: 'Tanking', title: 'Tanking Report', tabs: [['ranking', 'Ranking', 'tank_builds'], ['spec', 'Specs', 'tank_builds'], ['races', 'Races', 'tank_races'], ['method', 'Method', 'tank_method']] },
    { id: 'heal', label: 'Healing', title: 'Healing Report', tabs: [['ranking', 'Ranking', 'heal_builds'], ['spec', 'Specs', 'heal_builds'], ['races', 'Races', 'heal_races'], ['method', 'Method', 'heal_method']] },
  ];
  // Earlier phases' reports, frozen as they were built (tools/dps_report/archive). The site serves each in its own
  // folder, and the sim UI page and the single file link to the site's. Nothing of theirs loads until a link is clicked.
  const PHASES = [{ path: 'phase0/', label: 'Phase 0 report (archived)' }];
  {
    const base = window.fvSite ? '' : 'https://forever-dps.pages.dev/';
    const foot = $('#fv-phases');
    foot.replaceChildren(el('span', { class: 'fv-label', text: 'Earlier phases' }), ...PHASES.map((p) => el('a', { href: base + p.path, text: p.label })));
    foot.hidden = !PHASES.length;
  }
  const dsMode = (id) => dash.manifest[id]?.mode || 'dps';
  const modeTabs = (m) => m.tabs.filter(([, , need]) => !need || need in dash.manifest);
  const modes = MODES.filter((m) => Object.keys(dash.manifest).some((id) => dsMode(id) === m.id) && modeTabs(m).length);
  const modeOf = (id) => modes.find((m) => m.id === id);
  const curMode = () => modeOf(st.mode) || modes[0];
  // each mode's last tab and preset; DPS keeps its own in st.tab and st.build, as it always did
  const mst = (id = st.mode) => (st.mt[id] = st.mt[id] || { tab: 'ranking', build: null });
  const curTab = () => (st.mode === 'dps' ? st.tab : mst().tab);
  const pageOf = (mode, tab) => (mode === 'dps' ? tab : 'r-' + tab);
  // the preset the open mode's Specs page shows, its row, and any preset's row in the open mode
  const curBuildId = () => (st.mode === 'dps' ? st.build : mst().build);
  const curBuild = (id) => (rowsOf(curDs().builds) || []).find((x) => x.id === id);
  // a view's name in the address: its tab, the preset on the spec page, or the update a link opened on Changes
  const linkName = (tab) => {
    if (st.mode !== 'dps') {
      const b = tab === 'spec' ? mst().build || (rowsOf(curDs().builds) ? roleSpecId() : null) : null;
      return st.mode + (b ? '/' + b : tab === 'ranking' ? '' : '/' + tab);
    }
    return tab === 'spec' && st.build ? st.build : tab === 'changes' && st.chUp && chUpdate() ? 'changes/' + chUpdate().id : tab;
  };
  // The mode bar and the open mode's tabs. They're rebuilt when the mode changes; the layout's tabs are DPS's.
  let navMode = null;
  const drawNav = () => {
    const m = curMode();
    const bar = $('#fv-modes');
    bar.hidden = modes.length < 2;
    if (!bar.childElementCount) {
      bar.replaceChildren(...modes.map((x) => {
        const a = el('a', { class: 'fv-mode', href: '#' + (x.id === 'dps' ? '' : x.id), 'data-mode': x.id, role: 'tab', text: x.label });
        a.addEventListener('click', (e) => { e.preventDefault(); setMode(x.id); });
        return a;
      }));
    }
    bar.querySelectorAll('.fv-mode').forEach((a) => { const on = a.dataset.mode === m.id; a.classList.toggle('active', on); a.setAttribute('aria-selected', String(on)); });
    $('#fv-title').textContent = m.title;
    if (navMode !== m.id) {
      navMode = m.id;
      $('#fv-tabs').replaceChildren(...modeTabs(m).map(([tab, label]) => {
        const a = el('a', { class: 'nav-link fv-tab', role: 'tab', href: '#' + (m.id === 'dps' ? tab : m.id + (tab === 'ranking' ? '' : '/' + tab)), 'data-tab': tab, 'aria-selected': 'false', text: label });
        a.addEventListener('click', (e) => { e.preventDefault(); showTab(tab); });
        return el('li', { class: 'nav-item', role: 'presentation' }, a);
      }));
    }
    const tab = curTab();
    document.querySelectorAll('.fv-tab').forEach((b) => { b.setAttribute('aria-selected', String(b.dataset.tab === tab)); b.classList.toggle('active', b.dataset.tab === tab); });
  };
  const showPage = () => {
    const pid = pageOf(st.mode, curTab());
    document.querySelectorAll('.fv-page').forEach((p) => { p.hidden = p.dataset.page !== pid; p.classList.toggle('active', p.dataset.page === pid); });
  };
  let shownPage = null;
  // link: the view becomes a new history entry (the scroll it leaves kept on the old one); false leaves the address
  const showTab = (tab, link = true) => {
    const pid = pageOf(st.mode, tab), changed = shownPage !== pid, y = $('.sim-ui').scrollTop; // before the tab button scrolls into view
    if (st.mode === 'dps') st.tab = tab; else mst().tab = tab;
    persist();
    shownPage = pid;
    if (changed) { const pg = document.getElementById(pid); pg.classList.remove('in'); void pg.offsetWidth; pg.classList.add('in'); }
    drawNav();
    showPage();
    // on a phone the header scrolls sideways: bring the open tab into view
    document.querySelector('.fv-tab.active')?.scrollIntoView({ block: 'nearest', inline: 'nearest' });
    if (link) dash.setLink(linkName(tab), true, y);
    hideTip(); hideTT();
    render();
  };
  // A mode opens on the tab it was last on.
  const setMode = (id) => {
    if (!modeOf(id) || id === st.mode) return;
    st.mode = id;
    showTab(curTab());
    $('.sim-ui').scrollTo({ top: 0 });
  };
  const openSpec = (id) => {
    if (st.mode !== 'dps') { openRoleSpec(id); return; }
    id = dutyBase(id);
    const swap = st.tab === 'spec' && st.build !== id;
    st.build = id; st.sample = 0; persist(); showTab('spec'); $('.sim-ui').scrollTo({ top: 0 });
    if (swap) for (const n of [$('#sp-head'), $('#sp-tiles')]) { n.classList.remove('fv-swap'); void n.offsetWidth; n.classList.add('fv-swap'); }
  };
  // swipe the spec banner for the next or previous preset
  {
    let sx = null, sy = null;
    const head = $('#sp-head');
    head.addEventListener('touchstart', (e) => { const t = e.touches[0]; sx = t.clientX; sy = t.clientY; }, { passive: true });
    head.addEventListener('touchend', (e) => {
      if (sx == null) return;
      const t = e.changedTouches[0], dx = t.clientX - sx, dy = t.clientY - sy;
      sx = null;
      if (Math.abs(dx) > 60 && Math.abs(dy) < 45) (dx < 0 ? $('#sp-next') : $('#sp-prev')).click();
    }, { passive: true });
  }
  // jump to a section of the spec page
  // It sticks under the header, and the section we are reading gets the gold line.
  {
    const cards = [...document.querySelectorAll('#spec [data-jump]')];
    const bar = $('#sp-jump-bar'), scroller = document.querySelector('.dps-report-sim-ui') || document.scrollingElement;
    let picked = -1;
    const links = cards.map((card, i) => {
      const bt = el('button', { class: 'nav-link', type: 'button', text: card.dataset.jump });
      bt.addEventListener('click', () => {
        picked = i;
        const d = card.querySelector(':scope > details'); if (d) d.open = true;
        // Aim for where the bar sits once it sticks under the header, not where it is now.
        const stuckBottom = document.querySelector('.sim-header').getBoundingClientRect().bottom + bar.offsetHeight;
        const top = card.getBoundingClientRect().top - stuckBottom - 8;
        scroller.scrollBy({ top, behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth' });
      });
      return bt;
    });
    $('#sp-jump').replaceChildren(...links.map((bt) => el('li', { class: 'nav-item' }, bt)));
    const spy = () => {
      if (bar.offsetParent === null) return;
      const r = bar.getBoundingClientRect(), head = document.querySelector('.sim-header').getBoundingClientRect().bottom;
      bar.classList.toggle('stuck', r.top <= head + 1);
      // Two cards side by side start at the same height. Of those, the one we clicked wins, or else the left one.
      const tops = cards.map((c) => c.getBoundingClientRect().top);
      const passed = tops.filter((t) => t <= r.bottom + 24);
      const rowTop = passed.length ? Math.max(...passed) : tops[0];
      const row = cards.map((_, i) => i).filter((i) => Math.abs(tops[i] - rowTop) < 4);
      const on = row.includes(picked) ? picked : row[0];
      links.forEach((bt, i) => bt.classList.toggle('active', i === on));
    };
    scroller.addEventListener('scroll', spy, { passive: true });
    new ResizeObserver(spy).observe(bar);
  }
  // A Specs card's "How ...?" button opens its note (.fv-about-body, hidden in the card) in the page's one modal.
  // The note is copied when it opens, so its figures are the ones fillStatic has filled in by then.
  {
    const modal = $('#about-modal');
    document.querySelectorAll('.fv-about-btn').forEach((bt) => bt.addEventListener('click', (e) => {
      e.stopPropagation(); hideTip();
      const note = document.getElementById(bt.dataset.about);
      modal.querySelector('.modal-title').textContent = note.dataset.title;
      modal.querySelector('.modal-body').replaceChildren(...[...note.children].map((n) => n.cloneNode(true)));
      modal.showModal();
      modal.scrollTop = 0;
    }));
    modal.querySelector('.btn-close').addEventListener('click', () => modal.close());
    // A click outside the panel (on the dimmed page) closes it, as in the sim UI's modals.
    modal.addEventListener('click', (e) => { if (e.target === modal || e.target.classList.contains('modal-dialog')) modal.close(); });
  }

  // ---------- shared pieces ----------
  // The class filter looks like the sim UI's race picker: a label that says what we picked, then a row of class icons.
  // The picked class is lit with a gold ring and the others are dimmed. Clicking the picked class again shows all.
  //
  // avail, when given, is the classes to offer. The others are hidden.
  const classChips = (host, key, avail) => {
    const m = iconMap();
    const name = st[key] === 'All' ? 'All classes' : st[key];
    // Built already, unless the only child is the Races spec selector the layout puts in the row.
    const value = host.querySelector('.fv-pick-value');
    if (value && (host.dataset.icons === '1' || !m)) {
      value.textContent = name;
      host.querySelectorAll('button').forEach((b) => { b.setAttribute('aria-pressed', String(b.dataset.c === st[key])); b.classList.toggle('active', b.dataset.c === st[key]); b.hidden = !!avail && !avail.has(b.dataset.c); });
      return;
    }
    host.dataset.icons = m ? '1' : '0';
    host.classList.add('fv-icon-picker');
    // A spec selector at the end of the row (the Races filters) stays there.
    const spec = host.querySelector('.fv-scope-spec');
    host.replaceChildren(el('span', { class: 'fv-label fv-rowlabel', text: 'Class' }),
      el('div', { class: 'fv-pick-options' }, ...CLASSES.map((c) => {
        const u = m && m.get('classicon_' + c.toLowerCase());
        const b = el('button', { type: 'button', class: 'fv-pick-option' + (c === st[key] ? ' active' : ''), 'data-c': c, 'aria-label': c, 'aria-pressed': String(c === st[key]), 'data-tt': 'c:' + c, style: u ? `background-image:url("${u}")` : `background:${ccol(c)}` });
        b.addEventListener('click', () => { st[key] = st[key] === c ? 'All' : c; persist(); render(); });
        b.hidden = !!avail && !avail.has(c);
        return b;
      })), el('span', { class: 'fv-pick-value', text: name }), ...(spec ? [spec] : []));
  };
  const fail = (host) => { host.replaceChildren(el('div', { class: 'fv-fail', text: 'Failed to load' })); };
  const waitOr = (host, ids) => {
    const ss = ids.map(statusOf);
    if (ss.some((s) => s === 'error' || s === 'connect' || s === 'declined' || s === 'missing')) { fail(host); return false; }
    if (ss.some((s) => s !== 'ok')) { host.classList.add('dash-skeleton'); return false; }
    host.classList.remove('dash-skeleton');
    return true;
  };
  // A Spec card never shows another preset: while this preset's data loads its old content is cleared, and every
  // drawn host is stamped with the preset it shows (data-build).
  const specWait = (host, ids, b, extras = []) => {
    if (waitOr(host, ids)) { host.dataset.build = b.id; return true; }
    if (host.querySelector(':scope > .fv-fail')) { host.dataset.build = b.id; return false; }
    if (host.dataset.build !== b.id) { host.replaceChildren(); for (const x of extras) if (x) { x.replaceChildren(); (x.closest('table') || x).dataset.build = ''; } host.dataset.build = ''; }
    return false;
  };
  const sortedBuildOptions = (sel, builds, value) => {
    if (sel.dataset.filled !== String(builds.length)) {
      sel.replaceChildren();
      for (const c of CLASSES) {
        const g = el('optgroup', { label: c });
        builds.filter((b) => b.class === c).sort((a, b) => b.dps - a.dps).forEach((b) => g.append(el('option', { value: b.id, text: `${b.label} · ${f1(b.dps)}` })));
        if (g.childElementCount) sel.append(g);
      }
      sel.dataset.filled = String(builds.length);
    }
    sel.value = value;
  };
  // A dropdown with an icon on each option, in place of a <select> (which can't show images). The button looks
  // like the page's selects, and the menu like the sim UI's dropdowns. A re-render (when a dataset finishes
  // loading) keeps an open menu open.
  //
  // items are { header } rows or { value, text, icon, end, disabled } options. icon is a function, because we
  // need a fresh icon element for the button and for the menu.
  const iselShow = (host, open) => {
    host.classList.toggle('open', open);
    host.querySelector('.fv-isel-menu')?.classList.toggle('show', open);
    host.querySelector('.fv-isel-btn')?.setAttribute('aria-expanded', String(open));
  };
  const iconSelect = (host, items, value, onPick, btnText) => {
    host.classList.add('fv-isel');
    const open = host.classList.contains('open');
    const cur = items.find((it) => !it.header && it.value === value);
    const btn = el('button', { type: 'button', class: 'form-select fv-isel-btn', 'aria-haspopup': 'listbox', 'aria-expanded': String(open), 'aria-label': host.dataset.label || '' },
      cur?.icon?.() || '', el('span', { class: 'fv-isel-text', text: cur ? btnText?.(cur) ?? cur.text : '' }));
    const menu = el('div', { class: 'dropdown-menu fv-isel-menu' + (open ? ' show' : ''), role: 'listbox' },
      ...items.map((it) => (it.header ? el('h6', { class: 'dropdown-header', style: it.color ? `color:${it.color}` : '', text: it.header })
        : el('button', { type: 'button', role: 'option', class: 'dropdown-item' + (it.value === value ? ' active' : ''), 'aria-selected': String(it.value === value), 'data-v': it.value, ...(it.disabled ? { disabled: '' } : {}) },
          it.icon?.() || '', el('span', { class: 'fv-isel-text', text: it.text }), it.end ? el('small', { class: 'fv-isel-end', text: it.end }) : ''))));
    const opts = () => [...menu.querySelectorAll('.dropdown-item:not([disabled])')];
    btn.addEventListener('click', (e) => {
      e.stopPropagation();
      const o = !host.classList.contains('open');
      document.querySelectorAll('.fv-isel.open').forEach((h) => h !== host && iselShow(h, false));
      iselShow(host, o);
      // We scroll the picked option into the middle of the menu, without scrolling the page.
      const a = menu.querySelector('.active');
      if (o && a) menu.scrollTop = a.offsetTop - (menu.clientHeight - a.offsetHeight) / 2;
    });
    btn.addEventListener('keydown', (e) => {
      if (e.key !== 'ArrowDown' && e.key !== 'ArrowUp') return;
      e.preventDefault();
      if (!host.classList.contains('open')) btn.click();
      (menu.querySelector('.active:not([disabled])') || opts()[0])?.focus();
    });
    menu.addEventListener('keydown', (e) => {
      const all = opts(), i = all.indexOf(document.activeElement);
      if (e.key === 'ArrowDown' || e.key === 'ArrowUp') { e.preventDefault(); all[Math.max(0, Math.min(all.length - 1, i + (e.key === 'ArrowDown' ? 1 : -1)))]?.focus(); }
      if (e.key === 'Escape' || e.key === 'Tab') { iselShow(host, false); if (e.key === 'Escape') btn.focus(); }
    });
    menu.addEventListener('click', (e) => {
      const it = e.target.closest('.dropdown-item');
      if (!it || it.disabled) return;
      e.stopPropagation();
      iselShow(host, false);
      btn.focus();
      if (it.dataset.v !== value) onPick(it.dataset.v);
    });
    host.replaceChildren(btn, menu);
  };
  document.addEventListener('click', (e) => { for (const h of document.querySelectorAll('.fv-isel.open')) if (!h.contains(e.target)) iselShow(h, false); });
  document.addEventListener('keydown', (e) => { if (e.key === 'Escape') document.querySelectorAll('.fv-isel.open').forEach((h) => iselShow(h, false)); });
  // The Specs tab's preset picker: each preset with its spec icon and DPS, grouped by class (best first) under a
  // header in the class colour. The hidden #sp-pick select keeps the same choice for scripts that drive the page.
  const specPicker = (builds, value) => {
    const items = CLASSES.flatMap((c) => {
      const bs = builds.filter((b) => b.class === c).sort((a, b) => b.dps - a.dps);
      return bs.length ? [{ header: c, color: ccol(c) }, ...bs.map((b) => ({ value: b.id, text: b.build, label: `${b.build} · ${b.class}`, icon: () => specIco(b, ''), end: f1(b.dps) }))] : [];
    });
    iconSelect($('#sp-isel'), items, value, (v) => openSpec(v), (it) => it.label);
  };
  const buildOrder = (builds) => CLASSES.flatMap((c) => builds.filter((b) => b.class === c).sort((a, b) => b.dps - a.dps));

  // ---------- ranking ----------
  // a segmented control bound to one state key
  const seg = (host, key, opts, onPick) => {
    // We build the buttons only once, but onPick changes with each call. On the Specs page it draws the preset it
    // was made for, so the buttons call the latest one, or a click after switching presets draws the old preset.
    host._onPick = onPick;
    const sig = opts.map((o) => o[0] + (o[2] ? '+' : '')).join('|');
    if (host.dataset.built !== sig) {
      host.replaceChildren(...opts.map(([v, lbl, ico]) => {
        const b = el('button', { 'data-v': v }, ico || null, lbl);
        b.addEventListener('click', (e) => { e.stopPropagation(); st[key] = v; persist(); hideTip(); if (host._onPick) host._onPick(v); else render(); });
        return b;
      }));
      host.dataset.built = sig;
    }
    host.querySelectorAll('button').forEach((b) => b.setAttribute('aria-pressed', String(b.dataset.v === String(st[key]))));
  };
  const SORTS = [['dps', 'Mean'], ['p10', 'Unlucky'], ['p90', 'Lucky'], ['cv', 'Steadiest']];
  // a duty preset plays its base preset's role
  const roleOf = () => {
    const m = new Map((rowsOf('roles') || []).map((r) => [r.build, r.role]));
    for (const b of rowsOf('builds') || []) if (isVar(b) && !m.has(b.id)) m.set(b.id, m.get(b.baseBuild));
    return m;
  };
  // Each part of a ranking bar names itself in a small tooltip while the mouse is on it: the mean bar, the box
  // of the middle half of fights, the 10th to 90th percentile whisker and the median tick. They're too thin to
  // aim at one by one, so we go by where the mouse is along the bar. All bars share one tooltip.
  //
  // The tooltip is one block of inline text, so the sim UI's sticky tooltips don't offer to pin it.
  let partTippy = null;
  const partTip = (track, b, max) => {
    let last = null;
    const hide = () => { partTippy?.hide(); last = null; };
    track.addEventListener('pointermove', (e) => {
      if (e.pointerType !== 'mouse') return;
      const r = track.getBoundingClientRect(), v = (e.clientX - r.left) / r.width * max, pxPerDps = r.width / max;
      const part = Math.abs(v - b.p50) * pxPerDps <= 4 ? ['Median', f1(b.p50)]
        : v >= b.p25 && v <= b.p75 ? ['Middle half of fights', `${f1(b.p25)}–${f1(b.p75)}`]
          : v >= b.p10 && v <= b.p90 ? ['10th–90th percentile', `${f1(b.p10)}–${f1(b.p90)}`]
            : v <= b.dps ? ['Mean', f1(b.dps)] : null;
      if (!part) { hide(); return; }
      if (!partTippy) partTippy = tippy(el('span'), { trigger: 'manual', appendTo: document.body, placement: 'top', offset: [0, 12], duration: 0, content: '' });
      if (last !== part[0]) { partTippy.setContent(el('span', { class: 'fv-parttip' }, el('span', { class: 't', text: part[0] }), el('br'), el('b', { text: part[1] }), ' DPS')); last = part[0]; }
      const px = e.clientX, py = r.top + r.height / 2;
      partTippy.setProps({ getReferenceClientRect: () => ({ width: 0, height: 0, x: px, y: py, left: px, right: px, top: py, bottom: py }) });
      partTippy.show();
    });
    track.addEventListener('pointerleave', hide);
  };
  const drawRanking = () => {
    const host = $('#rank-chart');
    classChips($('#rank-classes'), 'cls');
    const main = mainSecs();
    if (!st.len && rowsOf('builds')) st.len = String(main);
    const lens = [...new Set([main, ...(statusOf('lengths') === 'ok' ? rowsOf('lengths').map((r) => +r.secs) : [])])].sort((a, b) => a - b).map(String);
    seg($('#rank-len'), 'len', lens.map((v) => [v, v + 's']));
    $('#rank-lenbar').classList.toggle('off', !!st.len && +st.len !== main);
    seg($('#rank-sort'), 'sort', SORTS);
    seg($('#rank-role'), 'role', [['All', 'All roles'], ['Melee', 'Melee'], ['Ranged', 'Ranged'], ['Caster', 'Caster']]);
    // With a class picked, the roles it has no preset for are off. A class with one role shows that role, with the
    // whole role filter off. The picked role comes back when the class filter is cleared.
    const roleMap = roleOf();
    const clsRoles = st.cls !== 'All' ? new Set((rankB() || []).filter((b) => b.class === st.cls).map((b) => roleMap.get(b.id)).filter(Boolean)) : null;
    const role = !clsRoles?.size ? st.role : clsRoles.size === 1 ? [...clsRoles][0] : clsRoles.has(st.role) ? st.role : 'All';
    $('#rank-role').querySelectorAll('button').forEach((bt) => {
      const v = bt.dataset.v;
      bt.setAttribute('aria-pressed', String(v === role));
      bt.disabled = !!clsRoles?.size && (clsRoles.size === 1 || (v !== 'All' && !clsRoles.has(v)));
    });
    const fi = (n) => (iconMap() ? iconImg(n, 'fv-ico') : null);
    seg($('#rank-fac'), 'fac', [['All', 'Both factions'], ['Horde', 'Horde', fi('ui_hordeicon')], ['Alliance', 'Alliance', fi('ui_allianceicon')]]);
    // With one class picked there's nothing to pick the best of, so the chip is off until the class filter is cleared.
    const oneCls = st.cls !== 'All', best = st.best && !oneCls;
    $('#rank-best').disabled = oneCls;
    $('#rank-best').title = oneCls ? 'Off while one class is picked.' : '';
    $('#rank-best').setAttribute('aria-pressed', String(best));
    $('#rank-enc').setAttribute('aria-pressed', String(!!st.enc));
    $('#rank-duty').setAttribute('aria-pressed', String(!!st.showDuty));
    $('#rank-long').setAttribute('aria-pressed', String(!!st.showLong));
    const filtered = st.cls !== 'All' || (role !== 'All' && !(clsRoles?.size === 1)) || st.fac !== 'All' || best;
    $('#rank-reset').hidden = !filtered;
    if (!waitOr(host, ['builds', 'lengths'])) return;
    const builds = rankB(), lengths = rowsOf('lengths'), roles = roleOf();
    const L = +st.len;
    $('#rank-sort').parentElement.hidden = L !== main;
    const lenMap = new Map(lengths.filter((r) => r.secs === L).map((r) => [r.build, r]));
    let rows = builds.filter((b) => (st.cls === 'All' || b.class === st.cls) && (st.fac === 'All' || b.faction === st.fac) && (role === 'All' || roles.get(b.id) === role));
    const val = (b) => (L === main ? b.dps : (lenMap.get(b.id)?.dps ?? 0) * asmFactor(b.id, L));
    const sortKey = L === main ? st.sort : 'dps';
    const key = { dps: val, p10: (b) => b.p10, p90: (b) => b.p90, cv: (b) => -b.cv }[sortKey] || val;
    rows = rows.sort((a, b) => key(b) - key(a));
    if (best) { const seen = new Set(); rows = rows.filter((b) => !seen.has(b.class) && seen.add(b.class)); }
    const max = d3.max(builds, (b) => Math.max(L === main ? b.p90 : 0, val(b))) * 1.02;
    const x = (v) => (100 * v / max) + '%';
    const top = d3.max(builds, val);
    if (!rows.length) { host.replaceChildren(el('p', { class: 'fv-note', text: 'No preset matches these filters.' })); return; }
    // A row within the sim's luck of the row shown above it, on the figure the list is sorted by: the mean (or the DPS
    // at the picked length), or the 10th or 90th percentile. Steadiest gets no mark, since the spread's error depends
    // on the shape of each preset's luckiest and unluckiest fights.
    const figOf = { dps: (b) => [val(b), L === main ? b.se : (lenMap.get(b.id)?.se ?? 0) * asmFactor(b.id, L)], p10: (b) => [b.p10, PCT_SE * b.se], p90: (b) => [b.p90, PCT_SE * b.se] }[sortKey];
    const figName = { p10: '10th percentile', p90: '90th percentile' }[sortKey];
    const tieAbove = (i) => {
      if (!figOf || i === 0) return null;
      const [a, sa] = figOf(rows[i]), [p, sp] = figOf(rows[i - 1]);
      return isTie(a, sa, p, sp) ? tieText(figName ? `${rows[i - 1].label}'s ${figName}` : rows[i - 1].label, a, sa, p, sp) : null;
    };
    host.replaceChildren(...rows.map((b, i) => {
      const v = val(b), tie = tieAbove(i);
      const valEl = el('span', { class: 'fv-row-val', text: f1(v) });
      if (L === main) mark(valEl, 'builds', 'dps', 'id=' + enc(b.id));
      else mark(valEl, 'lengths', 'dps', `build=${enc(b.id)}&secs=${L}`);
      const gap = 100 * (1 - v / top);
      const extra = L === main && sortKey === 'p10' ? `10th ${f1(b.p10)}` : L === main && sortKey === 'p90' ? `90th ${f1(b.p90)}` : L === main && sortKey === 'cv' ? `spread ${f2(b.cv)}%` : gap < 0.05 ? 'top' : `−${f1(gap)}%`;
      const track = el('div', { class: 'fv-track' }, el('span', { class: 'fv-bar', style: `width:${x(v)};background:${ccol(b.class)}` }));
      if (L === main) {
        track.append(el('span', { class: 'fv-whisk', style: `left:${x(b.p10)};width:calc(${x(b.p90)} - ${x(b.p10)})` }),
          el('span', { class: 'fv-box', style: `left:${x(b.p25)};width:calc(${x(b.p75)} - ${x(b.p25)})` }),
          el('span', { class: 'fv-med', style: `left:${x(b.p50)}` }));
        partTip(track, b, max);
      }
      const row = el('button', { class: 'fv-row' + (i === 0 && rows.length > 1 ? ' top' : '') + (tie ? ' tied' : ''), 'data-tip': '1', 'data-id': b.id, 'aria-label': `${b.label}, ${f1(v)} DPS${tie ? `. ${tie}` : ''}` },
        el('span', { class: 'fv-row-pos' }, String(i + 1), tie ? tieMark(tie) : null),
        specIco(b) || el('span', { class: 'fv-dot', style: `background:${ccol(b.class)}` }),
        el('span', { class: 'fv-row-main' },
          el('span', { class: 'fv-row-name' }, el('b', { text: rowName(b) }), el('span', { text: '· ' + b.class })),
          el('span', { class: 'fv-row-sub' }, tt(raceIco(b.raceIcon), `r:${b.race}:${b.class}`, false, b.id), el('em', { text: b.race }),
            iconMap() ? iconImg(b.faction === 'Horde' ? 'ui_hordeicon' : 'ui_allianceicon', 'fv-ico') : null,
            isEnc(b) ? encBadge(b) : null, isDuty(b) ? dutyBadge(b, builds) : null, isLong(b) ? longBadge(b, builds) : null)),
        el('span', { class: 'fv-row-end' }, valEl, el('span', { class: 'fv-row-gap', text: extra })),
        track);
      row.addEventListener('click', (e) => {
        e.stopPropagation();
        if (row.classList.contains('is-hl')) { openSpec(b.id); return; }
        const card = $('#rank-card'), cr = card.getBoundingClientRect(), rr = row.getBoundingClientRect();
        const behind = gap < 0.05 ? el('span', { class: 'fv-tip-m', text: 'top' }) : tipDelta(-gap);
        const race = el('span', {}, raceIco(b.raceIcon), ` ${b.race}`);
        const se = lenMap.get(b.id)?.se;
        const lines = L === main
          ? [tipKey(f1(b.dps), 'DPS', `± ${f2(b.se)}`), tipGrid([['Rank', el('span', {}, `${rankOf(b, builds)} of ${builds.length} · `, behind)], ['10th–90th', `${f1(b.p10)}–${f1(b.p90)}`],
            ['Middle half', `${f1(b.p25)}–${f1(b.p75)}`], ['Spread', `${f2(b.cv)}%`], ['Race', race], isEnc(b) ? ['Boss', `${b.encounter} · advantaged`] : null, isDuty(b) ? [isPet(b) ? 'Pet' : 'Duty', dutyCostEl(b, builds)] : null, isLong(b) ? ['Long cooldown', longGainEl(b, builds)] : null])]
          : [tipKey(f1(v), 'DPS', se != null ? `± ${f2(se)} at ${L}s` : `at ${L}s`), tipGrid([[`vs ${main}s`, el('span', {}, `${f1(b.dps)} · `, tipDelta(100 * (v / b.dps - 1)))], ['vs the top', behind], ['Race', race]])];
        if (tie) lines.push(tipNote('≈ ', tie));
        if (b.asmEst) lines.push(tipNote(ASM_EST));
        showTip(card, rr.left - cr.left + 30, rr.bottom - cr.top + 6, tipTitle(b.label, null, specIco(b, '')), lines, { hl: row, open: b.id, below: true });
      });
      return row;
    }));
  };
  $('#rank-best').addEventListener('click', (e) => { e.stopPropagation(); st.best = !st.best; persist(); render(); });
  $('#rank-duty').addEventListener('click', (e) => { e.stopPropagation(); st.showDuty = !st.showDuty; persist(); hideTip(); render(); });
  $('#rank-long').addEventListener('click', (e) => { e.stopPropagation(); st.showLong = !st.showLong; persist(); hideTip(); render(); });
  $('#rank-enc').addEventListener('click', (e) => { e.stopPropagation(); st.enc = !st.enc; if (!st.enc && st.build && isEnc((rowsOf('builds') || []).find((b) => b.id === st.build))) st.build = (rowsOf('builds') || []).find((b) => b.id === st.build).baseBuild; persist(); hideTip(); render(); });
  $('#rank-reset').addEventListener('click', (e) => { e.stopPropagation(); Object.assign(st, { cls: 'All', role: 'All', fac: 'All', best: false }); persist(); render(); });

  // line chart of DPS by fight length; tap or hover anywhere for a crosshair readout of the nearest line
  const drawLenChart = (host, series, opts = {}) => {
    const W = host.clientWidth, H = opts.h || Math.max(220, Math.min(300, W * 0.7));
    const m = { l: 42, r: opts.endLabels ? 70 : 14, t: 12, b: 28 };
    const xs = [...new Set(series.flatMap((s) => s.pts.map((p) => p.s)))].sort((a, b) => a - b);
    const x = d3.scaleLinear(d3.extent(xs), [m.l + 8, W - m.r]);
    const all = series.flatMap((s) => s.pts.map((p) => p.v)).concat(opts.ref != null ? [opts.ref] : []);
    const y = d3.scaleLinear(opts.yDomain || d3.extent(all), [H - m.b, m.t]).nice();
    const xTicks = opts.xTicks || xs, xFmt = opts.xFmt || ((d) => d + 's');
    const svg = d3.create('svg').attr('width', '100%').attr('viewBox', `0 0 ${W} ${H}`).attr('height', H);
    svg.append('g').attr('transform', `translate(0,${H - m.b})`).call(d3.axisBottom(x).tickValues(xTicks).tickFormat((d, i) => (W >= 480 || i === xTicks.length - 1 ? xFmt(d) : String(d))).tickSizeOuter(0)).attr('font-size', null).attr('font-family', null)
      .call((g) => g.selectAll('line,path').style('stroke', 'var(--cds-chart-axis)'));
    svg.append('g').attr('transform', `translate(${m.l},0)`).call(d3.axisLeft(y).ticks(5).tickFormat(opts.fmt || f0).tickSize(-(W - m.l - m.r))).attr('font-size', null).attr('font-family', null)
      .call((g) => { g.select('.domain').remove(); g.selectAll('line').style('stroke', 'var(--cds-chart-grid)'); });
    if (opts.ref != null) svg.append('line').attr('x1', m.l).attr('x2', W - m.r).attr('y1', y(opts.ref)).attr('y2', y(opts.ref)).style('stroke', 'var(--cds-chart-reference)').attr('stroke-dasharray', '4 3');
    const line = d3.line().x((p) => x(p.s)).y((p) => y(p.v));
    const paths = new Map();
    for (const s of series) {
      paths.set(s, svg.append('path').attr('d', line(s.pts)).style('fill', 'none').style('stroke', s.color).attr('stroke-width', s.w || 2)
        .attr('stroke-linecap', 'round').attr('stroke-linejoin', 'round').attr('opacity', s.op ?? 1));
      if (s.dots) svg.append('g').selectAll('circle').data(s.pts).join('circle').attr('cx', (p) => x(p.s)).attr('cy', (p) => y(p.v)).attr('r', 3.5).style('fill', s.color).style('pointer-events', 'none');
      if (opts.endLabels) {
        const last = s.pts[s.pts.length - 1];
        svg.append('text').attr('x', x(last.s) + 6).attr('y', y(last.v) + 4).text(`${s.short || s.name} ${opts.fmt ? opts.fmt(last.v) : f0(last.v)}`).style('fill', s.color);
      }
    }
    const rule = svg.append('line').attr('y1', m.t).attr('y2', H - m.b).style('stroke', 'var(--color-fg)').attr('stroke-dasharray', '3 3').attr('opacity', 0).style('pointer-events', 'none');
    const dot = svg.append('circle').attr('r', 5).style('fill', 'var(--color-panel)').attr('stroke-width', 2.5).attr('opacity', 0).style('pointer-events', 'none');
    const pickable = series.filter((s) => s.pick !== false);
    const focusOn = (s) => { for (const [ss, pa] of paths) pa.attr('opacity', !s ? ss.op ?? 1 : ss === s ? 1 : Math.min(ss.op ?? 1, 0.12)).attr('stroke-width', ss === s ? 3 : ss.w || 2); };
    // With no line asked for, the picked one (opts.hlId) stays lit, or none.
    const highlight = (id) => { const want = id || opts.hlId; focusOn(want ? series.find((q) => q.id === want) || null : null); };
    // The tooltip shows where the pointer is. While the mouse stays on the same line and length, we leave the tooltip
    // where it is, so the mouse can reach its button.
    let shown = null;
    const leave = () => { hideTip(); rule.attr('opacity', 0); dot.attr('opacity', 0); highlight(null); if (opts.onHover) opts.onHover(null); };
    const pick = (e, pinned, now) => {
      const [px, py] = d3.pointer(e, svg.node());
      const sx = xs.reduce((a, b) => (Math.abs(x(b) - px) < Math.abs(x(a) - px) ? b : a));
      let best = null, bd = Infinity;
      for (const s of pickable) { const p = s.pts.find((q) => q.s === sx); if (p && Math.abs(y(p.v) - py) < bd) { bd = Math.abs(y(p.v) - py); best = [s, p]; } }
      if (!best) return;
      const [s, p] = best;
      const key = s.id + '|' + sx;
      if (!pinned && tipEl && shown === key) { clearTimeout(tipWait); return; }
      if (!pinned && !now && tipEl) { tipHover(() => pick(e, false, true)); return; }
      shown = key;
      rule.attr('x1', x(sx)).attr('x2', x(sx)).attr('opacity', 0.5);
      dot.attr('cx', x(sx)).attr('cy', y(p.v)).style('stroke', s.color).attr('opacity', 1);
      if (opts.focus) focusOn(s);
      if (opts.onHover) opts.onHover(s.id);
      // A few lines: the others' values at this length in a grid. Many lines: a small table of the picked line at every
      // length takes their place.
      const others = series.length <= 3 ? tipGrid(series.filter((q) => q !== s).map((q) => { const pp = q.pts.find((r) => r.s === sx); return pp ? [el('span', {}, tipSw(q.color), q.short || q.name), opts.tipMain ? opts.tipMain(pp)[0] : `${f1(pp.v)} DPS`] : null; })) : null;
      const [hx, hy] = d3.pointer(e, host);
      const strip = series.length > 3 && opts.strip !== false ? el('div', { class: 'fv-tip-strip' }, ...s.pts.flatMap((q) => [
        el('span', { class: 'k' + (q.s === sx ? ' on' : ''), text: `${q.s}s` }),
        el('span', { class: 'v' + (q.s === sx ? ' on' : ''), text: opts.fmt ? opts.fmt(q.v) : f0(q.v) }),
      ])) : null;
      // tipMain gives the key figure and what it compares to; tipRows any further [label, value] rows
      const main = opts.tipMain ? opts.tipMain(p) : [`${f1(p.v)} DPS`];
      showTip(host, hx, hy, tipTitle(s.name, opts.tipSub ? opts.tipSub(sx) : `${sx}s`, tipSw(s.color)), [tipKey(main[0], null, main[1]), opts.tipRows ? tipGrid(opts.tipRows(p)) : null, others, strip],
        { open: s.id && opts.open ? s.id : null, pinned, onLeave: leave, onHide: () => { shown = null; rule.attr('opacity', 0); dot.attr('opacity', 0); } });
      if (pinned && opts.onPick) opts.onPick(s.id);
    };
    if (opts.refLabel && opts.ref != null) svg.append('text').attr('x', W - m.r).attr('y', y(opts.ref) - 4).attr('text-anchor', 'end').style('fill', 'var(--color-fg-muted)').text(opts.refLabel);
    svg.append('rect').attr('x', m.l).attr('y', 0).attr('width', Math.max(0, W - m.l - m.r + 8)).attr('height', H - m.b).style('fill', 'transparent').attr('data-tip', '1').style('cursor', 'crosshair')
      .on('click', (e) => { e.stopPropagation(); pick(e, true); })
      .on('pointermove', (e) => { if (e.pointerType === 'mouse' && !tipPinned) pick(e, false); })
      .on('pointerleave', (e) => { if (e.pointerType === 'mouse' && !tipPinned) tipHover(leave); });
    host.replaceChildren(svg.node());
    highlight(null);
    // Something outside the chart, like a list of the same presets, can light up one line.
    return { highlight };
  };

  const drawLenAll = () => {
    const host = $('#lenchart');
    if (!waitOr(host, ['lengths', 'builds'])) return;
    const builds = visB(), lengths = rowsOf('lengths');
    const by = d3.group(lengths, (r) => r.build), main = mainSecs();
    const series = builds.map((b) => {
      const pts = (by.get(b.id) || []).sort((p, q) => p.secs - q.secs);
      const base = pts.find((p) => p.secs === main)?.dps || 1;
      const on = st.cls === 'All' || b.class === st.cls;
      return { id: b.id, name: b.label, color: ccol(b.class), op: on ? 0.9 : 0.08, pick: on, w: on && st.cls !== 'All' ? 2 : 1.5, dots: on && st.cls !== 'All', pts: pts.map((p) => ({ s: p.secs, v: (100 * p.dps * asmFactor(b.id, p.secs)) / (base * asmFactor(b.id, main)), dps: p.dps * asmFactor(b.id, p.secs) })) };
    }).sort((a, b) => a.op - b.op);
    drawLenChart(host, series, { fmt: (v) => d3.format('.0f')(v) + '%', ref: 100, focus: true, open: true, hlId: st.hlLen, onPick: (id) => { st.hlLen = id; persist(); }, tipMain: (p) => [`${f1(p.dps)} DPS`, p.s === main ? null : el('span', {}, tipDelta(p.v - 100), ` vs ${main}s`)] });
  };

  // ---------- mana ----------
  // How a preset's mana runs down over a long fight, from 100 logged 480s fights each. The chart is the average mana
  // and the list says when a typical fight first drops below 10%. Warriors and rogues don't use mana.
  const mmss = (v) => `${Math.floor(v / 60)}:${String(Math.round(v % 60)).padStart(2, '0')}`;
  const drawMana = () => {
    const host = $('#manachart'), list = $('#mana-list');
    if (!waitOr(host, ['mana', 'mana_summary', 'builds'])) return;
    const builds = visB(), curves = d3.group(rowsOf('mana'), (r) => r.build);
    const sum = new Map(rowsOf('mana_summary').map((r) => [r.build, r]));
    const manaBuilds = builds.filter((b) => b.class !== 'Warrior' && b.class !== 'Rogue');
    const shown = manaBuilds.filter((b) => sum.has(b.id) && (st.cls === 'All' || b.class === st.cls));
    const missing = manaBuilds.filter((b) => !sum.has(b.id) && (st.cls === 'All' || b.class === st.cls));
    $('#mana-sum').textContent = st.cls === 'Warrior' || st.cls === 'Rogue' ? `${st.cls}s don't use mana.`
      : missing.length ? `No mana data for ${[...new Set(missing.map((b) => b.class))].join(', ').replace(/, ([^,]*)$/, ' and $1')} (${missing.length} preset${missing.length > 1 ? 's' : ''}).` : '';
    if (!shown.length) { host.replaceChildren(); list.replaceChildren(); return; }
    const lowPct = rowsOf('mana_summary')[0]?.lowPct ?? 10;
    const series = manaBuilds.filter((b) => sum.has(b.id)).map((b) => {
      const on = shown.includes(b);
      const pts = (curves.get(b.id) || []).map((r) => ({ s: r.t, v: r.pct, p25: r.p25, p75: r.p75 }));
      return { id: b.id, name: b.label, color: ccol(b.class), op: on ? 0.9 : 0.06, pick: on, w: on && st.cls !== 'All' ? 2 : 1.5, pts };
    }).sort((a, b) => a.op - b.op);
    const hoverRow = (id) => list.querySelectorAll('.fv-row').forEach((r) => r.classList.toggle('is-hover', r.dataset.id === id));
    const chart = drawLenChart(host, series, {
      onHover: hoverRow,
      fmt: (v) => d3.format('.0f')(v) + '%', yDomain: [0, 100], ref: lowPct, refLabel: `${lowPct}%`, xTicks: [0, 60, 120, 180, 240, 300, 360, 420, 480], xFmt: (d) => mmss(d),
      strip: false, focus: true, open: true, hlId: st.hlMana, onPick: (id) => { st.hlMana = id; persist(); },
      tipSub: (t) => `at ${mmss(t)}`, tipMain: (p) => [`${d3.format('.0f')(p.v)}%`, 'average mana'], tipRows: (p) => [['Middle half', `${d3.format('.0f')(p.p25)}–${d3.format('.0f')(p.p75)}%`]],
    });
    const rows = shown.map((b) => ({ b, m: sum.get(b.id) })).sort((p, q) => (p.m.lowAt ?? 1e9) - (q.m.lowAt ?? 1e9) || q.m.pctAt480 - p.m.pctAt480);
    const dur = d3.max(rows, (r) => r.m.dur) || 480;
    const x = (v) => `${(100 * Math.min(v, dur)) / dur}%`;
    list.replaceChildren(...rows.map(({ b, m }) => {
      const low = m.lowAt != null;
      const track = el('div', { class: 'fv-track' });
      if (low) track.append(el('span', { class: 'fv-box', style: `left:${x(m.lowAtP25 ?? m.lowAt)};width:calc(${x(m.lowAtP75 ?? dur)} - ${x(m.lowAtP25 ?? m.lowAt)})` }), el('span', { class: 'fv-med', style: `left:${x(m.lowAt)}` }));
      else track.append(el('span', { class: 'fv-bar', style: `width:100%;background:${ccol(b.class)};opacity:0.35` }));
      const row = el('button', { class: 'fv-row', 'data-tip': '1', 'data-id': b.id, 'aria-label': `${b.label}, ${low ? `below ${lowPct}% mana at ${mmss(m.lowAt)}` : `never below ${lowPct}% mana in a typical fight`}` },
        specIco(b) || el('span', { class: 'fv-dot', style: `background:${ccol(b.class)}` }),
        el('span', { class: 'fv-row-main' }, el('span', { class: 'fv-row-name' }, el('b', { text: b.build }), el('span', { text: '· ' + b.class }))),
        el('span', { class: 'fv-row-end' }, el('span', { class: 'fv-row-val', text: low ? mmss(m.lowAt) : '8:00+' }), el('span', { class: 'fv-row-gap', text: `${d3.format('.0f')(m.pctAt480)}% left at 8:00` })),
        track);
      // Pointing at a row shows its numbers, and a click keeps them up. A second click opens the preset in Specs.
      const tip = (pinned) => {
        const card = $('#mana-card'), cr = card.getBoundingClientRect(), rr = row.getBoundingClientRect();
        // Only what the row doesn't show already: the middle half of fights, how many fights run low at all, and the
        // mana pool and its net drain.
        const share = m.shareLow ?? m.share10;
        showTip(card, rr.left - cr.left + 30, rr.bottom - cr.top + 6, tipTitle(b.label, null, specIco(b, '')), [
          tipKey(low ? mmss(m.lowAt) : '8:00+', null, low ? `below ${lowPct}% mana` : `never below ${lowPct}%`),
          tipGrid([low && m.lowAtP25 != null ? ['Middle half', `${mmss(m.lowAtP25)}–${m.lowAtP75 != null ? mmss(m.lowAtP75) : 'never'}`] : null,
            [`Fights below ${lowPct}%`, share >= 99.5 ? 'all' : `${d3.format('.0f')(share)}%`], ['Mana pool', d3.format(',')(m.maxMana)], ['Net loss', `${f1(m.spentPerSec - m.gainedPerSec)} mana/s`]]),
        ], { hl: row, open: b.id, below: true, pinned });
      };
      row.addEventListener('pointerenter', (e) => {
        chart.highlight(b.id); row.classList.add('is-hover');
        if (e.pointerType !== 'mouse' || tipPinned) return;
        if (tipHl.includes(row)) { clearTimeout(tipWait); return; }
        tipHover(() => tip(false));
      });
      row.addEventListener('pointerleave', (e) => { chart.highlight(null); row.classList.remove('is-hover'); if (e.pointerType === 'mouse' && !tipPinned && tipHl.includes(row)) tipHover(hideTip); });
      row.addEventListener('click', (e) => {
        e.stopPropagation();
        if (row.classList.contains('is-hl') && tipPinned) { openSpec(b.id); return; }
        tip(true);
      });
      return row;
    }));
  };

  // ---------- races ----------
  const drawRaceSpread = () => {
    const host = $('#racespread');
    if (!waitOr(host, ['builds', 'race_variants', 'race_breakdown'])) return;
    const V = rsVar('spread');
    const builds = new Map(rowsOf('builds').map((b) => [b.id, b]));
    seg($('#spread-sort'), 'spreadSort', [['spread', 'Biggest gap'], ['class', 'By class']]);
    const order = new Map(buildOrder(rowsOf('builds')).map((b, i) => [b.id, i]));
    const races = raceRows(V);
    // The gap between each preset's best and worst entry. The rows are sorted best first.
    const rows = d3.groups(races.filter((r) => builds.has(r.build)), (r) => r.build).map(([build, rs]) => ({ build, spreadPct: Math.round((1 - rs[rs.length - 1].dps / rs[0].dps) * 1000) / 10, best: rs[0].name, worst: rs[rs.length - 1].name }))
      .sort((a, b) => (st.spreadSort === 'class' ? order.get(a.build) - order.get(b.build) : b.spreadPct - a.spreadPct));
    const max = d3.max(rows, (r) => r.spreadPct) || 1;
    const wrap = el('div', { class: 'fv-sbar fv-srows' });
    for (const r of rows) {
      const b = builds.get(r.build);
      const v = el('span', { class: 'vl' }, el('span', { text: f2(r.spreadPct) }), '%');
      const tr = el('span', { class: 'tr' }, el('span', { style: `width:${100 * r.spreadPct / max}%;background:${ccol(b.class)}` }));
      const row = el('div', { class: 'fv-srow', 'data-tip': '1' }, el('span', { class: 'nm' }, specIco(b, '') || el('span', { class: 'fv-dot', style: `background:${ccol(b.class)}` }), `${b.label} `,
        el('small', { class: 'fv-note', text: `${r.best} over ${r.worst}` })), v, tr);
      // The tooltip shows on hover and lists every entry on the preset, best first. A click pins it, so we can
      // reach its buttons.
      const tip = (pinned) => {
        const sib = races.filter((q) => q.build === b.id).sort((p, q) => q.dps - p.dps);
        const card = $('#racespread-card'), cr = card.getBoundingClientRect(), nr = tr.getBoundingClientRect();
        showTip(card, 20, nr.bottom - cr.top + 4, tipTitle(b.label, null, specIco(b, '')), [tipKey(`${f2(r.spreadPct)}%`, null, 'from best to worst'),
          tipGrid(sib.map((q, k) => [q.name + (q.isPreset ? ' (preset race)' : ''), (k > 0 && isTie(q.dps, raceSe(q, sib[k - 1]), sib[k - 1].dps, 0) ? '≈ ' : '')
            + (k === 0 ? `${f1(q.dps)} DPS` : `−${f2(100 * (1 - q.dps / sib[0].dps))}%`)])), sib.some((q, k) => k > 0 && isTie(q.dps, raceSe(q, sib[k - 1]), sib[k - 1].dps, 0)) ? tipNote("≈ within the sim's luck of the race above.") : null],
          { hl: row, open: b.id, below: true, pinned, act: ['Compare races ›', () => pickRaceSpec(b.id)] });
      };
      hoverTip(row, tip);
      row.addEventListener('click', (e) => {
        e.stopPropagation();
        if (e.pointerType && e.pointerType !== 'mouse') return;
        if (row.classList.contains('is-hl') && tipPinned) { hideTip(); return; }
        tip(true);
      });
      wrap.append(row);
    }
    host.replaceChildren(wrap);
    host.style.minHeight = 'auto';
  };

  // ---------- races: scenarios ----------
  // Each Races card shows every race as the preset plays it, on the generic boss. A switch on each card adds the
  // boss types a racial works on as entries of their own (t, off by default). The Races page's two cards share theirs.
  // Since client 70425 no racial depends on the weapon, so there are no racial weapon entries any more.
  const RS_OPTS = [['t', 'Boss type racials', 'Add racials that only work on one boss type. These are Troll and Dwarf vs Beast, Windshaper and High Order vs Elemental, and Dwarf Priests vs Humanoid.']];
  // key is where the switch's state lives: the card's own name, or rs for both Races cards, which share theirs.
  const rsVar = (card, key = card) => {
    const m = (st.rsOpt?.[key] ?? '').replace('w', '');
    const host = $(`#${card}-opts`);
    if (host && !host.dataset.bound) {
      host.dataset.bound = '1';
      host.replaceChildren(...RS_OPTS.map(([k, lbl, tip]) => {
        const bt = el('button', { type: 'button', class: 'fv-chip', 'data-k': k, title: tip, text: lbl });
        bt.addEventListener('click', (e) => {
          e.stopPropagation();
          const cur = (st.rsOpt?.[key] ?? '').replace('w', '');
          st.rsOpt = { ...st.rsOpt, [key]: RS_OPTS.map((o) => o[0]).filter((x) => (x === k) !== cur.includes(x)).join('') };
          persist(); hideTip(); render();
        });
        return bt;
      }));
    }
    host?.querySelectorAll('button').forEach((b) => b.setAttribute('aria-pressed', String(m.includes(b.dataset.k))));
    return m;
  };

  // A race with an advantage shows up a second time, as its own entry: Troll vs Beast, Windshaper vs Elemental. A
  // variant counts where its DPS differs from the race's own on the generic boss by more than the sim's noise (three
  // standard errors). High Order vs Beast comes out 0.1 DPS apart, for example.
  //
  // Each entry is a race_variants row with a key (the race, or race|variant), a name, a tag like "vs Beast", and its
  // rank and gap among all of the preset's entries.
  const ADV = ['beast', 'elemental', 'humanoid'];
  const weaponOf = (build, race) => (rowsOf('race_breakdown') || []).find((q) => q.build === build && q.race === race && q.scenario === 'weapon' && q.part !== 'swap')?.part;
  const advTag = (v, weapon) => (v === 'weapon' ? (weapon ? `with ${/^[aeiou]/.test(weapon) ? 'an' : 'a'} ${weapon}` : 'with its racial weapon') : `vs ${v[0].toUpperCase()}${v.slice(1)}`);
  // One tag for an entry across presets: Human swaps to a sword for some presets and to a mace for others.
  const groupTag = (rows) => {
    const v = rows[0].variant;
    if (v !== 'weapon') return advTag(v);
    const ws = [...new Set(rows.map((r) => r.weapon).filter(Boolean))];
    return ws.length ? advTag('weapon', ws.join(' or ')) : advTag('weapon');
  };
  let rrCache = {};
  const raceRows = (mode) => {
    const rv = rowsOf('race_variants');
    if (!rv) return null;
    const rb = rowsOf('race_breakdown') || [];
    if (rrCache.rv === rv && rrCache.rb === rb && rrCache.mode === mode) return rrCache.rows;
    const tgt = mode.includes('t');
    const rows = rv.filter((r) => r.variant === 'baseline').map((r) => ({ ...r, key: r.race, name: r.race, tag: null }));
    const base = new Map(rows.map((r) => [r.build + '|' + r.race, r]));
    for (const r of rv) {
      if (!ADV.includes(r.variant) || !r.simmed || !tgt) continue;
      const own = base.get(r.build + '|' + r.race);
      if (!own || Math.abs(r.dps - (own.dropped ? own.dps + own.dropped.dps : own.dps)) < 3 * (r.pseBase ?? Math.hypot(r.se, own.se))) continue;  // pseBase: its paired error against the race (run_races.py)
      const weapon = r.variant === 'weapon' ? weaponOf(r.build, r.race) : null;
      const tag = advTag(r.variant, weapon);
      rows.push({ ...r, key: `${r.race}|${r.variant}`, name: `${r.race} ${tag}`, tag, weapon, adv: true, isPreset: false });
    }
    // Each preset's entries come out together, best first.
    const out = d3.groups(rows, (r) => r.build).flatMap(([, rs]) => {
      rs.sort((p, q) => q.dps - p.dps);
      rs.forEach((r, i) => { r.rank = i + 1; r.of = rs.length; r.vsBest = Math.round(10000 * (r.dps / rs[0].dps - 1)) / 100; });
      return rs;
    });
    rrCache = { rv, rb, mode, rows: out };
    return out;
  };
  // A race's name with its advantage, if any, as a smaller tag after it.
  // An advantage tag is a colored pill with an icon, so the extra entries stand out from the races' own. Weapon
  // racials are gray, the boss types orange, and the entry without its weapon racial is a dashed outline.
  const TAG_ICON = { sword: 'inv_sword_04', mace: 'inv_mace_25', axe: 'inv_axe_09', beast: 'ability_hunter_pet_bear', elemental: 'spell_frost_summonwaterelemental', humanoid: 'spell_holy_chastise' };
  const tagKind = (v) => (v === 'weapon' ? 'wpn' : v === 'noweapon' ? 'nowpn' : ADV.includes(v) ? 'tgt' : '');
  const tagIcon = (r) => TAG_ICON[r.variant === 'weapon' ? String(r.weapon || '').split(' ')[0] : r.variant];
  // A race simmed with its own rotation or gear on a preset (standards 29) gets a badge after its name; the note
  // that says what changed shows on hover, or on a tap on a phone.
  const TUNED_LABEL = { rotation: 'own rotation', gear: 'own gear', 'rotation+gear': 'own rotation + gear' };
  const TUNED_TITLE = { rotation: 'Its own rotation', gear: 'Its own gear', 'rotation+gear': 'Its own rotation and gear' };
  const raceTag = (r, tag = r.tag) => {
    if (!tag) return null;
    const ic = r.variant !== 'noweapon' && tagIcon(r) && iconMap() ? iconImg(tagIcon(r), '') : null;
    return el('span', { class: `fv-rtag ${tagKind(r.variant)}` }, ic, tag);
  };
  const raceName = (r, tag = r.tag) => el('span', { class: 'fv-rname' }, el('b', { text: r.race, style: `color:${fcol(r.race)}` }), raceTag(r, tag));
  const safeTop = (fn, host) => { try { fn(); } catch (err) { console.error(err); if (host) fail(host); } };
  // a racial's colour follows what kind it is: a passive, a cooldown, a boss type, or a priest's racial spell (the
  // priest's white); base stats and the weapon swap are neutral
  const PART_KIND = { elune: 1, eureka: 1, bloodfury: 1, berserking: 1, target: 2, beast_troll: 2, beast_dwarf: 2, insight: 2, chastise: 3, starshards: 3, darksacrifice: 3, shadowguard: 3 };
  const kindCol = (k) => (k === 'swap' ? 'var(--color-fg-muted)' : k === 3 ? ccol('Priest') : dash.colors[k]);
  const partCol = (p) => (p === 'base' ? 'var(--cds-chart-muted)' : kindCol(p === 'swap' ? 'swap' : PART_KIND[p] ?? 0));
  const COND = { beast: /^beast/, elemental: /^insight$/ };
  const KIND_NAME = ['Passive racial', 'Racial cooldown', 'Boss type racial', 'Priest racial spell'];
  const noteRow = (kind, key) => (rowsOf('race_notes') || []).find((n) => n.kind === kind && n.key === key);
  const shortLabel = (s) => String(s).replace('Specialization', 'Spec.');
  // A racial's game icon (race_notes) with a ring in its kind's colour, so it still ties to its part of the bar. The
  // weapon swap and a boss type with no racial behind it keep a plain swatch.
  const partIco = (p, cls = 'fv-pico', ic = noteRow('part', p)?.icon) => {
    const img = ic && iconMap() ? iconImg(ic, cls) : null;
    if (!img) return el('i', { style: `background:${partCol(p)}` });
    img.style.setProperty('--ring', partCol(p));
    return img;
  };
  const pct = (v) => `${v > 99.995 ? '100' : f1(Math.min(v, 99.9))}%`;
  const ordinal = (n) => n + (n % 100 >= 11 && n % 100 <= 13 ? 'th' : ['th', 'st', 'nd', 'rd'][n % 10] || 'th');
  // Shows one preset in the Best races card: the class picked, the spec picked, and the card in view.
  const pickRaceSpec = (id) => {
    const b = (rowsOf('builds') || []).find((x) => x.id === id);
    Object.assign(st, { rsRole: 'All', rsCls: b ? b.class : 'All', rsSpec: id });
    persist(); hideTip();
    if (st.tab !== 'races') showTab('races'); else render();
    requestAnimationFrame(() => $('#race-rank-card').scrollIntoView({ behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth', block: 'start' }));
  };
  // Pointing at a row shows its tooltip, and on a phone (no pointer) a tap does. Without tap, a tap only does what the
  // row does (like a button that picks a setting), and the tooltip is for the mouse only.
  const hoverTip = (row, tip, { tap = true } = {}) => {
    row.addEventListener('pointerenter', (e) => {
      if (e.pointerType !== 'mouse' || tipPinned) return;
      if (tipHl.includes(row)) { clearTimeout(tipWait); return; }
      tipHover(() => tip(false));
    });
    row.addEventListener('pointerleave', (e) => { if (e.pointerType === 'mouse' && !tipPinned && tipHl.includes(row)) tipHover(hideTip); });
    row.addEventListener('pointerup', (e) => {
      if (!tap || e.pointerType === 'mouse' || e.target.closest('[data-tt]')) return;
      if (row.classList.contains('is-hl') && tipPinned) { hideTip(); return; }
      tip(true);
    });
  };

  // A row whose parts each have their own tooltip. A part is any element with data-zone, and the parts marked
  // data-zone="" all show the row's own tooltip (zone ''). The rest of the row shows none. With a mouse we show the
  // tooltip of the part under the pointer, and switch it as the pointer moves to another part. A tap shows and pins
  // the tooltip of the part it lands on, and a second tap on the same part closes it. tip(zone, node, pinned) gets
  // the part's element.
  const hoverZones = (row, tip) => {
    let cur = null, curN = null;
    const at = (e) => e.target.closest('[data-zone]');
    const zone = (n) => (n && row.contains(n) ? n.dataset.zone : null);
    const off = () => { cur = null; if (tipHl.includes(row)) hideTip(); };
    row.addEventListener('pointerover', (e) => {
      if (e.pointerType !== 'mouse' || tipPinned) return;
      const n = at(e), z = zone(n);
      if (z == null) return off();
      if (z === cur && n === curN && tipHl.includes(row)) return;
      cur = z; curN = n;
      tip(z, n, false);
    });
    row.addEventListener('pointerleave', (e) => { cur = null; if (e.pointerType === 'mouse' && !tipPinned && tipHl.includes(row)) hideTip(); });
    row.addEventListener('pointerup', (e) => {
      if (e.pointerType === 'mouse' || e.target.closest('[data-tt]')) return;
      const n = at(e), z = zone(n);
      if (z == null || (tipPinned && tipHl.includes(row) && z === cur)) return off();
      cur = z; curN = n;
      tip(z, n, true);
    });
  };

  // ---------- races: the scope filter ----------
  // Both Races cards narrow down the presets they average over with one filter: a faction, a role, a class, then
  // one spec. Each step lists only what fits the steps before it, so a role leaves its classes and a class leaves
  // its specs. The two cards share one choice, under the rs prefix, so a pick in either card shows in both. Their
  // widgets keep their own ids (rs- for races, rl- for racials).
  const ROLES = [['All', 'All roles'], ['Melee', 'Melee'], ['Ranged', 'Ranged'], ['Caster', 'Caster']];
  const scopeOf = (p) => {
    const roleMap = roleOf(), has = new Set((rowsOf('race_variants') || []).map((r) => r.build));
    const all = buildOrder(genB() || []).filter((b) => has.has(b.id));
    const role = st[p + 'Role'] || 'All';
    const inRole = all.filter((b) => role === 'All' || roleMap.get(b.id) === role);
    const classes = CLASSES.filter((c) => inRole.some((b) => b.class === c));
    if (!classes.includes(st[p + 'Cls'])) st[p + 'Cls'] = 'All';
    const cls = st[p + 'Cls'];
    const inCls = inRole.filter((b) => cls === 'All' || b.class === cls);
    // We pick a spec only within a class, so with all classes the spec goes back to all of them.
    if (cls === 'All' || !inCls.some((b) => b.id === st[p + 'Spec'])) st[p + 'Spec'] = 'All';
    const spec = st[p + 'Spec'];
    const builds = spec === 'All' ? inCls : inCls.filter((b) => b.id === spec);
    return { fac: st[p + 'Fac'] || 'All', role, cls, spec, classes, inCls, builds, ids: new Set(builds.map((b) => b.id)), single: builds.length === 1 ? builds[0] : null };
  };
  // p names the widgets, k the state they show (scopeOf's prefix).
  const drawScope = (p, sc, k = p) => {
    const fi = (n) => (iconMap() ? iconImg(n, 'fv-ico') : null);
    seg($(`#${p}-fac`), k + 'Fac', [['All', 'Both factions'], ['Horde', 'Horde', fi('ui_hordeicon')], ['Alliance', 'Alliance', fi('ui_allianceicon')]]);
    seg($(`#${p}-role`), k + 'Role', ROLES);
    classChips($(`#${p}-cls`), k + 'Cls', new Set(sc.classes));
    const all = 'All specs';
    const items = [{ value: 'All', text: `${all} (${sc.inCls.length})` }];
    for (const b of sc.inCls) items.push({ value: b.id, text: b.build, icon: () => specIco(b, '') });
    // The spec selector, at the end of the class row, shows only once a class is picked, with that class's specs.
    const host = $(`#${p}-spec`);
    host.hidden = sc.cls === 'All';
    host.dataset.label = 'Spec';
    iconSelect(host, items, sc.spec, (v) => { st[k + 'Spec'] = v; persist(); hideTip(); render(); }, (it) => (it.value === 'All' ? all : it.text));
  };

  // The Specs page's race cards show one preset, so their filter is only the faction.
  const fixedScope = (p, b) => {
    const fi = (n) => (iconMap() ? iconImg(n, 'fv-ico') : null);
    seg($(`#${p}-fac`), p + 'Fac', [['All', 'Both factions'], ['Horde', 'Horde', fi('ui_hordeicon')], ['Alliance', 'Alliance', fi('ui_allianceicon')]]);
    return { fac: st[p + 'Fac'] || 'All', builds: [b], ids: new Set([b.id]), single: b };
  };

  const NOISE = 'no measurable effect';
  const isNoise = (v, se) => Math.abs(v) < (+se || 0);

  // An entry's bar on one preset: base stats, then each racial that works in its scenario (its variant). The entry
  // without its weapon racial leaves that racial out. A boss type's part is named after the racial it switches on.
  // A racial that works but measures within one standard error of nothing is idle too, with no number, since its sign
  // would only be the sim's noise. Expansive Mind's 5% more Rage is one: a Fury warrior hardly ever caps its Rage.
  const segsOf = (row, mine) => {
    const V = row.variant;
    const out = [{ part: 'base', r: mine.find((q) => q.part === 'base') }];
    const racials = mine.filter((q) => q.scenario === 'all' && q.part !== 'base' && q.active && q !== row.dropped);
    for (const r of racials.filter((q) => !isNoise(+q.dps, q.se))) out.push({ part: r.part, r });
    const cond = mine.find((q) => q.scenario === 'all' && !q.active && COND[V] && COND[V].test(q.part));
    for (const r of mine.filter((q) => q.scenario === V)) out.push(r.part === 'target' && cond ? { part: cond.part, r: { ...r, label: cond.label } } : { part: r.part, r });
    const idle = (row.dropped ? [{ ...row.dropped, note: 'not in this entry' }] : []).concat(mine.filter((q) => q.scenario === 'all' && !q.active && !(COND[V] && COND[V].test(q.part))
      && !(V === 'weapon' && mine.some((w) => w.scenario === 'weapon' && w.part === q.part))))
      .concat(racials.filter((q) => isNoise(+q.dps, q.se)).map((q) => ({ ...q, note: NOISE })));
    return { segs: out.filter((sg) => sg.r), idle };
  };
  const legend = (host, kinds, base) => host.replaceChildren(base ? el('span', {}, el('i', { class: 'sw2', style: 'background:var(--cds-chart-muted)' }), 'Base stats (no racials)') : '', ...[0, 1, 2, 3, 'swap'].filter((k) => kinds.has(k)).map((k) => el('span', {}, el('i', { class: 'sw2', style: `background:${kindCol(k)}` }), k === 'swap' ? 'Weapon swap' : KIND_NAME[k])));

  // Each racial's caption sits under its piece of the bar, starting where the piece starts. When a caption would run
  // into the one before it, we move it down to the first line where it fits, so short pieces side by side still get
  // readable captions. A caption that would run past the right edge of the card ends at the right edge instead.
  //
  // We place captions in percent, or against the right edge, not in pixels. So they stay under their piece when the
  // card changes width, or when the web font loads after we measured and the text gets wider.
  const layoutCaps = (root) => {
    for (const cap of root.querySelectorAll('.fv-rcap')) {
      const W = cap.clientWidth, spans = [...cap.children];
      if (!W || !spans.length) continue;
      const lineH = spans[0].offsetHeight + 2, lanes = [];
      for (const sp of spans) {
        const w = sp.offsetWidth, want = (W * +sp.dataset.at) / 100, clamp = want + w > W;
        const from = clamp ? Math.max(0, W - w) : want;
        let lane = lanes.findIndex((end) => end + 10 <= from);
        if (lane < 0) lane = lanes.push(0) - 1;
        lanes[lane] = from + w;
        Object.assign(sp.style, { left: clamp ? 'auto' : `${sp.dataset.at}%`, right: clamp ? '0' : 'auto', top: `${lane * lineH}px` });
      }
      cap.style.height = `${lanes.length * lineH}px`;
    }
  };

  // A race's bar split into its parts, base stats first, then each racial (segs: { part, v, from, to }, x: value to
  // percent of the track), and the captions under it, each starting where its piece starts. The DPS race card and the
  // Tanking and Healing ones draw their bars with these. kinds collects the racial kinds drawn, for the legend.
  const partTrack = (segs, x, kinds) => {
    const track = el('div', { class: 'fv-rtrack' });
    segs.forEach((sg, k) => {
      // the first piece runs from the track's start to its value, which can be below 0 (a tank's score)
      const a = Math.min(sg.from, sg.to), z = Math.max(sg.from, sg.to);
      if (sg.part !== 'base') kinds.add(sg.part === 'swap' ? 'swap' : PART_KIND[sg.part] ?? 0);
      const neg = sg.v < 0 && sg.part !== 'base';
      track.append(el('span', { class: 'sg' + (neg ? ' neg' : '') + (sg.part === 'swap' ? ' swap' : '') + (k === segs.length - 1 ? ' last' : ''), 'data-zone': sg.part,
        style: `left:${k === 0 ? 0 : x(a)}%;width:${Math.max(k === 0 ? 0 : 0.6, k === 0 ? x(sg.to) : x(z) - x(a))}%;background:${partCol(sg.part)};${neg ? 'z-index:1;' : ''}` }));
    });
    return track;
  };
  // min: the smallest part that gets a caption. icon: a part's game icon when race_notes doesn't have it.
  const partCaps = (segs, x, fd, min, icon = () => undefined) => el('div', { class: 'fv-rsub fv-rcap' }, ...segs.map((sg, k) => ({ sg, at: k === 0 ? 0 : x(Math.min(sg.from, sg.to)) }))
    .filter(({ sg }) => sg.part !== 'base' && Math.abs(sg.v) >= min)
    .map(({ sg, at }) => el('span', { 'data-zone': sg.part, 'data-at': at, style: `left:${at}%` }, partIco(sg.part, undefined, icon(sg.part)), `${shortLabel(sg.label)} ${fd(sg.v)}`)));
  // The head of a part's tooltip: its icon, what it's worth (name) and what it does (text, the game's words when game).
  const partTipHead = (part, name, text, game, icon) => el('div', { class: 'fv-tip-racial' }, part === 'base' ? el('i', { style: 'background:var(--cds-chart-muted)' }) : partIco(part, 'fv-ico', icon),
    el('span', {}, el('b', { text: name }), text ? el('span', { class: game ? GAME_TEXT : null, text }) : null));

  // ---------- races: best races ----------
  // Every race, and each advantage as its own entry, ranked over the presets in the filter. On one preset a bar is
  // the entry's DPS. Over several presets it's the entry's DPS as a share of the best entry's on the same preset,
  // averaged, so a full bar is the best race on every preset. Either way the bar is split into the race's base
  // stats (the gray body) and what each of its racials adds, which shows how strong each racial is.
  //
  // The Specs page shows the same card for its preset (fixed), with only the faction and the boss type racials switch.
  // A start most views share, as a share of the preset's best entry. Each preset on its own wants its bars to start a
  // bit below its lowest point (base stats, a racial's piece, the error line), less a margin, like drawRaceRank. This
  // is the start three presets in four fit within (user ruling 2026-11-16), so most filters line up on it and the same
  // gap looks the same size; a view that needs to go lower still does.
  let rcCache = {};
  const raceCommonLo = () => {
    const rv = rowsOf('race_variants'), rb = rowsOf('race_breakdown') || [];
    if (rcCache.rv === rv && rcCache.rb === rb) return rcCache.lo;
    const bd = d3.group(rb, (q) => q.build + '|' + q.race);
    const los = d3.groups(raceRows('') || [], (r) => r.build).map(([build, rs]) => {
      const best = rs[0].dps, pts = [], his = [];
      for (const r of rs) {
        let at = 0;
        pts.push(r.dps - (r.se || 0)); his.push(r.dps + (r.se || 0));
        for (const sg of segsOf(r, bd.get(build + '|' + r.race) || []).segs) { if (at > 0) pts.push(at); at += +sg.r.dps; if (at > 0) pts.push(at); }
      }
      const hi = d3.max(his), lo0 = d3.min(pts);
      return (100 * Math.max(0, lo0 - 0.35 * Math.max(hi - lo0, 4))) / best;
    }).sort(d3.ascending);
    const lo = los.length ? d3.quantileSorted(los, 0.25) : 0;
    rcCache = { rv, rb, lo };
    return lo;
  };
  const drawRaceRank = (fixed) => {
    const p = fixed ? 'sr' : 'rs';
    const host = fixed ? $('#sp-races') : $('#race-rank'), axis = $(`#${p}-axis`), card = host.closest('.fv-card');
    const ids = ['race_variants', 'race_breakdown', 'builds', 'stats'];
    if (!(fixed ? specWait(host, ids, fixed) : waitOr(host, ids))) return;
    const sc = fixed ? fixedScope(p, fixed) : scopeOf(p);
    if (!fixed) drawScope(p, sc);
    const V = rsVar(p), one = sc.single;
    const rr = raceRows(V).filter((r) => sc.ids.has(r.build) && (sc.fac === 'All' || r.faction === sc.fac));
    if (!rr.length) {
      host.replaceChildren(el('p', { class: 'fv-note', text: fixed ? 'No race data for this preset.' : 'No race of this faction plays these presets.' }));
      axis.textContent = ''; $(`#${p}-legend`).replaceChildren();
      return;
    }
    const bd = d3.group(rowsOf('race_breakdown').filter((q) => sc.ids.has(q.build)), (q) => q.build + '|' + q.race);
    const bmap = new Map(sc.builds.map((b) => [b.id, b]));
    // Per entry: each part's value summed over the presets (DPS on one preset, else a share of the best entry's
    // DPS), its share of the best on each preset, and its place.
    const acc = new Map();
    for (const [build, rs] of d3.groups(rr, (r) => r.build)) {
      const best = rs[0].dps, u = one ? 1 : 100 / best;
      rs.forEach((r, i) => {
        const { segs, idle } = segsOf(r, bd.get(build + '|' + r.race) || []);
        if (!acc.has(r.key)) acc.set(r.key, { ...r, parts: new Map(), shares: [], ranks: [], idle, tunedOn: [] });
        const a = acc.get(r.key);
        // tied: within the sim's luck of the preset's best entry, which counts as a shared win
        a.shares.push({ build, share: (100 * r.dps) / best, tied: i > 0 && isTie(r.dps, raceSe(r, rs[0]), best, 0) });
        if (r.tuned) a.tunedOn.push(build);
        a.ranks.push(i + 1);
        for (const sg of segs) {
          if (!a.parts.has(sg.part)) a.parts.set(sg.part, { part: sg.part, label: sg.r.label, sum: 0 });
          a.parts.get(sg.part).sum += +sg.r.dps * u;
        }
      });
    }
    const rows = [...acc.values()].map((a) => {
      const n = a.shares.length;
      const avg = d3.mean(a.shares, (g) => g.share);
      return { ...a, n, value: one ? a.dps : avg, avg, timesBest: a.shares.filter((g) => g.share > 99.995).length, timesTop: a.shares.filter((g) => g.share > 99.995 || g.tied).length, medianRank: d3.median(a.ranks),
        segs: [...a.parts.values()].map((p) => ({ ...p, v: p.sum / n })) };
    }).sort((p, q) => q.value - p.value);
    for (const r of rows) { let at = 0; for (const sg of r.segs) { sg.from = at; at += sg.v; sg.to = at; } }
    const ends = rows.flatMap((r) => r.segs.flatMap((sg) => [sg.from || sg.to, sg.to]).filter((v) => v > 0).concat(one ? [r.dps - r.se, r.dps + r.se] : [r.value]));
    const hi = d3.max(ends), lo0 = Math.min(d3.min(ends), d3.min(rows, (r) => r.segs[0].to));
    // The view's own start, or the one most views share (raceCommonLo) when that's lower, rounded to a tenth.
    const own = Math.max(0, lo0 - 0.35 * Math.max(hi - lo0, one ? 4 : 0.5)), common = (raceCommonLo() * (one ? rows[0].dps : 100)) / 100;
    const lo = own < common ? own : Math.floor(common * 10) / 10;
    const x = (v) => (100 * (Math.max(lo, v) - lo)) / (hi - lo);
    const fv = (v) => (one ? f1(v) : `${f2(v)}%`), fd = (v) => (one ? sgn(v, f1) : `${sgn(v, f2)}%`);
    const who = (r) => (r.tag ? `${r.race} ${r.tag}` : r.race);
    // On one preset, an entry within the sim's luck of the entry above it gets a ≈ (only ever its neighbour, no chains).
    if (one) rows.forEach((r, i) => { const p = rows[i - 1]; r.tie = p && isTie(r.dps, raceSe(r, p), p.dps, 0) ? tieText(who(p), r.dps, raceSe(r, p), p.dps, 0) : null; });
    const kinds = new Set();
    // The weakest base stats in view, which the tooltip measures each race's base stats against.
    const baseOf = (r) => r.segs.find((sg) => sg.part === 'base')?.v;
    const low = d3.least(rows.filter((r) => baseOf(r) != null), baseOf);
    // The weapon swap's tooltip, told for this entry. It starts with what the preset holds and why the entry holds
    // another weapon type, then what that changes before the racial: each talent whose bonus depends on the weapon
    // type, and the weapon's speed. Over several presets it lists what the swap changes on each preset instead.
    const art = (t) => (/^[aeiou]/.test(t) ? 'an ' : 'a ') + t;
    const swapTip = (r) => {
      const sw = r.shares.map((g) => (bd.get(g.build + '|' + r.race) || []).find((q) => q.part === 'swap')).filter(Boolean);
      const racial = r.segs.find((sg) => sg.part === r.weapon)?.label || 'Its weapon racial';
      const W = r.weapon || 'weapon';
      const talent = (t, lines) => el('div', { class: 'fv-tip-racial' }, iconImg(t[1], 'fv-ico') || el('i'),
        el('span', {}, el('b', { text: lines[0] }), ...lines.slice(1).map((l, k) => el('span', { class: k === 0 ? GAME_TEXT : null, text: l }))));
      const bonus = (type, v) => `With ${art(type)}: ${v || 'no bonus'}.`;
      if (one) {
        const q = sw[0];
        if (!q) return { text: null, nodes: [] };
        const ws = arr(q.weapons), spec = bmap.get(one.id)?.build || one.label;
        const holds = ws.length === 2 ? (ws[0][1] === ws[1][1] ? `${art(ws[0][1])} in each hand` : `${art(ws[0][1])} and ${art(ws[1][1])}`)
          : ws[0][0] === 'off hand' ? `${art(ws[0][1])} in the off hand` : ws[0][0] === 'two-hand' ? `a two-hand ${ws[0][1]}` : art(ws[0][1]);
        const gets = ws.length === 2 ? `${art(W)} in each hand` : ws[0][0] === 'off hand' ? `${art(W)} in the off hand` : q.caster ? `a one-hand ${W}` : art(W);
        const text = `${spec} uses ${holds}. ${racial} needs ${art(W)}, so here it gets ${gets} with the same stats. `
          + `This part is only the swap, not the racial.`;
        const moved = ws.filter((w) => w[3] !== w[4]);
        const nodes = [];
        if (q.caster) nodes.push(el('span', { class: 'fv-tip-m', text: "Casters don't attack with their weapon. No change." }));
        else {
          for (const t of arr(q.talents)) nodes.push(talent(t, [`${t[0]} ${t[2]}/${t[3]}`, t[4], bonus(t[5], t[6]), bonus(t[7], t[8])]));
          if (moved.length) {
            nodes.push(el('span', {}, el('b', { text: 'Speed: ' }), moved.map(([hand, , , s0, s1]) => `${hand} ${f2(s0)}s to ${f2(s1)}s`).join(', ') + '. ',
              Math.abs(q.dps) < 0.05 ? "Not a melee preset. No change." : 'Same weapon DPS, but a slower weapon hits harder and less often.'));
          }
          if (!arr(q.talents).length && !moved.length) nodes.push(el('span', { class: 'fv-tip-m', text: 'No talent uses the weapon type and the speed is the same. No change.' }));
        }
        return { text, nodes };
      }
      const text = `${racial} needs ${art(W)}. Presets with another weapon get ${art(W)} with the same stats. `
        + `This part is only the swap, not the racial.`;
      const why = (q) => (arr(q.talents).length ? arr(q.talents).map((t) => t[0]).join(' and ') + ' bonus changes' : 'the weapon speed changes');
      const from = (q) => { const t = [...new Set(arr(q.weapons).map((w) => w[1]))].join(' and '); return t[0].toUpperCase() + t.slice(1); };
      const live = sw.filter((q) => Math.abs(+q.dps) >= 0.05), idle = sw.filter((q) => Math.abs(+q.dps) < 0.05);
      const talents = new Map();
      for (const q of live) for (const t of arr(q.talents)) if (!talents.has(t[0])) talents.set(t[0], t);
      return { text, nodes: [
        el('div', { class: 'fv-tip-specs' }, ...live.map((q) => {
          const b = bmap.get(q.build);
          return el('span', {}, b ? specIco(b, '') : el('i'), el('span', {}, el('b', { text: `${b?.label || q.build}: ${sgn(+q.dps, f1)} DPS. ` }), `${from(q)} to ${W}, ${why(q)}.`));
        })),
        idle.length ? el('span', { class: 'fv-tip-m', text: `No effect on ${idle.map((q) => bmap.get(q.build)?.label || q.build).join(', ')}. `
          + 'Casters and ranged Hunters don\'t attack with it. The rest keep the same speed and talent bonus.' }) : null,
        ...[...talents.values()].map((t) => talent(t, [t[0], t[4]])),
      ] };
    };
    // Every race of a class starts from the same class stats plus its own small stat offsets, so the offsets are the
    // whole base stats gap between two races. For one preset we also price each stat with that preset's stat weights,
    // so the sum is close to the simmed gap.
    const wOne = one ? new Map((rowsOf('weights') || []).filter((w) => w.build === one.id).map((w) => [w.stat, +w.dpsPer])) : null;
    const statGap = (race, ref) => {
      const a = noteRow('stats', race)?.stats, b = noteRow('stats', ref)?.stats;
      if (!a || !b) return [];
      const gaps = Object.keys(a).map((k) => [k, a[k] - b[k]]).filter(([, d]) => d);
      if (!gaps.length) return [el('span', { class: 'fv-tip-m', text: `Same stats as ${ref}.` })];
      const w = wOne?.size ? wOne : null;
      const worth = (k, d) => (w.has(k) ? d * w.get(k) : 0);
      const sum = w ? d3.sum(gaps, ([k, d]) => worth(k, d)) : 0;
      return [tipTable([`Stats vs ${ref}`, '', ...(w ? ['DPS'] : [])], [
        ...gaps.map(([k, d]) => [k, sgn(d, f0), ...(w ? [w.has(k) && w.get(k) ? tipDelta(worth(k, d), f1, '') : '0'] : [])]),
        w ? ['Sum', '', tipDelta(sum, f1, '')] : null])];
    };
    // The race's numbers show the row's own tooltip.
    const head = (n) => { n.dataset.zone = ''; return n; };
    // The race's icon and name show the race's game tooltip instead, with every racial it has, also the ones that
    // add no DPS here. On one preset it also gives that preset's DPS for the race.
    const cls1 = new Set(sc.builds.map((b) => b.class)).size === 1 ? sc.builds[0].class : null;
    const raceTT = (r, n) => tt(n, `r:${r.race}${cls1 ? ':' + cls1 : ''}`, true, one ? one.id : null);
    // An entry's "vs Elemental" tag shows the tooltip of the racial that works on that boss type.
    const tagZone = (r, name) => {
      const tag = name.querySelector('.fv-rtag');
      const part = r.segs.find((sg) => COND[r.variant]?.test(sg.part))?.part ?? r.segs.find((sg) => sg.part === 'target')?.part;
      if (tag && part) tag.dataset.zone = part;
      return name;
    };
    const raceNameTT = (r) => { const n = raceName(r); raceTT(r, n.querySelector('b')); return n; };
    host.replaceChildren(...rows.map((r, i) => {
      const track = partTrack(r.segs, x, kinds);
      if (one) track.append(el('span', { class: 'wk', style: `left:${x(r.dps - r.se)}%;width:${Math.max(0.4, x(r.dps + r.se) - x(r.dps - r.se))}%` }));
      const cap = partCaps(r.segs, x, fd, one ? 0.05 : 0.005);
      // A racial with no effect here gets its reason after the race name, so it costs no extra line.
      const idle = one ? r.idle.slice(0, 3).map((q) => el('small', { 'data-zone': 'idle:' + q.part, text: `${shortLabel(q.label)}: ${q.note}` })) : [];
      const row = el('div', { class: 'fv-rrow' + (i === 0 ? ' top' : ''), 'data-tip': '1' },
        raceTT(r, raceIco(r.raceIcon) || el('span', { class: 'fv-dot', style: `background:${fcol(r.race)}` })),
        el('span', { class: 'nm' }, tagZone(r, raceNameTT(r)), one && r.isPreset ? head(el('i', { text: 'preset race' })) : null,
          one && r.tuned ? el('span', { class: 'fv-rtag tuned', 'data-zone': 'tuned', text: TUNED_LABEL[r.tunedKind] || 'own setup' }) : null, ...idle),
        el('span', { class: 'end', 'data-zone': '' }, el('small', {}, one && r.tie ? tieMark(r.tie, false) : null, one && r.tie ? ' ' : null,
          one ? (i === 0 ? '★ best' : `−${f2(100 * (1 - r.dps / rows[0].dps))}%`) : r.timesTop > r.timesBest ? `best or tied on ${r.timesTop} of ${r.n}` : r.timesBest ? `best on ${r.timesBest} of ${r.n}` : 'never best'),
          el('b', { text: one ? f1(r.dps) : pct(r.avg) })),
        track, cap);
      // Each part of the entry has its own tooltip. A piece of the bar, or its caption under the bar, says what
      // that part is worth and what the racial does. The rest of the row gives the entry's DPS, and over several
      // presets the specs it's the best race for, one line per class, or the three where it comes closest.
      hoverZones(row, (zone, node, pinned) => {
        const cr = card.getBoundingClientRect(), rw = row.getBoundingClientRect();
        const title = tipTitle(who(r), one ? one.label : null, raceIco(r.raceIcon));
        const opts = { below: true, pinned };
        // A race with its own rotation or gear (standards 29): its badge says what changed and what it gains.
        if (zone === 'tuned') {
          const at = node.getBoundingClientRect();
          showTip(card, Math.max(8, at.left - cr.left), at.bottom - cr.top + 4, title,
            [el('span', {}, el('b', { text: TUNED_TITLE[r.tunedKind] || 'Its own setup' })),
              el('span', { class: 'fv-tip-m', text: `${String(r.tuned).replace(/\.$/, '')}.` }), null], { ...opts, hl: row });
          return;
        }
        if (zone) {
          const [what, part] = zone.startsWith('idle:') ? ['idle', zone.slice(5)] : ['seg', zone];
          const sg = r.segs.find((g) => g.part === part), q = r.idle.find((g) => g.part === part);
          // A boss type's piece with no racial of its own name (Dwarf vs Humanoid) is told as the racial behind it.
          const ip = (part === 'target' && TARGET_PART[`${r.race}|${r.variant}`]) || part;
          const info = noteRow('part', ip);
          let name, sub = [];
          if (what === 'idle' && q) {
            name = shortLabel(q.label);
            sub.push(el('span', { class: 'fv-tip-m', text: q.note[0].toUpperCase() + q.note.slice(1) + '.' }));
          } else if (part === 'base') {
            const base = baseOf(r);
            name = `Base stats ${fv(base)}${one ? ' DPS' : ''}`;
            if (low && rows.length > 1) {
              const gap = one ? (100 * (base - baseOf(low))) / baseOf(low) : base - baseOf(low);
              sub.push(el('span', { class: 'fv-tip-m', text: low.race === r.race ? 'The weakest base stats here.'
                : gap < 0.005 ? `Same as ${low.race}, the weakest here.`
                : `${f2(gap)}%${one ? ` (${f1(base - baseOf(low))} DPS)` : ''} above ${low.race}, the weakest here.` }));
              const ref = low.race === r.race ? d3.greatest(rows.filter((q) => baseOf(q) != null), baseOf) : low;
              if (ref.race !== r.race) sub.push(...statGap(r.race, ref.race));
            }
          } else if (sg) name = `${ip !== part && info ? info.title : sg.label} ${fd(sg.v)}`;
          if (!name) return;
          let text = info?.text;
          if (part === 'swap') { const t = swapTip(r); text = t.text || text; sub.push(...t.nodes); }
          if (!one && what === 'seg') sub.push(el('span', { class: 'fv-tip-m', text: `As a % of the best race's DPS, averaged over ${r.n} presets.` }));
          const segEl = what === 'seg' ? row.querySelector(`.sg[data-zone="${part}"]`) : null;
          const capEl = row.querySelector(`.fv-rsub [data-zone="${zone}"]`);
          // We point the tooltip at the caption or the tag when the pointer is on it, else at the piece of the bar.
          const own = node.closest('.fv-rsub, .fv-rtag');
          const at = (own ? node : segEl || node).getBoundingClientRect();
          showTip(card, Math.max(8, at.left - cr.left), (own ? at.bottom : rw.bottom) - cr.top + 4, title,
            [partTipHead(part === 'base' ? 'base' : ip, name, text, text === info?.text && racialText(ip)), ...sub],
            { ...opts, hl: [row, segEl, capEl] });
          return;
        }
        // A race with its own rotation or gear (standards 29) says what it changed.
        let head = [tipKey(f1(r.dps), 'DPS', `± ${f2(r.se)}`), r.tuned ? el('span', { class: 'fv-tip-m' }, el('b', { text: `${TUNED_TITLE[r.tunedKind] || 'Its own setup'}. ` }), `${String(r.tuned).replace(/\.$/, '')}.`) : null,
          one && r.tie ? tipNote('≈ ', r.tie) : null];
        if (!one) {
          const order = new Map(sc.builds.map((b, k) => [b.id, k]));
          // A preset where it's within the sim's luck of the best race counts as a win it shares, marked ≈.
          const best = r.shares.filter((g) => g.share > 99.995 || g.tied).sort((p, q) => order.get(p.build) - order.get(q.build));
          const nTied = best.filter((g) => g.tied).length;
          const pick = best.length ? best : [...r.shares].sort((p, q) => q.share - p.share).slice(0, 3);
          const list = d3.groups(pick.map((g) => ({ g, b: bmap.get(g.build) })).filter((o) => o.b), (o) => o.b.class).map(([cls, os]) => el('span', {},
            ringed('classicon_' + cls.toLowerCase(), 'fv-ico ring', ccol(cls)), el('span', {}, el('b', { text: `${cls}: `, style: `color:${ccol(cls)}` }),
              os.map((o) => o.b.build + (best.length ? (o.g.tied ? ' ≈' : '') : ` (${pct(o.g.share)})`)).join(', '))));
          head = [tipKey(best.length ? `${nTied ? 'Best or tied' : 'Best race'} on ${best.length}` : 'Never the best race', `of ${r.n} presets`),
            best.length ? null : el('span', { class: 'fv-tip-m', text: 'Closest on:' }), el('div', { class: 'fv-tip-specs' }, ...list),
            nTied ? tipNote(`≈ tied: within the sim's luck of the best race (2 standard errors of the gap), so it shares the win. Tied on ${nTied}, best outright on ${best.length - nTied}.`) : null,
            r.tunedOn.length ? el('span', { class: 'fv-tip-m', text: `Own rotation or gear on ${r.tunedOn.map((id) => bmap.get(id)?.label || id).join(', ')}.` }) : null];
        }
        // The tooltip goes under the part the pointer is on. Under the numbers on the right it ends where they end.
        const at = node.getBoundingClientRect(), end = node.classList.contains('end');
        showTip(card, end ? at.right - cr.left : Math.max(8, at.left - cr.left), at.bottom - cr.top + 4, title, [...head, null], { ...opts, end, hl: row });
      });
      return row;
    }));
    axisWarn(axis, lo > 0 ? (one ? `${f0(lo)} DPS` : `${f1(lo)}%`) : null, 'races');
    legend($(`#${p}-legend`), kinds, true);
    layoutCaps(host);
    if (!host.dataset.capWatch) {
      host.dataset.capWatch = '1';
      let w = 0;
      new ResizeObserver(() => { if (host.clientWidth !== w) { w = host.clientWidth; layoutCaps(host); } }).observe(host);
      document.fonts?.ready.then(() => layoutCaps(host));
      document.fonts?.addEventListener('loadingdone', () => layoutCaps(host));
    }
  };

  // ---------- races: strongest racials ----------
  // Each racial ranked by how much it adds to its race's DPS, averaged over the presets in the filter that its race
  // can play. Where a racial doesn't work (Beast Slaying on the generic boss) it
  // counts as nothing. The switches decide whether a weapon racial counts with its weapon swapped in, and a boss
  // type racial against its boss type. On one preset the numbers are DPS.
  const TARGET_PART = { 'Troll|beast': 'beast_troll', 'Dwarf|beast': 'beast_dwarf', 'High Order|elemental': 'insight', 'Windshaper|elemental': 'insight', 'Dwarf|humanoid': 'chastise' };
  //
  // The Specs page shows the same card for its preset (fixed), with only the faction and the boss type racials switch.
  const drawRacialRank = (fixed) => {
    // On the Races page the filter is the Best races card's (rs), so the two cards always show the same presets.
    const p = fixed ? 'sl' : 'rl', k = fixed ? p : 'rs';
    const host = fixed ? $('#sp-racials') : $('#racial-rank'), dead = $(`#${p}-dead`), card = host.closest('.fv-card');
    const ids = ['race_variants', 'race_breakdown', 'builds', 'stats'];
    if (!(fixed ? specWait(host, ids, fixed) : waitOr(host, ids))) return;
    const sc = fixed ? fixedScope(p, fixed) : scopeOf(k);
    if (!fixed) drawScope(p, sc, k);
    const V = rsVar(p, k), one = sc.single, tgt = V.includes('t');
    const base = rowsOf('race_variants').filter((r) => r.variant === 'baseline' && sc.ids.has(r.build) && (sc.fac === 'All' || r.faction === sc.fac));
    const bd = d3.group(rowsOf('race_breakdown').filter((q) => sc.ids.has(q.build)), (q) => q.build + '|' + q.race);
    const bmap = new Map(sc.builds.map((b) => [b.id, b]));
    const acc = new Map();
    for (const r of base) {
      const mine = bd.get(r.build + '|' + r.race) || [];
      const tv = {};
      if (tgt) for (const q of mine) if (q.part === 'target' && TARGET_PART[r.race + '|' + q.scenario]) tv[TARGET_PART[r.race + '|' + q.scenario]] = q;
      for (const q of mine.filter((x) => x.scenario === 'all' && x.part !== 'base')) {
        let v = q.active ? +q.dps : 0, works = q.active, se = q.active ? +q.se : 0;
        if (tv[q.part]) { v += +tv[q.part].dps; works = true; se = Math.hypot(se, +tv[q.part].se); }
        // Within one standard error of nothing it counts as nothing, like a racial that doesn't work here.
        const noise = works && isNoise(v, se);
        if (noise) v = 0;
        const k = r.race + '|' + q.part;
        if (!acc.has(k)) acc.set(k, { key: k, race: r.race, part: q.part, label: q.label, raceIcon: r.raceIcon, n: 0, works: 0, share: 0, dps: 0, per: [], notes: [] });
        const a = acc.get(k);
        a.n++; a.share += (100 * v) / r.dps; a.dps += v;
        a.per.push({ build: r.build, share: (100 * v) / r.dps, v });
        const note = noise ? NOISE : q.note;
        if (works && Math.abs(v) >= 0.05) a.works++;
        else if (note && !a.notes.includes(note)) a.notes.push(note);
      }
    }
    const all = [...acc.values()].map((a) => ({ ...a, value: one ? a.dps : a.share / a.n })).sort((p, q) => q.value - p.value);
    const rows = all.filter((a) => a.works), idle = all.filter((a) => !a.works);
    if (!rows.length) {
      host.replaceChildren(el('p', { class: 'fv-note', text: 'No racial adds DPS to these presets.' }));
      dead.replaceChildren(); $(`#${p}-legend`).replaceChildren();
      return;
    }
    const max = Math.max(d3.max(rows, (a) => a.value), one ? 1 : 0.1);
    const fd = (v) => (one ? sgn(v, f1) : `${sgn(v, f2)}%`);
    const kinds = new Set();
    host.replaceChildren(...rows.map((a, i) => {
      kinds.add(PART_KIND[a.part] ?? 0);
      const row = el('div', { class: 'fv-orow' + (i === 0 ? ' top' : ''), 'data-tip': '1' },
        noteRow('part', a.part)?.icon && iconMap() ? iconImg(noteRow('part', a.part).icon, 'fv-ico') : raceIco(a.raceIcon) || el('span', { class: 'fv-dot', style: `background:${fcol(a.race)}` }),
        el('span', { class: 'nm' }, el('b', { text: a.label }), tt(el('small', { style: `color:${fcol(a.race)}` }, raceIco(a.raceIcon), a.race), `r:${a.race}`)),
        el('span', { class: 'end' }, el('b', { text: fd(a.value), class: a.value < 0 ? 'neg' : '' }),
          el('small', { text: one ? 'DPS' : a.works === a.n ? `works on all ${a.n}` : `works on ${a.works} of ${a.n}` })),
        el('div', { class: 'fv-otrack' }, el('span', { class: 'bar', style: `width:${(100 * Math.max(0, a.value)) / max}%;background:${partCol(a.part)}` })));
      hoverTip(row, (pinned) => {
        const cr = card.getBoundingClientRect(), rw = row.getBoundingClientRect();
        const info = noteRow('part', a.part);
        const top = [...a.per].sort((p, q) => q.share - p.share).filter((g) => Math.abs(g.v) >= 0.05).slice(0, 3);
        showTip(card, 24, rw.bottom - cr.top + 4, tipTitle(a.label, a.race, noteRow('part', a.part)?.icon ? iconImg(noteRow('part', a.part).icon) : raceIco(a.raceIcon)), [
          tipKey(fd(a.value), one ? 'DPS' : `of ${a.race} DPS`, one ? null : 'on average'),
          info ? tipText(racialText(a.part) ? el('span', { class: GAME_TEXT, text: info.short || info.text }) : info.short || info.text) : null,
          !one && top.length ? tipTable(['Strongest on', ''], top.map((g) => {
            const b = bmap.get(g.build);
            return [b ? el('span', { class: 'fv-tip-spec' }, specIco(b, ''), b.label) : g.build, `${sgn(g.share, f2)}%`];
          })) : null,
          a.works < a.n && a.notes.length ? tipNote(`Does nothing on ${a.n - a.works} of ${a.n}: ${a.notes.slice(0, 2).join(' · ')}`) : null,
        ], { hl: row, below: true, pinned });
      });
      return row;
    }));
    dead.textContent = idle.length ? `No measurable effect on ${one ? 'this preset' : 'these presets'}: ${idle.map((a) => `${a.label} (${a.race})`).join(', ')}.` : '';
    legend($(`#${p}-legend`), kinds);
  };

  // ---------- icons ----------
  // The class, race, faction and preset icons come first. The spell, item and slot icons (icons_more) start loading once
  // the first view is up, or as soon as something asks for an icon that isn't in the first set.
  let iconCache = { src: null, more: null, m: null };
  let wantMore = false;
  const iconMap = () => {
    const r = rowsOf('icons');
    if (!r) return null;
    const more = wantMore ? rowsOf('icons_more') : null;
    // a Tanking or Healing page's own icons (tank_icons) too
    const own = curDs().icons ? rowsOf(curDs().icons) : null;
    if (iconCache.src !== r || iconCache.more !== more || iconCache.own !== own) iconCache = { src: r, more, own, m: new Map([...r, ...(more || []), ...(own || [])].map((x) => [x.icon, x.url])) };
    return iconCache.m;
  };
  const iconImg = (name, cls = 'fv-ico') => {
    const m = iconMap();
    if (m && name && !m.has(name) && !wantMore) { wantMore = true; dash.data('icons_more'); }
    const u = m && (m.get(name) || m.get('inv_misc_questionmark'));
    return u ? el('img', { src: u, alt: '', class: cls }) : null;
  };
  const ringed = (name, cls, ring) => { const i = iconImg(name, cls); if (i && ring) i.style.setProperty('--ring', ring); return i; };
  const specIco = (b, size = 'md') => ringed(b.specIcon, `fv-ico ${size} ring`, ccol(b.class));
  const raceIco = (icon) => (icon ? iconImg(icon, 'fv-ico') : null);
  const svgIcon = (sel, name, x, y, sz) => { const m = iconMap(); const u = m && (m.get(name) || null); if (u) sel.append('image').attr('href', u).attr('x', x).attr('y', y).attr('width', sz).attr('height', sz); };
  const keyIcon = (key) => { const r = nameRow(key); return r?.icon ? iconImg(r.icon) : null; };

  // ---------- talents ----------
  // The datasets and elements a Specs card draws from: the DPS report's here, a Tanking or Healing mode's in roleDs.
  const DPS_DS = { el: '#sp-', builds: 'builds', gear: 'gear', rotation: 'rotation', race_rotation: 'race_rotation', races: 'races', setup: 'setup', tips: null };
  // A Tanking or Healing mode's: its own datasets (tank_gear, ...), each null when datasets.json doesn't list it. Its
  // rotations have no per-race versions, and its races dataset is a score per race (raceRows), not the DPS one.
  const roleDs = (m) => {
    const has = (x) => (`${m}_${x}` in dash.manifest ? `${m}_${x}` : null);
    return { el: '#rs-', builds: has('builds'), gear: has('gear'), rotation: has('rotation'), race_rotation: null, races: null, setup: has('setup'), tips: has('tooltips'),
      icons: has('icons'), names: has('names'), bosses: has('bosses'), encounters: has('encounters'), raceRows: has('races'), raceParts: has('race_breakdown'), notes: has('notes'), method: has('method'),
      asm: has('assumptions') };
  };
  const ROLE_DS = { tank: roleDs('tank'), heal: roleDs('heal') };
  const curDs = () => ROLE_DS[st.mode] || DPS_DS;
  const drawTalents = (b, D = DPS_DS) => {
    const host = $(D.el + 'tal'), segEl = $(D.el + 'tal-seg');
    host.setAttribute('data-source', `talenttrees ${D.builds} icons treeart`);
    if (!specWait(host, ['talenttrees'], b, [segEl])) return;
    iconMap();
    const all = rowsOf('talenttrees').filter((t) => t.class === b.class);
    const parts = String(b.talents).split('-');
    const pts = (t) => +((parts[t.tree] || '')[t.idx] || 0);
    const trees = d3.groups(all, (t) => t.tree).sort((x, y) => x[0] - y[0]).map(([ti, ts]) => ({ ti, name: ts[0].treeName, ts, spent: d3.sum(ts, pts) }));
    // On a narrow screen the trees don't fit side by side, and the tree picker shows one at a time, the one with the
    // most points first. When all three fit, they all show and the picker hides.
    if (st.talBuild !== b.id || st.talTree == null) { st.talTree = String(trees.reduce((x, y) => (y.spent > x.spent ? y : x)).ti); st.talBuild = b.id; }
    segEl.replaceChildren(...[...trees.map((t) => [String(t.ti), `${t.name} ${t.spent}`]), ['all', 'All three']].map(([v, lbl]) => {
      const bt = el('button', { 'aria-pressed': String(st.talTree === v), text: lbl });
      bt.addEventListener('click', () => { st.talTree = v; drawTalents(b, D); });
      return bt;
    }));
    // We redraw when the card's width changes, in case the trees fit now or no longer do. The Specs tab is hidden
    // until we open it, and then its width changes from 0 too. The card keeps the preset it shows for that.
    const card = $(D.el + 'tal-card');
    card._tal = [b, D];
    if (!card.dataset.fitWatch) {
      card.dataset.fitWatch = '1';
      let w = card.clientWidth;
      new ResizeObserver(() => { if (card.clientWidth !== w) { w = card.clientWidth; if (card._tal && card.offsetParent) { try { drawTalents(...card._tal); } catch (e) { console.error(e); } } } }).observe(card);
    }
    const arrow = (pr, pc, r, c, active) => {
      // Placed like TalentReqArrow in the sim UI: it starts on the parent's cell and its length is in cells.
      const a = el('div', { class: 'talent-picker-req-arrow' });
      let rowEnd = Math.max(pr, r) + 1, colEnd = Math.max(pc, c) + 1, dir;
      if (pr === r) {
        dir = pc < c ? 'right' : 'left';
        a.dataset.reqArrowColSize = String(Math.abs(pc - c));
        colEnd = dir === 'left' ? colEnd + 1 : colEnd - 1;
      } else if (pc === c) {
        dir = 'down';
        a.dataset.reqArrowRowSize = String(Math.abs(pr - r));
        rowEnd += 1;
      } else {
        dir = pc < c ? 'rightdown' : 'leftdown';
        a.dataset.reqArrowColSize = String(Math.abs(pc - c));
        a.dataset.reqArrowRowSize = String(Math.abs(pr - r));
        rowEnd += 1;
        colEnd = dir === 'rightdown' ? colEnd + 1 : colEnd - 1;
        a.append(el('div'));
      }
      a.classList.add(`talent-picker-req-arrow-${dir}`);
      Object.assign(a.style, { gridRow: String(pr + 1), gridColumn: String(pc + 1), gridRowEnd: String(rowEnd), gridColumnEnd: String(colEnd), zIndex: '1' });
      if (active) a.dataset.reqActive = 'true';
      return a;
    };
    const icons = iconMap();
    // The trees use the sim UI's talent picker markup and styles (talents_picker.tsx), read only.
    const paint = (shown) => host.replaceChildren(el('div', { class: 'talents-picker-root' }, el('div', { class: 'talents-picker-inner' }, el('div', { id: 'talents-carousel', class: 'carousel' },
      el('div', { class: 'carousel-inner' }, ...shown.map((tr) => {
        const rows = d3.max(tr.ts, (t) => t.row) + 1;
        const cell = 'calc(var(--talent-icon-size) * 1.4)';
        const main = el('div', { class: 'talent-tree-main', style: `grid-template-rows:repeat(${rows},1fr);grid-template-columns:repeat(4,1fr);height:calc(${cell} * ${rows});max-width:calc(${cell} * 4)` });
        for (const t of tr.ts) if (t.preRow != null) main.append(arrow(t.preRow, t.preCol, t.row, t.col, pts(t) > 0));
        for (const t of tr.ts) {
          const p = pts(t);
          const u = icons && (icons.get(t.icon) || icons.get('inv_misc_questionmark'));
          main.append(tt(el('a', {
            class: `talent-picker-root${p >= t.maxPoints ? ' talent-full' : ''}`, 'data-points': String(p), 'data-max-points': String(t.maxPoints),
            style: `grid-row:${t.row + 1};grid-column:${t.col + 1};z-index:2;${u ? `background-image:url("${u}")` : ''}`, 'aria-label': `${t.name} ${p} of ${t.maxPoints}`,
          }, el('span', { class: 'talent-picker-points', text: `${p}/${t.maxPoints}` })), `tal:${b.class}:${t.tree}:${t.idx}`, true, b.id));
        }
        const art = (rowsOf('treeart') || []).find((a) => a.class === b.class && +a.tree === tr.ti);
        return el('div', { class: 'carousel-item active' }, el('div', { class: 'talent-tree-picker-root' },
          el('div', { class: 'talent-tree-header' },
            el('span', { class: 'talent-tree-icon' }, art ? iconImg(art.icon, '') : null, el('label', { class: 'talent-tree-points', text: String(tr.spent) })),
            el('span', { class: 'talent-tree-title', text: tr.name })),
          el('div', { class: 'talent-tree-background', style: art && art.bg ? `background-image:url("${art.bg}")` : '' }),
          main));
      }))))));
    paint(trees);
    const car = host.querySelector('#talents-carousel');
    const fits = !car.clientWidth || car.scrollWidth <= car.clientWidth + 1;
    segEl.closest('.fv-toolbar').hidden = fits;
    if (!fits && st.talTree !== 'all') paint(trees.filter((t) => String(t.ti) === st.talTree));
  };

  // ---------- stat weights ----------
  const drawWeights = (b) => {
    const host = $('#sp-weights');
    host.setAttribute('data-source', 'weights tooltips');
    if (!specWait(host, ['weights'], b, [$('#sp-wtab tbody')])) return;
    const rows = rowsOf('weights').filter((w) => w.build === b.id);
    if (!rows.length) { host.replaceChildren(el('span', { class: 'fv-note', text: 'No stat weights for this preset.' })); $('#sp-wtab tbody').replaceChildren(); $('#sp-wtab').dataset.build = b.id; return; }
    const ab = rows[0].primaryAbbr;
    $('#sp-weights-note').textContent = `What 1 point is worth, in ${ab}. Hit and crit are per rating point (1% is 10 hit or 14 crit rating).`;
    const val = (w) => (w.unit === '1%' ? w.ratingWorth : w.worth);
    const shown = rows.filter((w) => w.stat !== 'MeleeHitDown').sort((x, y) => val(y) - val(x));
    const down = rows.find((w) => w.stat === 'MeleeHitDown');
    const max = d3.max(shown, (w) => Math.abs(val(w))) || 1;
    host.replaceChildren(...shown.flatMap((w) => {
      const where = `build=${enc(b.id)}&stat=${enc(w.stat)}`;
      const nm = w.unit === '1%' ? w.label.replace(' (1%)', ' rating') : w.label;
      return [
        tt(el('span', { class: 'nm', text: nm }), 'w:' + w.stat),
        tt(el('span', { class: 'vl' }, mark(el('span', { text: f2(val(w)) }), 'weights', w.unit === '1%' ? 'ratingWorth' : 'worth', where), ` ${ab}`), 'w:' + w.stat),
        tt(el('span', { class: 'tr' }, el('span', { style: `width:${Math.max(0, 100 * val(w) / max)}%;background:${ccol(b.class)}` })), 'w:' + w.stat),
      ];
    }), ...(down ? [el('span', { class: 'fv-note', style: 'grid-column:1/-1', text: `Losing 1% hit costs ${f1(down.dpsPer)} DPS (${f2(down.ratingWorth)} ${ab} per rating point)${shown.find((w) => w.stat === 'MeleeHit')?.dpsPer < 0.5 ? ". It's at the hit cap, so more hit adds nothing." : '.'}` })] : []));
    $('#sp-wtab tbody').replaceChildren(...rows.map((w) => el('tr', { 'data-key': `${enc(b.id)},${enc(w.stat)}` },
      el('td', { text: w.label }), el('td', { class: 'n', text: fmt('.3f')(w.dpsPer) }), el('td', { class: 'n', text: fmt('.3f')(w.sePer) }),
      el('td', { class: 'n', text: w.worth == null ? '' : f2(w.worth) }), el('td', { class: 'n', text: w.ratingWorth == null ? '' : f2(w.ratingWorth) }))));
    $('#sp-wtab').dataset.build = b.id;
  };

  // ---------- spec ----------
  const ABILITY_COLORS = (abil) => {
    const m = new Map();
    abil.filter((a) => a.dps > 0).slice(0, 8).forEach((a, i) => m.set(a.key, nameColor(a.key) || dash.colors[i]));
    return m;
  };
  // s, the line under the value, is text or a node
  const tile = (k, v, s, src, field, where, unit, icon) => el('div', { class: 'fv-tile' }, el('span', { class: 'k', text: k }), el('span', { class: 'v' }, icon ? iconImg(icon, 'fv-ico md') : null, icon ? ' ' : null, mark(el('span', { text: v }), src, field, where), unit ? el('small', { text: unit }) : null), s ? el('span', { class: 's' }, s) : null);
  // A tile's "tied with" line: the ≈, the names, and the luck in its tooltip.
  // A tile with a game tooltip of its own (the best race's) says the luck there instead (tip false).
  const tiedLine = (names, texts, tip = true) => el('span', { class: 'fv-tile-tie', title: tip ? texts.join(' ') : null }, tieMark(texts.join(' '), false), ` tied with ${names.join(' and ')}`);

  const drawSpec = () => {
    if (!waitOr($('#sp-head'), ['builds'])) return;
    const builds = visB();
    const order = buildOrder(builds);
    if (!st.build || !builds.find((b) => b.id === st.build)) st.build = order.find((b) => b.isDefault)?.id || order[0].id;
    const b = builds.find((x) => x.id === st.build);
    const W = 'id=' + enc(b.id);
    sortedBuildOptions($('#sp-pick'), builds, b.id);
    specPicker(builds, b.id);
    $('#sp-dot').style.background = ccol(b.class);
    $('#sp-dot').hidden = !!iconMap();
    $('#sp-specicon').replaceChildren(...(iconMap() ? [ringed(b.specIcon + ':l', 'fv-ico lg', ccol(b.class)) || specIco(b, 'lg')] : []));
    const arts = rowsOf('treeart');
    if (arts) {
      const parts = String(b.talents).split('-').map((p) => [...p].reduce((a, c) => a + (+c || 0), 0));
      const main = parts.indexOf(Math.max(...parts));
      const art = arts.find((a) => a.class === b.class && +a.tree === main);
      $('#sp-art').style.backgroundImage = art && art.bg ? `url("${art.bg}")` : '';
    }
    mark($('#sp-title'), 'builds', 'label', W).textContent = b.label;
    // replaceChildren writes a null as the text "null", so we leave out the encounter badge when there's none.
    $('#sp-meta').replaceChildren(...[
      tt(el('span', {}, ringed('classicon_' + b.class.toLowerCase(), 'fv-ico ring', ccol(b.class)), ` ${b.spec}`), 'c:' + b.class),
      tt(el('span', {}, raceIco(b.raceIcon), ' ', mark(el('span', { text: b.race }), 'builds', 'race', W), ' ', iconImg(b.faction === 'Horde' ? 'ui_hordeicon' : 'ui_allianceicon')), `r:${b.race}:${b.class}`, true, b.id),
      mark(el('span', { text: b.treePoints }), 'builds', 'treePoints', W),
      isEnc(b) ? mark(encBadge(b), 'builds', 'encounter', W) : null].filter(Boolean));
    mark($('#sp-summary'), 'builds', 'summary', W).textContent = b.summary;
    const extra = b.petDps > 0 ? tile('Pet damage', f1(b.petShare), `${f1(b.petDps)} DPS from pets`, 'builds', 'petShare', W, '%')
      : b.oomSecs > 0 ? tile('Time out of mana', f1(b.oomSecs), 'per fight', 'builds', 'oomSecs', W, 's')
        : tile('Threat per second', f0(b.tps), null, 'builds', 'tps', W);
    // The rank stays strict; the presets just above and below it that are within the sim's luck of it are named under it.
    const byDps = [...builds].sort((p, q) => q.dps - p.dps), at = byDps.indexOf(b);
    const rankTies = [byDps[at - 1], byDps[at + 1]].filter((x) => x && isTie(b.dps, b.se, x.dps, x.se));
    // The best race says when the race after it is within luck of it, on the generic boss as the Races card shows it.
    const raceTop = (raceRows('') || []).filter((r) => r.build === b.id);
    const raceTie = raceTop.length > 1 && raceTop[0].race === b.bestRace && isTie(raceTop[0].dps, raceSe(raceTop[0], raceTop[1]), raceTop[1].dps, 0) ? raceTop[1] : null;
    $('#sp-tiles').replaceChildren(
      tile('Mean DPS', f1(b.dps), `± ${f2(b.se)} error`, 'builds', 'dps', W),
      tile('Rank', String(rankOf(b, builds)), el('span', {}, `of ${builds.length} presets`,
        rankTies.length ? tiedLine(rankTies.map((x) => x.label), rankTies.map((x) => tieText(x.label, b.dps, b.se, x.dps, x.se))) : null), 'builds', st.enc ? 'rankAll' : 'rank', W),
      tile('Unlucky fight', f1(b.p10), '10th percentile', 'builds', 'p10', W),
      tile('Lucky fight', f1(b.p90), '90th percentile', 'builds', 'p90', W),
      tt(tile('Best race', b.bestRace, el('span', {}, `${f1(b.bestRaceDps)} DPS`,
        raceTie ? tiedLine([raceTie.race], [tieText(raceTie.race, raceTop[0].dps, raceSe(raceTop[0], raceTie), raceTie.dps, 0)], false) : null), 'builds', 'bestRace', W, null, b.bestRaceIcon), `r:${b.bestRace}:${b.class}`, true, b.id),
      extra);
    $('#sp-asm').hidden = !b.asmF;
    $('#sp-asm-est').hidden = !b.asmEst;
    for (const h of ['#sp-head', '#sp-tiles']) $(h).dataset.build = b.id;
    const i = order.findIndex((x) => x.id === b.id);
    $('#sp-prev').onclick = () => openSpec(order[(i - 1 + order.length) % order.length].id);
    $('#sp-next').onclick = () => openSpec(order[(i + 1) % order.length].id);

    // caveats: the same groups as Method's, for this preset
    const cavHost = $('#sp-caveats');
    if (specWait(cavHost, ['notes', 'builds'], b)) {
      const builds = new Map(visB().map((x) => [x.id, x]));
      if (!builds.has(b.id)) builds.set(b.id, b);
      const ns = rowsOf('notes').filter((n) => n.kind === 'caveats' && builds.get(n.build)?.class === b.class);
      const list = cavFlat(b, ns, builds);
      cavHost.replaceChildren(list || el('p', { class: 'fv-note', text: 'None.' }));
    }

    // a card that throws shows a failure note (never the previous preset's content)
    const safe = (fn, host, extras = []) => { try { fn(); } catch (err) { console.error(err); if (host) { fail(host); host.dataset.build = b.id; } for (const x of extras) if (x) x.replaceChildren(); } };
    safe(() => drawTalents(b), $('#sp-tal'));
    safe(() => drawDist(b), $('#sp-dist'));
    safe(() => drawWeights(b), $('#sp-weights'));
    const abil = (rowsOf('abilities') || []).filter((a) => a.build === b.id);
    const colors = ABILITY_COLORS(abil);
    safe(() => drawAbilities(b, abil, colors), $('#sp-abil'));
    safe(() => drawEvents(b), $('#sp-events'));
    safe(() => drawAuras(b), $('#sp-auras'));
    safe(() => drawRaceRank(b), $('#sp-races'));
    safe(() => drawRacialRank(b), $('#sp-racials'));
    $('#sp-races-link').onclick = (e) => { e.stopPropagation(); pickRaceSpec(b.id); };
    safe(() => drawSpecLen(b), $('#sp-len'));
    safe(() => drawTables(b));
  };
  $('#sp-pick').addEventListener('change', (e) => openSpec(e.target.value));

  // histogram of fights per 5 DPS bin; tap or hover a bin for its share, count and the share of fights at or below it
  const drawHist = (host, sets, opts = {}) => {
    const W = host.clientWidth, H = opts.h || 200;
    const m = { l: 8, r: 8, t: 22, b: 26 };
    const cum = opts.mode === 'cum';
    for (const s of sets) { let c = 0; for (const d of s.bins) { c += d.share; d.cum = c; } }
    const val = (d) => (cum ? d.cum : d.share);
    const lo = d3.min(sets, (s) => d3.min(s.bins, (d) => d.lo)), hi = d3.max(sets, (s) => d3.max(s.bins, (d) => d.lo)) + 5;
    const x = d3.scaleLinear([lo, hi], [m.l, W - m.r]);
    const y = d3.scaleLinear([0, d3.max(sets, (s) => d3.max(s.bins, val))], [H - m.b, m.t]);
    const svg = d3.create('svg').attr('width', '100%').attr('viewBox', `0 0 ${W} ${H}`).attr('height', H);
    svg.append('g').attr('transform', `translate(0,${H - m.b})`).call(d3.axisBottom(x).ticks(Math.max(3, W / 80)).tickSizeOuter(0)).attr('font-size', null).attr('font-family', null)
      .call((g) => g.selectAll('line,path').style('stroke', 'var(--cds-chart-axis)'));
    if (cum) for (const q of [0.5, 1]) svg.append('text').attr('x', m.l).attr('y', y(q) - 3).text(d3.format('.0%')(q)).style('font-size', '9px');
    const bars = new Map();
    for (const s of sets) {
      const g = svg.append('g');
      g.selectAll('rect').data(s.bins).join('rect').attr('x', (d) => x(d.lo) + 0.5).attr('width', (d) => Math.max(1, x(d.lo + 5) - x(d.lo) - 1))
        .attr('y', (d) => y(val(d))).attr('height', (d) => y(0) - y(val(d))).attr('rx', 1.5).style('fill', s.color).attr('opacity', s.op ?? 0.85)
        .each(function (d) { const k = d.lo; if (!bars.has(k)) bars.set(k, []); bars.get(k).push(this); });
    }
    for (const mk of opts.marks || []) {
      svg.append('line').attr('x1', x(mk.v)).attr('x2', x(mk.v)).attr('y1', m.t - 4).attr('y2', H - m.b).style('stroke', 'var(--color-fg)').attr('stroke-width', mk.strong ? 1.5 : 1).attr('stroke-dasharray', mk.strong ? null : '3 3').style('pointer-events', 'none');
      svg.append('text').attr('x', x(mk.v)).attr('y', m.t - 8).attr('text-anchor', 'middle').text(mk.label);
    }
    const los = [...bars.keys()].sort((a, b) => a - b);
    const hit = svg.append('g').selectAll('rect').data(los).join('rect').attr('x', (k) => x(k)).attr('width', (k) => Math.max(2, x(k + 5) - x(k))).attr('y', m.t).attr('height', H - m.b - m.t).style('fill', 'transparent');
    tipOn(hit, (e, k) => {
      const [px, py] = d3.pointer(e, host);
      const bin = (s) => s.bins.find((q) => q.lo === k);
      // One preset: its share of fights as the key figure. Two: a row each.
      const lines = sets.length === 1
        ? (() => { const d = bin(sets[0]); return d ? [tipKey(d3.format('.2%')(d.share), 'of fights', `(${f0(d.count)})`), tipGrid([['At or below', d3.format('.1%')(d.cum)]])] : [tipText('No fights')]; })()
        : [tipTable(['', 'Fights', 'At or below'], sets.map((s) => { const d = bin(s); return [el('span', {}, tipSw(s.color), s.name.split(' · ')[0]), d ? d3.format('.2%')(d.share) : '–', d ? d3.format('.1%')(d.cum) : '–']; }))];
      showTip(host, px, py, `${k}–${k + 5} DPS`, lines, { hl: bars.get(k) });
    });
    host.replaceChildren(svg.node());
  };
  const binsFor = (hist, id) => {
    const rows = hist.filter((h) => h.build === id).sort((a, b) => a.lo - b.lo);
    const n = d3.sum(rows, (r) => r.count);
    return rows.map((r) => ({ lo: r.lo, count: r.count, share: r.count / n }));
  };

  const drawDist = (b) => {
    const host = $('#sp-dist');
    host.setAttribute('data-source', 'hist builds');
    if (!specWait(host, ['hist'], b, [$('#sp-pct thead tr'), $('#sp-pct tbody tr')])) return;
    seg($('#sp-dist-mode'), 'distMode', [['bins', 'Per bin'], ['cum', 'Cumulative']], () => drawDist(b));
    drawHist(host, [{ name: b.build, color: ccol(b.class), bins: binsFor(rowsOf('hist'), b.id) }],
      { mode: st.distMode, marks: [{ v: b.p10, label: '10th' }, { v: b.dps, label: 'mean', strong: true }, { v: b.p90, label: '90th' }] });
    const t = $('#sp-pct'), W = 'id=' + enc(b.id);
    // No worst or best fight: each is one fight, and they spread further the more fights are simmed.
    const cols = [['1st', 'p1'], ['10th', 'p10'], ['25th', 'p25'], ['Median', 'p50'], ['75th', 'p75'], ['90th', 'p90'], ['99th', 'p99'], ['Std dev', 'stdev']];
    t.querySelector('thead tr').replaceChildren(...cols.map(([h]) => el('th', { class: 'n', text: h })));
    t.querySelector('tbody tr').replaceChildren(...cols.map(([, k]) => mark(el('td', { class: 'n', text: f1(b[k]) }), 'builds', k, W)));
    t.dataset.build = b.id;
    $('#sp-dist-note').textContent = `${f0(b.iters)} fights, in 5 DPS bins.`;
  };

  const drawAbilities = (b, abil, colors) => {
    const host = $('#sp-abil');
    host.setAttribute('data-source', 'abilities tooltips');
    if (!specWait(host, ['abilities'], b, [$('#sp-abiltab tbody')])) return;
    seg($('#sp-abil-metric'), 'abilMetric', [['share', 'Damage share'], ['casts', 'Casts'], ['critPct', 'Crit %']], () => drawAbilities(b, abil, colors));
    const mt = ['share', 'casts', 'critPct'].includes(st.abilMetric) ? st.abilMetric : 'share';
    const rows = abil.filter((a) => a.dps > 0 && (mt === 'share' || a[mt] > 0)).sort((p, q) => q[mt] - p[mt]);
    const max = d3.max(rows, (a) => a[mt]) || 1;
    host.replaceChildren(...rows.flatMap((a) => {
      const where = `build=${enc(b.id)}&key=${enc(a.key)}`;
      const vl = mt === 'share' ? [mark(el('span', { text: f1(a.share) }), 'abilities', 'share', where), '% · ', mark(el('span', { text: f1(a.dps) }), 'abilities', 'dps', where)]
        : mt === 'casts' ? [mark(el('span', { text: f1(a.casts) }), 'abilities', 'casts', where), ' per fight'] : [mark(el('span', { text: f1(a.critPct) }), 'abilities', 'critPct', where), '%'];
      return [
        tt(el('span', { class: 'nm' }, el('span', { class: 'fv-dot', style: `background:${colors.get(a.key) || 'var(--cds-chart-muted)'}` }), keyIcon(a.key), mark(el('span', { text: a.ability }), 'abilities', 'ability', where)), 'k:' + a.key),
        tt(el('span', { class: 'vl' }, ...vl), 'k:' + a.key),
        tt(el('span', { class: 'tr' }, el('span', { style: `width:${100 * a[mt] / max}%;background:${colors.get(a.key) || 'var(--cds-chart-muted)'}` })), 'k:' + a.key),
      ];
    }));
    // A column that doesn't apply to an ability shows a dash, not 0: Deep Wounds or a proc that only ticks has no
    // hits or casts, and a direct hit has no ticks.
    const HIT_COLS = ['hits', 'crits', 'critPct', 'avgHit', 'avgCrit', 'misses', 'dodges', 'glances'];
    const abilCell = (a, k) => {
      const direct = a.hits + a.crits + a.misses + a.dodges + a.glances > 0;
      if ((HIT_COLS.includes(k) && !direct) || ((k === 'ticks' || k === 'avgTick') && !(a.ticks > 0)) || (k === 'casts' && !(a.casts > 0))) return '–';
      return ['avgHit', 'avgCrit', 'avgTick'].includes(k) ? f0(a[k]) : f1(a[k]);
    };
    const tb = $('#sp-abiltab tbody');
    tb.replaceChildren(...abil.map((a) => tt(el('tr', { 'data-key': `${enc(b.id)},${enc(a.key)}` },
      el('td', { class: 'first' }, keyIcon(a.key), ' ' + a.ability), ...['dps', 'share', 'casts', 'hits', 'crits', 'critPct', 'ticks', 'avgHit', 'avgCrit', 'avgTick', 'misses', 'dodges', 'glances']
        .map((k) => el('td', { class: 'n', text: abilCell(a, k) }))), 'k:' + a.key)));
    $('#sp-abiltab').dataset.build = b.id;
  };

  // each aura's average uptime (every fight), and a mini timeline of the sample fight picked in the events view
  const drawAuras = (b) => {
    const host = $('#sp-auras');
    const src = 'timeline_' + b.class.toLowerCase();
    host.setAttribute('data-source', `auras ${src} names tooltips`);
    $('#sp-alwayson').setAttribute('aria-pressed', String(st.alwaysOn));
    if (!specWait(host, ['auras'], b)) return;
    seg($('#sp-aura-owner'), 'auraOwner', [['All', 'All'], ['Self', 'On the player'], ['Target', 'On the boss']]);
    const T = statusOf(src) === 'ok' ? tlSamples(b) : null;
    const s = T && T.list.length ? T.list[Math.min(st.sample || 0, T.list.length - 1)] : null;
    const t0 = s ? s.t0 : 0, t1 = s ? s.dur : 1;
    const pos = (t) => (100 * (Math.max(t0, Math.min(t1, t)) - t0)) / (t1 - t0);
    const rows = rowsOf('auras').filter((a) => a.build === b.id && (!st.alwaysOn || a.uptime < 99.5) && (st.auraOwner === 'All' || (st.auraOwner === 'Self') === (a.owner === 'Self'))).sort((x, y) => (x.owner === y.owner ? y.uptime - x.uptime : x.owner === 'Self' ? -1 : 1));
    const card = $('#sp-auras-card');
    const out = [];
    let last = null;
    for (const a of rows) {
      if (a.owner !== last) { out.push(el('span', { class: 'nm', style: 'grid-column:1/-1;font-weight:500;color:var(--color-fg)', text: a.owner === 'Self' ? 'On the player' : 'On the boss' })); last = a.owner; }
      const where = `build=${enc(b.id)}&key=${enc(a.key)}&owner=${a.owner}`;
      const col = nameColor(a.key) || (a.owner === 'Self' ? dash.colors[0] : dash.colors[1]);
      const iv = s ? s.auras.filter((q) => q[0] === a.key && (a.owner === 'Target' ? q[1] === 't' : q[1] !== 't') && q[3] > q[2]) : [];
      const upHere = s ? d3.sum(iv, (q) => Math.min(q[3], t1) - Math.max(q[2], 0)) / t1 * 100 : null;
      out.push(tt(el('span', { class: 'nm' }, a.icon ? iconImg(a.icon) : null, mark(el('span', { text: a.aura }), 'auras', 'aura', where), a.procs > 1.5 ? el('small', { class: 'fv-note', text: `${f1(a.procs)}× per fight` }) : null), 'a:' + a.key),
        tt(el('span', { class: 'vl' }, mark(el('span', { text: f1(a.uptime) }), 'auras', 'uptime', where), '% avg'), 'a:' + a.key));
      let bar;
      if (s) {
        bar = el('span', { class: 'tr fv-mini', 'data-tip': '1', role: 'button', 'aria-label': `${a.aura} uptime in the sample fight` },
          t0 < -0.55 ? el('i', { class: 'pre', style: `width:${pos(0)}%` }) : null,
          ...iv.map((q) => el('span', { style: `left:${pos(q[2])}%;width:${Math.max(0.4, pos(q[3]) - pos(q[2]))}%;background:${col}` }, q[4] > 1 && pos(q[3]) - pos(q[2]) > 6 ? el('b', { text: '×' + q[4] }) : null)),
          el('i', { class: 'pull', style: `left:${pos(0)}%` }));
        bar.addEventListener('click', (e) => {
          e.stopPropagation();
          if (bar.classList.contains('is-hl')) { hideTip(); return; }
          const r = card.getBoundingClientRect(), nb = bar.getBoundingClientRect();
          const tm = (t) => `${Math.max(0, t).toFixed(0)}`;
          const lines = [tipKey(`${f1(a.uptime)}%`, 'uptime', 'all fights'), tipGrid([[`This ${s.label.toLowerCase().replace(' fight', '')} fight`, `${f1(upHere)}% · ${iv.length}×`],
            d3.max(iv, (q) => q[4]) > 1 ? ['Most stacks', String(d3.max(iv, (q) => q[4]))] : null]),
            iv.length ? tipChips(iv.slice(0, 8).map((q) => `${tm(q[2])}–${q[3] >= s.dur - 0.05 ? 'end' : tm(q[3])}s`), iv.length > 8 ? `+${iv.length - 8} more` : null) : null];
          showTip(card, e.clientX - r.left - 20, nb.bottom - r.top, tipTitle(a.aura, null, a.icon ? iconImg(a.icon) : null), lines, { hl: bar, below: true });
        });
      } else {
        bar = el('span', { class: 'tr' }, el('span', { style: `width:${a.uptime}%;background:${col}` }));
      }
      out.push(bar);
    }
    host.replaceChildren(...(out.length ? out : [el('span', { class: 'fv-note', text: 'Every aura is always up.' })]));
    $('#sp-auras-note').textContent = s ? `The number is the average uptime. The bar is the ${s.label.toLowerCase()}${t0 < -0.55 ? ', with the pre-pull shaded' : ''}.` : 'The number is the average uptime.';
  };
  $('#sp-alwayson').addEventListener('click', (e) => { e.stopPropagation(); st.alwaysOn = !st.alwaysOn; persist(); render(); });
  $('#sp-setup-hide').addEventListener('click', (e) => { e.stopPropagation(); st.setupHide = !st.setupHide; persist(); $('#sp-setup').classList.toggle('hide-off', st.setupHide); e.currentTarget.setAttribute('aria-pressed', String(st.setupHide)); });

  const drawSpecLen = (b) => {
    const host = $('#sp-len');
    host.setAttribute('data-source', 'lengths');
    if (!specWait(host, ['lengths'], b)) return;
    const main = mainSecs();
    const pts = rowsOf('lengths').filter((r) => r.build === b.id).sort((p, q) => p.secs - q.secs).map((p) => ({ s: p.secs, v: p.dps, oom: p.oomSecs }));
    drawLenChart(host, [{ name: b.build, color: ccol(b.class), dots: true, pts }], { h: 200, tipMain: (p) => [`${f1(p.v)} DPS`, p.s === main ? null : el('span', {}, tipDelta(100 * (p.v / b.dps - 1)), ` vs ${main}s`)], tipRows: (p) => [p.oom > 0 ? ['Out of mana', `${f1(p.oom)}s`] : null] });
  };

  // ---------- rotation ----------
  // A condition or a note names a talent as [[tal:<class>:<tree>:<index>|<name>]] (rotation.py), and a spell or an item
  // as [[k:<key>|<name>]] (rotation_text.json's notes): drawn as its icon and name with its tooltip, or as the name alone
  // in plain text.
  const TAL_TOKEN = /(\[\[(?:tal|k):[^|\]]+\|[^\]]+\]\])/;
  const plainWhen = (s) => String(s || '').replace(/\[\[(?:tal|k):[^|\]]+\|([^\]]+)\]\]/g, '$1');
  const richWhen = (s, b) => String(s || '').split(TAL_TOKEN).filter(Boolean).map((part) => {
    const m = /^\[\[((?:tal|k):[^|\]]+)\|([^\]]+)\]\]$/.exec(part);
    if (!m) return part;
    if (m[1].startsWith('k:')) {
      const n = nameRow(m[1].slice(2));
      return tt(el('span', { class: 'fv-tal' }, n?.icon ? iconImg(n.icon, 'fv-ico') : null, m[2]), m[1], true, b);
    }
    const [, cls, tree, idx] = m[1].split(':');
    const t = (rowsOf('talenttrees') || []).find((x) => x.class === cls && +x.tree === +tree && +x.idx === +idx);
    return tt(el('span', { class: 'fv-tal' }, t ? iconImg(t.icon, 'fv-ico') : null, m[2]), m[1], true, b);
  });
  const rotRows = (bid, D = curDs()) => (rowsOf(D.rotation) || []).filter((r) => r.build === bid);
  // A race that plays its own rotation on a preset (race_override.py): its lines, each lined up with the preset's (diff:
  // same, changed, added or removed; base: the preset line's order).
  const raceRotRows = (bid, race, D = curDs()) => (D.race_rotation ? rowsOf(D.race_rotation) || [] : []).filter((r) => r.build === bid && (!race || r.forRace === race));
  const rotSpec = (section, order, b, race) => {
    const r = (race ? raceRotRows(b, race) : rotRows(b)).find((x) => x.section === section && String(x.order) === String(order));
    if (!r) return null;
    const base = r.key ? spellSpec(r.key, b, false) : { title: r.name, color: GOLD, lines: [], nums: [] };
    // A priority line's card already shows its condition and note, so the tooltip doesn't repeat them; pre-pull casts
    // and folded lines (other races' racials, lines switched off) show them here. The exact APL condition is folded.
    const shown = section === 'priority' && !r.otherRace && !/^Never/.test(r.when || '');
    // a race's changed line names what the preset does there
    const was = r.diff === 'changed' ? rotRows(b).find((x) => x.section === section && x.order === r.base) : null;
    const tag = r.diff === 'changed' || r.diff === 'added' ? `${RACE_DIFF[r.diff]} for ${race}` : r.race ? `${r.race} only` : kindTag(r) || '';
    const lines = [
      ['h', section === 'prepull' ? `Pre-pull · ${fmtT(+r.at)}` : `Priority ${r.order}`, tag],
      !shown && r.when ? ['t', plainWhen(r.when)] : null,
      !shown && r.extra ? ['t', r.extra] : null,
      !shown && r.notes ? ['m', plainWhen(r.notes)] : null,
      was ? ['m', section === 'prepull' ? `The preset casts it at ${fmtT(+was.at)}.` : `The preset’s line: ${plainWhen(was.when) || 'when ready'}.`] : null,
      r.why && r.why !== r.notes && (!shown || r.diff === 'changed' || r.diff === 'added') ? ['t', plainWhen(r.why)] : null,
    ].filter(Boolean);
    return { ...base, icon: base.icon || r.icon, title: String(r.key && !/^oOther/.test(r.key) ? base.title : r.name), lines: [...lines, ...(base.lines && base.lines.length ? [['s'], ...base.lines] : [])] };
  };
  // A line's kind, where its name doesn't already say it: a channel, and a sequence of more than one spell.
  const kindTag = (r) => (r.kind === 'channel' ? 'Channel' : r.kind === 'sequence' && /, then /.test(r.name) ? 'In order' : null);
  const RACE_DIFF = { changed: 'Changed', added: 'Added', removed: 'Dropped' };
  // The Rotation card shows the preset's rotation for one race, or for all of them at once. A race plays the preset's
  // rotation unless it has its own (race_rotation); either way only its own racials fire. "All races" is the preset's
  // rotation with every racial line tagged with its race, and each race's own changes, with why, under the line they
  // change.
  // A Tanking or Healing preset (D without races) shows only its own rotation, with no race picker.
  const drawRotation = (b, D = DPS_DS) => {
    const host = $(D.el + 'rotation'), pre = $(D.el + 'prepull'), pick = $(D.el + 'rot-race');
    if (!specWait(host, [D.rotation, D.race_rotation, D.races, 'talenttrees'].filter(Boolean), b, [pre])) return;
    const rows = rotRows(b.id, D);
    const races = (D.races ? rowsOf(D.races) || [] : []).filter((r) => r.build === b.id);
    const list = [...races.filter((r) => r.race === b.race), ...races.filter((r) => r.race !== b.race)];
    const icoOf = new Map(list.map((r) => [r.race, r.raceIcon]));
    const own = d3.group(raceRotRows(b.id, null, D), (r) => r.forRace);
    // (a page with no race rotations leaves the DPS page's pick alone)
    if (D.races && st.rotRace !== 'All' && !icoOf.has(st.rotRace)) st.rotRace = 'All';
    const view = D.races ? st.rotRace : 'All';
    // The picker shows each race's icon: a gold ring on the preset's race, an orange dot on a race with its own
    // rotation. Its race tooltip names it.
    if (pick.dataset.build !== b.id) { pick.dataset.built = ''; pick.dataset.build = b.id; }
    seg(pick, 'rotRace', [['All', 'All races'], ...list.map((r) => [r.race, own.has(r.race) ? el('i', { class: 'fv-rot-own' }) : null, raceIco(r.raceIcon)])], () => drawRotation(b, D));
    for (const btn of pick.querySelectorAll('button')) {
      const race = btn.dataset.v;
      if (race === 'All') continue;
      btn.classList.toggle('preset', race === b.race);
      btn.setAttribute('aria-label', race + (race === b.race ? ', the preset’s race' : own.has(race) ? ', its own rotation' : ''));
      tt(btn, `r:${race}:${b.class}`, false, b.id);
    }
    pick.hidden = list.length < 2;
    pick.closest('.fv-toolbar').hidden = !D.races;

    const W = (r) => (r.forRace ? `build=${enc(b.id)}&forRace=${enc(r.forRace)}&section=${r.section}&order=${r.order ?? ''}&base=${r.base ?? ''}` : `build=${enc(b.id)}&section=${r.section}&order=${r.order}`);
    const SRC = (r) => (r.forRace ? D.race_rotation : D.rotation);
    const ttKey = (r) => (r.forRace && r.diff !== 'removed' ? `rot:${r.section}:${r.order}:${r.forRace}` : `rot:${r.section}:${r.forRace ? r.base : r.order}`);
    const ico = (r, cls) => (r.icon ? iconImg(r.icon, cls) : el('span', { class: cls + ' fv-noico', text: { move: '➜', auto: '⟳', wait: '⏸', sequence: '»' }[r.kind] || String(r.name).slice(0, 2) }));
    // races as a tag: their icons and names
    const raceTag = (rs, cls, text) => el('span', { class: 'kd race ' + (cls || '') }, ...rs.map((x) => raceIco(icoOf.get(x))), text ?? rs.join(', '));
    // other races' racials (for the race shown) and lines switched off fold into one row each
    const fold = (q, race) => (q.race && race && q.race !== race ? 'race' : q.race && !icoOf.has(q.race) && icoOf.size ? 'race' : /^Never/.test(q.when) ? 'off' : null);
    const raceFold = (run) => {
      const rs = [...new Set(run.map((q) => q.race))], s = run.length > 1 ? 's' : '';
      return rs.every((x) => !icoOf.has(x)) ? `${rs.join(', ')} racial${s}. No ${b.class.toLowerCase()} can be ${rs.join(' or ')}.` : `${rs.join(', ')} racial${s}. Not used by ${view === 'All' ? b.race : view}.`;
    };
    // why a line is off: the talent the preset lacks (its condition, "Never: this preset lacks …"), else its note
    const offWhy = (q, bid) => {
      const lack = /^Never:\s*(.+)$/i.exec(q.when || '');
      const t = lack ? lack[1].replace(/^this preset lacks/i, 'it lacks') : (q.notes || '').replace(/^Never:\s*/i, '');
      return t ? [': ', ...richWhen(t, bid), /[.!?]$/.test(plainWhen(t)) ? '' : '.'] : ['.'];
    };
    const folded = (run, why) => el('li', { class: 'fv-pr other', value: String(run[0].order) },
      el('span', { class: 'no', text: run.length > 1 ? `${run[0].order}–${run[run.length - 1].order}` : String(run[0].order) }),
      el('div', { class: 'tx' }, el('div', { class: 'ics' }, ...run.map((q) => tt(ico(q, 'fv-ico'), ttKey(q), true, b.id)), el('b', { text: run.map((q) => q.name).join(', ') })),
        why === 'race' ? el('span', { class: 'wh', text: raceFold(run) })
          : el('span', { class: 'wh' }, 'Off in this preset', ...offWhy(run[0], b.id))));
    // a why that asks its own question ("Why swap at 2…? Because…") shows the question in bold, in place of a label
    // (none where it only repeats the line's note, as the Tanking and Healing rows' do)
    const whyLine = (r) => {
      if (!r.why || r.why === r.notes) return null;
      const q = /^(Why\b[^?]*\?)\s*(.*)$/s.exec(r.why);
      return el('span', { class: 'fv-why' }, ...(q ? [el('b', { text: q[1] }), ' ', ...richWhen(q[2], b.id)] : [el('b', { text: 'Why: ' }), ...richWhen(r.why, b.id)]));
    };
    // one priority line as a card: number, icon, name and tags, condition, note, casts, and any lines under it.
    // sameRace: a tag already names the line's race (a racial a race adds for itself), so it needs no "only" tag.
    // when: the condition's nodes, in place of r.when's (a race's line with its added clause highlighted).
    const card = (r, { no = String(r.order), casts = false, tags = [], sub = [], cls = '', sameRace = false, when = null } = {}) => tt(el('li', { class: 'fv-pr' + cls, value: r.order != null ? String(r.order) : null },
      el('span', { class: 'no', text: no }),
      ico(r, 'fv-ico big'),
      el('div', { class: 'tx' },
        el('div', { class: 'hd' }, mark(el('b', { text: r.name }), SRC(r), 'name', W(r)), kindTag(r) ? el('span', { class: 'kd', text: kindTag(r) }) : null,
          r.race && !sameRace ? raceTag([r.race], '', `${r.race} only`) : null, ...tags),
        when || r.when ? mark(el('span', { class: 'wh' }, ...(when || richWhen(r.when, b.id))), SRC(r), 'when', W(r)) : null,
        r.extra ? el('span', { class: 'wh', text: r.extra }) : null,
        r.notes ? el('span', { class: 'nt' }, ...richWhen(r.notes, b.id)) : null,
        ...sub),
      casts && r.casts > 0 ? el('span', { class: 'ct' }, mark(el('b', { text: f1(r.casts) }), SRC(r), 'casts', W(r)), el('small', { text: 'casts' })) : null), ttKey(r), true, b.id);
    // a preset line a race leaves out
    const dropped = (r, rs) => tt(el('li', { class: 'fv-pr other dropped' },
      el('span', { class: 'no', text: '−' }),
      el('div', { class: 'tx' }, el('div', { class: 'ics' }, ico(r, 'fv-ico'), el('b', { text: r.name }), raceTag(rs, 'diff-removed', `Dropped for ${rs.join(', ')}`)),
        el('span', { class: 'wh' }, `Was line ${r.base}: `, ...richWhen(r.when || 'when ready', b.id)), whyLine(r))), ttKey(r), true, b.id);
    const diffTag = (r, rs) => raceTag(rs, 'diff-' + r.diff, `${RACE_DIFF[r.diff]} for ${rs.join(', ')}`);
    // a race's condition against the preset's: often the preset's with one more clause
    const whenDiff = (was, now) => {
      const a = was || 'When ready', b2 = now || 'When ready';
      return b2.startsWith(a + ' and ') ? ['Only when also ', b2.slice(a.length + 5)] : ['Instead: ', b2];
    };
    // what races do in place of a line, with why: under the line, or under the pre-pull casts
    const change = (g, base) => tt(el('div', { class: 'fv-rv diff-' + g.r.diff }, raceTag(g.races, 'diff-' + g.r.diff),
      el('span', {}, ...(g.r.diff === 'removed' ? [el('em', { text: 'Drops this line.' })]
        : g.r.section === 'prepull' ? [el('em', { text: `${g.r.diff === 'added' ? 'Adds' : ''} ${g.r.name} at ${fmtT(+g.r.at)}.`.trim() })]
          : ((d) => [el('em', { text: d[0] }), ...richWhen(d[1], b.id)])(whenDiff(base?.when, g.r.when)))),
      whyLine(g.r)), g.r.diff === 'removed' ? ttKey(base) : ttKey(g.r), true, b.id);
    const ppChip = (r, { tags = [], cls = '' } = {}) => tt(el('button', { class: 'fv-ppi' + cls }, ico(r, 'fv-ico'),
      el('span', {}, mark(el('b', { text: r.name }), SRC(r), 'name', W(r)), el('span', { class: 'pt' }, mark(el('em', { text: fmtT(+r.at) }), SRC(r), 'at', W(r)), ...tags))), ttKey(r), true, b.id);
    const pull = el('span', { class: 'fv-ppi pull' }, el('b', { text: 'Pull' }), el('em', { text: '0s' }));
    const prepull = (chips, subs = []) => pre.replaceChildren(...(chips.length ? [el('span', { class: 'fv-label', text: 'Before the pull' }), el('div', { class: 'fv-pp' }, ...chips, pull), ...subs] : []));
    const byOrder = (p, q) => (p.section !== q.section ? (p.section === 'prepull' ? -1 : 1) : (p.section === 'prepull' ? p.at - q.at : 0) || p.order - q.order);
    const items = [];
    let note;

    if (view === 'All') {
      // Each race's changes that matter to it (a change to another race's racial never fires for it), grouped where
      // races change a line the same way, for the same reason.
      const sig = (r) => [r.diff, r.key, r.when, r.extra, r.at, r.why].join('|');
      const anns = new Map(), adds = new Map();
      for (const [race, rs] of own) {
        const anchor = { prepull: -1, priority: 0 };
        for (const r of [...rs].sort((p, q) => (p.section === q.section ? (p.order ?? 1e9) - (q.order ?? 1e9) : p.section === 'prepull' ? -1 : 1))) {
          if (r.base != null && r.diff !== 'removed') anchor[r.section] = r.base;
          if (r.otherRace || r.diff === 'same') continue;
          const m = r.diff === 'added' ? adds : anns, k = `${r.section}:${r.diff === 'added' ? anchor[r.section] : r.base}`;
          if (!m.has(k)) m.set(k, new Map());
          const g = m.get(k);
          if (!g.has(sig(r))) g.set(sig(r), { r, races: [] });
          g.get(sig(r)).races.push(race);
        }
      }
      const ann = (section, order) => [...(anns.get(`${section}:${order}`) || new Map()).values()];
      const added = (section, order) => [...(adds.get(`${section}:${order}`) || new Map()).values()];
      // pre-pull: the preset's casts, each race's own timing next to it, then each race's change and why
      const pp = rows.filter((r) => r.section === 'prepull').sort(byOrder);
      const chips = [], subs = [];
      const addChips = (order) => { for (const g of added('prepull', order)) { chips.push(ppChip(g.r, { cls: ' added', tags: [raceTag(g.races, 'diff-added', `+ ${g.races.join(', ')}`)] })); subs.push(change(g)); } };
      addChips(-1);
      for (const r of pp) {
        const gs = ann('prepull', r.order);
        chips.push(ppChip(r, { tags: [r.race ? raceTag([r.race], '', `${r.race} only`) : null, ...gs.filter((g) => g.r.diff === 'removed').map((g) => raceTag(g.races, 'diff-removed', `not ${g.races.join(', ')}`))] }));
        for (const g of gs.filter((x) => x.r.diff === 'changed')) chips.push(ppChip(g.r, { cls: ' changed', tags: [raceTag(g.races, 'diff-changed', g.races.join(', '))] }));
        subs.push(...gs.map((g) => change(g, r)));
        addChips(r.order);
      }
      prepull(chips, subs);
      const pl = rows.filter((r) => r.section === 'priority').sort(byOrder);
      const addCards = (order) => { for (const g of added('priority', order)) items.push(card(g.r, { no: '+', cls: ' added', tags: [diffTag(g.r, g.races)], sameRace: g.races.length === 1 && g.races[0] === g.r.race, sub: [whyLine(g.r)] })); };
      addCards(0);
      for (let i = 0; i < pl.length; i++) {
        const r = pl[i];
        if (fold(r, null) && !ann('priority', r.order).length) {
          const why = fold(r, null), run = [r];
          while (pl[i + 1] && fold(pl[i + 1], null) === why && !ann('priority', pl[i + 1].order).length && !added('priority', run[run.length - 1].order).length) run.push(pl[++i]);
          items.push(folded(run, why));
        } else {
          const sub = [whyLine(r), ...ann('priority', r.order).map((g) => change(g, r))];
          items.push(card(r, { casts: true, sub }));
        }
        addCards(r.order);
      }
      note = !D.races ? [] : [el('span', { class: 'fv-lg' }, raceIco(icoOf.get(b.race)), `${b.race} is the preset’s race. The cast counts are for it.`),
        own.size ? el('span', { class: 'fv-lg' }, el('i', { class: 'fv-rot-own fv-lg-dot' }), 'Plays its own version. Its changes show under the lines they change.') : null,
        el('span', { class: 'fv-lg' }, el('span', { class: 'kd race' }, 'Race only'), 'A racial. Only that race casts it.')];
    } else {
      const mine = own.get(view);
      // the race's own lines (or the preset's), with the preset lines it drops where they were
      const src = (mine ? mine.filter((r) => r.diff !== 'removed') : [...rows]).sort(byOrder);
      const isPreset = view === b.race;
      const pp = src.filter((r) => r.section === 'prepull');
      const gone = (section) => (mine || []).filter((r) => r.diff === 'removed' && r.section === section && !r.otherRace);
      const ppDiff = pp.filter((r) => r.diff && r.diff !== 'same' && !r.otherRace);
      prepull([...pp.filter((r) => !fold(r, view) || r.race === view).map((r) => ppChip(r, { cls: r.diff && r.diff !== 'same' ? ' ' + r.diff : '', tags: r.diff && r.diff !== 'same' ? [diffTag(r, [view])] : [r.race ? raceTag([r.race], '', `${r.race} only`) : null] })),
        ...gone('prepull').map((r) => ppChip(r, { cls: ' removed', tags: [raceTag([view], 'diff-removed', `Dropped for ${view}`)] }))],
      [...ppDiff, ...gone('prepull')].map((r) => change({ r, races: [view] }, rows.find((x) => x.section === 'prepull' && x.order === r.base))));
      const pl = src.filter((r) => r.section === 'priority');
      const drops = gone('priority');
      let last = 0;
      const dropTo = (upTo) => { for (const d of drops.filter((x) => x.base > last && x.base <= upTo)) items.push(dropped(d, [view])); };
      for (let i = 0; i < pl.length; i++) {
        const r = pl[i];
        if (r.base != null) { dropTo(r.base); last = Math.max(last, r.base); }
        if (fold(r, view)) {
          const why = fold(r, view), run = [r];
          while (pl[i + 1] && fold(pl[i + 1], view) === why) { run.push(pl[++i]); if (run[run.length - 1].base != null) last = Math.max(last, run[run.length - 1].base); }
          items.push(folded(run, why));
          continue;
        }
        const ch = r.diff === 'changed' || r.diff === 'added';
        const was = r.diff === 'changed' ? rows.find((x) => x.section === 'priority' && x.order === r.base) : null;
        // A changed line shows the race's condition: the clause it adds to the usual line highlighted in place, or,
        // where it replaces the condition, the usual one under it.
        const d = was && was.when !== r.when ? whenDiff(was.when, r.when) : null;
        const extends_ = d && d[0] !== 'Instead: ';
        items.push(card(r, { casts: isPreset, cls: ch ? ' ' + r.diff : '', tags: ch ? [diffTag(r, [view])] : [], sameRace: ch && r.race === view,
          when: extends_ ? [...richWhen(was.when, b.id), el('mark', { class: 'fv-add', title: `Added for ${view}` }, ' and ', ...richWhen(d[1], b.id))] : null,
          sub: [d && !extends_ ? el('span', { class: 'fv-was' }, el('b', { text: 'Instead of: ' }), ...richWhen(was.when || 'when ready', b.id)) : null, whyLine(r)] }));
      }
      dropTo(Infinity);
      note = [isPreset ? `The rotation as simmed for ${view}, the preset’s race.`
        : mine ? `${view} plays its own version. Each change is marked, with why. Race sims record only DPS, so there are no cast counts.`
          : `${view} plays the preset’s rotation, with its own racials. Race sims record only DPS, so there are no cast counts.`];
    }
    pre.dataset.build = b.id;
    host.replaceChildren(...(items.length ? items : [el('li', { class: 'fv-note', text: 'No rotation recorded.' })]));
    $(D.el + 'rot-note').replaceChildren(el('span', {}, 'The sim casts the first line it can, top to bottom.'), ...note.filter(Boolean));
  };

  // ---------- gear (paper doll, as the sim UI's gear picker) ----------
  const SLOT_ICON = { Head: 'head', Neck: 'neck', Shoulders: 'shoulders', Back: 'shirt', Chest: 'chest', Wrist: 'wrists', Hands: 'hands', Waist: 'waist', Legs: 'legs', Feet: 'feet', 'Ring 1': 'finger', 'Ring 2': 'finger', 'Trinket 1': 'trinket', 'Trinket 2': 'trinket', 'Main hand': 'mainhand', 'Off hand': 'offhand', Ranged: 'ranged' };
  // The sim UI's gear picker (gear_picker.tsx) and character sheet (character_stats.tsx) markup, read only.
  const GEAR_LEFT = ['Head', 'Neck', 'Shoulders', 'Back', 'Chest', 'Wrist', 'Main hand', 'Off hand', 'Ranged'];
  const GEAR_RIGHT = ['Hands', 'Waist', 'Legs', 'Feet', 'Ring 1', 'Ring 2', 'Trinket 1', 'Trinket 2'];
  const drawGear = (b, D = DPS_DS) => {
    const host = $(D.el + 'gear');
    if (!specWait(host, [D.gear], b)) return;
    const gear = rowsOf(D.gear).filter((g) => g.build === b.id);
    const by = new Map(gear.map((g) => [g.slot, g]));
    const twoHand = (g) => /Two-Hand|Staff|Polearm/i.test(arr(ttRow('i' + g.itemId)?.lines).map((l) => l[1]).join(' '));
    const sets = d3.rollup(gear, (v) => v.length, (g) => ttRow('i' + g.itemId)?.set || null);
    // A tank or healer still on the synthetic set (its pieces are named "... Synthetic ... (Phase 1)") shows the card's
    // synthetic note and about text; one on its real list, the list ones. The DPS card has neither.
    const synthSet = gear.some((g) => /Synthetic/.test(g.item));
    const card = host.closest('.fv-card');
    card?.querySelectorAll('[data-gear]').forEach((n) => { n.hidden = n.dataset.gear !== (synthSet ? 'synth' : 'list'); });
    // Picks whose source or stats aren't confirmed (the hand check's doubtful items, build_data.py's `doubt`): named
    // under the card's note, and tagged in the paper doll.
    const doubtNote = card?.querySelector('.fv-gear-doubt');
    if (doubtNote) {
      const doubts = gear.filter((g) => g.doubt);
      doubtNote.hidden = !doubts.length;
      doubtNote.replaceChildren(...(doubts.length ? [el('b', { text: 'Unconfirmed picks: ' }), doubts.map((g) => `${g.item} (${g.doubt})`).join(', ') + '. The DPS here counts on them.'] : []));
    }
    const icons = iconMap();
    const iconUrl = (name) => (icons && name ? icons.get(name) || null : null);
    const slot = (name) => {
      const g = by.get(name);
      const W = `build=${enc(b.id)}&slot=${enc(name)}`;
      const iconEl = (u) => el('a', { class: 'item-picker-icon', role: 'button', style: u ? `background-image:url("${u}")` : '' });
      if (!g) {
        const mh = by.get('Main hand');
        return el('div', { class: 'item-picker-root fv-slot-empty' },
          el('div', { class: 'item-picker-icon-wrapper' }, iconEl(iconUrl('slot_' + SLOT_ICON[name]))),
          el('div', { class: 'item-picker-labels-container' },
            el('span', { class: 'item-picker-name text-muted', text: name === 'Off hand' && mh && twoHand(mh) ? 'Two-hander in the main hand' : `${name}: empty` })));
      }
      const r = ttRow('i' + g.itemId);
      const q = r?.quality || g.quality || 'common';
      const set = r?.set ? r.set : null;
      const use = arr(r?.lines).some((l) => /^Use:/.test(String(l[1])));
      // On the synthetic set, the made-up trinkets ("... Synthetic ... (Phase 1)") get a tag for their kind, and the
      // names lose the suffix. List items (every DPS list, and the tank and healer lists) are real: no tag.
      const synth = synthSet && /Synthetic/.test(g.item) && /^Trinket/.test(name);
      const doubt = g.doubt ? el('em', { class: 'doubt', text: 'Unconfirmed' }) : null;
      return tt(el('div', { class: 'item-picker-root', 'data-key': `${enc(b.id)},${enc(name)}` },
        el('div', { class: 'item-picker-icon-wrapper' },
          g.ilvl ? mark(el('span', { class: 'item-picker-ilvl', text: String(g.ilvl) }), D.gear, 'ilvl', W) : null,
          iconEl(iconUrl(g.icon) || iconUrl('slot_' + SLOT_ICON[name]))),
        el('div', { class: 'item-picker-labels-container' },
          mark(el('a', { class: `item-picker-name item-quality-${q}`, role: 'button', text: g.item.replace(/ \(Phase 1\)$/, '') }), D.gear, 'item', W),
          g.enchant ? mark(el('a', { class: 'item-picker-enchant', role: 'button', text: g.enchant }), D.gear, 'enchant', W) : null,
          set || use || synth || doubt ? el('span', { class: 'fv-gear-tags' }, set ? el('em', { class: 'set', text: `Set ${sets.get(set)}/${r.setSize ?? sets.get(set)}` }) : null, synth ? el('em', { text: use ? 'On use' : 'Stat trinket' }) : use ? el('em', { text: 'On use' }) : null, doubt) : null)),
      'g:' + name);
    };
    host.replaceChildren(el('div', { class: 'gear-picker-left tab-panel-col' }, ...GEAR_LEFT.map(slot)), el('div', { class: 'gear-picker-right tab-panel-col' }, ...GEAR_RIGHT.map(slot)));
  };

  // ---------- character stats (as the sim UI's character sheet) ----------
  const STAT_GROUPS = [['Primary', ['Health', 'Mana']], ['Attributes', ['Strength', 'Agility', 'Stamina', 'Intellect', 'Spirit']],
    ['Physical', ['AttackPower', 'RangedAttackPower', 'MeleeHit', 'MeleeCrit', 'MeleeHaste', 'ArmorPenetration', 'Expertise']],
    ['Spell', ['SpellPower', 'SpellDamage', 'ArcanePower', 'FirePower', 'FrostPower', 'HolyPower', 'NaturePower', 'ShadowPower', 'SpellHit', 'SpellCrit', 'SpellHaste', 'MP5']],
    ['Defense', ['Armor']]];
  const PCT_STATS = new Set(['MeleeHit', 'MeleeCrit', 'SpellHit', 'SpellCrit', 'MeleeHaste', 'SpellHaste']);
  const drawStats = (b) => {
    const host = $('#sp-stats');
    if (!specWait(host, ['stats'], b)) return;
    const st2 = new Map(rowsOf('stats').filter((s) => s.build === b.id).map((s) => [s.stat, s]));
    host.replaceChildren(el('table', { class: 'character-stats-table' }, ...STAT_GROUPS.map(([, ks]) => {
      const have = ks.filter((k) => st2.has(k));
      if (!have.length) return null;
      return el('tbody', {}, ...have.map((k) => {
        const s = st2.get(k);
        return el('tr', { class: 'character-stats-table-row' }, el('td', { class: 'character-stats-table-label', text: s.label }),
          el('td', { class: 'character-stats-table-value' }, mark(el('span', { text: PCT_STATS.has(k) ? f2(s.value) + '%' : d3.format(',')(Math.round(s.value)) }), 'stats', 'value', `build=${enc(b.id)}&stat=${enc(k)}`)));
      }));
    }).filter(Boolean)));
  };

  // ---------- consumes and buffs (as the sim UI's icon pickers) ----------
  // Sections and subsections follow the sim UI: the Consumables picker's rows, the Raid and Party
  // Buffs subsections and the Offensive and Defensive Debuffs subsections (ui/core/components).
  // The report is Forever's, so it groups the buffs as the sim UI does under Forever: Battle
  // Shout, Trueshot Aura, the totems but Mana Spring and Stoneskin, the crit auras and the
  // resistances reach the whole raid (client 1.60.1.70425; see RAID_BUFF_SUBSECTIONS).
  const SETUP_SECTIONS = ['Consumables', 'Raid Buffs', 'Party Buffs', 'Offensive Debuffs', 'Defensive Debuffs', 'Professions'];
  const SETUP_SUBS = {
    'Consumables': ['Potion', 'Special', 'Flask', 'Weapon', 'Food', 'Attributes', 'Physical', 'Defensive', 'Spell', 'Misc', 'Engineering', 'Pet'],
    'Raid Buffs': ['Stats', 'Blessings', 'Attack Power', 'Totems', 'Crit', 'Resistances', 'Mana', 'Other'],
    'Party Buffs': ['Totems', 'Defense', 'Other'],
    'Offensive Debuffs': ['Sunder / Expose', 'CoR / FF', 'CoE', 'Other'],
    'Defensive Debuffs': ['Attack Power', 'Attack Speed', 'Chance to Hit', 'Other'],
    'Professions': [''],
  };
  const CONSUME_SUB = [
    [/^Default Potion|Potion$/, 'Potion'], [/Conjured|Rune|Thistle/, 'Special'], [/^Flask/, 'Flask'], [/Imbue|Weapon/, 'Weapon'],
    [/^Food/, 'Food'], [/^(Agility|Strength|Intellect|Spirit|Stamina)|Scroll/, 'Attributes'],
    [/^(Attack Power|Hit|Force)/, 'Physical'], [/^(Health|Armor|Troll)/, 'Defensive'],
    [/^(Spell Power|Fire Power|Frost Power|Shadow Power|Nature Power|Holy Power|Arcane Power|Healing|Mana Regen|Mp5)/, 'Spell'],
    [/Explosive|Sapper|Engineering/, 'Engineering'], [/^Pet/, 'Pet'],
  ];
  const BUFF_SUB = [
    [/^(Gift Of The Wild|Mark Of The Wild|Power Word Fortitude|Prayer Of Fortitude|Arcane Brilliance|Arcane Intellect|Divine Spirit|Prayer Of Spirit)/, 'Raid Buffs', 'Stats'],
    [/^Blessing Of/, 'Raid Buffs', 'Blessings'], [/^Innervate/, 'Raid Buffs', 'Mana'], [/^(Power Infusion|Thorns)/, 'Raid Buffs', 'Other'],
    [/^(Battle Shout|Trueshot Aura)/, 'Raid Buffs', 'Attack Power'], [/^(Mana Spring Totem|Stoneskin Totem)/, 'Party Buffs', 'Totems'],
    [/Protection|Resistance/, 'Raid Buffs', 'Resistances'], [/Totem/, 'Raid Buffs', 'Totems'],
    [/^(Leader Of The Pack|Moonkin Aura)/, 'Raid Buffs', 'Crit'], [/^(Devotion Aura|Retribution Aura)/, 'Party Buffs', 'Defense'],
  ];
  const DEBUFF_SUB = [
    [/^(Sunder Armor|Expose Armor)/, 'Offensive Debuffs', 'Sunder / Expose'], [/^(Curse Of Recklessness|Faerie Fire)/, 'Offensive Debuffs', 'CoR / FF'],
    [/^Curse Of Elements/, 'Offensive Debuffs', 'CoE'],
    [/^(Demoralizing Roar|Demoralizing Shout)/, 'Defensive Debuffs', 'Attack Power'], [/^Thunder Clap/, 'Defensive Debuffs', 'Attack Speed'],
    [/^(Insect Swarm|Scorpid Sting)/, 'Defensive Debuffs', 'Chance to Hit'], [/^(Curse Of Weakness|Judgement Of Light)/, 'Defensive Debuffs', 'Other'],
  ];
  const setupPlace = (s) => {
    const g = s.group || s.category;
    if (g === 'Consumables') {
      const key = s.item.split(':')[0];
      const hit = CONSUME_SUB.find(([re]) => re.test(key));
      return ['Consumables', hit ? hit[1] : 'Misc'];
    }
    if (g === 'Professions') return ['Professions', ''];
    if (g === 'Boss debuffs') {
      const hit = DEBUFF_SUB.find(([re]) => re.test(s.item));
      return hit ? [hit[1], hit[2]] : ['Offensive Debuffs', 'Other'];
    }
    const hit = BUFF_SUB.find(([re]) => re.test(s.item));
    return hit ? [hit[1], hit[2]] : [g === 'Self buffs' ? 'Raid Buffs' : 'Party Buffs', 'Other'];
  };
  const drawSetup = (b, D = DPS_DS) => {
    const host = $(D.el + 'setup');
    const bossEl = $(D.el + 'boss');
    if (bossEl) bossEl.replaceChildren(el('b', { text: 'Boss: ' }), mark(el('span', { text: b.bossText || 'Level 63 boss' }), 'builds', 'bossText', 'id=' + enc(b.id)), isEnc(b) ? ' (advantaged)' : '');
    if (!specWait(host, [D.setup], b)) return;
    const rows = rowsOf(D.setup).filter((s) => s.build === b.id).map((s) => ({ s, p: setupPlace(s) }));
    const sections = d3.groups(rows, (x) => x.p[0]).sort((p, q) => SETUP_SECTIONS.indexOf(p[0]) - SETUP_SECTIONS.indexOf(q[0]));
    const pick = (s) => {
      const off = s.active === false;
      const r = ttRow('setup:' + s.item);
      // Forever took out every talent that improved a raid buff or debuff (Improved Blessing of Might,
      // Improved Mark of the Wild, ...), and the sim treats an improved one as regular, so no 'Imp' tag.
      const name = String(r?.title || s.item.split(': ').pop()).replace(/ \(improved\)/i, '').replace(/ (Of|The) /g, (m) => m.toLowerCase());
      // The icon only, like the sim's settings page. The name is in its tooltip. A hand (MH or OH) or a level goes in a
      // label at its bottom, like the stat labels of the sim's elixirs.
      const label = s.hand || (s.level && s.level !== 'Improved' ? s.level : null);
      return tt(el('button', { class: 'fv-pick' + (off ? ' off' : ''), 'aria-label': off ? name + ' (no effect)' : name },
        s.icon ? iconImg(s.icon, 'fv-ico') : el('span', { class: 'fv-ico fv-noico', text: name.slice(0, 2) }),
        label ? el('span', { class: 'lb', text: label }) : null), 'su:' + s.item);
    };
    // Each section looks like its card on the sim's settings page: a gold small caps title, then its groups side by
    // side, each with a muted label over its icons. Every icon is a bag slot like the sim's picks. One that's on but
    // does nothing is gray, like an unpicked one.
    host.replaceChildren(...sections.map(([sec, xs]) => {
      const order = SETUP_SUBS[sec] || [];
      const subs = d3.groups(xs, (x) => x.p[1]).sort((p, q) => order.indexOf(p[0]) - order.indexOf(q[0]));
      const on = xs.filter((x) => x.s.active !== false).length;
      return el('section', { class: 'content-block fv-sgrp' + (sec === 'Consumables' ? ' wide' : '') },
        el('div', { class: 'content-block-header' }, el('h6', { class: 'content-block-title', text: sec }),
          on < xs.length ? el('small', { class: 'fv-sgrp-n', text: `${on} of ${xs.length} active` }) : null),
        el('div', { class: 'fv-ssubs' }, ...subs.map(([sub, ys]) => el('div', { class: 'fv-ssub' },
          sub ? el('div', { class: 'sh', text: sub }) : null,
          el('div', { class: 'fv-picks' }, ...ys.sort((p, q) => (p.s.active === false) - (q.s.active === false) || (p.s.slotOrder || 0) - (q.s.slotOrder || 0)).map((y) => pick(y.s)))))));
    }));
    host.classList.toggle('hide-off', !!st.setupHide);
    $(D.el + 'setup-hide').setAttribute('aria-pressed', String(!!st.setupHide));
  };

  const drawTables = (b) => {
    for (const [fn, h] of [[drawGear, '#sp-gear'], [drawStats, '#sp-stats'], [drawSetup, '#sp-setup'], [drawRotation, '#sp-rotation']]) {
      try { fn(b); } catch (err) { console.error(err); fail($(h)); $(h).dataset.build = b.id; }
    }
  };

  // ---------- sample fights ----------
  // The fight itself shows in the sim UI's events view (events.ts). These read the compact timeline datasets, which
  // the aura bars and the rotation table still use.
  const tlParse = (v, dflt) => { if (typeof v !== 'string') return v ?? dflt; try { return JSON.parse(v); } catch { return dflt; } };
  const tlCache = { rows: null, id: null, list: null };
  // the sample fights of one preset (typical, unlucky, lucky), parsed once per dataset load
  const tlSamples = (b) => {
    const src = 'timeline_' + b.class.toLowerCase();
    const rows = rowsOf(src);
    if (!rows) return null;
    if (tlCache.rows !== rows || tlCache.id !== b.id) {
      const samples = rows.filter((s) => s.build === b.id).map((s) => ({
        ...s, pct: +s.pct, seed: +s.seed, dps: +s.dps, dur: +s.dur,
        casts: tlParse(s.casts, []), auras: tlParse(s.auras, []),
      }));
      const ord = [samples.find((s) => s.pct === 50), samples.find((s) => s.pct === 10), samples.find((s) => s.pct === 90)].filter(Boolean);
      for (const s of ord) s.t0 = Math.min(0, d3.min(s.casts, (c) => c[0]) ?? 0, d3.min(s.auras, (a) => a[2]) ?? 0) - (d3.min(s.casts, (c) => c[0]) < 0 ? 0.6 : 0.5);
      Object.assign(tlCache, { rows, id: b.id, list: ord });
    }
    return { src, list: tlCache.list };
  };
  const nameColor = (k) => { const n = nameRow(k); return n && n.color ? n.color : null; };
  const fmtT = (t) => `${t < 0 ? '−' : ''}${Math.abs(t).toFixed(1)}s`;

  // The events view of the preset's sample fights. Its Typical, Unlucky and Lucky iterations are st.sample 0, 1 and
  // 2, and the aura bars follow the one picked there.
  const drawEvents = (b) => {
    const T = statusOf('timeline_' + b.class.toLowerCase()) === 'ok' ? tlSamples(b) : null;
    const s = T && T.list.length ? T.list[Math.min(st.sample || 0, T.list.length - 1)] : null;
    $('#sp-time-note').textContent = s
      ? `${s.label}: ${f1(s.dps)} DPS over ${f1(s.dur)}s.`
      : '';
    events.show(b.id, st.sample || 0);
  };
  events.onSampleChange((sample) => {
    if (st.sample === sample) return;
    st.sample = sample; persist();
    const b = visB().find((x) => x.id === st.build);
    if (b) { drawEvents(b); drawAuras(b); }
  });

  // ---------- compare ----------
  // A side is a preset, or one of its race and setup variants from the Races tab. A variant only has its
  // mean DPS, because we sim the spread, fight lengths, stat weights and damage sources for the preset's own
  // race only.
  const CMP_SETUPS = [['baseline', 'Normal setup'], ['beast', 'Beast target'], ['elemental', 'Elemental target'], ['humanoid', 'Humanoid target']];
  const cmpSide = (k, b, rv) => {
    const mine = rv ? rv.filter((r) => r.build === b.id) : [];
    let race = st[k + 'r'] || b.race, v = st[k + 'v'] || 'baseline';
    if (!mine.some((r) => r.race === race)) race = b.race;
    const row = (vv) => mine.find((r) => r.race === race && r.variant === vv);
    // The racial weapon setup only exists for races with a weapon racial the preset can use. A setup can also
    // go missing from the data, like the Undead target that the generic boss replaced.
    if (!rv || !row(v) || !CMP_SETUPS.some((o) => o[0] === v) || (v === 'weapon' && !row('weapon')?.simmed)) v = 'baseline';
    const tag = [race !== b.race ? race : null, v !== 'baseline' ? CMP_SETUPS.find((o) => o[0] === v)[1].toLowerCase() : null].filter(Boolean).join(' · ');
    return { k, b, race, v, row: row(v), mine, full: race === b.race && v === 'baseline', name: tag ? `${b.build} · ${tag}` : b.build };
  };
  // Two classes take their class colors. Two presets of one class take a brighter and a darker shade of it.
  //
  // The darker shade stays at 52% lightness or more, so the shaman's blue (already fairly dark) stays readable
  // on the dark page. The brighter shade sits a fixed step above it, so the priest's white still gets a gray
  // to pair with.
  const cmpColors = (A, B) => {
    if (A.class !== B.class) return [ccol(A.class), ccol(B.class)];
    const c = ccol(A.class), dark = 'max(0.52, l - 0.2)';
    return [`oklch(from ${c} min(0.97, ${dark} + 0.3) c h)`, `oklch(from ${c} ${dark} c h)`];
  };
  const fillCmpVariants = (s) => {
    const lk = s.k.toLowerCase();
    const base = s.mine.filter((r) => r.variant === 'baseline').sort((p, q) => q.dps - p.dps);
    const races = base.length ? base : [{ race: s.b.race, raceIcon: s.b.raceIcon }];
    iconSelect($(`#cmp-${lk}r`), races.map((r) => ({ value: r.race, text: r.race + (r.race === s.b.race ? ' (preset)' : ''), icon: () => raceIco(r.raceIcon), end: r.dps ? f1(r.dps) : '' })), s.race,
      (v) => { st[s.k + 'r'] = v; persist(); render(); });
    iconSelect($(`#cmp-${lk}v`), CMP_SETUPS.map(([v, lbl]) => {
      const r = s.mine.find((x) => x.race === s.race && x.variant === v);
      const off = !s.mine.length || (v === 'weapon' && !r?.simmed) || (v !== 'baseline' && !r);
      return { value: v, text: off && r?.note ? `${lbl} (${r.note})` : lbl, end: r && !off ? f1(r.dps) : '', disabled: off && v !== 'baseline' };
    }), s.v, (v) => { st[s.k + 'v'] = v; persist(); render(); });
  };
  // The preset picker groups the presets by class, best first, like the page's other preset pickers.
  const cmpPresetPicker = (k, builds) => {
    const items = CLASSES.flatMap((c) => {
      const bs = builds.filter((b) => b.class === c).sort((a, b) => b.dps - a.dps);
      return bs.length ? [{ header: c, color: ccol(c) }, ...bs.map((b) => ({ value: b.id, text: b.build, label: b.label, icon: () => specIco(b, ''), end: f1(b.dps) }))] : [];
    });
    // A new preset starts on its own race and setup.
    iconSelect($(`#cmp-${k.toLowerCase()}`), items, st[k], (v) => { st[k] = v; st[k + 'r'] = null; st[k + 'v'] = null; persist(); render(); }, (it) => `${it.label} · ${it.end}`);
  };
  const drawCompare = () => {
    if (statusOf('builds') !== 'ok') return;
    const builds = visB();
    const ord = buildOrder(builds);
    if (!st.A || !builds.find((b) => b.id === st.A)) st.A = ord[0].id;
    if (!st.B || !builds.find((b) => b.id === st.B)) st.B = [...builds].sort((a, b) => b.dps - a.dps).find((b) => b.id !== st.A).id;
    cmpPresetPicker('A', builds); cmpPresetPicker('B', builds);
    const A = builds.find((b) => b.id === st.A), B = builds.find((b) => b.id === st.B);
    const rv = rowsOf('race_variants');
    const sA = cmpSide('A', A, rv), sB = cmpSide('B', B, rv);
    fillCmpVariants(sA); fillCmpVariants(sB);
    const [ca, cb] = cmpColors(A, B);
    const colOf = (s) => (s.k === 'A' ? ca : cb);
    // Every widget on the tab marks the two sides with the same lettered badge, A and B, in their chart colors.
    const abBadge = (k) => el('span', { class: 'fv-ab', style: `--ab:${k === 'A' ? ca : cb}`, text: k });
    $('#cmp-dot-a').style.setProperty('--ab', ca); $('#cmp-dot-b').style.setProperty('--ab', cb);
    $('#cmp-ha').replaceChildren(el('span', { class: 'fv-ab-head' }, abBadge('A'), specIco(A, '') || '', sA.name));
    $('#cmp-hb').replaceChildren(el('span', { class: 'fv-ab-head' }, abBadge('B'), specIco(B, '') || '', sB.name));
    $('#cmp-hd').replaceChildren(el('span', { class: 'fv-ab-head' }, abBadge('B'), 'vs', abBadge('A')));

    // With a variant on either side, both sides read their mean DPS from the race sims, so they share one setup.
    const anyVar = !sA.full || !sB.full;
    const W = (s) => `build=${enc(s.b.id)}&race=${enc(s.race)}&variant=${s.v}`;
    const pr = asmOn ? Object.fromEntries(['dps', 'p10', 'p50', 'p90', 'stdev', 'dps120', 'dps300'].map((k) => [k, +A[k] ? Math.round((B[k] / A[k] - 1) * 1000) / 10 : null]))
      : (rowsOf('pairs') || []).find((p) => p.a === A.id && p.b === B.id);
    const pct = (a, b) => (a ? Math.round((b / a - 1) * 10000) / 100 : null);
    const diffTd = (v, f, src) => (v == null ? el('td', { class: 'n', text: '' }) : el('td', { class: 'n' + (Math.abs(v) < 0.05 ? '' : v > 0 ? ' pos' : ' neg') }, src ? mark(el('span', { text: sgn(v, f) }), ...src) : el('span', { text: sgn(v, f) }), '%'));
    const NA = '–';
    const valTd = (s, k, f) => {
      if (k === 'dps' && anyVar) return s.row ? mark(el('td', { class: 'n', text: f1(s.row.dps) }), 'race_variants', 'dps', W(s)) : el('td', { class: 'n', text: NA });
      if (k === 'se') return anyVar && s.row ? mark(el('td', { class: 'n', text: `± ${f2(s.row.se)}` }), 'race_variants', 'se', W(s)) : mark(el('td', { class: 'n', text: `± ${f2(s.b.se)}` }), 'builds', 'se', 'id=' + enc(s.b.id));
      if (k === 'race') return el('td', { class: 'n', text: s.race });
      if (k === 'rank' && s.full) return mark(el('td', { class: 'n', text: String(rankOf(s.b, builds)) }), 'builds', st.enc ? 'rankAll' : 'rank', 'id=' + enc(s.b.id));
      if (k === 'bossType') return mark(el('td', { class: 'n', text: s.b.bossType || 'Generic boss' }), 'builds', 'bossType', 'id=' + enc(s.b.id));
      if (k === 'setup') return el('td', { class: 'n', text: CMP_SETUPS.find((o) => o[0] === s.v)[1] });
      if (k === 'raceRank') return s.row ? mark(el('td', { class: 'n', text: `${s.row.rank} of ${s.row.of}` }), 'race_variants', 'rank', W(s)) : el('td', { class: 'n', text: NA });
      if (k === 'bestRace') { const top = s.mine.find((r) => r.variant === s.v && r.rank === 1); return el('td', { class: 'n', text: top ? top.race : s.b.bestRace }); }
      if (!s.full) return el('td', { class: 'n', text: NA });
      return mark(el('td', { class: 'n', text: f(s.b[k]) }), 'builds', k, 'id=' + enc(s.b.id));
    };
    // B against A on the mean, the 10th and the 90th percentile: within the sim's luck it's muted, with a ≈ that says so.
    const figs = (k) => (k === 'dps' && anyVar ? (sA.row && sB.row ? [[sA.row.dps, sA.row.se], [sB.row.dps, sB.row.se]] : null)
      : anyVar ? null : k === 'dps' ? [[A.dps, A.se], [B.dps, B.se]] : k === 'p10' || k === 'p90' ? [[A[k], PCT_SE * A.se], [B[k], PCT_SE * B.se]] : null);
    const tieTd = (td, k) => {
      const fg = figs(k);
      if (!fg || !isTie(fg[1][0], fg[1][1], fg[0][0], fg[0][1])) return td;
      const text = tieText(`A${k === 'dps' ? '' : `'s ${k === 'p10' ? '10th' : '90th'} percentile`}`, fg[1][0], fg[1][1], fg[0][0], fg[0][1]);
      td.className = 'n fv-cmp-tied';
      td.title = text;
      td.prepend(tieMark(text, false), ' ');
      return td;
    };
    const diffOf = (k) => tieTd(diffOf0(k), k);
    const diffOf0 = (k) => {
      if (k === 'dps' && anyVar) return diffTd(sA.row && sB.row ? pct(sA.row.dps, sB.row.dps) : null, f2);
      if (anyVar || !pr || pr[k] == null) return diffTd(null);
      const td = diffTd(pr[k], f1, ['pairs', k, `a=${enc(A.id)}&b=${enc(B.id)}`]);
      // A wider spread is neither good nor bad, so it gets no color.
      if (k === 'stdev') td.className = 'n';
      return td;
    };
    const rows = [['Mean DPS', 'dps', f1], ['Error', 'se', f2], ['Median', 'p50', f1], ['Unlucky (10th)', 'p10', f1], ['Lucky (90th)', 'p90', f1], ['Std dev', 'stdev', f1], ['120s fight', 'dps120', f1], ['300s fight', 'dps300', f1], ['Race', 'race', String],
      ...(anyVar ? [['Setup', 'setup', String]] : []), ...(rv ? [['Race rank', 'raceRank', String]] : []), ['Best race', 'bestRace', String], ['Boss', 'bossType', String], ['Rank', 'rank', String]];
    $('#cmp-table tbody').replaceChildren(...rows.map(([lbl, k, f]) => el('tr', {}, el('td', { text: lbl }), valTd(sA, k, f), valTd(sB, k, f), diffOf(k))));

    // The charts and the side by side cards show the sides that were simmed in full.
    const full = [sA, sB].filter((s) => s.full), part = [sA, sB].filter((s) => !s.full);
    const gap = $('#cmp-gap');
    gap.replaceChildren(...(part.length ? [`Only mean DPS is known for ${part.map((s) => `${s.k} (${s.name})`).join(' and ')}. `, full.length ? `The charts below show ${full[0].k} only.` : "Charts need a preset on its own race and normal setup."] : []));
    for (const id of ['#cmp-dist-card', '#cmp-len-card', '#cmp-w-card', '#cmp-abil-card']) $(id).hidden = !full.length;
    const hd = $('#cmp-dist');
    if (full.length && waitOr(hd, ['hist'])) {
      const h = rowsOf('hist');
      drawHist(hd, full.map((s) => ({ name: `${s.k} · ${s.name}`, color: colOf(s), op: 0.6, bins: binsFor(h, s.b.id) })), { marks: full.map((s) => ({ v: s.b.dps, label: s.k })) });
    }
    const hl = $('#cmp-len');
    if (full.length && waitOr(hl, ['lengths'])) {
      const l = rowsOf('lengths');
      const ser = (s) => ({ name: `${s.k} · ${s.name}`, short: s.k, color: colOf(s), dots: true, pts: l.filter((r) => r.build === s.b.id).sort((p, q) => p.secs - q.secs).map((p) => ({ s: p.secs, v: p.dps })) });
      drawLenChart(hl, full.map(ser), { endLabels: true, h: 220 });
    }
    const hw = $('#cmp-w');
    if (full.length && waitOr(hw, ['weights'])) {
      const wr = rowsOf('weights');
      hw.replaceChildren(...full.map((s) => {
        const rs = wr.filter((w) => w.build === s.b.id && w.stat !== 'MeleeHitDown');
        const v = (w) => (w.unit === '1%' ? w.ratingWorth : w.worth);
        rs.sort((x, y) => v(y) - v(x));
        const max = d3.max(rs, (w) => Math.abs(v(w))) || 1;
        return el('div', { style: 'display:grid;gap:0.4rem;min-width:0;align-content:start' }, el('span', { class: 'fv-ab-head' }, abBadge(s.k), s.b.label),
          el('div', { class: 'fv-sbar', 'data-tt-b': s.b.id }, ...rs.flatMap((w) => [tt(el('span', { class: 'nm', text: w.unit === '1%' ? w.label.replace(' (1%)', ' rating') : w.label }), 'w:' + w.stat),
            tt(el('span', { class: 'vl' }, mark(el('span', { text: f2(v(w)) }), 'weights', w.unit === '1%' ? 'ratingWorth' : 'worth', `build=${enc(s.b.id)}&stat=${enc(w.stat)}`), ' ' + w.primaryAbbr), 'w:' + w.stat),
            tt(el('span', { class: 'tr' }, el('span', { style: `width:${Math.max(0, 100 * v(w) / max)}%;background:${colOf(s)}` })), 'w:' + w.stat)])));
      }));
    }
    const ha = $('#cmp-abil');
    if (full.length && waitOr(ha, ['abilities'])) {
      const ab = rowsOf('abilities');
      ha.replaceChildren(...full.map((s) => {
        const rows2 = ab.filter((a) => a.build === s.b.id && a.dps > 0).slice(0, 10);
        const max = d3.max(rows2, (a) => a.share) || 1;
        return el('div', { style: 'display:grid;gap:0.4rem;min-width:0;align-content:start' }, el('span', { class: 'fv-ab-head' }, abBadge(s.k), s.b.label),
          el('div', { class: 'fv-sbar', 'data-tt-b': s.b.id }, ...rows2.flatMap((a) => [tt(el('span', { class: 'nm', text: a.ability }), 'k:' + a.key), tt(el('span', { class: 'vl' }, mark(el('span', { text: f1(a.share) }), 'abilities', 'share', `build=${enc(s.b.id)}&key=${enc(a.key)}`), '%'), 'k:' + a.key), tt(el('span', { class: 'tr' }, el('span', { style: `width:${100 * a.share / max}%;background:${colOf(s)}` })), 'k:' + a.key)])));
      }));
    }
  };
  // ---------- method ----------
  const drawMethod = () => {
    const gh = $('#method-gear');
    if (statusOf('notes') === 'ok') gh.replaceChildren(...rowsOf('notes').filter((n) => n.build === '_round' && n.kind === 'gear').sort((a, b) => a.order - b.order).map((n) => mark(el('li', { text: n.text }), 'notes', 'text', `build=_round&kind=gear&order=${n.order}`)));
    const host = $('#method-caveats');
    if (!waitOr(host, ['notes', 'builds'])) return;
    const builds = new Map(visB().map((b) => [b.id, b]));
    const cav = rowsOf('notes').filter((n) => n.kind === 'caveats' && builds.has(n.build));
    const byClass = d3.groups(cav, (n) => builds.get(n.build).class).sort((a, b) => CLASSES.indexOf(a[0]) - CLASSES.indexOf(b[0]));
    host.replaceChildren(...byClass.map(([cls, ns]) => {
      const groups = cavGroups(cls, ns, builds);
      return el('details', { class: 'fv-cav-cls' }, el('summary', {}, el('span', { class: 'fv-cav-cls-name' }, el('span', { class: 'fv-dot', style: `background:${ccol(cls)}` }),
        `${cls} (${new Set(ns.map((n) => n.text)).size})`)), groups);
    }));
  };
  // A caveat that starts with "Assumed:", "Open:", "Left out:" or "Unverified:" shows that word as a tag.
  const CAV_TAG = /^(Assumed|Open|Left out|Unverified):\s*/;
  const cavItem = (t) => {
    const m = t.match(CAV_TAG), rest = m ? t.slice(m[0].length) : t, txt = rest.charAt(0).toUpperCase() + rest.slice(1);
    return el('li', { class: 'fv-cav' }, m ? el('span', { class: 'fv-cav-tag', text: m[1] }) : null, /[.!?)]$/.test(txt) ? txt : txt + '.');
  };
  // One class's caveats (ns), grouped by the presets they apply to: a caveat a few presets share is one group with all
  // their names. Returns the groups and how many presets the class has here.
  const cavSets = (cls, ns, builds) => {
    const seen = new Map();
    for (const n of ns) { if (!seen.has(n.text)) seen.set(n.text, []); seen.get(n.text).push(n.build); }
    const all = [...builds.values()].filter((b) => b.class === cls).length;
    const groups = d3.groups([...seen], ([, ids]) => ids.join('|')).map(([, items]) => ({ ids: items[0][1], texts: items.map(([t]) => t) }));
    return { groups, all };
  };
  // Method: every class's caveats, each group a small panel under its presets' names. The ones every preset of the class
  // shares come first, then each preset's own, in the ranking's order.
  const cavGroups = (cls, ns, builds) => {
    const order = new Map([...builds.keys()].map((id, k) => [id, k]));
    const { groups, all } = cavSets(cls, ns, builds);
    groups.sort((p, q) => (q.ids.length === all) - (p.ids.length === all) || order.get(p.ids[0]) - order.get(q.ids[0]));
    const head = (ids) => el('h4', { class: 'fv-cav-preset' }, ...(ids.length === all && all > 1 ? [`All ${cls} presets`]
      : ids.flatMap((id, k) => [k ? ', ' : null, specIco(builds.get(id), ''), ' ', builds.get(id).build])));
    return el('div', { class: 'fv-cav-groups' }, ...groups.map((g) => el('section', { class: 'fv-cav-group' }, head(g.ids), el('ul', { class: 'fv-cav-list' }, ...g.texts.map(cavItem)))));
  };
  // A preset's page: one plain list, the card's own, with no panels and no name of the preset it's already on. Its own
  // caveats first, then the ones it shares, under a small note naming who else they cover. null when there are none.
  const cavFlat = (b, ns, builds) => {
    const { groups, all } = cavSets(b.class, ns, builds);
    const mine = groups.filter((g) => g.ids.includes(b.id)).sort((p, q) => p.ids.length - q.ids.length);
    if (!mine.length) return null;
    const others = (ids) => (ids.length === all ? [`every ${b.class} preset`]
      : ids.filter((id) => id !== b.id).flatMap((id, k) => [k ? ', ' : null, specIco(builds.get(id), ''), ' ', builds.get(id).build]));
    return el('div', { class: 'fv-cav-flat' }, ...mine.flatMap((g) => [
      g.ids.length > 1 ? el('h4', { class: 'fv-cav-shared' }, 'Shared with ', ...others(g.ids)) : null,
      el('ul', { class: 'fv-cav-list' }, ...g.texts.map(cavItem))]));
  };

  // ---------- static placeholders (headline figures, method text) ----------
  const fillStatic = () => {
    document.querySelectorAll('.dps-report-sim-ui [data-source][data-field][data-row]').forEach((n) => {
      const src = n.getAttribute('data-source');
      const r = dash.data(src);
      if (r.status !== 'ok') {
        if (r.status !== 'loading') n.classList.remove('dash-skeleton');
        return;
      }
      const row = r.data[+n.getAttribute('data-row')];
      const v = row ? row[n.getAttribute('data-field')] : null;
      n.textContent = v == null ? '—' : typeof v === 'number' ? (Number.isInteger(v) ? String(v) : f1(v)) : String(v);
      n.classList.remove('dash-skeleton');
    });
  };

  // ---------- assumptions panel ----------
  // the picks live in st, this browser's saved view
  const SEG_NAME = { low: 'Low', mid: 'Mid', expected: 'Expected', high: 'High', higher: 'Higher' };
  const asmPick = (a, id) => {
    st.asm = { ...(st.asm || {}) };
    if (id === a.defaultSetting) delete st.asm[a.key]; else st.asm[a.key] = id;
    persist(); hideTip(); render();
  };
  $('#asm-reset').addEventListener('click', (e) => { e.stopPropagation(); st.asm = {}; persist(); hideTip(); render(); });
  const bName = (id) => (rowsOf('builds') || []).find((b) => b.id === id)?.build || id;
  // Effects are each setting's change against the presets' own setting at the main length, from `sens`. A signed number takes
  // the ok or bad colour; a range over several presets runs from the smaller change to the larger, with a % on both ends
  // ("+3.9% to +4.2%") and a word unit only at the end ("+19 to +26 DPS").
  const SPEC_SHORT = { Retribution: 'Ret', Enhancement: 'Enh', Elemental: 'Ele', 'Beast Mastery': 'BM', Marksmanship: 'MM', Assassination: 'Assassin', Destruction: 'Destro', Demonology: 'Demo' };
  const asmSigned = (v, f, unit, eps) => el('span', { class: 'fv-asm-d' + (Math.abs(v) < eps ? '' : v > 0 ? ' pos' : ' neg'), text: (Math.abs(v) < eps ? '' : v > 0 ? '+' : '−') + f(Math.abs(v)) + unit });
  const asmRange = (xs, f = f1, unit = '%', eps = 0.05) => {
    if (!xs.length) return null;
    const lo = d3.min(xs), hi = d3.max(xs);
    if (hi - lo < eps || (Math.sign(lo) === Math.sign(hi) && f(Math.abs(lo)) === f(Math.abs(hi)))) return el('span', { class: 'fv-asm-eff' }, asmSigned((lo + hi) / 2, f, unit, eps));
    const [p, q] = lo >= 0 ? [lo, hi] : hi <= 0 ? [hi, lo] : [lo, hi];
    return el('span', { class: 'fv-asm-eff' }, asmSigned(p, f, unit.startsWith(' ') ? '' : unit, eps), el('span', { class: 'fv-asm-to', text: ' to ' }), asmSigned(q, f, unit, eps));
  };
  const asmPcts = (a, sid, ids) => arr(a.sens).filter((x) => x.setting === sid && (!ids || ids.includes(x.build))).map((x) => +x.pct);
  // how much an assumption can move a preset at the main length, for the order within a class and the size badge
  const asmImpact = (a) => (a.status === 'live' ? d3.max(arr(a.sens), (x) => Math.abs(+x.pct)) || 0 : -1);
  const asmSize = (v) => (v >= 4 ? ['big', 'Big'] : v >= 1.5 ? ['med', 'Medium'] : v >= 0.05 ? ['small', 'Small'] : ['none', 'No effect']);
  // Related assumptions (a.group) stay together: groups by their biggest row's impact, then where the group starts
  // in assumptions_def.py, and the rows of a group in their order there.
  const asmSort = (as) => {
    const gi = d3.rollup(as, (g) => d3.max(g, asmImpact), (a) => a.group || a.key);
    const go = d3.rollup(as, (g) => d3.min(g, (a) => a.order), (a) => a.group || a.key);
    const g = (a) => a.group || a.key;
    return [...as].sort((p, q) => gi.get(g(q)) - gi.get(g(p)) || go.get(g(p)) - go.get(g(q)) || p.order - q.order);
  };
  // The presets an assumption touches, by spec. A spec covers all its presets, the vs Undead / Humanoid / Dragonkin
  // copies included, so the page names the spec only.
  const asmSpecs = (a) => {
    const byId = new Map((rowsOf('builds') || []).map((b) => [b.id, b])), groups = new Map();
    for (const id of arr(a.builds)) {
      const b = byId.get(id);
      if (!b) continue;
      const k = `${b.class}|${b.spec}`;
      if (!groups.has(k)) groups.set(k, { cls: b.class, spec: b.spec, icon: b.specIcon, ids: [], names: [] });
      const g = groups.get(k);
      g.ids.push(id);
      if (!b.encounter) g.names.push(b.build);
    }
    return [...groups.values()].map((g) => ({ ...g, n: g.names.length || g.ids.length, short: SPEC_SHORT[g.spec] || g.spec }));
  };
  // A one-value row: the only value considered, which the presets use, so there is nothing to compare or pick. Its
  // short line is the answer, so the row is only the question and More details on the left, and the answer on the right.
  const asmRef = (a) => arr(a.settings).length === 1;
  // "Probably a bug" (a.bug): what the game does now looks like a bug that a fix may take away. Shown next to the label
  // in the row, its tooltip and More details.
  const ASM_BUG = 'What the game does now looks like a bug, so a fix may change it.';
  const asmBug = (a) => (a.bug ? el('small', { class: 'fv-asm-bug', title: ASM_BUG, text: 'Probably a bug' }) : null);
  // The presets' setting is the default: what the ranking uses, and the expected value since the 2026-10-15 rulings.
  const asmMarks = (a, x) => [x.id === a.defaultSetting ? el('span', { class: 'def', text: ' · default' }) : null];
  // One table per assumption. Each cell answers "if the truth is this column, this row's spec changes by this much at
  // the main length, against what the ranking shows now": a column per setting, a row per spec, the % in the ok or bad colour
  // and the DPS under it. The presets' column is the zero point ("–") whichever column is picked, so the numbers never
  // shift. The column heads are the buttons that apply a setting.
  const asmCap = () => `DPS change at ${mainSecs()}s`;
  // A warning icon on a spec's changed cells when the assumption carries a note for its presets (warn), like a
  // rotation that wasn't retuned for the setting. The note shows on hover, or on a tap on a phone.
  const asmWarn = (a, ids) => {
    const t = ids.map((id) => a.warn?.[id]).find(Boolean);
    if (!t) return null;
    const ic = el('i', { class: 'fas fa-triangle-exclamation fv-asm-warn', role: 'img', 'aria-label': t });
    asmHover(ic, 'Use with care', () => [tipText(t)]);
    return ic;
  };
  const asmHead = (a, x, cur) => [
    el('b', { text: x.label }),
    x.id === a.defaultSetting ? el('small', { class: 'fv-asm-tag def', text: 'Default' }) : el('small', { class: 'fv-asm-tag', text: SEG_NAME[x.id] || x.id }),
    cur && x.id === cur && x.id !== a.defaultSetting ? el('small', { class: 'fv-asm-use now', text: 'in use' }) : null,
  ];
  const asmMatrix = (a, cur, onPick) => {
    const live = a.status === 'live' && arr(a.sens).length > 0, sets = arr(a.settings);
    const dpsOf = (sid, ids) => arr(a.sens).filter((x) => x.setting === sid && ids.includes(x.build)).map((x) => +x.dps);
    const zero = () => el('span', { class: 'fv-asm-zero', title: 'No change from the default', text: '–' });
    const col = (x) => [x.id === a.defaultSetting ? 'is-def' : '', x.id === cur ? 'is-cur' : ''].filter(Boolean).join(' ') || null;
    const head = el('tr', {}, el('th', { class: 'fv-asm-corner', scope: 'col' }, live ? 'Spec' : ''), ...sets.map((x) => {
      const bt = el('button', { class: 'fv-asm-col', 'data-setting': x.id, 'aria-pressed': String(x.id === cur),
        'aria-label': `${x.label} (${SEG_NAME[x.id] || x.id})${x.id === a.defaultSetting ? ', default' : ''}` }, ...asmHead(a, x, cur));
      if (!live) bt.disabled = true;
      bt.addEventListener('click', (e) => { e.stopPropagation(); onPick(x.id); });
      // A tap on the head picks the setting, so its tooltip is for the mouse only.
      if (x.rationale) asmHover(bt, x.label, () => asmSetTip(a, x), { tap: false });
      return el('th', { scope: 'col', class: col(x) }, bt);
    }));
    const body = live ? el('tbody', {}, ...asmSpecs(a).map((g) => el('tr', {},
      el('th', { scope: 'row', title: `${g.cls} · ${g.spec}` }, el('span', { class: 'fv-asm-tspec' }, ringed(g.icon, 'fv-ico ring', ccol(g.cls)), el('span', { text: g.short }))),
      ...sets.map((x) => (x.id === a.defaultSetting ? el('td', { class: col(x) }, zero())
        : el('td', { class: col(x) }, asmRange(asmPcts(a, x.id, g.ids)) || zero(), asmWarn(a, g.ids), el('small', {}, asmRange(dpsOf(x.id, g.ids), f0, ' DPS', 0.5)))))))) : null;
    return el('div', { class: 'fv-asm-mx' }, el('table', { class: 'fv-asm-tbl' }, el('thead', {}, head), body));
  };
  // Pointing at an assumption shows where it comes from, and its full description when the panel shows a short one.
  // Each setting explains itself on its column head, see asmSetTip.
  const asmTip = (a) => [
    a.short && a.description && a.description !== a.short ? tipText(a.description) : null,
    a.bug ? tipNote(ASM_BUG) : null,
    a.source ? tipNote(`Source: ${a.source}`) : null,
    a.status === 'pending' ? tipNote('Not simulated yet') : a.status === 'inert' ? tipNote('No longer applies') : null,
  ];
  // What a setting means, and why it's a candidate.
  const asmSetTip = (a, x) => [
    el('div', { class: 'fv-tip-set' }, el('span', { class: 'fv-tip-m', text: SEG_NAME[x.id] || '' }), ...asmMarks(a, x),
      el('small', { text: `${x.value && x.value !== x.label ? x.value + '. ' : ''}${x.rationale}` })),
  ];
  // Shows the tooltip under node, from node's left edge.
  const asmHover = (node, head, lines, opts = {}) => {
    node.setAttribute('data-tip', '1');
    hoverTip(node, (pinned) => {
      const card = node.closest('.fv-card'), cr = card.getBoundingClientRect(), nr = node.getBoundingClientRect();
      showTip(card, nr.left - cr.left, nr.bottom - cr.top + 4, head, lines(), { hl: node, below: true, pinned, act: opts.act });
    }, { tap: opts.tap !== false });
  };
  // Everything about an assumption the row leaves out, behind "More details": the full description, each setting's
  // value and reason (a one-value row's one setting only repeats its answer, so it has none), and the source.
  const asmMore = (a) => el('details', { class: 'fv-asm-more' }, el('summary', { text: 'More details' }),
    a.bug ? el('p', { class: 'fv-asm-bugline' }, asmBug(a), ` ${ASM_BUG}`) : null,
    a.description && a.description !== (a.short || a.description) ? el('p', { text: a.description }) : null,
    asmRef(a) ? null : el('div', { class: 'fv-asm-msets' }, ...arr(a.settings).map((x) => el('small', {}, el('b', { text: x.label }),
      ` (${x.id === a.defaultSetting ? 'default' : SEG_NAME[x.id] || x.id}): ${x.value && x.value !== x.label ? x.value + '. ' : ''}${x.rationale || ''}`))),
    a.source ? el('small', { class: 'fv-asm-src', text: `Source: ${a.source}` }) : null);
  // The assumptions by class, a fold each: the DPS panel's, and a Healing page's (one-value rows only). pre keeps a
  // mode's open classes apart in st.asmOpen (the DPS ones have none, as they always had).
  const asmGroups = (As, pre = '') => {
    const open = new Set(arr(st.asmOpen));
    return d3.groups(As, (a) => a.class).map(([cls, as]) => {
      const changed = as.filter((a) => st.asm?.[a.key]).length, top = d3.max(as, asmImpact);
      const d = el('details', { class: 'fv-asm-cls', 'data-cls': cls });
      d.open = open.has(pre + cls);
      d.addEventListener('toggle', () => { const o = new Set(arr(st.asmOpen)); if (d.open) o.add(pre + cls); else o.delete(pre + cls); st.asmOpen = [...o]; persist(); });
      d.append(el('summary', {}, cls === 'All' ? null : ringed('classicon_' + cls.toLowerCase(), 'fv-ico ring', ccol(cls)), cls === 'All' ? 'All classes' : cls,
        el('small', { text: `${as.length} assumption${as.length === 1 ? '' : 's'}${top > 0 ? ` · up to ${f1(top)}%` : ''}` }), changed ? el('span', { class: 'fv-asm-badge', text: `${changed} changed` }) : null));
      for (const a of asmSort(as)) {
        const cur = st.asm?.[a.key] || a.defaultSetting, ref = asmRef(a), live = a.status === 'live' && !ref, imp = asmImpact(a);
        const [sz, szText] = ref ? ['ref', ''] : asmSize(imp);
        const picked = cur !== a.defaultSetting;
        const hd = el('div', { class: 'fv-asm-hd' },
          el('div', { class: 'fv-asm-lbl' }, el('b', { text: a.label }), asmBug(a), live ? el('span', { class: `fv-asm-size ${sz}`, title: `Changes a preset's DPS by up to ${f1(imp)}% at ${mainSecs()}s`, text: szText }) : null),
          ref ? null : el('p', { class: 'fv-asm-short', text: a.short || a.description }));
        asmHover(hd, a.bug ? el('div', { class: 'fv-tip-title' }, el('b', { text: a.label }), asmBug(a)) : a.label, () => asmTip(a));
        d.append(el('div', { class: 'fv-asm-row' + (ref ? ' one' : ''), 'data-key': a.key, 'data-size': sz },
          el('div', { class: 'fv-asm-txt' }, hd, asmMore(a)),
          // A one-value row's answer is its short line, in the right column where the other rows show their table.
          ref ? el('div', { class: 'fv-asm-body' }, el('p', { class: 'fv-asm-answer', text: a.short || a.description }))
            : el('div', { class: 'fv-asm-body' },
            live ? el('p', { class: 'fv-asm-cap', text: picked ? `${asmCap()} vs the default` : asmCap() }) : null,
            asmMatrix(a, cur, (id) => asmPick(a, id)),
            !live ? el('p', { class: 'fv-asm-cap', text: a.status === 'pending' ? 'Not simulated yet.' : 'No longer applies.' }) : null)));
      }
      return d;
    });
  };
  const drawAsm = () => {
    const host = $('#asm-list'), custom = asmSel().length > 0;
    $('#asm-badge').hidden = !custom; $('#asm-reset').hidden = !custom;
    // Picks that were never simmed together on a preset are multiplied from the single settings: an estimate.
    const est = asmOn ? (rowsOf('builds') || []).filter((b) => !isVar(b) && (st.enc || !isEnc(b)) && asmEst(b.id)) : [];
    $('#asm-est').hidden = !est.length;
    $('#asm-est').replaceChildren(...(est.length ? [el('span', { class: 'fv-asm-badge est', text: 'Estimate' }),
      ` On ${est.length} preset${est.length === 1 ? '' : 's'}, your settings weren't simmed together, so their numbers are estimated from the single settings; not simmed.`] : []));
    if (!waitOr(host, ['assumptions', 'assumption_dps', 'builds'])) return;
    host.replaceChildren(...asmGroups(rowsOf('assumptions')));
  };
  // headline figures: the overview calc, or the same figures from the adjusted presets
  const asmOverview = () => {
    const ns = document.querySelectorAll('#fv [data-asm-f]');
    if (!ns.length) document.querySelectorAll('#fv [data-source="overview"]').forEach((n) => { n.dataset.asmF = n.getAttribute('data-field'); });
    const all = document.querySelectorAll('#fv [data-asm-f]');
    if (!asmOn) { all.forEach((n) => { n.setAttribute('data-source', 'overview'); n.setAttribute('data-field', n.dataset.asmF); n.setAttribute('data-row', '0'); }); return; }
    const s = (genB() || []).map(adjB).sort((p, q) => q.dps - p.dps);
    if (!s.length) return;
    const top = s[0], bot = s[s.length - 1];
    const v = { topLabel: top.label, topDps: f1(top.dps), bottomLabel: bot.label, bottomDps: f1(bot.dps), median: f1(d3.median(s, (b) => b.dps)), count: String(s.length),
      classes: String(new Set(s.map((b) => b.class)).size), spreadPct: f1((top.dps / bot.dps - 1) * 100) };
    all.forEach((n) => { for (const a of ['data-source', 'data-field', 'data-row']) n.removeAttribute(a); n.textContent = v[n.dataset.asmF] ?? '—'; n.classList.remove('dash-skeleton'); });
  };

  // ---------- changes ----------
  // The report's results before and after each update. changes lists the updates, newest first, each with its
  // change lines; changes_snap holds the results at the first update's start (genesis) and each update's end as only
  // the rows that changed. An update starts where the previous one ended. Snapshot rows are lists: builds
  // [dps, se, rank, rankAll, race, best race], meta [class, name, encounter, duty, base build], races [dps, se],
  // parts [dps, se, active], summary [times best, average gap, presets].
  const KIND_LABEL = { game: 'Game', sim: 'Sim fix', rotation: 'Rotation', gear: 'Gear', talents: 'Talents', consumes: 'Consumes', race: 'Race', method: 'Method' };
  const CH_SEC = ['builds', 'meta', 'races', 'parts', 'labels', 'summary'];
  const chDate = (d) => d3.utcFormat('%b %-d')(new Date(d + 'T00:00:00Z'));
  // within 0.05 a figure rounded to 0.1 didn't move: builds no change touches keep their numbers exactly
  const chSame = (d) => Math.abs(d) < 0.05;
  // the noise on a change between two runs, 2 standard errors of the difference (luckOf, the page's one tie rule)
  const chNoise = luckOf;
  let chCache = null;
  const chStates = () => {
    const snap = rowsOf('changes_snap'), ups = rowsOf('changes');
    if (!snap || !ups) return null;
    if (chCache && chCache.snap === snap && chCache.ups === ups) return chCache.map;
    const apply = (s, d) => Object.fromEntries(CH_SEC.map((k) => {
      const o = { ...s[k], ...(d[k] || {}) };
      for (const g of d.gone?.[k] || []) delete o[g];
      return [k, o];
    }));
    const map = new Map();
    let cur = snap.genesis;
    for (const u of [...ups].reverse()) { const end = apply(cur, snap.ends[u.id] || {}); map.set(u.id, { old: cur, new: end }); cur = end; }
    chCache = { snap, ups, map };
    return map;
  };
  const chUpdate = () => {
    const ups = rowsOf('changes') || [];
    return ups.find((u) => String(u.id) === String(st.chUp)) || ups[0];
  };
  const chMeta = (S, id) => S.new.meta[id] || S.old.meta[id] || [];
  const chIsVar = (m) => !!(m[2] || m[3] || m[4]);  // an encounter or duty preset, or another variant of a base build
  const chCur = (id) => (rowsOf('builds') || []).find((b) => b.id === id);
  const chIco = (id, cls) => { const b = chCur(id); return (b && specIco(b, '')) || el('span', { class: 'fv-dot', style: `background:${ccol(cls)}` }); };
  const chName = (S, id) => { const m = chMeta(S, id); return { cls: m[0] || '', name: m[1] || id, label: `${m[0] || ''} · ${m[1] || id}` }; };
  const raceEl = (r) => el('b', { class: 'fv-ch-race', text: r, style: `color:${fcol(r)}` });
  // the classes, presets and races a line names; a line that names none touches everything
  const chTouches = (ln, S, id) => {
    const m = chMeta(S, id), base = m[4] || id;
    const byB = arr(ln.builds).length ? arr(ln.builds).includes(id) || arr(ln.builds).includes(base) : null;
    const byC = arr(ln.classes).length ? arr(ln.classes).includes(m[0]) : null;
    if ((byB != null || byC != null) && !(byB || byC)) return false;
    // a line that names races touches a preset only when it is played as one of them, before or after
    if (arr(ln.races).length) return [S.old.builds[id]?.[4], S.new.builds[id]?.[4]].some((r) => arr(ln.races).includes(r));
    return true;
  };
  // A rank change is "about tied" when every preset it passed, or that passed it, is still within noise of it.
  const chRankTied = (S, id) => {
    const o = S.old.builds[id], n = S.new.builds[id];
    const swaps = Object.keys(S.new.builds).filter((y) => y !== id && S.old.builds[y] && !chIsVar(chMeta(S, y))
      && Math.sign(o[0] - S.old.builds[y][0]) !== Math.sign(n[0] - S.new.builds[y][0]));
    return swaps.length > 0 && swaps.every((y) => Math.abs(n[0] - S.new.builds[y][0]) < chNoise(n[1], S.new.builds[y][1]));
  };
  // A preset that changed race: what its old race gained, what the switch is worth on the new numbers, and what's
  // left, which is sampling (the main run has twice the fights of a race row).
  const chRaceSplit = (S, id) => {
    const o = S.old.builds[id], n = S.new.builds[id];
    if (!o || !n || o[4] === n[4]) return null;
    const a = S.old.races[`${id}|${o[4]}`], b = S.new.races[`${id}|${o[4]}`], c = S.new.races[`${id}|${n[4]}`];
    if (!a || !b || !c) return null;
    const d = n[0] - o[0], same = b[0] - a[0];
    if (chSame(same)) return { same: 0, sw: d, rest: 0 };
    return { same, sw: c[0] - b[0], rest: d - same - (c[0] - b[0]) };
  };
  const chBestTied = (S, id) => {
    const o = S.old.builds[id], n = S.new.builds[id];
    if (!o || !n || o[5] === n[5]) return false;
    const a = S.new.races[`${id}|${n[5]}`], b = S.new.races[`${id}|${o[5]}`];
    return !!(a && b && a[0] - b[0] < chNoise(a[1], b[1]));
  };
  // previews show the biggest moves, up or down
  const chBig = (a, b) => Math.abs(b.d) - Math.abs(a.d) || b.d - a.d;
  const chDeltaEl = (d, noise, pct) => {
    if (chSame(d)) return el('span', { class: 'fv-ch-d same', text: 'unchanged' });
    const quiet = noise != null && Math.abs(d) < noise;
    return el('span', { class: 'fv-ch-d ' + (d > 0 ? 'pos' : 'neg') + (quiet ? ' quiet' : ''), title: quiet ? 'Within noise, may be luck' : null },
      sgn(d), pct != null ? el('small', { text: ` ${sgn(pct, f1)}%` }) : null, noise != null ? el('small', { class: 'pm', text: ` ±${f1(noise)}` }) : null);
  };
  // A list of signed changes as bars from one zero line: the icon and name, with what it was and is under the name,
  // the change, then the bar to the right edge. Gains and losses share the scale; a change within its noise is muted. A long list shows
  // its first max rows. A row opens its tooltip (tip) or its preset (open).
  const chList = (rows, max = 6) => {
    const wrap = el('div', { class: 'fv-dl' });
    // Gains and losses together hang from a zero line between them; all one way, the bars start at the left edge.
    const lo = Math.min(0, d3.min(rows, (r) => r.d) ?? 0), hi = Math.max(0, d3.max(rows, (r) => r.d) ?? 0), mixed = lo < 0 && hi > 0;
    const span = (mixed ? hi - lo : Math.max(hi, -lo)) || 1, zero = mixed ? (100 * -lo) / span : 0;
    const row = (r) => {
      const quiet = r.noise != null && Math.abs(r.d) < r.noise, w = (100 * Math.abs(r.d)) / span;
      const act = r.tip || r.open;
      const n = el('div', { class: 'fv-dl-row' + (act ? ' clk' : ''), ...(act ? { role: 'button', tabindex: '0', 'data-tip': '1' } : {}) },
        el('span', { class: 'nm' }, r.icon || null, el('span', { class: 'tx' }, el('b', { text: r.name }), el('small', { text: [r.vals, r.tag].filter(Boolean).join(' · ') }))),
        el('span', { class: 'vl' }, el('span', { class: 'fv-ch-d ' + (chSame(r.d) ? 'same' : r.d > 0 ? 'pos' : 'neg') + (quiet ? ' quiet' : ''), text: chSame(r.d) ? '±0' : sgn(r.d), title: quiet ? 'Within noise, may be luck' : null }),
          r.pct != null ? el('small', { text: chPct(r.pct) }) : null),
        el('span', { class: 'tr', 'aria-hidden': 'true' }, el('i', { class: 'z', style: `left:${zero}%` }),
          el('span', { class: 'bar ' + (r.d >= 0 ? 'pos' : 'neg') + (quiet ? ' quiet' : ''), style: `left:${r.d >= 0 || !mixed ? zero : zero - w}%;width:${Math.max(w, 0.8)}%` })));
      if (r.tip) n.addEventListener('click', (e) => { e.stopPropagation(); r.tip(n); });
      else if (r.open) n.addEventListener('click', () => openSpec(r.open));
      return n;
    };
    const draw = (all) => {
      wrap.replaceChildren(...(all ? rows : rows.slice(0, max)).map(row));
      if (!all && rows.length > max) {
        const more = el('button', { type: 'button', class: 'btn btn-link fv-dl-more', text: `Show all ${rows.length}` });
        more.addEventListener('click', (e) => { e.stopPropagation(); draw(true); });
        wrap.append(more);
      }
    };
    draw(false);
    return wrap;
  };
  const chPartRows = (S, keys) => keys.map((k) => {
    const [bid, race, part] = k.split('|'), o = S.old.parts[k], n = S.new.parts[k];
    const ov = o && o[2] ? o[0] : null, nv = n && n[2] ? n[0] : null;
    if (ov == null && nv == null) return null;
    const d = (nv ?? 0) - (ov ?? 0);
    const nm = chName(S, bid);
    return { k, bid, race, part, d, noise: chNoise(o?.[1], n?.[1]), icon: chIco(bid, nm.cls), name: `${nm.name} · ${nm.cls}`, tag: race, open: chCur(bid) ? bid : null,
      vals: `${ov == null ? 'none' : sgn(ov)} → ${nv == null ? 'gone' : sgn(nv)}` };
  }).filter((r) => r && !chSame(r.d)).sort(chBig);
  const chBuildRow = (S, id) => {
    const o = S.old.builds[id], n = S.new.builds[id], nm = chName(S, id);
    const d = o && n ? n[0] - o[0] : null;
    return { id, bid: id, d: d ?? 0, pct: o && n ? (100 * d) / o[0] : null, noise: o && n ? chNoise(o[1], n[1]) : null, icon: chIco(id, nm.cls), name: `${nm.name} · ${nm.cls}`, open: chCur(id) ? id : null,
      tag: o && n && o[4] !== n[4] ? `${o[4]} → ${n[4]}` : !o ? 'new' : !n ? 'retired' : null, vals: `${o ? f1(o[0]) : '—'} → ${n ? f1(n[0]) : '—'}` };
  };
  // a preset of the class picked; advantaged and duty presets only with Variants on, or when the line names them
  const chShown = (ln, S, id) => (st.chCls === 'All' || chMeta(S, id)[0] === st.chCls) && (st.chVar || !chIsVar(chMeta(S, id)) || arr(ln?.builds).includes(id));
  // what one line did: its racials' worth when it names racials, else the DPS of the presets it touches
  const chEffect = (S, u, ln) => {
    const host = el('div', { class: 'fv-ch-eff' });
    if (ln.moves === false) return host;
    const races = arr(ln.races), parts = arr(ln.parts);
    const inScope = (bid) => (!arr(ln.builds).length && !arr(ln.classes).length) || chTouches({ builds: ln.builds, classes: ln.classes }, S, bid);
    if (parts.length) {
      const keys = [...new Set([...Object.keys(S.old.parts), ...Object.keys(S.new.parts)])]
        .filter((k) => { const [bid, race, part] = k.split('|'); return parts.includes(part) && (!races.length || races.includes(race)) && inScope(bid) && chShown(ln, S, bid); });
      for (const part of parts) {
        const rows = chPartRows(S, keys.filter((k) => k.endsWith('|' + part)));
        if (!rows.length) continue;
        const race = rows[0].race, label = S.new.labels[`${race}|${part}`] || S.old.labels[`${race}|${part}`] || part;
        host.append(el('div', { class: 'fv-ch-sub' }, el('b', { text: label }), ` worth per preset (${rows.length})`), chList(rows));
      }
      if (!host.childElementCount) host.append(el('p', { class: 'fv-note', text: "No racial's worth changed." }));
      return host;
    }
    const others = (id) => arr(u.lines).filter((l) => l !== ln && chTouches(l, S, id)).length;
    const tagOthers = (rows) => { for (const r of rows) { const n = others(r.bid); if (n) r.tag = [r.tag, `+${n} other change${n > 1 ? 's' : ''}`].filter(Boolean).join(' · '); } return rows; };
    const ids = Object.keys({ ...S.old.builds, ...S.new.builds }).filter((id) => chShown(ln, S, id) && chTouches(ln, S, id));
    if (races.length && !arr(ln.builds).length && !arr(ln.classes).length) {
      // a race-wide change that names no preset: each preset on those races
      const keys = Object.keys(S.new.races).filter((k) => races.includes(k.split('|')[1]) && chShown(ln, S, k.split('|')[0]));
      const rows = keys.map((k) => {
        const [bid, race] = k.split('|'), o = S.old.races[k], n = S.new.races[k];
        if (!o) return null;
        const nm = chName(S, bid);
        return { bid, d: n[0] - o[0], noise: chNoise(o[1], n[1]), icon: chIco(bid, nm.cls), name: `${nm.name} · ${nm.cls}`, tag: race, open: chCur(bid) ? bid : null, vals: `${f1(o[0])} → ${f1(n[0])}` };
      }).filter((r) => r && !chSame(r.d)).sort(chBig);
      // a race row another line also moved (a rotation and a gear change on the same race) says so
      for (const r of rows) {
        const n = arr(u.lines).filter((l) => l !== ln && arr(l.races).includes(r.tag) && ((!arr(l.builds).length && !arr(l.classes).length) || chTouches({ builds: l.builds, classes: l.classes }, S, r.bid))).length;
        if (n) r.tag += ` · +${n} other change${n > 1 ? 's' : ''}`;
      }
      host.append(rows.length ? chList(rows) : el('p', { class: 'fv-note', text: 'No preset moved on these races.' }));
      return host;
    }
    const rows = tagOthers(ids.map((id) => chBuildRow(S, id)).filter((r) => !chSame(r.d) || r.tag).sort(chBig));
    host.append(rows.length ? chList(rows) : el('p', { class: 'fv-note', text: "No preset's DPS moved." }));
    return host;
  };
  // Every fold of the tab (an update, a change line) keeps whether the reader opened it across re-renders (a resize,
  // a dataset loading, a filter), and builds its content only once it is opened.
  const chOpen = new Set();
  let chInit = false, chJump = null;
  const chFold = (key, kids, build) => {
    const wrap = el('div', { class: 'fv-us-line' });
    const b = el('button', { type: 'button', class: 'fv-us-lhead', 'aria-expanded': 'false' }, ...kids.filter(Boolean), el('i', { class: 'fas fa-chevron-down fv-us-chev', 'aria-hidden': 'true' }));
    const panel = el('div', { class: 'fv-us-panel', hidden: '' });
    const set = (o) => { b.setAttribute('aria-expanded', String(o)); panel.hidden = !o; if (o && !panel.childElementCount) panel.append(...[].concat(build()).filter(Boolean)); };
    b.addEventListener('click', () => { const o = b.getAttribute('aria-expanded') !== 'true'; if (o) chOpen.add(key); else chOpen.delete(key); set(o); });
    set(chOpen.has(key));
    wrap.append(b, panel);
    return wrap;
  };
  const chSrc = (s) => (s ? (s.url ? el('a', { href: s.url, target: '_blank', rel: 'noopener', text: s.label, onclick: (e) => e.stopPropagation() }) : el('span', { text: s.label })) : null);
  const chPct = (v) => `${sgn(v, Math.abs(v) < 0.1 ? f2 : f1)}%`;
  // a racial's worth before and after, averaged over the presets (of the filter) it is active on in either, and the
  // average change as a share of their DPS on that race
  const chPartFig = (S, u, ln, part) => {
    const races = arr(ln.races);
    const keys = [...new Set([...Object.keys(S.old.parts), ...Object.keys(S.new.parts)])].filter((k) => {
      const [bid, race, p] = k.split('|');
      return p === part && (!races.length || races.includes(race)) && chShown(ln, S, bid) && (S.old.parts[k]?.[2] || S.new.parts[k]?.[2])
        && ((!arr(ln.builds).length && !arr(ln.classes).length) || chTouches({ builds: ln.builds, classes: ln.classes }, S, bid));
    });
    if (!keys.length) return null;
    const val = (s, k) => (s.parts[k]?.[2] ? s.parts[k][0] : 0);
    const race = keys[0].split('|')[1];
    const ov = d3.mean(keys, (k) => val(S.old, k)), nv = d3.mean(keys, (k) => val(S.new, k));
    const pct = d3.mean(keys, (k) => { const [bid, r] = k.split('|'), x = S.new.races[`${bid}|${r}`] || S.old.races[`${bid}|${r}`]; return x ? 100 * (val(S.new, k) - val(S.old, k)) / x[0] : 0; });
    return { part, label: S.new.labels[`${race}|${part}`] || S.old.labels[`${race}|${part}`] || part, ov, nv, d: nv - ov, pct, n: keys.length,
      gone: keys.every((k) => !S.new.parts[k]?.[2]), added: keys.every((k) => !S.old.parts[k]?.[2]) };
  };
  // the presets a line touches that moved, or the race rows of a line that names only races
  const chLineRows = (S, u, ln) => {
    const races = arr(ln.races);
    if (races.length && !arr(ln.builds).length && !arr(ln.classes).length) {
      return Object.keys(S.new.races).filter((k) => races.includes(k.split('|')[1]) && chShown(ln, S, k.split('|')[0]) && S.old.races[k])
        .map((k) => ({ d: S.new.races[k][0] - S.old.races[k][0], base: S.old.races[k][0], race: k.split('|')[1], id: k.split('|')[0] })).filter((r) => !chSame(r.d))
        .map((r) => ({ ...r, shared: arr(u.lines).some((l) => l !== ln && arr(l.races).includes(r.race) && ((!arr(l.builds).length && !arr(l.classes).length) || chTouches({ builds: l.builds, classes: l.classes }, S, r.id))) }));
    }
    return Object.keys({ ...S.old.builds, ...S.new.builds }).filter((id) => chShown(ln, S, id) && chTouches(ln, S, id) && S.old.builds[id] && S.new.builds[id])
      .map((id) => ({ d: S.new.builds[id][0] - S.old.builds[id][0], base: S.old.builds[id][0], shared: arr(u.lines).some((l) => l !== ln && chTouches(l, S, id)) })).filter((r) => !chSame(r.d));
  };
  // a line's key figure, beside its title: its racials' average worth, else how many presets moved and by how much
  const chLineFig = (S, u, ln) => {
    if (arr(ln.parts).length) {
      const figs = arr(ln.parts).map((p) => chPartFig(S, u, ln, p)).filter((f) => f && !chSame(f.d));
      if (!figs.length) return el('span', { class: 'fv-ch-fig', text: 'no DPS change' });
      return el('span', { class: 'fv-ch-fig' }, ...figs.flatMap((f, i) => [i ? el('span', { class: 'sep', text: ' · ' }) : null,
        `${f.label} `, el('span', { class: 'vl', text: `${f.added ? 'new' : sgn(f.ov)} → ${f.gone ? 'gone' : sgn(f.nv)}` }), ' ', chDeltaEl(f.d), el('small', { text: ` ${chPct(f.pct)}` })]));
    }
    // a line that moves no number says so, whatever else moved the presets it names
    const rows = ln.moves === false ? [] : chLineRows(S, u, ln);
    if (!rows.length) return el('span', { class: 'fv-ch-fig', text: 'no DPS change' });
    const what = rows[0].race ? `race row${rows.length > 1 ? 's' : ''}` : `preset${rows.length > 1 ? 's' : ''}`;
    // when another line touches the same presets, the figure is their combined change, and says so
    const shared = rows.some((r) => r.shared);
    return el('span', { class: 'fv-ch-fig' + (shared ? ' shared' : '') }, `${rows.length} ${what} `, chDeltaEl(d3.mean(rows, (r) => r.d)),
      el('small', { text: ` ${chPct(d3.mean(rows, (r) => 100 * r.d / r.base))} avg${shared ? ' (with other changes)' : ''}` }));
  };
  // a preset's tooltip: before and after, the noise, its rank, a race change split into its parts, and which lines
  // touch it
  const chPresetTip = (S, u, id, node) => {
    if (node.classList.contains('is-hl')) { hideTip(); return; }
    const o = S.old.builds[id], n = S.new.builds[id], m = chMeta(S, id), nm = chName(S, id);
    const d = o && n ? n[0] - o[0] : null, pct = d != null ? (100 * d) / o[0] : null, noise = o && n ? chNoise(o[1], n[1]) : null;
    const ro = m[2] ? null : o?.[2], rn = m[2] ? null : n?.[2], tied = ro && rn && ro !== rn && chRankTied(S, id);
    const split = chRaceSplit(S, id), by = arr(u.lines).filter((l) => l.moves !== false && chTouches(l, S, id)).map((l) => l.title);
    const card = node.closest('.fv-us'), cr = card.getBoundingClientRect(), rr = node.getBoundingClientRect();
    const lines = [
      d == null ? tipText(o ? 'Removed in this update.' : 'New in this update.') : chSame(d) ? tipText('Unchanged.') : tipKey(sgn(d), 'DPS', el('span', {}, tipDelta(pct), Math.abs(d) < noise ? ' · within noise' : '')),
      tipGrid([o ? ['Before', `${f1(o[0])} ± ${f2(o[1])}`] : null, n ? ['After', `${f1(n[0])} ± ${f2(n[1])}`] : null,
        noise != null && !chSame(d) ? ['Noise', `±${f1(noise)}`] : null,
        ro && rn ? ['Rank', ro !== rn ? `${ro} → ${rn}${tied ? ' (about tied)' : ''}` : String(rn)] : null,
        o && n && o[4] !== n[4] ? ['Race', `${o[4]} → ${n[4]}`, 'txt'] : null,
        split && !chSame(split.same) ? [`On ${o[4]}`, tipDelta(split.same, f1, '')] : null,
        split ? ['Race switch', tipDelta(split.sw, f1, '')] : null,
        split && !chSame(split.rest) ? ['Sampling', tipDelta(split.rest, f1, '')] : null,
        o && n && o[5] !== n[5] ? ['Best race', `${o[5]} → ${n[5]}${chBestTied(S, id) ? ' (about tied)' : ''}`, 'txt'] : null]),
      by.length ? tipNote(`Changed by: ${by.join('; ')}.`) : null,
      split && !chSame(split.rest) ? tipNote("Sampling: race rows use half the fights, so the parts don't add up exactly.") : null];
    showTip(card, rr.left - cr.left + 30, rr.bottom - cr.top + 4, tipTitle(nm.label, null, chIco(id, nm.cls)), lines, { hl: node, open: chCur(id) ? id : null, below: true });
  };
  // every preset that moved, biggest first, as bars; the rest are named in one line under them
  const chMovers = (S, u) => {
    const ids = Object.keys({ ...S.old.builds, ...S.new.builds }).filter((id) => chShown(null, S, id));
    const rows = ids.map((id) => {
      const r = chBuildRow(S, id), o = S.old.builds[id];
      return { ...r, pct: o && S.new.builds[id] ? (100 * r.d) / o[0] : null, tip: (n) => chPresetTip(S, u, id, n), open: null };
    }).filter((r) => !chSame(r.d) || r.tag).sort(chBig);
    const same = ids.length - rows.length;
    return [rows.length ? chList(rows, 8) : el('p', { class: 'fv-note', text: "No preset's DPS moved. Only races the presets don't use changed (see Races)." }),
      rows.length && same ? el('p', { class: 'fv-note fv-us-foot', text: `${same} other preset${same > 1 ? 's' : ''} unchanged.` }) : null];
  };
  // each race that moved: how often it is best, how far it is behind the best race on average, its racials' average
  // worth change, and how many of the presets on it moved
  const chRaceTable = (S) => {
    const ok = (bid) => chShown(null, S, bid);
    const races = [...new Set(Object.keys({ ...S.old.races, ...S.new.races }).map((k) => k.split('|')[1]))].sort();
    const rows = races.map((race) => {
      const so = S.old.summary[`${race}|All`], sn = S.new.summary[`${race}|All`];
      const moved = Object.keys(S.new.races).filter((k) => k.endsWith('|' + race) && ok(k.split('|')[0]) && S.old.races[k] && !chSame(S.new.races[k][0] - S.old.races[k][0]));
      const pkeys = [...new Set([...Object.keys(S.old.parts), ...Object.keys(S.new.parts)])].filter((k) => { const [bid, r, p] = k.split('|'); return r === race && p !== 'base' && ok(bid); });
      const parts = [...d3.group(chPartRows(S, pkeys), (x) => x.part)].map(([p, xs]) => ({ label: S.new.labels[`${race}|${p}`] || S.old.labels[`${race}|${p}`] || p, d: d3.mean(xs, (x) => x.d),
        gone: xs.every((x) => !S.new.parts[x.k]?.[2]), added: xs.every((x) => !S.old.parts[x.k]?.[2]) })).sort(chBig);
      const best = so && sn && so[0] !== sn[0], gap = so && sn && !chSame(sn[1] - so[1]);
      if (!moved.length && !parts.length && !best && !gap) return null;
      const was = (a, b, f = String) => (a != null && b != null && a !== b ? el('span', {}, el('span', { class: 'was', text: f(a) }), ' → ', el('b', { text: f(b) })) : el('span', { text: b != null ? f(b) : '—' }));
      return el('tr', {}, el('td', { class: 'first' }, raceEl(race)),
        el('td', { class: 'n' }, was(so?.[0], sn?.[0])), el('td', { class: 'n' }, was(so?.[1], sn?.[1], (v) => `${f1(v)}%`)),
        el('td', { class: 'n', text: moved.length ? String(moved.length) : '–' }),
        el('td', { class: 'fv-us-parts' }, ...parts.map((p) => el('span', {}, `${p.label} `, p.gone ? el('em', { text: 'removed' }) : p.added ? el('em', { text: 'new' }) : null, ' ', el('span', { class: 'fv-ch-d ' + (p.d > 0 ? 'pos' : 'neg'), text: sgn(p.d) })))));
    }).filter(Boolean);
    if (!rows.length) return el('p', { class: 'fv-note', text: 'No race moved.' });
    return el('div', { class: 'fv-scroll' }, el('table', { class: 'fv-us-races' },
      el('thead', {}, el('tr', {}, el('th', { text: 'Race' }), el('th', { class: 'n', text: 'Best for' }), el('th', { class: 'n', text: 'Gap to best' }), el('th', { class: 'n', text: 'Presets moved' }), el('th', { text: 'Racials (average worth change)' }))),
      el('tbody', {}, ...rows)));
  };
  // the most important things an update did, for the strip at its top: what its racials are worth now, in the order
  // its lines list them (the first is the headline), how many presets moved, and the race that most changed how often
  // it is best
  const chHighlights = (S, u) => {
    const out = [];
    for (const ln of arr(u.lines)) {
      for (const p of arr(ln.parts)) {
        const f = chPartFig(S, u, ln, p);
        if (f && !chSame(f.d) && !out.some((t) => t.part === p) && out.length < 3) {
          out.push({ part: p, k: `${f.label} worth`, v: sgn(f.d), u: 'DPS', s: `${f.added ? 'new' : sgn(f.ov)} → ${f.gone ? 'gone' : sgn(f.nv)} average · ${chPct(f.pct)} DPS · ${f.n} preset${f.n > 1 ? 's' : ''}` });
        }
      }
    }
    const ids = Object.keys(S.new.builds).filter((id) => chShown(null, S, id));
    const moved = ids.filter((id) => S.old.builds[id] && (!chSame(S.new.builds[id][0] - S.old.builds[id][0]) || S.old.builds[id][4] !== S.new.builds[id][4]));
    if (moved.length) {
      const avg = d3.mean(moved, (id) => (100 * (S.new.builds[id][0] - S.old.builds[id][0])) / S.old.builds[id][0]);
      out.push({ k: 'Presets moved', v: `${moved.length}/${ids.length}`, s: `${chPct(avg)} DPS average` });
    } else out.push({ k: 'Presets moved', v: `0/${ids.length}`, s: "Only races the presets don't use" });
    const shifts = Object.keys(S.new.summary).filter((k) => k.endsWith('|All') && S.old.summary[k] && S.old.summary[k][0] !== S.new.summary[k][0])
      .map((k) => ({ race: k.split('|')[0], o: S.old.summary[k][0], n: S.new.summary[k][0] })).sort((a, b) => Math.abs(b.n - b.o) - Math.abs(a.n - a.o));
    if (shifts.length && out.length < 4) out.push({ k: `${shifts[0].race} is best for`, v: `${shifts[0].o} → ${shifts[0].n}`, u: 'presets' });
    return { tiles: out };
  };
  // An update is a section of its own: its date and title (a fold), its kind and source; open, a strip of its key numbers, its change lines (each a fold, opening to what it did per spec), its
  // biggest movers and its races.
  const chCard = (u, S) => {
    const key = 'u:' + u.id, hl = chHighlights(S, u);
    const sec = el('section', { class: 'content-block fv-card fv-us ' + u.type, 'data-u': u.id });
    // The header is the fold: a calendar date (month over day) beside the title and its kind and source, then the
    // chevron. It is a role=button div rather than a <button>, because the source inside it is a link.
    const [mon, day] = chDate(u.date).split(' ');
    const meta = el('div', { class: 'fv-us-meta' }, el('span', { class: 'fv-us-type', text: u.type === 'game' ? 'Game update' : 'Sim and preset update' }), chSrc(u.source));
    const btn = el('div', { class: 'content-block-header fv-us-head', role: 'button', tabindex: '0', 'aria-expanded': 'false' },
      el('span', { class: 'fv-us-date', 'aria-label': chDate(u.date) }, el('small', { text: mon }), el('b', { text: day })),
      el('h6', { class: 'fv-us-title', text: u.title }), meta,
      el('i', { class: 'fas fa-chevron-down fv-us-chev', 'aria-hidden': 'true' }));
    btn.addEventListener('keydown', (e) => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); btn.click(); } });
    const body = el('div', { class: 'fv-us-body', hidden: '' });
    sec.append(btn, body);
    const sub = (text) => el('div', { class: 'fv-us-h', text });
    const fill = () => {
      const lines = arr(u.lines);
      body.append(...[
        el('div', { class: 'fv-us-stats' }, ...hl.tiles.map((x) => el('div', { class: 'fv-us-stat' }, el('span', { class: 'k', text: x.k }),
          el('span', { class: 'v' }, x.v, x.u ? el('small', { text: ' ' + x.u }) : null), x.s ? el('span', { class: 's', text: x.s }) : null))),
        sub('What changed'),
        lines.length ? el('div', { class: 'fv-us-lines' }, ...lines.map((ln, i) => chFold(`${key}|l${i}`, [
          el('span', { class: 'fv-us-kind k-' + ln.kind, text: KIND_LABEL[ln.kind] || ln.kind }), el('span', { class: 'fv-us-ltitle', text: ln.title }), chLineFig(S, u, ln)],
          () => [ln.note || ln.source ? el('p', { class: 'fv-note' }, ln.note || '', ln.note && ln.source ? ' ' : '', ln.source ? el('span', { class: 'fv-ch-src' }, 'Source: ', chSrc(ln.source), '.') : null) : null,
            chEffect(S, u, ln)])))
          : el('p', { class: 'fv-note', text: 'No changes listed yet.' }),
        sub('Biggest movers'), ...chMovers(S, u),
        sub('Races'), chRaceTable(S),
      ].filter(Boolean));
    };
    const set = (o) => { btn.setAttribute('aria-expanded', String(o)); body.hidden = !o; sec.classList.toggle('open', o); if (o && !body.childElementCount) fill(); };
    btn.addEventListener('click', () => {
      const o = btn.getAttribute('aria-expanded') !== 'true';
      if (o) chOpen.add(key); else chOpen.delete(key);
      hideTip(); set(o);
      if (o) dash.setLink('changes/' + u.id);
    });
    set(chOpen.has(key));
    return sec;
  };
  const drawChanges = () => {
    const host = $('#ch-list');
    classChips($('#ch-cls'), 'chCls');
    $('#ch-var').setAttribute('aria-pressed', String(!!st.chVar));
    $('#ch-sim').setAttribute('aria-pressed', String(!!st.chSim));
    if (!waitOr(host, ['changes', 'changes_snap']) || statusOf('builds') !== 'ok') return;
    const map = chStates();
    // a link or the Ranking chip names an update: open it and scroll to it (showing sim and preset updates if it is
    // one); the first view opens the newest shown
    if (st.chUp != null) {
      const u = rowsOf('changes').find((x) => String(x.id) === String(st.chUp)); // a link to no update shows the default view
      st.chUp = null;
      if (u) { if (u.type !== 'game') st.chSim = true; chJump = u.id; chOpen.add('u:' + u.id); $('#ch-sim').setAttribute('aria-pressed', String(!!st.chSim)); }
    }
    // game updates only, unless the reader asks for ours too
    const ups = rowsOf('changes').filter((u) => st.chSim || u.type === 'game');
    if (!ups.length) { host.replaceChildren(el('p', { class: 'fv-note', text: 'No updates yet.' })); return; }
    if (!chInit && !chJump) chOpen.add('u:' + ups[0].id);
    chInit = true;
    const sig = [st.chCls, st.chVar, st.chSim, iconMap() ? 1 : 0, statusOf('icons_more'), ups.length].join('|');
    if (host.dataset.sig !== sig) {
      host.dataset.sig = sig;
      hideTip();
      host.replaceChildren(...ups.map((u) => chCard(u, map.get(u.id))));
    }
    if (chJump) {
      const c = [...host.children].find((n) => n.dataset.u === String(chJump));
      chJump = null;
      if (c) {
        if (!c.classList.contains('open')) c.querySelector('.fv-us-head').click();
        requestAnimationFrame(() => c.scrollIntoView({ block: 'start' }));
      }
    }
  };
  $('#ch-var').addEventListener('click', (e) => { e.stopPropagation(); st.chVar = !st.chVar; persist(); hideTip(); render(); });
  $('#ch-sim').addEventListener('click', (e) => { e.stopPropagation(); st.chSim = !st.chSim; persist(); hideTip(); render(); });
  // the newest update, on top of the Ranking tab
  const drawUpdChip = () => {
    // the newest update with something in it (one just started has no lines yet), a game update unless the Changes
    // tab shows ours too
    const a = $('#rank-upd'), u = statusOf('changes') === 'ok' ? (rowsOf('changes') || []).find((x) => arr(x.lines).length && (st.chSim || x.type === 'game')) : null;
    a.hidden = !u;
    if (!u || a.dataset.id === u.id) return;
    a.dataset.id = u.id;
    a.replaceChildren(el('span', { class: 'k', text: `Updated ${chDate(u.date)}` }), el('span', { text: u.title }), el('i', { class: 'fas fa-arrow-right', 'aria-hidden': 'true' }));
  };
  $('#rank-upd').addEventListener('click', (e) => { e.preventDefault(); st.chUp = $('#rank-upd').dataset.id || null; showTab('changes'); });

  // ---------- Tanking and Healing ----------
  // Their pages (r-ranking, r-spec, r-races, r-method) are drawn from the open mode's datasets (curDs()). What differs
  // between the two is here: what the picker at the top picks (a tank's setup, a healer's role), the score it gives,
  // and the figures the Ranking can show instead, each with the plain line that says what it is (the Ranking's note,
  // the boss table's header tips). A figure marked low is better low. Every word here is for players: no tool names.
  // A tank's setups: [name, label, its score's field], tools/tankscore's Setups (test_tankheal.py checks they match).
  const TANK_W = [['max_threat', 'Max threat', 'scoreMaxThreat'], ['balanced', 'Balanced', 'scoreBalanced'], ['max_survival', 'Max survival', 'scoreMaxSurvival'], ['max_dps', 'Max DPS', 'scoreMaxDps']];
  const ROLE = {
    tank: {
      pickLabel: 'Setup', def: 'balanced', ownPick: (b) => b.preset,
      // only the setups the loaded data has a tank in
      picks: () => TANK_W.filter(([v]) => !roleBuilds().length || roleBuilds().some((b) => b.preset === v)).map(([v, l]) => [v, l]),
      scoreKey: (pick) => (TANK_W.find((w) => w[0] === pick) || TANK_W[1])[2],
      // The score's zero point means nothing: what a tank page shows is each preset's gap to the best of its setup.
      gaps: true,
      metrics: [['score', 'Score'], ['safeDps', 'Safe DPS'], ['tps', 'TPS'], ['dps', 'Own damage'], ['dtps', 'Damage taken', 'low'], ['healingNeeded', 'Healing needed', 'low'], ['death', 'Died', 'low', '%'], ['deathElasticity', 'Deaths per healing', 'low']],
      meanName: 'Average of four bosses', unit: '', what: 'tank',
      note: 'The score is each tank\'s gap to the best of its setup, in points (raid DPS times one fixed scale, so they read like DPS): the threat it lets the raid\'s top damage dealers use and its own damage, less the healers its damage taken costs. Only the gaps mean anything. Tanks within the sim\'s luck of the best are marked ≈.',
      help: {
        safeDps: 'Safe DPS: how much DPS a player can do behind this tank without pulling aggro, in all but 1 fight out of 20.',
        tps: 'TPS: the threat per second the tank makes.',
        dps: 'Own damage: the DPS the tank deals itself.',
        dtps: 'Damage taken: the damage the tank takes per second, after armor, dodges, parries and blocks. Lower is better.',
        healingNeeded: 'Healing needed: the healing per second the tank needs to die in only 1 fight out of 20. Lower is better. "none" means no amount of healing is enough.',
        death: 'Died: how often the tank dies with the healing real raids gave their tank on that boss. Lower is better. A tank that dies in more than 5% of fights on a boss is marked.',
        deathElasticity: 'Deaths per healing: how fast the tank\'s deaths fall with more healing, around the healing it needs. −5 means 1% more healing cuts its deaths by about 5%. Near 0, more healing barely helps: the boss kills it between heals too often.',
      },
    },
    heal: {
      pickLabel: 'Role', picks: () => [['tank', 'Tank healer'], ['raid', 'Raid healer']], def: 'tank', ownPick: (b) => b.role,
      scoreKey: () => 'carry',
      metrics: [['score', 'Score'], ['hps', 'HPS'], ['ehps', 'Useful HPS'], ['overheal', 'Overheal', 'low', '%'], ['ehPerMana', 'Healing per mana'], ['manaLeft', 'Mana left'], ['deaths', 'Deaths a fight', 'low', 'd'], ['carrySlope', 'Slope at the score'], ['carryScares', 'Scares at the score', '', 'd'], ['safeCarry', 'Safe score', '', 'pts'], ['manaAtCarry', 'Mana left at the score', '', '%'], ['activeAtCarry', 'Casting at the score', '', '%']],
      meanName: 'Average of four bosses', unit: 'pts', what: 'healer',
      // what the score means, for the role picked and the boss (none: the average)
      noteFor: (pick, e) => {
        const tank = pick === 'tank';
        const who = tank ? 'one healer alone on both tanks' : 'a team of three healers on a raid of 18, this healer one of them,';
        const lost = tank ? 'tanks' : 'players';
        const k = healPoints() || 1, at = (x) => fmtV(k * x, 'pts');
        if (!e) return `The score is how much damage ${who} can take while losing no more than a fixed number of ${lost} a fight, averaged over the bosses: ${at(1)} is the damage real raids took, ${at(1.2)} is 20% more. The scale is the same for every healer and never changes, so scores grow with gear. The line is set so the score ranks healers well, not as a count of deaths that are fine.`;
        const line = tank ? e.tankLine : e.raidLine;
        const ref = tank ? `real raids lost ${f2(e.deathsTanksPerKill ?? 0)} tanks a kill here` : `real raids lost ${f2(e.deathsOthersPerKill ?? 0)} players other than the tanks a kill here, not counting deaths to damage no healer can survive`;
        return `${at(1)} on ${e.name}: ${who} loses ${f2(line ?? 0)} ${lost} a fight at the boss's real damage. ${at(1.2)} holds that line at 20% more damage. The line is the same on every boss and is set so the score ranks healers well; it doesn't say how many deaths are fine (for comparison, ${ref}).`;
      },
      help: {
        hps: 'HPS: all the healing done per second, overhealing included. These figures are at the boss\'s normal damage.',
        ehps: 'Useful HPS: the healing per second that wasn\'t overhealing.',
        overheal: 'Overheal: the share of the healing that landed on someone already full. Lower is better.',
        ehPerMana: 'Healing per mana: useful healing for each point of mana spent.',
        manaLeft: 'Mana left: the mana the healer has at the end of the fight.',
        deaths: 'Deaths a fight: how many tanks (tank healer) or other players (raid healer) die in a fight at the boss\'s normal damage, with this healer in the team. Lower is better.',
        carrySlope: 'Slope at the score: how fast deaths climb with the damage where the score is set, in percent more deaths for each percent more damage. Steep means a cliff: the team holds, then runs out of mana and loses many at once. Gentle means spikes: a few die at any damage, to hits no heal arrives in time for. Not part of the score.',
        carryScares: 'Scares at the score: how often a fight someone the healer looks after drops under 20% health and lives, at the damage where the score is set. Many scares at the same score means the team catches spikes late but in time. Not part of the score.',
        safeCarry: 'Safe score: the damage the team takes with a death in only 2% of fights (a tank\'s for tank healers, anyone\'s for raid healers), on the score\'s scale: how far the team is from deathless. Information, not part of the score.',
        manaAtCarry: 'Mana left at the score: the healer\'s mana at the end of the fight as a share of its mana at the start, at the damage where the score is set. High means mana isn\'t what limits this healer there: spikes or cast time are. Not part of the score.',
        activeAtCarry: 'Casting at the score: the share of the fight the healer spends casting, at the damage where the score is set. A heal cancelled before it lands counts its whole cast, so a healer that cancels often reads a little high. Not part of the score.',
      },
    },
  };
  const curRole = () => ROLE[st.mode];
  // a preset's preset name (Max threat, ...) or role (Tank healer)
  const roleName = (b) => b.presetName || b.roleName || '';
  // the open mode's picks: the weight or role, the figure, the boss and which presets; each mode keeps its own
  const rsel = () => {
    const R = curRole(), o = mst();
    if (statusOf(curDs().builds) === 'ok' && !R.picks().some((p) => p[0] === o.pick)) o.pick = R.def;
    if (!R.metrics.some((m) => m[0] === o.metric)) o.metric = 'score';
    o.boss = o.boss || 'mean';
    return o;
  };
  const mval = (r, m, pick) => (!r ? null : m === 'score' ? r[curRole().scoreKey(pick)] : m === 'deaths' ? (pick === 'raid' ? r.otherDeaths : r.tankDeaths) : r[m]);
  const mse = (r, m, pick) => (!r ? null : m === 'score' ? r[curRole().scoreKey(pick) + 'Se'] : r[m + 'Se']);
  // Points for each time real raids' damage a healer carries (the builds' pointsPerCarry). Healing data simmed before the
  // scores were points has none: it shows the damage carried as it was, 1.20×.
  const healPoints = () => (st.mode === 'heal' && roleBuilds()[0]?.pointsPerCarry) || 0;
  const inPoints = () => st.mode === 'tank' || healPoints() > 0;
  const fmtV = (v, unit = '') => (unit === 'pts' ? fmtV(v, inPoints() ? '' : '×') : v == null || Number.isNaN(+v) ? '—' : unit === '×' ? f2(v) + '×' : unit === '%' ? f1(v) + '%' : unit === 'd' ? f2(v) : Math.abs(v) >= 100 ? f0(v) : f1(v));
  const roleBuilds = () => rowsOf(curDs().builds) || [];
  const roleBossRow = (bid, boss) => (rowsOf(curDs().bosses) || []).find((r) => r.build === bid && r.boss === boss);
  const roleEncs = () => [...(rowsOf(curDs().encounters) || [])].sort((a, b) => a.order - b.order);
  const raceScore = (r, pick) => [mval(r, 'score', pick), mse(r, 'score', pick)];
  // A preset's own score: its weight's, or its role's.
  const ownScore = (b) => raceScore(b, curRole().ownPick(b));
  // A tank's gap to the best preset of its setup (0 for the best), on a boss row or over the four (the build row).
  // Data built before the gaps (no gap field) shows the score as it was.
  const hasGaps = (rows) => curRole().gaps && (rows || []).some((r) => r && 'gap' in r);
  const gapText = (v) => (v == null ? '—' : v === 0 ? '0' : `${v > 0 ? '+' : '−'}${fmtV(Math.abs(v))}`);
  const evenText = (r, bestLabel) => (r && r.even ? `About even with ${bestLabel}: ${fmtV(Math.abs(r.gap))} points behind, within the sim's luck (±${fmtV(2 * r.gapSe)}).` : null);
  // The mark for a tank that needs more healing than real raids gave their tank, beyond the sim's error (its scale k of
  // the logs' healing, k - 2 SE > 1): the score's own limit is one healer's healing, not the logs'. Older data marked deaths at that healing.
  const moreHealingText = (k, se) => `needs ${fmtV(100 * (k - 1))}% more healing than real raids gave${se != null ? ` (± ${fmtV(100 * se)}%)` : ''}`;
  const diesBadge = (r, bossName) => (r && r.needsMoreThanLogs
    ? el('span', { class: 'fv-badge fv-badge-warn', title: 'Healed the way real raids healed their tank, this tank needs that much more healing to die in only 1 fight out of 20. The score doesn\'t count it.',
      text: `${moreHealingText(r.logsScaleMax ?? r.logsScale, r.logsScaleMax != null ? r.logsScaleMaxSe : r.logsScaleSe)}${bossName ? ` (${bossName})` : ''}` })
    : r && r.diesAtRaidHealing
      ? el('span', { class: 'fv-badge fv-badge-warn', title: 'At the healing real raids gave their tank, this tank dies in more than 1 fight out of 20. The score doesn\'t count it.',
        text: `dies in ${fmtV(r.deathMax ?? r.death, '%')} of fights at real raid healing${bossName ? ` (${bossName})` : ''}` })
      : null);
  // The mark for a tank near the death floor: on a boss (its row) or the bosses where it is (a preset), at least 2% of
  // the fights die whatever the healing, so its healing needed is steep there and more healing barely helps.
  const floorBadge = (r, bossName) => {
    const bosses = Array.isArray(r?.deathFloorHigh) ? r.deathFloorHigh.map(bossName) : r?.deathFloorHigh ? [] : null;
    if (!bosses || (Array.isArray(r.deathFloorHigh) && !bosses.length)) return null;
    return el('span', { class: 'fv-badge fv-badge-warn', title: 'At least 2 fights out of 100 kill this tank whatever the healing: the boss kills it between heals. Its healing needed is steep there, and more healing barely helps.',
      text: `near the death floor${bosses.length ? ` (${bosses.join(', ')})` : ''}` });
  };
  // A tank's worst boss: the one it is furthest behind its setup's best on, with that gap's error.
  const worstGapNote = (b) => (b.worstGapBoss && b.worstGap
    ? el('span', { class: 'fv-muted', title: 'The boss this tank is furthest behind the best of its setup on, in points.', text: `worst: ${roleEncs().find((e) => e.boss === b.worstGapBoss)?.name || b.worstGapBoss} ${gapText(b.worstGap)}${b.worstGapSe != null ? ` ±${fmtV(b.worstGapSe)}` : ''}` })
    : null);
  const facIco = (f) => (iconMap() ? iconImg(f === 'Horde' ? 'ui_hordeicon' : 'ui_allianceicon', 'fv-ico') : null);

  // Notes and method sections are HTML the build converts from the report's own written text. We still copy only the
  // plain tags across, and only web links.
  const SAFE_TAGS = new Set(['P', 'UL', 'OL', 'LI', 'B', 'STRONG', 'I', 'EM', 'CODE', 'PRE', 'A', 'TABLE', 'THEAD', 'TBODY', 'TR', 'TH', 'TD', 'BR', 'H4', 'H5', 'H6', 'BLOCKQUOTE']);
  const safeHtml = (html) => {
    const copy = (n) => {
      if (n.nodeType === 3) return document.createTextNode(n.nodeValue);
      if (n.nodeType !== 1) return null;
      const kids = [...n.childNodes].map(copy).filter(Boolean);
      if (!SAFE_TAGS.has(n.tagName)) { const f = document.createDocumentFragment(); f.append(...kids); return f; }
      const out = document.createElement(n.tagName.toLowerCase());
      if (n.tagName === 'A') {
        const h = n.getAttribute('href') || '';
        if (/^https?:\/\//.test(h)) Object.assign(out, { href: h, target: '_blank', rel: 'noopener' });
        else { const f = document.createDocumentFragment(); f.append(...kids); return f; }
      }
      out.append(...kids);
      return n.tagName === 'TABLE' ? el('div', { class: 'fv-scroll' }, out) : out;
    };
    const body = new DOMParser().parseFromString(`<!doctype html><body>${String(html || '')}`, 'text/html').body;
    return el('div', { class: 'fv-prose fv-md' }, ...[...body.childNodes].map(copy).filter(Boolean));
  };

  // a bar from 0 to v on a scale from lo to hi (a score can be below 0)
  const barTrack = (v, lo, hi, color) => {
    const X = (x) => (100 * (x - lo)) / (hi - lo || 1);
    const t = el('div', { class: 'fv-track' + (lo < 0 ? ' fv-track-neg' : '') });
    if (lo < 0) t.style.setProperty('--zero', X(0) + '%');
    if (v != null) t.append(el('span', { class: 'fv-bar', style: `left:${X(Math.min(0, v))}%;width:${X(Math.max(0, v)) - X(Math.min(0, v))}%;background:${color}` }));
    return t;
  };
  // A ranked list of presets (or races): rows of { b, v, se, name, sub, pos, id, click }, best first, rows with no
  // value last. A row within the sim's luck of the one above it gets the ≈.
  const roleList = (host, rows, metric, unit) => {
    const vs = rows.map((x) => x.v).filter((v) => v != null);
    const lo = Math.min(0, ...vs), hi = Math.max(0, ...vs);
    host.replaceChildren(...rows.map((x, i) => {
      const p = rows[i - 1];
      // two healers' gap has its paired error (the same fights) when the data carries it
      const ps = i > 0 ? (x.pse?.[p.id] ?? p.pse?.[x.id]) : null;
      const [sa, sb] = ps != null ? [ps, 0] : [x.se, p?.se];
      const tie = x.tie !== undefined ? x.tie : i > 0 && sa != null && sb != null && isTie(x.v, sa, p.v, sb) ? tieText(p.label, x.v, sa, p.v, sb, metric) : null;
      const row = el('button', { class: 'fv-row' + (i === 0 && rows.length > 1 ? ' top' : '') + (tie ? ' tied' : '') + (x.mine ? ' mine' : ''), 'data-id': x.id, type: 'button',
        'aria-label': `${x.label}, ${x.v == null ? 'no' : fmtV(x.v, unit)} ${metric}${tie ? `. ${tie}` : ''}` },
      el('span', { class: 'fv-row-pos' }, String(i + 1), tie ? tieMark(tie) : null),
      x.icon || el('span', { class: 'fv-dot', style: `background:${x.color}` }),
      el('span', { class: 'fv-row-main' }, el('span', { class: 'fv-row-name' }, ...x.name), el('span', { class: 'fv-row-sub' }, ...x.sub.filter(Boolean))),
      el('span', { class: 'fv-row-end' }, el('span', { class: 'fv-row-val', text: x.v == null ? x.none || 'none' : x.gapOf ? gapText(x.v) : fmtV(x.v, unit) }), el('span', { class: 'fv-row-gap', text: x.se != null && x.v != null ? `± ${fmtV(x.se, unit === '%' ? '' : unit)}` : x.gap || '' })),
      barTrack(x.v, lo, hi, x.color));
      if (x.click) row.addEventListener('click', (e) => { e.stopPropagation(); x.click(); });
      return row;
    }));
  };
  const byValue = (rows, low) => rows.sort((a, b) => (a.v == null) - (b.v == null) || (low ? a.v - b.v : b.v - a.v));
  // the boss picker: the mean first, then each boss in the order of the raid, the ones out of the mean marked
  const bossPicker = (host, value, onPick) => {
    const items = [{ value: 'mean', text: curRole().meanName }, ...roleEncs().map((e) => ({ value: e.boss, text: e.name, end: e.scored === false ? 'not scored' : '' }))];
    iconSelect(host, items, items.some((i) => i.value === value) ? value : 'mean', onPick);
  };
  // a fresh set of buttons when the mode changes, since the picks they set belong to the mode
  const roleSeg = (host, name, opts, def) => {
    if (host.dataset.mode !== st.mode) { host.dataset.mode = st.mode; host.dataset.built = ''; }
    const key = `r_${name}_${st.mode}`;
    st[key] = mst()[name] ?? def;
    seg(host, key, opts, (v) => { mst()[name] = v; persist(); render(); });
  };

  // The mode's assumptions (heal_assumptions), as the DPS panel shows its one-value rows; no card when it has none.
  const drawRoleAsm = () => {
    const D = curDs(), host = $('#r-asm-list');
    $('#r-asm-card').hidden = !D.asm;
    if (D.asm && waitOr(host, [D.asm])) host.replaceChildren(...asmGroups(rowsOf(D.asm), st.mode + ':'));
  };
  const drawRoleRank = () => {
    const R = curRole(), D = curDs(), o = rsel(), host = $('#r-rank');
    roleSeg($('#r-pick'), 'pick', R.picks(), R.def);
    $('#r-pick-label').textContent = R.pickLabel;
    $('#r-pick').setAttribute('aria-label', R.pickLabel);
    roleSeg($('#r-metric'), 'metric', R.metrics.map(([v, l]) => [v, l]), 'score');
    const pickName = (R.picks().find((p) => p[0] === o.pick) || R.picks()[0])[1];
    bossPicker($('#r-boss'), o.boss, (v) => { mst().boss = v; persist(); render(); });
    const [, mlabel, low, munit] = R.metrics.find((m) => m[0] === o.metric);
    const unit = o.metric === 'score' ? R.unit : munit || '';
    const enc0 = roleEncs().find((e) => e.boss === o.boss);
    $('#r-rank-title').textContent = `${pickName} · ${o.metric === 'score' ? 'Score' : mlabel}${o.boss === 'mean' ? '' : ` · ${enc0?.name || o.boss}`}`;
    const note = $('#r-score-note');
    const how = el('a', { href: '#' + st.mode + '/method', text: 'How it\'s scored ›' });
    how.addEventListener('click', (e) => { e.preventDefault(); showTab('method'); });
    note.replaceChildren(o.metric === 'score' ? (R.noteFor ? R.noteFor(o.pick, enc0) : R.note) : R.help[o.metric], enc0 && enc0.scored === false ? ` ${enc0.name} is shown, not scored.` : '', ' ', how);
    if (!waitOr(host, [D.builds, ...(o.boss === 'mean' ? [] : [D.bosses])])) return;
    let builds = roleBuilds();
    // one row a spec: the setup or role picked at the top (the Specs page shows the others)
    builds = builds.filter((b) => R.ownPick(b) === o.pick);
    const gaps = o.metric === 'score' && hasGaps(builds);
    // No gap to measure here (Max DPS, one tank's setup): the note says so, and the row shows the tank's own score.
    const alone = o.metric === 'score' && !gaps && builds.find((b) => b.apart);
    if (alone) note.firstChild.textContent = alone.apart;
    // In a list of gaps, the tanks scored on other goals than the rest and why; their rows show their own score.
    const others = gaps ? builds.filter((b) => b.apart) : [];
    if (others.length) how.before(el('b', { text: `${others.map((b) => b.label).join(', ')}: ` }), others[0].apart, ' ');
    const bossName = (boss) => roleEncs().find((e) => e.boss === boss)?.name;
    const rows = builds.map((b) => {
      const r = o.boss === 'mean' ? b : roleBossRow(b.id, o.boss);
      const best = r && r.gapBest ? builds.find((x) => x.id === r.gapBest) : null;
      const sc = st.mode === 'heal' && o.metric === 'score';
      return { id: b.id, label: `${b.label} (${roleName(b)})`, v: gaps ? r?.gap ?? null : mval(r, o.metric, o.pick),
        se: gaps ? (r?.gap ? r.gapSe : null) : mse(r, o.metric, o.pick),
        pse: sc && r ? r.carryPse : null, color: ccol(b.class),
        icon: specIco(b), name: [el('b', { text: b.label }), el('span', { text: '· ' + roleName(b) }), diesBadge(r, o.boss === 'mean' ? bossName(b.logsScaleMaxBoss ?? b.deathMaxBoss) : null),
          st.mode === 'tank' ? floorBadge(r, (x) => bossName(x) || x) : null].filter(Boolean),
        sub: [tt(raceIco(b.raceIcon), `r:${b.race}:${b.class}`, false, b.id), el('em', { text: b.race }), facIco(b.faction),
          sc && o.boss === 'mean' && b.worstBossScore != null ? el('span', { class: 'fv-muted', text: `lowest: ${bossName(b.worstBoss) || b.worstBoss} ${fmtV(b.worstBossScore, 'pts')}` }) : null,
          gaps && o.boss === 'mean' ? worstGapNote(b) : null,
          gaps && b.apart ? el('span', { class: 'fv-muted', title: b.apart, text: `own score: ${fmtV(mval(r, 'score', o.pick))}` }) : null,
          st.mode === 'heal' && b.utility ? el('span', { class: 'fv-muted', text: `· ${b.utility}` }) : null,
          sc ? cappedNote(r?.carryCapped) : null],
        ...(gaps ? { gapOf: true, tie: evenText(r, best ? best.label : 'the best') } : {}),
        none: gaps && b.apart ? '—' : '',
        gap: r && o.metric === 'healingNeeded' && r.healingNeeded == null ? 'no healing saves it' : gaps && r && r.gap === 0 ? 'best' : '', click: () => openSpec(b.id) };
    });
    if (!rows.length) { host.replaceChildren(el('p', { class: 'fv-note', text: 'No preset here.' })); return; }
    roleList(host, byValue(rows, !!low), mlabel, unit);
    const top = rows.find((x) => x.v != null);
    $('#r-tiles').replaceChildren(
      tile(o.metric === 'score' ? `Top ${R.what}` : `Top for ${mlabel}`, top ? top.label : '—', top ? (gaps ? 'the others are measured from it' : `${fmtV(top.v, unit)} ${o.metric === 'score' ? '' : mlabel}`) : null, D.builds, null, null),
      tile('Specs', String(builds.length), `${new Set(builds.map((b) => b.class)).size} classes`, D.builds, null, null),
      tile('Bosses', String(roleEncs().filter((e) => e.scored !== false).length || '—'), roleEncs().some((e) => e.scored === false) ? `+ ${roleEncs().filter((e) => e.scored === false).map((e) => e.name).join(', ')}, not scored` : 'in the score', D.encounters || D.builds, null, null));
  };

  // a healer's carry the search never bracketed is only a bound: 'saturated' (at least this), 'floored' (at most);
  // per boss a string, over the bosses {boss: string}
  const cappedNote = (cap) => {
    if (!cap) return null;
    const bound = (c) => c === 'saturated' ? 'at least' : 'at most';
    const text = typeof cap === 'string' ? `· ${bound(cap)} this: the search hit its end`
      : `· ${Object.entries(cap).map(([b, c]) => `${roleEncs().find((e) => e.boss === b)?.name || b} ${bound(c)}`).join(', ')}: the search hit its end`;
    return el('span', { class: 'fv-muted', text });
  };

  // the open mode's preset picker, grouped by class
  const rolePicker = (host, builds, value, onPick) => {
    const items = CLASSES.flatMap((c) => {
      const bs = builds.filter((b) => b.class === c);
      return bs.length ? [{ header: c, color: ccol(c) }, ...bs.map((b) => ({ value: b.id, text: `${b.spec} · ${roleName(b)}`, label: `${b.label} · ${roleName(b)}`, icon: () => specIco(b, ''), end: fmtV(ownScore(b)[0], curRole().unit) }))] : [];
    });
    iconSelect(host, items, value, onPick, (it) => it.label);
  };
  const roleSpecId = () => {
    const builds = roleBuilds(), o = mst();
    if (!builds.some((b) => b.id === o.build)) o.build = (builds.find((b) => b.preset === 'balanced') || builds[0])?.id || null;
    return o.build;
  };
  const drawRoleSpec = () => {
    const R = curRole(), D = curDs();
    if (!waitOr($('#rs-head'), [D.builds])) return;
    const builds = roleBuilds();
    const b = builds.find((x) => x.id === roleSpecId());
    if (!b) return;
    // a #tank/spec link, now that its preset is known, names it, in the same history entry
    if (location.hash === `#${st.mode}/spec`) dash.setLink(linkName('spec'));
    const W = 'id=' + enc(b.id);
    rolePicker($('#rs-isel'), builds, b.id, (v) => openSpec(v));
    const i = builds.indexOf(b);
    $('#rs-prev').onclick = () => openSpec(builds[(i - 1 + builds.length) % builds.length].id);
    $('#rs-next').onclick = () => openSpec(builds[(i + 1) % builds.length].id);
    $('#rs-dot').style.background = ccol(b.class);
    $('#rs-dot').hidden = !!iconMap();
    $('#rs-specicon').replaceChildren(...(iconMap() ? [ringed(b.specIcon + ':l', 'fv-ico lg', ccol(b.class)) || specIco(b, 'lg')] : []));
    const arts = rowsOf('treeart');
    if (arts) {
      const parts = String(b.talents).split('-').map((p) => [...p].reduce((a, c) => a + (+c || 0), 0));
      const art = arts.find((a) => a.class === b.class && +a.tree === parts.indexOf(Math.max(...parts)));
      $('#rs-art').style.backgroundImage = art && art.bg ? `url("${art.bg}")` : '';
    }
    $('#rs-title').textContent = b.label;
    $('#rs-meta').replaceChildren(
      tt(el('span', {}, ringed('classicon_' + b.class.toLowerCase(), 'fv-ico ring', ccol(b.class)), ` ${b.spec}`), 'c:' + b.class),
      el('span', { class: 'fv-badge', text: roleName(b) }),
      tt(el('span', {}, raceIco(b.raceIcon), ` ${b.race} `, facIco(b.faction)), `r:${b.race}:${b.class}`, true, b.id),
      el('span', { text: b.treePoints }));
    $('#rs-summary').textContent = [b.summary, b.utility ? `Outside the score: ${b.utility}` : ''].filter(Boolean).join(' ');
    $('#rs-summary').hidden = !b.summary && !b.utility;
    const [sv, sse] = ownScore(b), peers = builds.filter((x) => R.ownPick(x) === R.ownPick(b) && !x.apart);
    const se = (v) => (v != null ? `± ${fmtV(v)}` : null);
    $('#rs-tiles').replaceChildren(...(st.mode === 'tank' ? [
      !hasGaps([b]) ? tile('Score', fmtV(sv), el('span', {}, `at ${roleName(b)}`, sse != null ? ` · ± ${fmtV(sse)}` : ''), D.builds, R.scoreKey(b.preset), W) : tile('Gap to the best', b.gap == null ? '—' : b.gap === 0 ? 'Best' : gapText(b.gap), el('span', {}, b.gap === 0 ? `at ${roleName(b)}` : `points behind the best at ${roleName(b)}`,
        b.gapSe ? ` · ± ${fmtV(b.gapSe)}` : '', b.even ? ' · about even' : '',
        b.worstGapBoss && b.worstGap ? ` · worst: ${roleEncs().find((e) => e.boss === b.worstGapBoss)?.name || b.worstGapBoss} ${gapText(b.worstGap)}${b.worstGapSe != null ? ` ±${fmtV(b.worstGapSe)}` : ''}` : '',
        b.needsMoreThanLogs ? ` · ${moreHealingText(b.logsScaleMax, b.logsScaleMaxSe)}` : b.diesAtRaidHealing ? ` · dies in ${fmtV(b.deathMax, '%')} of fights at real raid healing` : ''), D.builds, 'gap', W),
      tile('Rank', b.rank != null ? String(b.rank) : '—', b.apart ? 'not ranked' : `of ${peers.length} tanks at ${roleName(b)}`, D.builds, 'rank', W),
      tile('Safe DPS', fmtV(b.safeDps), 'DPS behind this tank without pulling aggro', D.builds, 'safeDps', W),
      tile('Healing needed', fmtV(b.healingNeeded), b.healingNone ? `HPS · no healing is enough on ${b.healingNone} boss${b.healingNone > 1 ? 'es' : ''}` : 'healing per second to stay alive', D.builds, 'healingNeeded', W),
      tile('Own damage', fmtV(b.dps), 'DPS it deals itself', D.builds, 'dps', W),
      tile('Damage taken', fmtV(b.dtps), 'per second', D.builds, 'dtps', W),
    ] : [
      tile('Score', fmtV(sv, R.unit), `as ${roleName(b).toLowerCase()}${sse != null ? ` · ± ${fmtV(sse, R.unit)}` : ''}${b.worstBossScore != null ? ` · lowest: ${roleEncs().find((e) => e.boss === b.worstBoss)?.name || b.worstBoss} ${fmtV(b.worstBossScore, R.unit)}` : ''}`, D.builds, 'carry', W),
      tile('Rank', b.rank != null ? String(b.rank) : '—', `of ${peers.length} ${roleName(b).toLowerCase()}s`, D.builds, 'rank', W),
      tile('HPS', fmtV(b.hps), 'overhealing included', D.builds, 'hps', W),
      tile('Useful HPS', fmtV(b.ehps), 'overhealing left out', D.builds, 'ehps', W),
      tile('Mana left', fmtV(b.manaLeft), 'at the end of the fight', D.builds, 'manaLeft', W),
    ]));
    for (const h of ['#rs-head', '#rs-tiles']) $(h).dataset.build = b.id;
    const safe = (fn, host) => { try { fn(); } catch (err) { console.error(err); if (host) { fail(host); host.dataset.build = b.id; } } };
    safe(() => drawRoleBosses(b), $('#rs-bosstab'));
    safe(() => drawTalents(b, D), $('#rs-tal'));
    safe(() => drawRoleSpecRaces(b), $('#rs-races'));
    $('#rs-rot-card').hidden = !D.rotation;
    if (D.rotation) safe(() => drawRotation(b, D), $('#rs-rotation'));
    $('#rs-gear-card').hidden = !D.gear;
    if (D.gear) safe(() => drawGear(b, D), $('#rs-gear'));
    $('#rs-setup-card').hidden = !D.setup;
    if (D.setup) safe(() => drawSetup(b, D), $('#rs-setup'));
    $('#rs-notes-card').hidden = !D.notes;
    if (D.notes) safe(() => drawRoleNotes(b), $('#rs-notes'));
  };
  $('#rs-setup-hide').addEventListener('click', (e) => { e.stopPropagation(); st.setupHide = !st.setupHide; persist(); $('#rs-setup').classList.toggle('hide-off', st.setupHide); e.currentTarget.setAttribute('aria-pressed', String(st.setupHide)); });
  // The swipe on the banner, as on the DPS Specs page.
  {
    let sx = null, sy = null;
    const head = $('#rs-head');
    head.addEventListener('touchstart', (e) => { const t = e.touches[0]; sx = t.clientX; sy = t.clientY; }, { passive: true });
    head.addEventListener('touchend', (e) => {
      if (sx == null) return;
      const t = e.changedTouches[0], dx = t.clientX - sx, dy = t.clientY - sy;
      sx = null;
      if (Math.abs(dx) > 60 && Math.abs(dy) < 45) (dx < 0 ? $('#rs-next') : $('#rs-prev')).click();
    }, { passive: true });
  }
  // the preset on each boss, the average last; a header's tip says what it is (ROLE help)
  const ROLE_COLS = {
    tank: [['score', 'Gap to the best'], ['safeDps', 'Safe DPS'], ['tps', 'TPS'], ['dps', 'Own damage'], ['dtps', 'Damage taken'], ['healingNeeded', 'Healing needed'], ['death', 'Died %', '%'], ['deathElasticity', 'Deaths per healing'], ['biggestHit', 'Biggest hit']],
    heal: [['score', 'Score', 'pts'], ['hps', 'HPS'], ['ehps', 'Useful HPS'], ['overheal', 'Overheal %', '%'], ['ehPerMana', 'Healing per mana'], ['manaLeft', 'Mana left'], ['tankDeaths', 'Tank deaths', 'd'], ['otherDeaths', 'Other deaths', 'd'], ['carrySlope', 'Slope', 'd'], ['carryScares', 'Scares', 'd'], ['safeCarry', 'Safe', 'pts'], ['manaAtCarry', 'Mana at score', '%'], ['activeAtCarry', 'Casting at score', '%']],
  };
  const COL_HELP = {
    score: 'The score on this boss.', biggestHit: 'The biggest single hit the tank took.',
    tankDied: 'How often the tank dies at the boss\'s normal damage.', otherDied: 'How often someone other than the tank dies at the boss\'s normal damage.',
    tankDeaths: 'The tanks\' deaths a fight at the boss\'s normal damage, with this healer in the team.', otherDeaths: 'The deaths of players other than the tanks a fight at the boss\'s normal damage, with this healer in the team.',
  };
  const drawRoleBosses = (b) => {
    const D = curDs(), table = $('#rs-bosstab'), pick = curRole().ownPick(b);
    const cols = ROLE_COLS[st.mode];
    $('#rs-boss-note').textContent = st.mode === 'tank' ? `${hasGaps([b]) ? `Gap to the best tank at ${roleName(b)} on each boss, in points (≈: within the sim's luck of it).` : `The score at ${roleName(b)} on each boss, in points.${b.apart ? ` ${b.apart}` : ''}`} Healing needed is in healing per second; "none" means no amount of healing keeps the tank alive. Hover a boss or a heading for more.` : `As ${roleName(b).toLowerCase()}. The score turns the boss's damage up; everything else is at its normal damage. Hover a boss or a heading for more.`;
    if (!specWait(table.querySelector('tbody'), [D.bosses, D.encounters].filter(Boolean), b)) return;
    table.querySelector('thead tr').replaceChildren(el('th', { class: 'first', text: 'Boss' }), ...cols.map(([k, l]) => el('th', { class: 'n', text: k === 'score' && curRole().gaps && !hasGaps([b]) ? 'Score' : l, title: COL_HELP[k] || curRole().help[k] || '' })));
    const cell = (r, [k, , unit]) => {
      if (k === 'score' && hasGaps([b])) {
        const g = r?.gap;
        return el('td', { class: 'n', title: r?.even ? 'About even with the best: within the sim\'s luck.' : '' }, g == null ? (r && r.healingNeeded == null ? 'none' : '—') : g === 0 ? 'best' : gapText(g),
          g ? el('small', { class: 'fv-se', text: ` ±${fmtV(r.gapSe)}${r.even ? ' ≈' : ''}` }) : null);
      }
      const v = mval(r, k, pick), sev = k === 'score' || k === 'safeDps' || k === 'healingNeeded' || k === 'deathElasticity' || k === 'death' ? mse(r, k, pick) : null;
      const floor = k === 'healingNeeded' && (r?.deathFloorHigh === true || (Array.isArray(r?.deathFloorHigh) && r.deathFloorHigh.length)) ? el('small', { class: 'fv-se', title: 'Near the death floor: at least 2 fights out of 100 die whatever the healing.', text: ' floor' }) : null;
      return el('td', { class: 'n' }, v == null ? (k === 'healingNeeded' || k === 'score' ? 'none' : '—') : fmtV(v, unit), sev != null && v != null ? el('small', { class: 'fv-se', text: ` ±${fmtV(sev, unit)}` }) : null, floor);
    };
    const rows = roleEncs().map((e) => {
      const r = roleBossRow(b.id, e.boss);
      return el('tr', { class: e.scored === false ? 'fv-off' : '' }, el('td', { class: 'first', title: e.notes || '' }, e.name, e.scored === false ? el('small', { class: 'fv-muted', text: ' not scored' }) : null), ...cols.map((c) => cell(r, c)));
    });
    rows.push(el('tr', { class: 'fv-total' }, el('td', { class: 'first', text: curRole().meanName }), ...cols.map((c) => cell(b, c))));
    table.querySelector('tbody').replaceChildren(...rows);
  };
  // Best races on a Tanking or Healing Specs page: the DPS Specs page's race card (drawRaceRank, its rows, faction
  // switch, bar pieces, captions, legend and tooltips), with the preset's own score as the value: a tank's at its
  // setup, a healer's for its role. Each bar is the race's base stats and what each of its racials adds
  // (race_breakdown), the score's error the thin line, and the gap between two races uses their paired error (raceSe).
  const drawRoleSpecRaces = (b) => {
    const R = curRole(), D = curDs(), host = $('#rs-races'), axis = $('#rr-axis'), card = host.closest('.fv-card');
    $('#rs-races-card').hidden = !D.raceRows;
    if (!D.raceRows || !specWait(host, [D.raceRows, D.raceParts].filter(Boolean), b)) return;
    const sc = fixedScope('rr', b), pick = R.ownPick(b), tank = st.mode === 'tank', pts = inPoints();
    $('#rr-note').textContent = `${tank ? `The score at ${roleName(b)}` : `The score as ${roleName(b).toLowerCase()}`}, ${R.meanName.replace(/^Average of/, 'averaged over')}.`;
    $('#rs-races-link').onclick = (e) => { e.stopPropagation(); mst().build = b.id; persist(); hideTip(); showTab('races'); $('.sim-ui').scrollTo({ top: 0 }); };
    const bd = d3.group((D.raceParts ? rowsOf(D.raceParts) : []).filter((q) => q.build === b.id), (q) => q.race);
    const rows = rowsOf(D.raceRows).filter((r) => r.build === b.id && (sc.fac === 'All' || r.faction === sc.fac))
      .map((r) => ({ ...r, v: raceScore(r, pick)[0], se: raceScore(r, pick)[1] })).filter((r) => r.v != null).sort((p, q) => q.v - p.v);
    if (!rows.length) {
      host.replaceChildren(el('p', { class: 'fv-note', text: sc.fac === 'All' ? 'No race data for this preset.' : 'No race of this faction plays this preset.' }));
      axis.hidden = true; $('#rr-legend').replaceChildren();
      return;
    }
    const fv = (v) => fmtV(v, R.unit);
    // A part's worth in score points (healing data from before the points: the share of real raids' damage it carries more).
    const fd = (v) => (pts ? sgn(v, f1) : `${sgn(100 * v, f1)}%`);
    const fdLong = (v) => (pts ? `${sgn(v, f1)} score` : `${sgn(100 * v, f1)}% damage carried`);
    const fdSe = (se) => (pts ? f1(se) : `${f2(100 * se)}%`);
    const best = rows[0].v;
    // the gap to the best race, in points too
    const gap = (v) => (pts ? `−${fmtV(best - v)}` : `−${f2(100 * (1 - v / best))}%`);
    const unitName = pts ? 'points' : '× damage';
    // A race's pieces: base stats, then each racial that does something here, in the race's order, so the pieces end
    // at the race's score. One that changes nothing gets its reason after the race's name instead, like the DPS card;
    // one within its error of nothing keeps its piece, so the bar still adds up, but no caption or sign: its reason
    // goes after the name too.
    for (const r of rows) {
      const mine = bd.get(r.race) || [];
      const base = mine.find((q) => q.part === 'base');
      const live = mine.filter((q) => q.part !== 'base' && q.active);
      r.idle = mine.filter((q) => q.part !== 'base' && (!q.active || isNoise(+q.v, q.se))).map((q) => ({ ...q, note: q.active ? NOISE : q.note || 'no effect on this preset' }));
      r.segs = base ? [{ part: 'base', label: base.label, v: +base.v, r: base }, ...live.map((q) => ({ part: q.part, label: q.label, v: +q.v, r: q, noise: isNoise(+q.v, q.se) }))]
        : [{ part: 'base', label: 'Score', v: r.v, r: null }];
      let at = 0;
      for (const sg of r.segs) { sg.from = at; at += sg.v; sg.to = at; }
      const p = rows[rows.indexOf(r) - 1];
      r.tie = p && isTie(r.v, raceSe(r, p), p.v, 0) ? tieText(p.race, r.v, raceSe(r, p), p.v, 0, unitName) : null;
    }
    const ends = rows.flatMap((r) => r.segs.flatMap((sg) => [sg.from || sg.to, sg.to]).concat(r.se != null ? [r.v - r.se, r.v + r.se] : [r.v]));
    const hi = d3.max(ends), lo0 = d3.min(ends), span = Math.max(hi - lo0, pts ? 4 : 0.02);
    const lo = lo0 >= 0 ? Math.max(0, lo0 - 0.35 * span) : lo0 - 0.35 * span;
    const x = (v) => (100 * (Math.max(lo, v) - lo)) / (hi - lo || 1);
    const kinds = new Set();
    const icon = (part) => [...bd.values()].flat().find((q) => q.part === part)?.icon;
    const sub = (r) => (tank ? `Safe DPS ${fmtV(r.safeDps)} · needs ${r.healingNeeded == null ? 'more healing than any healer gives' : `${fmtV(r.healingNeeded)} healing per second`}`
      : `Useful HPS ${fmtV(r.ehps)} · HPS ${fmtV(r.hps)} · mana left ${fmtV(r.manaLeft)}`);
    const baseOf = (r) => (r.segs[0].r ? r.segs[0].v : null);
    const low = d3.least(rows.filter((r) => baseOf(r) != null), baseOf);
    const raceTT = (r, n) => tt(n, `r:${r.race}:${b.class}`, true, b.id);
    host.replaceChildren(...rows.map((r, i) => {
      const nm = raceName(r);
      raceTT(r, nm.querySelector('b'));
      const track = partTrack(r.segs, x, kinds);
      if (!r.segs[0].r) track.firstChild.style.background = ccol(b.class);
      if (r.se != null) track.append(el('span', { class: 'wk', style: `left:${x(r.v - r.se)}%;width:${Math.max(0.4, x(r.v + r.se) - x(r.v - r.se))}%` }));
      const idle = r.idle.slice(0, 3).map((q) => el('small', { 'data-zone': 'idle:' + q.part, text: `${shortLabel(q.label)}: ${q.note}` }));
      const row = el('div', { class: 'fv-rrow' + (i === 0 ? ' top' : ''), 'data-tip': '1' },
        raceTT(r, raceIco(r.raceIcon) || el('span', { class: 'fv-dot', style: `background:${fcol(r.race)}` })),
        el('span', { class: 'nm' }, nm, r.isPreset ? el('i', { 'data-zone': '', text: 'preset race' }) : null, ...idle),
        el('span', { class: 'end', 'data-zone': '' }, el('small', {}, r.tie ? tieMark(r.tie, false) : null, r.tie ? ' ' : null, i === 0 ? '★ best' : gap(r.v)),
          el('b', { text: fv(r.v) })),
        track, partCaps(r.segs.filter((sg) => !sg.noise), x, fd, pts ? 0.05 : 0.0005, icon), el('div', { class: 'fv-rsub' }, el('span', { text: sub(r) })));
      hoverZones(row, (zone, node, pinned) => {
        const cr = card.getBoundingClientRect(), rw = row.getBoundingClientRect();
        const title = tipTitle(r.race, b.label, raceIco(r.raceIcon));
        if (zone) {
          // a piece of the bar, its caption, or a racial with no effect: what it's worth and what it does
          const [what, part] = zone.startsWith('idle:') ? ['idle', zone.slice(5)] : ['seg', zone];
          const sg = r.segs.find((g) => g.part === part), q = r.idle.find((g) => g.part === part);
          const info = (bd.get(r.race) || []).find((g) => g.part === part);
          let name;
          const sub2 = [];
          if (what === 'idle' && q) {
            name = shortLabel(q.label);
            sub2.push(el('span', { class: 'fv-tip-m', text: q.note[0].toUpperCase() + q.note.slice(1) + '.' }));
          } else if (part === 'base' && sg?.r) {
            name = `Base stats ${fv(sg.v)}`;
            if (low && rows.length > 1) {
              const d = sg.v - baseOf(low);
              sub2.push(el('span', { class: 'fv-tip-m', text: low.race === r.race ? 'The weakest base stats here.'
                : Math.abs(d) < (pts ? 0.05 : 0.0005) ? `Same as ${low.race}, the weakest here.` : `${fd(d).slice(1)}${pts ? ' points' : ''} above ${low.race}, the weakest here.` }));
            }
          } else if (sg && sg.r && sg.noise) {
            name = shortLabel(sg.label);
            sub2.push(el('span', { class: 'fv-tip-m', text: `${NOISE[0].toUpperCase() + NOISE.slice(1)}: ${fd(sg.v)}, within its error of ±${fdSe(sg.r.se)}.` }));
          } else if (sg && sg.r) {
            name = `${sg.label} ${fdLong(sg.v)}`;
            if (sg.r.se) sub2.push(el('span', { class: 'fv-tip-m', text: `Error ±${fdSe(sg.r.se)}.` }));
          }
          if (!name) return;
          const text = info?.text;
          const segEl = what === 'seg' ? row.querySelector(`.sg[data-zone="${part}"]`) : null;
          const capEl = row.querySelector(`.fv-rsub [data-zone="${zone}"]`);
          const own = node.closest('.fv-rsub');
          const at = (own ? node : segEl || node).getBoundingClientRect();
          showTip(card, Math.max(8, at.left - cr.left), (own ? at.bottom : rw.bottom) - cr.top + 4, title,
            [partTipHead(part, name, text, part !== 'base' && part !== 'dodge' && racialText(part), info?.icon), ...sub2], { below: true, pinned, hl: [row, segEl, capEl] });
          return;
        }
        const at = node.getBoundingClientRect(), end = node.classList.contains('end');
        const lines = tank
          ? [tipKey(fv(r.v), 'Score', r.se != null ? `± ${fmtV(r.se)}` : null), `Safe DPS ${fmtV(r.safeDps)}, ${fmtV(r.tps)} threat per second.`,
            `Takes ${fmtV(r.dtps)} damage per second and ${r.healingNeeded == null ? 'no amount of healing keeps it alive on every boss' : `needs ${fmtV(r.healingNeeded)} healing per second`}.`]
          : [tipKey(fv(r.v), 'Score', r.se != null ? `± ${fv(r.se)}` : null), `Useful HPS ${fmtV(r.ehps)}, HPS ${fmtV(r.hps)}, ${fmtV(r.overheal, '%')} overheal.`,
            `${fmtV(r.manaLeft)} mana left at the end.`];
        showTip(card, end ? at.right - cr.left : Math.max(8, at.left - cr.left), at.bottom - cr.top + 4, title,
          [...lines, r.isPreset ? el('span', { class: 'fv-tip-m', text: 'The race the preset plays.' }) : null, r.tie ? tipNote('≈ ', r.tie) : null, null], { below: true, pinned, end, hl: row });
      });
      return row;
    }));
    axisWarn(axis, Math.abs(lo) > 1e-9 ? fv(lo) : null, 'races');
    legend($('#rr-legend'), kinds, rows.some((r) => r.segs[0].r));
    layoutCaps(host);
    if (!host.dataset.capWatch) {
      host.dataset.capWatch = '1';
      let w = 0;
      new ResizeObserver(() => { if (host.clientWidth !== w) { w = host.clientWidth; layoutCaps(host); } }).observe(host);
      document.fonts?.ready.then(() => layoutCaps(host));
    }
  };
  // "Good to know": the notes on the preset, or on its class
  const drawRoleNotes = (b) => {
    const D = curDs(), host = $('#rs-notes');
    if (!specWait(host, [D.notes], b)) return;
    const mine = (r) => r.class === b.class && (r.build ? r.build === b.id : Array.isArray(r.builds) ? r.builds.includes(b.id) : true);
    const ns = rowsOf(D.notes).filter(mine);
    const sec = (r) => el('section', { class: 'fv-note-sec' }, el('h6', { class: 'fv-note-title', text: r.title }), safeHtml(r.html));
    host.replaceChildren(...ns.map(sec), ...(ns.length ? [] : [el('p', { class: 'fv-note', text: 'Nothing special.' })]));
  };

  const drawRoleRaces = () => {
    const R = curRole(), D = curDs(), host = $('#r-race');
    if (!waitOr(host, [D.builds, D.raceRows])) return;
    const builds = roleBuilds(), b = builds.find((x) => x.id === roleSpecId());
    if (!b) return;
    rolePicker($('#r-race-isel'), builds, b.id, (v) => { mst().build = v; persist(); render(); });
    const pick = R.ownPick(b), unit = R.unit;
    $('#r-race-title').textContent = `${b.label} · ${roleName(b)} by race`;
    $('#r-race-note').textContent = st.mode === 'tank' ? `The score at ${roleName(b)}, averaged over four bosses, for each race the class can play. The race the setup uses is marked.` : `The score as ${roleName(b).toLowerCase()}, averaged over four bosses, for each race the class can play. The race the setup uses is marked.`;
    const rows = rowsOf(D.raceRows).filter((r) => r.build === b.id).map((r) => ({
      id: r.race, label: r.race, v: raceScore(r, pick)[0], se: raceScore(r, pick)[1], color: ccol(b.class), mine: !!r.isPreset,
      icon: tt(raceIco(r.raceIcon), `r:${r.race}:${b.class}`, false, b.id), name: [el('b', { text: r.race }), r.isPreset ? el('span', { class: 'fv-badge', text: 'preset' }) : null].filter(Boolean),
      sub: st.mode === 'tank' ? [facIco(r.faction), el('em', { text: `Safe DPS ${fmtV(r.safeDps)} · needs ${fmtV(r.healingNeeded)} healing per second` })] : [facIco(r.faction), el('em', { text: `HPS ${fmtV(r.hps)}` })],
    }));
    if (!rows.length) { host.replaceChildren(el('p', { class: 'fv-note', text: 'No races simmed for this preset.' })); return; }
    roleList(host, byValue(rows, false), 'score', unit);
  };

  const drawRoleMethod = () => {
    const D = curDs(), host = $('#r-method-cards');
    if (!waitOr(host, [D.method])) return;
    const rows = [...rowsOf(D.method)].sort((a, b) => a.order - b.order);
    if (host.dataset.sig === D.method) return;
    host.dataset.sig = D.method;
    host.replaceChildren(...rows.map((r) => el('div', { class: 'content-block fv-card' },
      el('div', { class: 'content-block-header' }, el('h6', { class: 'content-block-title', text: r.title })), safeHtml(r.html))));
  };
  const openRoleSpec = (id) => {
    const swap = mst().tab === 'spec' && mst().build !== id;
    mst().build = id; persist(); showTab('spec'); $('.sim-ui').scrollTo({ top: 0 });
    if (swap) for (const n of [$('#rs-head'), $('#rs-tiles')]) { n.classList.remove('fv-swap'); void n.offsetWidth; n.classList.add('fv-swap'); }
  };
  function renderRole() {
    const D = curDs();
    if (!later && statusOf(D.builds) === 'ok') (window.requestIdleCallback || setTimeout)(loadLater);
    if (ttNode && !ttNode.isConnected) hideTT();
    const tab = mst().tab;
    try {
      if (tab === 'ranking') { safeTop(drawRoleAsm, $('#r-asm-list')); drawRoleRank(); }
      else if (tab === 'spec') drawRoleSpec();
      else if (tab === 'races') drawRoleRaces();
      else if (tab === 'method') drawRoleMethod();
    } catch (err) { console.error(err); throw err; }
  }

  // ---------- render ----------
  // What the first view doesn't need waits until it is drawn: tooltips, more icons and the tree art behind the
  // header. Then it loads while the reader looks at the page, so it's there by the first hover or tab change.
  // Each mode loads only its own datasets and the common ones: Tanking never loads DPS's changes, nor DPS Tanking's
  // tooltips.
  const laterDone = new Set();
  const loadLater = () => {
    if (laterDone.has(st.mode)) return;
    laterDone.add(st.mode);
    wantMore = true;
    const own = st.mode === 'dps' ? ['changes'] : [curDs().tips];
    for (const id of ['tooltips', 'icons_more', 'treeart', ...own]) if (id && id in dash.manifest) dash.data(id);
  };
  let later = false;
  function render() {
    later = laterDone.has(st.mode);
    if (st.mode !== 'dps') { renderRole(); return; }
    asmOn = asmSel().length > 0 && asmReady();
    asmOverview();
    fillStatic();
    if (!later && (st.tab !== 'ranking' || (statusOf('builds') === 'ok' && statusOf('icons') === 'ok'))) {
      if (st.tab !== 'ranking') loadLater();
      else (window.requestIdleCallback || setTimeout)(loadLater);
    }
    if (ttNode && !ttNode.isConnected) hideTT();
    try {
      if (st.tab === 'ranking') { drawUpdChip(); safeTop(drawAsm, $('#asm-list')); drawRanking(); drawLenAll(); drawMana(); }
      else if (st.tab === 'races') { for (const [fn, h] of [[drawRaceRank, '#race-rank'], [drawRacialRank, '#racial-rank'], [drawRaceSpread, '#racespread']]) safeTop(fn, h && $(h)); }
      else if (st.tab === 'spec') drawSpec();
      else if (st.tab === 'compare') drawCompare();
      else if (st.tab === 'changes') drawChanges();
      else if (st.tab === 'method') { drawMethod(); }
    } catch (err) { console.error(err); throw err; }
  }

  // deep links: a tab name or a preset id (DPS), or a mode with a tab or a preset (#tank, #tank/races, #tank/<preset>)
  const PRESET_ID = /^[a-z]+__[\w-]+$/;
  const readLink = (h) => {
    const m = /^([a-z]+)(?:\/(.*))?$/.exec(h);
    if (m && m[1] !== 'dps' && m[1] !== 'changes' && modeOf(m[1])) {
      const tabs = modeTabs(modeOf(m[1])).map((t) => t[0]), rest = m[2] || '';
      st.mode = m[1];
      if (PRESET_ID.test(rest)) Object.assign(mst(), { build: rest, tab: tabs.includes('spec') ? 'spec' : tabs[0] });
      else mst().tab = tabs.includes(rest) ? rest : tabs[0];
      return true;
    }
    if (modeTabs(MODES[0]).some((t) => t[0] === h)) st.tab = h;
    else if (h.startsWith('changes/')) { st.tab = 'changes'; try { st.chUp = decodeURIComponent(h.slice(8)); } catch { st.chUp = null; } }
    else if (PRESET_ID.test(h)) { st.build = h; st.tab = 'spec'; }
    else return false;
    st.mode = 'dps';
    return true;
  };
  const h = location.hash.slice(1);
  if (!readLink(h)) dash.setLink(linkName(st.tab)); // the first entry names its view too, so Back can return to it
  // Back and Forward: open the view the entry names, where it was scrolled to (the top for one never left)
  dash.onLink((name, y) => {
    if (!readLink(name)) { st.mode = 'dps'; st.tab = 'ranking'; }
    showTab(curTab(), false);
    $('.sim-ui').scrollTo({ top: y || 0 });
  });
  shownPage = pageOf(st.mode, curTab());
  drawNav();
  showPage();
  dash.onData(render);
}
