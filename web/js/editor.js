// Interactive Balsamiq-style vector annotation editor canvas controller.
// v0.5.0: Multi-select (Shift+click), Grouping/Ungrouping (Ctrl+G / Ctrl+Shift+G),
// Z-Index Layering (front/forward/backward/back), and Right-Click Context Menu support.
(function (global) {
  'use strict';

  const R = global.HandrawRenderer;

  class MarkEditor {
    constructor({ baseCanvas, overlayCanvas, gifBgEl, inlineEditor, onChange, onSelect, onContextMenu }) {
      this.baseCanvas = baseCanvas;
      this.overlayCanvas = overlayCanvas;
      this.gifBgEl = gifBgEl || null;
      this.inlineEditor = inlineEditor;
      this.onChange = onChange || (() => {});
      this.onSelect = onSelect || (() => {});
      this.onContextMenu = onContextMenu || (() => {});

      this.doc = null;
      this.bgImage = null;
      this.isGIF = false;
      this.gifPaused = false;
      this.gifTimelineActive = false;
      this.gifFrameIndex = null;
      this.gifFrameImage = null;
      this.getNewAnnotationTiming = null;
      this.gifSrc = '';
      this.tool = 'select';
      this.selectedId = null;
      this.selectedIds = new Set();
      this.zoom = 1;
      this.layout = { totalW: 1280, totalH: 800, offsetX: 0, offsetY: 0 };

      this.history = [];
      this.future = [];
      this.dragState = null;

      this._bindPointerEvents();
      this._bindInlineEditor();
      if (R && typeof R.onAssetLoaded === 'function') {
        R.onAssetLoaded(() => { if (this.doc) this.render(); });
      }
    }

    addSticker(dataUrl, opts = {}) {
      if (!this.doc || !dataUrl) return null;
      const cw = (this.doc.canvas && this.doc.canvas.width) || 1280;
      const ch = (this.doc.canvas && this.doc.canvas.height) || 800;
      const maxDim = Math.max(96, Math.min(260, Math.round(Math.min(cw, ch) * 0.28)));
      const natW = Number(opts.width) || 0;
      const natH = Number(opts.height) || 0;
      let w = Math.max(96, Math.min(180, Math.round(Math.min(cw, ch) * 0.2)));
      let h = w;
      if (natW > 0 && natH > 0) {
        const longSide = Math.max(natW, natH);
        const minTarget = 72;
        const scale = longSide < minTarget ? (minTarget / longSide) : Math.min(1, maxDim / longSide);
        w = Math.max(32, Math.round(natW * scale));
        h = Math.max(32, Math.round(natH * scale));
      }
      const cx = typeof opts.x === 'number' ? opts.x : cw / 2;
      const cy = typeof opts.y === 'number' ? opts.y : ch / 2;
      const x = cw > w ? Math.max(8, Math.min(cw - w - 8, Math.round(cx - w / 2))) : Math.round(cx - w / 2);
      const y = ch > h ? Math.max(8, Math.min(ch - h - 8, Math.round(cy - h / 2))) : Math.round(cy - h / 2);
      const ann = this._newBaseAnnotation('sticker');
      ann.imageData = dataUrl;
      ann.rect = { x, y, w, h };
      this.doc.annotations.push(ann);
      this.select(ann.id);
      this.commitHistory();
      this.render();
      this.setTool('select');
      return ann;
    }

    setDocument(doc, bgImage, resetHistory = true) {
      this.doc = JSON.parse(JSON.stringify(doc));
      this.bgImage = bgImage;
      this.selectedId = null;
      this.selectedIds.clear();
      if (resetHistory) {
        this.history = [JSON.stringify(this.doc)];
        this.future = [];
      }
      this.render();
      this.onSelect(null);
      this.onChange(this.doc);
    }

    setTool(tool) {
      this.tool = tool;
      this.overlayCanvas.style.cursor = tool === 'select' ? 'default' : 'crosshair';
    }

    setGIFMode(isGIF, assetUrl = '') {
      this.isGIF = Boolean(isGIF);
      this.gifPaused = this.isGIF;
      this.gifTimelineActive = false;
      this.gifFrameIndex = null;
      this.gifFrameImage = null;
      this.gifSrc = this.isGIF ? assetUrl : '';
      if (this.isGIF && this.bgImage && ((this.bgImage.naturalWidth || 0) > 0 || (this.bgImage.width || 0) > 0)) {
        // Freeze initial frame into an offscreen canvas so paused GIFs never animate on redraw
        try {
          const snap = document.createElement('canvas');
          snap.width = this.bgImage.naturalWidth || this.bgImage.width;
          snap.height = this.bgImage.naturalHeight || this.bgImage.height;
          snap.getContext('2d').drawImage(this.bgImage, 0, 0);
          snap.naturalWidth = snap.width;
          snap.naturalHeight = snap.height;
          this.bgImage = snap;
        } catch {}
      }
      if (this.gifBgEl) {
        this.gifBgEl.style.display = 'none';
        this.gifBgEl.removeAttribute('src');
      }
      if (this.doc) this.render();
    }

    setGIFFrameDisplay(frameIndex, frameSource) {
      if (!this.isGIF || !this.doc) return;
      if (frameSource) {
        this.gifTimelineActive = true;
        this.gifFrameIndex = Number.isFinite(frameIndex) ? frameIndex : 0;
        this.gifFrameImage = frameSource;
      } else {
        this.gifTimelineActive = false;
        this.gifFrameIndex = null;
        this.gifFrameImage = null;
      }
      this.render();
    }

    isAnnotationVisible(a) {
      if (!a) return false;
      if (this.isGIF && this.gifTimelineActive && this.gifFrameIndex !== null) {
        return R.isAnnotationVisibleAtFrame(a, this.gifFrameIndex);
      }
      return true;
    }

    setGIFPaused(paused) {
      if (!this.isGIF || !this.doc) return false;
      this.gifPaused = Boolean(paused);
      if (this.gifPaused && this.gifBgEl && this.gifBgEl.naturalWidth > 0) {
        // Freeze the exact visible GIF frame into an offscreen canvas snapshot
        try {
          const snap = document.createElement('canvas');
          snap.width = this.gifBgEl.naturalWidth;
          snap.height = this.gifBgEl.naturalHeight;
          snap.getContext('2d').drawImage(this.gifBgEl, 0, 0);
          snap.naturalWidth = snap.width;
          snap.naturalHeight = snap.height;
          this.bgImage = snap;
        } catch {}
      }
      if (this.gifBgEl) {
        if (this.gifPaused) {
          this.gifBgEl.style.display = 'none';
          this.gifBgEl.removeAttribute('src');
        } else if (this.gifSrc) {
          this.gifBgEl.src = this.gifSrc;
          this.gifBgEl.style.display = 'block';
        }
      }
      this.render();
      return this.gifPaused;
    }

    _syncGIFBgRect() {
      if (!this.gifBgEl || !this.doc) return;
      if (this.isGIF && !this.gifPaused && !this.gifTimelineActive) {
        this.gifBgEl.style.display = 'block';
        this.gifBgEl.style.left = Math.round(this.layout.offsetX * this.zoom) + 'px';
        this.gifBgEl.style.top = Math.round(this.layout.offsetY * this.zoom) + 'px';
        this.gifBgEl.style.width = Math.round(this.doc.canvas.width * this.zoom) + 'px';
        this.gifBgEl.style.height = Math.round(this.doc.canvas.height * this.zoom) + 'px';
        this.gifBgEl.style.borderRadius = this.layout.frame === 'paper' ? Math.round(8 * this.zoom) + 'px' : '0px';
      } else {
        this.gifBgEl.style.display = 'none';
      }
    }

    setZoom(z) {
      this.zoom = Math.max(0.15, Math.min(5.0, z));
      const wrap = this.baseCanvas.parentElement;
      if (wrap) {
        wrap.style.width = Math.round(this.layout.totalW * this.zoom) + 'px';
        wrap.style.height = Math.round(this.layout.totalH * this.zoom) + 'px';
      }
      this.baseCanvas.style.width = Math.round(this.layout.totalW * this.zoom) + 'px';
      this.baseCanvas.style.height = Math.round(this.layout.totalH * this.zoom) + 'px';
      this._syncGIFBgRect();
    }

    getSelected() {
      if (!this.doc || !this.selectedId) return null;
      return (this.doc.annotations || []).find(a => a.id === this.selectedId) || null;
    }

    getSelectedList() {
      if (!this.doc) return [];
      return (this.doc.annotations || []).filter(a => this.selectedIds.has(a.id));
    }

    getSelectionMeta() {
      const list = this.getSelectedList();
      const groupIds = new Set(list.map(a => a.groupId).filter(Boolean));
      return {
        count: list.length,
        list,
        primary: this.getSelected(),
        canGroup: list.length >= 2 && !(groupIds.size === 1 && list.every(a => a.groupId)),
        canUngroup: groupIds.size > 0,
      };
    }

    select(id, { additive = false, expandGroup = true } = {}) {
      if (!id) {
        this.selectedId = null;
        this.selectedIds.clear();
        this.renderOverlay();
        this.onSelect(null);
        return;
      }
      const anns = (this.doc && this.doc.annotations) || [];
      const target = anns.find(a => a.id === id);
      if (!target) return;

      const ids = [id];
      if (expandGroup && target.groupId) {
        for (const a of anns) {
          if (a.groupId === target.groupId && !ids.includes(a.id)) ids.push(a.id);
        }
      }

      if (additive) {
        const allIn = ids.every(x => this.selectedIds.has(x));
        if (allIn) {
          ids.forEach(x => this.selectedIds.delete(x));
          this.selectedId = Array.from(this.selectedIds)[0] || null;
        } else {
          ids.forEach(x => this.selectedIds.add(x));
          this.selectedId = id;
        }
      } else {
        this.selectedIds.clear();
        ids.forEach(x => this.selectedIds.add(x));
        this.selectedId = id;
      }
      this.renderOverlay();
      this.onSelect(this.getSelected());
    }

    selectAll() {
      if (!this.doc) return;
      this.selectedIds.clear();
      const anns = this.doc.annotations || [];
      anns.forEach(a => this.selectedIds.add(a.id));
      this.selectedId = anns.length ? anns[anns.length - 1].id : null;
      this.renderOverlay();
      this.onSelect(this.getSelected());
    }

    commitHistory() {
      if (!this.doc) return;
      const snap = JSON.stringify(this.doc);
      if (this.history.length > 0 && this.history[this.history.length - 1] === snap) return;
      this.history.push(snap);
      if (this.history.length > 60) this.history.shift();
      this.future = [];
      this.onChange(this.doc);
    }

    canUndo() { return this.history.length > 1; }
    canRedo() { return this.future.length > 0; }

    undo() {
      if (!this.canUndo()) return;
      const cur = this.history.pop();
      this.future.push(cur);
      this.doc = JSON.parse(this.history[this.history.length - 1]);
      this._pruneSelection();
      this.render();
      this.onSelect(this.getSelected());
      this.onChange(this.doc);
    }

    redo() {
      if (!this.canRedo()) return;
      const next = this.future.pop();
      this.history.push(next);
      this.doc = JSON.parse(next);
      this._pruneSelection();
      this.render();
      this.onSelect(this.getSelected());
      this.onChange(this.doc);
    }

    _pruneSelection() {
      const valid = new Set(((this.doc && this.doc.annotations) || []).map(a => a.id));
      for (const id of Array.from(this.selectedIds)) {
        if (!valid.has(id)) this.selectedIds.delete(id);
      }
      if (this.selectedId && !valid.has(this.selectedId)) {
        this.selectedId = Array.from(this.selectedIds)[0] || null;
      }
    }

    // Z-Index Layering inside Focus Editor
    reorderSelected(direction) {
      if (!this.doc || this.selectedIds.size === 0) return false;
      const list = this.doc.annotations || [];
      if (list.length < 2) return false;
      const isSel = (a) => this.selectedIds.has(a.id);

      let next = list.slice();
      if (direction === 'front') {
        next = [...list.filter(a => !isSel(a)), ...list.filter(isSel)];
      } else if (direction === 'back') {
        next = [...list.filter(isSel), ...list.filter(a => !isSel(a))];
      } else if (direction === 'forward') {
        for (let i = next.length - 2; i >= 0; i--) {
          if (isSel(next[i]) && !isSel(next[i + 1])) {
            const tmp = next[i]; next[i] = next[i + 1]; next[i + 1] = tmp;
          }
        }
      } else if (direction === 'backward') {
        for (let i = 1; i < next.length; i++) {
          if (isSel(next[i]) && !isSel(next[i - 1])) {
            const tmp = next[i]; next[i] = next[i - 1]; next[i - 1] = tmp;
          }
        }
      }

      this.doc.annotations = next;
      this.commitHistory();
      this.render();
      this.onSelect(this.getSelected());
      return true;
    }

    groupSelected() {
      const list = this.getSelectedList();
      if (list.length < 2) return false;
      const gid = 'ag-' + Date.now().toString(36);
      list.forEach(a => { a.groupId = gid; });
      this.commitHistory();
      this.render();
      this.onSelect(this.getSelected());
      return true;
    }

    ungroupSelected() {
      if (!this.doc) return false;
      const gids = new Set(this.getSelectedList().map(a => a.groupId).filter(Boolean));
      if (gids.size === 0) return false;
      for (const a of (this.doc.annotations || [])) {
        if (a.groupId && gids.has(a.groupId)) delete a.groupId;
      }
      this.commitHistory();
      this.render();
      this.onSelect(this.getSelected());
      return true;
    }

    deleteSelected() {
      if (!this.doc || this.selectedIds.size === 0) return;
      this.doc.annotations = this.doc.annotations.filter(a => !this.selectedIds.has(a.id));
      this.selectedId = null;
      this.selectedIds.clear();
      this.commitHistory();
      this.render();
      this.onSelect(null);
    }

    duplicateSelected() {
      const list = this.getSelectedList();
      if (list.length === 0) return;
      const newGroupMap = new Map();
      const newIds = [];
      for (const src of list) {
        const copy = JSON.parse(JSON.stringify(src));
        copy.id = 'ann-' + Date.now().toString(36) + Math.floor(Math.random() * 999);
        copy.seed = Math.floor(1000 + Math.random() * 89000);
        if (copy.groupId) {
          if (!newGroupMap.has(copy.groupId)) {
            newGroupMap.set(copy.groupId, 'ag-' + Date.now().toString(36) + Math.floor(Math.random() * 99));
          }
          copy.groupId = newGroupMap.get(copy.groupId);
        }
        this._shiftAnnotation(copy, 24, 24);
        this.doc.annotations.push(copy);
        newIds.push(copy.id);
      }
      this.selectedIds = new Set(newIds);
      this.selectedId = newIds[newIds.length - 1];
      this.commitHistory();
      this.render();
      this.onSelect(this.getSelected());
    }

    nudgeSelected(dx, dy) {
      const list = this.getSelectedList();
      if (list.length === 0) return;
      list.forEach(a => this._shiftAnnotation(a, dx, dy));
      this.commitHistory();
      this.render();
      this.onSelect(this.getSelected());
    }

    exportPNGDataURL() {
      if (!this.doc) return '';
      const off = document.createElement('canvas');
      const dpr = (this.doc.canvas && this.doc.canvas.devicePixelRatio) || 2;
      const srcImg = (this.isGIF && !this.gifPaused && this.gifBgEl && this.gifBgEl.naturalWidth > 0)
        ? this.gifBgEl
        : this.bgImage;
      R.renderDocument(off, srcImg, this.doc, dpr);
      return off.toDataURL('image/png');
    }

    exportOverlayPNGDataURL(frameIndex = null, frameBg = null) {
      if (!this.doc) return null;
      const off = document.createElement('canvas');
      const srcImg = frameBg
        || (this.isGIF && this.gifTimelineActive && this.gifFrameImage)
        || ((this.isGIF && !this.gifPaused && this.gifBgEl && this.gifBgEl.naturalWidth > 0) ? this.gifBgEl : this.bgImage);
      const opts = { skipBg: true };
      if (frameIndex !== null && Number.isFinite(frameIndex)) opts.frameIndex = frameIndex;
      const layout = R.renderDocument(off, srcImg, this.doc, 1, opts);
      return {
        dataUrl: off.toDataURL('image/png'),
        offsetX: Math.round(layout.offsetX || 0),
        offsetY: Math.round(layout.offsetY || 0),
      };
    }

    render() {
      if (!this.doc) return;
      const dpr = (this.doc.canvas && this.doc.canvas.devicePixelRatio) || 2;
      const liveGIF = this.isGIF && !this.gifPaused && !this.gifTimelineActive && Boolean(this.gifBgEl);
      const activeBg = (this.isGIF && this.gifTimelineActive && this.gifFrameImage) ? this.gifFrameImage : this.bgImage;
      const renderOpts = { skipBg: liveGIF };
      if (this.isGIF && this.gifTimelineActive && this.gifFrameIndex !== null) {
        renderOpts.frameIndex = this.gifFrameIndex;
      }
      this.layout = R.renderDocument(this.baseCanvas, activeBg, this.doc, dpr, renderOpts);
      this.setZoom(this.zoom);
      this.renderOverlay();
    }

    _annotationBounds(ctx, a) {
      const themeFont = this.doc && this.doc.theme && this.doc.theme.fontFamily;
      let minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity;
      const add = (x, y) => {
        minX = Math.min(minX, x); minY = Math.min(minY, y);
        maxX = Math.max(maxX, x); maxY = Math.max(maxY, y);
      };
      if (a.targetBox) { add(a.targetBox.x, a.targetBox.y); add(a.targetBox.x + a.targetBox.w, a.targetBox.y + a.targetBox.h); }
      if (a.rect) { add(a.rect.x, a.rect.y); add(a.rect.x + a.rect.w, a.rect.y + a.rect.h); }
      if (a.label && a.type !== 'note') {
        const b = R.measureLabelBox(ctx, a.label, themeFont);
        add(b.x, b.y); add(b.x + b.w, b.y + b.h);
      }
      if (a.center) {
        const r = a.radius || 18;
        add(a.center.x - r, a.center.y - r); add(a.center.x + r, a.center.y + r);
      }
      if (a.arrow) {
        add(a.arrow.from.x, a.arrow.from.y);
        add(a.arrow.to.x, a.arrow.to.y);
        if (a.arrow.control) add(a.arrow.control.x, a.arrow.control.y);
      }
      if (Array.isArray(a.points)) {
        for (const p of a.points) add(p.x, p.y);
      }
      if (!isFinite(minX)) return null;
      return { x: minX, y: minY, w: maxX - minX, h: maxY - minY };
    }

    _pointsBounds(pts) {
      if (!Array.isArray(pts) || pts.length === 0) return null;
      let minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity;
      for (const p of pts) {
        if (p.x < minX) minX = p.x;
        if (p.y < minY) minY = p.y;
        if (p.x > maxX) maxX = p.x;
        if (p.y > maxY) maxY = p.y;
      }
      return { x: minX, y: minY, w: maxX - minX, h: maxY - minY };
    }

    _distToSegment(pt, a, b) {
      const abx = b.x - a.x;
      const aby = b.y - a.y;
      const lenSq = abx * abx + aby * aby;
      if (lenSq <= 1e-6) return Math.hypot(pt.x - a.x, pt.y - a.y);
      const t = Math.max(0, Math.min(1, ((pt.x - a.x) * abx + (pt.y - a.y) * aby) / lenSq));
      return Math.hypot(pt.x - (a.x + t * abx), pt.y - (a.y + t * aby));
    }

    renderOverlay() {
      if (!this.doc) return;
      const dpr = window.devicePixelRatio || 2;
      this.overlayCanvas.width = Math.round(this.layout.totalW * dpr);
      this.overlayCanvas.height = Math.round(this.layout.totalH * dpr);
      const ctx = this.overlayCanvas.getContext('2d');
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      ctx.clearRect(0, 0, this.layout.totalW, this.layout.totalH);

      ctx.save();
      ctx.translate(this.layout.offsetX, this.layout.offsetY);

      const selList = this.getSelectedList().filter(a => this.isAnnotationVisible(a));
      if (selList.length === 1) {
        this._drawSelectionUI(ctx, selList[0], true);
      } else if (selList.length > 1) {
        let minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity;
        for (const a of selList) {
          this._drawSelectionUI(ctx, a, false);
          const b = this._annotationBounds(ctx, a);
          if (b) {
            minX = Math.min(minX, b.x); minY = Math.min(minY, b.y);
            maxX = Math.max(maxX, b.x + b.w); maxY = Math.max(maxY, b.y + b.h);
          }
        }
        if (isFinite(minX)) {
          ctx.save();
          const allGrouped = selList.every(a => a.groupId && a.groupId === selList[0].groupId);
          ctx.strokeStyle = allGrouped ? '#B74227' : '#1D5FA8';
          ctx.lineWidth = 1.6;
          ctx.setLineDash([7, 5]);
          ctx.strokeRect(minX - 10, minY - 10, maxX - minX + 20, maxY - minY + 20);
          ctx.fillStyle = allGrouped ? '#B74227' : '#1D5FA8';
          const tag = allGrouped ? `组合 · ${selList.length} 项` : `已选 ${selList.length} 项`;
          ctx.font = '600 12px "PingFang SC", "Microsoft YaHei", sans-serif';
          const tw = ctx.measureText(tag).width + 14;
          ctx.beginPath();
          ctx.roundRect(minX - 10, minY - 32, tw, 20, 6);
          ctx.fill();
          ctx.fillStyle = '#FFFDF9';
          ctx.fillText(tag, minX - 3, minY - 18);
          ctx.restore();
        }
      }

      if (this.dragState && (this.dragState.mode === 'create' || this.dragState.mode === 'create-pen') && this.dragState.preview) {
        const rc = global.rough.canvas(this.overlayCanvas);
        R.renderAnnotation(ctx, rc, this.bgImage, this.doc, this.dragState.preview);
      }
      if (this.dragState && this.dragState.mode === 'marquee' && this.dragState.moved) {
        const s = this.dragState.startPt;
        const c = this.dragState.curPt;
        const rx = Math.min(s.x, c.x);
        const ry = Math.min(s.y, c.y);
        const rw = Math.abs(c.x - s.x);
        const rh = Math.abs(c.y - s.y);
        ctx.save();
        ctx.fillStyle = 'rgba(29, 95, 168, 0.11)';
        ctx.strokeStyle = '#1D5FA8';
        ctx.lineWidth = 1.5;
        ctx.setLineDash([6, 4]);
        ctx.fillRect(rx, ry, rw, rh);
        ctx.strokeRect(rx, ry, rw, rh);
        ctx.restore();
      }
      ctx.restore();
    }

    _multiSelectionBounds(ctx) {
      const selList = this.getSelectedList().filter(a => this.isAnnotationVisible(a));
      if (selList.length <= 1) return null;
      let minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity;
      for (const a of selList) {
        const b = this._annotationBounds(ctx, a);
        if (b) {
          minX = Math.min(minX, b.x); minY = Math.min(minY, b.y);
          maxX = Math.max(maxX, b.x + b.w); maxY = Math.max(maxY, b.y + b.h);
        }
      }
      if (!isFinite(minX)) return null;
      return { x: minX - 10, y: minY - 10, w: maxX - minX + 20, h: maxY - minY + 20 };
    }

    _rectsIntersect(a, b) {
      return a.x <= b.x + b.w && a.x + a.w >= b.x && a.y <= b.y + b.h && a.y + a.h >= b.y;
    }

    _arrowIntersectsBox(arrow, box) {
      const steps = 16;
      const from = arrow.from;
      const to = arrow.to;
      const c = arrow.control;
      for (let i = 0; i <= steps; i++) {
        const t = i / steps;
        let x, y;
        if (arrow.style === 'curved' && c) {
          const inv = 1 - t;
          x = inv * inv * from.x + 2 * inv * t * c.x + t * t * to.x;
          y = inv * inv * from.y + 2 * inv * t * c.y + t * t * to.y;
        } else {
          x = from.x + (to.x - from.x) * t;
          y = from.y + (to.y - from.y) * t;
        }
        if (x >= box.x && x <= box.x + box.w && y >= box.y && y <= box.y + box.h) return true;
      }
      return false;
    }

    _annotationIntersectsBox(ctx, a, box) {
      if (a.type === 'arrow' && a.arrow) {
        return this._arrowIntersectsBox(a.arrow, box);
      }
      if (a.type === 'callout') {
        const themeFont = this.doc && this.doc.theme && this.doc.theme.fontFamily;
        if (a.targetBox && this._rectsIntersect(a.targetBox, box)) return true;
        if (a.label && this._rectsIntersect(R.measureLabelBox(ctx, a.label, themeFont), box)) return true;
        if (a.arrow && this._arrowIntersectsBox(a.arrow, box)) return true;
        return false;
      }
      const b = this._annotationBounds(ctx, a);
      return b ? this._rectsIntersect(b, box) : false;
    }

    _selectInMarquee(startPt, curPt, baseIds, expandGroup) {
      if (!this.doc) return;
      const box = {
        x: Math.min(startPt.x, curPt.x),
        y: Math.min(startPt.y, curPt.y),
        w: Math.abs(curPt.x - startPt.x),
        h: Math.abs(curPt.y - startPt.y),
      };
      const ctx = this.overlayCanvas.getContext('2d');
      const anns = this.doc.annotations || [];
      const nextIds = new Set(baseIds || []);
      let lastHitId = null;
      for (const a of anns) {
        if (!this._annotationIntersectsBox(ctx, a, box)) continue;
        nextIds.add(a.id);
        lastHitId = a.id;
        if (expandGroup && a.groupId) {
          for (const member of anns) {
            if (member.groupId === a.groupId) nextIds.add(member.id);
          }
        }
      }
      this.selectedIds = nextIds;
      this.selectedId = lastHitId || (nextIds.size ? Array.from(nextIds)[nextIds.size - 1] : null);
    }

    _drawSelectionUI(ctx, a, showHandles = true) {
      ctx.save();
      ctx.strokeStyle = '#1D5FA8';
      ctx.lineWidth = 1.5;
      ctx.setLineDash([5, 4]);

      if (a.targetBox) {
        ctx.strokeRect(a.targetBox.x - 6, a.targetBox.y - 6, a.targetBox.w + 12, a.targetBox.h + 12);
        if (showHandles) this._drawHandle(ctx, a.targetBox.x + a.targetBox.w, a.targetBox.y + a.targetBox.h, '#1D5FA8');
      }
      if (a.rect) {
        ctx.strokeRect(a.rect.x - 4, a.rect.y - 4, a.rect.w + 8, a.rect.h + 8);
        if (showHandles) {
          this._drawHandle(ctx, a.rect.x, a.rect.y, '#1D5FA8');
          this._drawHandle(ctx, a.rect.x + a.rect.w, a.rect.y + a.rect.h, '#1D5FA8');
        }
      }
      if (a.label && a.type !== 'note') {
        const b = R.measureLabelBox(ctx, a.label, this.doc.theme && this.doc.theme.fontFamily);
        ctx.strokeRect(b.x - 3, b.y - 3, b.w + 6, b.h + 6);
      }
      if (a.center) {
        const r = a.radius || 18;
        ctx.beginPath();
        ctx.arc(a.center.x, a.center.y, r + 5, 0, Math.PI * 2);
        ctx.stroke();
      }
      if (a.arrow && showHandles) {
        ctx.setLineDash([3, 3]);
        ctx.strokeStyle = 'rgba(40, 110, 73, 0.55)';
        if (a.arrow.control) {
          ctx.beginPath();
          ctx.moveTo(a.arrow.from.x, a.arrow.from.y);
          ctx.lineTo(a.arrow.control.x, a.arrow.control.y);
          ctx.lineTo(a.arrow.to.x, a.arrow.to.y);
          ctx.stroke();
        }
        ctx.setLineDash([]);
        this._drawHandle(ctx, a.arrow.from.x, a.arrow.from.y, '#B74227');
        this._drawHandle(ctx, a.arrow.to.x, a.arrow.to.y, '#B74227');
        if (a.arrow.control) {
          this._drawHandle(ctx, a.arrow.control.x, a.arrow.control.y, '#286E49');
        }
      }
      if (Array.isArray(a.points) && a.points.length > 0) {
        const b = this._pointsBounds(a.points);
        if (b) {
          const pad = Math.max(6, (a.strokeWidth || 4) / 2 + 3);
          ctx.strokeRect(b.x - pad, b.y - pad, b.w + pad * 2, b.h + pad * 2);
          if (showHandles) {
            this._drawHandle(ctx, b.x + b.w + pad, b.y + b.h + pad, '#1D5FA8');
          }
        }
      }
      ctx.restore();
    }

    _drawHandle(ctx, x, y, fill) {
      ctx.save();
      ctx.beginPath();
      ctx.arc(x, y, 6.5, 0, Math.PI * 2);
      ctx.fillStyle = '#FFFDF9';
      ctx.fill();
      ctx.lineWidth = 2.2;
      ctx.strokeStyle = fill;
      ctx.stroke();
      ctx.restore();
    }

    _toDocPoint(e) {
      const rect = this.overlayCanvas.getBoundingClientRect();
      const x = (e.clientX - rect.left) / this.zoom - this.layout.offsetX;
      const y = (e.clientY - rect.top) / this.zoom - this.layout.offsetY;
      return { x: Math.round(x), y: Math.round(y) };
    }

    _toDocPointFloat(e) {
      const rect = this.overlayCanvas.getBoundingClientRect();
      const x = (e.clientX - rect.left) / this.zoom - this.layout.offsetX;
      const y = (e.clientY - rect.top) / this.zoom - this.layout.offsetY;
      return { x: Math.round(x * 10) / 10, y: Math.round(y * 10) / 10 };
    }

    _hitTest(pt) {
      if (!this.doc) return null;
      const ctx = this.overlayCanvas.getContext('2d');
      const themeFont = this.doc.theme && this.doc.theme.fontFamily;
      const dist = (a, b) => Math.hypot(a.x - b.x, a.y - b.y);

      // 1. Check handles of single selected annotation first
      if (this.selectedIds.size === 1) {
        const sel = this.getSelected();
        if (sel && this.isAnnotationVisible(sel)) {
          if (sel.arrow) {
            if (sel.arrow.control && dist(pt, sel.arrow.control) <= 11) {
              return { ann: sel, part: 'arrow-control' };
            }
            if (dist(pt, sel.arrow.to) <= 11) return { ann: sel, part: 'arrow-to' };
            if (dist(pt, sel.arrow.from) <= 11) return { ann: sel, part: 'arrow-from' };
          }
          if (sel.targetBox) {
            const br = { x: sel.targetBox.x + sel.targetBox.w, y: sel.targetBox.y + sel.targetBox.h };
            if (dist(pt, br) <= 11) return { ann: sel, part: 'target-resize' };
          }
          if (sel.rect) {
            const tl = { x: sel.rect.x, y: sel.rect.y };
            const br = { x: sel.rect.x + sel.rect.w, y: sel.rect.y + sel.rect.h };
            if (dist(pt, tl) <= 11) return { ann: sel, part: 'rect-tl' };
            if (dist(pt, br) <= 11) return { ann: sel, part: 'rect-br' };
          }
          if (Array.isArray(sel.points) && sel.points.length > 0) {
            const b = this._pointsBounds(sel.points);
            if (b) {
              const pad = Math.max(6, (sel.strokeWidth || 4) / 2 + 3);
              const br = { x: b.x + b.w + pad, y: b.y + b.h + pad };
              if (dist(pt, br) <= 12) return { ann: sel, part: 'pen-br' };
            }
          }
        }
      }

      // 2. Hit test annotations top-to-bottom
      const list = this.doc.annotations || [];
      for (let i = list.length - 1; i >= 0; i--) {
        const a = list[i];
        if (!this.isAnnotationVisible(a)) continue;
        if (a.type === 'note' && a.rect) {
          const r = a.rect;
          if (pt.x >= r.x - 4 && pt.x <= r.x + r.w + 4 && pt.y >= r.y - 4 && pt.y <= r.y + r.h + 4) {
            return { ann: a, part: 'rect' };
          }
          continue;
        }
        if (a.label) {
          const b = R.measureLabelBox(ctx, a.label, themeFont);
          if (pt.x >= b.x - 4 && pt.x <= b.x + b.w + 4 && pt.y >= b.y - 4 && pt.y <= b.y + b.h + 4) {
            return { ann: a, part: 'label' };
          }
        }
        if (a.center) {
          const r = (a.radius || 18) + 6;
          if (dist(pt, a.center) <= r) return { ann: a, part: 'center' };
        }
        if (a.arrow && this._nearArrow(pt, a.arrow, 12)) {
          return { ann: a, part: 'arrow-body' };
        }
        if (a.targetBox) {
          const r = a.targetBox;
          if (pt.x >= r.x - 6 && pt.x <= r.x + r.w + 6 && pt.y >= r.y - 6 && pt.y <= r.y + r.h + 6) {
            return { ann: a, part: 'target-box' };
          }
        }
        if (a.rect) {
          const r = a.rect;
          if (pt.x >= r.x - 6 && pt.x <= r.x + r.w + 6 && pt.y >= r.y - 6 && pt.y <= r.y + r.h + 6) {
            return { ann: a, part: 'rect' };
          }
        }
        if (Array.isArray(a.points) && a.points.length > 0) {
          const tol = Math.max(9, (a.strokeWidth || 4) / 2 + 6);
          if (a.points.length === 1) {
            if (dist(pt, a.points[0]) <= tol) return { ann: a, part: 'pen' };
          } else {
            for (let j = 0; j < a.points.length - 1; j++) {
              if (this._distToSegment(pt, a.points[j], a.points[j + 1]) <= tol) {
                return { ann: a, part: 'pen' };
              }
            }
          }
        }
      }
      return null;
    }

    _nearArrow(pt, arrow, tol) {
      const steps = 14;
      const from = arrow.from;
      const to = arrow.to;
      const c = arrow.control;
      for (let i = 0; i <= steps; i++) {
        const t = i / steps;
        let x, y;
        if (arrow.style === 'curved' && c) {
          const inv = 1 - t;
          x = inv * inv * from.x + 2 * inv * t * c.x + t * t * to.x;
          y = inv * inv * from.y + 2 * inv * t * c.y + t * t * to.y;
        } else {
          x = from.x + (to.x - from.x) * t;
          y = from.y + (to.y - from.y) * t;
        }
        if (Math.hypot(pt.x - x, pt.y - y) <= tol) return true;
      }
      return false;
    }

    _bindPointerEvents() {
      this.overlayCanvas.addEventListener('contextmenu', (e) => {
        if (!this.doc) return;
        e.preventDefault();
        e.stopPropagation();
        this._commitInlineEditor();
        const pt = this._toDocPoint(e);
        const hit = this._hitTest(pt);
        if (hit) {
          if (!this.selectedIds.has(hit.ann.id)) {
            this.select(hit.ann.id, { additive: false, expandGroup: true });
          }
        } else {
          const ctx = this.overlayCanvas.getContext('2d');
          const mb = this._multiSelectionBounds(ctx);
          if (!(mb && pt.x >= mb.x && pt.x <= mb.x + mb.w && pt.y >= mb.y && pt.y <= mb.y + mb.h)) {
            this.select(null);
          }
        }
        this.onContextMenu({
          clientX: e.clientX,
          clientY: e.clientY,
          docPt: pt,
          hit: hit ? hit.ann : null,
          meta: this.getSelectionMeta(),
        });
      });

      this.overlayCanvas.addEventListener('mousedown', (e) => {
        if (!this.doc || e.button !== 0) return;
        this._commitInlineEditor();
        const pt = this._toDocPoint(e);

        if (this.tool === 'select') {
          const hit = this._hitTest(pt);
          if (!hit) {
            // Allow grabbing anywhere inside an active multi-selection bounding box to move all together
            if (!e.shiftKey && this.selectedIds.size > 1) {
              const ctx = this.overlayCanvas.getContext('2d');
              const mb = this._multiSelectionBounds(ctx);
              if (mb && pt.x >= mb.x && pt.x <= mb.x + mb.w && pt.y >= mb.y && pt.y <= mb.y + mb.h) {
                const list = this.getSelectedList();
                this.dragState = {
                  mode: 'edit-multi',
                  anns: list,
                  origs: list.map(a => JSON.parse(JSON.stringify(a))),
                  startPt: pt,
                  moved: false,
                  hitNull: true,
                };
                return;
              }
            }
            const baseIds = e.shiftKey ? new Set(this.selectedIds) : new Set();
            if (!e.shiftKey) this.select(null);
            this.dragState = {
              mode: 'marquee',
              startPt: pt,
              curPt: pt,
              baseIds,
              expandGroup: !e.altKey,
              fromTool: 'select',
              moved: false,
            };
            return;
          }
          if (e.shiftKey) {
            this.select(hit.ann.id, { additive: true, expandGroup: !e.altKey });
          } else if (!this.selectedIds.has(hit.ann.id)) {
            this.select(hit.ann.id, { additive: false, expandGroup: !e.altKey });
          } else {
            this.selectedId = hit.ann.id;
          }

          if (this.selectedIds.size > 1) {
            const list = this.getSelectedList();
            this.dragState = {
              mode: 'edit-multi',
              anns: list,
              origs: list.map(a => JSON.parse(JSON.stringify(a))),
              startPt: pt,
              moved: false,
            };
          } else {
            this.dragState = {
              mode: 'edit',
              ann: hit.ann,
              part: hit.part,
              startPt: pt,
              orig: JSON.parse(JSON.stringify(hit.ann)),
              moved: false,
            };
          }
          return;
        }

        if (this.tool === 'marquee') {
          const baseIds = e.shiftKey ? new Set(this.selectedIds) : new Set();
          if (!e.shiftKey) this.select(null);
          this.dragState = {
            mode: 'marquee',
            startPt: pt,
            curPt: pt,
            baseIds,
            expandGroup: !e.altKey,
            fromTool: 'marquee',
            moved: false,
          };
          return;
        }

        // Single-click tools: text, note & badge
        if (this.tool === 'text') {
          const ann = this._newBaseAnnotation('text');
          ann.label = {
            text: window.I18N ? window.I18N.tr('双击编辑手写文字') : '双击编辑手写文字',
            x: pt.x - 60, y: pt.y - 22,
            fontSize: 26,
            fontFamily: 'marker',
            style: this._lastTextStyle || 'sticky-paper',
            align: 'center',
          };
          this.doc.annotations.push(ann);
          this.select(ann.id);
          this.commitHistory();
          this.render();
          this.setTool('select');
          this.openInlineEditor(ann);
          return;
        }

        if (this.tool === 'note') {
          const ann = this._newBaseAnnotation('note');
          ann.color = '#8B5E34';
          ann.fill = 'yellow';
          ann.rect = { x: Math.max(12, pt.x - 140), y: Math.max(12, pt.y - 90), w: 290, h: 195 };
          ann.label = {
            text: window.I18N ? window.I18N.tr('写下你的备注或操作说明…') : '写下你的备注或操作说明…',
            x: ann.rect.x, y: ann.rect.y,
            fontSize: 26,
            fontFamily: 'marker',
            style: 'plain', align: 'left',
          };
          this.doc.annotations.push(ann);
          this.select(ann.id);
          this.commitHistory();
          this.render();
          this.setTool('select');
          this.openInlineEditor(ann);
          return;
        }

        if (this.tool === 'badge') {
          const nextNum = (this.doc.annotations || []).filter(a => a.type === 'badge').length + 1;
          const ann = this._newBaseAnnotation('badge');
          ann.number = nextNum;
          ann.center = { x: pt.x, y: pt.y };
          ann.radius = 18;
          this.doc.annotations.push(ann);
          this.select(ann.id);
          this.commitHistory();
          this.render();
          this.setTool('select');
          return;
        }

        if (this.tool === 'pen') {
          const fpt = this._toDocPointFloat(e);
          const ann = this._newBaseAnnotation('pen');
          ann.strokeWidth = this._penWidth || 4;
          if (this._penColor) ann.color = this._penColor;
          ann.points = [fpt];
          this.dragState = {
            mode: 'create-pen',
            startPt: pt,
            lastPt: fpt,
            preview: ann,
            moved: false,
          };
          this.renderOverlay();
          return;
        }

        const previewSeed = Math.floor(1000 + Math.random() * 89000);
        this.dragState = {
          mode: 'create',
          tool: this.tool,
          startPt: pt,
          previewSeed,
          preview: null,
          moved: false,
        };
        if (this.tool === 'callout') {
          this.dragState.preview = this._buildCreatePreview('callout', pt, pt, previewSeed);
          this.renderOverlay();
        }
      });

      window.addEventListener('mousemove', (e) => {
        if (!this.dragState) {
          if (this.doc && this.tool === 'select' && e.target === this.overlayCanvas) {
            const hpt = this._toDocPoint(e);
            let cur = 'default';
            if (this._hitTest(hpt)) {
              cur = 'move';
            } else if (this.selectedIds.size > 1) {
              const mb = this._multiSelectionBounds(this.overlayCanvas.getContext('2d'));
              if (mb && hpt.x >= mb.x && hpt.x <= mb.x + mb.w && hpt.y >= mb.y && hpt.y <= mb.y + mb.h) {
                cur = 'move';
              }
            }
            this.overlayCanvas.style.cursor = cur;
          }
          return;
        }
        if (!this.doc) return;
        const pt = this._toDocPoint(e);
        const dx = pt.x - this.dragState.startPt.x;
        const dy = pt.y - this.dragState.startPt.y;
        if (Math.hypot(dx, dy) > 2) this.dragState.moved = true;

        if (this.dragState.mode === 'edit') {
          this._applyEditDrag(this.dragState, pt, dx, dy);
          this.render();
          this.onSelect(this.dragState.ann);
        } else if (this.dragState.mode === 'edit-multi') {
          for (let i = 0; i < this.dragState.anns.length; i++) {
            const a = this.dragState.anns[i];
            const o = this.dragState.origs[i];
            this._restoreAndShift(a, o, dx, dy);
          }
          this.render();
        } else if (this.dragState.mode === 'marquee') {
          this.dragState.curPt = pt;
          if (this.dragState.moved) {
            this._selectInMarquee(this.dragState.startPt, pt, this.dragState.baseIds, this.dragState.expandGroup);
          }
          this.renderOverlay();
        } else if (this.dragState.mode === 'create-pen') {
          const fpt = this._toDocPointFloat(e);
          const lp = this.dragState.lastPt;
          if (Math.hypot(fpt.x - lp.x, fpt.y - lp.y) >= 1.8) {
            this.dragState.preview.points.push(fpt);
            this.dragState.lastPt = fpt;
            this.renderOverlay();
          }
        } else if (this.dragState.mode === 'create') {
          this.dragState.preview = this._buildCreatePreview(
            this.dragState.tool,
            this.dragState.startPt,
            pt,
            this.dragState.previewSeed
          );
          this.renderOverlay();
        }
      });

      window.addEventListener('mouseup', () => {
        if (!this.dragState || !this.doc) return;
        const ds = this.dragState;
        this.dragState = null;

        if (ds.mode === 'edit' || ds.mode === 'edit-multi') {
          if (ds.moved) {
            this.commitHistory();
            this.render();
          } else if (ds.hitNull) {
            this.select(null);
          }
        } else if (ds.mode === 'marquee') {
          if (ds.moved) {
            this._selectInMarquee(ds.startPt, ds.curPt, ds.baseIds, ds.expandGroup);
          }
          this.renderOverlay();
          this.onSelect(this.getSelected());
          if (ds.fromTool === 'marquee' && ds.moved) {
            this.setTool('select');
          }
        } else if (ds.mode === 'create-pen') {
          if (ds.preview && Array.isArray(ds.preview.points) && ds.preview.points.length > 0) {
            this.doc.annotations.push(ds.preview);
            this.select(ds.preview.id);
            this.commitHistory();
            this.render();
            this.setTool('select');
          } else {
            this.renderOverlay();
          }
        } else if (ds.mode === 'create') {
          if (ds.preview && ds.moved && (ds.preview.type !== 'callout' || ds.preview.arrow)) {
            this.doc.annotations.push(ds.preview);
            this.select(ds.preview.id);
            this.commitHistory();
            this.render();
            this.setTool('select');
            if (ds.preview.type === 'callout') {
              this.openInlineEditor(ds.preview);
            }
          } else {
            this.renderOverlay();
          }
        }
      });

      this.overlayCanvas.addEventListener('dblclick', (e) => {
        if (!this.doc) return;
        const pt = this._toDocPoint(e);
        const hit = this._hitTest(pt);
        if (hit && hit.ann.label) {
          this.select(hit.ann.id, { additive: false, expandGroup: false });
          this.openInlineEditor(hit.ann);
        }
      });
    }

    _restoreAndShift(a, orig, dx, dy) {
      if (a.label && orig.label) { a.label.x = orig.label.x + dx; a.label.y = orig.label.y + dy; }
      if (a.targetBox && orig.targetBox) { a.targetBox.x = orig.targetBox.x + dx; a.targetBox.y = orig.targetBox.y + dy; }
      if (a.rect && orig.rect) { a.rect.x = orig.rect.x + dx; a.rect.y = orig.rect.y + dy; }
      if (a.center && orig.center) { a.center.x = orig.center.x + dx; a.center.y = orig.center.y + dy; }
      if (a.arrow && orig.arrow) {
        a.arrow.from.x = orig.arrow.from.x + dx; a.arrow.from.y = orig.arrow.from.y + dy;
        a.arrow.to.x = orig.arrow.to.x + dx; a.arrow.to.y = orig.arrow.to.y + dy;
        if (a.arrow.control && orig.arrow.control) {
          a.arrow.control.x = orig.arrow.control.x + dx; a.arrow.control.y = orig.arrow.control.y + dy;
        }
      }
      if (Array.isArray(a.points) && Array.isArray(orig.points)) {
        a.points = orig.points.map(p => ({ x: p.x + dx, y: p.y + dy }));
      }
    }

    _applyEditDrag(ds, pt, dx, dy) {
      const a = ds.ann;
      const orig = ds.orig;
      const ctx = this.overlayCanvas.getContext('2d');
      const themeFont = this.doc.theme && this.doc.theme.fontFamily;

      switch (ds.part) {
        case 'label':
          a.label.x = orig.label.x + dx;
          a.label.y = orig.label.y + dy;
          if (a.type === 'callout' && a.arrow) {
            const newBox = R.measureLabelBox(ctx, a.label, themeFont);
            if (a.targetBox) {
              const anchors = R.computeArrowAnchors(newBox, a.targetBox);
              a.arrow.from = { x: Math.round(anchors.from.x), y: Math.round(anchors.from.y) };
              a.arrow.to = { x: Math.round(anchors.to.x), y: Math.round(anchors.to.y) };
              a.arrow.control = this._defaultControl(a.arrow.from, a.arrow.to);
            } else {
              const edgeFrom = this._labelEdgeAnchor(newBox, a.arrow.to);
              if (edgeFrom) {
                a.arrow.from = edgeFrom;
                a.arrow.control = this._defaultControl(a.arrow.from, a.arrow.to);
              } else {
                a.arrow.from = { x: orig.arrow.from.x + dx, y: orig.arrow.from.y + dy };
                if (orig.arrow.control) {
                  a.arrow.control = { x: Math.round(orig.arrow.control.x + dx * 0.5), y: Math.round(orig.arrow.control.y + dy * 0.5) };
                }
              }
            }
          }
          break;
        case 'arrow-from': a.arrow.from = { x: pt.x, y: pt.y }; break;
        case 'arrow-to': a.arrow.to = { x: pt.x, y: pt.y }; break;
        case 'arrow-control': a.arrow.control = { x: pt.x, y: pt.y }; break;
        case 'arrow-body':
          a.arrow.from = { x: orig.arrow.from.x + dx, y: orig.arrow.from.y + dy };
          a.arrow.to = { x: orig.arrow.to.x + dx, y: orig.arrow.to.y + dy };
          if (orig.arrow.control) {
            a.arrow.control = { x: orig.arrow.control.x + dx, y: orig.arrow.control.y + dy };
          }
          break;
        case 'target-box':
          a.targetBox.x = orig.targetBox.x + dx;
          a.targetBox.y = orig.targetBox.y + dy;
          if (a.arrow && a.label) {
            const lbox = R.measureLabelBox(ctx, a.label, themeFont);
            const anchors = R.computeArrowAnchors(lbox, a.targetBox);
            a.arrow.from = { x: Math.round(anchors.from.x), y: Math.round(anchors.from.y) };
            a.arrow.to = { x: Math.round(anchors.to.x), y: Math.round(anchors.to.y) };
            a.arrow.control = this._defaultControl(a.arrow.from, a.arrow.to);
          }
          break;
        case 'target-resize':
          a.targetBox.w = Math.max(16, pt.x - a.targetBox.x);
          a.targetBox.h = Math.max(16, pt.y - a.targetBox.y);
          break;
        case 'rect':
          a.rect.x = orig.rect.x + dx;
          a.rect.y = orig.rect.y + dy;
          break;
        case 'rect-tl':
          a.rect.x = Math.min(orig.rect.x + orig.rect.w - 16, pt.x);
          a.rect.y = Math.min(orig.rect.y + orig.rect.h - 16, pt.y);
          a.rect.w = orig.rect.x + orig.rect.w - a.rect.x;
          a.rect.h = orig.rect.y + orig.rect.h - a.rect.y;
          break;
        case 'rect-br':
          a.rect.w = Math.max(16, pt.x - a.rect.x);
          a.rect.h = Math.max(16, pt.y - a.rect.y);
          break;
        case 'center':
          a.center.x = orig.center.x + dx;
          a.center.y = orig.center.y + dy;
          break;
        case 'pen':
          if (Array.isArray(orig.points)) {
            a.points = orig.points.map(p => ({ x: p.x + dx, y: p.y + dy }));
          }
          break;
        case 'pen-br':
          if (Array.isArray(orig.points)) {
            const ob = this._pointsBounds(orig.points);
            if (ob) {
              const pad = Math.max(6, (a.strokeWidth || 4) / 2 + 3);
              const sx = ob.w >= 2 ? Math.max(12, pt.x - pad - ob.x) / ob.w : 1;
              const sy = ob.h >= 2 ? Math.max(12, pt.y - pad - ob.y) / ob.h : 1;
              a.points = orig.points.map(p => ({
                x: Math.round((ob.x + (p.x - ob.x) * sx) * 10) / 10,
                y: Math.round((ob.y + (p.y - ob.y) * sy) * 10) / 10,
              }));
            }
          }
          break;
      }
    }

    syncCalloutArrow(ann) {
      if (!ann || ann.type !== 'callout' || !ann.arrow || !ann.label || !this.doc) return;
      const ctx = this.overlayCanvas.getContext('2d');
      const themeFont = this.doc.theme && this.doc.theme.fontFamily;
      const newBox = R.measureLabelBox(ctx, ann.label, themeFont);
      if (ann.targetBox) {
        const anchors = R.computeArrowAnchors(newBox, ann.targetBox);
        ann.arrow.from = { x: Math.round(anchors.from.x), y: Math.round(anchors.from.y) };
        ann.arrow.to = { x: Math.round(anchors.to.x), y: Math.round(anchors.to.y) };
        ann.arrow.control = this._defaultControl(ann.arrow.from, ann.arrow.to);
      } else {
        const edgeFrom = this._labelEdgeAnchor(newBox, ann.arrow.to);
        if (edgeFrom) {
          ann.arrow.from = edgeFrom;
          ann.arrow.control = this._defaultControl(ann.arrow.from, ann.arrow.to);
        }
      }
    }

    _labelEdgeAnchor(box, targetPt) {
      const lcx = box.x + box.w / 2;
      const lcy = box.y + box.h / 2;
      const dx = targetPt.x - lcx;
      const dy = targetPt.y - lcy;
      const hx = box.w / 2 + 4;
      const hy = box.h / 2 + 4;
      const tx = Math.abs(dx) > 1e-6 ? hx / Math.abs(dx) : Infinity;
      const ty = Math.abs(dy) > 1e-6 ? hy / Math.abs(dy) : Infinity;
      const t = Math.min(tx, ty);
      if (!isFinite(t) || t >= 1) return null;
      return {
        x: Math.round(lcx + dx * t),
        y: Math.round(lcy + dy * t),
      };
    }

    _buildCreatePreview(tool, start, cur, seed) {
      const ann = this._newBaseAnnotation(tool);
      if (seed != null) ann.seed = seed;
      const rx = Math.min(start.x, cur.x);
      const ry = Math.min(start.y, cur.y);
      const rw = Math.max(10, Math.abs(cur.x - start.x));
      const rh = Math.max(10, Math.abs(cur.y - start.y));

      if (tool === 'callout') {
        const ctx = this.overlayCanvas.getContext('2d');
        const themeFont = this.doc && this.doc.theme && this.doc.theme.fontFamily;
        const label = {
          text: window.I18N ? window.I18N.tr('点这里') : '点这里',
          x: start.x,
          y: start.y,
          fontSize: 24,
          fontFamily: 'marker',
          style: 'sticky-paper',
          align: 'center',
        };
        const box = R.measureLabelBox(ctx, label, themeFont);
        label.x = Math.round(start.x - box.w / 2);
        label.y = Math.round(start.y - box.h / 2);
        ann.label = label;

        const from = this._labelEdgeAnchor({ ...box, x: label.x, y: label.y }, cur);
        if (from) {
          const to = { x: cur.x, y: cur.y };
          ann.arrow = {
            style: 'curved',
            from,
            to,
            control: this._defaultControl(from, to),
            head: 'sketch-filled',
          };
        }
        return ann;
      }

      if (tool === 'arrow') {
        ann.arrow = {
          style: 'curved',
          from: { x: start.x, y: start.y },
          to: { x: cur.x, y: cur.y },
          control: this._defaultControl(start, cur),
          head: 'sketch-filled',
        };
        return ann;
      }

      ann.rect = { x: rx, y: ry, w: rw, h: rh };
      if (tool === 'highlight') ann.color = '#F5C431';
      if (tool === 'redact') ann.redactStyle = 'mosaic';
      return ann;
    }

    _defaultControl(from, to) {
      const mx = (from.x + to.x) / 2;
      const my = (from.y + to.y) / 2;
      const dx = to.x - from.x;
      const dy = to.y - from.y;
      const dist = Math.hypot(dx, dy);
      if (dist < 10) return { x: mx, y: my };
      const bend = Math.min(36, dist * 0.18);
      return {
        x: Math.round(mx - (dy / dist) * bend),
        y: Math.round(my + (dx / dist) * bend),
      };
    }

    _newBaseAnnotation(type) {
      const theme = (this.doc && this.doc.theme) || {};
      const ann = {
        id: 'ann-' + Date.now().toString(36) + Math.floor(Math.random() * 999),
        type,
        color: theme.defaultColor || '#C93B2B',
        strokeWidth: theme.strokeWidth || 4.8,
        roughness: theme.roughness != null ? theme.roughness : 1.5,
        seed: Math.floor(1000 + Math.random() * 89000),
        opacity: 1,
      };
      if (typeof this.getNewAnnotationTiming === 'function') {
        const range = this.getNewAnnotationTiming();
        if (range && typeof range.startFrame === 'number' && typeof range.endFrame === 'number') {
          ann.startFrame = range.startFrame;
          ann.endFrame = range.endFrame;
        }
      }
      return ann;
    }

    _shiftAnnotation(a, dx, dy) {
      if (a.label) { a.label.x += dx; a.label.y += dy; }
      if (a.targetBox) { a.targetBox.x += dx; a.targetBox.y += dy; }
      if (a.rect) { a.rect.x += dx; a.rect.y += dy; }
      if (a.center) { a.center.x += dx; a.center.y += dy; }
      if (a.arrow) {
        a.arrow.from.x += dx; a.arrow.from.y += dy;
        a.arrow.to.x += dx; a.arrow.to.y += dy;
        if (a.arrow.control) { a.arrow.control.x += dx; a.arrow.control.y += dy; }
      }
      if (Array.isArray(a.points)) {
        for (const p of a.points) { p.x += dx; p.y += dy; }
      }
    }

    openInlineEditor(ann) {
      if (!ann || !ann.label) return;
      const ed = this.inlineEditor;
      ed.dataset.annId = ann.id;
      ed.value = ann.label.text || '';
      ed.style.display = 'block';

      if (ann.type === 'note' && ann.rect) {
        const r = ann.rect;
        const fs = (ann.label.fontSize || 26) * this.zoom;
        const isTransparent = ann.fill === 'transparent';
        ed.style.left = Math.round((r.x + this.layout.offsetX) * this.zoom) + 'px';
        ed.style.top = Math.round((r.y + this.layout.offsetY) * this.zoom) + 'px';
        ed.style.width = Math.max(180, Math.round(r.w * this.zoom)) + 'px';
        ed.style.height = Math.max(110, Math.round(r.h * this.zoom)) + 'px';
        ed.style.fontFamily = R.resolveFontStack('marker');
        ed.style.fontSize = Math.round(fs) + 'px';
        ed.style.color = isTransparent ? (ann.color || '#1E1B18') : '#2A2520';
        ed.style.background = isTransparent ? 'rgba(255, 253, 249, 0.78)' : '#FEF3C7';
        ed.focus();
        ed.select();
        return;
      }

      const ctx = this.overlayCanvas.getContext('2d');
      const m = R.measureLabelBox(ctx, ann.label, this.doc.theme && this.doc.theme.fontFamily);
      const isTransparentLabel = ann.label.style === 'plain' || ann.label.style === 'halo';
      ed.style.left = Math.round((m.x + this.layout.offsetX) * this.zoom) + 'px';
      ed.style.top = Math.round((m.y + this.layout.offsetY) * this.zoom) + 'px';
      ed.style.width = Math.max(150, Math.round(m.w * this.zoom) + 24) + 'px';
      ed.style.height = Math.max(46, Math.round(m.h * this.zoom) + 12) + 'px';
      ed.style.fontFamily = m.fontFamily;
      ed.style.fontSize = Math.round(m.fontSize * this.zoom) + 'px';
      ed.style.color = ann.color || '#C93B2B';
      ed.style.background = isTransparentLabel ? 'rgba(255, 253, 249, 0.78)' : '#FFF9E8';
      ed.focus();
      ed.select();
    }

    _bindInlineEditor() {
      const ed = this.inlineEditor;
      ed.addEventListener('keydown', (e) => {
        if (e.key === 'Enter' && !e.shiftKey) {
          e.preventDefault();
          this._commitInlineEditor();
        } else if (e.key === 'Escape') {
          ed.style.display = 'none';
          ed.dataset.annId = '';
        }
      });
      ed.addEventListener('blur', () => this._commitInlineEditor());
    }

    _commitInlineEditor() {
      const ed = this.inlineEditor;
      const id = ed.dataset.annId;
      if (!id || ed.style.display === 'none') return;
      ed.style.display = 'none';
      ed.dataset.annId = '';
      if (!this.doc) return;
      const ann = this.doc.annotations.find(a => a.id === id);
      if (ann && ann.label) {
        const val = ed.value.trim();
        if (val !== '') {
          ann.label.text = val;
          this.syncCalloutArrow(ann);
          this.commitHistory();
          this.render();
          this.onSelect(ann);
        }
      }
    }
  }

  global.MarkEditor = MarkEditor;
})(window);
