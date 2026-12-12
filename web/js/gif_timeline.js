// Lightweight, high-performance GIF Timeline & Segmented Annotation Controller.
// Uses Chromium/WebView2 native ImageDecoder (zero third-party decoders, lazy LRU frame cache)
// with aligned multi-row annotation lanes, auto-timed drawing mode, and 1-click In/Out points.
(function (global) {
  'use strict';

  const MAX_CACHE_FRAMES = 36;
  const FILMSTRIP_SAMPLES = 12;

  function clamp(v, lo, hi) {
    return Math.max(lo, Math.min(hi, v));
  }

  function formatSec(ms) {
    const s = Math.max(0, ms) / 1000;
    return s.toFixed(1) + 's';
  }

  class GIFTimelineController {
    constructor({ editor, onDocChange, onSelectAnnotation, onStateChange }) {
      this.editor = editor;
      this.onDocChange = onDocChange || (() => {});
      this.onSelectAnnotation = onSelectAnnotation || (() => {});
      this.onStateChange = onStateChange || (() => {});

      this.itemId = null;
      this.assetUrl = '';
      this.doc = null;
      this.isGIF = false;
      this.expanded = false;
      this.newAnnMode = 'segment'; // 'segment' (auto 1.5s from playhead) | 'full'

      this.decoder = null;
      this.frameCount = 0;
      this.frameDurations = []; // ms per frame
      this.frameCache = new Map(); // frameIndex -> HTMLCanvasElement (LRU)
      this.loadingSeq = 0;

      this.curFrame = 0;
      this.playing = false;
      this.playTimer = null;

      this.els = {};
      this.drag = null;
      this.isDraggingPill = false;
      this._bindDOM();

      if (this.editor) {
        this.editor.getNewAnnotationTiming = () => this.getDefaultTimingForNewAnnotation();
      }
    }

    get doc() {
      return (this.editor && this.editor.doc) ? this.editor.doc : this._fallbackDoc;
    }

    set doc(v) {
      this._fallbackDoc = v;
    }

    _el(id) {
      return document.getElementById(id);
    }

    _bindDOM() {
      this.els = {
        miniBar: this._el('gif-mini-bar'),
        miniPlay: this._el('btn-gif-mini-play'),
        miniInfo: this._el('gif-mini-info'),
        miniOpen: this._el('btn-gif-open-tl'),

        drawer: this._el('gif-timeline-drawer'),
        btnPlay: this._el('btn-tl-play'),
        btnPrev: this._el('btn-tl-prev'),
        btnNext: this._el('btn-tl-next'),
        timeReadout: this._el('tl-time-readout'),
        speedBtns: Array.from(document.querySelectorAll('.tl-speed-btn')),
        btnResetTrim: this._el('btn-tl-reset-trim'),
        btnClose: this._el('btn-tl-close'),

        filmTrack: this._el('tl-film-track'),
        filmCanvas: this._el('tl-film-canvas'),
        trimMaskL: this._el('tl-trim-mask-l'),
        trimMaskR: this._el('tl-trim-mask-r'),
        trimWindow: this._el('tl-trim-window'),
        trimHandleL: this._el('tl-trim-handle-l'),
        trimHandleR: this._el('tl-trim-handle-r'),
        playhead: this._el('tl-playhead'),

        btnModeSeg: this._el('btn-tl-mode-seg'),
        btnModeFull: this._el('btn-tl-mode-full'),
        annLanes: this._el('tl-ann-lanes'),
        annCountSub: this._el('tl-ann-count-sub'),
        annLabel: this._el('tl-ann-label'),
        annBtnStart: this._el('btn-tl-ann-start'),
        annBtnEnd: this._el('btn-tl-ann-end'),
        annBtnFull: this._el('btn-tl-ann-full'),
      };

      if (this.els.miniOpen) {
        this.els.miniOpen.onclick = () => this.openDrawer();
      }
      if (this.els.miniPlay) {
        this.els.miniPlay.onclick = () => this.toggleAnyPlay();
      }
      if (this.els.btnClose) {
        this.els.btnClose.onclick = () => this.closeDrawer();
      }
      if (this.els.btnPlay) {
        this.els.btnPlay.onclick = () => this.togglePlay();
      }
      if (this.els.btnPrev) {
        this.els.btnPrev.onclick = () => this.stepFrame(-1);
      }
      if (this.els.btnNext) {
        this.els.btnNext.onclick = () => this.stepFrame(1);
      }
      this.els.speedBtns.forEach(btn => {
        btn.onclick = () => {
          const sp = parseFloat(btn.dataset.speed || '1') || 1;
          this.setSpeed(sp);
        };
      });
      if (this.els.btnResetTrim) {
        this.els.btnResetTrim.onclick = () => this.resetEdit();
      }

      if (this.els.btnModeSeg) {
        this.els.btnModeSeg.onclick = () => this.setNewAnnotationMode('segment');
      }
      if (this.els.btnModeFull) {
        this.els.btnModeFull.onclick = () => this.setNewAnnotationMode('full');
      }
      if (this.els.annBtnStart) {
        this.els.annBtnStart.onclick = () => this.applySelectedTimingPreset('set-start');
      }
      if (this.els.annBtnEnd) {
        this.els.annBtnEnd.onclick = () => this.applySelectedTimingPreset('set-end');
      }
      if (this.els.annBtnFull) {
        this.els.annBtnFull.onclick = () => this.applySelectedTimingPreset('full');
      }

      // Filmstrip scrub & trim handle drag
      if (this.els.filmTrack) {
        this.els.filmTrack.addEventListener('pointerdown', (e) => {
          if (this.frameCount <= 0) return;
          e.preventDefault();
          const target = e.target;
          let kind = 'scrub';
          if (target === this.els.trimHandleL || target.closest('#tl-trim-handle-l')) kind = 'trim-l';
          else if (target === this.els.trimHandleR || target.closest('#tl-trim-handle-r')) kind = 'trim-r';

          if (kind === 'scrub') this.stopPlay();
          this.drag = { kind, pointerId: e.pointerId };
          try { this.els.filmTrack.setPointerCapture(e.pointerId); } catch {}
          this._handleFilmPointer(e);
        });
        this.els.filmTrack.addEventListener('pointermove', (e) => {
          if (!this.drag || (this.drag.kind !== 'scrub' && this.drag.kind !== 'trim-l' && this.drag.kind !== 'trim-r')) return;
          this._handleFilmPointer(e);
        });
        const endFilmDrag = () => {
          if (!this.drag) return;
          const wasTrim = this.drag.kind === 'trim-l' || this.drag.kind === 'trim-r';
          this.drag = null;
          if (wasTrim) this.onDocChange();
        };
        this.els.filmTrack.addEventListener('pointerup', endFilmDrag);
        this.els.filmTrack.addEventListener('pointercancel', endFilmDrag);
      }
    }

    setNewAnnotationMode(mode) {
      this.newAnnMode = mode === 'full' ? 'full' : 'segment';
      if (this.els.btnModeSeg) this.els.btnModeSeg.classList.toggle('active', this.newAnnMode === 'segment');
      if (this.els.btnModeFull) this.els.btnModeFull.classList.toggle('active', this.newAnnMode === 'full');
    }

    getDefaultTimingForNewAnnotation() {
      if (!this.isGIF || !this.expanded || this.frameCount <= 1 || this.newAnnMode !== 'segment') {
        return null;
      }
      const te = this._effectiveTrimEnd();
      const sp = this._effectiveSpeed();
      let acc = 0;
      let endF = this.curFrame;
      for (let i = this.curFrame; i <= te; i++) {
        endF = i;
        acc += (this.frameDurations[i] || 100) / sp;
        if (acc >= 1500) break;
      }
      // Guarantee at least 2 frames if space permits so the range bar is easy to grab
      if (endF === this.curFrame && this.curFrame < te) {
        endF = Math.min(te, this.curFrame + 2);
      }
      return { startFrame: this.curFrame, endFrame: clamp(endF, this.curFrame, Math.max(0, this.frameCount - 1)) };
    }

    _frameFromClientX(el, clientX) {
      const rect = el.getBoundingClientRect();
      if (rect.width <= 1 || this.frameCount <= 1) return 0;
      const ratio = clamp((clientX - rect.left) / rect.width, 0, 1);
      return Math.round(ratio * (this.frameCount - 1));
    }

    _handleFilmPointer(e) {
      if (!this.drag || !this.els.filmTrack) return;
      const f = this._frameFromClientX(this.els.filmTrack, e.clientX);
      const edit = this._ensureGifEdit();
      if (this.drag.kind === 'scrub') {
        this.seekFrame(f);
      } else if (this.drag.kind === 'trim-l') {
        const hi = this._effectiveTrimEnd();
        edit.trimStart = clamp(f, 0, hi);
        if (this.curFrame < edit.trimStart) this.seekFrame(edit.trimStart);
        this._renderTimelineChrome();
      } else if (this.drag.kind === 'trim-r') {
        const lo = edit.trimStart || 0;
        edit.trimEnd = clamp(f, lo, Math.max(0, this.frameCount - 1));
        if (this.curFrame > edit.trimEnd) this.seekFrame(edit.trimEnd);
        this._renderTimelineChrome();
      }
    }

    _ensureGifEdit() {
      if (!this.doc) return { trimStart: 0, trimEnd: Math.max(0, this.frameCount - 1), speed: 1 };
      if (!this.doc.gifEdit) {
        this.doc.gifEdit = { trimStart: 0, trimEnd: Math.max(0, this.frameCount - 1), speed: 1 };
      }
      return this.doc.gifEdit;
    }

    _effectiveTrimStart() {
      const s = (this.doc && this.doc.gifEdit && typeof this.doc.gifEdit.trimStart === 'number')
        ? this.doc.gifEdit.trimStart : 0;
      return clamp(s, 0, Math.max(0, this.frameCount - 1));
    }

    _effectiveTrimEnd() {
      const last = Math.max(0, this.frameCount - 1);
      const e = (this.doc && this.doc.gifEdit && typeof this.doc.gifEdit.trimEnd === 'number' && this.doc.gifEdit.trimEnd > 0)
        ? this.doc.gifEdit.trimEnd : last;
      return clamp(e, this._effectiveTrimStart(), last);
    }

    _effectiveSpeed() {
      const sp = (this.doc && this.doc.gifEdit && this.doc.gifEdit.speed) || 1;
      return clamp(sp, 0.25, 4);
    }

    _hasNonDefaultEdit() {
      if (!this.doc) return false;
      const ed = this.doc.gifEdit;
      const last = Math.max(0, this.frameCount - 1);
      if (ed) {
        if ((ed.trimStart || 0) > 0) return true;
        if (ed.trimEnd > 0 && (this.frameCount <= 0 || ed.trimEnd < last)) return true;
        if (ed.speed && Math.abs(ed.speed - 1) > 0.01) return true;
      }
      return false;
    }

    _hasTimedAnnotations() {
      if (!this.doc || !Array.isArray(this.doc.annotations)) return false;
      return this.doc.annotations.some(a => typeof a.startFrame === 'number' || typeof a.endFrame === 'number');
    }

    _needsFrameDrivenPlayback() {
      return this.isGIF && (this._hasTimedAnnotations() || this._hasNonDefaultEdit());
    }

    isFrameDriven() {
      return this.isGIF && (this.expanded || (this._needsFrameDrivenPlayback() && this.frameCount > 1));
    }

    _disposeDecoder() {
      this.stopPlay();
      if (this.decoder) {
        try { this.decoder.close(); } catch {}
        this.decoder = null;
      }
      this.frameCache.clear();
      this.frameCount = 0;
      this.frameDurations = [];
    }

    attach(item, doc, assetUrl, { autoOpen = false } = {}) {
      const isGIF = Boolean(item && item.assetFile && /\.gif$/i.test(item.assetFile));
      const sameItem = isGIF && this.itemId === item.id && this.assetUrl === assetUrl;
      this.isGIF = isGIF;
      this.doc = doc;

      if (!isGIF) {
        this.itemId = null;
        this.assetUrl = '';
        this.expanded = false;
        this._disposeDecoder();
        if (this.els.miniBar) this.els.miniBar.style.display = 'none';
        if (this.els.drawer) this.els.drawer.style.display = 'none';
        return;
      }

      if (!sameItem) {
        this._disposeDecoder();
        this.itemId = item.id;
        this.assetUrl = assetUrl;
        this.curFrame = 0;
        this.expanded = false;
      }

      this._syncMiniBar(true);
      if (autoOpen || this.expanded) {
        this.openDrawer();
      } else {
        if (this.els.miniBar) this.els.miniBar.style.display = 'inline-flex';
        if (this.els.drawer) this.els.drawer.style.display = 'none';
        if (this._needsFrameDrivenPlayback()) {
          this._prepareCollapsedPoster();
        }
      }
    }

    async toggleAnyPlay() {
      if (!this.isGIF) return;
      if (this.isFrameDriven()) {
        this.togglePlay();
        return;
      }
      if (this._needsFrameDrivenPlayback()) {
        const ready = await this._ensureDecoded();
        if (ready && this.frameCount > 1) {
          const ts = this._effectiveTrimStart();
          const te = this._effectiveTrimEnd();
          this.curFrame = clamp(this.curFrame, ts, te);
          await this.seekFrame(this.curFrame);
          this.startPlay();
          return;
        }
      }
      if (this.editor && this.editor.isGIF) {
        const paused = this.editor.setGIFPaused(!this.editor.gifPaused);
        this._syncMiniBar(paused);
        this.onStateChange({ expanded: false, playing: !paused, layoutChanged: false });
      }
    }

    async _prepareCollapsedPoster() {
      if (!this.isGIF || !this.doc || this.expanded || !this._needsFrameDrivenPlayback()) return;
      const itemId = this.itemId;
      const assetUrl = this.assetUrl;
      const ready = await this._ensureDecoded();
      if (!ready || !this.isGIF || this.expanded || this.itemId !== itemId || this.assetUrl !== assetUrl) return;
      if (!this._needsFrameDrivenPlayback() || this.frameCount <= 1) return;

      const ts = this._effectiveTrimStart();
      const te = this._effectiveTrimEnd();
      this.curFrame = clamp(this.curFrame, ts, te);
      await this.seekFrame(this.curFrame);
      if (!this.isGIF || this.expanded || this.itemId !== itemId || this.assetUrl !== assetUrl) return;
      this._syncMiniBar(!this.playing);
    }

    syncDocState() {
      if (!this.isGIF) return;
      if (this.expanded) {
        this.syncSelection();
        return;
      }
      if (this._needsFrameDrivenPlayback()) {
        if (!this.editor || !this.editor.gifTimelineActive) {
          this._prepareCollapsedPoster();
        } else {
          this._syncMiniBar(!this.playing);
        }
      } else if (this.editor && this.editor.gifTimelineActive) {
        this.stopPlay();
        this.editor.gifPaused = true;
        this.editor.setGIFFrameDisplay(null, null);
        this._syncMiniBar(true);
        this.onStateChange({ expanded: false, playing: false, layoutChanged: false });
      } else {
        this._syncMiniBar(this.editor ? this.editor.gifPaused : true);
      }
    }

    detach() {
      this.expanded = false;
      this.isGIF = false;
      this.itemId = null;
      this.assetUrl = '';
      this.doc = null;
      this._disposeDecoder();
      if (this.els.miniBar) this.els.miniBar.style.display = 'none';
      if (this.els.drawer) this.els.drawer.style.display = 'none';
    }

    async openDrawer() {
      if (!this.isGIF || !this.doc) return;
      this.stopPlay();
      this.expanded = true;
      if (this.els.miniBar) this.els.miniBar.style.display = 'none';
      if (this.els.drawer) this.els.drawer.style.display = 'flex';
      this.setNewAnnotationMode(this.newAnnMode);
      this.onStateChange({ expanded: true, playing: this.playing, layoutChanged: true });

      const ready = await this._ensureDecoded();
      if (!ready || !this.expanded) return;

      const ts = this._effectiveTrimStart();
      const te = this._effectiveTrimEnd();
      this.curFrame = clamp(this.curFrame, ts, te);
      await this.seekFrame(this.curFrame);
      this._renderFilmstrip();
      this._renderTimelineChrome();
      this.syncSelection();
    }

    closeDrawer() {
      if (!this.expanded) return;
      this.stopPlay();
      this.expanded = false;
      if (this.els.drawer) this.els.drawer.style.display = 'none';
      if (this.isGIF && this.els.miniBar) {
        this.els.miniBar.style.display = 'inline-flex';
      }

      if (this._needsFrameDrivenPlayback() && this.frameCount > 1) {
        // Keep paused on the current frame with frame-driven segmented annotations intact.
        const ts = this._effectiveTrimStart();
        const te = this._effectiveTrimEnd();
        this.curFrame = clamp(this.curFrame, ts, te);
        this._syncMiniBar(true);
        this.onStateChange({ expanded: false, playing: false, layoutChanged: true });
        return;
      }

      this._syncMiniBar(true);
      if (this.editor && this.editor.isGIF) {
        this.editor.gifPaused = true;
        this.editor.setGIFFrameDisplay(null, null);
      }
      this.onStateChange({ expanded: false, playing: false, layoutChanged: true });
    }

    _syncMiniBar(paused) {
      if (!this.els.miniBar) return;
      if (this.els.miniPlay) {
        this.els.miniPlay.textContent = paused ? '▶' : '⏸';
        this.els.miniPlay.title = paused ? '播放 GIF' : '暂停 GIF';
      }
      if (this.els.miniInfo) {
        const parts = ['GIF'];
        const sp = this._effectiveSpeed();
        if (Math.abs(sp - 1) > 0.01) parts.push(`${sp}×`);
        if (this._hasNonDefaultEdit()) parts.push('已裁剪');
        if (this._hasTimedAnnotations()) parts.push('分段标注');
        this.els.miniInfo.textContent = parts.join(' · ');
      }
    }

    async _ensureDecoded() {
      if (this.decoder && this.frameCount > 0) return true;
      if (!this.assetUrl) return false;
      if (typeof global.ImageDecoder === 'undefined') {
        if (this.els.timeReadout) this.els.timeReadout.textContent = '当前环境不支持帧级解码';
        return false;
      }

      const seq = ++this.loadingSeq;
      try {
        const resp = await fetch(this.assetUrl);
        if (!resp.ok) throw new Error('HTTP ' + resp.status);
        const buf = await resp.arrayBuffer();
        if (seq !== this.loadingSeq) return false;

        const dec = new global.ImageDecoder({ data: buf, type: 'image/gif' });
        await dec.tracks.ready;
        if (seq !== this.loadingSeq) {
          try { dec.close(); } catch {}
          return false;
        }
        const track = dec.tracks.selectedTrack;
        const count = Math.max(1, (track && track.frameCount) || 1);
        this.decoder = dec;
        this.frameCount = count;
        this.frameDurations = new Array(count).fill(100);

        const f0 = await this.decodeFrame(0);
        if (seq !== this.loadingSeq) return false;
        if (f0 && this.frameDurations[0] > 0) {
          const baseDur = this.frameDurations[0];
          for (let i = 1; i < count; i++) this.frameDurations[i] = baseDur;
        }
        return true;
      } catch {
        if (this.els.timeReadout) this.els.timeReadout.textContent = 'GIF 解码失败';
        return false;
      }
    }

    async decodeFrame(idx) {
      if (!this.decoder || this.frameCount <= 0) return null;
      const fi = clamp(Math.round(idx), 0, this.frameCount - 1);
      if (this.frameCache.has(fi)) {
        const hit = this.frameCache.get(fi);
        this.frameCache.delete(fi);
        this.frameCache.set(fi, hit);
        return hit;
      }
      try {
        const res = await this.decoder.decode({ frameIndex: fi, completeFramesOnly: true });
        const vf = res.image;
        const durUs = vf.duration;
        if (typeof durUs === 'number' && durUs > 0) {
          this.frameDurations[fi] = clamp(Math.round(durUs / 1000), 20, 4000);
        }
        const c = document.createElement('canvas');
        c.width = vf.displayWidth || vf.codedWidth || 1;
        c.height = vf.displayHeight || vf.codedHeight || 1;
        c.naturalWidth = c.width;
        c.naturalHeight = c.height;
        c.getContext('2d').drawImage(vf, 0, 0, c.width, c.height);
        vf.close();

        this.frameCache.set(fi, c);
        if (this.frameCache.size > MAX_CACHE_FRAMES) {
          const oldestKey = this.frameCache.keys().next().value;
          this.frameCache.delete(oldestKey);
        }
        return c;
      } catch {
        return null;
      }
    }

    async seekFrame(idx) {
      if (!this.isGIF || !this.doc || this.frameCount <= 0) return;
      const itemId = this.itemId;
      const fi = clamp(Math.round(idx), 0, this.frameCount - 1);
      this.curFrame = fi;
      const frameCanvas = await this.decodeFrame(fi);
      if (!frameCanvas || !this.isGIF || this.itemId !== itemId) return;
      if ((this.expanded || this._needsFrameDrivenPlayback()) && this.editor) {
        this.editor.setGIFFrameDisplay(fi, frameCanvas);
      }
      if (this.expanded) {
        this._renderTimelineChrome();
      }
    }

    stepFrame(delta) {
      if (!this.expanded || this.frameCount <= 0) return;
      this.stopPlay();
      const ts = this._effectiveTrimStart();
      const te = this._effectiveTrimEnd();
      let next = this.curFrame + delta;
      if (next < ts) next = te;
      if (next > te) next = ts;
      this.seekFrame(next);
    }

    togglePlay() {
      if (!this.isFrameDriven() || this.frameCount <= 1) return;
      if (this.playing) this.stopPlay();
      else this.startPlay();
    }

    startPlay() {
      if (this.playing || !this.isFrameDriven() || this.frameCount <= 1) return;
      this.playing = true;
      this._syncPlayButton();
      if (!this.expanded) this._syncMiniBar(false);
      this.onStateChange({ expanded: this.expanded, playing: true, layoutChanged: false });

      const tick = async () => {
        if (!this.playing || !this.isFrameDriven()) return;
        const ts = this._effectiveTrimStart();
        const te = this._effectiveTrimEnd();
        let next = this.curFrame + 1;
        if (next > te || next < ts) next = ts;
        await this.seekFrame(next);
        if (!this.playing || !this.isFrameDriven()) return;
        const rawMs = this.frameDurations[this.curFrame] || 100;
        const waitMs = Math.max(20, Math.round(rawMs / this._effectiveSpeed()));
        this.playTimer = setTimeout(tick, waitMs);
      };
      const rawMs = this.frameDurations[this.curFrame] || 100;
      const waitMs = Math.max(20, Math.round(rawMs / this._effectiveSpeed()));
      this.playTimer = setTimeout(tick, waitMs);
    }

    stopPlay() {
      const wasPlaying = this.playing;
      this.playing = false;
      if (this.playTimer) {
        clearTimeout(this.playTimer);
        this.playTimer = null;
      }
      this._syncPlayButton();
      if (!this.expanded && this._needsFrameDrivenPlayback()) {
        this._syncMiniBar(true);
      }
      if (wasPlaying || this.expanded) {
        this.onStateChange({ expanded: this.expanded, playing: false, layoutChanged: false });
      }
    }

    _syncPlayButton() {
      if (!this.els.btnPlay) return;
      this.els.btnPlay.textContent = this.playing ? '⏸' : '▶';
      this.els.btnPlay.title = this.playing ? '暂停 (Space)' : '播放预览 (Space)';
    }

    setSpeed(sp) {
      if (!this.doc) return;
      const edit = this._ensureGifEdit();
      edit.speed = clamp(sp, 0.25, 4);
      this._renderTimelineChrome();
      this.onDocChange();
    }

    resetEdit() {
      if (!this.doc) return;
      delete this.doc.gifEdit;
      this._renderTimelineChrome();
      this.onDocChange();
    }

    _timeAtFrameMs(frameIdx) {
      let total = 0;
      const hi = clamp(frameIdx, 0, Math.max(0, this.frameCount - 1));
      for (let i = 0; i < hi; i++) total += (this.frameDurations[i] || 100);
      return total / this._effectiveSpeed();
    }

    _totalMsInRange(fromFrame, toFrame) {
      let total = 0;
      const lo = clamp(fromFrame, 0, Math.max(0, this.frameCount - 1));
      const hi = clamp(toFrame, lo, Math.max(0, this.frameCount - 1));
      for (let i = lo; i <= hi; i++) total += (this.frameDurations[i] || 100);
      return total / this._effectiveSpeed();
    }

    async _renderFilmstrip() {
      const cv = this.els.filmCanvas;
      const track = this.els.filmTrack;
      if (!cv || !track || !this.decoder || this.frameCount <= 0) return;

      const dpr = Math.min(2, window.devicePixelRatio || 1);
      const cssW = Math.max(260, Math.round(track.clientWidth || 620));
      const cssH = 42;
      cv.width = Math.round(cssW * dpr);
      cv.height = Math.round(cssH * dpr);
      const ctx = cv.getContext('2d');
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      ctx.fillStyle = '#EFECE5';
      ctx.fillRect(0, 0, cssW, cssH);

      const samples = Math.min(FILMSTRIP_SAMPLES, this.frameCount);
      const cellW = cssW / samples;
      const seq = this.loadingSeq;

      for (let i = 0; i < samples; i++) {
        const fi = samples === 1 ? 0 : Math.round((i / (samples - 1)) * (this.frameCount - 1));
        const fr = await this.decodeFrame(fi);
        if (seq !== this.loadingSeq || !this.expanded) return;
        if (!fr) continue;

        const x = i * cellW;
        const scale = Math.max(cellW / fr.width, cssH / fr.height);
        const sw = cellW / scale;
        const sh = cssH / scale;
        const sx = (fr.width - sw) / 2;
        const sy = (fr.height - sh) / 2;
        ctx.drawImage(fr, sx, sy, sw, sh, x, 0, cellW, cssH);
        if (i > 0) {
          ctx.fillStyle = 'rgba(30, 27, 24, 0.16)';
          ctx.fillRect(x, 0, 1, cssH);
        }
      }
    }

    _renderTimelineChrome() {
      if (!this.expanded) return;
      const ts = this._effectiveTrimStart();
      const te = this._effectiveTrimEnd();
      const sp = this._effectiveSpeed();
      const last = Math.max(1, this.frameCount - 1);

      const pStart = (ts / last) * 100;
      const pEnd = (te / last) * 100;
      const pCur = (this.curFrame / last) * 100;

      if (this.els.trimMaskL) this.els.trimMaskL.style.width = `${pStart}%`;
      if (this.els.trimMaskR) this.els.trimMaskR.style.width = `${100 - pEnd}%`;
      if (this.els.trimWindow) {
        this.els.trimWindow.style.left = `${pStart}%`;
        this.els.trimWindow.style.width = `${Math.max(1.5, pEnd - pStart)}%`;
      }
      if (this.els.playhead) {
        this.els.playhead.style.left = `${pCur}%`;
      }

      if (this.els.timeReadout) {
        const curMs = this._totalMsInRange(ts, Math.max(ts, this.curFrame)) - ((this.frameDurations[this.curFrame] || 100) / sp);
        const totMs = this._totalMsInRange(ts, te);
        this.els.timeReadout.textContent = `${formatSec(Math.max(0, curMs))} / ${formatSec(totMs)} · 帧 ${this.curFrame + 1}/${this.frameCount}`;
      }

      this.els.speedBtns.forEach(btn => {
        const v = parseFloat(btn.dataset.speed || '1') || 1;
        btn.classList.toggle('active', Math.abs(v - sp) < 0.02);
      });
      if (this.els.btnResetTrim) {
        this.els.btnResetTrim.style.display = this._hasNonDefaultEdit() ? 'inline-flex' : 'none';
      }
      this._syncPlayButton();
      // Keep playhead line synced inside packed annotation rows even during active pill drag
      if (this.els.annLanes) {
        this.els.annLanes.querySelectorAll('.tl-lane-playhead').forEach(el => {
          el.style.left = `${pCur}%`;
        });
      }
      if (!this.isDraggingPill) {
        this.syncSelection();
      }
    }

    _packAnnotationsIntoRows(anns, last) {
      // Greedy interval packing: sequential non-overlapping annotations share the SAME compact row!
      // Only annotations that genuinely overlap in time spill onto an extra row.
      const entries = anns.map((a, idx) => {
        const sf = clamp(typeof a.startFrame === 'number' ? a.startFrame : 0, 0, last);
        const ef = clamp(typeof a.endFrame === 'number' ? a.endFrame : last, sf, last);
        return { a, idx, sf, ef };
      });
      // Sort copy by startFrame (then shorter spans first) for optimal compact packing
      const sorted = [...entries].sort((x, y) => (x.sf - y.sf) || ((x.ef - x.sf) - (y.ef - y.sf)) || (x.idx - y.idx));
      const rows = []; // each row: { endFrame: number, items: [] }
      for (const item of sorted) {
        let placed = false;
        for (const r of rows) {
          if (item.sf > r.endFrame) {
            r.items.push(item);
            r.endFrame = item.ef;
            placed = true;
            break;
          }
        }
        if (!placed) {
          rows.push({ endFrame: item.ef, items: [item] });
        }
      }
      return rows;
    }

    _annShortName(a, idx) {
      if (a.label && a.label.text) return a.label.text.trim().slice(0, 10);
      if (a.type === 'badge') return `序号 ${a.number || idx + 1}`;
      const map = {
        callout: '批注', arrow: '箭头', pen: '画笔', text: '文字',
        note: '贴纸', rect: '方框', ellipse: '圆圈', highlight: '高亮',
        redact: '打码', sticker: '贴图',
      };
      return `${map[a.type] || '标注'} #${idx + 1}`;
    }

    _formatPillRangeText(a, idx, sf, ef, isTimed) {
      const name = this._annShortName(a, idx);
      if (!isTimed) return `${name} · 全程`;
      const sSec = formatSec(this._timeAtFrameMs(sf));
      const eSec = formatSec(this._timeAtFrameMs(ef) + (this.frameDurations[ef] || 100) / this._effectiveSpeed());
      return `${name} · ${sSec}–${eSec}`;
    }

    syncSelection() {
      if (!this.expanded || !this.doc || this.isDraggingPill) return;
      const lanesEl = this.els.annLanes;
      const lbl = this.els.annLabel;
      if (!lanesEl) return;

      const anns = this.doc.annotations || [];
      const sel = this.editor ? this.editor.getSelected() : null;
      const last = Math.max(0, this.frameCount - 1);
      const denom = Math.max(1, last);
      const pCur = (this.curFrame / denom) * 100;

      const hasSel = Boolean(sel);
      if (this.els.annBtnStart) this.els.annBtnStart.disabled = !hasSel;
      if (this.els.annBtnEnd) this.els.annBtnEnd.disabled = !hasSel;
      if (this.els.annBtnFull) this.els.annBtnFull.disabled = !hasSel;
      if (this.els.annCountSub) {
        this.els.annCountSub.textContent = `${anns.length} 条`;
      }

      if (lbl) {
        if (sel) {
          const idx = anns.indexOf(sel);
          const sf = clamp(typeof sel.startFrame === 'number' ? sel.startFrame : 0, 0, last);
          const ef = clamp(typeof sel.endFrame === 'number' ? sel.endFrame : last, sf, last);
          const isFull = typeof sel.startFrame !== 'number' && typeof sel.endFrame !== 'number';
          lbl.textContent = isFull
            ? `已选「${this._annShortName(sel, idx)}」· 全程`
            : `已选「${this._annShortName(sel, idx)}」· ${formatSec(this._timeAtFrameMs(sf))}–${formatSec(this._timeAtFrameMs(ef) + (this.frameDurations[ef] || 100) / this._effectiveSpeed())}`;
        } else {
          lbl.textContent = anns.length > 0
            ? '点击色条选中，拖两端调时长，或移播放头后点「设起点 / 设终点」'
            : '拖动上方播放头到想标注的画面，直接画箭头或序号即可分段出现';
        }
      }

      lanesEl.innerHTML = '';
      if (anns.length === 0) {
        const empty = document.createElement('div');
        empty.className = 'tl-ann-empty-guide';
        empty.textContent = '1. 拖动红色播放头定位画面  →  2. 画箭头 / 序号 / 打码自动分段  →  3. 拖色条两端或点「设起点 / 设终点」微调';
        lanesEl.appendChild(empty);
        return;
      }

      const packedRows = this._packAnnotationsIntoRows(anns, last);
      packedRows.forEach((rowInfo) => {
        const laneTrack = document.createElement('div');
        laneTrack.className = 'tl-lane-track';
        // Clicking empty space in lane scrubs playhead cleanly
        laneTrack.addEventListener('pointerdown', (e) => {
          if (e.target.closest('.tl-ann-pill')) return;
          this.stopPlay();
          const refTrack = this.els.filmTrack || laneTrack;
          this.seekFrame(this._frameFromClientX(refTrack, e.clientX));
        });

        // Continuous red playhead guide line synced with filmstrip
        const phLine = document.createElement('div');
        phLine.className = 'tl-lane-playhead';
        phLine.style.left = `${pCur}%`;
        laneTrack.appendChild(phLine);

        rowInfo.items.forEach(({ a, idx, sf, ef }) => {
          const isSel = Boolean(sel && sel.id === a.id);
          const isTimed = typeof a.startFrame === 'number' || typeof a.endFrame === 'number';

          const pill = document.createElement('div');
          pill.className = 'tl-ann-pill' + (isSel ? ' selected' : '') + (isTimed ? ' timed' : '');
          const applyPillGeom = (curS, curE, timedFlag) => {
            const lp = (curS / denom) * 100;
            const rawWp = ((curE - curS) / denom) * 100;
            const wp = Math.max(4.5, Math.min(100 - lp, rawWp));
            pill.style.left = `${Math.min(100 - wp, lp)}%`;
            pill.style.width = `${wp}%`;
            timeSpan.textContent = this._formatPillRangeText(a, idx, curS, curE, timedFlag);
          };
          if (a.color) pill.style.setProperty('--pill-c', a.color);

          const hl = document.createElement('span');
          hl.className = 'tl-ann-handle left';
          hl.title = '拖动调整出现时刻';
          const hr = document.createElement('span');
          hr.className = 'tl-ann-handle right';
          hr.title = '拖动调整消失时刻';

          const timeSpan = document.createElement('span');
          timeSpan.className = 'tl-ann-pill-txt';
          applyPillGeom(sf, ef, isTimed);
          pill.append(hl, timeSpan, hr);

          pill.addEventListener('pointerdown', (e) => {
            if (e.button !== 0) return;
            e.preventDefault();
            e.stopPropagation();
            this.stopPlay();

            // Measure permanent filmTrack BEFORE any selection callback so rect.width is ALWAYS valid!
            const trackRect = (this.els.filmTrack || laneTrack).getBoundingClientRect();
            const trackW = Math.max(80, trackRect.width);

            let mode = 'move';
            if (e.target.classList.contains('left')) mode = 'start';
            else if (e.target.classList.contains('right')) mode = 'end';

            // Enter drag guard BEFORE editor.select so syncSelection() never tears down this pill mid-drag!
            this.isDraggingPill = true;

            if (this.editor && (!sel || sel.id !== a.id)) {
              // Update visual selected class in-place without rebuilding DOM
              lanesEl.querySelectorAll('.tl-ann-pill.selected').forEach(p => p.classList.remove('selected'));
              pill.classList.add('selected');
              this.editor.select(a.id, { additive: false, expandGroup: false });
              this.onSelectAnnotation(a);
            }
            if (this.els.annBtnStart) this.els.annBtnStart.disabled = false;
            if (this.els.annBtnEnd) this.els.annBtnEnd.disabled = false;
            if (this.els.annBtnFull) this.els.annBtnFull.disabled = false;

            const startX = e.clientX;
            const origS = sf;
            const origE = ef;
            const spanFrames = origE - origS;
            let moved = false;
            let curS = origS;
            let curE = origE;

            const onMove = (me) => {
              const dxPx = me.clientX - startX;
              // Require 4px movement threshold so a simple click NEVER shifts timing or jumps to end
              if (!moved && Math.abs(dxPx) < 4) return;
              const df = Math.round((dxPx / trackW) * denom);
              if (df === 0 && !moved) return;
              moved = true;

              if (mode === 'start') {
                curS = clamp(origS + df, 0, origE);
                curE = origE;
                a.startFrame = curS;
                a.endFrame = curE;
                this.seekFrame(curS);
              } else if (mode === 'end') {
                curS = origS;
                curE = clamp(origE + df, origS, last);
                a.startFrame = curS;
                a.endFrame = curE;
                this.seekFrame(curE);
              } else {
                const ns = clamp(origS + df, 0, Math.max(0, last - spanFrames));
                curS = ns;
                curE = ns + spanFrames;
                a.startFrame = curS;
                a.endFrame = curE;
                if (this.curFrame < curS || this.curFrame > curE) {
                  this.seekFrame(curS);
                }
              }
              applyPillGeom(curS, curE, true);
              if (lbl) {
                lbl.textContent = `已选「${this._annShortName(a, idx)}」· ${formatSec(this._timeAtFrameMs(curS))}–${formatSec(this._timeAtFrameMs(curE) + (this.frameDurations[curE] || 100) / this._effectiveSpeed())}`;
              }
              if (this.editor) this.editor.render();
            };

            const onUp = () => {
              window.removeEventListener('pointermove', onMove);
              window.removeEventListener('pointerup', onUp);
              window.removeEventListener('pointercancel', onUp);
              this.isDraggingPill = false;

              // Pure click without drag: jump playhead into annotation range if currently outside
              if (!moved && (this.curFrame < origS || this.curFrame > origE)) {
                this.seekFrame(origS);
              }
              this.syncSelection();
              if (moved) {
                this.onDocChange();
                this._syncMiniBar(false);
              }
            };

            window.addEventListener('pointermove', onMove);
            window.addEventListener('pointerup', onUp);
            window.addEventListener('pointercancel', onUp);
          });

          laneTrack.appendChild(pill);
        });

        lanesEl.appendChild(laneTrack);
      });
    }

    applySelectedTimingPreset(preset) {
      if (!this.editor || !this.doc || this.frameCount <= 0) return;
      const sel = this.editor.getSelected();
      if (!sel) return;
      const last = Math.max(0, this.frameCount - 1);
      const curS = typeof sel.startFrame === 'number' ? sel.startFrame : 0;
      const curE = typeof sel.endFrame === 'number' ? sel.endFrame : last;

      if (preset === 'full') {
        delete sel.startFrame;
        delete sel.endFrame;
      } else if (preset === 'set-start') {
        sel.startFrame = this.curFrame;
        sel.endFrame = Math.max(this.curFrame, curE);
      } else if (preset === 'set-end') {
        sel.startFrame = Math.min(curS, this.curFrame);
        sel.endFrame = this.curFrame;
      }
      this.editor.render();
      this.syncSelection();
      this.onDocChange();
    }

    async buildComposePayload(doc, renderOverlayForFrame) {
      const anns = (doc && doc.annotations) || [];
      const hasTimed = anns.some(a => typeof a.startFrame === 'number' || typeof a.endFrame === 'number');
      const gifEdit = doc && doc.gifEdit ? {
        trimStart: doc.gifEdit.trimStart || 0,
        trimEnd: doc.gifEdit.trimEnd || 0,
        speed: doc.gifEdit.speed || 1,
      } : null;

      if (!hasTimed) {
        const frame = (doc && doc.canvas && doc.canvas.frame) || 'none';
        const pad = (doc && doc.canvas && doc.canvas.padding) || 0;
        if (anns.length === 0 && frame === 'none' && pad === 0) {
          return { segments: [], gifEdit };
        }
        const ov = await renderOverlayForFrame(null, null);
        return {
          segments: [{
            startFrame: 0,
            endFrame: 1 << 29,
            overlayPngBase64: ov.dataUrl,
            offsetX: ov.offsetX,
            offsetY: ov.offsetY,
          }],
          gifEdit,
        };
      }

      await this._ensureDecoded();
      const total = Math.max(1, this.frameCount);
      const last = total - 1;
      const ts = gifEdit ? clamp(gifEdit.trimStart || 0, 0, last) : 0;
      const te = gifEdit && gifEdit.trimEnd > 0 ? clamp(gifEdit.trimEnd, ts, last) : last;

      const boundsSet = new Set([ts, te + 1]);
      for (const a of anns) {
        const sf = typeof a.startFrame === 'number' ? clamp(a.startFrame, ts, te + 1) : ts;
        const ef = typeof a.endFrame === 'number' ? clamp(a.endFrame + 1, ts, te + 1) : te + 1;
        boundsSet.add(sf);
        boundsSet.add(ef);
      }
      const points = Array.from(boundsSet).sort((a, b) => a - b);

      const R = global.HandrawRenderer;
      const cacheBySig = new Map();
      const segments = [];
      for (let i = 0; i < points.length - 1; i++) {
        const s = points[i];
        const e = points[i + 1] - 1;
        if (e < s) continue;
        const activeIds = anns.filter(a => R.isAnnotationVisibleAtFrame(a, s)).map(a => a.id);
        const hasRedact = anns.some(a => a.type === 'redact' && R.isAnnotationVisibleAtFrame(a, s));
        const sig = hasRedact ? `frame:${s}:${activeIds.join(',')}` : activeIds.join(',');
        let ov = cacheBySig.get(sig);
        if (!ov) {
          const frameBg = hasRedact ? await this.decodeFrame(s) : null;
          ov = await renderOverlayForFrame(s, frameBg);
          cacheBySig.set(sig, ov);
        }
        segments.push({
          startFrame: s,
          endFrame: e,
          overlayPngBase64: ov.dataUrl,
          offsetX: ov.offsetX,
          offsetY: ov.offsetY,
        });
      }
      return { segments, gifEdit };
    }
  }

  global.GIFTimelineController = GIFTimelineController;
})(window);
