// Shared hand-drawn annotation renderer used identically by both the
// Wails Balsamiq desktop editor (index.html) and headless CLI export (render.html).
(function (global) {
  'use strict';

  function resolveFontStack() {
    return '"VirgilLatin", "ZCOOLKuaiLe", "Segoe Print", "Comic Sans MS", "Yu Gothic", "Malgun Gothic", "Segoe UI", cursive, sans-serif';
  }

  function hexToRgba(hex, alpha) {
    const clean = (hex || '#C93B2B').replace('#', '').trim();
    let r = 201, g = 59, b = 43;
    if (clean.length === 3) {
      r = parseInt(clean[0] + clean[0], 16);
      g = parseInt(clean[1] + clean[1], 16);
      b = parseInt(clean[2] + clean[2], 16);
    } else if (clean.length >= 6) {
      r = parseInt(clean.slice(0, 2), 16);
      g = parseInt(clean.slice(2, 4), 16);
      b = parseInt(clean.slice(4, 6), 16);
    }
    return `rgba(${r}, ${g}, ${b}, ${alpha})`;
  }

  function getFrameLayout(doc) {
    const w = doc.canvas.width || 1280;
    const h = doc.canvas.height || 800;
    const frame = (doc.canvas.frame || 'none').toLowerCase();
    if (frame === 'paper') {
      const pad = doc.canvas.padding > 0 ? doc.canvas.padding : 36;
      return {
        totalW: w + pad * 2,
        totalH: h + pad * 2,
        offsetX: pad,
        offsetY: pad,
        headerH: 0,
        frame: 'paper',
      };
    }
    if (frame === 'browser') {
      const pad = doc.canvas.padding > 0 ? doc.canvas.padding : 36;
      const headerH = 40;
      return {
        totalW: w + pad * 2,
        totalH: h + pad * 2 + headerH,
        offsetX: pad,
        offsetY: pad + headerH,
        headerH,
        frame: 'browser',
      };
    }
    return { totalW: w, totalH: h, offsetX: 0, offsetY: 0, headerH: 0, frame: 'none' };
  }

  function measureLabelBox(ctx, label, themeFont) {
    const fontSize = label.fontSize || 24;
    const fontFamily = resolveFontStack(label.fontFamily || themeFont || 'hand');
    ctx.save();
    ctx.font = `400 ${fontSize}px ${fontFamily}`;
    const lines = String(label.text || '').split('\n');
    let maxW = 0;
    for (const line of lines) {
      const m = ctx.measureText(line || ' ');
      if (m.width > maxW) maxW = m.width;
    }
    ctx.restore();

    const style = label.style || 'sticky-paper';
    const padX = style === 'plain' || style === 'halo'
      ? Math.max(10, Math.round(fontSize * 0.25))
      : (style === 'pill' ? Math.max(22, Math.round(fontSize * 0.75)) : Math.max(20, Math.round(fontSize * 0.55)));
    const padY = style === 'plain' || style === 'halo'
      ? Math.max(8, Math.round(fontSize * 0.2))
      : Math.max(12, Math.round(fontSize * 0.35));
    const lineH = fontSize * 1.38;
    const w = Math.max(maxW + padX * 2, fontSize * 2.4);
    const h = Math.max(lines.length, 1) * lineH + padY * 2;
    return {
      x: label.x,
      y: label.y,
      w,
      h,
      padX,
      padY,
      lineH,
      lines,
      fontSize,
      fontFamily,
    };
  }

  function rayBoxEdge(cx, cy, hx, hy, dx, dy) {
    if (Math.abs(dx) < 1e-6 && Math.abs(dy) < 1e-6) return { x: cx, y: cy };
    const tx = Math.abs(dx) > 1e-6 ? hx / Math.abs(dx) : Infinity;
    const ty = Math.abs(dy) > 1e-6 ? hy / Math.abs(dy) : Infinity;
    const t = Math.min(tx, ty);
    return { x: cx + dx * t, y: cy + dy * t };
  }

  function computeArrowAnchors(labelBox, targetBox) {
    const lcx = labelBox.x + labelBox.w / 2;
    const lcy = labelBox.y + labelBox.h / 2;
    const tcx = targetBox.x + targetBox.w / 2;
    const tcy = targetBox.y + targetBox.h / 2;
    const from = rayBoxEdge(lcx, lcy, labelBox.w / 2 + 4, labelBox.h / 2 + 4, tcx - lcx, tcy - lcy);
    const to = rayBoxEdge(tcx, tcy, targetBox.w / 2 + 7, targetBox.h / 2 + 7, lcx - tcx, lcy - tcy);
    return { from, to };
  }

  function seededRand(seed, idx) {
    const x = Math.sin((seed || 1337) * 12.9898 + idx * 78.233) * 43758.5453;
    return x - Math.floor(x);
  }

  // Multi-segment organic hand-inked contour: breaks each side into gentle wrist-drawn arcs
  // so edges have unmistakable sketchbook life without harsh rough.js broken corners.
  function traceOrganicRect(ctx, x, y, w, h, r, seed, wobble) {
    const rad = Math.min(r, w / 2, h / 2);
    const wb = Math.max(0, Math.min(4.2, wobble || 0));
    const j = (i, scale = 1) => (seededRand(seed, i) - 0.5) * 2 * wb * scale;

    // Slight per-corner natural hand asymmetry
    const rTL = Math.max(2, Math.min(w / 2, h / 2, rad + j(11, 0.7)));
    const rTR = Math.max(2, Math.min(w / 2, h / 2, rad + j(12, 0.7)));
    const rBR = Math.max(2, Math.min(w / 2, h / 2, rad + j(13, 0.7)));
    const rBL = Math.max(2, Math.min(w / 2, h / 2, rad + j(14, 0.7)));

    const x0 = x + j(1, 0.45), y0 = y + j(2, 0.45);
    const x1 = x + w + j(3, 0.45), y1 = y + h + j(4, 0.45);

    const drawWavySegment = (ax, ay, bx, by, segSeed) => {
      const len = Math.hypot(bx - ax, by - ay);
      if (len < 24 || wb < 0.15) {
        ctx.lineTo(bx, by);
        return;
      }
      const nx = -(by - ay) / len;
      const ny = (bx - ax) / len;
      const segs = len > 180 ? 3 : 2;
      let px = ax, py = ay;
      for (let s = 1; s <= segs; s++) {
        const t = s / segs;
        const ex = ax + (bx - ax) * t + (s < segs ? nx * j(segSeed + s * 3, 0.72) : 0);
        const ey = ay + (by - ay) * t + (s < segs ? ny * j(segSeed + s * 3 + 1, 0.72) : 0);
        const cx = (px + ex) / 2 + nx * j(segSeed + s * 3 + 2, 1.05);
        const cy = (py + ey) / 2 + ny * j(segSeed + s * 3 + 5, 1.05);
        ctx.quadraticCurveTo(cx, cy, ex, ey);
        px = ex;
        py = ey;
      }
    };

    ctx.beginPath();
    ctx.moveTo(x0 + rTL, y0);
    drawWavySegment(x0 + rTL, y0, x1 - rTR, y0, 20);
    ctx.quadraticCurveTo(x1 + j(51, 0.35), y0 + j(52, 0.35), x1, y0 + rTR);
    drawWavySegment(x1, y0 + rTR, x1, y1 - rBR, 40);
    ctx.quadraticCurveTo(x1 + j(53, 0.35), y1 + j(54, 0.35), x1 - rBR, y1);
    drawWavySegment(x1 - rBR, y1, x0 + rBL, y1, 60);
    ctx.quadraticCurveTo(x0 + j(55, 0.35), y1 + j(56, 0.35), x0, y1 - rBL);
    drawWavySegment(x0, y1 - rBL, x0, y0 + rTL, 80);
    ctx.quadraticCurveTo(x0 + j(57, 0.35), y0 + j(58, 0.35), x0 + rTL, y0);
    ctx.closePath();
  }

  // Expressive two-pass hand-inked marker border:
  // 1) Primary confident hand-drawn ink contour
  // 2) Light secondary sketchbook echo + subtle natural pen-stroke overlap at corners
  function strokeHandInkedRect(ctx, x, y, w, h, r, color, lineWidth, seed, roughness, opts = {}) {
    const rough = Math.max(0.2, roughness == null ? 1.4 : roughness);
    const wb = Math.min(3.8, rough * 1.65);

    ctx.save();
    ctx.lineCap = 'round';
    ctx.lineJoin = 'round';

    // Primary confident felt-pen contour
    traceOrganicRect(ctx, x, y, w, h, r, seed, wb);
    ctx.strokeStyle = color;
    ctx.lineWidth = lineWidth;
    ctx.stroke();

    // Secondary delicate sketch echo (gives authentic hand-drawn depth without messy clutter)
    if (rough >= 0.45) {
      const off = Math.min(2.2, 0.75 + rough * 0.55);
      const dx = (seededRand(seed, 91) - 0.5) * off;
      const dy = (seededRand(seed, 92) - 0.5) * off;
      traceOrganicRect(ctx, x + dx, y + dy, w, h, r, seed + 19, wb * 1.18);
      ctx.strokeStyle = hexToRgba(color, opts.echoAlpha || 0.42);
      ctx.lineWidth = Math.max(1.15, lineWidth * 0.48);
      ctx.stroke();

      // Tiny authentic hand-drawn corner overshoot flicks (like a real pen lifting off paper)
      if (!opts.noOvershoot && w > 54 && h > 28) {
        const flick = Math.min(9, Math.max(4.5, lineWidth * 2.1));
        const rad = Math.min(r, w / 2, h / 2);
        ctx.strokeStyle = hexToRgba(color, 0.65);
        ctx.lineWidth = Math.max(1.3, lineWidth * 0.58);
        // Subtle pen start/end overlap near top-left & bottom-right
        ctx.beginPath();
        ctx.moveTo(x + rad - flick * 0.45, y + (seededRand(seed, 95) - 0.5) * 1.8);
        ctx.quadraticCurveTo(x + rad + flick * 0.7, y - 0.8, x + rad + flick * 1.9, y + (seededRand(seed, 96) - 0.5) * 1.5);
        ctx.stroke();

        ctx.beginPath();
        ctx.moveTo(x + w - rad + flick * 0.35, y + h + (seededRand(seed, 97) - 0.5) * 1.6);
        ctx.quadraticCurveTo(x + w - rad - flick * 0.7, y + h + 0.9, x + w - rad - flick * 1.8, y + h + (seededRand(seed, 98) - 0.5) * 1.4);
        ctx.stroke();
      }
    }
    ctx.restore();
  }

  function drawRoundedRectPath(ctx, x, y, w, h, r) {
    const rad = Math.min(r, w / 2, h / 2);
    ctx.beginPath();
    ctx.moveTo(x + rad, y);
    ctx.lineTo(x + w - rad, y);
    ctx.quadraticCurveTo(x + w, y, x + w, y + rad);
    ctx.lineTo(x + w, y + h - rad);
    ctx.quadraticCurveTo(x + w, y + h, x + w - rad, y + h);
    ctx.lineTo(x + rad, y + h);
    ctx.quadraticCurveTo(x, y + h, x, y + h - rad);
    ctx.lineTo(x, y + rad);
    ctx.quadraticCurveTo(x, y, x + rad, y);
    ctx.closePath();
  }

  function roundedRectSVGPath(x, y, w, h, r) {
    const rad = Math.min(r, w / 2, h / 2);
    return [
      `M ${x + rad} ${y}`,
      `L ${x + w - rad} ${y}`,
      `Q ${x + w} ${y} ${x + w} ${y + rad}`,
      `L ${x + w} ${y + h - rad}`,
      `Q ${x + w} ${y + h} ${x + w - rad} ${y + h}`,
      `L ${x + rad} ${y + h}`,
      `Q ${x} ${y + h} ${x} ${y + h - rad}`,
      `L ${x} ${y + rad}`,
      `Q ${x} ${y} ${x + rad} ${y}`,
      'Z',
    ].join(' ');
  }

  function drawFrameBackdrop(ctx, rc, doc, layout) {
    if (layout.frame === 'none') return;

    // Warm paper background matching handraw-client aesthetic
    ctx.save();
    ctx.fillStyle = '#F6F3EC';
    ctx.fillRect(0, 0, layout.totalW, layout.totalH);

    // Subtle paper dot grid
    ctx.fillStyle = 'rgba(30, 27, 24, 0.06)';
    for (let y = 16; y < layout.totalH; y += 20) {
      for (let x = 16; x < layout.totalW; x += 20) {
        ctx.fillRect(x, y, 1.5, 1.5);
      }
    }

    const boxX = layout.offsetX;
    const boxY = layout.frame === 'browser' ? layout.offsetY - layout.headerH : layout.offsetY;
    const boxW = doc.canvas.width;
    const boxH = doc.canvas.height + layout.headerH;

    // Soft drop shadow beneath screenshot card
    ctx.shadowColor = 'rgba(34, 27, 20, 0.14)';
    ctx.shadowBlur = 26;
    ctx.shadowOffsetY = 10;
    ctx.fillStyle = '#FFFDF9';
    drawRoundedRectPath(ctx, boxX, boxY, boxW, boxH, 10);
    ctx.fill();
    ctx.restore();

    if (layout.frame === 'browser') {
      ctx.save();
      ctx.fillStyle = '#EFEAE0';
      drawRoundedRectPath(ctx, boxX, boxY, boxW, layout.headerH + 8, 10);
      ctx.fill();
      ctx.restore();

      // Three hand-drawn traffic-light dots
      rc.circle(boxX + 20, boxY + 20, 10, { fill: '#D95B43', fillStyle: 'solid', stroke: '#1E1B18', strokeWidth: 1.2, roughness: 1.2, seed: 101 });
      rc.circle(boxX + 38, boxY + 20, 10, { fill: '#E8B84B', fillStyle: 'solid', stroke: '#1E1B18', strokeWidth: 1.2, roughness: 1.2, seed: 102 });
      rc.circle(boxX + 56, boxY + 20, 10, { fill: '#5B9A68', fillStyle: 'solid', stroke: '#1E1B18', strokeWidth: 1.2, roughness: 1.2, seed: 103 });

      // Hand-drawn URL bar
      const barW = Math.min(460, boxW - 140);
      const barX = boxX + (boxW - barW) / 2;
      rc.path(roundedRectSVGPath(barX, boxY + 8, barW, 24, 6), {
        fill: '#FFFDF9',
        fillStyle: 'solid',
        stroke: 'rgba(30,27,24,0.35)',
        strokeWidth: 1.2,
        roughness: 0.9,
        seed: 104,
      });
      const titleText = doc.canvas.title || (doc.source && (doc.source.url || doc.source.windowTitle)) || 'handraw-mark';
      ctx.save();
      ctx.fillStyle = '#6E655B';
      ctx.font = `400 13px ${resolveFontStack('kai')}`;
      ctx.textAlign = 'center';
      ctx.textBaseline = 'middle';
      ctx.fillText(titleText.slice(0, 56), barX + barW / 2, boxY + 20);
      ctx.restore();
    }
  }

  function drawFrameBorder(ctx, rc, doc, layout) {
    if (layout.frame === 'none') return;
    const boxX = layout.offsetX;
    const boxY = layout.frame === 'browser' ? layout.offsetY - layout.headerH : layout.offsetY;
    const boxW = doc.canvas.width;
    const boxH = doc.canvas.height + layout.headerH;
    rc.path(roundedRectSVGPath(boxX, boxY, boxW, boxH, 10), {
      stroke: 'rgba(30, 27, 24, 0.45)',
      strokeWidth: 1.8,
      roughness: 1.1,
      seed: 109,
    });
    if (layout.frame === 'browser') {
      rc.line(boxX, layout.offsetY, boxX + boxW, layout.offsetY, {
        stroke: 'rgba(30, 27, 24, 0.25)',
        strokeWidth: 1.3,
        roughness: 0.9,
        seed: 110,
      });
    }
  }

  const stickerImgCache = new Map();
  const assetLoadedListeners = new Set();

  function onAssetLoaded(fn) {
    if (typeof fn === 'function') assetLoadedListeners.add(fn);
  }

  function getCachedStickerImage(src) {
    if (!src) return null;
    const cached = stickerImgCache.get(src);
    if (cached) return cached.complete && cached.naturalWidth > 0 ? cached : null;
    const img = new Image();
    img.crossOrigin = 'anonymous';
    img.onload = () => {
      assetLoadedListeners.forEach(fn => { try { fn(); } catch {} });
    };
    img.src = src;
    stickerImgCache.set(src, img);
    return img.complete && img.naturalWidth > 0 ? img : null;
  }

  function preloadStickerImage(src) {
    if (!src) return Promise.resolve();
    let img = stickerImgCache.get(src);
    if (img && img.complete && img.naturalWidth > 0) {
      return typeof img.decode === 'function' ? img.decode().catch(() => {}) : Promise.resolve();
    }
    return new Promise((resolve) => {
      let settled = false;
      const done = () => {
        if (settled) return;
        settled = true;
        clearTimeout(timer);
        resolve();
      };
      const timer = setTimeout(done, 8000);
      if (!img) {
        img = new Image();
        img.crossOrigin = 'anonymous';
        stickerImgCache.set(src, img);
      }
      const onLoad = () => {
        assetLoadedListeners.forEach(fn => { try { fn(); } catch {} });
        if (typeof img.decode === 'function') {
          img.decode().catch(() => {}).finally(done);
        } else {
          done();
        }
      };
      img.addEventListener('load', onLoad, { once: true });
      img.addEventListener('error', done, { once: true });
      if (!img.src) {
        img.src = src;
      } else if (img.complete) {
        if (img.naturalWidth > 0) onLoad();
        else done();
      }
    });
  }

  async function preloadDocumentAssets(doc) {
    const anns = (doc && Array.isArray(doc.annotations)) ? doc.annotations : [];
    const seen = new Set();
    const tasks = [];
    for (const a of anns) {
      if (!a || a.type !== 'sticker' || !a.imageData) continue;
      if (seen.has(a.imageData)) continue;
      seen.add(a.imageData);
      tasks.push(preloadStickerImage(a.imageData));
    }
    if (tasks.length > 0) {
      await Promise.all(tasks);
    }
  }

  function drawCornerStepBadge(ctx, rc, x, y, num, fillColor, seed) {
    const n = parseInt(num, 10);
    if (!n || n <= 0) return;
    const r = 15.5;
    ctx.save();
    ctx.shadowColor = 'rgba(30, 27, 24, 0.24)';
    ctx.shadowBlur = 8;
    ctx.shadowOffsetY = 2;
    rc.circle(x, y, r * 2, {
      fill: fillColor || '#C93B2B',
      fillStyle: 'solid',
      stroke: '#FFFDF9',
      strokeWidth: 2.6,
      roughness: 1.15,
      seed: (seed || 1000) + 73,
    });
    ctx.restore();
    ctx.save();
    ctx.fillStyle = '#FFFDF9';
    ctx.font = `700 ${n >= 10 ? 15 : 17}px ${resolveFontStack('marker')}`;
    ctx.textAlign = 'center';
    ctx.textBaseline = 'middle';
    ctx.fillText(String(n), x, y + 1);
    ctx.restore();
  }

  function drawSketchArrow(ctx, rc, arrow, opts) {
    const { from, to, control, style = 'curved', head = 'sketch-filled' } = arrow;
    const color = opts.color;
    const sw = Math.max(2, opts.strokeWidth || 4.8);
    const roughness = opts.roughness;
    const seed = opts.seed;

    const rOpts = {
      stroke: color,
      strokeWidth: sw,
      roughness,
      bowing: 1.2,
      seed,
    };

    let tangentAngle = Math.atan2(to.y - from.y, to.x - from.x);

    if (style === 'curved' && control) {
      const pts = [];
      const steps = 4;
      for (let i = 0; i <= steps; i++) {
        const t = i / steps;
        const inv = 1 - t;
        const x = inv * inv * from.x + 2 * inv * t * control.x + t * t * to.x;
        const y = inv * inv * from.y + 2 * inv * t * control.y + t * t * to.y;
        pts.push([x, y]);
      }
      rc.curve(pts, { ...rOpts, bowing: 0.7, roughness: Math.min(1.35, roughness) });
      tangentAngle = Math.atan2(to.y - control.y, to.x - control.x);
    } else if (style === 'elbow') {
      const midX = control ? control.x : to.x;
      const midY = control ? control.y : from.y;
      rc.linearPath([[from.x, from.y], [midX, midY], [to.x, to.y]], rOpts);
      tangentAngle = Math.atan2(to.y - midY, to.x - midX);
    } else {
      rc.line(from.x, from.y, to.x, to.y, rOpts);
    }

    if (head === 'none') return;

    const drawTip = (tip, angle, seedOff) => {
      const headLen = Math.max(25, sw * 5.6);
      const spread = 0.54; // ~31 degrees for bold, prominent arrowhead
      const x1 = tip.x - headLen * Math.cos(angle - spread);
      const y1 = tip.y - headLen * Math.sin(angle - spread);
      const x2 = tip.x - headLen * Math.cos(angle + spread);
      const y2 = tip.y - headLen * Math.sin(angle + spread);

      if (head === 'sketch-filled') {
        rc.polygon([[tip.x, tip.y], [x1, y1], [x2, y2]], {
          stroke: color,
          strokeWidth: Math.max(2.2, sw * 0.85),
          fill: color,
          fillStyle: 'solid',
          roughness: roughness * 0.75,
          seed: seed + seedOff,
        });
      } else {
        rc.line(tip.x, tip.y, x1, y1, { stroke: color, strokeWidth: sw * 1.12, roughness: roughness * 0.85, seed: seed + seedOff });
        rc.line(tip.x, tip.y, x2, y2, { stroke: color, strokeWidth: sw * 1.12, roughness: roughness * 0.85, seed: seed + seedOff + 12 });
      }
    };

    drawTip(to, tangentAngle, 17);
    if (head === 'sketch-both') {
      let startAngle = Math.atan2(from.y - to.y, from.x - to.x);
      if (style === 'curved' && control) {
        startAngle = Math.atan2(from.y - control.y, from.x - control.x);
      } else if (style === 'elbow') {
        const midX = control ? control.x : to.x;
        const midY = control ? control.y : from.y;
        startAngle = Math.atan2(from.y - midY, from.x - midX);
      }
      drawTip(from, startAngle, 41);
    }
  }

  function drawTargetHighlight(ctx, rc, targetBox, kind, opts) {
    if (!targetBox || kind === 'none') return;
    const pad = 5;
    const x = targetBox.x - pad;
    const y = targetBox.y - pad;
    const w = targetBox.w + pad * 2;
    const h = targetBox.h + pad * 2;

    if (kind === 'ellipse') {
      rc.ellipse(x + w / 2, y + h / 2, w + 14, h + 12, {
        stroke: opts.color,
        strokeWidth: opts.strokeWidth,
        fill: hexToRgba(opts.color, 0.08),
        fillStyle: 'solid',
        roughness: opts.roughness,
        seed: opts.seed + 3,
      });
      return;
    }
    if (kind === 'underline') {
      const uy = targetBox.y + targetBox.h + 4;
      rc.line(targetBox.x - 4, uy, targetBox.x + targetBox.w + 4, uy, {
        stroke: opts.color,
        strokeWidth: opts.strokeWidth * 1.15,
        roughness: opts.roughness * 1.1,
        seed: opts.seed + 3,
      });
      rc.line(targetBox.x, uy + 5, targetBox.x + targetBox.w - 2, uy + 4, {
        stroke: opts.color,
        strokeWidth: opts.strokeWidth * 0.75,
        roughness: opts.roughness * 1.2,
        seed: opts.seed + 5,
      });
      return;
    }
    if (kind === 'rect') {
      rc.rectangle(x, y, w, h, {
        stroke: opts.color,
        strokeWidth: opts.strokeWidth,
        fill: hexToRgba(opts.color, 0.08),
        fillStyle: 'solid',
        roughness: opts.roughness,
        seed: opts.seed + 3,
      });
      return;
    }
    // Default: expressive two-pass hand-inked target round-rect
    ctx.save();
    traceOrganicRect(ctx, x, y, w, h, 10, opts.seed + 3, Math.min(3.4, (opts.roughness || 1.4) * 1.55));
    ctx.fillStyle = hexToRgba(opts.color, 0.08);
    ctx.fill();
    ctx.restore();
    strokeHandInkedRect(ctx, x, y, w, h, 10, opts.color, Math.max(2.3, opts.strokeWidth * 0.82), opts.seed + 3, opts.roughness);
  }

  function drawHandwrittenLabel(ctx, rc, label, opts, themeFont) {
    if (!label || !label.text) return null;
    const m = measureLabelBox(ctx, label, themeFont);
    const style = label.style || 'sticky-paper';
    const color = opts.color;
    const rough = opts.roughness == null ? 1.4 : opts.roughness;
    const wobble = Math.min(3.5, Math.max(0.6, rough * 1.55));

    ctx.save();
    if (style === 'sticky-paper') {
      const r = 11;
      // Subtle organic tilt for authentic hand-pasted sketchbook feel
      const tilt = (seededRand(opts.seed + 41, 7) - 0.5) * 0.018;
      const cx = m.x + m.w / 2;
      const cy = m.y + m.h / 2;
      ctx.save();
      ctx.translate(cx, cy);
      ctx.rotate(tilt);
      ctx.translate(-cx, -cy);

      // 1. Hand-cut offset zine shadow
      ctx.save();
      traceOrganicRect(ctx, m.x + 4, m.y + 5, m.w, m.h, r, opts.seed + 41, wobble);
      ctx.fillStyle = hexToRgba(color, 0.16);
      ctx.fill();
      ctx.restore();

      // 2. Warm cotton paper fill with gentle gradient
      ctx.save();
      ctx.shadowColor = 'rgba(30, 27, 24, 0.10)';
      ctx.shadowBlur = 10;
      ctx.shadowOffsetY = 3;
      traceOrganicRect(ctx, m.x, m.y, m.w, m.h, r, opts.seed + 41, wobble);
      const paperGrad = ctx.createLinearGradient(m.x, m.y, m.x, m.y + m.h);
      paperGrad.addColorStop(0, '#FFFDF8');
      paperGrad.addColorStop(1, '#FFF5DF');
      ctx.fillStyle = paperGrad;
      ctx.fill();
      ctx.restore();

      // 3. Expressive two-pass hand-inked marker border with natural pen overshoot
      strokeHandInkedRect(
        ctx, m.x, m.y, m.w, m.h, r,
        color,
        Math.max(2.3, Math.min(3.6, (opts.strokeWidth || 4.2) * 0.60)),
        opts.seed + 41,
        rough
      );
      ctx.restore();
    } else if (style === 'pill') {
      const r = m.h / 2;
      const tilt = (seededRand(opts.seed + 41, 9) - 0.5) * 0.016;
      const cx = m.x + m.w / 2;
      const cy = m.y + m.h / 2;
      ctx.save();
      ctx.translate(cx, cy);
      ctx.rotate(tilt);
      ctx.translate(-cx, -cy);

      // Offset dark ink shadow + organic capsule fill
      ctx.save();
      traceOrganicRect(ctx, m.x + 3, m.y + 4, m.w, m.h, r, opts.seed + 41, wobble * 0.78);
      ctx.fillStyle = 'rgba(30, 27, 24, 0.22)';
      ctx.fill();
      ctx.restore();

      ctx.save();
      traceOrganicRect(ctx, m.x, m.y, m.w, m.h, r, opts.seed + 41, wobble * 0.78);
      ctx.fillStyle = color;
      ctx.fill();
      ctx.restore();

      // Expressive hand-sketched inner cream stitch ring (dashed + organic wobble)
      if (m.w > 22 && m.h > 16) {
        ctx.save();
        traceOrganicRect(ctx, m.x + 3.8, m.y + 3.8, m.w - 7.6, m.h - 7.6, Math.max(4, r - 3.8), opts.seed + 53, wobble * 0.85);
        ctx.strokeStyle = 'rgba(255, 253, 249, 0.58)';
        ctx.lineWidth = 1.45;
        ctx.lineCap = 'round';
        ctx.setLineDash([7, 4.5]);
        ctx.stroke();
        ctx.restore();
      }
      ctx.restore();
    }

    ctx.font = `400 ${m.fontSize}px ${m.fontFamily}`;
    ctx.textBaseline = 'middle';
    const align = label.align || 'center';
    ctx.textAlign = align;

    let textX = m.x + m.w / 2;
    if (align === 'left') textX = m.x + m.padX;
    if (align === 'right') textX = m.x + m.w - m.padX;

    for (let i = 0; i < m.lines.length; i++) {
      const ly = m.y + m.padY + m.lineH * (i + 0.5);
      const line = m.lines[i];
      if (style === 'halo') {
        ctx.save();
        ctx.lineJoin = 'round';
        ctx.miterLimit = 2;
        ctx.lineWidth = Math.max(5.5, m.fontSize * 0.25);
        ctx.strokeStyle = '#FFFDF9';
        ctx.shadowColor = 'rgba(30, 27, 24, 0.16)';
        ctx.shadowBlur = 6;
        ctx.shadowOffsetY = 2;
        ctx.strokeText(line, textX, ly);
        ctx.restore();
        ctx.fillStyle = color;
        ctx.fillText(line, textX, ly);
      } else if (style === 'pill') {
        ctx.fillStyle = '#FFFDF9';
        ctx.fillText(line, textX, ly);
      } else {
        ctx.fillStyle = color;
        ctx.fillText(line, textX, ly);
      }
    }
    ctx.restore();
    return m;
  }

  function drawRedact(ctx, rc, bgImage, doc, rect, redactStyle, opts) {
    if (!rect || rect.w <= 2 || rect.h <= 2) return;
    const style = redactStyle || 'mosaic';
    if (style === 'ink-bar') {
      rc.rectangle(rect.x, rect.y, rect.w, rect.h, {
        fill: '#1E1B18',
        fillStyle: 'solid',
        stroke: '#1E1B18',
        strokeWidth: 2,
        roughness: 1.6,
        seed: opts.seed,
      });
      return;
    }

    const bgW = bgImage ? (bgImage.naturalWidth || bgImage.width || 0) : 0;
    const bgH = bgImage ? (bgImage.naturalHeight || bgImage.height || 0) : 0;
    if (bgW > 0 && bgH > 0) {
      const scaleX = bgW / (doc.canvas.width || bgW);
      const scaleY = bgH / (doc.canvas.height || bgH);
      const block = style === 'blur' ? 8 : 12;
      const smallW = Math.max(2, Math.round(rect.w / block));
      const smallH = Math.max(2, Math.round(rect.h / block));
      const tmp = document.createElement('canvas');
      tmp.width = smallW;
      tmp.height = smallH;
      const tctx = tmp.getContext('2d');
      tctx.drawImage(
        bgImage,
        rect.x * scaleX, rect.y * scaleY, rect.w * scaleX, rect.h * scaleY,
        0, 0, smallW, smallH
      );
      ctx.save();
      ctx.imageSmoothingEnabled = style === 'blur';
      ctx.drawImage(tmp, 0, 0, smallW, smallH, rect.x, rect.y, rect.w, rect.h);
      ctx.restore();
    } else {
      ctx.save();
      ctx.fillStyle = '#2E2A26';
      ctx.fillRect(rect.x, rect.y, rect.w, rect.h);
      ctx.restore();
    }
  }

  function wrapCanvasText(ctx, text, maxW) {
    const paragraphs = String(text || '').split('\n');
    const out = [];
    for (const para of paragraphs) {
      if (!para) { out.push(''); continue; }
      let line = '';
      for (const ch of para) {
        const test = line + ch;
        if (ctx.measureText(test).width > maxW && line.length > 0) {
          out.push(line);
          line = ch;
        } else {
          line = test;
        }
      }
      if (line) out.push(line);
    }
    return out;
  }

  function drawStickyNote(ctx, rc, a, opts, themeFont) {
    const r = a.rect;
    if (!r || r.w < 20 || r.h < 20) return;
    const paletteMap = {
      yellow: { top: '#FFFBE6', bot: '#FEF0B8', border: '#D4A843', tape: 'rgba(217, 169, 64, 0.34)' },
      pink:   { top: '#FFF5F9', bot: '#FCE0EE', border: '#D47B9E', tape: 'rgba(212, 123, 158, 0.32)' },
      green:  { top: '#F4FDF6', bot: '#D7F8E2', border: '#54A876', tape: 'rgba(84, 168, 118, 0.30)' },
      blue:   { top: '#F3F8FF', bot: '#D8E9FE', border: '#5B93D6', tape: 'rgba(91, 147, 214, 0.30)' },
      paper:  { top: '#FFFDF8', bot: '#F8F1E1', border: '#BBA98F', tape: 'rgba(187, 169, 143, 0.34)' },
    };
    const pal = paletteMap[a.fill] || paletteMap.yellow;
    const isTransparent = a.fill === 'transparent';
    const rough = opts.roughness == null ? 1.4 : opts.roughness;
    const wobble = Math.min(3.4, Math.max(0.6, rough * 1.55));
    const rad = 11;

    ctx.save();
    if (!isTransparent) {
      // 1. Offset editorial paper shadow
      ctx.save();
      traceOrganicRect(ctx, r.x + 5, r.y + 6, r.w, r.h, rad, opts.seed, wobble);
      ctx.fillStyle = 'rgba(30, 27, 24, 0.12)';
      ctx.fill();
      ctx.restore();

      // 2. Tactile pastel stationery fill
      ctx.save();
      ctx.shadowColor = 'rgba(30, 27, 24, 0.13)';
      ctx.shadowBlur = 14;
      ctx.shadowOffsetY = 4;
      traceOrganicRect(ctx, r.x, r.y, r.w, r.h, rad, opts.seed, wobble);
      const grad = ctx.createLinearGradient(r.x, r.y, r.x, r.y + r.h);
      grad.addColorStop(0, pal.top);
      grad.addColorStop(1, pal.bot);
      ctx.fillStyle = grad;
      ctx.fill();
      ctx.restore();

      // 3. Soft hand-drawn notebook ruling lines
      ctx.save();
      traceOrganicRect(ctx, r.x, r.y, r.w, r.h, rad, opts.seed, wobble);
      ctx.clip();
      const lineStep = Math.max(28, ((a.label && a.label.fontSize) || 26) * 1.42);
      ctx.strokeStyle = 'rgba(30, 27, 24, 0.055)';
      ctx.lineWidth = 1.1;
      for (let ly = r.y + 26 + lineStep; ly < r.y + r.h - 14; ly += lineStep) {
        ctx.beginPath();
        ctx.moveTo(r.x + 14, ly);
        ctx.quadraticCurveTo(r.x + r.w / 2, ly + (seededRand(opts.seed, ly) - 0.5) * 1.8, r.x + r.w - 14, ly);
        ctx.stroke();
      }
      ctx.restore();

      // 4. Expressive two-pass hand-inked note border with subtle pen overshoot
      strokeHandInkedRect(ctx, r.x, r.y, r.w, r.h, rad, pal.border, 2.3, opts.seed, rough, { echoAlpha: 0.45 });

      // 5. Hand-torn translucent washi tape strip at top edge
      const tapeW = Math.min(84, Math.max(48, r.w * 0.28));
      const tapeH = 16;
      const hw = tapeW / 2, hh = tapeH / 2;
      ctx.save();
      ctx.translate(r.x + r.w / 2, r.y + 1);
      ctx.rotate(-0.03);
      ctx.beginPath();
      ctx.moveTo(-hw + 2, -hh);
      ctx.lineTo(hw - 1, -hh + 0.5);
      ctx.lineTo(hw + 2, -hh + 4.5);
      ctx.lineTo(hw - 1.5, 0);
      ctx.lineTo(hw + 1.5, hh - 4);
      ctx.lineTo(hw - 2, hh);
      ctx.lineTo(-hw + 1, hh - 0.5);
      ctx.lineTo(-hw - 2, hh - 4.5);
      ctx.lineTo(-hw + 1.5, 0);
      ctx.lineTo(-hw - 1.5, -hh + 4);
      ctx.closePath();
      ctx.fillStyle = pal.tape;
      ctx.fill();
      ctx.strokeStyle = 'rgba(255, 255, 255, 0.5)';
      ctx.lineWidth = 1;
      ctx.stroke();
      ctx.restore();
    }

    // Wrapped handwritten text inside note
    const text = (a.label && a.label.text) || '';
    if (text) {
      const fontSize = (a.label && a.label.fontSize) || 26;
      const fontFamily = resolveFontStack((a.label && a.label.fontFamily) || themeFont || 'hand');
      const padX = isTransparent ? 10 : 16;
      const padTop = isTransparent ? 10 : 30;
      const lineH = fontSize * 1.42;

      ctx.save();
      ctx.beginPath();
      ctx.rect(r.x + 4, r.y + 4, r.w - 8, r.h - 8);
      ctx.clip();
      ctx.font = `400 ${fontSize}px ${fontFamily}`;
      ctx.fillStyle = isTransparent ? (opts.color || '#1E1B18') : '#2A2520';
      ctx.textAlign = 'left';
      ctx.textBaseline = 'top';
      const lines = wrapCanvasText(ctx, text, Math.max(40, r.w - padX * 2));
      for (let i = 0; i < lines.length; i++) {
        ctx.fillText(lines[i], r.x + padX, r.y + padTop + i * lineH);
      }
      ctx.restore();
    }
    // Optional top-left step number badge on sticky note
    if (a.number && a.number > 0) {
      drawCornerStepBadge(ctx, rc, r.x + 2, r.y + 2, a.number, '#C93B2B', opts.seed);
    }
    ctx.restore();
  }

  function drawFreehandStroke(ctx, points, color, strokeWidth) {
    if (!Array.isArray(points) || points.length === 0) return;
    const width = Math.max(1, Number(strokeWidth) || 4);
    ctx.save();
    ctx.strokeStyle = color || '#C93B2B';
    ctx.fillStyle = color || '#C93B2B';
    ctx.lineWidth = width;
    ctx.lineCap = 'round';
    ctx.lineJoin = 'round';

    if (points.length === 1) {
      ctx.beginPath();
      ctx.arc(points[0].x, points[0].y, Math.max(1.8, width * 0.52), 0, Math.PI * 2);
      ctx.fill();
      ctx.restore();
      return;
    }

    if (points.length === 2) {
      ctx.beginPath();
      ctx.moveTo(points[0].x, points[0].y);
      ctx.lineTo(points[1].x, points[1].y);
      ctx.stroke();
      ctx.restore();
      return;
    }

    ctx.beginPath();
    ctx.moveTo(points[0].x, points[0].y);
    for (let i = 1; i < points.length - 1; i += 1) {
      const midX = (points[i].x + points[i + 1].x) / 2;
      const midY = (points[i].y + points[i + 1].y) / 2;
      ctx.quadraticCurveTo(points[i].x, points[i].y, midX, midY);
    }
    const last = points[points.length - 1];
    ctx.lineTo(last.x, last.y);
    ctx.stroke();
    ctx.restore();
  }

  function renderAnnotation(ctx, rc, bgImage, doc, a) {
    const color = a.color || (doc.theme && doc.theme.defaultColor) || '#C93B2B';
    const strokeWidth = a.strokeWidth || (doc.theme && doc.theme.strokeWidth) || 4.8;
    const roughness = a.roughness != null ? a.roughness : ((doc.theme && doc.theme.roughness) || 1.5);
    const seed = a.seed || 4219;
    const themeFont = (doc.theme && doc.theme.fontFamily) || 'hand';
    const opts = { color, strokeWidth, roughness, seed };

    ctx.save();
    if (a.opacity != null && a.opacity < 1) {
      ctx.globalAlpha = a.opacity;
    }

    switch (a.type) {
      case 'callout':
        if (a.targetBox) {
          drawTargetHighlight(ctx, rc, a.targetBox, a.highlight || 'round-rect', opts);
        }
        if (a.arrow) {
          drawSketchArrow(ctx, rc, a.arrow, opts);
        }
        if (a.label) {
          const lm = drawHandwrittenLabel(ctx, rc, a.label, opts, themeFont);
          if (lm && a.number && a.number > 0) {
            drawCornerStepBadge(ctx, rc, lm.x + 2, lm.y + 2, a.number, color, seed);
          }
        }
        break;

      case 'arrow':
        if (a.arrow) {
          drawSketchArrow(ctx, rc, a.arrow, opts);
        }
        break;

      case 'pen':
        if (Array.isArray(a.points) && a.points.length > 0) {
          drawFreehandStroke(ctx, a.points, color, strokeWidth);
        }
        break;

      case 'text':
        if (a.label) {
          const lm = drawHandwrittenLabel(ctx, rc, a.label, opts, themeFont);
          if (lm && a.number && a.number > 0) {
            drawCornerStepBadge(ctx, rc, lm.x + 2, lm.y + 2, a.number, color, seed);
          }
        }
        break;

      case 'note':
        drawStickyNote(ctx, rc, a, opts, themeFont);
        break;

      case 'sticker':
        if (a.rect && a.imageData) {
          const r = a.rect;
          const img = getCachedStickerImage(a.imageData);
          if (img) {
            ctx.save();
            ctx.shadowColor = 'rgba(30, 27, 24, 0.16)';
            ctx.shadowBlur = 10;
            ctx.shadowOffsetY = 3;
            const scale = Math.min(r.w / img.naturalWidth, r.h / img.naturalHeight);
            const dw = img.naturalWidth * scale;
            const dh = img.naturalHeight * scale;
            const dx = r.x + (r.w - dw) / 2;
            const dy = r.y + (r.h - dh) / 2;
            ctx.drawImage(img, dx, dy, dw, dh);
            ctx.restore();
          }
          if (a.number && a.number > 0) {
            drawCornerStepBadge(ctx, rc, r.x + 4, r.y + 4, a.number, color, seed);
          }
        }
        break;

      case 'rect':
        if (a.rect) {
          ctx.save();
          traceOrganicRect(ctx, a.rect.x, a.rect.y, a.rect.w, a.rect.h, 10, seed, Math.min(3.4, roughness * 1.55));
          ctx.fillStyle = a.fill || hexToRgba(color, 0.06);
          ctx.fill();
          ctx.restore();
          strokeHandInkedRect(ctx, a.rect.x, a.rect.y, a.rect.w, a.rect.h, 10, color, Math.max(2.4, strokeWidth * 0.85), seed, roughness);
        }
        break;

      case 'ellipse':
        if (a.rect) {
          rc.ellipse(
            a.rect.x + a.rect.w / 2,
            a.rect.y + a.rect.h / 2,
            a.rect.w,
            a.rect.h,
            {
              stroke: color,
              strokeWidth,
              fill: a.fill || hexToRgba(color, 0.06),
              fillStyle: 'solid',
              roughness,
              seed,
            }
          );
        }
        break;

      case 'highlight':
        if (a.rect) {
          ctx.save();
          ctx.fillStyle = hexToRgba(a.color || '#F5C431', 0.36);
          drawRoundedRectPath(ctx, a.rect.x, a.rect.y, a.rect.w, a.rect.h, 4);
          ctx.fill();
          ctx.restore();
        }
        break;

      case 'redact':
        drawRedact(ctx, rc, bgImage, doc, a.rect, a.redactStyle, opts);
        break;

      case 'badge':
        if (a.center) {
          const r = a.radius || 18;
          ctx.save();
          ctx.shadowColor = 'rgba(30, 27, 24, 0.22)';
          ctx.shadowBlur = 8;
          ctx.shadowOffsetY = 2;
          rc.circle(a.center.x, a.center.y, r * 2, {
            fill: color,
            fillStyle: 'solid',
            stroke: '#FFFDF9',
            strokeWidth: 2.5,
            roughness: Math.min(1.4, roughness),
            seed,
          });
          ctx.restore();
          ctx.save();
          ctx.fillStyle = '#FFFDF9';
          ctx.font = `700 ${Math.round(r * 1.15)}px ${resolveFontStack('marker')}`;
          ctx.textAlign = 'center';
          ctx.textBaseline = 'middle';
          ctx.fillText(String(a.number || 1), a.center.x, a.center.y + 1);
          ctx.restore();
        }
        break;
    }
    ctx.restore();
  }

  /**
   * Renders the full Document (background screenshot + frame + all Rough.js annotations)
   * onto a target HTMLCanvasElement at the requested devicePixelRatio.
   */
  function isAnnotationVisibleAtFrame(ann, frameIndex) {
    if (frameIndex == null || !Number.isFinite(frameIndex)) return true;
    const sf = ann && typeof ann.startFrame === 'number' ? ann.startFrame : null;
    const ef = ann && typeof ann.endFrame === 'number' ? ann.endFrame : null;
    if (sf !== null && frameIndex < sf) return false;
    if (ef !== null && frameIndex > ef) return false;
    return true;
  }

  function renderDocument(canvasEl, bgImage, doc, dprOverride, opts = {}) {
    const layout = getFrameLayout(doc);
    const dpr = dprOverride || (doc.canvas && doc.canvas.devicePixelRatio) || 2;
    canvasEl.width = Math.round(layout.totalW * dpr);
    canvasEl.height = Math.round(layout.totalH * dpr);
    canvasEl.style.width = layout.totalW + 'px';
    canvasEl.style.height = layout.totalH + 'px';

    const ctx = canvasEl.getContext('2d');
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    ctx.clearRect(0, 0, layout.totalW, layout.totalH);

    const rc = global.rough.canvas(canvasEl);

    drawFrameBackdrop(ctx, rc, doc, layout);

    if (opts && opts.skipBg) {
      // Leave image viewport transparent so live animated GIF <img> shows underneath
      ctx.save();
      if (layout.frame !== 'none') {
        drawRoundedRectPath(ctx, layout.offsetX, layout.offsetY, doc.canvas.width, doc.canvas.height, layout.frame === 'browser' ? 0 : 8);
        ctx.clip();
      }
      ctx.clearRect(layout.offsetX, layout.offsetY, doc.canvas.width, doc.canvas.height);
      ctx.restore();
    } else {
      // Draw base screenshot inside frame offset
      ctx.save();
      if (layout.frame !== 'none') {
        drawRoundedRectPath(ctx, layout.offsetX, layout.offsetY, doc.canvas.width, doc.canvas.height, layout.frame === 'browser' ? 0 : 8);
        ctx.clip();
      }
      if (bgImage && ((bgImage.naturalWidth || 0) > 0 || (bgImage.width || 0) > 0)) {
        ctx.drawImage(bgImage, layout.offsetX, layout.offsetY, doc.canvas.width, doc.canvas.height);
      } else {
        ctx.fillStyle = '#FFFDF9';
        ctx.fillRect(layout.offsetX, layout.offsetY, doc.canvas.width, doc.canvas.height);
      }
      ctx.restore();
    }

    drawFrameBorder(ctx, rc, doc, layout);

    // Draw annotations in screenshot coordinate space
    ctx.save();
    ctx.translate(layout.offsetX, layout.offsetY);
    const frameIdx = (opts && opts.frameIndex != null && Number.isFinite(opts.frameIndex)) ? opts.frameIndex : null;
    for (const ann of (doc.annotations || [])) {
      if (frameIdx !== null && !isAnnotationVisibleAtFrame(ann, frameIdx)) continue;
      renderAnnotation(ctx, rc, bgImage, doc, ann);
    }
    ctx.restore();

    return layout;
  }

  global.HandrawRenderer = {
    resolveFontStack,
    getFrameLayout,
    measureLabelBox,
    computeArrowAnchors,
    isAnnotationVisibleAtFrame,
    renderAnnotation,
    renderDocument,
    preloadDocumentAssets,
    onAssetLoaded,
  };
})(window);
