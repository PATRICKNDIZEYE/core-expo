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
      read: "Soma inkuru", empty: "Izindi poromosiyo ziraza vuba.", powered: "Powered by yoInfo",
      scrollHint: "Zamura ujye ku yindi poromosiyo", readPlatform: "Soma amakuru kuri Expo",
      visitPlatform: "Sura Expo kuri telefone", qrSmall: "Sikana ufungure Expo"
    },
    en: {
      eyebrow: "EXPO RWANDA 2026", product: "Product of the day", qr: "Open the Expo guide",
      qrBody: "Scan for Expo deals, updates and directions to every stand.",
      visit: "View this offer", scan: "Scan or tap to open", feed: "Featured Expo offers",
      next: "Next", previous: "Previous", close: "Close", open: "Open Expo offers",
      promoted: "Promoted", deal: "Deal", news: "News", atStand: "Visit the stand",
      read: "Read story", empty: "More Expo offers are coming soon.", powered: "Powered by yoInfo",
      scrollHint: "Swipe up for the next offer", readPlatform: "Read on the Expo guide",
      visitPlatform: "Visit the digital Expo", qrSmall: "Scan to open Expo"
    },
    fr: {
      eyebrow: "EXPO RWANDA 2026", product: "Produit du jour", qr: "Ouvrir le guide Expo",
      qrBody: "Scannez pour découvrir les offres, les actualités et les itinéraires vers chaque stand.",
      visit: "Voir cette offre", scan: "Scannez ou appuyez", feed: "Offres Expo à découvrir",
      next: "Suivant", previous: "Précédent", close: "Fermer", open: "Ouvrir les offres Expo",
      promoted: "Sponsorisé", deal: "Offre", news: "Actualité", atStand: "Voir le stand",
      read: "Lire l'article", empty: "D'autres offres Expo arrivent bientôt.", powered: "Propulsé par yoInfo",
      scrollHint: "Glissez vers le haut pour l'offre suivante", readPlatform: "Lire dans le guide Expo",
      visitPlatform: "Visiter l'Expo numérique", qrSmall: "Scanner pour ouvrir l'Expo"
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

  function track(kind, meta, item) {
    var payload = {kind: kind, expo: expo, session: sessionID, meta: meta || {}};
    var authorID = item && item.author && item.author.id || "";
    if (/^[0-9a-f]{8}-[0-9a-f-]{27}$/i.test(authorID)) payload.exhibitor = authorID;
    if (item && item.standCode) payload.booth = item.standCode;
    var body = JSON.stringify(payload);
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
      index: 0, items: items, viewed: {}, activeItem: null, activeAt: 0, pageBound: false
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
      finishDwell("close");
      state.activeItem = null;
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
        track("widget_click", {id: item && item.id || "intro", kind: item && item.kind || config.introMode, destination: href}, item);
      });
      return a;
    }
    function platformURL(item) {
      var destination;
      try { destination = new URL(config.targetUrl); }
      catch (_) { destination = new URL("https://ritf.yoguide.africa/"); }
      destination.searchParams.set("view", "yoinfo");
      destination.searchParams.set("lang", lang);
      destination.searchParams.set("utm_source", location.hostname || "kt-widget");
      destination.searchParams.set("utm_medium", "widget");
      if (item && item.id && item.kind !== "qr" && item.kind !== "expo") destination.searchParams.set("post", item.id);
      else destination.searchParams.delete("post");
      return destination.href;
    }
    function inlineQR(item) {
      var qrLink = el("a", "yi-inline-qr");
      qrLink.href = platformURL(item);
      qrLink.target = "_blank";
      qrLink.rel = "noopener sponsored";
      var qr = el("img", "");
      var qrDestination = new URL(config.qrUrl);
      qrDestination.searchParams.set("lang", lang);
      if (item && item.id && item.kind !== "qr" && item.kind !== "expo") qrDestination.searchParams.set("post", item.id);
      qr.src = qrDestination.href;
      qr.alt = "Expo Rwanda 2026 QR code";
      qr.loading = "lazy";
      qrLink.appendChild(qr);
      qrLink.appendChild(el("span", "", copy.qrSmall));
      qrLink.addEventListener("click", function () {
        track("widget_click", {id: item && item.id || "expo-qr", kind: "qr", destination: qrLink.href}, item);
      });
      return qrLink;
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
      var introItem = {id: useProduct ? "product-" + product.id : "expo-qr", kind: useProduct ? "product" : "qr"};
      body.appendChild(linkButton(platformURL(introItem), useProduct ? copy.visitPlatform : copy.scan, introItem));
      if (useProduct) body.appendChild(inlineQR(introItem));
      panel.appendChild(body);
    }
    function remember(item, index) {
      if (state.viewed[item.id]) return;
      state.viewed[item.id] = true;
      var raw = storage(localStorage, "get", key + ":seen") || "[]", ids;
      try { ids = JSON.parse(raw); } catch (_) { ids = []; }
      ids = ids.filter(function (id) { return id !== item.id; });
      ids.push(item.id);
      storage(localStorage, "set", key + ":seen", JSON.stringify(ids.slice(-100)));
      track("widget_item_view", {id: item.id, kind: item.kind, promoted: !!item.promoted, position: index + 1}, item);
    }
    function finishDwell(reason) {
      if (!state.activeItem || !state.activeAt) return;
      var elapsed = Math.min(120000, Date.now() - state.activeAt);
      if (elapsed >= 1000) {
        track("widget_item_engage", {id: state.activeItem.id, kind: state.activeItem.kind,
          promoted: !!state.activeItem.promoted, dwellMs: elapsed, reason: reason}, state.activeItem);
      }
      state.activeAt = 0;
    }
    function activate(item, index, cause) {
      if (state.activeItem && state.activeItem.id === item.id) {
        if (!state.activeAt) state.activeAt = Date.now();
        return;
      }
      var previous = state.activeItem;
      finishDwell("scroll");
      state.activeItem = item;
      state.activeAt = Date.now();
      state.index = index;
      remember(item, index);
      if (previous) {
        track("widget_scroll", {from: previous.id, to: item.id, position: index + 1,
          direction: state.items.indexOf(previous) < index ? "down" : "up", cause: cause}, item);
      }
    }
    function createSlide(item, index) {
      var slide = el("article", "yi-slide");
      slide.dataset.index = String(index);
      slide.dataset.id = item.id;
      slide.setAttribute("aria-label", (index + 1) + " / " + state.items.length);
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
      media.appendChild(el("span", "yi-position", (index + 1) + " / " + state.items.length));
      slide.appendChild(media);
      var body = el("div", "yi-body");
      body.appendChild(el("div", "yi-meta", (item.author && item.author.name || "Expo Rwanda") + (item.standCode ? " · " + item.standCode : "")));
      body.appendChild(el("h2", "yi-title", item.title || item.content || copy.feed));
      if (item.content && item.content !== item.title) body.appendChild(el("p", "yi-copy yi-clamp", item.content));
      body.appendChild(linkButton(platformURL(item), item.kind === "news" ? copy.readPlatform : copy.visitPlatform, item));
      body.appendChild(inlineQR(item));
      if (index < state.items.length - 1) body.appendChild(el("div", "yi-more", "⌄"));
      slide.appendChild(body);
      return slide;
    }
    function preload(item) {
      if (!item || !item.imageUrl) return;
      var img = new Image(); img.src = item.imageUrl;
    }
    function renderFeed() {
      var panel = shell("feed");
      header(panel, copy.feed);
      panel.tabIndex = 0;
      if (!state.pageBound) {
        state.pageBound = true;
        window.addEventListener("pagehide", function () { finishDwell("pagehide"); });
        document.addEventListener("visibilitychange", function () {
          if (document.visibilityState === "hidden") finishDwell("hidden");
          else if (state.activeItem && !state.activeAt) state.activeAt = Date.now();
        });
      }
      var stream = el("div", "yi-stream");
      if (!state.items.length) {
        var empty = el("div", "yi-empty");
        empty.appendChild(el("p", "", copy.empty));
        empty.appendChild(linkButton(platformURL({id: "empty", kind: "expo"}), copy.visitPlatform, {id: "empty", kind: "expo"}));
        stream.appendChild(empty);
      } else {
        state.items.forEach(function (item, index) { stream.appendChild(createSlide(item, index)); });
        preload(state.items[0]); preload(state.items[1]);
      }
      panel.appendChild(stream);

      var hint;
      if (state.items.length > 1 && storage(localStorage, "get", key + ":scroll-hint") !== "1") {
        hint = el("div", "yi-scroll-hint");
        hint.appendChild(el("span", "yi-hand", "↑"));
        hint.appendChild(el("strong", "", copy.scrollHint));
        panel.appendChild(hint);
        storage(localStorage, "set", key + ":scroll-hint", "1");
        window.setTimeout(function () { if (hint) hint.classList.add("yi-hidden"); }, 5000);
      }
      function hideHint() { if (hint) hint.classList.add("yi-hidden"); }
      stream.addEventListener("scroll", hideHint, {passive: true, once: true});
      stream.addEventListener("touchmove", hideHint, {passive: true, once: true});
      panel.addEventListener("keydown", function (event) {
        if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return;
        event.preventDefault(); hideHint();
        stream.scrollBy({top: (event.key === "ArrowDown" ? 1 : -1) * stream.clientHeight, behavior: "smooth"});
      });

      var slides = Array.prototype.slice.call(stream.querySelectorAll(".yi-slide"));
      if ("IntersectionObserver" in window) {
        var observer = new IntersectionObserver(function (entries) {
          entries.forEach(function (entry) {
            if (!entry.isIntersecting || entry.intersectionRatio < 0.65) return;
            var index = Number(entry.target.dataset.index);
            activate(state.items[index], index, "scroll");
            preload(state.items[index + 1]);
          });
        }, {root: stream, threshold: [0.65]});
        slides.forEach(function (slide) { observer.observe(slide); });
      } else if (state.items[0]) {
        activate(state.items[0], 0, "open");
        var ticking = false;
        stream.addEventListener("scroll", function () {
          if (ticking) return;
          ticking = true;
          requestAnimationFrame(function () {
            var index = Math.max(0, Math.min(state.items.length - 1, Math.round(stream.scrollTop / stream.clientHeight)));
            activate(state.items[index], index, "scroll"); ticking = false;
          });
        }, {passive: true});
      }
    }

    if (state.mode === "intro") renderIntro(); else renderLauncher();
  }

  function css() {
    return `
      :host{all:initial;color-scheme:light;--magenta:#c1027d;--ink:#201521;--muted:#6f626f;--line:#eadfe8;font-family:Inter,ui-sans-serif,system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif}
      *{box-sizing:border-box}.yi-root{position:fixed;z-index:2147483000;right:18px;bottom:18px;color:var(--ink);font-family:inherit}.yi-panel{position:relative;width:min(390px,calc(100vw - 28px));max-height:min(720px,calc(100vh - 36px));overflow:hidden;border:1px solid rgba(71,24,62,.12);border-radius:24px;background:#fff;box-shadow:0 22px 70px rgba(38,12,34,.24);animation:yi-in .35s cubic-bezier(.2,.8,.2,1)}
      .yi-backdrop{display:none}.yi-header{height:58px;display:flex;align-items:center;gap:10px;padding:10px 12px 10px 16px;background:linear-gradient(115deg,#4b103d,#170f19);color:#fff}.yi-logo{display:block;width:auto;height:26px;max-width:92px;object-fit:contain}.yi-headline{min-width:0;flex:1;font-size:10px;font-weight:900;letter-spacing:.13em;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.yi-close{display:grid;place-items:center;width:36px;height:36px;border:0;border-radius:50%;background:rgba(255,255,255,.12);color:#fff;font:300 27px/1 system-ui;cursor:pointer}.yi-close:hover{background:rgba(255,255,255,.22)}
      .yi-media,.yi-feed-media{position:relative;overflow:hidden;background:linear-gradient(135deg,#fbe8f5,#fff4d8)}.yi-media{height:210px;display:grid;place-items:center}.yi-image{display:block;width:100%;height:100%;object-fit:cover}.yi-qr{width:174px;height:174px;padding:7px;border-radius:16px;background:#fff;box-shadow:0 10px 35px rgba(39,14,34,.16)}.yi-body{padding:18px}.yi-kicker,.yi-meta{display:block;color:var(--magenta);font-size:10px;font-weight:900;letter-spacing:.09em;text-transform:uppercase}.yi-title{margin:7px 0 0;font:900 22px/1.12 inherit;letter-spacing:-.025em;color:var(--ink)}.yi-copy{margin:9px 0 0;color:var(--muted);font-size:13px;line-height:1.55}.yi-clamp{display:-webkit-box;-webkit-box-orient:vertical;-webkit-line-clamp:3;overflow:hidden}.yi-price{display:block;margin-top:9px;font-size:15px}.yi-cta{display:flex;min-height:46px;margin-top:15px;align-items:center;justify-content:center;border-radius:13px;background:var(--magenta);padding:10px 16px;color:#fff;text-decoration:none;font-size:13px;font-weight:900;box-shadow:0 8px 20px rgba(193,2,125,.22)}.yi-cta:hover{background:#a9006d;transform:translateY(-1px)}.yi-inline-qr{display:flex;min-height:42px;margin-top:8px;align-items:center;justify-content:center;gap:9px;border:1px solid var(--line);border-radius:11px;background:#fff;color:#5f5360;text-decoration:none;font-size:10px;font-weight:900}.yi-inline-qr img{width:34px;height:34px;border-radius:4px}.yi-inline-qr:hover{border-color:#d9a8cb;color:var(--magenta)}
      .yi-feed .yi-panel{height:min(720px,calc(100vh - 36px));display:flex;flex-direction:column}.yi-feed .yi-header{flex:0 0 58px}.yi-stream{min-height:0;flex:1;overflow-y:auto;overflow-x:hidden;scroll-snap-type:y mandatory;scroll-behavior:smooth;overscroll-behavior:contain;touch-action:pan-y;scrollbar-width:none}.yi-stream::-webkit-scrollbar{display:none}.yi-slide{position:relative;display:flex;height:100%;min-height:100%;flex-direction:column;overflow:hidden;scroll-snap-align:start;scroll-snap-stop:always;background:#fff}.yi-feed-media{height:42%;min-height:190px;flex:0 0 42%}.yi-slide .yi-body{display:flex;min-height:0;flex:1;flex-direction:column}.yi-slide .yi-title{display:-webkit-box;-webkit-box-orient:vertical;-webkit-line-clamp:2;overflow:hidden}.yi-slide .yi-cta{margin-top:auto}.yi-badge{position:absolute;top:12px;left:12px;border-radius:999px;background:#fff;padding:7px 10px;color:var(--magenta);font-size:9px;font-weight:900;letter-spacing:.08em;text-transform:uppercase;box-shadow:0 4px 15px rgba(31,13,27,.18)}.yi-position{position:absolute;right:12px;top:12px;border-radius:999px;background:rgba(23,15,25,.72);padding:6px 9px;color:#fff;font-size:9px;font-weight:900;backdrop-filter:blur(5px)}.yi-placeholder{display:grid;width:100%;height:100%;place-items:center;background:linear-gradient(135deg,#f7d9ed,#fef2c8);color:#9d086c;font-size:72px;font-weight:900}.yi-more{height:16px;margin-top:5px;text-align:center;color:var(--magenta);font-size:23px;font-weight:900;line-height:16px;animation:yi-nudge 1.5s ease-in-out infinite}.yi-empty{display:grid;height:100%;place-content:center;padding:28px;text-align:center;color:var(--muted)}.yi-scroll-hint{position:absolute;z-index:4;left:50%;bottom:28px;display:flex;max-width:calc(100% - 40px);transform:translateX(-50%);align-items:center;gap:10px;border:1px solid rgba(255,255,255,.2);border-radius:999px;background:rgba(24,12,22,.9);padding:10px 15px;color:#fff;box-shadow:0 10px 35px rgba(24,12,22,.28);font-size:11px;white-space:nowrap;pointer-events:none;transition:opacity .25s,transform .25s}.yi-scroll-hint.yi-hidden{opacity:0;transform:translate(-50%,12px)}.yi-hand{font-size:19px;animation:yi-swipe 1.1s ease-in-out infinite}
      .yi-launch{display:flex;max-width:min(360px,calc(100vw - 28px));min-height:58px;align-items:center;gap:11px;border:0;border-radius:18px;background:linear-gradient(115deg,#4b103d,#c1027d);padding:10px 12px 10px 14px;color:#fff;box-shadow:0 14px 40px rgba(53,13,46,.28);cursor:pointer;animation:yi-in .3s ease}.yi-launch .yi-logo{height:24px}.yi-launch-text{min-width:0;max-width:235px;font-size:12px;font-weight:900;text-align:left;line-height:1.25}.yi-launch-arrow{display:grid;width:30px;height:30px;place-items:center;border-radius:50%;background:rgba(255,255,255,.16);font-weight:900}.yi-launch:hover{transform:translateY(-2px)}
      @keyframes yi-in{from{opacity:0;transform:translateY(16px) scale(.98)}to{opacity:1;transform:none}}
      @keyframes yi-nudge{0%,100%{transform:translateY(-2px);opacity:.45}50%{transform:translateY(3px);opacity:1}}@keyframes yi-swipe{0%,100%{transform:translateY(4px)}50%{transform:translateY(-4px)}}
      @media(max-width:640px){.yi-root{inset:0;right:0;bottom:0;display:flex;align-items:flex-end;justify-content:center;pointer-events:none}.yi-backdrop{display:block;position:absolute;inset:0;background:rgba(24,12,22,.48);backdrop-filter:blur(2px);pointer-events:auto}.yi-panel{width:100%;max-height:min(84vh,740px);border:0;border-radius:24px 24px 0 0;pointer-events:auto;animation:yi-sheet .4s cubic-bezier(.2,.8,.2,1)}.yi-feed .yi-panel{height:min(84vh,740px)}.yi-launcher{inset:auto 10px 10px auto;display:block}.yi-launch{pointer-events:auto}.yi-media{height:min(34vh,260px)}.yi-feed-media{height:40%;min-height:165px;flex-basis:40%}.yi-scroll-hint{bottom:22px}.yi-slide .yi-body{padding:14px 18px}.yi-slide .yi-clamp{-webkit-line-clamp:2}.yi-inline-qr{min-height:38px}.yi-inline-qr img{width:30px;height:30px}@keyframes yi-sheet{from{transform:translateY(100%)}to{transform:none}}}
      @media(prefers-reduced-motion:reduce){.yi-panel,.yi-launch{animation:none;transition:none}}
    `;
  }
})();
