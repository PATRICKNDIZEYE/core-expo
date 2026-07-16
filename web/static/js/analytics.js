// Tiny client-side analytics beacon (~1 KB).
//
// Fires POST /a/e whenever:
//   • The page loads with data-a-view="kind" on <body> (or any ancestor).
//     Optional data-a-booth, data-a-exhibitor, data-a-category are picked up.
//   • Any element with data-a-event="kind" is clicked. The same optional
//     data-a-* attributes on that element are included.
//
// The endpoint is idempotent-friendly (server dedupes noisy events at query
// time) and uses navigator.sendBeacon when leaving the page for reliability.
(function () {
  'use strict';

  function payloadFrom(el, kind) {
    var p = { kind: kind };
    var expo = document.body.getAttribute('data-expo');
    var booth = el.getAttribute('data-a-booth');
    var exhibitor = el.getAttribute('data-a-exhibitor');
    var category = el.getAttribute('data-a-category');
    var q = el.getAttribute('data-a-q');
    if (expo) p.expo = expo;
    if (booth) p.booth = booth;
    if (exhibitor) p.exhibitor = exhibitor;
    if (category) p.category = parseInt(category, 10) || 0;
    if (q) p.meta = { q: q };
    return p;
  }

  function consentDeclined() {
    if (/(?:^|;\s*)ritf_consent=essential(?:;|$)/.test(document.cookie)) return true;
    try { return localStorage.getItem('ritfConsent') === 'essential'; } catch (e) { return false; }
  }

  function post(payload, keepalive) {
    if (consentDeclined()) return;
    var body = JSON.stringify(payload);
    if (keepalive && navigator.sendBeacon) {
      var blob = new Blob([body], { type: 'application/json' });
      navigator.sendBeacon('/a/e', blob);
      return;
    }
    fetch('/a/e', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: body,
      credentials: 'same-origin',
      keepalive: !!keepalive,
    }).catch(function () {});
  }

  // ---- page view ----
  function fireView() {
    var host = document.querySelector('[data-a-view]');
    if (!host) return;
    post(payloadFrom(host, host.getAttribute('data-a-view')), false);
  }

  // ---- click delegation ----
  document.addEventListener('click', function (ev) {
    var el = ev.target && ev.target.closest && ev.target.closest('[data-a-event]');
    if (!el) return;
    post(payloadFrom(el, el.getAttribute('data-a-event')), true);
  }, true);

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', fireView);
  } else {
    fireView();
  }
})();
