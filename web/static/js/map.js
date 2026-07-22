// ExpoMap — shared SVG floor-map engine for the public /map page and the
// admin plan. Pan (drag), zoom (wheel / pinch / buttons), fly-to focus,
// search highlighting, fullscreen, plus an optional layout editor that lets
// admins move and resize booths (ExpoMapEditor).
//
// Coordinates: the SVG viewBox is in venue metres with y flipped (world y
// grows north, SVG y grows down), i.e. svgY = -(worldY0 + height).
(function () {
  'use strict';

  function ExpoMap(svg) {
    var init = svg.viewBox.baseVal;
    var orig = { x: init.x, y: init.y, w: init.width, h: init.height };
    var vb = { x: orig.x, y: orig.y, w: orig.w, h: orig.h };
    var minW = orig.w / 30;
    var maxW = orig.w * 2.2;
    var anim = null;
    var moved = 0;

    function apply() {
      svg.setAttribute('viewBox', vb.x + ' ' + vb.y + ' ' + vb.w + ' ' + vb.h);
    }
    function stopAnim() {
      if (anim) { cancelAnimationFrame(anim); anim = null; }
    }
    function worldFrom(clientX, clientY) {
      var r = svg.getBoundingClientRect();
      return {
        x: vb.x + ((clientX - r.left) / r.width) * vb.w,
        y: vb.y + ((clientY - r.top) / r.height) * vb.h,
      };
    }
    function metersPerPixel() {
      return vb.w / svg.getBoundingClientRect().width;
    }
    function zoomAt(cx, cy, factor) {
      stopAnim();
      var nw = Math.min(Math.max(vb.w * factor, minW), maxW);
      var nh = nw * (orig.h / orig.w);
      vb.x = cx - ((cx - vb.x) * nw) / vb.w;
      vb.y = cy - ((cy - vb.y) * nh) / vb.h;
      vb.w = nw;
      vb.h = nh;
      apply();
    }
    function center() {
      return { x: vb.x + vb.w / 2, y: vb.y + vb.h / 2 };
    }

    function animateTo(target, ms) {
      stopAnim();
      var from = { x: vb.x, y: vb.y, w: vb.w, h: vb.h };
      var t0 = performance.now();
      function step(now) {
        var k = Math.min((now - t0) / ms, 1);
        var e = 1 - Math.pow(1 - k, 3); // easeOutCubic
        vb.x = from.x + (target.x - from.x) * e;
        vb.y = from.y + (target.y - from.y) * e;
        vb.w = from.w + (target.w - from.w) * e;
        vb.h = from.h + (target.h - from.h) * e;
        apply();
        if (k < 1) anim = requestAnimationFrame(step);
        else anim = null;
      }
      anim = requestAnimationFrame(step);
    }

    function tileEl(code) {
      return svg.querySelector('.tile[data-code="' + code + '"]');
    }
    function tileBox(code) {
      var g = tileEl(code);
      var rc = g && g.querySelector('rect');
      if (!rc) return null;
      return {
        x: +rc.getAttribute('x'),
        y: +rc.getAttribute('y'),
        w: +rc.getAttribute('width'),
        h: +rc.getAttribute('height'),
      };
    }

    // Fit a box (SVG coords) into the viewport aspect, padded, then fly there.
    function focusBox(b, ms) {
      if (!b) return;
      var ratio = orig.h / orig.w;
      var tw = Math.max(b.w * 1.35, (b.h * 1.35) / ratio);
      tw = Math.min(Math.max(tw, minW * 2.5), maxW);
      var th = tw * ratio;
      animateTo(
        { x: b.x + b.w / 2 - tw / 2, y: b.y + b.h / 2 - th / 2, w: tw, h: th },
        ms || 450
      );
    }
    function focus(code) {
      var b = tileBox(code);
      if (!b) return false;
      // Zoom close enough that one booth fills a comfortable share of screen.
      var ratio = orig.h / orig.w;
      var tw = Math.min(Math.max(b.w * 9, minW * 2.5), orig.w / 2.5);
      var th = tw * ratio;
      animateTo(
        { x: b.x + b.w / 2 - tw / 2, y: b.y + b.h / 2 - th / 2, w: tw, h: th },
        500
      );
      return true;
    }
    function focusCodes(codes) {
      var bb = null;
      (codes || []).forEach(function (c) {
        var b = tileBox(c);
        if (!b) return;
        if (!bb) bb = { x0: b.x, y0: b.y, x1: b.x + b.w, y1: b.y + b.h };
        else {
          bb.x0 = Math.min(bb.x0, b.x);
          bb.y0 = Math.min(bb.y0, b.y);
          bb.x1 = Math.max(bb.x1, b.x + b.w);
          bb.y1 = Math.max(bb.y1, b.y + b.h);
        }
      });
      if (bb) focusBox({ x: bb.x0, y: bb.y0, w: bb.x1 - bb.x0, h: bb.y1 - bb.y0 });
    }

    function highlight(codes) {
      var tiles = svg.querySelectorAll('.tile');
      if (!codes || !codes.length) {
        tiles.forEach(function (t) { t.classList.remove('hl', 'dim'); });
        return;
      }
      var set = {};
      codes.forEach(function (c) { set[c] = 1; });
      tiles.forEach(function (t) {
        var on = set[t.getAttribute('data-code')];
        t.classList.toggle('hl', !!on);
        t.classList.toggle('dim', !on);
      });
    }

    // ---- input: wheel zoom, drag pan, pinch zoom ----
    svg.addEventListener(
      'wheel',
      function (e) {
        e.preventDefault();
        var p = worldFrom(e.clientX, e.clientY);
        zoomAt(p.x, p.y, e.deltaY > 0 ? 1.15 : 1 / 1.15);
      },
      { passive: false }
    );

    var pts = new Map(); // active pointers for pan/pinch
    var pan = null;
    var pinch = null;

    function pinchDist() {
      var a = null, b = null;
      pts.forEach(function (v) { if (!a) a = v; else if (!b) b = v; });
      return Math.hypot(a.x - b.x, a.y - b.y) || 1;
    }
    function pinchMid() {
      var a = null, b = null;
      pts.forEach(function (v) { if (!a) a = v; else if (!b) b = v; });
      return { x: (a.x + b.x) / 2, y: (a.y + b.y) / 2 };
    }

    // NOTE: pointer capture is deferred until a real drag starts. Capturing on
    // pointerdown retargets the trailing `click` to the <svg> root (per the
    // pointer-events spec), which silently killed the tiles' HTMX click —
    // hover tooltips worked but the booth panel never opened.
    svg.addEventListener('pointerdown', function (e) {
      pts.set(e.pointerId, { x: e.clientX, y: e.clientY });
      stopAnim();
      if (pts.size === 2) {
        pan = null;
        var m = pinchMid();
        pinch = { d: pinchDist(), world: worldFrom(m.x, m.y) };
        moved = 999; // a pinch is never a click — safe to capture now
        pts.forEach(function (_, id) {
          try { svg.setPointerCapture(id); } catch (_) {}
        });
      } else if (pts.size === 1) {
        pan = { sx: e.clientX, sy: e.clientY, vx: vb.x, vy: vb.y, captured: false };
        moved = 0;
      }
    });

    svg.addEventListener('pointermove', function (e) {
      if (!pts.has(e.pointerId)) return;
      pts.set(e.pointerId, { x: e.clientX, y: e.clientY });
      if (pinch && pts.size === 2) {
        var nd = pinchDist();
        moved = 999; // a pinch is never a click
        zoomAt(pinch.world.x, pinch.world.y, pinch.d / nd);
        pinch.d = nd;
        return;
      }
      if (!pan) return;
      var r = svg.getBoundingClientRect();
      var dx = e.clientX - pan.sx;
      var dy = e.clientY - pan.sy;
      moved = Math.max(moved, Math.abs(dx) + Math.abs(dy));
      if (!pan.captured && moved > 6) {
        pan.captured = true;
        try { svg.setPointerCapture(e.pointerId); } catch (_) {}
      }
      vb.x = pan.vx - (dx / r.width) * vb.w;
      vb.y = pan.vy - (dy / r.height) * vb.h;
      apply();
    });

    function endPtr(e) {
      pts.delete(e.pointerId);
      if (pts.size < 2) pinch = null;
      if (pts.size === 0) pan = null;
      try { svg.releasePointerCapture(e.pointerId); } catch (_) {}
    }
    svg.addEventListener('pointerup', endPtr);
    svg.addEventListener('pointercancel', endPtr);

    // A real drag/pinch should not fire the tile's HTMX click.
    svg.addEventListener(
      'click',
      function (e) {
        if (moved > 6) { e.stopPropagation(); e.preventDefault(); }
      },
      true
    );

    function toggleFullscreen(container) {
      if (document.fullscreenElement === container) {
        document.exitFullscreen();
        return false;
      }
      if (container.requestFullscreen) {
        container.requestFullscreen();
        return true;
      }
      // iOS Safari: emulate with a fixed-position class.
      container.classList.toggle('map-fs');
      return container.classList.contains('map-fs');
    }

    return {
      svg: svg,
      apply: apply,
      viewBox: function () { return vb; },
      original: function () { return orig; },
      worldFrom: worldFrom,
      metersPerPixel: metersPerPixel,
      zoomIn: function () { var c = center(); zoomAt(c.x, c.y, 1 / 1.3); },
      zoomOut: function () { var c = center(); zoomAt(c.x, c.y, 1.3); },
      reset: function () {
        animateTo({ x: orig.x, y: orig.y, w: orig.w, h: orig.h }, 350);
      },
      focus: focus,
      focusCodes: focusCodes,
      focusBox: focusBox,
      highlight: highlight,
      clearHighlight: function () { highlight(null); },
      tileEl: tileEl,
      tileBox: tileBox,
      toggleFullscreen: toggleFullscreen,
    };
  }

  // ---- Layout editor (admin): drag booths to move, corner handle to resize.
  // onSave(code, world) must return a Promise; on rejection the tile reverts.
  // world = { x0, y0, x1, y1 } in venue metres (y up).
  function ExpoMapEditor(svg, map, opts) {
    opts = opts || {};
    var snap = opts.snap || 0.5;
    var minSize = opts.minSize || 1;
    var maxSize = opts.maxSize || 60;
    var enabled = false;
    var sel = null; // selected .tile <g>
    var handle = null; // resize handle <rect>
    var drag = null;
    var suppressClick = false;

    var SVGNS = 'http://www.w3.org/2000/svg';

    function snapV(v) { return Math.round(v / snap) * snap; }
    function rectOf(g) { return g.querySelector('rect'); }
    function textOf(g) { return g.querySelector('text'); }

    function geo(g) {
      var rc = rectOf(g);
      return {
        x: +rc.getAttribute('x'),
        y: +rc.getAttribute('y'),
        w: +rc.getAttribute('width'),
        h: +rc.getAttribute('height'),
      };
    }
    function setGeo(g, b) {
      var rc = rectOf(g);
      rc.setAttribute('x', b.x);
      rc.setAttribute('y', b.y);
      rc.setAttribute('width', b.w);
      rc.setAttribute('height', b.h);
      var tx = textOf(g);
      if (tx) {
        tx.setAttribute('x', b.x + b.w / 2);
        tx.setAttribute('y', b.y + b.h / 2);
      }
      placeHandle();
    }
    function toWorld(b) {
      return { x0: b.x, y0: -(b.y + b.h), x1: b.x + b.w, y1: -b.y };
    }

    function placeHandle() {
      if (!sel || !handle) return;
      var b = geo(sel);
      var s = Math.min(Math.max(Math.min(b.w, b.h) * 0.35, 0.7), 1.6);
      handle.setAttribute('x', b.x + b.w - s / 2);
      handle.setAttribute('y', b.y + b.h - s / 2);
      handle.setAttribute('width', s);
      handle.setAttribute('height', s);
    }
    function select(g) {
      if (sel) sel.classList.remove('sel');
      sel = g;
      if (!sel) {
        if (handle) { handle.remove(); handle = null; }
        return;
      }
      sel.classList.add('sel');
      if (!handle) {
        handle = document.createElementNS(SVGNS, 'rect');
        handle.setAttribute('class', 'edit-handle');
        handle.setAttribute('rx', '0.15');
        svg.appendChild(handle);
      }
      placeHandle();
    }

    function onDown(e) {
      if (!enabled) return;
      var t = e.target;
      if (handle && t === handle) {
        drag = { mode: 'resize', start: geo(sel), sx: e.clientX, sy: e.clientY, mpp: map.metersPerPixel(), changed: false };
      } else {
        var g = t.closest && t.closest('.tile');
        if (!g) { select(null); return; } // background → let engine pan
        select(g);
        drag = { mode: 'move', start: geo(g), sx: e.clientX, sy: e.clientY, mpp: map.metersPerPixel(), changed: false };
      }
      e.stopPropagation();
      try { svg.setPointerCapture(e.pointerId); } catch (_) {}
    }
    function onMove(e) {
      if (!enabled || !drag || !sel) return;
      var dx = (e.clientX - drag.sx) * drag.mpp;
      var dy = (e.clientY - drag.sy) * drag.mpp;
      var s = drag.start;
      var b;
      if (drag.mode === 'move') {
        b = { x: snapV(s.x + dx), y: snapV(s.y + dy), w: s.w, h: s.h };
      } else {
        b = {
          x: s.x,
          y: s.y,
          w: Math.min(Math.max(snapV(s.w + dx), minSize), maxSize),
          h: Math.min(Math.max(snapV(s.h + dy), minSize), maxSize),
        };
      }
      if (b.x !== s.x || b.y !== s.y || b.w !== s.w || b.h !== s.h) drag.changed = true;
      setGeo(sel, b);
      e.stopPropagation();
    }
    function onUp(e) {
      if (!enabled || !drag) return;
      var d = drag;
      drag = null;
      e.stopPropagation();
      if (!d.changed || !sel) return;
      suppressClick = true; // the drag's trailing click must not open the panel
      var g = sel;
      var code = g.getAttribute('data-code');
      var revert = d.start;
      Promise.resolve(opts.onSave(code, toWorld(geo(g)))).catch(function () {
        setGeo(g, revert);
      });
    }

    // Capture phase so the editor wins over the engine's pan handlers.
    svg.addEventListener('pointerdown', onDown, true);
    svg.addEventListener('pointermove', onMove, true);
    svg.addEventListener('pointerup', onUp, true);
    svg.addEventListener(
      'click',
      function (e) {
        if (suppressClick) {
          suppressClick = false;
          e.stopPropagation();
          e.preventDefault();
        }
      },
      true
    );

    return {
      enable: function () { enabled = true; svg.classList.add('editing'); },
      disable: function () {
        enabled = false;
        drag = null;
        select(null);
        svg.classList.remove('editing');
      },
      isEnabled: function () { return enabled; },
    };
  }

  window.ExpoMap = ExpoMap;
  window.ExpoMapEditor = ExpoMapEditor;
})();
