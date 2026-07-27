(function () {
  "use strict";
  if (window.__yoInfoExpoWidget) return;
  window.__yoInfoExpoWidget = true;

  var script = document.currentScript;
  if (!script || !script.src) return;
  var scriptURL = new URL(script.src, document.baseURI);
  var origin = scriptURL.origin;
  var expo = script.dataset.expo || "ritf";
  var requestedLang = (script.dataset.lang || document.documentElement.lang || "rw").slice(0, 2).toLowerCase();
  var lang = ["rw", "en", "fr"].indexOf(requestedLang) >= 0 ? requestedLang : "rw";
  var key = "yoinfo-widget:" + expo;

  var copy = {
    rw: {
      eyebrow: "EXPO RWANDA 2026", product: "Igicuruzwa cy'umunsi", qr: "Injira muri Expo",
      qrBody: "Sikana ubone amaporomosiyo, amakuru n'aho buri sitandi iherereye.",
      visit: "Reba poromosiyo", scan: "Sikana cyangwa ukande", feed: "Poromosiyo zatoranyijwe",
      next: "Ibikurikira", previous: "Ibyabanje", close: "Funga", open: "Fungura poromosiyo",
      promoted: "Yamamajwe", deal: "Poromosiyo", news: "Amakuru", atStand: "Reba kuri sitandi",
      read: "Soma inkuru", empty: "Izindi poromosiyo ziraza vuba.", powered: "Powered by yoInfo"
    },
    en: {
      eyebrow: "EXPO RWANDA 2026", product: "Product of the day", qr: "Open the Expo guide",
      qrBody: "Scan for Expo deals, updates and directions to every stand.",
      visit: "View this offer", scan: "Scan or tap to open", feed: "Featured Expo offers",
      next: "Next", previous: "Previous", close: "Close", open: "Open Expo offers",
      promoted: "Promoted", deal: "Deal", news: "News", atStand: "Visit the stand",
      read: "Read story", empty: "More Expo offers are coming soon.", powered: "Powered by yoInfo"
    },
    fr: {
      eyebrow: "EXPO RWANDA 2026", product: "Produit du jour", qr: "Ouvrir le guide Expo",
      qrBody: "Scannez pour découvrir les offres, les actualités et les itinéraires vers chaque stand.",
      visit: "Voir cette offre", scan: "Scannez ou appuyez", feed: "Offres Expo à découvrir",
      next: "Suivant", previous: "Précédent", close: "Fermer", open: "Ouvrir les offres Expo",
      promoted: "Sponsorisé", deal: "Offre", news: "Actualité", atStand: "Voir le stand",
      read: "Lire l'article", empty: "D'autres offres Expo arrivent bientôt.", powered: "Propulsé par yoInfo"
    }
  }[lang];

  function storage(area, action, name, value) {
    try {
      if (action === "get") return area.getItem(name);
      if (action === "set") area.setItem(name, value);
    } catch (_) {}
    return null;
  }
  function randomID() {
    if (window.crypto && crypto.getRandomValues) {
      var bytes = new Uint8Array(16);
      crypto.getRandomValues(bytes);
      return Array.prototype.map.call(bytes, function (b) { return b.toString(16).padStart(2, "0"); }).join("");
    }
    return String(Date.now()) + Math.random().toString(36).slice(2);
  }
  var sessionID = storage(localStorage, "get", key + ":session") || randomID();
  storage(localStorage, "set", key + ":session", sessionID);

  function track(kind, meta) {
    var body = JSON.stringify({kind: kind, expo: expo, session: sessionID, meta: meta || {}});
    try {
      fetch(origin + "/a/e", {method: "POST", mode: "cors", credentials: "omit", keepalive: true,
        headers: {"Content-Type": "application/json"}, body: body}).catch(function () {});
    } catch (_) {}
  }

  function hash(text) {
    var h = 2166136261;
    for (var i = 0; i < text.length; i++) {
      h ^= text.charCodeAt(i);
      h = Math.imul(h, 16777619);
    }
    return h >>> 0;
  }
  function safeURL(raw, fallback) {
    try {
      var parsed = new URL(raw, origin);
      if (parsed.protocol === "https:" || parsed.protocol === "http:") return parsed.href;
    } catch (_) {}
    return fallback;
  }
  function ranked(items) {
    var seenRaw = storage(localStorage, "get", key + ":seen") || "[]";
    var seen;
    try { seen = JSON.parse(seenRaw); } catch (_) { seen = []; }
    var seenSet = {};
    seen.slice(-100).forEach(function (id) { seenSet[id] = true; });
    var now = Date.now();
    var scored = items.map(function (item) {
      var ageDays = Math.max(0, (now - new Date(item.createdAt).getTime()) / 86400000);
      var score = (item.promoted ? 1200 : 0) + (item.imageUrl ? 90 : 0) +
        (item.kind === "deal" ? 35 : 0) + Math.max(0, 150 - ageDays * 8) +
        (hash(sessionID + ":" + item.id) % 41);
      return {item: item, score: score, seen: !!seenSet[item.id]};
    });
    scored.sort(function (a, b) { return Number(a.seen) - Number(b.seen) || b.score - a.score; });

    // Fair delivery: avoid adjacent cards from the same advertiser whenever a
    // different author is available. Paid placement still wins the first slot.
    var result = [], lastAuthor = "";
    while (scored.length) {
      var pick = 0;
      for (var i = 0; i < scored.length; i++) {
        var author = scored[i].item.author && scored[i].item.author.id || "editorial";
        if (author !== lastAuthor) { pick = i; break; }
      }
      var chosen = scored.splice(pick, 1)[0].item;
      result.push(chosen);
      lastAuthor = chosen.author && chosen.author.id || "editorial";
    }
    return result;
  }

  Promise.all([
    fetch(origin + "/api/widget/config?expo=" + encodeURIComponent(expo), {mode: "cors", credentials: "omit"}).then(function (r) {
      if (!r.ok) throw new Error("config " + r.status);
      return r.json();
    }),
    fetch(origin + "/api/yoinfo/posts?expo=" + encodeURIComponent(expo), {mode: "cors", credentials: "omit"}).then(function (r) {
      return r.ok ? r.json() : [];
    }).catch(function () { return []; })
  ]).then(function (values) {
    var config = values[0];
    if (!config.enabled) return;
    mount(config, ranked(Array.isArray(values[1]) ? values[1] : []));
  }).catch(function () {
    window.__yoInfoExpoWidget = false;
  });

  function mount(config, items) {
    var host = document.createElement("div");
    host.id = "yoinfo-expo-widget";
    host.setAttribute("data-nosnippet", "");
    var shadow = host.attachShadow({mode: "open"});
    var style = document.createElement("style");
    style.textContent = css();
    shadow.appendChild(style);
    var root = document.createElement("div");
    root.className = "yi-root";
    shadow.appendChild(root);
    document.body.appendChild(host);

    var state = {
      mode: storage(sessionStorage, "get", key + ":collapsed") === "1" ? "launcher" : "intro",
      index: 0, items: items, touchX: 0
    };
    track("widget_impression", {publisher: location.hostname, intro: config.introMode});

    function el(tag, cls, text) {
      var node = document.createElement(tag);
      if (cls) node.className = cls;
      if (text != null) node.textContent = text;
      return node;
    }
    function button(label, cls, action) {
      var node = el("button", cls, label);
      node.type = "button";
      node.addEventListener("click", action);
      return node;
    }
    function logo() {
      var img = el("img", "yi-logo");
      img.src = origin + "/static/img/brand/yoinfo-logo-white.png";
      img.alt = "yoInfo";
      return img;
    }
    function closeButton() {
      var b = button("×", "yi-close", collapse);
      b.setAttribute("aria-label", copy.close);
      return b;
    }
    function shell(kind) {
      root.textContent = "";
      root.className = "yi-root yi-" + kind;
      var backdrop = el("div", "yi-backdrop");
      backdrop.addEventListener("click", collapse);
      root.appendChild(backdrop);
      var panel = el("section", "yi-panel");
      panel.setAttribute("role", kind === "intro" ? "dialog" : "region");
      panel.setAttribute("aria-label", config.labels[lang] || copy.feed);
      root.appendChild(panel);
      return panel;
    }
    function header(panel, title) {
      var h = el("header", "yi-header");
      h.appendChild(logo());
      h.appendChild(el("span", "yi-headline", title));
      h.appendChild(closeButton());
      panel.appendChild(h);
    }
    function collapse() {
      state.mode = "launcher";
      storage(sessionStorage, "set", key + ":collapsed", "1");
      track("widget_dismiss", {from: root.className});
      renderLauncher();
    }
    function renderLauncher() {
      root.textContent = "";
      root.className = "yi-root yi-launcher";
      var label = config.labels[lang] || config.labels.rw || copy.feed;
      var launch = button("", "yi-launch", function () {
        state.mode = "feed";
        track("widget_open", {publisher: location.hostname});
        renderFeed();
      });
      launch.setAttribute("aria-label", copy.open);
      launch.appendChild(logo());
      launch.appendChild(el("span", "yi-launch-text", label));
      launch.appendChild(el("span", "yi-launch-arrow", "↑"));
      root.appendChild(launch);
    }
    function linkButton(href, label, item, cls) {
      var a = el("a", cls || "yi-cta", label);
      a.href = safeURL(href, config.targetUrl);
      a.target = "_blank";
      a.rel = "noopener sponsored";
      a.addEventListener("click", function () {
        track("widget_click", {id: item && item.id || "intro", kind: item && item.kind || config.introMode, destination: href});
      });
      return a;
    }
    function renderIntro() {
      var panel = shell("intro");
      header(panel, copy.eyebrow);
      var product = config.product;
      var useProduct = config.introMode !== "qr" && product && product.product;
      var media = el("div", "yi-media");
      if (useProduct && product.product.imageUrl) {
        var pimg = el("img", "yi-image");
        pimg.src = product.product.imageUrl;
        pimg.alt = product.product.name || "";
        pimg.decoding = "async";
        media.appendChild(pimg);
      } else if (!useProduct) {
        var qr = el("img", "yi-qr");
        qr.src = config.qrUrl;
        qr.alt = "Expo Rwanda 2026 QR code";
        media.appendChild(qr);
      }
      panel.appendChild(media);
      var body = el("div", "yi-body");
      body.appendChild(el("span", "yi-kicker", useProduct ? (product.eyebrow || copy.product) : copy.qr));
      body.appendChild(el("h2", "yi-title", useProduct ? product.product.name : "Expo Rwanda 2026"));
      body.appendChild(el("p", "yi-copy", useProduct ? (product.note || product.product.description || product.exhibitor.name) : copy.qrBody));
      if (useProduct && product.product.price) body.appendChild(el("strong", "yi-price", product.product.price));
      var href = useProduct && product.exhibitor.slug ? origin + "/" + expo + "/e/" + encodeURIComponent(product.exhibitor.slug) : config.targetUrl;
      body.appendChild(linkButton(href, useProduct ? copy.visit : copy.scan, {id: useProduct ? "product-" + product.id : "expo-qr", kind: useProduct ? "product" : "qr"}));
      panel.appendChild(body);
    }
    function remember(item) {
      var raw = storage(localStorage, "get", key + ":seen") || "[]", ids;
      try { ids = JSON.parse(raw); } catch (_) { ids = []; }
      ids = ids.filter(function (id) { return id !== item.id; });
      ids.push(item.id);
      storage(localStorage, "set", key + ":seen", JSON.stringify(ids.slice(-100)));
      track("widget_item_view", {id: item.id, kind: item.kind, promoted: !!item.promoted, position: state.index + 1});
    }
    function primaryLink(item) {
      if (item.links && item.links.length && item.links[0].url) return safeURL(item.links[0].url, config.targetUrl);
      if (item.sourceUrl) return safeURL(item.sourceUrl, config.targetUrl);
      return config.targetUrl;
    }
    function showItem(panel) {
      var old = panel.querySelector(".yi-content");
      if (old) old.remove();
      var content = el("div", "yi-content");
      if (!state.items.length) {
        content.appendChild(el("p", "yi-empty", copy.empty));
        content.appendChild(linkButton(config.targetUrl, copy.scan, {id: "empty", kind: "expo"}));
        panel.appendChild(content);
        return;
      }
      var item = state.items[state.index];
      remember(item);
      var media = el("div", "yi-feed-media");
      if (item.imageUrl) {
        var img = el("img", "yi-image");
        img.src = item.imageUrl; img.alt = ""; img.loading = "eager"; img.decoding = "async";
        media.appendChild(img);
      } else {
        media.appendChild(el("div", "yi-placeholder", (item.author && item.author.name || "Expo").slice(0, 1)));
      }
      var badge = el("span", "yi-badge", item.promoted ? copy.promoted : (item.kind === "news" ? copy.news : copy.deal));
      media.appendChild(badge);
      content.appendChild(media);
      var body = el("div", "yi-body");
      body.appendChild(el("div", "yi-meta", (item.author && item.author.name || "Expo Rwanda") + (item.standCode ? " · " + item.standCode : "")));
      body.appendChild(el("h2", "yi-title", item.title || item.content || copy.feed));
      if (item.content && item.content !== item.title) body.appendChild(el("p", "yi-copy yi-clamp", item.content));
      body.appendChild(linkButton(primaryLink(item), item.kind === "news" ? copy.read : copy.atStand, item));
      content.appendChild(body);
      var nav = el("div", "yi-nav");
      var prev = button("← " + copy.previous, "yi-nav-button", function () { move(-1, panel); });
      prev.disabled = state.items.length < 2;
      nav.appendChild(prev);
      nav.appendChild(el("span", "yi-count", (state.index + 1) + " / " + state.items.length));
      var next = button(copy.next + " →", "yi-nav-button yi-next", function () { move(1, panel); });
      next.disabled = state.items.length < 2;
      nav.appendChild(next);
      body.appendChild(nav);
      panel.appendChild(content);
      preload(state.items[(state.index + 1) % state.items.length]);
    }
    function preload(item) {
      if (!item || !item.imageUrl) return;
      var img = new Image(); img.src = item.imageUrl;
    }
    function move(delta, panel) {
      state.index = (state.index + delta + state.items.length) % state.items.length;
      showItem(panel);
    }
    function renderFeed() {
      var panel = shell("feed");
      header(panel, copy.feed);
      panel.addEventListener("touchstart", function (e) { state.touchX = e.changedTouches[0].clientX; }, {passive: true});
      panel.addEventListener("touchend", function (e) {
        var dx = e.changedTouches[0].clientX - state.touchX;
        if (Math.abs(dx) > 55 && state.items.length > 1) move(dx < 0 ? 1 : -1, panel);
      }, {passive: true});
      showItem(panel);
    }

    if (state.mode === "intro") renderIntro(); else renderLauncher();
  }

  function css() {
    return `
      :host{all:initial;color-scheme:light;--magenta:#c1027d;--ink:#201521;--muted:#6f626f;--line:#eadfe8;font-family:Inter,ui-sans-serif,system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif}
      *{box-sizing:border-box}.yi-root{position:fixed;z-index:2147483000;right:18px;bottom:18px;color:var(--ink);font-family:inherit}.yi-panel{position:relative;width:min(390px,calc(100vw - 28px));max-height:min(720px,calc(100vh - 36px));overflow:hidden;border:1px solid rgba(71,24,62,.12);border-radius:24px;background:#fff;box-shadow:0 22px 70px rgba(38,12,34,.24);animation:yi-in .35s cubic-bezier(.2,.8,.2,1)}
      .yi-backdrop{display:none}.yi-header{height:58px;display:flex;align-items:center;gap:10px;padding:10px 12px 10px 16px;background:linear-gradient(115deg,#4b103d,#170f19);color:#fff}.yi-logo{display:block;width:auto;height:26px;max-width:92px;object-fit:contain}.yi-headline{min-width:0;flex:1;font-size:10px;font-weight:900;letter-spacing:.13em;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.yi-close{display:grid;place-items:center;width:36px;height:36px;border:0;border-radius:50%;background:rgba(255,255,255,.12);color:#fff;font:300 27px/1 system-ui;cursor:pointer}.yi-close:hover{background:rgba(255,255,255,.22)}
      .yi-media,.yi-feed-media{position:relative;overflow:hidden;background:linear-gradient(135deg,#fbe8f5,#fff4d8)}.yi-media{height:210px;display:grid;place-items:center}.yi-feed-media{height:220px}.yi-image{display:block;width:100%;height:100%;object-fit:cover}.yi-qr{width:174px;height:174px;padding:7px;border-radius:16px;background:#fff;box-shadow:0 10px 35px rgba(39,14,34,.16)}.yi-body{padding:18px}.yi-kicker,.yi-meta{display:block;color:var(--magenta);font-size:10px;font-weight:900;letter-spacing:.09em;text-transform:uppercase}.yi-title{margin:7px 0 0;font:900 22px/1.12 inherit;letter-spacing:-.025em;color:var(--ink)}.yi-copy{margin:9px 0 0;color:var(--muted);font-size:13px;line-height:1.55}.yi-clamp{display:-webkit-box;-webkit-box-orient:vertical;-webkit-line-clamp:3;overflow:hidden}.yi-price{display:block;margin-top:9px;font-size:15px}.yi-cta{display:flex;min-height:46px;margin-top:15px;align-items:center;justify-content:center;border-radius:13px;background:var(--magenta);padding:10px 16px;color:#fff;text-decoration:none;font-size:13px;font-weight:900;box-shadow:0 8px 20px rgba(193,2,125,.22)}.yi-cta:hover{background:#a9006d;transform:translateY(-1px)}
      .yi-badge{position:absolute;top:12px;left:12px;border-radius:999px;background:#fff;padding:7px 10px;color:var(--magenta);font-size:9px;font-weight:900;letter-spacing:.08em;text-transform:uppercase;box-shadow:0 4px 15px rgba(31,13,27,.18)}.yi-placeholder{display:grid;width:100%;height:100%;place-items:center;background:linear-gradient(135deg,#f7d9ed,#fef2c8);color:#9d086c;font-size:72px;font-weight:900}.yi-content{max-height:calc(100vh - 94px);overflow-y:auto;overscroll-behavior:contain;scrollbar-width:thin}.yi-empty{margin:0;padding:34px 20px 10px;text-align:center;color:var(--muted)}.yi-nav{display:flex;align-items:center;justify-content:space-between;gap:8px;margin-top:16px;padding-top:14px;border-top:1px solid var(--line)}.yi-nav-button{border:0;background:transparent;padding:7px 0;color:#675b66;font-size:11px;font-weight:800;cursor:pointer}.yi-nav-button:disabled{opacity:.35}.yi-next{color:var(--magenta)}.yi-count{font-size:10px;font-weight:800;color:#9a8e98}
      .yi-launch{display:flex;max-width:min(360px,calc(100vw - 28px));min-height:58px;align-items:center;gap:11px;border:0;border-radius:18px;background:linear-gradient(115deg,#4b103d,#c1027d);padding:10px 12px 10px 14px;color:#fff;box-shadow:0 14px 40px rgba(53,13,46,.28);cursor:pointer;animation:yi-in .3s ease}.yi-launch .yi-logo{height:24px}.yi-launch-text{min-width:0;max-width:235px;font-size:12px;font-weight:900;text-align:left;line-height:1.25}.yi-launch-arrow{display:grid;width:30px;height:30px;place-items:center;border-radius:50%;background:rgba(255,255,255,.16);font-weight:900}.yi-launch:hover{transform:translateY(-2px)}
      @keyframes yi-in{from{opacity:0;transform:translateY(16px) scale(.98)}to{opacity:1;transform:none}}
      @media(max-width:640px){.yi-root{inset:0;right:0;bottom:0;display:flex;align-items:flex-end;justify-content:center;pointer-events:none}.yi-backdrop{display:block;position:absolute;inset:0;background:rgba(24,12,22,.48);backdrop-filter:blur(2px);pointer-events:auto}.yi-panel{width:100%;max-height:min(84vh,740px);border:0;border-radius:24px 24px 0 0;pointer-events:auto;animation:yi-sheet .4s cubic-bezier(.2,.8,.2,1)}.yi-launcher{inset:auto 10px 10px auto;display:block}.yi-launch{pointer-events:auto}.yi-media{height:min(34vh,260px)}.yi-feed-media{height:min(34vh,260px)}.yi-content{max-height:calc(84vh - 58px)}@keyframes yi-sheet{from{transform:translateY(100%)}to{transform:none}}}
      @media(prefers-reduced-motion:reduce){.yi-panel,.yi-launch{animation:none;transition:none}}
    `;
  }
})();
