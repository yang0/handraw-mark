/* Multi-image collage / stitch engine (horizontal, vertical, grid) for handraw-mark. */
(function (global) {
  'use strict';

  const MAX_CANVAS_DIM = 8192;
  const MAX_CANVAS_PIXELS = 42 * 1000 * 1000;

  function autoGridColumns(count) {
    if (count <= 4) return 2;
    if (count <= 9) return 3;
    return 4;
  }

  // Sort selected board items intuitively according to their spatial positions on the infinite board.
  function sortItemsForMode(items, mode) {
    const list = (items || []).slice();
    if (list.length <= 1) return list;

    const getPos = (it) => {
      const x = Number.isFinite(it.boardX) ? it.boardX : (Number.isFinite(it.x) ? it.x : 0);
      const y = Number.isFinite(it.boardY) ? it.boardY : (Number.isFinite(it.y) ? it.y : 0);
      const sc = Number.isFinite(it.boardScale) && it.boardScale > 0 ? it.boardScale : 1;
      const rawH = (it.doc && it.doc.canvas && it.doc.canvas.height) || it.height || 300;
      return { x, y, h: Math.max(80, rawH * sc) };
    };

    if (mode === 'vertical') {
      return list.sort((a, b) => {
        const pa = getPos(a), pb = getPos(b);
        if (Math.abs(pa.y - pb.y) > 40) return pa.y - pb.y;
        return pa.x - pb.x;
      });
    }
    if (mode === 'grid') {
      const avgH = list.reduce((acc, it) => acc + getPos(it).h, 0) / list.length;
      const rowTol = Math.max(60, avgH * 0.45);
      return list.sort((a, b) => {
        const pa = getPos(a), pb = getPos(b);
        if (Math.abs(pa.y - pb.y) > rowTol) return pa.y - pb.y;
        return pa.x - pb.x;
      });
    }
    // horizontal: left -> right, tie-break top -> bottom
    return list.sort((a, b) => {
      const pa = getPos(a), pb = getPos(b);
      if (Math.abs(pa.x - pb.x) > 40) return pa.x - pb.x;
      return pa.y - pb.y;
    });
  }

  function median(nums) {
    if (!nums || !nums.length) return 1;
    const s = nums.slice().sort((a, b) => a - b);
    const mid = Math.floor(s.length / 2);
    return s.length % 2 === 1 ? s[mid] : (s[mid - 1] + s[mid]) / 2;
  }

  // Compute exact tile positions and output dimensions for horizontal, vertical, or grid collage.
  function computeLayout(entries, opts = {}) {
    const valid = (entries || []).filter(e => e && e.width > 0 && e.height > 0);
    if (valid.length === 0) {
      return { width: 0, height: 0, tiles: [], scale: 1 };
    }
    const mode = opts.mode || 'horizontal';
    const fit = opts.fit || 'normalize'; // 'normalize' | 'original'
    const gap = Math.max(0, Math.round(Number(opts.gap) || 0));
    const pad = opts.outerPadding ? Math.max(16, gap || 16) : 0;

    let tiles = [];
    let totalW = 0;
    let totalH = 0;

    if (mode === 'horizontal') {
      const maxH = Math.max(...valid.map(e => e.height));
      let curX = pad;
      for (let i = 0; i < valid.length; i++) {
        const e = valid[i];
        let w = e.width;
        let h = e.height;
        let y = pad;
        if (fit === 'normalize') {
          h = maxH;
          w = Math.max(1, Math.round(e.width * (maxH / e.height)));
        } else {
          y = pad + Math.round((maxH - h) / 2);
        }
        tiles.push({ x: curX, y, w, h, entry: e });
        curX += w + (i < valid.length - 1 ? gap : 0);
      }
      totalW = curX + pad;
      totalH = maxH + pad * 2;
    } else if (mode === 'vertical') {
      const maxW = Math.max(...valid.map(e => e.width));
      let curY = pad;
      for (let i = 0; i < valid.length; i++) {
        const e = valid[i];
        let w = e.width;
        let h = e.height;
        let x = pad;
        if (fit === 'normalize') {
          w = maxW;
          h = Math.max(1, Math.round(e.height * (maxW / e.width)));
        } else {
          x = pad + Math.round((maxW - w) / 2);
        }
        tiles.push({ x, y: curY, w, h, entry: e });
        curY += h + (i < valid.length - 1 ? gap : 0);
      }
      totalW = maxW + pad * 2;
      totalH = curY + pad;
    } else {
      // grid mode
      const cols = Math.max(1, Math.min(Number(opts.columns) || autoGridColumns(valid.length), valid.length));
      const rows = Math.ceil(valid.length / cols);

      if (fit === 'normalize') {
        // Strict symmetric grid: every cell has identical cellW x cellH so both horizontal AND
        // vertical seams align in an exact crosshair with zero uneven gaps (center-cover crop).
        const cellW = Math.max(...valid.map(e => e.width));
        const medAspect = Math.max(0.55, Math.min(1.85, median(valid.map(e => e.height / e.width))));
        const cellH = Math.max(1, Math.round(cellW * medAspect));
        const gridW = cols * cellW + (cols - 1) * gap;

        for (let r = 0; r < rows; r++) {
          const rowStart = r * cols;
          const rowCount = Math.min(cols, valid.length - rowStart);
          const rowSpanW = rowCount * cellW + (rowCount - 1) * gap;
          const rowOffsetX = pad + Math.round((gridW - rowSpanW) / 2);
          const cellY = pad + r * (cellH + gap);

          for (let c = 0; c < rowCount; c++) {
            const e = valid[rowStart + c];
            const cellX = rowOffsetX + c * (cellW + gap);
            tiles.push({ x: cellX, y: cellY, w: cellW, h: cellH, crop: 'cover', entry: e });
          }
        }
        totalW = gridW + pad * 2;
        totalH = rows * cellH + (rows - 1) * gap + pad * 2;
      } else if (fit === 'justify') {
        // Justified row-based grid: every full row shares an exact height and spans the exact
        // same total width with uniform gaps — zero cropping, zero uneven outer seams.
        const rowGroups = [];
        for (let r = 0; r < rows; r++) {
          rowGroups.push(valid.slice(r * cols, (r + 1) * cols));
        }

        let gridW = 0;
        for (const grp of rowGroups) {
          if (grp.length === cols) {
            const natW = grp.reduce((acc, e) => acc + e.width, 0) + (grp.length - 1) * gap;
            if (natW > gridW) gridW = natW;
          }
        }
        if (gridW <= 0) {
          gridW = valid.reduce((acc, e) => acc + e.width, 0) + (valid.length - 1) * gap;
        }

        const fullRowHeights = [];
        let curY = pad;

        for (let r = 0; r < rowGroups.length; r++) {
          const grp = rowGroups[r];
          const count = grp.length;
          const aspects = grp.map(e => e.width / e.height);
          const sumAspect = aspects.reduce((a, b) => a + b, 0);
          const gapsW = (count - 1) * gap;
          const fullAvailW = Math.max(count, gridW - gapsW);

          let rowH = Math.max(1, Math.round(fullAvailW / sumAspect));
          let rowStartX = pad;
          let targetAvailW = fullAvailW;

          if (count < cols && fullRowHeights.length > 0) {
            const avgFullH = fullRowHeights.reduce((a, b) => a + b, 0) / fullRowHeights.length;
            const naturalSpanW = Math.round(avgFullH * sumAspect) + gapsW;
            if (naturalSpanW < gridW * 0.88) {
              rowH = Math.max(1, Math.round(avgFullH));
              targetAvailW = Math.max(count, Math.round(rowH * sumAspect));
              rowStartX = pad + Math.round((gridW - (targetAvailW + gapsW)) / 2);
            }
          } else {
            fullRowHeights.push(rowH);
          }

          let curX = rowStartX;
          let usedW = 0;
          for (let c = 0; c < count; c++) {
            const e = grp[c];
            const isLast = c === count - 1;
            const dw = isLast
              ? Math.max(1, targetAvailW - usedW)
              : Math.max(1, Math.round(rowH * aspects[c]));
            tiles.push({ x: curX, y: curY, w: dw, h: rowH, entry: e });
            usedW += dw;
            curX += dw + (isLast ? 0 : gap);
          }
          curY += rowH + (r < rowGroups.length - 1 ? gap : 0);
        }

        totalW = gridW + pad * 2;
        totalH = curY + pad;
      } else {
        // original pixel sizes: compute per-column max width and per-row max height
        const colWidths = new Array(cols).fill(0);
        const rowHeights = new Array(rows).fill(0);
        valid.forEach((e, idx) => {
          const r = Math.floor(idx / cols);
          const c = idx % cols;
          if (e.width > colWidths[c]) colWidths[c] = e.width;
          if (e.height > rowHeights[r]) rowHeights[r] = e.height;
        });
        const colX = [];
        let accX = pad;
        for (let c = 0; c < cols; c++) {
          colX.push(accX);
          accX += colWidths[c] + (c < cols - 1 ? gap : 0);
        }
        let accY = pad;
        for (let r = 0; r < rows; r++) {
          const rowStart = r * cols;
          const rowCount = Math.min(cols, valid.length - rowStart);
          for (let c = 0; c < rowCount; c++) {
            const e = valid[rowStart + c];
            const dx = colX[c] + Math.round((colWidths[c] - e.width) / 2);
            const dy = accY + Math.round((rowHeights[r] - e.height) / 2);
            tiles.push({ x: dx, y: dy, w: e.width, h: e.height, entry: e });
          }
          accY += rowHeights[r] + (r < rows - 1 ? gap : 0);
        }
        totalW = accX + pad;
        totalH = accY + pad;
      }
    }

    // Enforce safe canvas limits so huge multi-4K collages never fail silently in browser <canvas>.
    let scale = 1;
    const maxDim = Math.max(totalW, totalH);
    if (maxDim > MAX_CANVAS_DIM) {
      scale = Math.min(scale, MAX_CANVAS_DIM / maxDim);
    }
    const pixels = totalW * totalH * scale * scale;
    if (pixels > MAX_CANVAS_PIXELS) {
      scale *= Math.sqrt(MAX_CANVAS_PIXELS / pixels);
    }
    if (scale < 0.999) {
      totalW = Math.max(1, Math.round(totalW * scale));
      totalH = Math.max(1, Math.round(totalH * scale));
      tiles = tiles.map(t => ({
        x: Math.round(t.x * scale),
        y: Math.round(t.y * scale),
        w: Math.max(1, Math.round(t.w * scale)),
        h: Math.max(1, Math.round(t.h * scale)),
        crop: t.crop,
        entry: t.entry,
      }));
    }

    return { width: totalW, height: totalH, tiles, scale };
  }

  function roundedRectPath(ctx, x, y, w, h, r) {
    const rad = Math.max(0, Math.min(r, w / 2, h / 2));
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

  // Render the collage onto canvasEl (optionally scaled down by maxPreviewDim for fast live preview).
  function renderToCanvas(canvasEl, entries, opts = {}) {
    const layout = computeLayout(entries, opts);
    if (layout.width <= 0 || layout.height <= 0) {
      canvasEl.width = 1;
      canvasEl.height = 1;
      return layout;
    }

    let renderScale = 1;
    const maxPreview = Number(opts.maxPreviewDim) || 0;
    if (maxPreview > 0 && Math.max(layout.width, layout.height) > maxPreview) {
      renderScale = maxPreview / Math.max(layout.width, layout.height);
    }

    const cw = Math.max(1, Math.round(layout.width * renderScale));
    const ch = Math.max(1, Math.round(layout.height * renderScale));
    canvasEl.width = cw;
    canvasEl.height = ch;

    const ctx = canvasEl.getContext('2d');
    ctx.save();
    ctx.clearRect(0, 0, cw, ch);
    ctx.scale(renderScale, renderScale);
    ctx.imageSmoothingEnabled = true;
    ctx.imageSmoothingQuality = 'high';

    const bg = opts.bg || '#FFFDF9';
    if (bg !== 'transparent') {
      ctx.fillStyle = bg;
      ctx.fillRect(0, 0, layout.width, layout.height);
    }

    const rawRadius = opts.rounded ? Math.round(12 * layout.scale) : 0;
    const showBorder = bg !== 'transparent' && ((Number(opts.gap) || 0) > 0 || opts.outerPadding);
    const borderColor = bg === '#1C1917' ? 'rgba(255, 255, 255, 0.14)' : 'rgba(30, 27, 24, 0.09)';

    for (const t of layout.tiles) {
      const src = t.entry && t.entry.source;
      if (!src) continue;
      ctx.save();
      if (rawRadius > 0) {
        roundedRectPath(ctx, t.x, t.y, t.w, t.h, rawRadius);
        ctx.clip();
      }
      if (t.crop === 'cover') {
        const srcW = src.naturalWidth || src.width || t.w;
        const srcH = src.naturalHeight || src.height || t.h;
        const srcAspect = srcW / Math.max(1, srcH);
        const dstAspect = t.w / Math.max(1, t.h);
        let sx = 0, sy = 0, sw = srcW, sh = srcH;
        if (srcAspect > dstAspect) {
          sw = srcH * dstAspect;
          sx = (srcW - sw) / 2;
        } else if (srcAspect < dstAspect) {
          sh = srcW / dstAspect;
          sy = (srcH - sh) / 2;
        }
        ctx.drawImage(src, sx, sy, sw, sh, t.x, t.y, t.w, t.h);
      } else {
        ctx.drawImage(src, t.x, t.y, t.w, t.h);
      }
      ctx.restore();

      if (showBorder) {
        ctx.save();
        roundedRectPath(ctx, t.x + 0.5, t.y + 0.5, Math.max(1, t.w - 1), Math.max(1, t.h - 1), rawRadius);
        ctx.strokeStyle = borderColor;
        ctx.lineWidth = Math.max(1, 1 / Math.max(0.25, renderScale));
        ctx.stroke();
        ctx.restore();
      }
    }

    ctx.restore();
    return layout;
  }

  global.HandrawCollage = {
    autoGridColumns,
    sortItemsForMode,
    computeLayout,
    renderToCanvas,
  };
})(window);
