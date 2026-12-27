// BiS sets: a BiS tag opens a popover with the best set that has the item, drawn from the #bis-sets JSON
// (tabs/bis.py set_data). It closes on a click outside, on Escape or on its ×. While it is open, row tooltips stay
// hidden so they don't cover it, but its own lines still show their item tooltips. Item icons come as names, and we
// draw them with the page's icImg (icons.css).
(function () {
  var D = null, pop = null, cur = null;
  function data() {
    if (!D) { var el = document.getElementById('bis-sets'); D = el ? JSON.parse(el.textContent) : { sets: {} }; }
    return D;
  }
  function esc(s) { return String(s).replace(/[&<>"]/g, function (c) { return { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]; }); }
  function ids(items, slot) { var v = items[slot]; return v == null ? [] : Array.isArray(v) ? v : [v]; }
  function pct(p) { return (p >= 0.1 ? p.toFixed(1) : p.toFixed(2)) + '%'; }
  function body(n, me) {
    var d = data(), s = d.sets[n], lines = [], nsw = 0;
    var twoHand = !ids(s.items, 'offhand').length;
    d.slots.forEach(function (sl) {
      var top = ids(d.top, sl[0]), label = sl[0] === 'mainhand' && twoHand ? 'Two hand' : sl[1];
      ids(s.items, sl[0]).forEach(function (id) {
        var it = d.items[id] || [String(id), 1, 'icons/inv_misc_questionmark.jpg'], sw = top.indexOf(id) < 0;
        if (sw) nsw++;
        lines.push('<div class="bsp-ln' + (sw ? ' sw' : '') + (String(id) === me ? ' me' : '') + '" data-tip="' + id + '">' +
          '<span class="bsp-sl">' + label + '</span>' + window.icImg(it[2], 20, 'bi') +
          '<span class="bsp-nm q' + it[1] + '">' + esc(it[0]) + '</span></div>');
      });
    });
    var vs = n === '0' ? '<span class="gold">Top set</span>'
      : s.loss < -0.005 ? '<span class="good">+' + (-s.loss).toFixed(1) + ' DPS · ' + pct(-s.pct) + '</span>'
      : '−' + s.loss.toFixed(1) + ' DPS · ' + pct(s.pct);
    var swaps = nsw ? ' · <span class="bsp-swn">' + nsw + (nsw === 1 ? ' swap' : ' swaps') + '</span>' : '';
    return '<div class="bsp-h"><span class="bsp-t">BiS set ' + (+n + 1) + '/' + d.n + '</span>' +
      '<span class="bsp-hit">' + (s.hit != null ? s.hit.toFixed(1) + '% hit' : '') + '</span>' +
      '<button type="button" class="bsp-x" aria-label="Close">×</button></div>' +
      '<div class="bsp-d"><b>' + s.dps.toFixed(1) + ' DPS</b> · ' + vs + swaps + '</div>' + lines.join('');
  }
  function hideTip() { var tt = document.getElementById('tt'); if (tt) tt.hidden = true; }
  function close(refocus) {
    if (pop) { pop.remove(); pop = null; }
    if (cur) { cur.setAttribute('aria-expanded', 'false'); if (refocus) cur.focus(); cur = null; }
  }
  function open(b) {
    if (!data().sets[b.dataset.set]) return;
    close(false);
    pop = document.createElement('div');
    pop.className = 'bw bsp' + (b.dataset.set === '0' ? ' top' : '');
    pop.setAttribute('role', 'dialog');
    pop.setAttribute('aria-label', 'BiS set');
    pop.innerHTML = body(b.dataset.set, b.dataset.id);
    document.body.appendChild(pop);
    cur = b;
    b.setAttribute('aria-expanded', 'true');
    var r = b.getBoundingClientRect(), w = pop.offsetWidth, h = pop.offsetHeight;
    var vw = document.documentElement.clientWidth, vh = window.innerHeight;
    var left = Math.min(Math.max(8, r.left - 8), vw - w - 8), top = r.bottom + 6;
    if (top + h > vh - 8 && r.top - h - 6 > 8) top = r.top - h - 6;
    pop.style.left = (left + window.scrollX) + 'px';
    pop.style.top = (top + window.scrollY) + 'px';
    hideTip();
  }
  document.addEventListener('click', function (e) {
    var b = e.target.closest && e.target.closest('.bsb');
    if (b) {
      e.stopPropagation(); e.preventDefault();
      if (cur === b) close(false); else open(b);
      return;
    }
    if (!pop) return;
    if (e.target.closest('.bsp-x')) { e.stopPropagation(); close(true); return; }
    if (!e.target.closest('.bsp')) close(false);
  }, true);
  document.addEventListener('keydown', function (e) { if (e.key === 'Escape' && pop) close(true); });
  document.addEventListener('mousemove', function (e) {
    if (pop && !(e.target.closest && e.target.closest('.bsp'))) { e.stopPropagation(); hideTip(); }
  }, true);
  window.addEventListener('resize', function () { close(false); });
})();
