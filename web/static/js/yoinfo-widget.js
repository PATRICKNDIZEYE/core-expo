(function () {
  "use strict";
  if (window.__yoInfoExpoWidget) return;
  window.__yoInfoExpoWidget = true;

  var script = document.currentScript;
  if (!script || !script.src) return;
  var scriptURL = new URL(script.src, document.baseURI);
  var origin = scriptURL.origin;
  var expo = script.dataset.expo || "ritf";
  // The publisher experience is intentionally Kinyarwanda-first for RITF.
  // Content retains the wording supplied by its author, while all navigation,
  // guidance and campaign language stays consistent in Kinyarwanda.
  var lang = "rw";
  var key = "yoinfo-widget:" + expo;

  var copy = {
    eyebrow: "EXPO RWANDA 2026", product: "Igicuruzwa cy'umunsi", feed: "PROMOSIYO ZA EXPO",
    close: "Funga", open: "Fungura poromosiyo za Expo",
    promoted: "PROMOSIYO YIHARIYE", deal: "PROMOSIYO",
    empty: "Izindi poromosiyo zidasanzwe za Expo ziraza vuba.",
    scrollHint: "Zamura ubone indi poromosiyo", visitPlatform: "REBA IYI POROMOSIYO",
    welcome: "Menya poromosiyo n'ibiciro byihariye biboneka muri Expo.",
    productBody: "Igicuruzwa cyatoranyijwe uyu munsi. Kirebe kuri Expo utagucikwa.",
    offerLine: "IBICIRO BYIHARIYE · MURI EXPO", featuredLine: "NTUCIKWE N'IYI POROMOSIYO",
    openExpo: "REBA PROMOSIYO"
  };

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
    meta = meta || {};
    if (!meta.publisher) meta.publisher = location.hostname || "embedded";
    if (!meta.source) meta.source = "widget-" + (location.hostname || "embedded");
    if (item && item.title) meta.title = String(item.title).slice(0, 160);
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
        Math.max(0, 150 - ageDays * 8) +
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

  function promotionItems(items) {
    return items.filter(function (item) { return item && item.kind === "deal"; });
  }

  function promotionFeed(config, items) {
    var deals = ranked(promotionItems(items));
    var featured = config.product;
    if (!featured || !featured.product) return deals;
    deals.unshift({
      id: "product-" + featured.id,
      kind: "deal",
      promoted: true,
      title: featured.product.name,
      content: copy.productBody,
      imageUrl: featured.product.imageUrl,
      standCode: featured.booth,
      author: {name: featured.exhibitor && featured.exhibitor.name || "Expo Rwanda"}
    });
    return deals;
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
    mount(config, promotionFeed(config, Array.isArray(values[1]) ? values[1] : []));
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
    function ritfLogo() {
      var img = el("img", "yi-ritf-logo");
      try { img.src = new URL("/icons/ritf/android-chrome-512x512.png", config.targetUrl).href; }
      catch (_) { img.src = origin + "/static/img/ritf-2026-share-v1.png"; }
      img.alt = "Rwanda International Trade Fair";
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
    function header(panel) {
      var h = el("header", "yi-header");
      var yoInfoExpo = el("div", "yi-yoinfo-expo");
      yoInfoExpo.appendChild(logo());
      yoInfoExpo.appendChild(el("strong", "yi-expo-chip", "EXPO"));
      h.appendChild(yoInfoExpo);
      var identity = el("div", "yi-identity");
      identity.appendChild(el("strong", "yi-expo-name", copy.feed));
      identity.appendChild(el("span", "yi-headline", copy.eyebrow));
      h.appendChild(identity);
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
      var launch = button("", "yi-launch", function () {
        state.mode = "feed";
        track("widget_open", {publisher: location.hostname});
        renderFeed();
      });
      launch.setAttribute("aria-label", copy.open);
      launch.appendChild(ritfLogo());
      var launchCopy = el("span", "yi-launch-copy");
      launchCopy.appendChild(el("strong", "yi-launch-title", copy.eyebrow));
      launchCopy.appendChild(el("span", "yi-launch-text", copy.feed));
      launch.appendChild(launchCopy);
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
    function renderIntro() {
      var panel = shell("intro");
      header(panel);
      var product = config.product;
      var useProduct = config.introMode !== "qr" && product && product.product;
      var media = el("div", "yi-media");
      if (useProduct && product.product.imageUrl) {
        var pimg = el("img", "yi-image");
        pimg.src = product.product.imageUrl;
        pimg.alt = product.product.name || "";
        pimg.decoding = "async";
        media.appendChild(pimg);
      } else {
        var expoImage = el("img", "yi-image");
        expoImage.src = origin + "/static/img/hero/ritf-experience-v1.jpg";
        expoImage.alt = "Expo Rwanda 2026";
        expoImage.decoding = "async";
        media.appendChild(expoImage);
      }
      media.appendChild(el("strong", "yi-event-ribbon", copy.eyebrow));
      panel.appendChild(media);
      var body = el("div", "yi-body");
      body.appendChild(el("span", "yi-kicker", useProduct ? copy.product : copy.feed));
      body.appendChild(el("h2", "yi-title", useProduct ? product.product.name : "Expo Rwanda 2026"));
      body.appendChild(el("p", "yi-copy", useProduct ? copy.productBody : copy.welcome));
      if (useProduct && product.product.price) body.appendChild(el("strong", "yi-price", product.product.price));
      var introItem = {id: useProduct ? "product-" + product.id : "expo-home", kind: useProduct ? "product" : "expo"};
      body.appendChild(linkButton(platformURL(introItem), useProduct ? copy.visitPlatform : copy.openExpo, introItem));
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
      if (item.promoted) slide.classList.add("yi-promoted");
      if (item.presentation === "kt_package") slide.classList.add("yi-kt-package");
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
      var badge = el("span", item.promoted ? "yi-badge yi-badge-featured" : "yi-badge", item.promoted ? copy.promoted : copy.deal);
      media.appendChild(badge);
      media.appendChild(el("strong", "yi-event-ribbon", copy.eyebrow));
      media.appendChild(el("span", "yi-position", (index + 1) + " / " + state.items.length));
      slide.appendChild(media);
      var body = el("div", "yi-body");
      body.appendChild(el("strong", "yi-offer-line", item.promoted ? copy.featuredLine : copy.offerLine));
      body.appendChild(el("div", "yi-meta", (item.author && item.author.name || "Expo Rwanda") + (item.standCode ? " · " + item.standCode : "")));
      body.appendChild(el("h2", "yi-title", item.title || item.content || copy.feed));
      if (item.content && item.content !== item.title) body.appendChild(el("p", "yi-copy yi-clamp", item.content));
      body.appendChild(linkButton(platformURL(item), copy.visitPlatform + "  →", item));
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
      header(panel);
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
      .yi-backdrop{display:none}.yi-header{height:72px;display:flex;align-items:center;gap:11px;padding:9px 11px;background:linear-gradient(115deg,#24111f,#54123f 58%,#7a164f);color:#fff}.yi-ritf-logo{display:block;width:48px;height:48px;flex:0 0 48px;border-radius:50%;background:#fff;object-fit:cover;box-shadow:0 4px 18px rgba(0,0,0,.2)}.yi-yoinfo-expo{display:flex;min-width:76px;flex:0 0 76px;flex-direction:column;align-items:flex-start;gap:3px}.yi-yoinfo-expo .yi-logo{height:22px;max-width:76px;opacity:1}.yi-expo-chip{border-radius:999px;background:#ffc66d;padding:2px 7px;color:#3c132f;font-size:8px;font-weight:950;letter-spacing:.18em;line-height:1.3}.yi-identity{display:flex;min-width:0;flex:1;flex-direction:column;gap:4px;border-left:1px solid rgba(255,255,255,.18);padding-left:11px}.yi-expo-name{color:#fff;font-size:12px;font-weight:950;letter-spacing:.06em;line-height:1;white-space:nowrap}.yi-headline{min-width:0;color:#ffc66d;font-size:9px;font-weight:850;letter-spacing:.07em;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.yi-logo{display:block;width:auto;height:18px;max-width:58px;object-fit:contain;opacity:.92}.yi-close{display:grid;place-items:center;width:32px;height:32px;flex:0 0 32px;border:0;border-radius:50%;background:rgba(255,255,255,.12);color:#fff;font:300 25px/1 system-ui;cursor:pointer}.yi-close:hover{background:rgba(255,255,255,.22)}
      .yi-media,.yi-feed-media{position:relative;overflow:hidden;background:linear-gradient(135deg,#fbe8f5,#fff4d8)}.yi-media{height:220px;display:grid;place-items:center}.yi-image{display:block;width:100%;height:100%;object-fit:cover;transition:transform .6s cubic-bezier(.2,.8,.2,1)}.yi-feed-media::after{position:absolute;z-index:1;inset:38% 0 0;content:"";background:linear-gradient(to bottom,transparent,rgba(24,8,20,.68));pointer-events:none}.yi-slide:hover .yi-image{transform:scale(1.025)}.yi-event-ribbon{position:absolute;z-index:2;left:12px;bottom:12px;border:1px solid rgba(255,198,109,.55);border-radius:999px;background:rgba(31,13,27,.88);padding:8px 11px;color:#ffc66d;font-size:10px;font-weight:950;letter-spacing:.09em;box-shadow:0 5px 18px rgba(0,0,0,.2);backdrop-filter:blur(7px)}.yi-body{padding:18px}.yi-offer-line{display:block;margin-bottom:7px;color:#b00070;font-size:9px;font-weight:950;letter-spacing:.12em}.yi-kicker,.yi-meta{display:block;color:var(--magenta);font-size:10px;font-weight:900;letter-spacing:.09em;text-transform:uppercase}.yi-title{margin:7px 0 0;font:900 22px/1.12 inherit;letter-spacing:-.025em;color:var(--ink)}.yi-copy{margin:9px 0 0;color:var(--muted);font-size:13px;line-height:1.55}.yi-clamp{display:-webkit-box;-webkit-box-orient:vertical;-webkit-line-clamp:3;overflow:hidden}.yi-price{display:block;margin-top:9px;font-size:15px}.yi-cta{display:flex;min-height:48px;margin-top:15px;align-items:center;justify-content:center;border-radius:14px;background:linear-gradient(105deg,#a60069,#d00587);padding:10px 16px;color:#fff;text-decoration:none;font-size:13px;font-weight:950;letter-spacing:.02em;box-shadow:0 9px 22px rgba(193,2,125,.24)}.yi-cta:hover{background:#a9006d;transform:translateY(-1px)}.yi-promoted .yi-cta{background:linear-gradient(105deg,#72104f,#d20585 58%,#ee7b27);box-shadow:0 10px 26px rgba(193,2,125,.32);animation:yi-offer-glow 2.6s ease-in-out infinite}.yi-promoted .yi-offer-line{color:#d26119}
      .yi-feed .yi-panel{height:min(720px,calc(100vh - 36px));display:flex;flex-direction:column}.yi-feed .yi-header{flex:0 0 72px}.yi-stream{min-height:0;flex:1;overflow-y:auto;overflow-x:hidden;scroll-snap-type:y mandatory;scroll-behavior:smooth;overscroll-behavior:contain;touch-action:pan-y;scrollbar-width:none}.yi-stream::-webkit-scrollbar{display:none}.yi-slide{position:relative;display:flex;height:100%;min-height:100%;flex-direction:column;overflow:hidden;scroll-snap-align:start;scroll-snap-stop:always;background:#fff}.yi-feed-media{height:46%;min-height:210px;flex:0 0 46%}.yi-slide .yi-body{display:flex;min-height:0;flex:1;flex-direction:column}.yi-slide .yi-title{display:-webkit-box;-webkit-box-orient:vertical;-webkit-line-clamp:2;overflow:hidden}.yi-slide .yi-cta{margin-top:auto}.yi-badge{position:absolute;z-index:2;top:12px;left:12px;border-radius:999px;background:#fff;padding:7px 10px;color:var(--magenta);font-size:9px;font-weight:950;letter-spacing:.08em;text-transform:uppercase;box-shadow:0 4px 15px rgba(31,13,27,.18)}.yi-badge-featured{border:1px solid rgba(255,214,144,.75);background:linear-gradient(105deg,#45102f,#a81268);color:#ffd690}.yi-position{position:absolute;z-index:2;right:12px;top:12px;border-radius:999px;background:rgba(23,15,25,.72);padding:6px 9px;color:#fff;font-size:9px;font-weight:900;backdrop-filter:blur(5px)}.yi-placeholder{display:grid;width:100%;height:100%;place-items:center;background:linear-gradient(135deg,#f7d9ed,#fef2c8);color:#9d086c;font-size:72px;font-weight:900}.yi-more{height:16px;margin-top:5px;text-align:center;color:var(--magenta);font-size:23px;font-weight:900;line-height:16px;animation:yi-nudge 1.5s ease-in-out infinite}.yi-empty{display:grid;height:100%;place-content:center;padding:28px;text-align:center;color:var(--muted)}.yi-scroll-hint{position:absolute;z-index:4;left:50%;bottom:28px;display:flex;max-width:calc(100% - 40px);transform:translateX(-50%);align-items:center;gap:10px;border:1px solid rgba(255,255,255,.2);border-radius:999px;background:rgba(24,12,22,.9);padding:10px 15px;color:#fff;box-shadow:0 10px 35px rgba(24,12,22,.28);font-size:11px;white-space:nowrap;pointer-events:none;transition:opacity .25s,transform .25s}.yi-scroll-hint.yi-hidden{opacity:0;transform:translate(-50%,12px)}.yi-hand{font-size:19px;animation:yi-swipe 1.1s ease-in-out infinite}
      .yi-slide.yi-kt-package{background:linear-gradient(180deg,#f7f3ee,#fff 58%,#fffaf5)}.yi-kt-package .yi-feed-media{height:59%;min-height:280px;flex-basis:59%;background:#f7f3ee}.yi-kt-package .yi-feed-media::after{inset:auto 0 0;height:15%;background:linear-gradient(to bottom,transparent,rgba(38,22,13,.12))}.yi-kt-package .yi-image{object-fit:contain;object-position:center}.yi-kt-package .yi-badge,.yi-kt-package .yi-event-ribbon{display:none}.yi-kt-package .yi-body{border-top:1px solid #eee2d8;background:linear-gradient(145deg,#fff,#fff8f1);padding:15px 18px 16px}.yi-kt-package .yi-offer-line{margin-bottom:5px;color:#cf612a}.yi-kt-package .yi-meta{color:#8b4d2c}.yi-kt-package .yi-title{margin-top:5px;color:#241812;font-size:21px}.yi-kt-package .yi-copy{margin-top:6px;color:#74645b;font-size:12px;line-height:1.4;-webkit-line-clamp:2}.yi-kt-package .yi-cta{min-height:44px;margin-top:10px;border-radius:12px;background:linear-gradient(105deg,#b84416,#df6c2d);box-shadow:0 9px 22px rgba(207,97,42,.24)}.yi-kt-package .yi-more{color:#cf612a}
      .yi-launch{display:flex;max-width:min(360px,calc(100vw - 28px));min-height:68px;align-items:center;gap:11px;border:0;border-radius:20px;background:linear-gradient(110deg,#261120,#641346 70%,#a11a65);padding:8px 12px 8px 9px;color:#fff;box-shadow:0 15px 42px rgba(53,13,46,.3);cursor:pointer;animation:yi-in .3s ease}.yi-launch .yi-ritf-logo{width:50px;height:50px;flex-basis:50px}.yi-launch-copy{display:flex;min-width:0;flex:1;flex-direction:column;gap:4px;text-align:left}.yi-launch-title{color:#ffc66d;font-size:12px;font-weight:950;letter-spacing:.08em;white-space:nowrap}.yi-launch-text{min-width:0;max-width:235px;font-size:11px;font-weight:800;line-height:1.2}.yi-launch-arrow{display:grid;width:32px;height:32px;flex:0 0 32px;place-items:center;border-radius:50%;background:rgba(255,255,255,.16);font-weight:900}.yi-launch:hover{transform:translateY(-2px)}
      @keyframes yi-in{from{opacity:0;transform:translateY(16px) scale(.98)}to{opacity:1;transform:none}}@keyframes yi-offer-glow{0%,100%{box-shadow:0 10px 24px rgba(193,2,125,.25)}50%{box-shadow:0 11px 30px rgba(231,100,36,.42)}}
      @keyframes yi-nudge{0%,100%{transform:translateY(-2px);opacity:.45}50%{transform:translateY(3px);opacity:1}}@keyframes yi-swipe{0%,100%{transform:translateY(4px)}50%{transform:translateY(-4px)}}
      @media(max-width:640px){.yi-root{inset:0;right:0;bottom:0;display:flex;align-items:flex-end;justify-content:center;pointer-events:none}.yi-backdrop{display:block;position:absolute;inset:0;background:rgba(24,12,22,.48);backdrop-filter:blur(2px);pointer-events:auto}.yi-panel{width:100%;max-height:min(84vh,740px);border:0;border-radius:24px 24px 0 0;pointer-events:auto;animation:yi-sheet .4s cubic-bezier(.2,.8,.2,1)}.yi-feed .yi-panel{height:min(84vh,740px)}.yi-launcher{inset:auto 10px 10px auto;display:block}.yi-launch{pointer-events:auto}.yi-header{padding-inline:10px 8px}.yi-yoinfo-expo{min-width:68px;flex-basis:68px}.yi-yoinfo-expo .yi-logo{height:20px;max-width:68px}.yi-expo-name{font-size:10px}.yi-headline{font-size:8px}.yi-media{height:min(34vh,260px)}.yi-feed-media{height:44%;min-height:185px;flex-basis:44%}.yi-kt-package .yi-feed-media{height:59%;min-height:260px;flex-basis:59%}.yi-scroll-hint{bottom:22px}.yi-slide .yi-body{padding:14px 18px}.yi-slide .yi-clamp{-webkit-line-clamp:2}.yi-slide.yi-kt-package .yi-body{padding:13px 18px 15px}@keyframes yi-sheet{from{transform:translateY(100%)}to{transform:none}}}
      @media(prefers-reduced-motion:reduce){.yi-panel,.yi-launch{animation:none;transition:none}}
    `;
  }
})();
