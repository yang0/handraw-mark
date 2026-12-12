// Figma-style infinite multi-image, sticky-note, and FigJam/Miro rich-table Project Board controller.
// v0.5.0: Marquee multi-select, Shift+click, Grouping/Ungrouping, Z-Index Layering, Alignment,
// proportional Table Scaling, Drag-Canvas-Element-into-Table-Cell, and full Right-Click Context Menus.
(function (global) {
  'use strict';

  const R = global.HandrawRenderer;

  const NOTE_COLORS = [
    { key: 'yellow', label: '奶油黄', bg: '#FEF3C7', border: '#E5C675', tape: 'rgba(227, 168, 72, 0.42)' },
    { key: 'pink', label: '樱花粉', bg: '#FCE7F3', border: '#E8A8C9', tape: 'rgba(218, 125, 168, 0.38)' },
    { key: 'green', label: '薄荷绿', bg: '#DCFCE7', border: '#8FD6AA', tape: 'rgba(85, 179, 123, 0.38)' },
    { key: 'blue', label: '天青蓝', bg: '#DBEAFE', border: '#93BDF4', tape: 'rgba(92, 152, 228, 0.38)' },
    { key: 'paper', label: '暖宣纸', bg: '#FFF9E8', border: '#D7C8AE', tape: 'rgba(183, 66, 39, 0.28)' },
  ];

  const TAG_PRESETS = [
    { text: '核心功能', color: 'blue' },
    { text: '待修复', color: 'red' },
    { text: '已完成', color: 'green' },
    { text: '设计参考', color: 'purple' },
    { text: '重点提示', color: 'yellow' },
    { text: '外链资料', color: 'orange' },
  ];

  const CELL_BG_COLORS = [
    { key: 'none', label: '无底色', bg: '#FFFDF9' },
    { key: 'yellow', label: '暖黄', bg: '#FEF9E3' },
    { key: 'red', label: '珊瑚红', bg: '#FEECEB' },
    { key: 'green', label: '薄荷绿', bg: '#EAF8EE' },
    { key: 'blue', label: '天青蓝', bg: '#EBF3FE' },
    { key: 'purple', label: '薰衣草', bg: '#F3ECFE' },
  ];

  const TABLE_HEADER_TINTS = [
    { key: 'paper', bg: '#EFEAE0', dot: '#C8BFB0' },
    { key: 'red', bg: '#FAE7E2', dot: '#C94B30' },
    { key: 'blue', bg: '#E3EEFC', dot: '#2A6BC2' },
    { key: 'green', bg: '#E1F4E7', dot: '#286E49' },
    { key: 'purple', bg: '#EFE6FC', dot: '#6D42B8' },
  ];

  const SECTION_THEMES = [
    { key: 'paper', label: '暖宣纸', bg: 'rgba(239, 234, 224, 0.42)', border: 'rgba(138, 126, 110, 0.55)', pillBg: '#EFEAE0', pillFg: '#3B342D', dot: '#C8BFB0' },
    { key: 'red', label: '朱砂红', bg: 'rgba(252, 230, 223, 0.38)', border: 'rgba(183, 66, 39, 0.52)', pillBg: '#FCE6DF', pillFg: '#A8361D', dot: '#C94B30' },
    { key: 'blue', label: '天青蓝', bg: 'rgba(219, 234, 254, 0.38)', border: 'rgba(37, 99, 235, 0.48)', pillBg: '#DBEAFE', pillFg: '#1D4ED8', dot: '#2563EB' },
    { key: 'green', label: '薄荷绿', bg: 'rgba(220, 252, 231, 0.42)', border: 'rgba(31, 122, 77, 0.48)', pillBg: '#DCFCE7', pillFg: '#166534', dot: '#1F7A4D' },
    { key: 'yellow', label: '奶油黄', bg: 'rgba(254, 243, 199, 0.45)', border: 'rgba(217, 119, 6, 0.5)', pillBg: '#FEF3C7', pillFg: '#92400E', dot: '#D97706' },
    { key: 'purple', label: '淡紫藤', bg: 'rgba(237, 233, 254, 0.42)', border: 'rgba(124, 58, 237, 0.48)', pillBg: '#EDE9FE', pillFg: '#6D28D9', dot: '#7C3AED' },
  ];

  const SVG_EDIT = '<svg width="14" height="14" viewBox="0 0 24 24" fill="none"><path d="M12 20h9" stroke="#FEF3C7" stroke-width="2" stroke-linecap="round"/><path d="M16.5 3.5a2.12 2.12 0 0 1 3 3L7 19l-4 1 1-4Z" fill="rgba(255,253,249,0.22)" stroke="#FFFDF9" stroke-width="1.9" stroke-linejoin="round"/></svg>';
  const SVG_CROP = '<svg width="14" height="14" viewBox="0 0 24 24" fill="none"><path d="M6 2v14a2 2 0 0 0 2 2h14" stroke="#7C3AED" stroke-width="2" stroke-linecap="round"/><path d="M18 22V8a2 2 0 0 0-2-2H2" stroke="#2563EB" stroke-width="2" stroke-linecap="round"/></svg>';
  const SVG_EXPORT = '<svg width="14" height="14" viewBox="0 0 24 24" fill="none"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" stroke="#1F7A4D" stroke-width="2" stroke-linecap="round"/><polyline points="7 10 12 15 17 10" stroke="#1F7A4D" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><line x1="12" y1="15" x2="12" y2="3" stroke="#1F7A4D" stroke-width="2" stroke-linecap="round"/></svg>';
  const SVG_CLOSE = '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>';
  const SVG_GRIP = '<svg width="14" height="14" viewBox="0 0 24 24" fill="currentColor"><circle cx="9" cy="6" r="1.6"/><circle cx="15" cy="6" r="1.6"/><circle cx="9" cy="12" r="1.6"/><circle cx="15" cy="12" r="1.6"/><circle cx="9" cy="18" r="1.6"/><circle cx="15" cy="18" r="1.6"/></svg>';
  const SVG_TAG = '<svg width="14" height="14" viewBox="0 0 24 24" fill="none"><path d="M12.6 2.6A2 2 0 0 0 11.2 2H4a2 2 0 0 0-2 2v7.2a2 2 0 0 0 .6 1.4l8.7 8.7a2.4 2.4 0 0 0 3.4 0l6.6-6.6a2.4 2.4 0 0 0 0-3.4z" fill="#FCE6DF" stroke="#C94B30" stroke-width="1.85"/><circle cx="7.5" cy="7.5" r="1.1" fill="#C94B30"/></svg>';
  const SVG_IMG = '<svg width="14" height="14" viewBox="0 0 24 24" fill="none"><rect x="3" y="3" width="18" height="18" rx="2.5" fill="#EDE9FE" stroke="#7C3AED" stroke-width="1.85"/><circle cx="9" cy="9" r="2" fill="#F59E0B"/><path d="m21 15-3.1-3.1a2 2 0 0 0-2.8 0L6 21" stroke="#7C3AED" stroke-width="1.85" stroke-linecap="round"/></svg>';
  const SVG_LINK = '<svg width="14" height="14" viewBox="0 0 24 24" fill="none"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71" stroke="#2563EB" stroke-width="2" stroke-linecap="round"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71" stroke="#1F7A4D" stroke-width="2" stroke-linecap="round"/></svg>';
  const SVG_EXT = '<svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="#2563EB" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/><polyline points="15 3 21 3 21 9"/><line x1="10" y1="14" x2="21" y2="3"/></svg>';
  const SVG_POPOUT = '<svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="#FEF3C7" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"><path d="M15 3h6v6"/><path d="M10 14 21 3"/><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/></svg>';
  const SVG_SPARK = '<svg width="14" height="14" viewBox="0 0 24 24" fill="none"><path d="M12 2.5 14.3 8.7 20.5 11 14.3 13.3 12 19.5 9.7 13.3 3.5 11 9.7 8.7 12 2.5Z" fill="#FEF3C7" stroke="#C94B30" stroke-width="1.9" stroke-linejoin="round"/></svg>';
  const SVG_IMPORT = '<svg width="14" height="14" viewBox="0 0 24 24" fill="none"><path d="M12 3v12m0 0-4-4m4 4 4-4" stroke="#15803D" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M4 17v2a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-2" stroke="#15803D" stroke-width="2" stroke-linecap="round"/></svg>';

  function objKey(kind, id) { return `${kind}:${id}`; }
  function parseKey(key) {
    const idx = key.indexOf(':');
    return { kind: key.slice(0, idx), id: key.slice(idx + 1) };
  }

  class ProjectBoard {
    constructor({
      container, worldEl,
      onOpenItem, onMoveItem, onScaleItem, onCropItem, onRenameItem, onDeleteItem, onExportItem,
      onUpdateNote, onDeleteNote,
      onUpdateTable, onDeleteTable, onUploadCellImage, onOpenURL,
      onOpenTableBatchGen, onOpenTableImport,
      onUpdateSection, onDeleteSection, onCreateSectionRect,
      onDropFilesAt, onViewChange,
      onBatchPatch, onDuplicateObject, onDropElementToCell, onExtractCellImage,
      onSelectionChange, onContextMenu, onBeforeMutate, onHandModeChange, onDragOutItems,
    }) {
      this.container = container;
      this.worldEl = worldEl;
      this.onOpenItem = onOpenItem || (() => {});
      this.onMoveItem = onMoveItem || (() => {});
      this.onScaleItem = onScaleItem || (() => {});
      this.onCropItem = onCropItem || (() => {});
      this.onRenameItem = onRenameItem || (() => {});
      this.onDeleteItem = onDeleteItem || (() => {});
      this.onExportItem = onExportItem || (() => {});
      this.onUpdateNote = onUpdateNote || (() => {});
      this.onDeleteNote = onDeleteNote || (() => {});
      this.onUpdateTable = onUpdateTable || (() => {});
      this.onDeleteTable = onDeleteTable || (() => {});
      this.onUploadCellImage = onUploadCellImage || (async () => '');
      this.onOpenURL = onOpenURL || (() => {});
      this.onOpenTableBatchGen = onOpenTableBatchGen || (() => {});
      this.onOpenTableImport = onOpenTableImport || (() => {});
      this.onUpdateSection = onUpdateSection || (() => {});
      this.onDeleteSection = onDeleteSection || (() => {});
      this.onCreateSectionRect = onCreateSectionRect || (() => {});
      this.onDropFilesAt = onDropFilesAt || (() => {});
      this.onViewChange = onViewChange || (() => {});
      this.onBatchPatch = onBatchPatch || (() => {});
      this.onDuplicateObject = onDuplicateObject || (() => {});
      this.onDropElementToCell = onDropElementToCell || (() => {});
      this.onExtractCellImage = onExtractCellImage || (() => {});
      this.onSelectionChange = onSelectionChange || (() => {});
      this.onContextMenu = onContextMenu || (() => {});
      this.onBeforeMutate = onBeforeMutate || (() => {});
      this.onHandModeChange = onHandModeChange || (() => {});
      this.onDragOutItems = onDragOutItems || (() => {});

      this.project = null;
      this.panX = 60;
      this.panY = 60;
      this.zoom = 0.45;
      this.selected = new Set(); // Set of "item:<id>" | "note:<id>" | "table:<id>"
      this.cutKeys = new Set();  // Set of keys currently cut for cross-project migration
      this.playingGifs = new Set(); // GIF item IDs explicitly toggled to play on the board
      this.imageCache = new Map();
      this.panning = null;
      this.marquee = null;
      this.draggingSelection = null;
      this.resizingCard = null;
      this.resizingNote = null;
      this.resizingTable = null;
      this.resizingCol = null;
      this.resizingRow = null;
      this.scalingTable = null;
      this.draggingSection = null;
      this.resizingSection = null;
      this.drawSectionMode = false;
      this.handMode = false;
      this.hoveredDropCell = null;
      this.spaceDown = false;
      this.noteSaveTimers = new Map();
      this.tableSaveTimers = new Map();
      this.sectionSaveTimers = new Map();
      this.activePopover = null;

      this.marqueeEl = document.createElement('div');
      this.marqueeEl.className = 'board-marquee';
      this.container.appendChild(this.marqueeEl);

      this._bindEvents();
      if (R && typeof R.onAssetLoaded === 'function') {
        R.onAssetLoaded(() => { if (this.project) this.render(); });
      }
    }

    _isPanActive() {
      return this.spaceDown || this.handMode;
    }

    _syncCursor() {
      const panning = Boolean(this.panning);
      const hand = !this.drawSectionMode && (this.handMode || this.spaceDown);
      this.container.classList.toggle('hand-panning', panning);
      this.container.classList.toggle('hand-mode', !panning && hand);
      this.container.style.cursor = panning
        ? 'grabbing'
        : (this.drawSectionMode ? 'crosshair' : (hand ? 'grab' : 'default'));
    }

    setHandMode(enabled) {
      const next = Boolean(enabled);
      if (next && this.drawSectionMode) {
        this.setDrawSectionMode(false);
      }
      if (this.handMode !== next) {
        this.handMode = next;
        this.onHandModeChange(next);
      }
      this._syncCursor();
    }

    setDrawSectionMode(enabled) {
      this.drawSectionMode = Boolean(enabled);
      if (this.drawSectionMode && this.handMode) {
        this.handMode = false;
        this.onHandModeChange(false);
      }
      this._syncCursor();
      this.container.classList.toggle('draw-section-mode', this.drawSectionMode);
    }

    getSelectionBoundingBox(pad = 44) {
      const info = this.getSelectionInfo();
      if (!info || info.count === 0) return null;
      let minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity;
      for (const e of info.entries) {
        const b = this._getObjBounds(e.kind, e.obj);
        minX = Math.min(minX, b.x);
        minY = Math.min(minY, b.y);
        maxX = Math.max(maxX, b.x + b.w);
        maxY = Math.max(maxY, b.y + b.h);
      }
      return {
        x: Math.round(minX - pad),
        y: Math.round(minY - pad - 52),
        width: Math.max(340, Math.round(maxX - minX + pad * 2)),
        height: Math.max(240, Math.round(maxY - minY + pad * 2 + 52)),
      };
    }

    _scheduleSectionSave(sec) {
      clearTimeout(this.sectionSaveTimers.get(sec.id));
      const t = setTimeout(() => {
        this.sectionSaveTimers.delete(sec.id);
        this.onUpdateSection(sec);
      }, 280);
      this.sectionSaveTimers.set(sec.id, t);
    }

    selectObjectsInSection(sec) {
      if (!sec) return 0;
      const inside = this._objectsInsideSection(sec);
      this.selected.clear();
      inside.forEach(e => this.selected.add(objKey(e.kind, e.id)));
      this._notifySelection();
      return inside.length;
    }

    fitSectionToContents(sec) {
      if (!sec) return false;
      const inside = this._objectsInsideSection(sec);
      if (inside.length === 0) return false;
      let minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity;
      for (const it of inside) {
        const b = this._getObjBounds(it.kind, it.obj);
        minX = Math.min(minX, b.x); minY = Math.min(minY, b.y);
        maxX = Math.max(maxX, b.x + b.w); maxY = Math.max(maxY, b.y + b.h);
      }
      const pad = 44;
      sec.x = Math.round(minX - pad);
      sec.y = Math.round(minY - pad - 52);
      sec.width = Math.max(320, Math.round(maxX - minX + pad * 2));
      sec.height = Math.max(220, Math.round(maxY - minY + pad * 2 + 52));
      this.onUpdateSection(sec);
      this.render();
      return true;
    }

    openCellTagByKey(tableId, rowId, colId) {
      const tbl = this._getObj('table', tableId);
      if (!tbl) return;
      const row = (tbl.rows || []).find(r => r.id === rowId);
      if (!row) return;
      if (!row.cells) row.cells = {};
      if (!row.cells[colId]) row.cells[colId] = { text: '' };
      const td = this.worldEl.querySelector(`.ctbl-cell[data-table-id="${tableId}"][data-row-id="${rowId}"][data-col-id="${colId}"]`);
      if (td) this._openCellTagPopover(td, tbl, row.cells[colId]);
    }

    triggerCellImageUploadByKey(tableId, rowId, colId) {
      const tbl = this._getObj('table', tableId);
      if (!tbl) return;
      const row = (tbl.rows || []).find(r => r.id === rowId);
      if (!row) return;
      if (!row.cells) row.cells = {};
      if (!row.cells[colId]) row.cells[colId] = { text: '' };
      const cell = row.cells[colId];
      const inp = document.createElement('input');
      inp.type = 'file';
      inp.accept = 'image/*';
      inp.onchange = async () => {
        if (inp.files && inp.files[0]) {
          const assetRel = await this.onUploadCellImage(inp.files[0]);
          if (assetRel) {
            cell.imageAsset = assetRel;
            this.onUpdateTable(tbl);
            this.render();
          }
        }
      };
      inp.click();
    }

    _objectsInsideSection(sec) {
      const sx1 = sec.x, sy1 = sec.y, sx2 = sec.x + (sec.width || 900), sy2 = sec.y + (sec.height || 620);
      const inside = [];
      for (const e of this._allObjects()) {
        const b = this._getObjBounds(e.kind, e.obj);
        const cx = b.x + b.w / 2;
        const cy = b.y + b.h / 2;
        if (cx >= sx1 && cx <= sx2 && cy >= sy1 && cy <= sy2) {
          inside.push(e);
        }
      }
      return inside;
    }

    setProject(project, preserveViewport = false) {
      const prevId = this.project && this.project.id;
      if (project && project.id !== prevId) {
        this.playingGifs.clear();
      }
      this.project = project;
      this._pruneSelection();
      if (!preserveViewport && project && project.board && project.board.zoom > 0) {
        this.panX = project.board.panX || 60;
        this.panY = project.board.panY || 60;
        this.zoom = project.board.zoom || 0.45;
      }
      this.render();
      this._notifySelection();
      const totalObjs = this._allObjects().length;
      if (!preserveViewport && totalObjs > 0) {
        this.fitAll();
      }
    }

    _allObjects() {
      const out = [];
      if (!this.project) return out;
      const items = this.project.items || [];
      const notes = this.project.notes || [];
      const tables = this.project.tables || [];
      let fallbackZ = 1;
      for (const it of items) {
        out.push({ kind: 'item', id: it.id, obj: it, z: it.zIndex || fallbackZ++ });
      }
      for (const n of notes) {
        out.push({ kind: 'note', id: n.id, obj: n, z: n.zIndex || fallbackZ++ });
      }
      for (const t of tables) {
        out.push({ kind: 'table', id: t.id, obj: t, z: t.zIndex || fallbackZ++ });
      }
      return out;
    }

    _getObj(kind, id) {
      if (!this.project) return null;
      if (kind === 'item') return (this.project.items || []).find(x => x.id === id) || null;
      if (kind === 'note') return (this.project.notes || []).find(x => x.id === id) || null;
      if (kind === 'table') return (this.project.tables || []).find(x => x.id === id) || null;
      return null;
    }

    _getObjBounds(kind, obj) {
      if (kind === 'item') {
        const lay = R.getFrameLayout(obj.doc || { canvas: { width: 1280, height: 800 } });
        const sc = obj.boardScale || 1;
        return {
          x: obj.boardX || 0,
          y: obj.boardY || 0,
          w: Math.round(lay.totalW * sc),
          h: Math.round(lay.totalH * sc) + 46,
        };
      }
      if (kind === 'note') {
        return {
          x: obj.x || 0,
          y: obj.y || 0,
          w: obj.width || 360,
          h: obj.height || 260,
        };
      }
      if (kind === 'table') {
        const sc = obj.scale || 1;
        const el = this.worldEl.querySelector(`.canvas-table[data-table-id="${obj.id}"]`);
        const baseW = obj.width || 960;
        const baseH = obj.height || (el ? el.offsetHeight : (120 + ((obj.rows || []).length * 135)));
        return {
          x: obj.x || 0,
          y: obj.y || 0,
          w: Math.round(baseW * sc),
          h: Math.round(baseH * sc),
        };
      }
      return { x: 0, y: 0, w: 100, h: 100 };
    }

    _getObjEl(kind, id) {
      if (kind === 'item') return this.worldEl.querySelector(`.artboard[data-id="${id}"]`);
      if (kind === 'note') return this.worldEl.querySelector(`.sticky-note[data-note-id="${id}"]`);
      if (kind === 'table') return this.worldEl.querySelector(`.canvas-table[data-table-id="${id}"]`);
      return null;
    }

    _pruneSelection() {
      const valid = new Set(this._allObjects().map(e => objKey(e.kind, e.id)));
      for (const k of Array.from(this.selected)) {
        if (!valid.has(k)) this.selected.delete(k);
      }
    }

    getSelectionInfo() {
      const entries = [];
      const groupIds = new Set();
      for (const k of this.selected) {
        const { kind, id } = parseKey(k);
        const obj = this._getObj(kind, id);
        if (obj) {
          entries.push({ kind, id, obj });
          if (obj.groupId) groupIds.add(obj.groupId);
        }
      }
      return {
        count: entries.length,
        entries,
        canGroup: entries.length >= 2 && !(groupIds.size === 1 && entries.every(e => e.obj.groupId)),
        canUngroup: groupIds.size > 0,
        single: entries.length === 1 ? entries[0] : null,
      };
    }

    _notifySelection() {
      this._syncSelectionDOM();
      this.onSelectionChange(this.getSelectionInfo());
    }

    _syncSelectionDOM() {
      this.worldEl.querySelectorAll('.artboard').forEach(el => {
        const k = objKey('item', el.dataset.id);
        el.classList.toggle('selected', this.selected.has(k));
        el.classList.toggle('is-cut', this.cutKeys.has(k));
      });
      this.worldEl.querySelectorAll('.sticky-note').forEach(el => {
        const k = objKey('note', el.dataset.noteId);
        el.classList.toggle('selected', this.selected.has(k));
        el.classList.toggle('is-cut', this.cutKeys.has(k));
      });
      this.worldEl.querySelectorAll('.canvas-table').forEach(el => {
        const k = objKey('table', el.dataset.tableId);
        el.classList.toggle('selected', this.selected.has(k));
        el.classList.toggle('is-cut', this.cutKeys.has(k));
      });
      this.worldEl.querySelectorAll('.board-group-frame').forEach(el => {
        const gid = el.dataset.groupId;
        const members = this._allObjects().filter(o => o.obj.groupId === gid);
        const anySel = members.some(m => this.selected.has(objKey(m.kind, m.id)));
        el.classList.toggle('active', anySel);
      });
    }

    setCutKeys(keys) {
      this.cutKeys = new Set(keys || []);
      this._syncSelectionDOM();
    }

    selectKeys(keys) {
      this.selected = new Set(keys || []);
      this._notifySelection();
    }

    clearSelection() {
      if (this.selected.size === 0) return;
      this.selected.clear();
      this._notifySelection();
    }

    selectAll() {
      this.selected.clear();
      for (const e of this._allObjects()) {
        this.selected.add(objKey(e.kind, e.id));
      }
      this._notifySelection();
    }

    selectObject(kind, id, { additive = false, expandGroup = true } = {}) {
      const obj = this._getObj(kind, id);
      if (!obj) return;
      const keysToToggle = [objKey(kind, id)];
      if (expandGroup && obj.groupId) {
        for (const e of this._allObjects()) {
          if (e.obj.groupId === obj.groupId) {
            const k = objKey(e.kind, e.id);
            if (!keysToToggle.includes(k)) keysToToggle.push(k);
          }
        }
      }
      if (additive) {
        const allAlreadySelected = keysToToggle.every(k => this.selected.has(k));
        if (allAlreadySelected) {
          keysToToggle.forEach(k => this.selected.delete(k));
        } else {
          keysToToggle.forEach(k => this.selected.add(k));
        }
      } else {
        this.selected.clear();
        keysToToggle.forEach(k => this.selected.add(k));
      }
      this._notifySelection();
    }

    // Z-Index Layering: 'front' | 'forward' | 'backward' | 'back'
    reorderSelection(direction) {
      if (this.selected.size === 0) return;
      const all = this._allObjects().sort((a, b) => a.z - b.z);
      if (all.length < 2) return;

      const isSel = (e) => this.selected.has(objKey(e.kind, e.id));
      const order = all.slice();

      if (direction === 'front') {
        const rest = order.filter(e => !isSel(e));
        const picked = order.filter(isSel);
        order.splice(0, order.length, ...rest, ...picked);
      } else if (direction === 'back') {
        const picked = order.filter(isSel);
        const rest = order.filter(e => !isSel(e));
        order.splice(0, order.length, ...picked, ...rest);
      } else if (direction === 'forward') {
        for (let i = order.length - 2; i >= 0; i--) {
          if (isSel(order[i]) && !isSel(order[i + 1])) {
            const tmp = order[i];
            order[i] = order[i + 1];
            order[i + 1] = tmp;
          }
        }
      } else if (direction === 'backward') {
        for (let i = 1; i < order.length; i++) {
          if (isSel(order[i]) && !isSel(order[i - 1])) {
            const tmp = order[i];
            order[i] = order[i - 1];
            order[i - 1] = tmp;
          }
        }
      }

      this.onBeforeMutate();
      const patches = [];
      order.forEach((entry, idx) => {
        const nextZ = idx + 1;
        if (entry.obj.zIndex !== nextZ) {
          entry.obj.zIndex = nextZ;
          patches.push({ kind: entry.kind, id: entry.id, zIndex: nextZ });
        }
      });
      if (patches.length > 0) {
        this.render();
        this.onBatchPatch(patches);
      }
    }

    groupSelected() {
      const info = this.getSelectionInfo();
      if (info.count < 2) return false;
      this.onBeforeMutate();
      const gid = 'grp-' + Date.now().toString(36);
      const patches = [];
      for (const e of info.entries) {
        e.obj.groupId = gid;
        patches.push({ kind: e.kind, id: e.id, groupId: gid });
      }
      this.render();
      this._notifySelection();
      this.onBatchPatch(patches);
      return true;
    }

    ungroupSelected(specificGroupId = null) {
      const patches = [];
      const targetGroups = new Set();
      if (specificGroupId) {
        targetGroups.add(specificGroupId);
      } else {
        for (const e of this.getSelectionInfo().entries) {
          if (e.obj.groupId) targetGroups.add(e.obj.groupId);
        }
      }
      if (targetGroups.size === 0) return false;
      this.onBeforeMutate();

      for (const e of this._allObjects()) {
        if (e.obj.groupId && targetGroups.has(e.obj.groupId)) {
          e.obj.groupId = '';
          patches.push({ kind: e.kind, id: e.id, groupId: '' });
        }
      }
      if (patches.length > 0) {
        this.render();
        this._notifySelection();
        this.onBatchPatch(patches);
        return true;
      }
      return false;
    }

    alignSelected(mode) {
      const info = this.getSelectionInfo();
      if (info.count < 2) return;
      this.onBeforeMutate();
      const boxed = info.entries.map(e => ({ ...e, b: this._getObjBounds(e.kind, e.obj) }));
      const minX = Math.min(...boxed.map(x => x.b.x));
      const maxX = Math.max(...boxed.map(x => x.b.x + x.b.w));
      const midX = (minX + maxX) / 2;
      const minY = Math.min(...boxed.map(x => x.b.y));
      const maxY = Math.max(...boxed.map(x => x.b.y + x.b.h));
      const midY = (minY + maxY) / 2;

      const patches = [];
      if (mode === 'distributeX' && boxed.length >= 3) {
        boxed.sort((a, b) => a.b.x - b.b.x);
        const totalW = boxed.reduce((acc, x) => acc + x.b.w, 0);
        const span = (boxed[boxed.length - 1].b.x + boxed[boxed.length - 1].b.w) - boxed[0].b.x;
        const gap = Math.max(40, (span - totalW) / (boxed.length - 1));
        let cursor = boxed[0].b.x;
        for (const x of boxed) {
          const nx = Math.round(cursor);
          cursor += x.b.w + gap;
          this._setObjPos(x.kind, x.obj, nx, x.b.y);
          patches.push({ kind: x.kind, id: x.id, x: nx, y: Math.round(x.b.y) });
        }
      } else {
        for (const x of boxed) {
          let nx = x.b.x;
          let ny = x.b.y;
          if (mode === 'left') nx = minX;
          else if (mode === 'centerX') nx = midX - x.b.w / 2;
          else if (mode === 'right') nx = maxX - x.b.w;
          else if (mode === 'top') ny = minY;
          else if (mode === 'centerY') ny = midY - x.b.h / 2;
          else if (mode === 'bottom') ny = maxY - x.b.h;
          nx = Math.round(nx);
          ny = Math.round(ny);
          this._setObjPos(x.kind, x.obj, nx, ny);
          patches.push({ kind: x.kind, id: x.id, x: nx, y: ny });
        }
      }
      if (patches.length > 0) {
        this.render();
        this.onBatchPatch(patches);
      }
    }

    _setObjPos(kind, obj, x, y) {
      if (kind === 'item') { obj.boardX = x; obj.boardY = y; }
      else { obj.x = x; obj.y = y; }
    }

    getViewportCenterWorld() {
      const rect = this.container.getBoundingClientRect();
      return {
        x: Math.round((rect.width / 2 - this.panX) / this.zoom),
        y: Math.round((rect.height / 2 - this.panY) / this.zoom),
      };
    }

    setZoom(nextZoom, pivotClientX, pivotClientY) {
      const clamped = Math.max(0.12, Math.min(2.0, nextZoom));
      const rect = this.container.getBoundingClientRect();
      const px = pivotClientX != null ? pivotClientX - rect.left : rect.width / 2;
      const py = pivotClientY != null ? pivotClientY - rect.top : rect.height / 2;

      const worldX = (px - this.panX) / this.zoom;
      const worldY = (py - this.panY) / this.zoom;
      this.zoom = clamped;
      this.panX = px - worldX * this.zoom;
      this.panY = py - worldY * this.zoom;
      this._applyTransform();
    }

    fitAll() {
      const all = this._allObjects();
      const sections = (this.project && this.project.sections) || [];
      const rect = this.container.getBoundingClientRect();
      if (rect.width < 100 || rect.height < 100) return;
      if (all.length === 0 && sections.length === 0) {
        this.panX = 60;
        this.panY = 60;
        this.zoom = 0.55;
        this._applyTransform();
        return;
      }

      let minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity;
      for (const e of all) {
        const b = this._getObjBounds(e.kind, e.obj);
        minX = Math.min(minX, b.x);
        minY = Math.min(minY, b.y - (e.kind === 'item' ? 16 : 0));
        maxX = Math.max(maxX, b.x + b.w);
        maxY = Math.max(maxY, b.y + b.h);
      }
      for (const s of sections) {
        minX = Math.min(minX, s.x);
        minY = Math.min(minY, s.y);
        maxX = Math.max(maxX, s.x + (s.width || 900));
        maxY = Math.max(maxY, s.y + (s.height || 620));
      }

      const contentW = Math.max(240, maxX - minX);
      const contentH = Math.max(240, maxY - minY);
      const pad = 68;
      const z = Math.min(0.95, (rect.width - pad * 2) / contentW, (rect.height - pad * 2) / contentH);
      this.zoom = Math.max(0.14, Math.round(z * 100) / 100);
      this.panX = Math.round((rect.width - contentW * this.zoom) / 2 - minX * this.zoom);
      this.panY = Math.round((rect.height - contentH * this.zoom) / 2 - minY * this.zoom);
      this._applyTransform();
    }

    clientToWorld(clientX, clientY) {
      const rect = this.container.getBoundingClientRect();
      return {
        x: Math.round((clientX - rect.left - this.panX) / this.zoom),
        y: Math.round((clientY - rect.top - this.panY) / this.zoom),
      };
    }

    _applyTransform() {
      this.worldEl.style.transform = `translate3d(${Math.round(this.panX)}px, ${Math.round(this.panY)}px, 0) scale(${this.zoom})`;
      // Pure 1:1 rigid world-space zoom (ComfyUI / LiteGraph geometry):
      // Each element's header scales proportionally with its own world width (--el-scale),
      // matching how Canvas Tables scale via transform:scale — zero distortion on canvas zoom!
      const gridStep = Math.max(12, Math.round(24 * this.zoom));
      this.container.style.backgroundSize = `${gridStep}px ${gridStep}px`;
      this.container.style.backgroundPosition = `${Math.round(this.panX)}px ${Math.round(this.panY)}px`;
      this.onViewChange({ panX: this.panX, panY: this.panY, zoom: this.zoom });
    }

    _calcArtboardElScale(dispW, dispH) {
      const w = dispW || 540;
      const h = dispH || 360;
      const desired = Math.max(1.0, Math.min(3.2, Math.max(w / 540, h / 460)));
      // Ensure the single-row header controls never overflow very narrow images (<320px wide)
      const maxFit = Math.max(0.72, w / 300);
      return Math.min(desired, maxFit);
    }

    _calcNoteElScale(noteW) {
      return Math.max(0.85, Math.min(3.4, (noteW || 420) / 420));
    }

    _calcSectionElScale(secW) {
      return Math.max(0.9, Math.min(3.5, (secW || 900) / 900));
    }

    async _loadItemImage(item) {
      const key = item.id + '@' + (item.updatedAt || '');
      if (this.imageCache.has(key)) return this.imageCache.get(key);
      const img = new Image();
      await new Promise((resolve, reject) => {
        img.onload = resolve;
        img.onerror = reject;
        img.src = `/api/items/${encodeURIComponent(item.id)}/asset?t=${encodeURIComponent(item.updatedAt || Date.now())}`;
      });
      this.imageCache.set(key, img);
      return img;
    }

    _scheduleNoteSave(note) {
      clearTimeout(this.noteSaveTimers.get(note.id));
      const t = setTimeout(() => {
        this.noteSaveTimers.delete(note.id);
        this.onUpdateNote(note);
      }, 280);
      this.noteSaveTimers.set(note.id, t);
    }

    _scheduleTableSave(tbl) {
      clearTimeout(this.tableSaveTimers.get(tbl.id));
      const t = setTimeout(() => {
        this.tableSaveTimers.delete(tbl.id);
        this.onUpdateTable(tbl);
      }, 280);
      this.tableSaveTimers.set(tbl.id, t);
    }

    focusNote(noteId) {
      const ta = this.worldEl.querySelector(`.sticky-note[data-note-id="${noteId}"] textarea`);
      if (ta) ta.focus();
    }

    closePopover() {
      if (this.activePopover) {
        this.activePopover.remove();
        this.activePopover = null;
      }
    }

    render() {
      this.closePopover();
      if (this._tableRO) {
        this._tableRO.disconnect();
        this._tableRO = null;
      }
      this.worldEl.innerHTML = '';
      const items = (this.project && this.project.items) || [];
      const notes = (this.project && this.project.notes) || [];
      const tables = (this.project && this.project.tables) || [];
      const sections = (this.project && this.project.sections) || [];
      this._applyTransform();

      sections.forEach((sec, idx) => this._renderSection(sec, idx));
      items.forEach((item, idx) => this._renderArtboard(item, idx));
      notes.forEach((note, idx) => this._renderNote(note, items.length + idx));
      tables.forEach((tbl, idx) => this._renderTable(tbl, items.length + notes.length + idx));

      this._renderGroupFrames();
      this._syncSelectionDOM();
    }

    _renderSection(sec, idx) {
      const theme = SECTION_THEMES.find(t => t.key === sec.color) || SECTION_THEMES[0];
      const enclosedNow = this._objectsInsideSection(sec);

      const el = document.createElement('div');
      el.className = 'canvas-section';
      el.dataset.sectionId = sec.id;
      el.style.left = Math.round(sec.x) + 'px';
      el.style.top = Math.round(sec.y) + 'px';
      el.style.width = Math.round(sec.width || 900) + 'px';
      el.style.height = Math.round(sec.height || 620) + 'px';
      el.style.setProperty('--el-scale', this._calcSectionElScale(sec.width || 900).toFixed(3));
      el.style.background = theme.bg;
      el.style.borderColor = theme.border;
      el.style.zIndex = 2 + (sec.zIndex || idx);

      // ComfyUI-style integrated full-width top header bar
      const head = document.createElement('div');
      head.className = 'csec-header';
      head.style.background = theme.pillBg;
      head.style.borderBottomColor = theme.border;
      head.style.color = theme.pillFg;

      const leftGrp = document.createElement('div');
      leftGrp.className = 'csec-head-left';

      const grip = document.createElement('span');
      grip.className = 'sticky-grip';
      grip.innerHTML = SVG_GRIP;

      const titleInp = document.createElement('input');
      titleInp.className = 'csec-title';
      titleInp.value = sec.title || '组织区域';
      titleInp.style.color = theme.pillFg;
      titleInp.addEventListener('input', (e) => {
        sec.title = e.target.value;
        this._scheduleSectionSave(sec);
      });

      const cntBadge = document.createElement('span');
      cntBadge.className = 'csec-count';
      cntBadge.textContent = `${enclosedNow.length} 项`;
      leftGrp.append(grip, titleInp, cntBadge);

      const rightGrp = document.createElement('div');
      rightGrp.className = 'csec-head-right';

      const dots = document.createElement('div');
      dots.className = 'sticky-dots';
      for (const th of SECTION_THEMES) {
        const d = document.createElement('button');
        d.className = 'sticky-dot' + (th.key === (sec.color || 'paper') ? ' active' : '');
        d.style.background = th.dot;
        d.title = th.label;
        d.onclick = (e) => {
          e.stopPropagation();
          sec.color = th.key;
          this.onUpdateSection(sec);
          this.render();
        };
        dots.appendChild(d);
      }

      const fitBtn = document.createElement('button');
      fitBtn.className = 'sticky-mini';
      fitBtn.textContent = '适配内容';
      fitBtn.title = '自动收缩/扩展框体以贴合内部元素';
      fitBtn.onclick = (e) => {
        e.stopPropagation();
        this.fitSectionToContents(sec);
      };

      const delBtn = document.createElement('button');
      delBtn.className = 'sticky-mini sticky-del';
      delBtn.innerHTML = SVG_CLOSE;
      delBtn.title = '移除组织框（保留框内元素）';
      delBtn.onclick = (e) => { e.stopPropagation(); this.onDeleteSection(sec.id); };

      rightGrp.append(dots, fitBtn, delBtn);
      head.append(leftGrp, rightGrp);

      // Dragging the section header (including unfocused title) OR wide outer frame edges moves section + enclosed elements!
      const beginSecDrag = (e, clickFocusTarget = null) => {
        e.stopPropagation();
        if (clickFocusTarget) e.preventDefault();
        const enclosed = this._objectsInsideSection(sec).map(entry => {
          const dom = this._getObjEl(entry.kind, entry.id);
          return {
            ...entry,
            el: dom,
            origX: entry.kind === 'item' ? (entry.obj.boardX || 0) : (entry.obj.x || 0),
            origY: entry.kind === 'item' ? (entry.obj.boardY || 0) : (entry.obj.y || 0),
          };
        });
        this.draggingSection = {
          sec, el, enclosed,
          startClientX: e.clientX, startClientY: e.clientY,
          origX: sec.x, origY: sec.y,
          clickFocusTarget,
          snapshotTaken: false,
          moved: false,
        };
      };

      head.addEventListener('mousedown', (e) => {
        if (e.button !== 0 || this._isPanActive()) return;
        if (e.target.closest('button')) return;
        if (e.target === titleInp && document.activeElement === titleInp) {
          e.stopPropagation();
          return;
        }
        beginSecDrag(e, e.target === titleInp ? titleInp : null);
      });

      const dragEdgeL = document.createElement('div');
      dragEdgeL.className = 'csec-drag-edge csec-drag-l';
      dragEdgeL.title = '拖拽移动整个组织区域及内部元素';
      dragEdgeL.addEventListener('mousedown', (e) => {
        if (e.button !== 0 || this._isPanActive()) return;
        beginSecDrag(e, null);
      });

      head.addEventListener('contextmenu', (e) => {
        e.preventDefault();
        e.stopPropagation();
        this.onContextMenu({
          clientX: e.clientX, clientY: e.clientY,
          worldPt: this.clientToWorld(e.clientX, e.clientY),
          target: { kind: 'section', id: sec.id, obj: sec },
          selection: this.getSelectionInfo(),
        });
      });

      const startSecResize = (axes) => (e) => {
        e.stopPropagation();
        e.preventDefault();
        this.resizingSection = {
          sec, el, axes,
          startClientX: e.clientX, startClientY: e.clientY,
          origW: sec.width || 900, origH: sec.height || 620,
          moved: false,
        };
      };

      const resizerR = document.createElement('div');
      resizerR.className = 'csec-resize-r';
      resizerR.title = '拖拽调整区域框宽度';
      resizerR.addEventListener('mousedown', startSecResize('x'));

      const resizerB = document.createElement('div');
      resizerB.className = 'csec-resize-b';
      resizerB.title = '拖拽调整区域框高度';
      resizerB.addEventListener('mousedown', startSecResize('y'));

      const resizerCorner = document.createElement('div');
      resizerCorner.className = 'csec-resize';
      resizerCorner.title = '拖拽自由调整区域框大小';
      resizerCorner.addEventListener('mousedown', startSecResize('xy'));

      el.append(head, dragEdgeL, resizerR, resizerB, resizerCorner);
      this.worldEl.appendChild(el);
    }

    _renderGroupFrames() {
      this.worldEl.querySelectorAll('.board-group-frame').forEach(el => el.remove());
      const groups = new Map();
      for (const e of this._allObjects()) {
        if (!e.obj.groupId) continue;
        if (!groups.has(e.obj.groupId)) groups.set(e.obj.groupId, []);
        groups.get(e.obj.groupId).push(e);
      }

      for (const [gid, members] of groups.entries()) {
        if (members.length < 2) continue;
        let minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity;
        let minZ = Infinity;
        for (const m of members) {
          const b = this._getObjBounds(m.kind, m.obj);
          minX = Math.min(minX, b.x);
          minY = Math.min(minY, b.y);
          maxX = Math.max(maxX, b.x + b.w);
          maxY = Math.max(maxY, b.y + b.h);
          minZ = Math.min(minZ, m.z);
        }
        const pad = 24;
        const frame = document.createElement('div');
        frame.className = 'board-group-frame';
        frame.dataset.groupId = gid;
        frame.style.left = Math.round(minX - pad) + 'px';
        frame.style.top = Math.round(minY - pad - 18) + 'px';
        frame.style.width = Math.round(maxX - minX + pad * 2) + 'px';
        frame.style.height = Math.round(maxY - minY + pad * 2 + 18) + 'px';
        frame.style.zIndex = Math.max(1, 5 + minZ - 1);

        const pill = document.createElement('div');
        pill.className = 'group-frame-badge';
        const lbl = document.createElement('span');
        lbl.textContent = `组合 · ${members.length} 项`;
        const btnUngrp = document.createElement('button');
        btnUngrp.className = 'group-frame-ungroup';
        btnUngrp.textContent = '解散';
        btnUngrp.title = '解散此组合 (Ctrl+Shift+G)';
        btnUngrp.onclick = (e) => {
          e.stopPropagation();
          this.ungroupSelected(gid);
        };
        pill.append(lbl, btnUngrp);

        // Dragging the group badge selects and moves the entire group!
        pill.addEventListener('mousedown', (e) => {
          if (e.button !== 0 || this._isPanActive() || e.target.closest('button')) return;
          e.stopPropagation();
          this.selected.clear();
          members.forEach(m => this.selected.add(objKey(m.kind, m.id)));
          this._notifySelection();
          this._beginDragSelection(e, null);
        });
        pill.addEventListener('contextmenu', (e) => {
          e.preventDefault();
          e.stopPropagation();
          this.selected.clear();
          members.forEach(m => this.selected.add(objKey(m.kind, m.id)));
          this._notifySelection();
          this.onContextMenu({
            clientX: e.clientX, clientY: e.clientY,
            worldPt: this.clientToWorld(e.clientX, e.clientY),
            target: { kind: 'group', groupId: gid },
            selection: this.getSelectionInfo(),
          });
        });

        frame.appendChild(pill);
        this.worldEl.appendChild(frame);
      }
    }

    _beginDragSelection(e, primaryTarget, clickFocusTarget = null) {
      const items = [];
      for (const k of this.selected) {
        const { kind, id } = parseKey(k);
        const obj = this._getObj(kind, id);
        const el = this._getObjEl(kind, id);
        if (!obj || !el) continue;
        items.push({
          kind, id, obj, el,
          origX: kind === 'item' ? (obj.boardX || 0) : (obj.x || 0),
          origY: kind === 'item' ? (obj.boardY || 0) : (obj.y || 0),
        });
      }
      if (items.length === 0) return;

      // Enable drag-into-table-cell when dragging a single image artboard or Note sticker
      const canDropIntoCell = items.length === 1 && (items[0].kind === 'item' || items[0].kind === 'note');
      this.draggingSelection = {
        items,
        primaryTarget,
        clickFocusTarget,
        canDropIntoCell,
        pointerId: e.pointerId,
        captured: false,
        handedOffExternal: false,
        startClientX: e.clientX,
        startClientY: e.clientY,
        snapshotTaken: false,
        moved: false,
      };
    }

    _renderArtboard(item, idx) {
      const lay = R.getFrameLayout(item.doc || { canvas: { width: 1280, height: 800 } });
      const sc = item.boardScale || 1;
      const dispW = Math.round(lay.totalW * sc);
      const dispH = Math.round(lay.totalH * sc);

      const card = document.createElement('div');
      const k = objKey('item', item.id);
      card.className = 'artboard' + (this.selected.has(k) ? ' selected' : '') + (this.cutKeys.has(k) ? ' is-cut' : '');
      card.dataset.id = item.id;
      card.style.left = Math.round(item.boardX) + 'px';
      card.style.top = Math.round(item.boardY) + 'px';
      card.style.width = dispW + 'px';
      card.style.setProperty('--el-scale', this._calcArtboardElScale(dispW, dispH).toFixed(3));
      card.style.zIndex = 10 + (item.zIndex || (idx + 1));

      const header = document.createElement('div');
      header.className = 'artboard-header';

      const num = String(idx + 1).padStart(2, '0');
      const titleWrap = document.createElement('div');
      titleWrap.className = 'artboard-title-wrap';

      const badgeNum = document.createElement('span');
      badgeNum.className = 'artboard-num';
      badgeNum.textContent = num;

      const titleInput = document.createElement('input');
      titleInput.className = 'artboard-title';
      titleInput.value = item.title || `截图 ${num}`;
      titleInput.placeholder = `截图 ${num}`;
      titleInput.title = '单击重命名，按住拖动画面';
      const commitArtboardTitle = () => {
        const next = titleInput.value.trim();
        if (next && next !== item.title) {
          item.title = next;
          this.onRenameItem(item.id, next);
        } else {
          titleInput.value = item.title || `截图 ${num}`;
        }
      };
      titleInput.addEventListener('blur', commitArtboardTitle);
      titleInput.addEventListener('keydown', (e) => {
        if (e.key === 'Enter') { e.preventDefault(); titleInput.blur(); }
        if (e.key === 'Escape') { titleInput.value = item.title || `截图 ${num}`; titleInput.blur(); }
      });

      const annCount = ((item.doc && item.doc.annotations) || []).length;
      titleWrap.append(badgeNum, titleInput);
      const isGIF = Boolean(item && item.assetFile && /\.gif$/i.test(item.assetFile));
      if (isGIF) {
        const gifPill = document.createElement('span');
        gifPill.className = 'gif-badge';
        gifPill.textContent = 'GIF';
        titleWrap.appendChild(gifPill);
      }
      if (annCount > 0) {
        const countPill = document.createElement('span');
        countPill.className = 'artboard-count';
        countPill.textContent = `${annCount} 标注`;
        titleWrap.appendChild(countPill);
      }

      const actions = document.createElement('div');
      actions.className = 'artboard-actions';

      const btnEdit = document.createElement('button');
      btnEdit.className = 'ab-btn ab-btn-primary';
      btnEdit.innerHTML = `${SVG_EDIT}<span>标注</span>`;
      btnEdit.title = '进入单图专注标注（也可双击图片）';
      btnEdit.onclick = (e) => { e.stopPropagation(); this.onOpenItem(item.id); };

      const btnCrop = document.createElement('button');
      btnCrop.className = 'ab-btn ab-btn-icon';
      btnCrop.innerHTML = SVG_CROP;
      btnCrop.title = '裁剪图片区域';
      btnCrop.onclick = (e) => { e.stopPropagation(); this.onCropItem(item); };

      const btnExport = document.createElement('button');
      btnExport.className = 'ab-btn ab-btn-icon';
      btnExport.innerHTML = SVG_EXPORT;
      btnExport.title = isGIF ? '导出带标注动态 GIF' : '导出可逆编辑 PNG';
      btnExport.onclick = (e) => { e.stopPropagation(); this.onExportItem(item); };

      const btnDel = document.createElement('button');
      btnDel.className = 'ab-btn ab-btn-icon ab-btn-danger';
      btnDel.innerHTML = SVG_CLOSE;
      btnDel.title = '从项目移除';
      btnDel.onclick = (e) => { e.stopPropagation(); this.onDeleteItem(item.id); };

      actions.append(btnEdit, btnCrop, btnExport, btnDel);
      header.append(titleWrap, actions);

      const body = document.createElement('div');
      body.className = 'artboard-body';
      body.style.width = dispW + 'px';
      body.style.height = dispH + 'px';

      let gifBg = null;
      const canvasW = (item.doc && item.doc.canvas && item.doc.canvas.width) || lay.totalW;
      const canvasH = (item.doc && item.doc.canvas && item.doc.canvas.height) || lay.totalH;
      const isGifPlaying = isGIF && this.playingGifs.has(item.id);
      if (isGIF) {
        gifBg = document.createElement('img');
        gifBg.className = 'artboard-gif-bg';
        gifBg.draggable = false;
        gifBg.alt = item.title || 'GIF';
        gifBg.style.left = Math.round(lay.offsetX * sc) + 'px';
        gifBg.style.top = Math.round(lay.offsetY * sc) + 'px';
        gifBg.style.width = Math.round(canvasW * sc) + 'px';
        gifBg.style.height = Math.round(canvasH * sc) + 'px';
        if (isGifPlaying) {
          gifBg.src = `/api/items/${encodeURIComponent(item.id)}/asset?t=${encodeURIComponent(item.updatedAt || Date.now())}`;
          gifBg.style.display = 'block';
        } else {
          gifBg.style.display = 'none';
        }
        body.appendChild(gifBg);
      }

      const canvas = document.createElement('canvas');
      canvas.className = 'artboard-canvas';
      body.appendChild(canvas);

      let loadedPosterImg = null;
      const renderBoardCardCanvas = (playingNow) => {
        if (!loadedPosterImg) return;
        const opts = playingNow ? { skipBg: true } : { skipBg: false, frameIndex: 0 };
        R.renderDocument(canvas, loadedPosterImg, item.doc, 1, opts);
        canvas.style.width = dispW + 'px';
        canvas.style.height = dispH + 'px';
      };

      if (isGIF) {
        const playBtn = document.createElement('button');
        playBtn.type = 'button';
        playBtn.className = 'artboard-gif-play-btn' + (isGifPlaying ? ' is-playing' : '');
        const syncPlayBtn = (playingNow) => {
          playBtn.classList.toggle('is-playing', playingNow);
          playBtn.innerHTML = playingNow ? '⏸' : '▶';
          playBtn.title = playingNow ? '暂停 GIF 预览' : '播放 GIF 预览';
        };
        syncPlayBtn(isGifPlaying);
        playBtn.addEventListener('mousedown', (e) => { e.stopPropagation(); });
        playBtn.addEventListener('dblclick', (e) => { e.stopPropagation(); });
        playBtn.addEventListener('click', (e) => {
          e.stopPropagation();
          const nextPlaying = !this.playingGifs.has(item.id);
          if (nextPlaying) {
            this.playingGifs.add(item.id);
            gifBg.src = `/api/items/${encodeURIComponent(item.id)}/asset?play=${Date.now()}`;
            gifBg.style.display = 'block';
          } else {
            this.playingGifs.delete(item.id);
            gifBg.style.display = 'none';
            gifBg.removeAttribute('src');
          }
          syncPlayBtn(nextPlaying);
          renderBoardCardCanvas(nextPlaying);
        });
        body.appendChild(playBtn);
      }

      const resizeHandle = document.createElement('div');
      resizeHandle.className = 'artboard-resize';
      resizeHandle.title = '按住拖拽缩放图片尺寸';
      resizeHandle.addEventListener('mousedown', (e) => {
        e.stopPropagation();
        e.preventDefault();
        this.resizingCard = {
          item, cardEl: card, bodyEl: body, canvasEl: canvas, gifBgEl: gifBg,
          baseW: lay.totalW, baseH: lay.totalH,
          offsetX: lay.offsetX, offsetY: lay.offsetY, canvasW, canvasH,
          startClientX: e.clientX,
          origScale: item.boardScale || 1,
          moved: false,
        };
      });
      body.appendChild(resizeHandle);

      card.append(header, body);
      this.worldEl.appendChild(card);

      this._loadItemImage(item).then((img) => {
        if (isGIF) {
          // Freeze frame 0 into a static offscreen canvas so paused GIFs never animate on redraw
          try {
            const snap = document.createElement('canvas');
            snap.width = img.naturalWidth || img.width || 1;
            snap.height = img.naturalHeight || img.height || 1;
            snap.getContext('2d').drawImage(img, 0, 0);
            snap.naturalWidth = snap.width;
            snap.naturalHeight = snap.height;
            loadedPosterImg = snap;
          } catch {
            loadedPosterImg = img;
          }
        } else {
          loadedPosterImg = img;
        }
        renderBoardCardCanvas(this.playingGifs.has(item.id));
      }).catch(() => {});

      body.addEventListener('dblclick', (e) => {
        e.stopPropagation();
        this.onOpenItem(item.id);
      });

      card.addEventListener('mousedown', (e) => {
        if (e.button !== 0 || this._isPanActive()) return;
        if (e.target.closest('button') || e.target.closest('.artboard-resize')) return;
        const isTitleInp = e.target === titleInput;
        if (isTitleInp && document.activeElement === titleInput) {
          e.stopPropagation();
          return;
        }
        e.stopPropagation();
        if (isTitleInp) e.preventDefault();
        const k = objKey('item', item.id);
        if (e.shiftKey) {
          this.selectObject('item', item.id, { additive: true, expandGroup: !e.altKey });
        } else if (!this.selected.has(k)) {
          this.selectObject('item', item.id, { additive: false, expandGroup: !e.altKey });
        }
        this._beginDragSelection(e, { kind: 'item', id: item.id }, isTitleInp ? titleInput : null);
      });

      card.addEventListener('contextmenu', (e) => {
        e.preventDefault();
        e.stopPropagation();
        if (!this.selected.has(objKey('item', item.id))) {
          this.selectObject('item', item.id, { additive: false, expandGroup: true });
        }
        this.onContextMenu({
          clientX: e.clientX, clientY: e.clientY,
          worldPt: this.clientToWorld(e.clientX, e.clientY),
          target: { kind: 'item', id: item.id, obj: item },
          selection: this.getSelectionInfo(),
        });
      });
    }

    _renderNote(note, fallbackIdx) {
      const pal = NOTE_COLORS.find(c => c.key === note.color) || NOTE_COLORS[0];
      const fs = Math.max(14, Math.min(180, note.fontSize || 68));
      const el = document.createElement('div');
      const k = objKey('note', note.id);
      el.className = 'sticky-note font-marker' + (this.selected.has(k) ? ' selected' : '') + (this.cutKeys.has(k) ? ' is-cut' : '');
      el.dataset.noteId = note.id;
      el.style.left = Math.round(note.x) + 'px';
      el.style.top = Math.round(note.y) + 'px';
      el.style.width = Math.round(note.width || 560) + 'px';
      el.style.height = Math.round(note.height || 380) + 'px';
      el.style.setProperty('--el-scale', this._calcNoteElScale(note.width || 560).toFixed(3));
      el.style.background = pal.bg;
      el.style.borderColor = pal.border;
      el.style.setProperty('--tape-color', pal.tape);
      el.style.zIndex = 10 + (note.zIndex || (fallbackIdx + 1));

      const tape = document.createElement('div');
      tape.className = 'sticky-tape';

      const bar = document.createElement('div');
      bar.className = 'sticky-bar';
      const grip = document.createElement('span');
      grip.className = 'sticky-grip';
      grip.innerHTML = SVG_GRIP;

      const titleInput = document.createElement('input');
      titleInput.className = 'sticky-title';
      titleInput.placeholder = 'Note 标题…';
      titleInput.value = note.title || '';
      titleInput.addEventListener('input', (e) => {
        note.title = e.target.value;
        this._scheduleNoteSave(note);
      });

      const controls = document.createElement('div');
      controls.className = 'sticky-controls';
      const dots = document.createElement('div');
      dots.className = 'sticky-dots';
      for (const c of NOTE_COLORS) {
        const d = document.createElement('button');
        d.className = 'sticky-dot' + (c.key === (note.color || 'yellow') ? ' active' : '');
        d.style.background = c.bg;
        d.style.borderColor = c.border;
        d.title = c.label;
        d.onclick = (e) => {
          e.stopPropagation();
          this.onBeforeMutate();
          note.color = c.key;
          el.style.background = c.bg;
          el.style.borderColor = c.border;
          el.style.setProperty('--tape-color', c.tape);
          dots.querySelectorAll('.sticky-dot').forEach(x => x.classList.remove('active'));
          d.classList.add('active');
          this.onUpdateNote(note);
        };
        dots.appendChild(d);
      }

      const ta = document.createElement('textarea');
      ta.className = 'sticky-body';
      ta.placeholder = '单击此处输入文字，按住任意区域可直接拖动贴纸…（右键调字号/纸色）';
      ta.value = note.text || '';
      ta.style.fontSize = fs + 'px';
      ta.addEventListener('input', (e) => {
        note.text = e.target.value;
        this._scheduleNoteSave(note);
      });

      // Font size stepper right on the sticky bar (A− | 68 | A+)
      const fsWrap = document.createElement('div');
      fsWrap.className = 'sticky-fs-wrap';
      const fsDec = document.createElement('button');
      fsDec.className = 'sticky-mini';
      fsDec.textContent = 'A−';
      fsDec.title = '缩小贴纸字体';
      const fsVal = document.createElement('span');
      fsVal.className = 'sticky-fs-val';
      fsVal.textContent = String(fs);
      fsVal.title = '当前字号（点击重置 68px）';
      const fsInc = document.createElement('button');
      fsInc.className = 'sticky-mini';
      fsInc.textContent = 'A+';
      fsInc.title = '放大贴纸字体';

      const applyNoteFontSize = (nextSize) => {
        this.onBeforeMutate();
        const clamped = Math.max(14, Math.min(180, Math.round(nextSize)));
        note.fontSize = clamped;
        ta.style.fontSize = clamped + 'px';
        fsVal.textContent = String(clamped);
        this.onUpdateNote(note);
      };
      fsDec.onclick = (e) => { e.stopPropagation(); applyNoteFontSize((note.fontSize || 68) - 8); };
      fsInc.onclick = (e) => { e.stopPropagation(); applyNoteFontSize((note.fontSize || 68) + 8); };
      fsVal.onclick = (e) => { e.stopPropagation(); applyNoteFontSize(68); };
      fsWrap.append(fsDec, fsVal, fsInc);

      const delBtn = document.createElement('button');
      delBtn.className = 'sticky-mini sticky-del';
      delBtn.innerHTML = SVG_CLOSE;
      delBtn.onclick = (e) => { e.stopPropagation(); this.onDeleteNote(note.id); };

      controls.append(dots, fsWrap, delBtn);
      bar.append(grip, titleInput, controls);

      const resizer = document.createElement('div');
      resizer.className = 'sticky-resize';
      resizer.addEventListener('mousedown', (e) => {
        e.stopPropagation();
        e.preventDefault();
        this.onBeforeMutate();
        this.resizingNote = {
          note, el,
          startClientX: e.clientX, startClientY: e.clientY,
          origW: note.width || 560, origH: note.height || 380, moved: false,
        };
      });

      // Effortless Dragging: Grab ANYWHERE on the entire Note card to move!
      // Simple click (<5px move) on title or body smoothly focuses it for editing.
      el.addEventListener('mousedown', (e) => {
        if (e.button !== 0 || this._isPanActive()) return;
        if (e.target.closest('button') || e.target.closest('.sticky-fs-val') || e.target.closest('.sticky-resize')) return;
        const isEditable = e.target === ta || e.target === titleInput;
        if (isEditable && document.activeElement === e.target) {
          e.stopPropagation();
          return;
        }
        e.stopPropagation();
        if (isEditable) e.preventDefault();
        const k = objKey('note', note.id);
        if (e.shiftKey) {
          this.selectObject('note', note.id, { additive: true, expandGroup: !e.altKey });
        } else if (!this.selected.has(k)) {
          this.selectObject('note', note.id, { additive: false, expandGroup: !e.altKey });
        }
        this._beginDragSelection(e, { kind: 'note', id: note.id }, isEditable ? e.target : null);
      });

      // Right-click ANYWHERE on the Note (including body!) opens our full Note context menu
      // unless user intentionally highlighted text for copy/paste.
      el.addEventListener('contextmenu', (e) => {
        const hasTextSel = (e.target.tagName === 'TEXTAREA' || e.target.tagName === 'INPUT') &&
          e.target.selectionStart !== e.target.selectionEnd;
        if (hasTextSel) return;
        e.preventDefault();
        e.stopPropagation();
        if (!this.selected.has(objKey('note', note.id))) {
          this.selectObject('note', note.id, { additive: false, expandGroup: true });
        }
        this.onContextMenu({
          clientX: e.clientX, clientY: e.clientY,
          worldPt: this.clientToWorld(e.clientX, e.clientY),
          target: { kind: 'note', id: note.id, obj: note },
          selection: this.getSelectionInfo(),
        });
      });

      el.append(tape, bar, ta, resizer);
      this.worldEl.appendChild(el);
    }

    _renderTable(tbl, fallbackIdx) {
      const tint = TABLE_HEADER_TINTS.find(t => t.key === tbl.headerTint) || TABLE_HEADER_TINTS[0];
      const sc = tbl.scale || 1;
      const card = document.createElement('div');
      const k = objKey('table', tbl.id);
      card.className = 'canvas-table' + (this.selected.has(k) ? ' selected' : '') + (this.cutKeys.has(k) ? ' is-cut' : '');
      card.dataset.tableId = tbl.id;
      card.dataset.scale = String(sc);
      card.style.left = Math.round(tbl.x) + 'px';
      card.style.top = Math.round(tbl.y) + 'px';
      card.style.width = Math.round(tbl.width || 960) + 'px';
      if (tbl.height && tbl.height > 0) {
        card.style.height = Math.round(tbl.height) + 'px';
      }
      card.style.transform = sc !== 1 ? `scale(${sc})` : '';
      card.style.transformOrigin = '0 0';
      card.style.zIndex = 10 + (tbl.zIndex || (fallbackIdx + 1));

      // Draggable Table Header
      const header = document.createElement('div');
      header.className = 'ctbl-header';
      header.style.background = tint.bg;

      const grip = document.createElement('span');
      grip.className = 'sticky-grip';
      grip.innerHTML = SVG_GRIP;

      const titleInput = document.createElement('input');
      titleInput.className = 'ctbl-title';
      titleInput.value = tbl.title || '内容整理表';
      titleInput.placeholder = '输入表格名称…';
      titleInput.addEventListener('input', (e) => {
        tbl.title = e.target.value;
        this._scheduleTableSave(tbl);
      });

      const hActions = document.createElement('div');
      hActions.className = 'ctbl-actions';

      if (Math.abs(sc - 1) > 0.02) {
        const scPill = document.createElement('span');
        scPill.className = 'artboard-scale-pill';
        scPill.textContent = Math.round(sc * 100) + '%';
        scPill.title = '点击复原表格 100% 缩放';
        scPill.onclick = (e) => {
          e.stopPropagation();
          tbl.scale = 1;
          this.onUpdateTable(tbl);
          this.render();
        };
        hActions.appendChild(scPill);
      }

      // Header tint swatches
      const tintWrap = document.createElement('div');
      tintWrap.className = 'sticky-dots';
      for (const ht of TABLE_HEADER_TINTS) {
        const d = document.createElement('button');
        d.className = 'sticky-dot' + (ht.key === (tbl.headerTint || 'paper') ? ' active' : '');
        d.style.background = ht.dot;
        d.style.borderColor = 'rgba(0,0,0,0.16)';
        d.onclick = (e) => {
          e.stopPropagation();
          tbl.headerTint = ht.key;
          this.onUpdateTable(tbl);
          this.render();
        };
        tintWrap.appendChild(d);
      }

      const btnBatchAI = document.createElement('button');
      btnBatchAI.className = 'ab-btn ab-btn-ai';
      btnBatchAI.innerHTML = SVG_SPARK + ' 批量生图';
      btnBatchAI.title = '拼接多个单元格/多列内容批量 AI 生图并自动填回表格';
      btnBatchAI.onclick = (e) => {
        e.stopPropagation();
        this.onOpenTableBatchGen(tbl.id);
      };

      const btnImpTbl = document.createElement('button');
      btnImpTbl.className = 'ab-btn';
      btnImpTbl.innerHTML = SVG_IMPORT + ' 导入';
      btnImpTbl.title = '从 Excel / CSV / 粘贴内容追加到此表格';
      btnImpTbl.onclick = (e) => {
        e.stopPropagation();
        this.onOpenTableImport(tbl.id);
      };

      const btnAddRow = document.createElement('button');
      btnAddRow.className = 'ab-btn';
      btnAddRow.textContent = '+ 加行';
      btnAddRow.onclick = (e) => {
        e.stopPropagation();
        const rId = 'r-' + Date.now().toString(36);
        const cells = {};
        for (const c of (tbl.columns || [])) cells[c.id] = { text: '' };
        tbl.rows.push({ id: rId, cells });
        this.onUpdateTable(tbl);
        this.render();
      };

      const btnAddCol = document.createElement('button');
      btnAddCol.className = 'ab-btn';
      btnAddCol.textContent = '+ 加列';
      btnAddCol.onclick = (e) => {
        e.stopPropagation();
        const cId = 'c-' + Date.now().toString(36);
        tbl.columns.push({ id: cId, name: '新列 ' + (tbl.columns.length + 1), width: 240 });
        for (const r of (tbl.rows || [])) {
          if (!r.cells) r.cells = {};
          r.cells[cId] = { text: '' };
        }
        tbl.width = Math.max(tbl.width || 960, tbl.columns.length * 260);
        this.onUpdateTable(tbl);
        this.render();
      };

      const btnDelTbl = document.createElement('button');
      btnDelTbl.className = 'ab-btn ab-btn-danger';
      btnDelTbl.innerHTML = SVG_CLOSE;
      btnDelTbl.title = '删除表格';
      btnDelTbl.onclick = (e) => { e.stopPropagation(); this.onDeleteTable(tbl.id); };

      hActions.append(tintWrap, btnBatchAI, btnImpTbl, btnAddRow, btnAddCol, btnDelTbl);
      header.append(grip, titleInput, hActions);

      // Effortless Dragging: Grab ANYWHERE on the Table card (header, borders, cells!) to move!
      // Clicking (<5px move) any unfocused input/textarea smoothly focuses it for editing.
      card.addEventListener('mousedown', (e) => {
        if (e.button !== 0 || this._isPanActive()) return;
        if (e.target.closest('button') || e.target.closest('a') || e.target.closest('.artboard-scale-pill') ||
            e.target.closest('.cell-tag') || e.target.closest('.cell-popover') ||
            e.target.closest('.ctbl-col-resizer') || e.target.closest('.ctbl-row-resizer') ||
            e.target.closest('.ctbl-resize') || e.target.closest('.ctbl-resize-b') || e.target.closest('.ctbl-scale-handle')) return;
        const isEditable = e.target.tagName === 'INPUT' || e.target.tagName === 'TEXTAREA';
        if (isEditable && document.activeElement === e.target) {
          e.stopPropagation();
          return;
        }
        e.stopPropagation();
        if (isEditable) e.preventDefault();
        const k = objKey('table', tbl.id);
        if (e.shiftKey) {
          this.selectObject('table', tbl.id, { additive: true, expandGroup: !e.altKey });
        } else if (!this.selected.has(k)) {
          this.selectObject('table', tbl.id, { additive: false, expandGroup: !e.altKey });
        }
        this._beginDragSelection(e, { kind: 'table', id: tbl.id }, isEditable ? e.target : null);
      });

      card.addEventListener('contextmenu', (e) => {
        const hasTextSel = (e.target.tagName === 'TEXTAREA' || e.target.tagName === 'INPUT') &&
          e.target.selectionStart !== e.target.selectionEnd;
        if (hasTextSel) return;
        e.preventDefault();
        e.stopPropagation();
        if (!this.selected.has(objKey('table', tbl.id))) {
          this.selectObject('table', tbl.id, { additive: false, expandGroup: true });
        }
        const td = e.target.closest('.ctbl-cell');
        const cellMeta = td ? { tableId: tbl.id, rowId: td.dataset.rowId, colId: td.dataset.colId } : null;
        this.onContextMenu({
          clientX: e.clientX, clientY: e.clientY,
          worldPt: this.clientToWorld(e.clientX, e.clientY),
          target: { kind: 'table', id: tbl.id, obj: tbl, cellMeta },
          selection: this.getSelectionInfo(),
        });
      });

      // Actual Table Grid
      const grid = document.createElement('table');
      grid.className = 'ctbl-grid';

      const thead = document.createElement('thead');
      const headTr = document.createElement('tr');
      const colHeaderEls = [];
      const applyNormalizedColWidths = () => {
        const cols = tbl.columns || [];
        if (cols.length === 0) return;
        const tblW = Math.max(360, tbl.width || 960);
        const fallbackW = Math.max(100, (tblW - 36) / cols.length);
        const weights = cols.map(c => (c.width && c.width > 0) ? c.width : fallbackW);
        const totalW = weights.reduce((a, b) => a + b, 0) || 1;
        const actPct = Math.min(12, Math.max(2.5, (36 / tblW) * 100));
        const dataPct = 100 - actPct;
        cols.forEach((c, idx) => {
          if (colHeaderEls[idx]) {
            colHeaderEls[idx].style.width = ((weights[idx] / totalW) * dataPct).toFixed(4) + '%';
          }
        });
        if (actTh) {
          actTh.style.width = actPct.toFixed(4) + '%';
        }
      };
        const startColResize = (cIdx) => (e) => {
        e.stopPropagation();
        e.preventDefault();
        const origColsW = colHeaderEls.map(h => Math.max(80, h.offsetWidth || 160));
        this.resizingCol = {
          tbl, card, colIdx: cIdx,
          ths: colHeaderEls,
          actTh,
          origColsW,
          origTblW: tbl.width || card.offsetWidth || 960,
          startClientX: e.clientX,
          scale: tbl.scale || 1,
          moved: false,
        };
      };
      (tbl.columns || []).forEach((col, cIdx) => {
        const th = document.createElement('th');
        colHeaderEls.push(th);
        const colWrap = document.createElement('div');
        colWrap.className = 'ctbl-th-wrap';

        const colInput = document.createElement('input');
        colInput.className = 'ctbl-col-input';
        colInput.value = col.name || '';
        colInput.addEventListener('input', (e) => {
          col.name = e.target.value;
          this._scheduleTableSave(tbl);
        });

        colWrap.appendChild(colInput);
        if ((tbl.columns || []).length > 1) {
          const delCol = document.createElement('button');
          delCol.className = 'ctbl-mini-del';
          delCol.innerHTML = SVG_CLOSE;
          delCol.title = '删除此列';
          delCol.onclick = (e) => {
            e.stopPropagation();
            tbl.columns.splice(cIdx, 1);
            for (const r of (tbl.rows || [])) { if (r.cells) delete r.cells[col.id]; }
            this.onUpdateTable(tbl);
            this.render();
          };
          colWrap.appendChild(delCol);
        }
        th.appendChild(colWrap);

        const colResizer = document.createElement('div');
        colResizer.className = 'ctbl-col-resizer';
        colResizer.title = '拖拽调整列宽';
        colResizer.addEventListener('mousedown', startColResize(cIdx));
        th.appendChild(colResizer);

        headTr.appendChild(th);
      });
      const actTh = document.createElement('th');
      headTr.appendChild(actTh);
      applyNormalizedColWidths();
      thead.appendChild(headTr);
      grid.appendChild(thead);

      // Rows & Rich Cells
      const tbody = document.createElement('tbody');
      const bodyRowEls = [];
      (tbl.rows || []).forEach((row, rIdx) => {
        const tr = document.createElement('tr');
        bodyRowEls.push(tr);
        if (row.height && row.height > 0) {
          tr.classList.add('has-row-height');
          tr.style.height = Math.round(row.height) + 'px';
          tr.style.setProperty('--row-h', Math.round(row.height) + 'px');
        }
        if (!row.cells) row.cells = {};

        const startRowResize = (e) => {
          e.stopPropagation();
          e.preventDefault();
          this.resizingRow = {
            tbl, card, row, tr,
            origRowH: row.height || tr.offsetHeight || 110,
            origTblH: tbl.height || 0,
            startClientY: e.clientY,
            scale: tbl.scale || 1,
            moved: false,
          };
        };

        (tbl.columns || []).forEach((col, cIdx) => {
          const td = document.createElement('td');
          if (!row.cells[col.id]) row.cells[col.id] = { text: '' };
          const cell = row.cells[col.id];

          const bgInfo = CELL_BG_COLORS.find(c => c.key === (cell.bgColor || 'none')) || CELL_BG_COLORS[0];
          td.style.background = bgInfo.bg;
          td.className = 'ctbl-cell';
          td.dataset.tableId = tbl.id;
          td.dataset.rowId = row.id;
          td.dataset.colId = col.id;
          const textLines = String(cell.text || '').trim() ? String(cell.text).split('\n').length : 1;
          const imgReserve = 24 + (cell.tag && cell.tag.text ? 34 : 0) + (cell.links && cell.links.length ? 34 : 0) + textLines * 24;
          td.style.setProperty('--img-reserve', imgReserve + 'px');

          const cellBody = document.createElement('div');
          cellBody.className = 'ctbl-cell-body';

          // OS file drag-and-drop directly into this cell
          td.addEventListener('dragover', (e) => {
            e.preventDefault();
            e.stopPropagation();
            td.classList.add('cell-drop');
          });
          td.addEventListener('dragleave', () => td.classList.remove('cell-drop'));
          td.addEventListener('drop', async (e) => {
            e.preventDefault();
            e.stopPropagation();
            td.classList.remove('cell-drop');
            const f = e.dataTransfer && e.dataTransfer.files && e.dataTransfer.files[0];
            if (f && (f.type.startsWith('image/') || /\.(png|jpe?g|webp|gif|bmp)$/i.test(f.name || ''))) {
              const assetRel = await this.onUploadCellImage(f);
              if (assetRel) {
                cell.imageAsset = assetRel;
                this.onUpdateTable(tbl);
                this.render();
              }
            }
          });

          // 1. Colored Category Tag Pill
          if (cell.tag && cell.tag.text) {
            const tagEl = document.createElement('span');
            tagEl.className = `cell-tag tag-${cell.tag.color || 'blue'}`;
            tagEl.textContent = cell.tag.text;
            tagEl.title = '点击修改或清除类型标签';
            tagEl.onclick = (e) => {
              e.stopPropagation();
              this._openCellTagPopover(td, tbl, cell);
            };
            cellBody.appendChild(tagEl);
          }

          // 2. Embedded Cell Image (with Pop-out to Canvas + Remove buttons)
          if (cell.imageAsset) {
            const imgWrap = document.createElement('div');
            imgWrap.className = 'cell-img-wrap';
            const img = document.createElement('img');
            img.className = 'cell-img';
            img.src = `/api/assets/${encodeURIComponent(cell.imageAsset)}?t=${Date.now()}`;

            const imgActions = document.createElement('div');
            imgActions.className = 'cell-img-actions';

            const popBtn = document.createElement('button');
            popBtn.className = 'cell-img-act';
            popBtn.innerHTML = SVG_POPOUT;
            popBtn.title = '取出到画布作为独立画板';
            popBtn.onclick = (e) => {
              e.stopPropagation();
              this.onExtractCellImage(tbl.id, row.id, col.id);
            };

            const rmImg = document.createElement('button');
            rmImg.className = 'cell-img-act';
            rmImg.innerHTML = SVG_CLOSE;
            rmImg.title = '移除单元格图片';
            rmImg.onclick = (e) => {
              e.stopPropagation();
              cell.imageAsset = '';
              this.onUpdateTable(tbl);
              this.render();
            };

            imgActions.append(popBtn, rmImg);
            imgWrap.append(img, imgActions);
            cellBody.appendChild(imgWrap);
          }

          // 3. Multi-line Editable Text
          const ta = document.createElement('textarea');
          ta.className = 'cell-text';
          const minRows = cell.imageAsset ? 1 : 2;
          ta.rows = Math.max(minRows, String(cell.text || '').split('\n').length);
          ta.placeholder = '单击输入文字，按住拖动表格，或拖入图片…';
          ta.value = cell.text || '';
          const syncCellMetrics = () => {
            ta.style.height = 'auto';
            ta.style.height = Math.max(22, ta.scrollHeight) + 'px';
            if (cell.imageAsset) {
              let used = 18;
              for (const ch of cellBody.children) {
                if (!ch.classList.contains('cell-img-wrap')) {
                  used += ch.offsetHeight + 4;
                }
              }
              td.style.setProperty('--img-reserve', Math.max(36, used) + 'px');
            }
          };
          ta.addEventListener('input', (e) => {
            cell.text = e.target.value;
            const mr = cell.imageAsset ? 1 : 2;
            ta.rows = Math.max(mr, String(cell.text).split('\n').length);
            syncCellMetrics();
            this._scheduleTableSave(tbl);
          });
          cellBody.appendChild(ta);
          requestAnimationFrame(syncCellMetrics);

          // 4. Link Chips
          if (cell.links && cell.links.length > 0) {
            const linksWrap = document.createElement('div');
            linksWrap.className = 'cell-links';
            cell.links.forEach((lk, lIdx) => {
              const chip = document.createElement('span');
              chip.className = 'cell-link-chip';
              const a = document.createElement('a');
              a.href = '#';
              a.innerHTML = `${SVG_EXT}<span>${lk.title || lk.url}</span>`;
              a.title = lk.url;
              a.onclick = (e) => {
                e.preventDefault();
                e.stopPropagation();
                this.onOpenURL(lk.url);
              };
              const rm = document.createElement('button');
              rm.className = 'cell-link-rm';
              rm.textContent = '×';
              rm.onclick = (e) => {
                e.stopPropagation();
                cell.links.splice(lIdx, 1);
                this.onUpdateTable(tbl);
                this.render();
              };
              chip.append(a, rm);
              linksWrap.appendChild(chip);
            });
            cellBody.appendChild(linksWrap);
          }

          td.appendChild(cellBody);

          // 5. Cell Hover Action Bar
          const cellTools = document.createElement('div');
          cellTools.className = 'cell-tools';

          const bTag = document.createElement('button');
          bTag.className = 'ct-btn';
          bTag.innerHTML = SVG_TAG;
          bTag.title = '用颜色标注内容类型';
          bTag.onclick = (e) => { e.stopPropagation(); this._openCellTagPopover(td, tbl, cell); };

          const bImg = document.createElement('button');
          bImg.className = 'ct-btn';
          bImg.innerHTML = SVG_IMG;
          bImg.title = '插入图片到单元格';
          bImg.onclick = (e) => {
            e.stopPropagation();
            const inp = document.createElement('input');
            inp.type = 'file';
            inp.accept = 'image/*';
            inp.onchange = async () => {
              if (inp.files && inp.files[0]) {
                const assetRel = await this.onUploadCellImage(inp.files[0]);
                if (assetRel) {
                  cell.imageAsset = assetRel;
                  this.onUpdateTable(tbl);
                  this.render();
                }
              }
            };
            inp.click();
          };

          const bLink = document.createElement('button');
          bLink.className = 'ct-btn';
          bLink.innerHTML = SVG_LINK;
          bLink.title = '添加外部链接';
          bLink.onclick = (e) => {
            e.stopPropagation();
            const url = window.prompt('输入链接地址 (https://...)', 'https://');
            if (!url || !url.trim() || url.trim() === 'https://') return;
            const title = window.prompt('链接显示名称（留空默认显示网址）', '') || '';
            if (!cell.links) cell.links = [];
            cell.links.push({ title: title.trim(), url: url.trim() });
            this.onUpdateTable(tbl);
            this.render();
          };

          cellTools.append(bTag, bImg, bLink);
          td.appendChild(cellTools);

          const cellColResizer = document.createElement('div');
          cellColResizer.className = 'ctbl-col-resizer';
          cellColResizer.title = '拖拽调整列宽';
          cellColResizer.addEventListener('mousedown', startColResize(cIdx));
          td.appendChild(cellColResizer);

          const cellRowResizer = document.createElement('div');
          cellRowResizer.className = 'ctbl-row-resizer';
          cellRowResizer.title = '拖拽调整行高';
          cellRowResizer.addEventListener('mousedown', startRowResize);
          td.appendChild(cellRowResizer);

          tr.appendChild(td);
        });

        const delTd = document.createElement('td');
        delTd.className = 'ctbl-row-act';
        if ((tbl.rows || []).length > 1) {
          const delRow = document.createElement('button');
          delRow.className = 'ctbl-mini-del';
          delRow.innerHTML = SVG_CLOSE;
          delRow.title = '删除此行';
          delRow.onclick = (e) => {
            e.stopPropagation();
            tbl.rows.splice(rIdx, 1);
            this.onUpdateTable(tbl);
            this.render();
          };
          delTd.appendChild(delRow);
        }
        const actRowResizer = document.createElement('div');
        actRowResizer.className = 'ctbl-row-resizer';
        actRowResizer.title = '拖拽调整行高';
        actRowResizer.addEventListener('mousedown', startRowResize);
        delTd.appendChild(actRowResizer);
        tr.appendChild(delTd);
        tbody.appendChild(tr);
      });
      grid.appendChild(tbody);

      const bodyScroll = document.createElement('div');
      bodyScroll.className = 'ctbl-body-scroll';
      bodyScroll.addEventListener('scroll', () => {
        if (bodyScroll.scrollLeft !== 0) bodyScroll.scrollLeft = 0;
      });
      bodyScroll.appendChild(grid);

      const startTableResize = (axes) => (e) => {
        e.stopPropagation();
        e.preventDefault();
        this.resizingTable = {
          tbl, card, axes,
          ths: colHeaderEls,
          actTh,
          trs: bodyRowEls,
          origColsW: (tbl.columns || []).map((c, idx) => c.width || (colHeaderEls[idx] && colHeaderEls[idx].offsetWidth) || 0),
          origRowsH: (tbl.rows || []).map((r, idx) => r.height || (bodyRowEls[idx] && bodyRowEls[idx].offsetHeight) || 0),
          hasExplicitCols: (tbl.columns || []).some(c => c.width > 0),
          hasExplicitRows: (tbl.rows || []).some(r => r.height > 0),
          startClientX: e.clientX,
          startClientY: e.clientY,
          origW: tbl.width || card.offsetWidth || 960,
          origH: tbl.height || card.offsetHeight || 360,
          scale: tbl.scale || 1,
          moved: false,
        };
      };

      // Right-edge table width resizer
      const tblResize = document.createElement('div');
      tblResize.className = 'ctbl-resize';
      tblResize.title = '拖拽调整表格宽度';
      tblResize.addEventListener('mousedown', startTableResize('x'));

      // Bottom-edge table height resizer
      const tblResizeB = document.createElement('div');
      tblResizeB.className = 'ctbl-resize-b';
      tblResizeB.title = '拖拽调整表格高度';
      tblResizeB.addEventListener('mousedown', startTableResize('y'));

      // Bottom-right corner handle: free width + height resize like Note stickers (Shift+drag for proportional scale)
      const tblScale = document.createElement('div');
      tblScale.className = 'ctbl-scale-handle';
      tblScale.title = '拖拽自由调整表格宽高（按住 Shift 等比缩放）';
      tblScale.addEventListener('mousedown', (e) => {
        if (e.shiftKey) {
          e.stopPropagation();
          e.preventDefault();
          this.scalingTable = {
            tbl, card,
            baseW: tbl.width || 960,
            baseH: Math.max(180, tbl.height || card.offsetHeight || 360),
            startClientX: e.clientX,
            startClientY: e.clientY,
            origScale: tbl.scale || 1,
            moved: false,
          };
          return;
        }
        startTableResize('xy')(e);
      });

      card.append(header, bodyScroll, tblResize, tblResizeB, tblScale);
      this.worldEl.appendChild(card);

      // Keep --row-h synced to actual rendered row height so images maximize space even if table or sibling column stretches a row
      if (typeof ResizeObserver !== 'undefined') {
        if (!this._tableRO) {
          this._tableRO = new ResizeObserver((entries) => {
            for (const entry of entries) {
              const rowEl = entry.target;
              const h = Math.round(rowEl.clientHeight || 0);
              if (h <= 0) continue;
              const prev = parseFloat(rowEl.style.getPropertyValue('--row-h') || '0');
              if (Math.abs(h - prev) >= 2) {
                rowEl.style.setProperty('--row-h', h + 'px');
              }
            }
          });
        }
        bodyRowEls.forEach((rowEl) => {
          this._tableRO.observe(rowEl);
        });
      }
    }

    _openCellTagPopover(tdEl, tbl, cell) {
      this.closePopover();
      const pop = document.createElement('div');
      pop.className = 'cell-popover';
      pop.addEventListener('mousedown', (e) => e.stopPropagation());

      const t1 = document.createElement('div');
      t1.className = 'cp-title';
      t1.textContent = '类型标签标注';
      pop.appendChild(t1);

      const presets = document.createElement('div');
      presets.className = 'cp-tags';
      for (const p of TAG_PRESETS) {
        const b = document.createElement('button');
        b.className = `cell-tag tag-${p.color}`;
        b.textContent = p.text;
        b.onclick = () => {
          cell.tag = { text: p.text, color: p.color };
          if (!cell.bgColor || cell.bgColor === 'none') {
            cell.bgColor = p.color === 'orange' ? 'yellow' : p.color;
          }
          this.closePopover();
          this.onUpdateTable(tbl);
          this.render();
        };
        presets.appendChild(b);
      }
      const customBtn = document.createElement('button');
      customBtn.className = 'cell-tag tag-gray';
      customBtn.textContent = '+ 自定义';
      customBtn.onclick = () => {
        const txt = window.prompt('输入自定义类型标签', (cell.tag && cell.tag.text) || '');
        if (txt && txt.trim()) {
          cell.tag = { text: txt.trim(), color: (cell.tag && cell.tag.color) || 'blue' };
          this.closePopover();
          this.onUpdateTable(tbl);
          this.render();
        }
      };
      const clearBtn = document.createElement('button');
      clearBtn.className = 'cell-tag tag-gray';
      clearBtn.textContent = '清除标签';
      clearBtn.onclick = () => {
        cell.tag = null;
        this.closePopover();
        this.onUpdateTable(tbl);
        this.render();
      };
      presets.append(customBtn, clearBtn);
      pop.appendChild(presets);

      const t2 = document.createElement('div');
      t2.className = 'cp-title';
      t2.textContent = '单元格高亮底色';
      pop.appendChild(t2);

      const bgs = document.createElement('div');
      bgs.className = 'sticky-dots';
      for (const c of CELL_BG_COLORS) {
        const d = document.createElement('button');
        d.className = 'sticky-dot' + (c.key === (cell.bgColor || 'none') ? ' active' : '');
        d.style.background = c.bg;
        d.title = c.label;
        d.onclick = () => {
          cell.bgColor = c.key;
          this.closePopover();
          this.onUpdateTable(tbl);
          this.render();
        };
        bgs.appendChild(d);
      }
      pop.appendChild(bgs);

      tdEl.appendChild(pop);
      this.activePopover = pop;
    }

    _clearDropCellHighlight() {
      if (this.hoveredDropCell) {
        this.hoveredDropCell.classList.remove('cell-drop-ready');
        this.hoveredDropCell = null;
      }
    }

    _hitTestTableCell(clientX, clientY) {
      const cells = this.worldEl.querySelectorAll('.ctbl-cell');
      let best = null;
      let bestZ = -Infinity;
      for (const td of cells) {
        const r = td.getBoundingClientRect();
        if (clientX >= r.left && clientX <= r.right && clientY >= r.top && clientY <= r.bottom) {
          const tblEl = td.closest('.canvas-table');
          const z = parseInt((tblEl && tblEl.style.zIndex) || '0', 10);
          if (z >= bestZ) {
            bestZ = z;
            best = td;
          }
        }
      }
      return best;
    }

    _bindEvents() {
      this.container.addEventListener('mousedown', (e) => {
        if (!e.target.closest('.cell-popover')) this.closePopover();
        const onEmpty = e.target === this.container || e.target === this.worldEl ||
          e.target.classList.contains('board-group-frame') || e.target.classList.contains('canvas-section');

        if (e.button === 1 || (e.button === 0 && this._isPanActive())) {
          e.preventDefault();
          this.panning = {
            startX: e.clientX, startY: e.clientY,
            origPanX: this.panX, origPanY: this.panY,
            fromHandMode: e.button === 0 && this.handMode && !this.spaceDown,
          };
          this._syncCursor();
          return;
        }

        if (e.button === 0 && (onEmpty || this.drawSectionMode)) {
          e.preventDefault();
          if (!e.shiftKey && !this.drawSectionMode) this.clearSelection();
          const rect = this.container.getBoundingClientRect();
          this.marquee = {
            mode: this.drawSectionMode ? 'section' : 'select',
            startClientX: e.clientX, startClientY: e.clientY,
            startRelX: e.clientX - rect.left, startRelY: e.clientY - rect.top,
            additive: e.shiftKey,
            origSelection: new Set(this.selected),
            moved: false,
          };
        }
      });

      this.container.addEventListener('contextmenu', (e) => {
        const onEmpty = e.target === this.container || e.target === this.worldEl || e.target.classList.contains('canvas-section');
        if (!onEmpty) return;
        e.preventDefault();
        this.onContextMenu({
          clientX: e.clientX, clientY: e.clientY,
          worldPt: this.clientToWorld(e.clientX, e.clientY),
          target: { kind: 'canvas' },
          selection: this.getSelectionInfo(),
        });
      });

      window.addEventListener('mousemove', (e) => {
        if (this.panning) {
          this.panX = this.panning.origPanX + (e.clientX - this.panning.startX);
          this.panY = this.panning.origPanY + (e.clientY - this.panning.startY);
          this._applyTransform();
          return;
        }
        if (this.marquee) {
          const m = this.marquee;
          const rect = this.container.getBoundingClientRect();
          const curRelX = e.clientX - rect.left;
          const curRelY = e.clientY - rect.top;
          if (Math.hypot(curRelX - m.startRelX, curRelY - m.startRelY) > 4) m.moved = true;
          if (!m.moved) return;

          const x1 = Math.min(m.startRelX, curRelX);
          const y1 = Math.min(m.startRelY, curRelY);
          const w = Math.abs(curRelX - m.startRelX);
          const h = Math.abs(curRelY - m.startRelY);
          this.marqueeEl.classList.toggle('section-preview', m.mode === 'section');
          this.marqueeEl.style.display = 'block';
          this.marqueeEl.style.left = x1 + 'px';
          this.marqueeEl.style.top = y1 + 'px';
          this.marqueeEl.style.width = w + 'px';
          this.marqueeEl.style.height = h + 'px';

          const w1 = this.clientToWorld(Math.min(m.startClientX, e.clientX), Math.min(m.startClientY, e.clientY));
          const w2 = this.clientToWorld(Math.max(m.startClientX, e.clientX), Math.max(m.startClientY, e.clientY));
          m.worldRect = { x: w1.x, y: w1.y, width: Math.max(240, w2.x - w1.x), height: Math.max(180, w2.y - w1.y) };

          if (m.mode === 'select') {
            const nextSel = m.additive ? new Set(m.origSelection) : new Set();
            for (const entry of this._allObjects()) {
              const b = this._getObjBounds(entry.kind, entry.obj);
              const hit = !(b.x + b.w < w1.x || b.x > w2.x || b.y + b.h < w1.y || b.y > w2.y);
              if (hit) nextSel.add(objKey(entry.kind, entry.id));
            }
            this.selected = nextSel;
            this._syncSelectionDOM();
          }
          return;
        }
        if (this.draggingSection) {
          const ds = this.draggingSection;
          const screenDist = Math.hypot(e.clientX - ds.startClientX, e.clientY - ds.startClientY);
          if (screenDist > 5) {
            if (!ds.snapshotTaken) { ds.snapshotTaken = true; this.onBeforeMutate(); }
            ds.moved = true;
          }
          if (!ds.moved) return;
          const dx = (e.clientX - ds.startClientX) / this.zoom;
          const dy = (e.clientY - ds.startClientY) / this.zoom;
          ds.sec.x = Math.round(ds.origX + dx);
          ds.sec.y = Math.round(ds.origY + dy);
          ds.el.style.left = ds.sec.x + 'px';
          ds.el.style.top = ds.sec.y + 'px';
          for (const it of ds.enclosed) {
            const nx = Math.round(it.origX + dx);
            const ny = Math.round(it.origY + dy);
            this._setObjPos(it.kind, it.obj, nx, ny);
            if (it.el) { it.el.style.left = nx + 'px'; it.el.style.top = ny + 'px'; }
          }
          return;
        }
        if (this.resizingSection) {
          const rs = this.resizingSection;
          const dx = (e.clientX - rs.startClientX) / this.zoom;
          const dy = (e.clientY - rs.startClientY) / this.zoom;
          if (Math.hypot(dx, dy) > 2) {
            if (!rs.snapshotTaken) { rs.snapshotTaken = true; this.onBeforeMutate(); }
            rs.moved = true;
          }
          if (!rs.axes || rs.axes.includes('x')) {
            rs.sec.width = Math.max(260, Math.round(rs.origW + dx));
            rs.el.style.width = rs.sec.width + 'px';
            rs.el.style.setProperty('--el-scale', this._calcSectionElScale(rs.sec.width).toFixed(3));
          }
          if (!rs.axes || rs.axes.includes('y')) {
            rs.sec.height = Math.max(180, Math.round(rs.origH + dy));
            rs.el.style.height = rs.sec.height + 'px';
          }
          return;
        }
        if (this.draggingSelection) {
          const ds = this.draggingSelection;
          const screenDist = Math.hypot(e.clientX - ds.startClientX, e.clientY - ds.startClientY);
          if (screenDist > 5) {
            if (!ds.snapshotTaken) { ds.snapshotTaken = true; this.onBeforeMutate(); }
            ds.moved = true;
            if (!ds.captured && ds.pointerId != null) {
              ds.captured = true;
              try { this.container.setPointerCapture(ds.pointerId); } catch {}
            }
          }
          if (!ds.moved) return;

          // If dragging image/GIF card(s) outside the window border, seamlessly hand off to
          // native OS file drag-and-drop (CF_HDROP) so users can drop directly into external apps.
          const outsideWindow = e.clientX < 0 || e.clientY < 0
            || e.clientX > window.innerWidth || e.clientY > window.innerHeight;
          if (outsideWindow && !ds.handedOffExternal) {
            const dragItemIds = ds.items.filter(it => it.kind === 'item').map(it => it.id);
            if (dragItemIds.length > 0) {
              ds.handedOffExternal = true;
              if (ds.captured && ds.pointerId != null) {
                try { this.container.releasePointerCapture(ds.pointerId); } catch {}
              }
              this._clearDropCellHighlight();
              for (const it of ds.items) {
                this._setObjPos(it.kind, it.obj, it.origX, it.origY);
                it.el.style.left = it.origX + 'px';
                it.el.style.top = it.origY + 'px';
                it.el.classList.remove('dragging-to-cell');
              }
              this.draggingSelection = null;
              this.onDragOutItems(dragItemIds);
              return;
            }
          }

          const dx = (e.clientX - ds.startClientX) / this.zoom;
          const dy = (e.clientY - ds.startClientY) / this.zoom;

          for (const it of ds.items) {
            const nx = Math.round(it.origX + dx);
            const ny = Math.round(it.origY + dy);
            this._setObjPos(it.kind, it.obj, nx, ny);
            it.el.style.left = nx + 'px';
            it.el.style.top = ny + 'px';
          }

          // Check drag-into-table-cell hover feedback
          if (ds.canDropIntoCell) {
            const cellEl = this._hitTestTableCell(e.clientX, e.clientY);
            if (cellEl !== this.hoveredDropCell) {
              this._clearDropCellHighlight();
              if (cellEl) {
                cellEl.classList.add('cell-drop-ready');
                this.hoveredDropCell = cellEl;
              }
            }
            ds.items[0].el.classList.toggle('dragging-to-cell', Boolean(cellEl));
          }
          return;
        }
        if (this.resizingCard) {
          const rc = this.resizingCard;
          const dx = (e.clientX - rc.startClientX) / this.zoom;
          if (Math.abs(dx) > 2) {
            if (!rc.snapshotTaken) { rc.snapshotTaken = true; this.onBeforeMutate(); }
            rc.moved = true;
          }
          const nextW = Math.max(120, rc.baseW * rc.origScale + dx);
          const nextScale = Math.max(0.1, Math.min(12.0, Math.round((nextW / rc.baseW) * 1000) / 1000));
          rc.item.boardScale = nextScale;
          const dw = Math.round(rc.baseW * nextScale);
          const dh = Math.round(rc.baseH * nextScale);
          rc.cardEl.style.width = dw + 'px';
          rc.cardEl.style.setProperty('--el-scale', this._calcArtboardElScale(dw, dh).toFixed(3));
          rc.bodyEl.style.width = dw + 'px';
          rc.bodyEl.style.height = dh + 'px';
          rc.canvasEl.style.width = dw + 'px';
          rc.canvasEl.style.height = dh + 'px';
          if (rc.gifBgEl) {
            rc.gifBgEl.style.left = Math.round(rc.offsetX * nextScale) + 'px';
            rc.gifBgEl.style.top = Math.round(rc.offsetY * nextScale) + 'px';
            rc.gifBgEl.style.width = Math.round(rc.canvasW * nextScale) + 'px';
            rc.gifBgEl.style.height = Math.round(rc.canvasH * nextScale) + 'px';
          }
          return;
        }
        if (this.resizingNote) {
          const rn = this.resizingNote;
          const dx = (e.clientX - rn.startClientX) / this.zoom;
          const dy = (e.clientY - rn.startClientY) / this.zoom;
          if (Math.hypot(dx, dy) > 2) rn.moved = true;
          rn.note.width = Math.max(220, Math.round(rn.origW + dx));
          rn.note.height = Math.max(160, Math.round(rn.origH + dy));
          rn.el.style.width = rn.note.width + 'px';
          rn.el.style.height = rn.note.height + 'px';
          rn.el.style.setProperty('--el-scale', this._calcNoteElScale(rn.note.width).toFixed(3));
          return;
        }
        if (this.resizingCol) {
          const rc = this.resizingCol;
          const dx = (e.clientX - rc.startClientX) / (this.zoom * rc.scale);
          if (Math.abs(dx) > 2) {
            if (!rc.snapshotTaken) { rc.snapshotTaken = true; this.onBeforeMutate(); }
            rc.moved = true;
          }
          const origW = rc.origColsW[rc.colIdx];
          const nextColW = Math.max(80, Math.round(origW + dx));
          const cols = rc.tbl.columns || [];
          cols.forEach((c, idx) => {
            c.width = idx === rc.colIdx ? nextColW : rc.origColsW[idx];
          });
          rc.tbl.width = Math.max(360, Math.round(rc.origTblW + (nextColW - origW)));
          rc.card.style.width = rc.tbl.width + 'px';
          const totalColW = cols.reduce((acc, c) => acc + (c.width || 80), 0) || 1;
          const actPct = Math.min(12, Math.max(2.5, (36 / rc.tbl.width) * 100));
          const dataPct = 100 - actPct;
          cols.forEach((c, idx) => {
            if (rc.ths[idx]) {
              rc.ths[idx].style.width = ((c.width / totalColW) * dataPct).toFixed(4) + '%';
            }
          });
          if (rc.actTh) rc.actTh.style.width = actPct.toFixed(4) + '%';
          return;
        }
        if (this.resizingRow) {
          const rr = this.resizingRow;
          const dy = (e.clientY - rr.startClientY) / (this.zoom * rr.scale);
          if (Math.abs(dy) > 2) {
            if (!rr.snapshotTaken) { rr.snapshotTaken = true; this.onBeforeMutate(); }
            rr.moved = true;
          }
          const nextRowH = Math.max(64, Math.round(rr.origRowH + dy));
          rr.row.height = nextRowH;
          rr.tr.classList.add('has-row-height');
          rr.tr.style.height = nextRowH + 'px';
          rr.tr.style.setProperty('--row-h', nextRowH + 'px');
          if (rr.origTblH > 0) {
            rr.tbl.height = Math.max(140, Math.round(rr.origTblH + (nextRowH - rr.origRowH)));
            rr.card.style.height = rr.tbl.height + 'px';
          }
          return;
        }
        if (this.resizingTable) {
          const rt = this.resizingTable;
          const dx = (e.clientX - rt.startClientX) / (this.zoom * rt.scale);
          const dy = (e.clientY - rt.startClientY) / (this.zoom * rt.scale);
          if (Math.hypot(dx, dy) > 2) {
            if (!rt.snapshotTaken) { rt.snapshotTaken = true; this.onBeforeMutate(); }
            rt.moved = true;
          }
          if (!rt.axes || rt.axes.includes('x')) {
            const nextW = Math.max(360, Math.round(rt.origW + dx));
            rt.tbl.width = nextW;
            rt.card.style.width = nextW + 'px';
            if (rt.hasExplicitCols && rt.origW > 60) {
              const ratio = Math.max(0.35, (nextW - 36) / Math.max(120, rt.origW - 36));
              const cols = rt.tbl.columns || [];
              cols.forEach((c, idx) => {
                if (rt.origColsW[idx] > 0) {
                  c.width = Math.max(60, Math.round(rt.origColsW[idx] * ratio));
                }
              });
              const totalColW = cols.reduce((acc, c) => acc + (c.width || 60), 0) || 1;
              const actPct = Math.min(12, Math.max(2.5, (36 / nextW) * 100));
              const dataPct = 100 - actPct;
              cols.forEach((c, idx) => {
                if (rt.ths[idx] && c.width > 0) {
                  rt.ths[idx].style.width = ((c.width / totalColW) * dataPct).toFixed(4) + '%';
                }
              });
              if (rt.actTh) rt.actTh.style.width = actPct.toFixed(4) + '%';
            }
          }
          if (rt.axes && rt.axes.includes('y')) {
            const nextH = Math.max(140, Math.round(rt.origH + dy));
            rt.tbl.height = nextH;
            rt.card.style.height = nextH + 'px';
            if (rt.hasExplicitRows && rt.origH > 100) {
              const headerH = 84;
              const ratioY = Math.max(0.35, (nextH - headerH) / Math.max(80, rt.origH - headerH));
              (rt.tbl.rows || []).forEach((r, idx) => {
                if (r.height > 0 && rt.origRowsH[idx] > 0) {
                  r.height = Math.max(64, Math.round(rt.origRowsH[idx] * ratioY));
                  if (rt.trs && rt.trs[idx]) {
                    rt.trs[idx].style.height = r.height + 'px';
                    rt.trs[idx].style.setProperty('--row-h', r.height + 'px');
                  }
                }
              });
            }
          }
          return;
        }
        if (this.scalingTable) {
          const st = this.scalingTable;
          const dx = (e.clientX - st.startClientX) / this.zoom;
          const dy = (e.clientY - st.startClientY) / this.zoom;
          if (Math.hypot(dx, dy) > 2) {
            if (!st.snapshotTaken) { st.snapshotTaken = true; this.onBeforeMutate(); }
            st.moved = true;
          }
          // Smooth stepless diagonal scaling (0.10x ~ 20.0x, zero artificial ceiling!)
          const sx = (st.baseW * st.origScale + dx) / st.baseW;
          const sy = (st.baseH * st.origScale + dy) / st.baseH;
          const rawScale = Math.abs(dx / st.baseW) >= Math.abs(dy / st.baseH) ? sx : sy;
          const nextScale = Math.max(0.10, Math.min(20.0, Math.round(rawScale * 1000) / 1000));
          st.tbl.scale = nextScale;
          st.card.style.transform = `scale(${nextScale})`;
        }
      });

      window.addEventListener('mouseup', (e) => {
        if (this.panning) {
          const wasHandPan = Boolean(this.panning.fromHandMode);
          this.panning = null;
          if (wasHandPan && this.handMode) {
            this.setHandMode(false);
          } else {
            this._syncCursor();
          }
        }
        if (this.marquee) {
          const m = this.marquee;
          this.marquee = null;
          this.marqueeEl.style.display = 'none';
          this.marqueeEl.classList.remove('section-preview');
          if (m.mode === 'section') {
            this.setDrawSectionMode(false);
            if (m.moved && m.worldRect) {
              this.onCreateSectionRect(m.worldRect);
            }
          } else if (m.moved) {
            this._notifySelection();
          }
        }
        if (this.draggingSection) {
          const ds = this.draggingSection;
          this.draggingSection = null;
          if (!ds.moved && ds.clickFocusTarget) {
            ds.clickFocusTarget.focus();
          } else if (ds.moved) {
            const patches = [
              { kind: 'section', id: ds.sec.id, x: ds.sec.x, y: ds.sec.y },
              ...ds.enclosed.map(it => ({
                kind: it.kind, id: it.id,
                x: it.kind === 'item' ? it.obj.boardX : it.obj.x,
                y: it.kind === 'item' ? it.obj.boardY : it.obj.y,
              })),
            ];
            this.onBatchPatch(patches);
            this._renderGroupFrames();
          }
        }
        if (this.resizingSection) {
          const rs = this.resizingSection;
          this.resizingSection = null;
          if (rs.moved) this.onUpdateSection(rs.sec);
        }
        if (this.draggingSelection) {
          const ds = this.draggingSelection;
          if (ds.captured && ds.pointerId != null) {
            try { this.container.releasePointerCapture(ds.pointerId); } catch {}
          }
          this.draggingSelection = null;
          const dropCell = this.hoveredDropCell;
          this._clearDropCellHighlight();
          ds.items.forEach(it => it.el.classList.remove('dragging-to-cell'));

          if (ds.moved && ds.canDropIntoCell && dropCell) {
            // Snap back visual position until backend refreshes, then drop cleanly into the target table cell!
            const src = ds.items[0];
            this._setObjPos(src.kind, src.obj, src.origX, src.origY);
            src.el.style.left = src.origX + 'px';
            src.el.style.top = src.origY + 'px';
            this.onDropElementToCell({
              kind: src.kind,
              sourceId: src.id,
              tableId: dropCell.dataset.tableId,
              rowId: dropCell.dataset.rowId,
              colId: dropCell.dataset.colId,
              keepOriginal: Boolean(e.ctrlKey || e.metaKey),
            });
            return;
          }

          if (!ds.moved && ds.clickFocusTarget) {
            ds.clickFocusTarget.focus();
          } else if (ds.moved) {
            if (ds.items.length === 1) {
              const it = ds.items[0];
              if (it.kind === 'item') this.onMoveItem(it.id, it.obj.boardX, it.obj.boardY);
              else if (it.kind === 'note') this.onUpdateNote(it.obj);
              else if (it.kind === 'table') this.onUpdateTable(it.obj);
            } else {
              const patches = ds.items.map(it => ({
                kind: it.kind, id: it.id,
                x: it.kind === 'item' ? it.obj.boardX : it.obj.x,
                y: it.kind === 'item' ? it.obj.boardY : it.obj.y,
              }));
              this.onBatchPatch(patches);
            }
            this._renderGroupFrames();
            this._syncSelectionDOM();
          }
        }
        if (this.resizingCard) {
          const rc = this.resizingCard;
          this.resizingCard = null;
          if (rc.moved) {
            this.onScaleItem(rc.item.id, rc.item.boardScale);
            this.render();
          }
        }
        if (this.resizingNote) {
          const rn = this.resizingNote;
          this.resizingNote = null;
          if (rn.moved) {
            this.onUpdateNote(rn.note);
            this._renderGroupFrames();
          }
        }
        if (this.resizingCol) {
          const rc = this.resizingCol;
          this.resizingCol = null;
          if (rc.moved) {
            this.onUpdateTable(rc.tbl);
            this._renderGroupFrames();
          }
        }
        if (this.resizingRow) {
          const rr = this.resizingRow;
          this.resizingRow = null;
          if (rr.moved) {
            this.onUpdateTable(rr.tbl);
            this._renderGroupFrames();
          }
        }
        if (this.resizingTable) {
          const rt = this.resizingTable;
          this.resizingTable = null;
          if (rt.moved) {
            this.onUpdateTable(rt.tbl);
            this._renderGroupFrames();
          }
        }
        if (this.scalingTable) {
          const st = this.scalingTable;
          this.scalingTable = null;
          if (st.moved) {
            this.onUpdateTable(st.tbl);
            this.render();
          }
        }
      });

      this.container.addEventListener('wheel', (e) => {
        if (e.target.closest('textarea')) return;
        const cellBody = e.target.closest('.ctbl-cell-body');
        if (cellBody && !(e.ctrlKey || e.metaKey) && cellBody.scrollHeight > cellBody.clientHeight + 2) {
          return;
        }
        const tblScroll = e.target.closest('.ctbl-body-scroll');
        if (tblScroll && !(e.ctrlKey || e.metaKey) && tblScroll.scrollHeight > tblScroll.clientHeight + 2) {
          return;
        }
        e.preventDefault();
        if (e.ctrlKey || e.metaKey) {
          const factor = e.deltaY < 0 ? 1.12 : 0.89;
          this.setZoom(this.zoom * factor, e.clientX, e.clientY);
        } else {
          this.panX -= e.shiftKey ? e.deltaY : e.deltaX;
          this.panY -= e.shiftKey ? 0 : e.deltaY;
          this._applyTransform();
        }
      }, { passive: false });

      window.addEventListener('keydown', (e) => {
        const tag = (e.target && e.target.tagName) || '';
        if (e.code === 'Space' && !['INPUT', 'TEXTAREA', 'SELECT'].includes(tag)) {
          e.preventDefault();
          if (!this.spaceDown) {
            this.spaceDown = true;
            this._syncCursor();
          }
        }
      });
      window.addEventListener('keyup', (e) => {
        if (e.code === 'Space') {
          this.spaceDown = false;
          this._syncCursor();
        }
      });
      window.addEventListener('blur', () => {
        if (this.spaceDown) {
          this.spaceDown = false;
          this._syncCursor();
        }
      });

      this.container.addEventListener('dragover', (e) => {
        e.preventDefault();
        this.container.classList.add('drag-over');
      });
      this.container.addEventListener('dragleave', () => {
        this.container.classList.remove('drag-over');
      });
      this.container.addEventListener('drop', (e) => {
        if (e.target.closest('.ctbl-cell')) return;
        e.preventDefault();
        this.container.classList.remove('drag-over');
        const files = Array.from((e.dataTransfer && e.dataTransfer.files) || []);
        if (files.length > 0) {
          const pt = this.clientToWorld(e.clientX, e.clientY);
          this.onDropFilesAt(files, pt);
        }
      });
    }
  }

  global.ProjectBoard = ProjectBoard;
})(window);
