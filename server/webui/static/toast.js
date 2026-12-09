// Lightweight toast notification system for GSBS WebUI.
// Styling lives in app.css (.toast, .toast-error, .toast-warn, .toast-info).
(function () {
  window.gsbs = window.gsbs || {};
  window.gsbs.toast = function (msg, type, durationMs) {
    var c = document.getElementById('toast-container');
    if (!c) return;
    var t = document.createElement('div');
    // Errors/warnings interrupt (assertive); the rest announce politely. The
    // per-toast role is the only live region — the container must NOT also be
    // aria-live or screen readers announce every toast twice.
    t.setAttribute('role', type === 'error' || type === 'warn' ? 'alert' : 'status');
    t.className = 'toast' +
      (type === 'error' ? ' toast-error' : type === 'warn' ? ' toast-warn' : type === 'info' ? ' toast-info' : ' toast-success');
    t.textContent = msg;
    c.appendChild(t);
    requestAnimationFrame(function () { t.classList.add('toast-visible'); });
    var ttl = typeof durationMs === 'number' && durationMs > 0 ? durationMs : 4000;
    setTimeout(function () {
      t.classList.remove('toast-visible');
      setTimeout(function () { if (t.parentNode) t.parentNode.removeChild(t); }, 220);
    }, ttl);
  };
})();

// Update note (layout.html): after the UI changes, say once that a hard
// reload fixes odd formatting from a stale cached stylesheet. Keyed on the
// stylesheet URL's content hash; without storage it stays hidden rather than
// nagging on every page.
(function () {
  function init() {
    var note = document.getElementById('update-note');
    if (!note) return;
    var build = note.getAttribute('data-ui-build') || '';
    if (!build) return;
    try {
      if (localStorage.getItem('gsbs.uiBuild') === build) return;
      // A browser can allow reads but reject writes when its quota is full.
      localStorage.setItem('gsbs.uiBuildProbe', build);
      localStorage.removeItem('gsbs.uiBuildProbe');
    } catch (e) { return; }
    note.hidden = false;
    var btn = note.querySelector('[data-update-dismiss]');
    if (btn) btn.addEventListener('click', function () {
      try { localStorage.setItem('gsbs.uiBuild', build); } catch (e) { /* private mode */ }
      note.hidden = true;
    });
  }
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', init);
  else init();
})();
