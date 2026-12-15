// Unified flagship workspace controller: Project Hub, Auto-Save indicator,
// Board Note stickers, Focus Note tool, Figma Board <-> Balsamiq Focus Editor, and SSE sync.
(function () {
  'use strict';

  const $ = (id) => document.getElementById(id);

  function isGIFItem(item) {
    return Boolean(item && item.assetFile && /\.gif$/i.test(item.assetFile));
  }

  function getActiveItem() {
    const items = (workspace.project && workspace.project.items) || [];
    return items.find(i => i.id === activeItemId) || null;
  }

  let board = null;
  let editor = null;
  let gifTimeline = null;
  let workspace = { project: null, projects: [], hotkeys: {}, orbVisible: true };
  let viewMode = 'board'; // 'board' | 'focus'
  let activeItemId = null;
  let saveDocTimer = null;
  let boardStateTimer = null;
  let lastExportedPath = '';

  function showToast(msg) {
    const el = $('toast');
    el.textContent = msg;
    el.classList.add('show');
    clearTimeout(showToast._t);
    showToast._t = setTimeout(() => el.classList.remove('show'), 2600);
  }

  async function copyPlainText(text) {
    const clean = String(text || '').trim();
    if (!clean) throw new Error('没有可复制的内容');
    let ok = false;
    try {
      await api('/api/clipboard/text', { text: clean });
      ok = true;
    } catch {}
    if (!ok && navigator.clipboard && navigator.clipboard.writeText) {
      await navigator.clipboard.writeText(clean);
      ok = true;
    }
    if (!ok) throw new Error('复制到剪贴板失败');
  }

  async function copyProjectPath(dir, btnEl) {
    const targetDir = String(dir || (workspace.project && workspace.project.dir) || '').trim();
    if (!targetDir) {
      showToast('当前项目地址尚不可用');
      return false;
    }
    try {
      await copyPlainText(targetDir);
      if (btnEl) {
        const labelEl = btnEl.querySelector('span:not(.export-menu-text)') || btnEl.querySelector('.export-menu-title') || btnEl;
        const prev = labelEl.textContent;
        btnEl.classList.add('is-copied');
        labelEl.textContent = '✓ 已复制地址';
        setTimeout(() => {
          btnEl.classList.remove('is-copied');
          labelEl.textContent = prev;
        }, 1500);
      }
      showToast('已复制项目地址：' + targetDir);
      return true;
    } catch (err) {
      showToast('复制项目地址失败：' + err.message);
      return false;
    }
  }

  // Colorful Hand-Drawn Sketchbook Context Menu Icons
  const CTX_ICONS = {
    edit: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><path d="M12 20h9" stroke="#D97706" stroke-width="2" stroke-linecap="round"/><path d="M16.5 3.5a2.12 2.12 0 0 1 3 3L7 19l-4 1 1-4Z" fill="#FCE6DF" stroke="#C94B30" stroke-width="1.85" stroke-linejoin="round"/></svg>',
    blank: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><path d="M14 2.5H6a2 2 0 0 0-2 2v15a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8.5Z" fill="#FFFDF9" stroke="#C94B30" stroke-width="1.85" stroke-linejoin="round"/><path d="M14 2.5v5a1 1 0 0 0 1 1h5" stroke="#C94B30" stroke-width="1.7" stroke-linejoin="round"/><path d="M12 11.5v5M9.5 14h5" stroke="#C94B30" stroke-width="1.9" stroke-linecap="round"/></svg>',
    pen: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L8.5 17.5 4 19l1.5-4.5Z" fill="#FCE6DF" stroke="#C93B2B" stroke-width="1.85" stroke-linejoin="round"/><path d="M11 20c2.2-1.2 3.8.8 6-.4" stroke="#1E1B18" stroke-width="1.8" stroke-linecap="round"/></svg>',
    crop: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><path d="M6 2v14a2 2 0 0 0 2 2h14" stroke="#7C3AED" stroke-width="2" stroke-linecap="round"/><path d="M18 22V8a2 2 0 0 0-2-2H2" stroke="#2563EB" stroke-width="2" stroke-linecap="round"/></svg>',
    export: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" stroke="#1F7A4D" stroke-width="2" stroke-linecap="round"/><polyline points="7 10 12 15 17 10" stroke="#1F7A4D" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><line x1="12" y1="15" x2="12" y2="3" stroke="#1F7A4D" stroke-width="2" stroke-linecap="round"/></svg>',
    note: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><path d="M16 3H5a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2V8Z" fill="#FEF3C7" stroke="#D97706" stroke-width="1.85" stroke-linejoin="round"/><path d="M15 3v4a2 2 0 0 0 2 2h4" stroke="#D97706" stroke-width="1.8"/></svg>',
    table: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><rect x="3" y="3" width="18" height="18" rx="2" fill="#DCFCE7" stroke="#1F7A4D" stroke-width="1.85"/><line x1="3" y1="9" x2="21" y2="9" stroke="#1F7A4D" stroke-width="1.8"/><line x1="3" y1="15" x2="21" y2="15" stroke="#1F7A4D" stroke-width="1.6"/><line x1="9" y1="9" x2="9" y2="21" stroke="#1F7A4D" stroke-width="1.6"/></svg>',
    snip: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><circle cx="6" cy="6" r="3" fill="#FCE6DF" stroke="#C94B30" stroke-width="1.85"/><circle cx="6" cy="18" r="3" fill="#FCE6DF" stroke="#C94B30" stroke-width="1.85"/><line x1="20" y1="4" x2="8.12" y2="15.88" stroke="#C94B30" stroke-width="1.9" stroke-linecap="round"/><line x1="14.47" y1="14.48" x2="20" y2="20" stroke="#C94B30" stroke-width="1.9" stroke-linecap="round"/></svg>',
    web: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><circle cx="12" cy="12" r="9.5" fill="#DBEAFE" stroke="#2563EB" stroke-width="1.85"/><path d="M2.5 12h19M12 2.5a13.5 13.5 0 0 0 0 19 13.5 13.5 0 0 0 0-19" stroke="#2563EB" stroke-width="1.6"/></svg>',
    img: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><rect x="3" y="3" width="18" height="18" rx="2.5" fill="#EDE9FE" stroke="#7C3AED" stroke-width="1.85"/><circle cx="9" cy="9" r="2" fill="#F59E0B"/><path d="m21 15-3.1-3.1a2 2 0 0 0-2.8 0L6 21" stroke="#7C3AED" stroke-width="1.85" stroke-linecap="round"/></svg>',
    front: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><path d="M4 15V6a2 2 0 0 1 2-2h9" stroke="#94A3B8" stroke-width="1.8" stroke-linecap="round"/><rect x="8" y="8" width="12" height="12" rx="2.5" fill="#FCE6DF" stroke="#C94B30" stroke-width="1.85"/></svg>',
    up: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><circle cx="12" cy="12" r="9" fill="#DBEAFE" stroke="#2563EB" stroke-width="1.75"/><path d="m15.5 13.5-3.5-3.5-3.5 3.5" stroke="#2563EB" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>',
    down: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><circle cx="12" cy="12" r="9" fill="#EDE9FE" stroke="#7C3AED" stroke-width="1.75"/><path d="m8.5 10.5 3.5 3.5 3.5-3.5" stroke="#7C3AED" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>',
    back: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><rect x="4" y="4" width="12" height="12" rx="2.5" fill="#E2E8F0" stroke="#475569" stroke-width="1.85"/><path d="M20 9v9a2 2 0 0 1-2 2H9" stroke="#2563EB" stroke-width="1.8" stroke-linecap="round"/></svg>',
    group: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><rect x="3" y="3" width="8" height="8" rx="2" fill="#FEF3C7" stroke="#D97706" stroke-width="1.8"/><rect x="13" y="13" width="8" height="8" rx="2" fill="#FCE6DF" stroke="#C94B30" stroke-width="1.8"/><path d="M11 7h4a2 2 0 0 1 2 2v4M7 11v4a2 2 0 0 0 2 2h4" stroke="#7C3AED" stroke-width="1.8" stroke-linecap="round"/></svg>',
    ungroup: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><rect x="3" y="3" width="7.5" height="7.5" rx="2" fill="#FEF3C7" stroke="#D97706" stroke-width="1.8"/><rect x="13.5" y="13.5" width="7.5" height="7.5" rx="2" fill="#DBEAFE" stroke="#2563EB" stroke-width="1.8"/><path d="m14.5 5.5 4 4M18.5 5.5l-4 4" stroke="#C94B30" stroke-width="1.9" stroke-linecap="round"/></svg>',
    align: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><line x1="4" y1="3" x2="4" y2="21" stroke="#C94B30" stroke-width="2" stroke-linecap="round"/><rect x="8" y="6" width="12" height="4.5" rx="1.5" fill="#DBEAFE" stroke="#2563EB" stroke-width="1.7"/><rect x="8" y="13.5" width="8" height="4.5" rx="1.5" fill="#DCFCE7" stroke="#1F7A4D" stroke-width="1.7"/></svg>',
    alignCenter: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><line x1="12" y1="3" x2="12" y2="21" stroke="#C94B30" stroke-width="2" stroke-linecap="round"/><rect x="5.5" y="6" width="13" height="4.5" rx="1.5" fill="#DBEAFE" stroke="#2563EB" stroke-width="1.7"/><rect x="8" y="13.5" width="8" height="4.5" rx="1.5" fill="#DCFCE7" stroke="#1F7A4D" stroke-width="1.7"/></svg>',
    alignTop: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><line x1="3" y1="4" x2="21" y2="4" stroke="#C94B30" stroke-width="2" stroke-linecap="round"/><rect x="6" y="8" width="4.5" height="12" rx="1.5" fill="#DBEAFE" stroke="#2563EB" stroke-width="1.7"/><rect x="13.5" y="8" width="4.5" height="8" rx="1.5" fill="#DCFCE7" stroke="#1F7A4D" stroke-width="1.7"/></svg>',
    dup: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><rect x="9" y="9" width="12" height="12" rx="2.5" fill="#DCFCE7" stroke="#1F7A4D" stroke-width="1.85"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1" stroke="#64748B" stroke-width="1.85" stroke-linecap="round"/></svg>',
    trash: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><path d="M3 6h18" stroke="#DC2626" stroke-width="1.9" stroke-linecap="round"/><path d="M19 6v13a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6" fill="#FEE2E2" stroke="#DC2626" stroke-width="1.85" stroke-linejoin="round"/><path d="M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2" stroke="#DC2626" stroke-width="1.85"/></svg>',
    spark: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><path d="M12 2.5 14.3 9.7 21.5 12 14.3 14.3 12 21.5 9.7 14.3 2.5 12 9.7 9.7Z" fill="#FEF3C7" stroke="#D97706" stroke-width="1.8" stroke-linejoin="round"/></svg>',
    grid: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><rect x="3" y="3" width="7.5" height="7.5" rx="1.8" fill="#FCE6DF" stroke="#C94B30" stroke-width="1.75"/><rect x="13.5" y="3" width="7.5" height="7.5" rx="1.8" fill="#DBEAFE" stroke="#2563EB" stroke-width="1.75"/><rect x="13.5" y="13.5" width="7.5" height="7.5" rx="1.8" fill="#DCFCE7" stroke="#1F7A4D" stroke-width="1.75"/><rect x="3" y="13.5" width="7.5" height="7.5" rx="1.8" fill="#FEF3C7" stroke="#D97706" stroke-width="1.75"/></svg>',
    popout: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><path d="M15 3h6v6M10 14 21 3" stroke="#EA580C" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6" stroke="#2563EB" stroke-width="1.85" stroke-linecap="round"/></svg>',
    reset: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8" stroke="#1F7A4D" stroke-width="1.95" stroke-linecap="round"/><path d="M3 3v5h5" stroke="#1F7A4D" stroke-width="1.95" stroke-linecap="round" stroke-linejoin="round"/></svg>',
    arrowRev: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><path d="M7 16 3 12l4-4M17 8l4 4-4 4M3 12h18" stroke="#EA580C" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>',
    arrowLeft: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><path d="M18 19C12 19 8 15 8 7" stroke="#2563EB" stroke-width="2" stroke-linecap="round"/><path d="m4.5 10.5 3.5-4 3.5 4" stroke="#2563EB" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>',
    arrowRight: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><path d="M6 19C12 19 16 15 16 7" stroke="#C94B30" stroke-width="2" stroke-linecap="round"/><path d="m12.5 10.5 3.5-4 3.5 4" stroke="#C94B30" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>',
    play: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><polygon points="6 4 20 12 6 20 6 4" fill="#FCE6DF" stroke="#B74227" stroke-width="1.9" stroke-linejoin="round"/></svg>',
    copy: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><rect x="9" y="9" width="12" height="12" rx="2.5" fill="#DBEAFE" stroke="#2563EB" stroke-width="1.85"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1" stroke="#64748B" stroke-width="1.85" stroke-linecap="round"/></svg>',
    cut: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><circle cx="6" cy="6" r="3" fill="#FFEDD5" stroke="#EA580C" stroke-width="1.85"/><circle cx="6" cy="18" r="3" fill="#FFEDD5" stroke="#EA580C" stroke-width="1.85"/><line x1="20" y1="4" x2="8.12" y2="15.88" stroke="#EA580C" stroke-width="1.9" stroke-linecap="round"/><line x1="14.47" y1="14.48" x2="20" y2="20" stroke="#EA580C" stroke-width="1.9" stroke-linecap="round"/><line x1="8.12" y1="8.12" x2="12" y2="12" stroke="#EA580C" stroke-width="1.9" stroke-linecap="round"/></svg>',
    paste: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none"><path d="M9 4h6a1.5 1.5 0 0 1 1.5 1.5V7h-9V5.5A1.5 1.5 0 0 1 9 4Z" fill="#FEF3C7" stroke="#D97706" stroke-width="1.75" stroke-linejoin="round"/><rect x="4.5" y="6" width="15" height="15.5" rx="2.5" fill="#FFFBEB" stroke="#D97706" stroke-width="1.8"/><path d="M8 16.5 11 13l2.2 2.4 1.6-1.8 2.2 2.9H8Z" fill="#F59E0B"/><circle cx="15" cy="10.5" r="1.2" fill="#C94B30"/></svg>',
  };

  function closeContextMenu() {
    const m = $('ctx-menu');
    if (m) m.classList.remove('open');
  }

  function openContextMenu(clientX, clientY, items) {
    const m = $('ctx-menu');
    if (!m) return;
    m.innerHTML = '';
    for (const it of items) {
      if (it.divider) {
        const d = document.createElement('div');
        d.className = 'ctx-sep';
        m.appendChild(d);
        continue;
      }
      if (it.section) {
        const s = document.createElement('div');
        s.className = 'ctx-section';
        s.textContent = it.section;
        m.appendChild(s);
        continue;
      }
      if (it.swatches) {
        const row = document.createElement('div');
        row.className = 'ctx-swatches';
        if (it.label) {
          const lbl = document.createElement('span');
          lbl.className = 'ctx-sw-lbl';
          lbl.textContent = it.label;
          row.appendChild(lbl);
        }
        const wrap = document.createElement('div');
        wrap.className = 'ctx-sw-dots';
        for (const sw of it.swatches) {
          const d = document.createElement('button');
          d.className = 'ctx-sw-dot' + (sw.active ? ' active' : '');
          d.style.background = sw.color;
          d.title = sw.title || '';
          d.onclick = (e) => {
            e.stopPropagation();
            closeContextMenu();
            if (sw.action) sw.action();
          };
          wrap.appendChild(d);
        }
        row.appendChild(wrap);
        m.appendChild(row);
        continue;
      }
      if (it.pills) {
        const row = document.createElement('div');
        row.className = 'ctx-pills';
        if (it.label) {
          const lbl = document.createElement('span');
          lbl.className = 'ctx-sw-lbl';
          lbl.textContent = it.label;
          row.appendChild(lbl);
        }
        for (const p of it.pills) {
          const b = document.createElement('button');
          b.className = 'ctx-pill-btn' + (p.active ? ' active' : '');
          b.textContent = p.text;
          b.title = p.title || '';
          b.onclick = (e) => {
            e.stopPropagation();
            if (!p.keepOpen) closeContextMenu();
            if (p.action) p.action();
          };
          row.appendChild(b);
        }
        m.appendChild(row);
        continue;
      }
      const btn = document.createElement('button');
      btn.className = 'ctx-item' + (it.danger ? ' danger' : '');
      if (it.disabled) btn.disabled = true;
      btn.innerHTML = `
        <span class="ctx-ico">${CTX_ICONS[it.icon] || ''}</span>
        <span class="ctx-lbl">${it.label}</span>
        ${it.shortcut ? `<span class="ctx-kbd">${it.shortcut}</span>` : ''}
      `;
      btn.onclick = (e) => {
        e.stopPropagation();
        closeContextMenu();
        if (it.action) it.action();
      };
      m.appendChild(btn);
    }

    m.style.left = '0px';
    m.style.top = '0px';
    m.classList.add('open');

    const r = m.getBoundingClientRect();
    const pad = 10;
    const x = Math.max(pad, Math.min(window.innerWidth - r.width - pad, clientX));
    const y = Math.max(pad, Math.min(window.innerHeight - r.height - pad, clientY));
    m.style.left = Math.round(x) + 'px';
    m.style.top = Math.round(y) + 'px';
  }

  window.addEventListener('mousedown', (e) => {
    if (!e.target.closest('#ctx-menu')) closeContextMenu();
  });
  window.addEventListener('resize', closeContextMenu);

  function setAutoSaveStatus(state, label) {
    const pill = $('autosave-pill');
    const txt = $('autosave-text');
    pill.classList.toggle('saving', state === 'saving');
    if (label) {
      txt.textContent = label;
    } else if (state === 'saving') {
      txt.textContent = '保存中…';
    } else {
      const now = new Date();
      const hh = String(now.getHours()).padStart(2, '0');
      const mm = String(now.getMinutes()).padStart(2, '0');
      txt.textContent = `已自动保存 ${hh}:${mm}`;
    }
  }

  async function api(path, body) {
    const opts = body !== undefined
      ? { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }
      : { method: 'GET' };
    const res = await fetch(path, opts);
    const data = await res.json().catch(() => ({}));
    if (!res.ok) throw new Error(data.error || ('HTTP ' + res.status));
    return data;
  }

  function loadImage(url) {
    return new Promise((resolve, reject) => {
      const img = new Image();
      img.onload = () => resolve(img);
      img.onerror = reject;
      img.src = url;
    });
  }

  async function ensureFonts() {
    if (document.fonts && document.fonts.load) {
      await Promise.all([
        document.fonts.load('24px VirgilLatin'),
        document.fonts.load('24px ZCOOLKuaiLe'),
      ]).catch(() => {});
    }
  }

  function getActiveItem() {
    const items = (workspace.project && workspace.project.items) || [];
    return items.find(it => it.id === activeItemId) || null;
  }

  function formatRelativeTime(iso) {
    if (!iso) return '';
    const d = new Date(iso);
    if (isNaN(d.getTime())) return '';
    const pad = (n) => String(n).padStart(2, '0');
    return `${d.getMonth() + 1}/${d.getDate()} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
  }

  function renderProjectHeader() {
    const p = workspace.project;
    $('proj-pill-name').textContent = (p && p.name) || '默认项目';
    $('orb-dot').classList.toggle('on', Boolean(workspace.orbVisible));
  }

  function closeProjectMenu() {
    const m = $('proj-menu');
    const b = $('btn-proj-hub');
    if (m) m.classList.remove('open');
    if (b) {
      b.classList.remove('open');
      b.setAttribute('aria-expanded', 'false');
    }
  }

  let _exportMenuTrigger = null;

  function closeExportMenu() {
    const m = $('export-menu');
    if (m) m.classList.remove('open');
    for (const id of ['btn-export-menu', 'btn-export-all-menu']) {
      const btn = $(id);
      if (btn) {
        btn.classList.remove('open');
        btn.setAttribute('aria-expanded', 'false');
      }
    }
    _exportMenuTrigger = null;
  }

  function openExportMenu(triggerBtn, splitEl, includeSaveAs) {
    const menu = $('export-menu');
    if (!menu || !splitEl) return;
    if (menu.classList.contains('open') && _exportMenuTrigger === triggerBtn) {
      closeExportMenu();
      return;
    }
    closeProjectMenu();
    closeContextMenu();
    closeExportMenu();

    const saveAsBtn = $('btn-save-as');
    const saveAsSep = $('exp-save-as-sep');
    if (saveAsBtn) saveAsBtn.style.display = includeSaveAs ? 'flex' : 'none';
    if (saveAsSep) saveAsSep.style.display = includeSaveAs ? 'block' : 'none';

    const dirHint = $('exp-dir-hint');
    if (dirHint) {
      const pDir = workspace.project && workspace.project.dir;
      if (pDir) {
        const sep = pDir.includes('\\') ? '\\' : '/';
        dirHint.textContent = pDir.replace(/[\\/]+$/, '') + sep + 'exports';
      } else {
        dirHint.textContent = 'exports/';
      }
    }

    menu.classList.add('open');
    const rect = splitEl.getBoundingClientRect();
    const mw = menu.offsetWidth || 278;
    const isRTL = document.documentElement.dir === 'rtl';
    let left = isRTL ? rect.left : rect.right - mw;
    left = Math.max(10, Math.min(window.innerWidth - mw - 10, left));
    const top = Math.min(window.innerHeight - menu.offsetHeight - 10, rect.bottom + 6);
    menu.style.left = `${left}px`;
    menu.style.top = `${top}px`;

    triggerBtn.classList.add('open');
    triggerBtn.setAttribute('aria-expanded', 'true');
    _exportMenuTrigger = triggerBtn;
  }

  async function revealProjectFolder(sub = '') {
    try {
      const payload = sub ? { sub, path: lastExportedPath } : {};
      await api('/api/projects/reveal', payload);
    } catch (err) {
      showToast(err.message);
    }
  }

  function renderProjectHubList() {
    const listEl = $('proj-list');
    if (!listEl) return;
    listEl.innerHTML = '';
    const curId = workspace.project && workspace.project.id;
    const filtered = workspace.projects || [];

    if (filtered.length === 0) {
      const empty = document.createElement('div');
      empty.style.cssText = 'text-align:center;color:var(--ink-muted);padding:18px 10px;font-size:12px;';
      empty.textContent = '没有匹配的项目，可以点击上方「打开项目文件夹…」或「新建项目」。';
      listEl.appendChild(empty);
      return;
    }

    for (const p of filtered) {
      const isCur = p.id === curId;
      const card = document.createElement('div');
      card.className = 'proj-card' + (isCur ? ' active' : '');
      card.title = p.dir || '';

      const ico = document.createElement('span');
      ico.className = 'proj-card-ico';
      ico.innerHTML = isCur
        ? '<svg width="14" height="14" viewBox="0 0 24 24" fill="none"><polyline points="20 6 9 17 4 12" stroke="#B74227" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round"/></svg>'
        : '<svg width="14" height="14" viewBox="0 0 24 24" fill="none"><path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z" fill="#FEF3C7" stroke="#D97706" stroke-width="1.8" stroke-linejoin="round"/></svg>';

      const info = document.createElement('div');
      info.className = 'proj-card-info';

      const top = document.createElement('div');
      top.className = 'proj-card-top';
      const name = document.createElement('span');
      name.className = 'proj-card-name';
      name.textContent = p.name;
      top.appendChild(name);
      if (isCur) {
        const badge = document.createElement('span');
        badge.className = 'proj-card-badge';
        badge.textContent = '当前打开';
        top.appendChild(badge);
      }

      const meta = document.createElement('div');
      meta.className = 'proj-card-meta';
      meta.innerHTML = `<span>${p.itemCount || 0} 张截图</span><span>更新：${formatRelativeTime(p.updatedAt)}</span>`;

      const dir = document.createElement('div');
      dir.className = 'proj-card-dir';
      dir.textContent = p.dir;

      info.append(top, meta, dir);

      const acts = document.createElement('div');
      acts.className = 'proj-card-actions';

      const btnCopyDir = document.createElement('button');
      btnCopyDir.className = 'btn btn-outline proj-mini-btn';
      btnCopyDir.type = 'button';
      btnCopyDir.title = '复制项目地址（可在手绘风文章中粘贴导入）';
      btnCopyDir.textContent = '复制地址';
      btnCopyDir.onclick = async (e) => {
        e.stopPropagation();
        await copyProjectPath(p.dir, btnCopyDir);
      };
      acts.appendChild(btnCopyDir);

      if (isCur) {
        const btnRename = document.createElement('button');
        btnRename.className = 'btn btn-outline proj-mini-btn';
        btnRename.type = 'button';
        btnRename.textContent = '重命名';
        btnRename.onclick = async (e) => {
          e.stopPropagation();
          const next = window.prompt('输入新的项目名称', p.name);
          if (!next || !next.trim() || next.trim() === p.name) return;
          setAutoSaveStatus('saving');
          const res = await api('/api/projects/rename', { name: next.trim() });
          await applyWorkspace(res, true);
          renderProjectHubList();
          setAutoSaveStatus('saved');
          showToast('已重命名为：' + next.trim());
        };
        acts.appendChild(btnRename);
      }

      const btnDel = document.createElement('button');
      btnDel.className = 'btn btn-danger proj-mini-btn';
      btnDel.type = 'button';
      btnDel.textContent = '删除';
      btnDel.onclick = async (e) => {
        e.stopPropagation();
        if (!window.confirm(`确定移除项目「${p.name}」吗？（工作区内的项目文件夹将一并删除）`)) return;
        const res = await api('/api/projects/delete', { id: p.id });
        activeItemId = null;
        await applyWorkspace(res, false);
        renderProjectHubList();
        showToast('已删除项目：' + p.name);
      };
      acts.appendChild(btnDel);

      card.append(ico, info, acts);
      card.onclick = async () => {
        if (!isCur) await switchProject(p.id);
        else closeProjectMenu();
      };
      listEl.appendChild(card);
    }
  }

  async function switchProject(idOrPath) {
    try {
      flushPendingDocSave();
      const res = await api('/api/projects/switch', { idOrPath });
      activeItemId = null;
      slideSelectedIds.clear();
      slideSelectionAnchorId = null;
      closeProjectMenu();
      await applyWorkspace(res, false);
      enterBoardMode();
      syncCardClipboardUI();
      setAutoSaveStatus('saved');
      showToast('已打开项目：' + res.project.name);
    } catch (err) {
      showToast('打开项目失败：' + err.message);
    }
  }

  function updateStatusBar() {
    const proj = workspace.project;
    if (!proj) return;
    const itemCount = (proj.items || []).length;
    const noteCount = (proj.notes || []).length;
    const tableCount = (proj.tables || []).length;
    if (viewMode === 'board') {
      $('status-path').textContent = `项目文件：${proj.dir}\\project.hmark.json`;
      $('status-meta').textContent = `${itemCount} 张画面 · ${noteCount} 条贴纸 · ${tableCount} 张表格 · 框选多选 · 空格平移 · 右键菜单`;
      $('btn-zoom-fit').textContent = Math.round((board ? board.zoom : 0.45) * 100) + '%';
    } else {
      const it = getActiveItem();
      $('status-path').textContent = it ? `${proj.name} / ${it.title}` : proj.name;
      const annCount = it && it.doc && it.doc.annotations ? it.doc.annotations.length : 0;
      const sz = it && it.doc && it.doc.canvas ? `${it.doc.canvas.width}×${it.doc.canvas.height}` : '';
      $('status-meta').textContent = `${annCount} 个手绘标注${sz ? ' · ' + sz : ''} · 自动保存至项目`;
      $('btn-zoom-fit').textContent = Math.round((editor ? editor.zoom : 1) * 100) + '%';
      $('btn-undo').disabled = !editor || !editor.canUndo();
      $('btn-redo').disabled = !editor || !editor.canRedo();
    }
  }

  let dragSlideId = null;
  let slideRailFocused = false;
  let slideSelectedIds = new Set();
  let slideSelectionAnchorId = null;
  let cardClipboard = null; // { mode: 'copy'|'cut', sourceProjectId, sourceProjectDir, sourceProjectName, itemIds, noteIds, tableIds, totalCount }
  let lastCardPasteAt = 0;

  function getSelectedSlideIds() {
    const items = (workspace.project && workspace.project.items) || [];
    const valid = new Set(items.map(it => it.id));
    for (const id of Array.from(slideSelectedIds)) {
      if (!valid.has(id)) slideSelectedIds.delete(id);
    }
    if (slideSelectedIds.size === 0 && activeItemId && valid.has(activeItemId)) {
      return [activeItemId];
    }
    return items.filter(it => slideSelectedIds.has(it.id)).map(it => it.id);
  }

  function syncSlideSelectionUI() {
    const list = $('slide-list');
    const bar = $('slide-sel-bar');
    const cntEl = $('slide-sel-count');
    const curProjId = workspace.project && workspace.project.id;
    const cutItemSet = (cardClipboard && cardClipboard.mode === 'cut' && cardClipboard.sourceProjectId === curProjId)
      ? new Set(cardClipboard.itemIds || [])
      : null;

    if (list) {
      const showMulti = slideSelectedIds.size >= 2;
      list.querySelectorAll('.slide-card').forEach(el => {
        const id = el.dataset.itemId;
        el.classList.toggle('multi-selected', showMulti && slideSelectedIds.has(id));
        el.classList.toggle('is-cut', Boolean(cutItemSet && cutItemSet.has(id)));
      });
    }
    if (bar) {
      const showBar = slideSelectedIds.size >= 2;
      bar.style.display = showBar ? 'flex' : 'none';
      if (showBar && cntEl) cntEl.textContent = `已选 ${slideSelectedIds.size} 张`;
    }
  }

  function syncCardClipboardUI() {
    const curProjId = workspace.project && workspace.project.id;
    const isSameCut = Boolean(cardClipboard && cardClipboard.mode === 'cut' && cardClipboard.sourceProjectId === curProjId);
    if (board && typeof board.setCutKeys === 'function') {
      if (isSameCut) {
        const keys = [];
        for (const id of (cardClipboard.itemIds || [])) keys.push(`item:${id}`);
        for (const id of (cardClipboard.noteIds || [])) keys.push(`note:${id}`);
        for (const id of (cardClipboard.tableIds || [])) keys.push(`table:${id}`);
        board.setCutKeys(keys);
      } else {
        board.setCutKeys([]);
      }
    }
    syncSlideSelectionUI();

    const bar = $('card-clip-bar');
    if (!bar) return;
    if (!cardClipboard || cardClipboard.totalCount <= 0) {
      bar.style.display = 'none';
      bar.classList.remove('is-cut');
      return;
    }
    bar.style.display = 'inline-flex';
    bar.classList.toggle('is-cut', cardClipboard.mode === 'cut');
    const verb = cardClipboard.mode === 'cut' ? '已剪切' : '已复制';
    const srcName = cardClipboard.sourceProjectName || '';
    const txt = $('card-clip-text');
    if (txt) {
      txt.textContent = srcName
        ? `${verb} ${cardClipboard.totalCount} 张卡片（来自 ${srcName}）`
        : `${verb} ${cardClipboard.totalCount} 张卡片`;
    }
  }

  function clearCardClipboard() {
    cardClipboard = null;
    syncCardClipboardUI();
  }

  function setCardClipboard({ mode, itemIds = [], noteIds = [], tableIds = [] }) {
    const proj = workspace.project;
    if (!proj) return false;
    const totalCount = itemIds.length + noteIds.length + tableIds.length;
    if (totalCount === 0) return false;
    cardClipboard = {
      mode: mode === 'cut' ? 'cut' : 'copy',
      sourceProjectId: proj.id,
      sourceProjectDir: proj.dir || '',
      sourceProjectName: proj.name || '',
      itemIds: [...itemIds],
      noteIds: [...noteIds],
      tableIds: [...tableIds],
      totalCount,
    };
    syncCardClipboardUI();
    if (cardClipboard.mode === 'cut') {
      showToast(`已剪切 ${totalCount} 张卡片，切换项目后按 Ctrl+V 迁移`);
    } else {
      showToast(`已复制 ${totalCount} 张卡片，切换项目后按 Ctrl+V 粘贴`);
    }
    return true;
  }

  function copyBoardSelection(mode = 'copy') {
    if (!board || board.selected.size === 0) return false;
    const itemIds = [];
    const noteIds = [];
    const tableIds = [];
    const items = (workspace.project && workspace.project.items) || [];
    const notes = (workspace.project && workspace.project.notes) || [];
    const tables = (workspace.project && workspace.project.tables) || [];
    for (const it of items) {
      if (board.selected.has(`item:${it.id}`)) itemIds.push(it.id);
    }
    for (const n of notes) {
      if (board.selected.has(`note:${n.id}`)) noteIds.push(n.id);
    }
    for (const t of tables) {
      if (board.selected.has(`table:${t.id}`)) tableIds.push(t.id);
    }
    return setCardClipboard({ mode, itemIds, noteIds, tableIds });
  }

  function copySlideSelection(mode = 'copy', explicitIds = null) {
    flushPendingDocSave();
    const ids = explicitIds && explicitIds.length > 0 ? explicitIds : getSelectedSlideIds();
    if (ids.length === 0) return false;
    return setCardClipboard({ mode, itemIds: ids });
  }

  async function pasteCardClipboard({ dropPos = null, afterItemID = '' } = {}) {
    if (!cardClipboard || cardClipboard.totalCount <= 0) return false;
    const clip = cardClipboard;
    flushPendingDocSave();
    pushBoardUndoSnapshot();
    setAutoSaveStatus('saving');
    try {
      const payload = {
        sourceProjectId: clip.sourceProjectId,
        sourceProjectDir: clip.sourceProjectDir,
        itemIds: clip.itemIds,
        noteIds: clip.noteIds,
        tableIds: clip.tableIds,
        mode: clip.mode,
      };
      if (dropPos) payload.dropPos = { x: Math.round(dropPos.x), y: Math.round(dropPos.y) };
      if (afterItemID) payload.afterItemId = afterItemID;

      const res = await api('/api/board/transfer', payload);
      const tr = res.transfer || {};
      const addedItems = tr.addedItemIds || [];
      const addedNotes = tr.addedNoteIds || [];
      const addedTables = tr.addedTableIds || [];

      if (clip.mode === 'cut') {
        cardClipboard = null;
      }

      await applyWorkspace(res, true);
      setAutoSaveStatus('saved');

      if (viewMode === 'board' && board) {
        const keys = [
          ...addedItems.map(id => `item:${id}`),
          ...addedNotes.map(id => `note:${id}`),
          ...addedTables.map(id => `table:${id}`),
        ];
        if (keys.length > 0 && typeof board.selectKeys === 'function') {
          board.selectKeys(keys);
        }
      } else if (viewMode === 'focus' && addedItems.length > 0) {
        slideSelectedIds = new Set(addedItems);
        slideSelectionAnchorId = addedItems[0];
        await enterFocusMode(addedItems[0]);
      }

      syncCardClipboardUI();
      const n = tr.count || (addedItems.length + addedNotes.length + addedTables.length);
      showToast(tr.moved ? `已移动 ${n} 张卡片到当前项目` : `已粘贴 ${n} 张卡片到当前项目`);
      return true;
    } catch (err) {
      setAutoSaveStatus('saved');
      showToast('粘贴卡片失败：' + err.message);
      return false;
    }
  }

  async function deleteSlideItems(itemIds) {
    const ids = Array.from(new Set(itemIds || [])).filter(Boolean);
    if (ids.length === 0) return;
    if (ids.length === 1) {
      await deleteSlideItem(ids[0]);
      return;
    }
    const items = (workspace.project && workspace.project.items) || [];
    const removeSet = new Set(ids);
    const remaining = items.filter(it => !removeSet.has(it.id));
    const wasActiveRemoved = activeItemId && removeSet.has(activeItemId);
    const fallbackItem = remaining[0] || null;

    if (saveDocTimer) {
      clearTimeout(saveDocTimer);
      saveDocTimer = null;
    }
    pushBoardUndoSnapshot();
    setAutoSaveStatus('saving');
    try {
      let fresh = null;
      for (const id of ids) {
        fresh = await api('/api/items/delete', { itemId: id });
      }
      slideSelectedIds.clear();
      slideSelectionAnchorId = null;
      if (wasActiveRemoved) activeItemId = fallbackItem ? fallbackItem.id : null;
      if (fresh) await applyWorkspace(fresh, true);
      setAutoSaveStatus('saved');
      if (viewMode === 'focus') {
        if (wasActiveRemoved) {
          if (fallbackItem) await enterFocusMode(fallbackItem.id);
          else enterBoardMode();
        } else {
          renderFilmstrip();
          updateStatusBar();
        }
      }
      showToast(`已删除 ${ids.length} 张图卡（画布按 Ctrl+Z 可恢复）`);
    } catch (err) {
      setAutoSaveStatus('saved');
      showToast('删除失败：' + err.message);
    }
  }

  async function reorderProjectSlides(fromId, targetId, insertAfter) {
    const items = (workspace.project && workspace.project.items) || [];
    const fromIdx = items.findIndex(x => x.id === fromId);
    const toIdxRaw = items.findIndex(x => x.id === targetId);
    if (fromIdx < 0 || toIdxRaw < 0 || fromIdx === toIdxRaw) return;
    const [moved] = items.splice(fromIdx, 1);
    let destIdx = items.findIndex(x => x.id === targetId);
    if (insertAfter) destIdx += 1;
    items.splice(destIdx, 0, moved);
    renderFilmstrip();
    if (board) board.render();
    setAutoSaveStatus('saving');
    try {
      const res = await api('/api/items/reorder', { itemIds: items.map(x => x.id) });
      if (res && res.project) workspace.project = res.project;
      setAutoSaveStatus('saved');
      showToast('已调整画面顺序');
    } catch (err) {
      showToast('调整顺序失败：' + err.message);
    }
  }

  async function deleteSlideItem(itemId) {
    const items = (workspace.project && workspace.project.items) || [];
    const idx = items.findIndex(x => x.id === itemId);
    if (idx < 0) return;
    const victim = items[idx];
    const wasActive = itemId === activeItemId;
    const fallbackItem = items[idx + 1] || items[idx - 1] || null;

    if (wasActive && saveDocTimer) {
      clearTimeout(saveDocTimer);
      saveDocTimer = null;
    } else if (!wasActive) {
      flushPendingDocSave();
    }

    pushBoardUndoSnapshot();
    setAutoSaveStatus('saving');
    try {
      const fresh = await api('/api/items/delete', { itemId });
      if (wasActive) activeItemId = fallbackItem ? fallbackItem.id : null;
      await applyWorkspace(fresh, true);
      setAutoSaveStatus('saved');
      if (viewMode === 'focus') {
        if (wasActive) {
          if (fallbackItem) {
            await enterFocusMode(fallbackItem.id);
          } else {
            enterBoardMode();
          }
        } else {
          renderFilmstrip();
          updateStatusBar();
        }
      }
      showToast(`已删除「${victim.title || '未命名'}」（画布按 Ctrl+Z 可恢复）`);
    } catch (err) {
      setAutoSaveStatus('saved');
      showToast('删除失败：' + err.message);
    }
  }

  const gifThumbPosterCache = new Map();
  function applyStaticGIFThumb(imgEl, item, srcUrl) {
    const cacheKey = `${item.id}:${item.updatedAt || '1'}`;
    const cached = gifThumbPosterCache.get(cacheKey);
    if (cached) {
      imgEl.src = cached;
      return;
    }
    const loader = new Image();
    loader.crossOrigin = 'anonymous';
    loader.onload = () => {
      try {
        const nw = loader.naturalWidth || 1;
        const nh = loader.naturalHeight || 1;
        const scale = Math.min(1, 360 / Math.max(nw, nh));
        const cw = Math.max(1, Math.round(nw * scale));
        const ch = Math.max(1, Math.round(nh * scale));
        const c = document.createElement('canvas');
        c.width = cw;
        c.height = ch;
        c.getContext('2d').drawImage(loader, 0, 0, cw, ch);
        const poster = c.toDataURL('image/png');
        gifThumbPosterCache.set(cacheKey, poster);
        if (gifThumbPosterCache.size > 120) {
          const oldest = gifThumbPosterCache.keys().next().value;
          gifThumbPosterCache.delete(oldest);
        }
        imgEl.src = poster;
      } catch {
        imgEl.src = srcUrl;
      }
    };
    loader.src = srcUrl;
  }

  function renderFilmstrip() {
    const list = $('slide-list');
    const countEl = $('slide-rail-count');
    if (!list) return;
    const items = (workspace.project && workspace.project.items) || [];
    if (countEl) countEl.textContent = String(items.length);

    const curProjId = workspace.project && workspace.project.id;
    const cutItemSet = (cardClipboard && cardClipboard.mode === 'cut' && cardClipboard.sourceProjectId === curProjId)
      ? new Set(cardClipboard.itemIds || [])
      : null;
    const showMulti = slideSelectedIds.size >= 2;

    list.innerHTML = '';
    items.forEach((it, idx) => {
      const isCur = it.id === activeItemId;
      const isMultiSel = showMulti && slideSelectedIds.has(it.id);
      const isCut = Boolean(cutItemSet && cutItemSet.has(it.id));
      const num = String(idx + 1).padStart(2, '0');
      const cnt = (it.doc && it.doc.annotations && it.doc.annotations.length) || 0;

      const card = document.createElement('div');
      card.className = 'slide-card'
        + (isCur ? ' active' : '')
        + (isMultiSel ? ' multi-selected' : '')
        + (isCut ? ' is-cut' : '');
      card.dataset.itemId = it.id;
      card.tabIndex = 0;
      card.title = `${num} · ${it.title || '未命名'}${cnt ? `（${cnt} 处标注）` : ''}（Ctrl/Shift 可多选 · 上下拖拽排序 · 拖出窗口可直拖到外部应用）`;

      const numEl = document.createElement('div');
      numEl.className = 'slide-num';
      numEl.textContent = num;

      const body = document.createElement('div');
      body.className = 'slide-body';

      const thumbBox = document.createElement('div');
      thumbBox.className = 'slide-thumb-box';

      const checkEl = document.createElement('span');
      checkEl.className = 'slide-check';
      checkEl.textContent = '✓';
      thumbBox.appendChild(checkEl);

      const img = document.createElement('img');
      img.className = 'slide-thumb-img';
      img.draggable = false;
      img.loading = 'lazy';
      img.alt = it.title || num;
      const rawThumbSrc = `/api/items/${encodeURIComponent(it.id)}/asset?v=${encodeURIComponent(it.updatedAt || '1')}`;
      if (isGIFItem(it)) {
        applyStaticGIFThumb(img, it, rawThumbSrc);
      } else {
        img.src = rawThumbSrc;
      }
      thumbBox.appendChild(img);

      if (isGIFItem(it)) {
        const gbadge = document.createElement('span');
        gbadge.className = 'slide-gif-badge';
        gbadge.textContent = 'GIF';
        thumbBox.appendChild(gbadge);
      }

      if (cnt > 0) {
        const badge = document.createElement('span');
        badge.className = 'slide-ann-badge';
        badge.textContent = `${cnt} 标注`;
        thumbBox.appendChild(badge);
      }

      const titleRow = document.createElement('div');
      titleRow.className = 'slide-title-row';

      const titleEl = document.createElement('div');
      titleEl.className = 'slide-title';
      titleEl.textContent = it.title || `画面 ${num}`;
      titleEl.title = '双击或点击右侧铅笔图标重命名';

      const startInlineRename = (e) => {
        if (e) e.stopPropagation();
        if (titleRow.querySelector('.slide-title-input')) return;
        const inp = document.createElement('input');
        inp.className = 'slide-title-input';
        inp.value = it.title || '';
        inp.placeholder = `画面 ${num}`;
        let done = false;
        const finish = async (save) => {
          if (done) return;
          done = true;
          const next = inp.value.trim();
          if (save && next && next !== it.title) {
            it.title = next;
            if (it.doc && it.doc.canvas) it.doc.canvas.title = next;
            setAutoSaveStatus('saving');
            try {
              await api('/api/items/update-meta', { itemId: it.id, title: next });
              if (it.id === activeItemId && editor && editor.doc) {
                editor.doc.canvas.title = next;
                const pit = $('prop-item-title');
                if (pit) pit.value = next;
                updateStatusBar();
              }
              setAutoSaveStatus('saved');
              showToast('已重命名为：' + next);
            } catch (err) {
              showToast('重命名失败：' + err.message);
            }
          }
          renderFilmstrip();
        };
        inp.addEventListener('click', (ev) => ev.stopPropagation());
        inp.addEventListener('keydown', (ev) => {
          ev.stopPropagation();
          if (ev.key === 'Enter') { ev.preventDefault(); finish(true); }
          else if (ev.key === 'Escape') { ev.preventDefault(); finish(false); }
        });
        inp.addEventListener('blur', () => finish(true));
        titleRow.innerHTML = '';
        titleRow.appendChild(inp);
        inp.focus();
        inp.select();
      };

      titleEl.addEventListener('dblclick', startInlineRename);

      const renameBtn = document.createElement('button');
      renameBtn.type = 'button';
      renameBtn.className = 'slide-rename-btn';
      renameBtn.title = '重命名此图片';
      renameBtn.innerHTML = '<svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"><path d="M12 20h9"/><path d="M16.5 3.5a2.12 2.12 0 0 1 3 3L7 19l-4 1 1-4Z"/></svg>';
      renameBtn.addEventListener('click', startInlineRename);

      titleRow.append(titleEl, renameBtn);
      body.append(thumbBox, titleRow);
      card.append(numEl, body);

      // Pointer-based drag: reorder inside slide rail, or drag outside window to hand off
      // directly to native OS file drag-and-drop (CF_HDROP) into external apps like handraw-client.
      let suppressSlideClick = false;
      card.addEventListener('pointerdown', (ev) => {
        if (ev.button !== 0) return;
        if (ev.target && (ev.target.closest('.slide-title-input') || ev.target.closest('.slide-rename-btn'))) return;
        const startX = ev.clientX;
        const startY = ev.clientY;
        const pid = ev.pointerId;
        let moved = false;
        let captured = false;
        let handedOff = false;
        let dropTargetId = null;
        let dropAfter = false;

        const clearIndicators = () => {
          list.querySelectorAll('.slide-card').forEach(el => {
            el.classList.remove('dragging', 'drag-over-before', 'drag-over-after');
          });
        };
        const cleanup = () => {
          window.removeEventListener('pointermove', onMove);
          window.removeEventListener('pointerup', onEnd);
          window.removeEventListener('pointercancel', onEnd);
          if (captured) {
            captured = false;
            try { card.releasePointerCapture(pid); } catch {}
          }
          clearIndicators();
          dragSlideId = null;
        };

        const onMove = (mv) => {
          if (handedOff) return;
          if (!moved) {
            if (Math.hypot(mv.clientX - startX, mv.clientY - startY) <= 5) return;
            moved = true;
            dragSlideId = it.id;
            card.classList.add('dragging');
            try { card.setPointerCapture(pid); captured = true; } catch {}
          }
          const outsideWindow = mv.clientX < 0 || mv.clientY < 0
            || mv.clientX > window.innerWidth || mv.clientY > window.innerHeight;
          if (outsideWindow) {
            handedOff = true;
            suppressSlideClick = true;
            setTimeout(() => { suppressSlideClick = false; }, 120);
            cleanup();
            const allItems = (workspace.project && workspace.project.items) || [];
            const dragIds = (slideSelectedIds.has(it.id) && slideSelectedIds.size > 1)
              ? allItems.filter(x => slideSelectedIds.has(x.id)).map(x => x.id)
              : [it.id];
            startExternalDragForItems(dragIds);
            return;
          }

          clearIndicators();
          card.classList.add('dragging');
          dropTargetId = null;
          const cards = Array.from(list.querySelectorAll('.slide-card'));
          for (const other of cards) {
            if (other === card) continue;
            const rect = other.getBoundingClientRect();
            if (mv.clientX >= rect.left - 12 && mv.clientX <= rect.right + 12 && mv.clientY >= rect.top && mv.clientY <= rect.bottom) {
              dropTargetId = other.dataset.itemId;
              dropAfter = mv.clientY >= rect.top + rect.height / 2;
              other.classList.toggle('drag-over-before', !dropAfter);
              other.classList.toggle('drag-over-after', dropAfter);
              break;
            }
          }
        };

        const onEnd = (up) => {
          const shouldReorder = moved && !handedOff && up.type === 'pointerup' && dropTargetId && dropTargetId !== it.id;
          const targetId = dropTargetId;
          const after = dropAfter;
          if (moved) {
            suppressSlideClick = true;
            setTimeout(() => { suppressSlideClick = false; }, 120);
          }
          cleanup();
          if (shouldReorder) {
            reorderProjectSlides(it.id, targetId, after);
          }
        };

        window.addEventListener('pointermove', onMove);
        window.addEventListener('pointerup', onEnd);
        window.addEventListener('pointercancel', onEnd);
      });

      card.addEventListener('focus', () => { slideRailFocused = true; });
      card.onclick = (ev) => {
        if (suppressSlideClick) { suppressSlideClick = false; return; }
        if (ev.target.closest('.slide-title-input') || ev.target.closest('.slide-rename-btn')) return;
        slideRailFocused = true;
        const mod = ev.ctrlKey || ev.metaKey;
        if (ev.shiftKey) {
          ev.preventDefault();
          const anchor = slideSelectionAnchorId || activeItemId || it.id;
          const aIdx = items.findIndex(x => x.id === anchor);
          const bIdx = idx;
          if (aIdx >= 0) {
            const lo = Math.min(aIdx, bIdx);
            const hi = Math.max(aIdx, bIdx);
            if (!mod) slideSelectedIds.clear();
            for (let k = lo; k <= hi; k++) slideSelectedIds.add(items[k].id);
          } else {
            slideSelectedIds.add(it.id);
          }
          syncSlideSelectionUI();
          card.focus({ preventScroll: true });
          return;
        }
        if (mod) {
          ev.preventDefault();
          if (slideSelectedIds.size === 0 && activeItemId) {
            slideSelectedIds.add(activeItemId);
          }
          if (slideSelectedIds.has(it.id)) {
            if (slideSelectedIds.size > 1) slideSelectedIds.delete(it.id);
          } else {
            slideSelectedIds.add(it.id);
          }
          slideSelectionAnchorId = it.id;
          syncSlideSelectionUI();
          card.focus({ preventScroll: true });
          return;
        }
        slideSelectedIds = new Set([it.id]);
        slideSelectionAnchorId = it.id;
        syncSlideSelectionUI();
        if (it.id !== activeItemId) {
          flushPendingDocSave();
          enterFocusMode(it.id);
        } else {
          card.focus({ preventScroll: true });
        }
      };
      card.addEventListener('contextmenu', (ev) => {
        if (ev.target.closest('.slide-title-input')) return;
        ev.preventDefault();
        ev.stopPropagation();
        slideRailFocused = true;
        if (!slideSelectedIds.has(it.id)) {
          slideSelectedIds = new Set([it.id]);
          slideSelectionAnchorId = it.id;
          syncSlideSelectionUI();
        }
        const selIds = getSelectedSlideIds();
        const isMulti = selIds.length > 1;
        const menu = [];
        if (isMulti) {
          const selItems = selIds
            .map(id => (workspace.project && workspace.project.items || []).find(x => x.id === id))
            .filter(Boolean);
          menu.push(
            { section: `已选 ${selIds.length} 张图卡` },
            ...(selItems.length >= 2 ? [{
              icon: 'grid',
              label: `拼图（横拼 / 竖拼 / 宫格，${selItems.length} 张）…`,
              action: () => openCollageModal(selItems, { source: 'slide', afterItemID: selIds[selIds.length - 1] }),
            }] : []),
            { icon: 'copy', label: `复制所选卡片 (${selIds.length} 张)`, shortcut: 'Ctrl+C', action: () => copySlideSelection('copy', selIds) },
            { icon: 'cut', label: `剪切所选卡片 (${selIds.length} 张)`, shortcut: 'Ctrl+X', action: () => copySlideSelection('cut', selIds) },
          );
          if (cardClipboard && cardClipboard.totalCount > 0) {
            menu.push({
              icon: 'paste',
              label: `在此后粘贴卡片 (${cardClipboard.totalCount} 项)`,
              shortcut: 'Ctrl+V',
              action: () => pasteCardClipboard({ afterItemID: it.id }),
            });
          }
          menu.push({
            icon: 'img',
            label: '粘贴剪贴板图片为独立页面',
            shortcut: 'Ctrl+Shift+V',
            action: () => pasteClipboardAsNewItem({ afterItemID: it.id, enterFocus: viewMode === 'focus' }),
          });
          menu.push(
            { divider: true },
            { icon: 'trash', label: `删除所选 ${selIds.length} 张图卡`, danger: true, action: () => deleteSlideItems(selIds) },
          );
        } else {
          menu.push(
            { icon: 'edit', label: '重命名画面', action: () => startInlineRename() },
            ...(isGIFItem(it) ? [{
              icon: 'cut',
              label: '剪辑与分段标注',
              action: () => {
                flushPendingDocSave();
                enterFocusMode(it.id, { openTimeline: true });
              },
            }] : []),
            { icon: 'copy', label: '复制卡片（可跨项目粘贴）', shortcut: 'Ctrl+C', action: () => copySlideSelection('copy', [it.id]) },
            { icon: 'cut', label: '剪切卡片（跨项目迁移）', shortcut: 'Ctrl+X', action: () => copySlideSelection('cut', [it.id]) },
          );
          if (cardClipboard && cardClipboard.totalCount > 0) {
            menu.push({
              icon: 'paste',
              label: `在此后粘贴卡片 (${cardClipboard.totalCount} 项)`,
              shortcut: 'Ctrl+V',
              action: () => pasteCardClipboard({ afterItemID: it.id }),
            });
          }
          menu.push({
            icon: 'img',
            label: '粘贴剪贴板图片为独立页面',
            shortcut: 'Ctrl+Shift+V',
            action: () => pasteClipboardAsNewItem({ afterItemID: it.id, enterFocus: viewMode === 'focus' }),
          });
          menu.push(
            { divider: true },
            {
              icon: 'copy',
              label: isGIFItem(it) ? '复制动态 GIF 到剪贴板' : '复制图片到剪贴板',
              action: () => (it.id === activeItemId ? copyPNG() : copyBoardItem(it)),
            },
            {
              icon: 'export',
              label: isGIFItem(it) ? '导出 GIF' : '导出 PNG',
              action: () => (it.id === activeItemId ? exportCurrentItem(false) : exportBoardItem(it)),
            },
            ...(isGIFItem(it) ? [{
              icon: 'play',
              label: '导出 MP4 视频',
              action: () => (it.id === activeItemId ? exportCurrentItemAsMP4(false) : exportBoardItemAsMP4(it)),
            }] : []),
            {
              icon: 'play',
              label: '从此页 PPT 放映',
              action: async () => {
                if (it.id !== activeItemId) {
                  flushPendingDocSave();
                  await enterFocusMode(it.id);
                }
                openPPTPlayer(true);
              },
            },
            { divider: true },
            { icon: 'trash', label: '删除此图片', danger: true, action: () => deleteSlideItem(it.id) },
          );
        }
        openContextMenu(ev.clientX, ev.clientY, menu);
      });
      list.appendChild(card);

      if (isCur) {
        requestAnimationFrame(() => {
          card.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
          if (slideRailFocused && !card.querySelector('.slide-title-input')) {
            card.focus({ preventScroll: true });
          }
        });
      }
    });
    syncSlideSelectionUI();
  }

  // =========================================================
  // Fullscreen PPT Presentation Player (v0.9.0)
  // =========================================================
  const pptState = {
    open: false,
    index: 0,
    fullscreen: false,
    laser: false,
    strip: false,
    blackout: false,
    hudTimer: null,
    wheelCooldown: 0,
    imgCache: new Map(),
    renderSeq: 0,
  };

  function getPPTImage(item) {
    const key = `${item.id}:${item.updatedAt || '1'}`;
    if (pptState.imgCache.has(key)) return Promise.resolve(pptState.imgCache.get(key));
    return new Promise((resolve, reject) => {
      const img = new Image();
      img.onload = () => {
        pptState.imgCache.set(key, img);
        resolve(img);
      };
      img.onerror = () => reject(new Error('加载图片失败'));
      img.src = `/api/items/${encodeURIComponent(item.id)}/asset?v=${encodeURIComponent(item.updatedAt || '1')}`;
    });
  }

  function showPPTHud() {
    const ov = $('ppt-overlay');
    if (!ov || !pptState.open) return;
    ov.classList.add('hud-visible');
    if (pptState.hudTimer) clearTimeout(pptState.hudTimer);
    if (!pptState.strip) {
      pptState.hudTimer = setTimeout(() => {
        if (pptState.open && !pptState.strip) ov.classList.remove('hud-visible');
      }, 2600);
    }
  }

  async function setPPTFullscreen(want) {
    pptState.fullscreen = !!want;
    const btn = $('ppt-btn-fullscreen');
    if (btn) {
      btn.textContent = pptState.fullscreen ? '退出全屏' : '全屏';
      btn.classList.toggle('active', pptState.fullscreen);
    }
    // 1. Desktop Wails native monitor fullscreen (also hides floating orb while presenting)
    api('/api/host/action', { action: 'set-fullscreen', fullscreen: pptState.fullscreen }).catch(() => {});
    // 2. Standard browser Fullscreen API fallback for web mode
    try {
      const ov = $('ppt-overlay');
      if (pptState.fullscreen) {
        if (!document.fullscreenElement && ov && ov.requestFullscreen) {
          await ov.requestFullscreen().catch(() => {});
        }
      } else {
        if (document.fullscreenElement && document.exitFullscreen) {
          await document.exitFullscreen().catch(() => {});
        }
      }
    } catch {}
    setTimeout(() => { if (pptState.open) renderPPTSlide(false); }, 160);
  }

  function renderPPTStrip() {
    const strip = $('ppt-strip');
    if (!strip) return;
    const items = (workspace.project && workspace.project.items) || [];
    strip.innerHTML = '';
    items.forEach((it, i) => {
      const el = document.createElement('div');
      el.className = 'ppt-strip-item' + (i === pptState.index ? ' active' : '');
      const num = String(i + 1).padStart(2, '0');
      el.innerHTML = `<img src="/api/items/${encodeURIComponent(it.id)}/asset?v=${encodeURIComponent(it.updatedAt || '1')}" alt="${num}"><div class="ppt-strip-cap">${num} · ${(it.title || '未命名').replace(/</g, '&lt;')}</div>`;
      el.onclick = (ev) => {
        ev.stopPropagation();
        pptGoTo(i);
      };
      strip.appendChild(el);
    });
  }

  async function renderPPTSlide(animate = true) {
    const items = (workspace.project && workspace.project.items) || [];
    if (!pptState.open || items.length === 0) return;
    if (pptState.index < 0) pptState.index = 0;
    if (pptState.index >= items.length) pptState.index = items.length - 1;

    const item = items[pptState.index];
    const seq = ++pptState.renderSeq;
    const num = String(pptState.index + 1).padStart(2, '0');
    const total = String(items.length).padStart(2, '0');
    $('ppt-counter').textContent = `${num} / ${total}`;
    $('ppt-title').textContent = item.title || `画面 ${num}`;
    $('ppt-progress-fill').style.width = `${((pptState.index + 1) / items.length) * 100}%`;
    $('ppt-edge-prev').disabled = pptState.index === 0;
    $('ppt-edge-next').disabled = pptState.index === items.length - 1;

    if (pptState.strip) renderPPTStrip();

    const canvas = $('ppt-canvas');
    if (animate) canvas.classList.add('ppt-transition');

    try {
      await ensureFonts();
      const img = await getPPTImage(item);
      if (seq !== pptState.renderSeq || !pptState.open) return;

      const doc = (item.id === activeItemId && editor && editor.doc)
        ? editor.doc
        : (item.doc || { version: 1, canvas: { width: img.naturalWidth, height: img.naturalHeight, frame: 'none' }, annotations: [] });

      const dpr = Math.min(2, window.devicePixelRatio || 1);
      const gifMode = isGIFItem(item);
      const lay = window.HandrawRenderer.renderDocument(canvas, img, doc, dpr, { skipBg: gifMode });

      const stage = $('ppt-stage');
      const availW = Math.max(240, stage.clientWidth - 128);
      const availH = Math.max(180, stage.clientHeight - 76);
      const docW = parseFloat(canvas.style.width) || (canvas.width / dpr) || img.naturalWidth;
      const docH = parseFloat(canvas.style.height) || (canvas.height / dpr) || img.naturalHeight;
      const scale = Math.min(availW / docW, availH / docH);
      const dispW = Math.max(120, Math.round(docW * scale));
      const dispH = Math.max(80, Math.round(docH * scale));
      canvas.style.width = dispW + 'px';
      canvas.style.height = dispH + 'px';

      const pptGif = $('ppt-gif-bg');
      if (pptGif) {
        if (gifMode) {
          pptGif.src = `/api/items/${encodeURIComponent(item.id)}/asset?v=${encodeURIComponent(item.updatedAt || '1')}`;
          pptGif.style.left = Math.round((lay.offsetX || 0) * scale) + 'px';
          pptGif.style.top = Math.round((lay.offsetY || 0) * scale) + 'px';
          pptGif.style.width = Math.round(((doc.canvas && doc.canvas.width) || img.naturalWidth) * scale) + 'px';
          pptGif.style.height = Math.round(((doc.canvas && doc.canvas.height) || img.naturalHeight) * scale) + 'px';
          pptGif.style.display = 'block';
        } else {
          pptGif.style.display = 'none';
          pptGif.removeAttribute('src');
        }
      }

      requestAnimationFrame(() => canvas.classList.remove('ppt-transition'));

      // Preload neighbors for instant flipping
      if (pptState.index + 1 < items.length) getPPTImage(items[pptState.index + 1]).catch(() => {});
      if (pptState.index - 1 >= 0) getPPTImage(items[pptState.index - 1]).catch(() => {});
    } catch (err) {
      canvas.classList.remove('ppt-transition');
      showToast('渲染幻灯片失败：' + err.message);
    }
  }

  function pptGoTo(idx) {
    const items = (workspace.project && workspace.project.items) || [];
    if (!items.length) return;
    const clamped = Math.max(0, Math.min(items.length - 1, idx));
    if (clamped === pptState.index && !pptState.blackout) return;
    pptState.index = clamped;
    if (pptState.blackout) togglePPTBlackout(false);
    renderPPTSlide(true);
    showPPTHud();
  }

  function pptStep(delta) {
    const items = (workspace.project && workspace.project.items) || [];
    if (!items.length) return;
    const next = pptState.index + delta;
    if (next < 0) { showToast('已经是第 1 页'); return; }
    if (next >= items.length) { showToast('已到最后一页，按 Esc 退出放映'); return; }
    pptGoTo(next);
  }

  function togglePPTLaser(force) {
    pptState.laser = typeof force === 'boolean' ? force : !pptState.laser;
    $('ppt-overlay').classList.toggle('ppt-laser-on', pptState.laser);
    $('ppt-laser').style.display = pptState.laser ? 'block' : 'none';
    $('ppt-btn-laser').classList.toggle('active', pptState.laser);
  }

  function togglePPTStrip(force) {
    pptState.strip = typeof force === 'boolean' ? force : !pptState.strip;
    $('ppt-strip').style.display = pptState.strip ? 'flex' : 'none';
    $('ppt-btn-strip').classList.toggle('active', pptState.strip);
    if (pptState.strip) renderPPTStrip();
    showPPTHud();
  }

  function togglePPTBlackout(force) {
    pptState.blackout = typeof force === 'boolean' ? force : !pptState.blackout;
    $('ppt-blackout').style.display = pptState.blackout ? 'flex' : 'none';
    $('ppt-btn-blackout').classList.toggle('active', pptState.blackout);
  }

  function openPPTPlayer(startFromCurrent = true) {
    const items = (workspace.project && workspace.project.items) || [];
    if (!items.length) {
      showToast('当前项目还没有图片，先截图或导入图片吧');
      return;
    }
    flushPendingDocSave();
    let startIdx = 0;
    if (startFromCurrent && activeItemId) {
      const found = items.findIndex(it => it.id === activeItemId);
      if (found >= 0) startIdx = found;
    }
    pptState.open = true;
    pptState.index = startIdx;
    pptState.imgCache.clear();
    togglePPTLaser(false);
    togglePPTStrip(false);
    togglePPTBlackout(false);

    const ov = $('ppt-overlay');
    ov.style.display = 'flex';
    ov.focus();
    showPPTHud();
    renderPPTSlide(false);
    setPPTFullscreen(true);
  }

  function closePPTPlayer() {
    if (!pptState.open) return;
    pptState.open = false;
    if (pptState.hudTimer) { clearTimeout(pptState.hudTimer); pptState.hudTimer = null; }
    togglePPTLaser(false);
    togglePPTStrip(false);
    togglePPTBlackout(false);
    $('ppt-overlay').style.display = 'none';
    setPPTFullscreen(false);
    // Sync focus editor to the last viewed slide if in focus mode
    const items = (workspace.project && workspace.project.items) || [];
    const cur = items[pptState.index];
    if (viewMode === 'focus' && cur && cur.id !== activeItemId) {
      enterFocusMode(cur.id);
    }
  }

  function stepFocusSlide(delta) {
    const items = (workspace.project && workspace.project.items) || [];
    if (items.length < 2) return;
    const curIdx = items.findIndex(it => it.id === activeItemId);
    if (curIdx < 0) return;
    const nextIdx = (curIdx + delta + items.length) % items.length;
    flushPendingDocSave();
    enterFocusMode(items[nextIdx].id);
  }

  function updateBoardEmptyVisibility() {
    const items = (workspace.project && workspace.project.items) || [];
    const notes = (workspace.project && workspace.project.notes) || [];
    const tables = (workspace.project && workspace.project.tables) || [];
    const sections = (workspace.project && workspace.project.sections) || [];
    $('board-empty').style.display = (items.length === 0 && notes.length === 0 && tables.length === 0 && sections.length === 0) ? 'flex' : 'none';
  }

  let uiStateTimer = null;
  let uiStatePending = {};
  let uiRestoring = false;
  let appVersion = '1.1.11';

  function syncBrandVersion() {
    const verTag = appVersion ? `v${String(appVersion).replace(/^v/, '')}` : '';
    const bv = $('brand-ver');
    if (bv && verTag) bv.textContent = verTag;
    const baseName = window.I18N ? window.I18N.tr('手绘图注') : '手绘图注';
    document.title = verTag ? `${baseName} ${verTag}` : baseName;
  }

  function scheduleUIStateSave(patch) {
    if (uiRestoring) return;
    Object.assign(uiStatePending, patch);
    if (!workspace.uiState) workspace.uiState = {};
    Object.assign(workspace.uiState, patch);
    clearTimeout(uiStateTimer);
    uiStateTimer = setTimeout(() => {
      const payload = { ...uiStatePending };
      uiStatePending = {};
      api('/api/ui/state', payload).catch(() => {});
    }, 180);
  }

  async function applyWorkspace(data, preserveBoardViewport = false) {
    const prevProjId = workspace.project && workspace.project.id;
    const rawVer = (data.version || (data.update && data.update.currentVersion) || '').replace(/^v/, '');
    if (rawVer) appVersion = rawVer;
    workspace = {
      project: data.project || workspace.project,
      projects: data.projects || workspace.projects,
      hotkeys: data.hotkeys || workspace.hotkeys,
      aiConfig: data.aiConfig || workspace.aiConfig,
      orbVisible: data.orbVisible !== undefined ? data.orbVisible : workspace.orbVisible,
      uiState: data.uiState || workspace.uiState || {},
      defaultProjectsRoot: data.defaultProjectsRoot || workspace.defaultProjectsRoot || '',
    };
    if (workspace.project && workspace.project.id !== prevProjId) {
      lastExportedPath = '';
    }
    syncBrandVersion();
    renderProjectHeader();
    updateBoardEmptyVisibility();
    board.setProject(workspace.project, preserveBoardViewport);

    const items = (workspace.project && workspace.project.items) || [];
    if (data.initialFocus && items.some(i => i.id === data.initialFocus)) {
      await enterFocusMode(data.initialFocus);
      return;
    }

    if (viewMode === 'focus') {
      if (!activeItemId || !items.some(i => i.id === activeItemId)) {
        if (items.length > 0) await enterFocusMode(items[0].id);
        else enterBoardMode();
      } else {
        renderFilmstrip();
        updateStatusBar();
      }
    } else {
      updateStatusBar();
    }
  }

  function enterBoardMode() {
    flushPendingDocSave();
    closeExportMenu();
    if (gifTimeline) gifTimeline.detach();
    if (editor) editor.setGIFMode(false);
    slideRailFocused = false;
    viewMode = 'board';
    $('mode-board').classList.add('active');
    $('mode-focus').classList.remove('active');
    $('export-all-split').style.display = 'inline-flex';
    $('focus-right-actions').style.display = 'none';
    $('board-viewport').style.display = 'block';
    $('focus-wrap').style.display = 'none';

    updateBoardEmptyVisibility();
    board.setProject(workspace.project, true);
    updateStatusBar();
    scheduleUIStateSave({ viewMode: 'board' });
  }

  async function enterFocusMode(itemId, { openTimeline = false } = {}) {
    const items = (workspace.project && workspace.project.items) || [];
    if (items.length === 0) {
      return createBlankPage({ afterItemId: '', enterFocus: true });
    }
    const target = items.find(i => i.id === itemId) || items[0];
    closeExportMenu();
    activeItemId = target.id;
    viewMode = 'focus';

    $('mode-board').classList.remove('active');
    $('mode-focus').classList.add('active');
    $('export-all-split').style.display = 'none';
    $('focus-right-actions').style.display = 'flex';
    $('board-viewport').style.display = 'none';
    $('focus-wrap').style.display = 'flex';

    await ensureFonts();
    const assetUrl = `/api/items/${encodeURIComponent(target.id)}/asset?t=${Date.now()}`;
    const img = await loadImage(assetUrl);
    const gifMode = isGIFItem(target);
    editor.setDocument(target.doc, img, true);
    editor.setGIFMode(gifMode, assetUrl);
    syncFocusMediaControls(gifMode, false);
    if (gifTimeline) {
      gifTimeline.attach(target, editor.doc, assetUrl, { autoOpen: Boolean(openTimeline) });
    }
    fitFocusZoom();
    syncCanvasInspector();
    renderFilmstrip();
    updateStatusBar();
    scheduleUIStateSave({ viewMode: 'focus', activeItemId: target.id });
  }

  function syncFocusMediaControls(isGIF) {
    const saveSpan = $('btn-save') && $('btn-save').querySelector('span');
    if (saveSpan) saveSpan.textContent = isGIF ? '导出 GIF' : '导出 PNG';
    const saveAsSpan = $('btn-save-as') && $('btn-save-as').querySelector('span');
    if (saveAsSpan) saveAsSpan.textContent = isGIF ? '另存为 GIF…' : '另存为 PNG…';
    const mp4Btn = $('btn-export-mp4');
    if (mp4Btn) mp4Btn.style.display = isGIF ? 'flex' : 'none';
  }

  async function createBlankPage(opts = {}) {
    const items = (workspace.project && workspace.project.items) || [];
    const prefix = (window.I18N && window.I18N.tr('空白页')) || '空白页';
    const blankCount = items.filter(it => it && it.doc && it.doc.source && it.doc.source.kind === 'blank').length + 1;
    const defaultTitle = `${prefix} ${String(blankCount).padStart(2, '0')}`;
    flushPendingDocSave();
    setAutoSaveStatus('saving');
    try {
      const payload = {
        title: (opts.title || '').trim() || defaultTitle,
        width: opts.width || 1280,
        height: opts.height || 800,
        bgColor: opts.bgColor || '#FFFDF9',
        afterItemId: opts.afterItemId !== undefined ? opts.afterItemId : (viewMode === 'focus' ? activeItemId : ''),
      };
      if (opts.dropPos) {
        payload.boardX = opts.dropPos.x;
        payload.boardY = opts.dropPos.y;
      }
      const fresh = await api('/api/items/blank', payload);
      setAutoSaveStatus('saved');
      await applyWorkspace(fresh, false);
      const addedId = fresh && fresh.addedItem && fresh.addedItem.id;
      if (opts.enterFocus !== false && addedId) {
        await enterFocusMode(addedId);
        const listEl = $('slide-list');
        if (listEl) {
          const cards = listEl.querySelectorAll('.slide-card');
          cards.forEach(c => {
            if (c.dataset && c.dataset.itemId === addedId) {
              c.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
            }
          });
        }
      } else if (viewMode === 'board') {
        updateBoardEmptyVisibility();
        board.setProject(workspace.project, true);
        if (addedId) board.setSelection([{ kind: 'item', id: addedId }]);
      }
      showToast(`已新建空白页「${(fresh && fresh.addedItem && fresh.addedItem.title) || payload.title}」`);
      return fresh && fresh.addedItem;
    } catch (err) {
      setAutoSaveStatus('saved');
      showToast('新建空白页失败：' + err.message);
      return null;
    }
  }

  function fitFocusZoom() {
    if (!editor || !editor.doc) return;
    const vp = $('viewport');
    const availW = Math.max(300, vp.clientWidth - 64);
    const availH = Math.max(300, vp.clientHeight - 128);
    const z = Math.min(1, availW / editor.layout.totalW, availH / editor.layout.totalH);
    editor.setZoom(Math.round(z * 100) / 100);
    updateStatusBar();
  }

  function scheduleDocSave(doc) {
    if (!activeItemId || !workspace.project) return;
    const item = getActiveItem();
    if (item) {
      item.doc = JSON.parse(JSON.stringify(doc));
      item.updatedAt = new Date().toISOString();
    }
    setAutoSaveStatus('saving');
    clearTimeout(saveDocTimer);
    saveDocTimer = setTimeout(() => flushPendingDocSave(), 280);
  }

  function flushPendingDocSave() {
    if (!saveDocTimer) return;
    clearTimeout(saveDocTimer);
    saveDocTimer = null;
    const item = getActiveItem();
    if (!item) return;
    api('/api/items/update-doc', { itemId: item.id, doc: item.doc })
      .then(() => setAutoSaveStatus('saved'))
      .catch(() => setAutoSaveStatus('saving', '自动保存重试中'));
  }

  function scheduleBoardViewportSave(bs) {
    if (!workspace.project) return;
    workspace.project.board = bs;
    clearTimeout(boardStateTimer);
    boardStateTimer = setTimeout(() => {
      api('/api/projects/board-state', bs).catch(() => {});
    }, 600);
  }

  // ==================== Board Undo / Redo History ====================
  const boardHistory = {
    projectId: '',
    undo: [],
    redo: [],
    applying: false,
  };

  function captureBoardSnapshot() {
    const p = workspace.project;
    if (!p) return null;
    return JSON.stringify({
      items: p.items || [],
      notes: p.notes || [],
      tables: p.tables || [],
      sections: p.sections || [],
    });
  }

  function updateBoardHistoryButtons() {
    const bu = $('btn-board-undo');
    const br = $('btn-board-redo');
    if (bu) bu.disabled = boardHistory.undo.length === 0;
    if (br) br.disabled = boardHistory.redo.length === 0;
  }

  function resetBoardHistory(projectId = '') {
    boardHistory.projectId = projectId;
    boardHistory.undo = [];
    boardHistory.redo = [];
    updateBoardHistoryButtons();
  }

  function pushBoardUndoSnapshot() {
    if (boardHistory.applying || !workspace.project) return;
    const pid = workspace.project.id || '';
    if (boardHistory.projectId && boardHistory.projectId !== pid) {
      resetBoardHistory(pid);
    }
    boardHistory.projectId = pid;
    const snap = captureBoardSnapshot();
    if (!snap) return;
    if (boardHistory.undo.length > 0 && boardHistory.undo[boardHistory.undo.length - 1] === snap) {
      return;
    }
    boardHistory.undo.push(snap);
    if (boardHistory.undo.length > 50) boardHistory.undo.shift();
    boardHistory.redo = [];
    updateBoardHistoryButtons();
  }

  async function applyBoardSnapshotString(snapStr, label) {
    if (!workspace.project || !snapStr) return;
    const parsed = JSON.parse(snapStr);
    boardHistory.applying = true;
    try {
      workspace.project.items = parsed.items || [];
      workspace.project.notes = parsed.notes || [];
      workspace.project.tables = parsed.tables || [];
      workspace.project.sections = parsed.sections || [];
      updateBoardEmptyVisibility();
      board.setProject(workspace.project, true);
      updateStatusBar();
      setAutoSaveStatus('saving');
      const fresh = await api('/api/projects/restore-snapshot', workspace.project);
      workspace.project = fresh.project || workspace.project;
      workspace.projects = fresh.projects || workspace.projects;
      board.setProject(workspace.project, true);
      updateStatusBar();
      setAutoSaveStatus('saved');
      showToast(label);
    } catch (err) {
      showToast('恢复历史记录失败：' + err.message);
    } finally {
      boardHistory.applying = false;
      updateBoardHistoryButtons();
    }
  }

  async function boardUndo() {
    if (boardHistory.applying || boardHistory.undo.length === 0) return;
    const cur = captureBoardSnapshot();
    const prev = boardHistory.undo.pop();
    if (cur) boardHistory.redo.push(cur);
    updateBoardHistoryButtons();
    await applyBoardSnapshotString(prev, '已撤销画布操作');
  }

  async function boardRedo() {
    if (boardHistory.applying || boardHistory.redo.length === 0) return;
    const cur = captureBoardSnapshot();
    const next = boardHistory.redo.pop();
    if (cur) boardHistory.undo.push(cur);
    updateBoardHistoryButtons();
    await applyBoardSnapshotString(next, '已重做画布操作');
  }

  async function addBoardNote(atWorldPt = null) {
    if (!workspace.project) return;
    pushBoardUndoSnapshot();
    const center = atWorldPt || board.getViewportCenterWorld();
    setAutoSaveStatus('saving');
    try {
      const res = await api('/api/notes', {
        title: '便签笔记',
        text: '',
        x: Math.round(center.x - (atWorldPt ? 40 : 280)),
        y: Math.round(center.y - (atWorldPt ? 30 : 190)),
        width: 560,
        height: 380,
        color: 'yellow',
        font: 'marker',
        fontSize: 68,
      });
      if (!workspace.project.notes) workspace.project.notes = [];
      workspace.project.notes.push(res.note);
      updateBoardEmptyVisibility();
      board.render();
      board.focusNote(res.note.id);
      updateStatusBar();
      setAutoSaveStatus('saved');
    } catch (err) {
      showToast('创建贴纸失败：' + err.message);
    }
  }

  async function addBoardTable(atWorldPt = null) {
    if (!workspace.project) return;
    pushBoardUndoSnapshot();
    const center = atWorldPt || board.getViewportCenterWorld();
    setAutoSaveStatus('saving');
    try {
      const res = await api('/api/tables', {
        title: '内容对比与标注表',
        x: Math.round(center.x - (atWorldPt ? 60 : 390)),
        y: Math.round(center.y - (atWorldPt ? 40 : 160)),
        width: 780,
        scale: 1,
        headerTint: 'paper',
      });
      if (!workspace.project.tables) workspace.project.tables = [];
      workspace.project.tables.push(res.table);
      updateBoardEmptyVisibility();
      board.render();
      updateStatusBar();
      setAutoSaveStatus('saved');
      showToast('已添加表格：可缩放大小，也可直接把画布图片或贴纸拖入单元格');
    } catch (err) {
      showToast('创建表格失败：' + err.message);
    }
  }

  async function addBoardSection(rectOpt = null, customTitle = '') {
    if (!workspace.project) return;
    pushBoardUndoSnapshot();
    let rect = rectOpt;
    if (!rect) {
      const selBox = board.getSelectionBoundingBox(48);
      if (selBox) {
        rect = selBox;
      } else {
        const center = board.getViewportCenterWorld();
        rect = { x: Math.round(center.x - 450), y: Math.round(center.y - 300), width: 900, height: 600 };
      }
    }
    const existingCount = ((workspace.project && workspace.project.sections) || []).length;
    const palette = ['blue', 'green', 'yellow', 'purple', 'red', 'paper'];
    const color = palette[existingCount % palette.length];
    const title = customTitle || `组织区域 ${String(existingCount + 1).padStart(2, '0')}`;
    setAutoSaveStatus('saving');
    try {
      const res = await api('/api/sections', {
        title,
        x: rect.x, y: rect.y,
        width: rect.width, height: rect.height,
        color,
      });
      if (!workspace.project.sections) workspace.project.sections = [];
      workspace.project.sections.push(res.section);
      updateBoardEmptyVisibility();
      board.render();
      updateStatusBar();
      setAutoSaveStatus('saved');
      showToast(`已创建「${res.section.title}」：拖动顶栏即可带动框内所有元素移动`);
    } catch (err) {
      showToast('创建组织区域框失败：' + err.message);
    }
  }

  // Hand-Drawn Sticker Library & AI Batch Sprite-Sheet Forge Controller
  let stickerPacksCache = [];
  let forgeSheetDataURL = '';
  let forgeSheetImg = null;

  function parseForgeGrid() {
    const val = ($('forge-grid') && $('forge-grid').value) || '3x3';
    const [c, r] = val.split('x').map(n => parseInt(n, 10) || 3);
    return { cols: c, rows: r };
  }

  function drawForgePreview() {
    const canvas = $('forge-canvas');
    const empty = $('forge-empty');
    if (!forgeSheetImg || !canvas) {
      if (canvas) canvas.style.display = 'none';
      if (empty) empty.style.display = 'flex';
      return;
    }
    if (empty) empty.style.display = 'none';
    canvas.style.display = 'block';

    const maxW = 680, maxH = 320;
    const sc = Math.min(maxW / forgeSheetImg.naturalWidth, maxH / forgeSheetImg.naturalHeight, 1);
    const dw = Math.round(forgeSheetImg.naturalWidth * sc);
    const dh = Math.round(forgeSheetImg.naturalHeight * sc);
    canvas.width = dw;
    canvas.height = dh;

    const ctx = canvas.getContext('2d');
    ctx.clearRect(0, 0, dw, dh);
    ctx.drawImage(forgeSheetImg, 0, 0, dw, dh);

    const { cols, rows } = parseForgeGrid();
    ctx.save();
    ctx.strokeStyle = 'rgba(201, 59, 43, 0.85)';
    ctx.lineWidth = 1.8;
    ctx.setLineDash([6, 4]);
    for (let c = 1; c < cols; c++) {
      const x = Math.round((dw / cols) * c) + 0.5;
      ctx.beginPath(); ctx.moveTo(x, 0); ctx.lineTo(x, dh); ctx.stroke();
    }
    for (let r = 1; r < rows; r++) {
      const y = Math.round((dh / rows) * r) + 0.5;
      ctx.beginPath(); ctx.moveTo(0, y); ctx.lineTo(dw, y); ctx.stroke();
    }
    ctx.restore();
  }

  async function loadStickerLibrary() {
    try {
      const res = await api('/api/stickers');
      stickerPacksCache = res.packs || [];
      renderStickerPacks();
    } catch (err) {
      showToast('加载贴纸库失败：' + err.message);
    }
  }

  function renderStickerPacks() {
    const wrap = $('sticker-packs');
    if (!wrap) return;
    wrap.innerHTML = '';
    if (stickerPacksCache.length === 0) {
      wrap.innerHTML = '<div style="text-align:center;padding:30px;color:var(--ink-muted);">暂无贴纸，切换到「AI 批量生成 & 网格裁剪」马上生成一批！</div>';
      return;
    }
    for (const pack of stickerPacksCache) {
      const sec = document.createElement('div');
      sec.className = 'sticker-pack';

      const head = document.createElement('div');
      head.className = 'sticker-pack-head';
      const title = document.createElement('span');
      title.className = 'sticker-pack-name';
      title.textContent = `${pack.name} (${(pack.items || []).length})`;
      head.appendChild(title);

      if (!pack.builtin) {
        const del = document.createElement('button');
        del.className = 'btn btn-danger';
        del.style.padding = '2px 8px';
        del.style.fontSize = '11.5px';
        del.textContent = '删除贴纸包';
        del.onclick = async () => {
          if (!window.confirm(`确定删除自定义贴纸包「${pack.name}」吗？`)) return;
          const res = await api('/api/stickers/delete-pack', { packId: pack.id });
          stickerPacksCache = res.packs || [];
          renderStickerPacks();
        };
        head.appendChild(del);
      }

      const grid = document.createElement('div');
      grid.className = 'sticker-grid';
      for (const st of (pack.items || [])) {
        const card = document.createElement('button');
        card.className = 'sticker-tile';
        card.title = `点击插入「${st.name}」`;
        card.innerHTML = `<img src="${st.url}" alt="${st.name}" loading="lazy"><span>${st.name}</span>`;
        card.onclick = () => insertStickerFromLibrary(st);
        grid.appendChild(card);
      }

      sec.append(head, grid);
      wrap.appendChild(sec);
    }
  }

  async function fetchAsDataURL(url) {
    const resp = await fetch(url);
    const blob = await resp.blob();
    return new Promise((resolve, reject) => {
      const r = new FileReader();
      r.onload = () => resolve(r.result);
      r.onerror = reject;
      r.readAsDataURL(blob);
    });
  }

  async function insertStickerFromLibrary(st) {
    $('sticker-modal').classList.remove('open');
    if (viewMode === 'focus') {
      try {
        const dataUrl = await fetchAsDataURL(st.url);
        editor.addSticker(dataUrl);
        showToast(`已贴入手绘贴纸「${st.name}」，可拖拽缩放与编号`);
      } catch (err) {
        showToast('插入贴纸失败：' + err.message);
      }
    } else {
      setAutoSaveStatus('saving');
      try {
        const center = board.getViewportCenterWorld();
        const fresh = await api('/api/stickers/add-to-board', {
          url: st.url,
          title: st.name,
          boardX: Math.round(center.x - 140),
          boardY: Math.round(center.y - 140),
        });
        await applyWorkspace(fresh, true);
        setAutoSaveStatus('saved');
        showToast(`已将手绘贴纸「${st.name}」加入画布（可缩放或直接拖入表格单元格）`);
      } catch (err) {
        showToast('添加贴纸失败：' + err.message);
      }
    }
  }

  function openStickerModal(defaultTab = 'library') {
    $('sticker-modal').classList.add('open');
    switchStickerTab(defaultTab);
    loadStickerLibrary();
  }

  function switchStickerTab(tab) {
    $('sticker-tabs').querySelectorAll('button').forEach(b => b.classList.toggle('active', b.dataset.tab === tab));
    $('sticker-tab-library').style.display = tab === 'library' ? 'block' : 'none';
    $('sticker-tab-forge').style.display = tab === 'forge' ? 'flex' : 'none';
  }

  function updateBoardSelectionBar(info) {
    const bar = $('board-sel-bar');
    if (!bar) return;
    if (!info || info.count === 0) {
      bar.style.display = 'none';
      return;
    }
    bar.style.display = 'flex';
    $('sel-count').textContent = `已选 ${info.count} 项`;
    $('sel-group').style.display = info.canGroup ? 'inline-flex' : 'none';
    $('sel-ungroup').style.display = info.canUngroup ? 'inline-flex' : 'none';
    bar.querySelectorAll('.sel-align-group').forEach(el => {
      el.style.display = info.count >= 2 ? 'inline-flex' : 'none';
    });
    const distBtn = $('sel-align-dist');
    if (distBtn) distBtn.style.display = info.count >= 3 ? 'inline-flex' : 'none';
    const colBtn = $('sel-collage');
    if (colBtn) {
      const imgCount = (info.entries || []).filter(e => e.kind === 'item').length;
      colBtn.style.display = imgCount >= 2 ? 'inline-flex' : 'none';
    }
  }

  async function duplicateBoardSelection() {
    const info = board.getSelectionInfo();
    if (!info || info.count === 0) return;
    pushBoardUndoSnapshot();
    setAutoSaveStatus('saving');
    try {
      const nextSel = [];
      for (const e of info.entries) {
        const res = await api('/api/board/duplicate', { kind: e.kind, id: e.id });
        if (res.project) workspace.project = res.project;
        if (res.projects) workspace.projects = res.projects;
        if (res.newId) nextSel.push({ kind: e.kind, id: res.newId });
      }
      board.setProject(workspace.project, true);
      board.selected.clear();
      nextSel.forEach(x => board.selected.add(`${x.kind}:${x.id}`));
      board._notifySelection();
      updateStatusBar();
      setAutoSaveStatus('saved');
      showToast(`已复制 ${nextSel.length} 个元素`);
    } catch (err) {
      showToast('复制失败：' + err.message);
    }
  }

  async function deleteBoardSelection() {
    const info = board.getSelectionInfo();
    if (!info || info.count === 0) return;
    const msg = info.count > 1 ? `确定删除选中的 ${info.count} 个画布元素吗？` : '确定删除选中的画布元素吗？';
    if (!window.confirm(msg)) return;
    pushBoardUndoSnapshot();
    setAutoSaveStatus('saving');
    try {
      for (const e of info.entries) {
        if (e.kind === 'item') {
          await api('/api/items/delete', { itemId: e.id });
          if (activeItemId === e.id) activeItemId = null;
        } else if (e.kind === 'note') {
          await api('/api/notes/delete', { id: e.id });
        } else if (e.kind === 'table') {
          await api('/api/tables/delete', { id: e.id });
        }
      }
      board.clearSelection();
      const fresh = await api('/api/workspace');
      await applyWorkspace(fresh, true);
      setAutoSaveStatus('saved');
      showToast('已删除选中元素');
    } catch (err) {
      showToast('删除失败：' + err.message);
    }
  }

  function showBoardContextMenu(ctx) {
    const { clientX, clientY, worldPt, target, selection } = ctx;
    const items = [];

    if (target.kind === 'canvas') {
      if (cardClipboard && cardClipboard.totalCount > 0) {
        const srcHint = cardClipboard.sourceProjectName ? ` · ${cardClipboard.sourceProjectName}` : '';
        items.push(
          { section: cardClipboard.mode === 'cut' ? '迁移剪切的卡片' : '粘贴已复制的卡片' },
          {
            icon: 'paste',
            label: `粘贴卡片 (${cardClipboard.totalCount} 项${srcHint})`,
            shortcut: 'Ctrl+V',
            action: () => pasteCardClipboard({ dropPos: worldPt }),
          },
          {
            icon: 'img',
            label: '粘贴剪贴板图片为独立卡片',
            shortcut: 'Ctrl+Shift+V',
            action: () => pasteClipboardAsNewItem({ dropPos: worldPt, enterFocus: false }),
          },
          { divider: true },
        );
      } else {
        items.push(
          {
            icon: 'img',
            label: '粘贴剪贴板图片为独立卡片',
            shortcut: 'Ctrl+V',
            action: () => pasteClipboardAsNewItem({ dropPos: worldPt, enterFocus: false }),
          },
          { divider: true },
        );
      }
      items.push(
        { section: '在此处新建' },
        { icon: 'note', label: '新建 Note 贴纸', shortcut: 'S', action: () => addBoardNote(worldPt) },
        { icon: 'table', label: '新建富媒体表格', shortcut: 'G', action: () => addBoardTable(worldPt) },
        { icon: 'group', label: '新建组织区域框', shortcut: 'F', action: () => addBoardSection({ x: worldPt.x - 60, y: worldPt.y - 40, width: 900, height: 600 }) },
        { icon: 'blank', label: '新建空白页', action: () => createBlankPage({ dropPos: worldPt, enterFocus: true }) },
        { icon: 'spark', label: '插入手绘 Icon / 表情包…', action: () => openStickerModal('library') },
        { divider: true },
        { section: '采集与导入' },
        { icon: 'snip', label: '区域 / 窗口截屏', shortcut: 'Alt+Shift+A', action: () => $('btn-snip-region').click() },
        { icon: 'web', label: '当前窗口滚动截长图（任意应用）', shortcut: 'Alt+Shift+F', action: () => $('btn-capture-web').click() },
        { icon: 'web', label: '按网址 / 窗口名抓拍…', action: () => openCaptureModal('fullpage') },
        { icon: 'img', label: '导入本地图片…', action: () => $('btn-import-img').click() },
        { icon: 'table', label: '导入 Excel / CSV / 粘贴表格…', action: () => openTableImportModal('') },
        { icon: 'spark', label: 'AI 生图接口配置与快速画图…', action: () => openAIConfigModal() },
        { divider: true },
        { section: '画布视图与整理' },
        { icon: 'grid', label: '全选画布元素', shortcut: 'Ctrl+A', action: () => board.selectAll() },
        { icon: 'grid', label: '网格整齐排列', action: () => $('btn-arrange-grid').click() },
        { icon: 'align', label: '横向流程排列', action: () => $('btn-arrange-row').click() },
        { icon: 'reset', label: '适配全部画布', shortcut: 'Shift+1', action: () => board.fitAll() },
        { icon: 'popout', label: '打开项目文件夹', action: () => api('/api/projects/reveal', {}).catch(err => showToast(err.message)) },
      );
      openContextMenu(clientX, clientY, items);
      return;
    }

    if (target.kind === 'section' && target.obj) {
      const sec = target.obj;
      const secColors = [
        { key: 'paper', color: '#C8BFB0', title: '暖宣纸' },
        { key: 'red', color: '#C94B30', title: '朱砂红' },
        { key: 'blue', color: '#2563EB', title: '天青蓝' },
        { key: 'green', color: '#1F7A4D', title: '薄荷绿' },
        { key: 'yellow', color: '#D97706', title: '奶油黄' },
        { key: 'purple', color: '#7C3AED', title: '淡紫藤' },
      ];
      items.push(
        { section: `组织区域框 · ${sec.title || '未命名'}` },
        {
          icon: 'edit', label: '重命名区域框', action: () => {
            const next = window.prompt('输入区域框名称', sec.title || '');
            if (next && next.trim()) {
              sec.title = next.trim();
              board.onUpdateSection(sec);
              board.render();
            }
          },
        },
        {
          icon: 'grid', label: '选中框内所有元素', action: () => {
            const cnt = board.selectObjectsInSection(sec);
            showToast(cnt > 0 ? `已选中区域内 ${cnt} 个元素` : '区域框内暂无元素');
          },
        },
        { icon: 'reset', label: '自动适配贴合内部元素', action: () => board.fitSectionToContents(sec) },
        {
          label: '底色',
          swatches: secColors.map(c => ({
            color: c.color, title: c.title, active: (sec.color || 'paper') === c.key,
            action: () => { sec.color = c.key; board.onUpdateSection(sec); board.render(); },
          })),
        },
        { divider: true },
        { icon: 'trash', label: '移除区域框（保留框内元素）', danger: true, action: () => board.onDeleteSection(sec.id) },
      );
      openContextMenu(clientX, clientY, items);
      return;
    }

    // Target-specific contextual actions at top (shown even when target belongs to a group!)
    if (target.kind === 'note' && target.obj) {
      const note = target.obj;
      const curFs = note.fontSize || 68;
      const setFs = (sz) => {
        pushBoardUndoSnapshot();
        note.fontSize = Math.max(14, Math.min(180, Math.round(sz)));
        board.onUpdateNote(note);
        board.render();
      };
      const noteColors = [
        { key: 'yellow', color: '#FEF3C7', title: '奶油黄' },
        { key: 'pink', color: '#FCE7F3', title: '樱花粉' },
        { key: 'green', color: '#DCFCE7', title: '薄荷绿' },
        { key: 'blue', color: '#DBEAFE', title: '天青蓝' },
        { key: 'paper', color: '#FFF9E8', title: '暖宣纸' },
      ];
      items.push(
        { section: `Note 贴纸（当前 ${curFs}px）` },
        {
          label: '字号',
          pills: [
            { text: 'A−', title: '缩小 8px', action: () => setFs(curFs - 8) },
            { text: '42', active: curFs === 42, action: () => setFs(42) },
            { text: '56', active: curFs === 56, action: () => setFs(56) },
            { text: '68', active: curFs === 68, action: () => setFs(68) },
            { text: '88', active: curFs === 88, action: () => setFs(88) },
            { text: 'A+', title: '放大 8px', action: () => setFs(curFs + 8) },
          ],
        },
        {
          label: '纸色',
          swatches: noteColors.map(c => ({
            color: c.color, title: c.title, active: (note.color || 'yellow') === c.key,
            action: () => { note.color = c.key; board.onUpdateNote(note); board.render(); },
          })),
        },
        { divider: true },
      );
    } else if (target.kind === 'item' && target.obj) {
      const it = target.obj;
      const curSc = it.boardScale || 1;
      const setItemScale = (sc) => {
        it.boardScale = Math.max(0.1, Math.min(12, Math.round(sc * 100) / 100));
        api('/api/items/scale', { itemId: it.id, scale: it.boardScale }).catch(() => {});
        board.render();
      };
      items.push(
        { section: `图片画板 · ${it.title || ''}` },
        { icon: 'edit', label: '进入单图专注标注', shortcut: '双击', action: () => enterFocusMode(it.id) },
        ...(isGIFItem(it) ? [{ icon: 'cut', label: '剪辑与分段标注', action: () => enterFocusMode(it.id, { openTimeline: true }) }] : []),
        {
          icon: 'edit', label: '重命名此画面', action: () => {
            const next = window.prompt('重命名此画面', it.title || '');
            if (next && next.trim() && next.trim() !== it.title) board.onRenameItem(it.id, next.trim());
          },
        },
        { icon: 'crop', label: '裁剪此图片区域', action: () => openCropModal(it) },
        {
          label: '缩放',
          pills: [
            { text: '50%', active: Math.abs(curSc - 0.5) < 0.04, action: () => setItemScale(0.5) },
            { text: '75%', active: Math.abs(curSc - 0.75) < 0.04, action: () => setItemScale(0.75) },
            { text: '100%', active: Math.abs(curSc - 1) < 0.04, action: () => setItemScale(1) },
            { text: '150%', active: Math.abs(curSc - 1.5) < 0.04, action: () => setItemScale(1.5) },
          ],
        },
        { icon: 'copy', label: isGIFItem(it) ? '复制动态 GIF 到剪贴板' : '复制图片到剪贴板', action: () => copyBoardItem(it) },
        { icon: 'export', label: isGIFItem(it) ? '导出带标注动态 GIF' : '导出可逆编辑 PNG', action: () => exportBoardItem(it) },
        ...(isGIFItem(it) ? [{ icon: 'play', label: '导出 MP4 视频', action: () => exportBoardItemAsMP4(it) }] : []),
      );
      items.push({ divider: true });
    } else if (target.kind === 'table' && target.obj) {
      const tbl = target.obj;
      if (target.cellMeta) {
        const { tableId, rowId, colId } = target.cellMeta;
        const rowIdx = (tbl.rows || []).findIndex(r => r.id === rowId);
        const colIdx = (tbl.columns || []).findIndex(c => c.id === colId);
        const row = rowIdx >= 0 ? tbl.rows[rowIdx] : null;
        const cell = row && row.cells && row.cells[colId];
        items.push(
          { section: '当前单元格' },
          { icon: 'spark', label: '设置彩色类型标签与底色…', action: () => board.openCellTagByKey(tableId, rowId, colId) },
          { icon: 'img', label: '插入图片到此单元格…', action: () => board.triggerCellImageUploadByKey(tableId, rowId, colId) },
          {
            icon: 'web', label: '添加外部链接…', action: () => {
              const url = window.prompt('输入链接地址 (https://...)', 'https://');
              if (!url || !url.trim() || url.trim() === 'https://') return;
              const title = window.prompt('链接显示名称（留空默认显示网址）', '') || '';
              if (!row.cells) row.cells = {};
              if (!row.cells[colId]) row.cells[colId] = { text: '' };
              if (!row.cells[colId].links) row.cells[colId].links = [];
              row.cells[colId].links.push({ title: title.trim(), url: url.trim() });
              board.onUpdateTable(tbl);
              board.render();
            },
          },
        );
        if (cell && cell.imageAsset) {
          items.push(
            { icon: 'popout', label: '取出单元格图片到画布', action: () => board.onExtractCellImage(tableId, rowId, colId) },
            {
              icon: 'trash', label: '移除单元格图片', action: () => {
                cell.imageAsset = '';
                board.onUpdateTable(tbl);
                board.render();
              },
            },
          );
        }
        items.push({ divider: true });
        items.push(
          { section: '表格导入与 AI 批量生图' },
          { icon: 'spark', label: '拼接多个单元格 · 批量 AI 生图…', action: () => openBatchGenModal(tbl.id) },
          { icon: 'table', label: '导入 Excel / CSV / 粘贴追加到此表…', action: () => openTableImportModal(tbl.id) },
          { divider: true },
          { section: '表格行列操作' },
          {
            icon: 'table', label: '在下方插入一行', action: () => {
              const rId = 'r-' + Date.now().toString(36);
              const cells = {};
              for (const c of (tbl.columns || [])) cells[c.id] = { text: '' };
              tbl.rows.splice(rowIdx + 1, 0, { id: rId, cells });
              board.onUpdateTable(tbl);
              board.render();
            },
          },
          {
            icon: 'table', label: '在右侧插入一列', action: () => {
              const cId = 'c-' + Date.now().toString(36);
              tbl.columns.splice(colIdx + 1, 0, { id: cId, name: '新列 ' + (tbl.columns.length + 1), width: 240 });
              for (const r of (tbl.rows || [])) { if (!r.cells) r.cells = {}; r.cells[cId] = { text: '' }; }
              tbl.width = Math.max(tbl.width || 960, tbl.columns.length * 260);
              board.onUpdateTable(tbl);
              board.render();
            },
          },
        );
        if ((tbl.rows || []).length > 1 && rowIdx >= 0) {
          items.push({
            icon: 'trash', label: '删除当前行', danger: true, action: () => {
              tbl.rows.splice(rowIdx, 1);
              board.onUpdateTable(tbl);
              board.render();
            },
          });
        }
        if ((tbl.columns || []).length > 1 && colIdx >= 0) {
          items.push({
            icon: 'trash', label: '删除当前列', danger: true, action: () => {
              const rmId = tbl.columns[colIdx].id;
              tbl.columns.splice(colIdx, 1);
              for (const r of (tbl.rows || [])) { if (r.cells) delete r.cells[rmId]; }
              board.onUpdateTable(tbl);
              board.render();
            },
          });
        }
      } else {
        items.push(
          { section: `表格 · ${tbl.title || ''}` },
          { icon: 'spark', label: '拼接多个单元格 · 批量 AI 生图…', action: () => openBatchGenModal(tbl.id) },
          { icon: 'table', label: '导入 Excel / CSV / 粘贴追加到此表…', action: () => openTableImportModal(tbl.id) },
          { divider: true },
          {
            icon: 'table', label: '表格添加一行', action: () => {
              const rId = 'r-' + Date.now().toString(36);
              const cells = {};
              for (const c of (tbl.columns || [])) cells[c.id] = { text: '' };
              tbl.rows.push({ id: rId, cells });
              board.onUpdateTable(tbl);
              board.render();
            },
          },
          {
            icon: 'table', label: '表格添加一列', action: () => {
              const cId = 'c-' + Date.now().toString(36);
              tbl.columns.push({ id: cId, name: '新列 ' + (tbl.columns.length + 1), width: 240 });
              for (const r of (tbl.rows || [])) { if (!r.cells) r.cells = {}; r.cells[cId] = { text: '' }; }
              tbl.width = Math.max(tbl.width || 960, tbl.columns.length * 260);
              board.onUpdateTable(tbl);
              board.render();
            },
          },
        );
      }
      if (Math.abs((tbl.scale || 1) - 1) > 0.02) {
        items.push({
          icon: 'reset', label: '复原表格 100% 缩放', action: () => {
            tbl.scale = 1;
            board.onUpdateTable(tbl);
            board.render();
          },
        });
      }
      items.push({ divider: true });
    }

    // Multi-Image Collage / Stitch action when 2+ image cards are selected
    const selItems = (selection.entries || []).filter(e => e.kind === 'item' && e.obj).map(e => e.obj);
    if (selItems.length >= 2) {
      items.push(
        { section: `多图拼图 (${selItems.length} 张)` },
        {
          icon: 'grid',
          label: `拼图（横拼 / 竖拼 / 宫格，${selItems.length} 张）…`,
          action: () => openCollageModal(selItems, { source: 'board' }),
        },
        { divider: true },
      );
    }

    // Cross-Project Card Copy / Cut / Paste
    if (selection.count >= 1) {
      items.push(
        { section: selection.count > 1 ? `跨项目迁移 (${selection.count} 项)` : '跨项目迁移' },
        {
          icon: 'copy',
          label: selection.count > 1 ? `复制所选卡片 (${selection.count} 项)` : '复制卡片（可跨项目粘贴）',
          shortcut: 'Ctrl+C',
          action: () => copyBoardSelection('copy'),
        },
        {
          icon: 'cut',
          label: selection.count > 1 ? `剪切所选卡片 (${selection.count} 项)` : '剪切卡片（跨项目迁移）',
          shortcut: 'Ctrl+X',
          action: () => copyBoardSelection('cut'),
        },
      );
      if (cardClipboard && cardClipboard.totalCount > 0) {
        items.push({
          icon: 'paste',
          label: `粘贴卡片 (${cardClipboard.totalCount} 项)`,
          shortcut: 'Ctrl+V',
          action: () => pasteCardClipboard({ dropPos: worldPt }),
        });
      }
      items.push({ divider: true });
    }

    // Grouping & Section Wrapping
    if (selection.count >= 1) {
      items.push({
        icon: 'group', label: `框选组织为区域框 (${selection.count} 项)`, shortcut: 'F',
        action: () => addBoardSection(),
      });
    }
    if (selection.canGroup) {
      items.push({
        icon: 'group', label: `组合选中元素 (${selection.count} 项)`, shortcut: 'Ctrl+G',
        action: () => { if (board.groupSelected()) showToast('已组合所选元素，可整体拖动与分层'); },
      });
    }
    if (selection.canUngroup) {
      items.push({
        icon: 'ungroup', label: '解散组合', shortcut: 'Ctrl+Shift+G',
        action: () => { if (board.ungroupSelected()) showToast('已解散组合'); },
      });
    }
    if (selection.canGroup || selection.canUngroup) items.push({ divider: true });

    // Z-Index Layering
    items.push(
      { section: '显示层级' },
      { icon: 'front', label: '置于顶层', shortcut: 'Ctrl+Shift+]', action: () => board.reorderSelection('front') },
      { icon: 'up', label: '上移一层', shortcut: 'Ctrl+]', action: () => board.reorderSelection('forward') },
      { icon: 'down', label: '下移一层', shortcut: 'Ctrl+[', action: () => board.reorderSelection('backward') },
      { icon: 'back', label: '置于底层', shortcut: 'Ctrl+Shift+[', action: () => board.reorderSelection('back') },
    );

    // Alignment for multi-select
    if (selection.count >= 2) {
      items.push(
        { divider: true },
        { section: '多选对齐' },
        { icon: 'align', label: '左对齐', action: () => board.alignSelected('left') },
        { icon: 'alignCenter', label: '水平居中对齐', action: () => board.alignSelected('centerX') },
        { icon: 'alignTop', label: '顶对齐', action: () => board.alignSelected('top') },
      );
      if (selection.count >= 3) {
        items.push({ icon: 'grid', label: '水平等距分布', action: () => board.alignSelected('distributeX') });
      }
    }

    items.push(
      { divider: true },
      { icon: 'dup', label: '复制一份', shortcut: 'Ctrl+D', action: () => duplicateBoardSelection() },
      { icon: 'trash', label: selection.count > 1 ? `删除选中 (${selection.count} 项)` : '删除', shortcut: 'Del', danger: true, action: () => deleteBoardSelection() },
    );

    openContextMenu(clientX, clientY, items);
  }

  function showFocusContextMenu(ctx) {
    const { clientX, clientY, hit, meta } = ctx;
    const items = [];
    if (hit || (meta && meta.count > 0)) {
      if (hit && hit.label && meta.count === 1) {
        items.push({ icon: 'edit', label: '编辑手写文字', shortcut: '双击', action: () => editor.openInlineEditor(hit) });
        if (hit.type === 'note') {
          const isTrans = hit.fill === 'transparent';
          items.push({
            icon: 'edit',
            label: isTrans ? '恢复暖黄便签底纹' : '设为无边框透明背景',
            action: () => mutateSelected(a => { a.fill = isTrans ? 'yellow' : 'transparent'; }),
          });
        } else {
          const isPlain = (hit.label.style || 'sticky-paper') === 'plain';
          items.push({
            icon: 'edit',
            label: isPlain ? '恢复暖纸卡片背景' : '设为无边框透明背景',
            action: () => {
              const nextStyle = isPlain ? 'sticky-paper' : 'plain';
              if (hit.type === 'text') editor._lastTextStyle = nextStyle;
              mutateSelected(a => { if (a.label) a.label.style = nextStyle; });
            },
          });
        }
      }
      if (hit && hit.arrow && meta.count === 1) {
        items.push(
          { icon: 'arrowRev', label: '翻转箭头指向 (⇄)', action: () => mutateSelected(a => reverseArrow(a)) },
          { icon: 'arrowLeft', label: '向左弯曲弧线 (↶)', action: () => mutateSelected(a => { const b = Math.max(36, Math.abs(getArrowBend(a.arrow))); setArrowBend(a.arrow, -b); }) },
          { icon: 'arrowRight', label: '向右弯曲弧线 (↷)', action: () => mutateSelected(a => { const b = Math.max(36, Math.abs(getArrowBend(a.arrow))); setArrowBend(a.arrow, b); }) },
        );
      }
      if ((hit && (hit.label || hit.arrow)) && meta.count === 1) {
        items.push({ divider: true });
      }
      if (meta.canGroup) {
        items.push({
          icon: 'group', label: `组合标注 (${meta.count} 项)`, shortcut: 'Ctrl+G',
          action: () => { if (editor.groupSelected()) showToast('已组合所选标注'); },
        });
      }
      if (meta.canUngroup) {
        items.push({
          icon: 'ungroup', label: '解散标注组合', shortcut: 'Ctrl+Shift+G',
          action: () => { if (editor.ungroupSelected()) showToast('已解散标注组合'); },
        });
      }
      if (meta.canGroup || meta.canUngroup) items.push({ divider: true });

      items.push(
        { section: '标注显示层级' },
        { icon: 'front', label: '置于顶层', shortcut: 'Ctrl+Shift+]', action: () => editor.reorderSelected('front') },
        { icon: 'up', label: '上移一层', shortcut: 'Ctrl+]', action: () => editor.reorderSelected('forward') },
        { icon: 'down', label: '下移一层', shortcut: 'Ctrl+[', action: () => editor.reorderSelected('backward') },
        { icon: 'back', label: '置于底层', shortcut: 'Ctrl+Shift+[', action: () => editor.reorderSelected('back') },
        { divider: true },
        { icon: 'spark', label: '换个手绘笔触', action: () => mutateSelected(a => { a.seed = Math.floor(1000 + Math.random() * 89000); }) },
        { icon: 'dup', label: '复制标注', shortcut: 'Ctrl+D', action: () => editor.duplicateSelected() },
        { icon: 'trash', label: '删除标注', shortcut: 'Del', danger: true, action: () => editor.deleteSelected() },
        { divider: true },
        { icon: 'copy', label: '复制合成图到剪贴板', shortcut: 'Ctrl+C', action: () => copyPNG() },
        { icon: 'paste', label: '粘贴为贴纸（叠加上层）', shortcut: 'Ctrl+V', action: () => pasteClipboardAsSticker(ctx.docPt) },
        { icon: 'img', label: '粘贴为独立图片', shortcut: 'Ctrl+Shift+V', action: () => pasteClipboardAsNewItem({ afterItemID: activeItemId || '', enterFocus: true }) },
      );
    } else {
      const clickTool = (t) => {
        const b = $('focus-dock').querySelector(`button[data-tool="${t}"]`);
        if (b) b.click();
      };
      items.push(
        { section: '快捷手绘标注' },
        { icon: 'edit', label: '手绘箭头 + 批注', shortcut: 'C', action: () => clickTool('callout') },
        { icon: 'note', label: '放置 Note 贴纸', shortcut: 'S', action: () => clickTool('note') },
        { icon: 'spark', label: '绘制手绘箭头', shortcut: 'A', action: () => clickTool('arrow') },
        { icon: 'pen', label: '自由画笔 / 手写', shortcut: 'P', action: () => clickTool('pen') },
        { divider: true },
        { icon: 'blank', label: '新建空白页', shortcut: 'Shift+N', action: () => createBlankPage() },
        { icon: 'grid', label: '全选所有标注', shortcut: 'Ctrl+A', action: () => editor.selectAll() },
        { icon: 'reset', label: '适配画布缩放', shortcut: 'Shift+1', action: () => fitFocusZoom() },
        { icon: 'copy', label: '复制', shortcut: 'Ctrl+C', action: () => copyPNG() },
        { icon: 'paste', label: '粘贴为贴纸（叠加上层）', shortcut: 'Ctrl+V', action: () => pasteClipboardAsSticker(ctx.docPt) },
        { icon: 'img', label: '粘贴为独立图片', shortcut: 'Ctrl+Shift+V', action: () => pasteClipboardAsNewItem({ afterItemID: activeItemId || '', enterFocus: true }) },
        { icon: 'export', label: isGIFItem(getActiveItem()) ? '导出带标注动态 GIF' : '导出可逆 PNG', shortcut: 'Ctrl+S', action: () => exportCurrentItem(false) },
        ...(isGIFItem(getActiveItem()) ? [{
          icon: 'play',
          label: '导出 MP4 视频',
          action: () => exportCurrentItemAsMP4(false),
        }, {
          icon: 'cut',
          label: (gifTimeline && gifTimeline.expanded) ? '收起 GIF 时间轴' : '剪辑与分段标注',
          action: () => {
            if (!gifTimeline) return;
            if (gifTimeline.expanded) gifTimeline.closeDrawer();
            else gifTimeline.openDrawer();
          },
        }] : []),
        { divider: true },
        { icon: 'popout', label: '返回项目无限画布', shortcut: 'Esc', action: () => enterBoardMode() },
      );
    }
    openContextMenu(clientX, clientY, items);
  }

  // Interactive Crop Modal Controller
  let cropCtxState = null;
  async function openCropModal(item) {
    $('crop-modal').classList.add('open');
    $('crop-title').textContent = `裁剪图片 · ${item.title || ''}`;
    $('crop-restore').style.display = item.origAssetFile ? 'inline-flex' : 'none';

    const img = await loadImage(`/api/items/${encodeURIComponent(item.id)}/asset?t=${Date.now()}`);
    const stage = $('crop-stage');
    const maxW = Math.max(420, stage.clientWidth - 24);
    const maxH = Math.max(300, stage.clientHeight - 24);
    const logW = (item.doc && item.doc.canvas && item.doc.canvas.width) || img.naturalWidth;
    const logH = (item.doc && item.doc.canvas && item.doc.canvas.height) || img.naturalHeight;
    const scale = Math.min(maxW / logW, maxH / logH, 1);

    const canvas = $('crop-canvas');
    canvas.width = Math.round(logW * scale);
    canvas.height = Math.round(logH * scale);

    cropCtxState = {
      item, img, logW, logH, scale,
      rect: {
        x: Math.round(logW * 0.08),
        y: Math.round(logH * 0.08),
        w: Math.round(logW * 0.84),
        h: Math.round(logH * 0.84),
      },
      drag: null,
    };
    drawCropCanvas();
  }

  function drawCropCanvas() {
    if (!cropCtxState) return;
    const { img, scale, rect } = cropCtxState;
    const canvas = $('crop-canvas');
    const ctx = canvas.getContext('2d');
    ctx.clearRect(0, 0, canvas.width, canvas.height);
    ctx.drawImage(img, 0, 0, canvas.width, canvas.height);

    ctx.fillStyle = 'rgba(20, 18, 16, 0.55)';
    ctx.fillRect(0, 0, canvas.width, canvas.height);

    const rx = rect.x * scale, ry = rect.y * scale, rw = rect.w * scale, rh = rect.h * scale;
    ctx.save();
    ctx.beginPath();
    ctx.rect(rx, ry, rw, rh);
    ctx.clip();
    ctx.drawImage(img, 0, 0, canvas.width, canvas.height);
    ctx.restore();

    ctx.strokeStyle = '#D45538';
    ctx.lineWidth = 2;
    ctx.strokeRect(rx + 1, ry + 1, rw - 2, rh - 2);

    // Corner handles
    const pts = [[rx, ry], [rx + rw, ry], [rx, ry + rh], [rx + rw, ry + rh]];
    for (const [hx, hy] of pts) {
      ctx.fillStyle = '#FFFDF9';
      ctx.beginPath();
      ctx.arc(hx, hy, 5.5, 0, Math.PI * 2);
      ctx.fill();
      ctx.stroke();
    }
    $('crop-info').textContent = `裁剪区域：X=${rect.x}  Y=${rect.y}  宽=${rect.w}  高=${rect.h}`;
  }

  function bindCropCanvasEvents() {
    const canvas = $('crop-canvas');
    canvas.addEventListener('mousedown', (e) => {
      if (!cropCtxState) return;
      const b = canvas.getBoundingClientRect();
      const x = Math.round((e.clientX - b.left) / cropCtxState.scale);
      const y = Math.round((e.clientY - b.top) / cropCtxState.scale);
      cropCtxState.drag = { startX: x, startY: y };
    });
    window.addEventListener('mousemove', (e) => {
      if (!cropCtxState || !cropCtxState.drag) return;
      const b = canvas.getBoundingClientRect();
      const x = Math.max(0, Math.min(cropCtxState.logW, Math.round((e.clientX - b.left) / cropCtxState.scale)));
      const y = Math.max(0, Math.min(cropCtxState.logH, Math.round((e.clientY - b.top) / cropCtxState.scale)));
      const sx = cropCtxState.drag.startX;
      const sy = cropCtxState.drag.startY;
      cropCtxState.rect = {
        x: Math.min(sx, x),
        y: Math.min(sy, y),
        w: Math.max(24, Math.abs(x - sx)),
        h: Math.max(24, Math.abs(y - sy)),
      };
      drawCropCanvas();
    });
    window.addEventListener('mouseup', () => {
      if (cropCtxState) cropCtxState.drag = null;
    });

    $('crop-cancel').onclick = () => { $('crop-modal').classList.remove('open'); cropCtxState = null; };
    $('crop-apply').onclick = async () => {
      if (!cropCtxState) return;
      const { item, rect } = cropCtxState;
      setAutoSaveStatus('saving');
      try {
        const res = await api('/api/items/crop', { itemId: item.id, x: rect.x, y: rect.y, w: rect.w, h: rect.h });
        $('crop-modal').classList.remove('open');
        cropCtxState = null;
        await applyWorkspace(res, true);
        setAutoSaveStatus('saved');
        showToast('已完成裁剪并自动保存');
      } catch (err) {
        showToast('裁剪失败：' + err.message);
      }
    };
    $('crop-restore').onclick = async () => {
      if (!cropCtxState) return;
      setAutoSaveStatus('saving');
      try {
        const res = await api('/api/items/restore-crop', { itemId: cropCtxState.item.id });
        $('crop-modal').classList.remove('open');
        cropCtxState = null;
        await applyWorkspace(res, true);
        setAutoSaveStatus('saved');
        showToast('已复原未裁剪原图');
      } catch (err) {
        showToast('复原失败：' + err.message);
      }
    };
  }

  function setActiveSeg(id, val) {
    const el = $(id);
    if (!el) return;
    el.querySelectorAll('button').forEach(b => b.classList.toggle('active', b.dataset.val === val));
  }

  function syncCanvasInspector() {
    if (!editor || !editor.doc) return;
    const it = getActiveItem();
    $('prop-item-title').value = (it && it.title) || '';
    setActiveSeg('prop-frame', (editor.doc.canvas && editor.doc.canvas.frame) || 'none');
    $('prop-frame-title').value = (editor.doc.canvas && editor.doc.canvas.title) || '';
  }

  function getArrowBend(arrow) {
    if (!arrow || !arrow.from || !arrow.to) return 0;
    if (arrow.style === 'straight' || !arrow.control) return 0;
    const dx = arrow.to.x - arrow.from.x;
    const dy = arrow.to.y - arrow.from.y;
    const dist = Math.hypot(dx, dy);
    if (dist < 4) return 0;
    const mx = (arrow.from.x + arrow.to.x) / 2;
    const my = (arrow.from.y + arrow.to.y) / 2;
    const nx = -dy / dist;
    const ny = dx / dist;
    return Math.round((arrow.control.x - mx) * nx + (arrow.control.y - my) * ny);
  }

  function setArrowBend(arrow, signedBend) {
    if (!arrow || !arrow.from || !arrow.to) return;
    const dx = arrow.to.x - arrow.from.x;
    const dy = arrow.to.y - arrow.from.y;
    const dist = Math.hypot(dx, dy);
    const mx = (arrow.from.x + arrow.to.x) / 2;
    const my = (arrow.from.y + arrow.to.y) / 2;
    if (dist < 4 || Math.abs(signedBend) < 4) {
      arrow.style = 'straight';
      arrow.control = { x: Math.round(mx), y: Math.round(my) };
      return;
    }
    const nx = -dy / dist;
    const ny = dx / dist;
    arrow.style = 'curved';
    arrow.control = {
      x: Math.round(mx + nx * signedBend),
      y: Math.round(my + ny * signedBend),
    };
  }

  function reverseArrow(ann) {
    if (!ann || !ann.arrow) return;
    const a = ann.arrow;
    const oldFrom = { ...a.from };
    const oldTo = { ...a.to };
    a.from = oldTo;
    a.to = oldFrom;
    if (ann.type === 'callout' && ann.label) {
      ann.label.x = Math.round(a.from.x - 50);
      ann.label.y = Math.round(a.from.y - 20);
    }
  }

  function setArrowDirectionAngle(ann, deg) {
    if (!ann || !ann.arrow) return;
    const a = ann.arrow;
    const bend = getArrowBend(a);
    const wasStyle = a.style || 'curved';
    const cx = (a.from.x + a.to.x) / 2;
    const cy = (a.from.y + a.to.y) / 2;
    const len = Math.max(96, Math.hypot(a.to.x - a.from.x, a.to.y - a.from.y));
    const rad = (deg * Math.PI) / 180;
    a.from = { x: Math.round(cx - Math.cos(rad) * (len / 2)), y: Math.round(cy - Math.sin(rad) * (len / 2)) };
    a.to = { x: Math.round(cx + Math.cos(rad) * (len / 2)), y: Math.round(cy + Math.sin(rad) * (len / 2)) };
    if (wasStyle === 'elbow') {
      a.control = { x: a.to.x, y: a.from.y };
    } else if (wasStyle === 'straight') {
      setArrowBend(a, 0);
    } else {
      setArrowBend(a, bend === 0 ? 32 : bend);
    }
    if (ann.type === 'callout' && ann.label) {
      ann.label.x = Math.round(a.from.x - 50);
      ann.label.y = Math.round(a.from.y - 20);
    }
  }

  function syncInspector(ann) {
    if (!ann) {
      $('insp-annotation').style.display = 'none';
      $('insp-canvas').style.display = 'block';
      syncCanvasInspector();
      return;
    }
    $('insp-annotation').style.display = 'block';
    $('insp-canvas').style.display = 'none';

    const hasLabel = Boolean(ann.label);
    const hasArrow = Boolean(ann.arrow);
    const isBadge = ann.type === 'badge';
    const isNote = ann.type === 'note';
    const isRedact = ann.type === 'redact';
    const supportsNumber = isBadge || isNote || ann.type === 'callout' || ann.type === 'text' || ann.type === 'sticker';

    $('field-text').style.display = hasLabel ? 'flex' : 'none';
    if (hasLabel) $('prop-text').value = ann.label.text || '';

    $('field-number').style.display = supportsNumber ? 'flex' : 'none';
    if (supportsNumber) {
      $('prop-number').value = ann.number || 0;
      $('btn-num-clear').style.display = isBadge ? 'none' : 'inline-flex';
    }

    $('field-note-paper').style.display = isNote ? 'flex' : 'none';
    if (isNote) {
      const f = ann.fill || 'yellow';
      $('prop-note-fills').querySelectorAll('.swatch').forEach(sw => {
        sw.classList.toggle('active', sw.dataset.fill === f);
      });
    }

    $('sec-label-style').style.display = hasLabel ? 'flex' : 'none';
    if (hasLabel) {
      const fs = Math.round(ann.label.fontSize || 24);
      $('prop-fontsize').value = Math.max(12, Math.min(200, fs));
      if ($('prop-fontsize-num') && document.activeElement !== $('prop-fontsize-num')) {
        $('prop-fontsize-num').value = fs;
      }
      setActiveSeg('prop-fontsize-presets', String(fs));
      $('field-label-bg').style.display = isNote ? 'none' : 'flex';
      setActiveSeg('prop-label-style', ann.label.style || 'sticky-paper');
    }

    $('sec-arrow-style').style.display = hasArrow ? 'flex' : 'none';
    if (hasArrow) {
      setActiveSeg('prop-arrow-head', ann.arrow.head || 'sketch-open');
      const bend = getArrowBend(ann.arrow);
      $('prop-arrow-bend').value = Math.max(-140, Math.min(140, bend));
      $('val-arrow-bend').textContent = Math.abs(bend) < 4 ? '平直' : (bend < 0 ? `左弯 ${Math.abs(bend)}` : `右弯 ${bend}`);
      setActiveSeg('prop-arrow-bend-dir', Math.abs(bend) < 4 ? 'straight' : (bend < 0 ? 'left' : 'right'));

      // Highlight nearest compass direction
      const ang = (Math.atan2(ann.arrow.to.y - ann.arrow.from.y, ann.arrow.to.x - ann.arrow.from.x) * 180) / Math.PI;
      const compass = $('prop-arrow-compass');
      if (compass) {
        compass.querySelectorAll('button[data-deg]').forEach(btn => {
          const targetDeg = parseFloat(btn.dataset.deg);
          let diff = Math.abs(ang - targetDeg);
          if (diff > 180) diff = 360 - diff;
          btn.classList.toggle('active', diff <= 22.5);
        });
      }

      $('field-highlight').style.display = ann.type === 'callout' && ann.targetBox ? 'flex' : 'none';
      setActiveSeg('prop-highlight', ann.highlight || 'round-rect');
    }

    $('sec-redact-style').style.display = isRedact ? 'flex' : 'none';
    if (isRedact) setActiveSeg('prop-redact-style', ann.redactStyle || 'mosaic');

    const col = (ann.color || '#C93B2B').toUpperCase();
    $('prop-color-custom').value = col.length === 7 ? col : '#C93B2B';
    $('prop-colors').querySelectorAll('.swatch').forEach(sw => {
      sw.classList.toggle('active', sw.dataset.color.toUpperCase() === col);
    });

    const sw = ann.strokeWidth || 3.2;
    $('prop-stroke').value = sw;
    $('val-stroke').textContent = String(sw);

    const rough = ann.roughness != null ? ann.roughness : 1.5;
    $('prop-rough').value = rough;
    $('val-rough').textContent = String(rough);

    const meta = editor.getSelectionMeta();
    if ($('btn-f-group')) $('btn-f-group').disabled = !meta.canGroup;
    if ($('btn-f-ungroup')) $('btn-f-ungroup').disabled = !meta.canUngroup;
  }

  function mutateSelected(fn, commit = true) {
    const sel = editor.getSelected();
    if (!sel) return;
    fn(sel);
    if (sel.type === 'pen') {
      if (sel.color) editor._penColor = sel.color;
      if (sel.strokeWidth) editor._penWidth = sel.strokeWidth;
    }
    editor.render();
    if (commit) editor.commitHistory();
    syncInspector(sel);
  }

  async function buildGIFComposeArgsForActive(doc) {
    if (gifTimeline && gifTimeline.isGIF) {
      return gifTimeline.buildComposePayload(doc, (frameIdx, frameBg) =>
        Promise.resolve(editor.exportOverlayPNGDataURL(frameIdx, frameBg)),
      );
    }
    const ov = editor.exportOverlayPNGDataURL();
    return {
      segments: [{ startFrame: 0, endFrame: 1 << 29, overlayPngBase64: ov.dataUrl, offsetX: ov.offsetX, offsetY: ov.offsetY }],
      gifEdit: doc.gifEdit || null,
    };
  }

  async function buildGIFComposeArgsForItem(item) {
    const doc = item.doc || {};
    const anns = doc.annotations || [];
    const hasTimed = anns.some(a => typeof a.startFrame === 'number' || typeof a.endFrame === 'number');
    if (hasTimed && window.GIFTimelineController) {
      const tmp = new window.GIFTimelineController({ editor: null });
      tmp.itemId = item.id;
      tmp.isGIF = true;
      tmp.doc = doc;
      tmp.assetUrl = `/api/items/${encodeURIComponent(item.id)}/asset?t=${Date.now()}`;
      try {
        const baseImg = await loadImage(tmp.assetUrl);
        return await tmp.buildComposePayload(doc, async (frameIdx, frameBg) => {
          await ensureFonts();
          const off = document.createElement('canvas');
          const layout = window.HandrawRenderer.renderDocument(off, frameBg || baseImg, doc, 1, { skipBg: true, frameIndex: frameIdx });
          return { dataUrl: off.toDataURL('image/png'), offsetX: Math.round(layout.offsetX || 0), offsetY: Math.round(layout.offsetY || 0) };
        });
      } finally {
        tmp._disposeDecoder();
      }
    }
    const frame = (doc.canvas && doc.canvas.frame) || 'none';
    const pad = (doc.canvas && doc.canvas.padding) || 0;
    if (anns.length === 0 && frame === 'none' && pad === 0) {
      return { segments: [], gifEdit: doc.gifEdit || null };
    }
    const { dataUrl, layout } = await renderItemToPNGDataURL(item, { skipBg: true, dprOverride: 1 });
    return {
      segments: [{ startFrame: 0, endFrame: 1 << 29, overlayPngBase64: dataUrl, offsetX: Math.round(layout.offsetX || 0), offsetY: Math.round(layout.offsetY || 0) }],
      gifEdit: doc.gifEdit || null,
    };
  }

  async function exportCurrentItemAsMP4(saveAs = false) {
    if (!editor || !editor.doc || !activeItemId) return;
    const item = getActiveItem();
    if (!isGIFItem(item)) return;
    try {
      showToast('正在编码高清 MP4 视频…');
      await ensureFonts();
      const assetUrl = `/api/items/${encodeURIComponent(activeItemId)}/asset?t=${Date.now()}`;
      let mp4Base64 = null;
      if (window.HandrawMP4 && typeof window.HandrawMP4.encodeGIFDocumentToMP4Base64 === 'function') {
        try {
          mp4Base64 = await window.HandrawMP4.encodeGIFDocumentToMP4Base64(assetUrl, editor.doc);
        } catch {}
      }
      let payload;
      if (mp4Base64) {
        payload = { itemId: activeItemId, doc: editor.doc, mp4Base64, format: 'mp4', saveAs };
      } else {
        const { segments, gifEdit } = await buildGIFComposeArgsForActive(editor.doc);
        payload = { itemId: activeItemId, doc: editor.doc, segments, gifEdit, format: 'mp4', saveAs };
      }
      const res = await api('/api/items/export', payload);
      if (res.canceled) return;
      if (res.path && !saveAs) lastExportedPath = res.path;
      setAutoSaveStatus('saved');
      showToast('已导出高清 MP4 视频：' + res.path);
    } catch (err) {
      showToast('导出 MP4 失败：' + err.message);
    }
  }

  async function exportBoardItemAsMP4(item) {
    if (!isGIFItem(item)) return;
    try {
      showToast('正在编码高清 MP4 视频…');
      await ensureFonts();
      const assetUrl = `/api/items/${encodeURIComponent(item.id)}/asset?t=${Date.now()}`;
      let mp4Base64 = null;
      if (window.HandrawMP4 && typeof window.HandrawMP4.encodeGIFDocumentToMP4Base64 === 'function') {
        try {
          mp4Base64 = await window.HandrawMP4.encodeGIFDocumentToMP4Base64(assetUrl, item.doc);
        } catch {}
      }
      let payload;
      if (mp4Base64) {
        payload = { itemId: item.id, doc: item.doc, mp4Base64, format: 'mp4', saveAs: false };
      } else {
        const { segments, gifEdit } = await buildGIFComposeArgsForItem(item);
        payload = { itemId: item.id, doc: item.doc, segments, gifEdit, format: 'mp4', saveAs: false };
      }
      const res = await api('/api/items/export', payload);
      if (!res.canceled) {
        if (res.path) lastExportedPath = res.path;
        showToast('已导出高清 MP4 视频：' + res.path);
      }
    } catch (err) {
      showToast('导出 MP4 失败：' + err.message);
    }
  }

  async function exportCurrentItem(saveAs = false) {
    if (!editor || !editor.doc || !activeItemId) return;
    const item = getActiveItem();
    const isGIF = isGIFItem(item);
    try {
      let res;
      if (isGIF) {
        showToast('正在合成带标注动态 GIF…');
        const { segments, gifEdit } = await buildGIFComposeArgsForActive(editor.doc);
        res = await api('/api/items/export', {
          itemId: activeItemId,
          doc: editor.doc,
          segments,
          gifEdit,
          format: 'gif',
          saveAs,
        });
      } else {
        const pngBase64 = editor.exportPNGDataURL();
        res = await api('/api/items/export', { itemId: activeItemId, doc: editor.doc, pngBase64, saveAs });
      }
      if (res.canceled) return;
      if (res.path && !saveAs) lastExportedPath = res.path;
      setAutoSaveStatus('saved');
      showToast((isGIF ? '已导出带标注动态 GIF：' : '已导出可逆编辑 PNG：') + res.path);
    } catch (err) {
      showToast('导出失败：' + err.message);
    }
  }

  async function renderItemToPNGDataURL(item, opts = {}) {
    await ensureFonts();
    const img = await loadImage(`/api/items/${encodeURIComponent(item.id)}/asset?t=${Date.now()}`);
    const off = document.createElement('canvas');
    const dpr = opts.dprOverride || (item.doc && item.doc.canvas && item.doc.canvas.devicePixelRatio) || 2;
    const layout = window.HandrawRenderer.renderDocument(off, img, item.doc, dpr, opts);
    return { dataUrl: off.toDataURL('image/png'), layout };
  }

  async function exportBoardItem(item) {
    const isGIF = isGIFItem(item);
    try {
      let res;
      if (isGIF) {
        showToast('正在合成带标注动态 GIF…');
        const { segments, gifEdit } = await buildGIFComposeArgsForItem(item);
        res = await api('/api/items/export', {
          itemId: item.id,
          doc: item.doc,
          segments,
          gifEdit,
          format: 'gif',
          saveAs: false,
        });
      } else {
        const { dataUrl } = await renderItemToPNGDataURL(item);
        res = await api('/api/items/export', {
          itemId: item.id, doc: item.doc, pngBase64: dataUrl, saveAs: false,
        });
      }
      if (!res.canceled) {
        if (res.path) lastExportedPath = res.path;
        showToast('已导出到 exports：' + res.path);
      }
    } catch (err) {
      showToast('导出失败：' + err.message);
    }
  }

  function gifNeedsCompose(doc) {
    if (!doc) return false;
    const hasAnn = Array.isArray(doc.annotations) && doc.annotations.length > 0;
    const frame = (doc.canvas && doc.canvas.frame) || 'none';
    const pad = (doc.canvas && doc.canvas.padding) || 0;
    const ed = doc.gifEdit;
    const hasEdit = Boolean(ed && ((ed.trimStart || 0) > 0 || (ed.trimEnd || 0) > 0 || (ed.speed && Math.abs(ed.speed - 1) > 0.01)));
    return hasAnn || frame !== 'none' || pad > 0 || hasEdit;
  }

  async function copyBoardItem(item) {
    const isGIF = isGIFItem(item);
    try {
      if (isGIF) {
        if (gifNeedsCompose(item.doc)) {
          showToast('正在合成带标注动态 GIF…');
          const { segments, gifEdit } = await buildGIFComposeArgsForItem(item);
          await api('/api/clipboard', {
            itemId: item.id,
            segments,
            gifEdit,
            format: 'gif',
            hasAnnotations: true,
          });
        } else {
          await api('/api/clipboard', { itemId: item.id, format: 'gif', hasAnnotations: false });
        }
        showToast('已复制动态 GIF 到剪贴板');
      } else {
        const { dataUrl } = await renderItemToPNGDataURL(item);
        await api('/api/clipboard', { pngBase64: dataUrl });
        showToast('已复制高清手绘标注图到剪贴板');
      }
    } catch (err) {
      showToast('复制失败：' + err.message);
    }
  }

  async function copyPNG() {
    if (!editor || !editor.doc) return;
    const item = getActiveItem();
    const isGIF = isGIFItem(item);
    try {
      if (isGIF && activeItemId) {
        if (gifNeedsCompose(editor.doc)) {
          showToast('正在合成带标注动态 GIF…');
          const { segments, gifEdit } = await buildGIFComposeArgsForActive(editor.doc);
          await api('/api/clipboard', {
            itemId: activeItemId,
            segments,
            gifEdit,
            format: 'gif',
            hasAnnotations: true,
          });
        } else {
          await api('/api/clipboard', { itemId: activeItemId, format: 'gif', hasAnnotations: false });
        }
        showToast('已复制动态 GIF 到剪贴板');
      } else {
        await api('/api/clipboard', { pngBase64: editor.exportPNGDataURL() });
        showToast('已复制高清手绘标注图到剪贴板');
      }
    } catch (err) {
      showToast('复制失败：' + err.message);
    }
  }

  let externalDragBusy = false;
  async function startExternalDragForItems(itemIds) {
    if (externalDragBusy) return;
    const ids = Array.from(new Set((itemIds || []).filter(Boolean)));
    if (!ids.length || !workspace.project) return;
    externalDragBusy = true;
    try {
      const byId = new Map((workspace.project.items || []).map(it => [it.id, it]));
      const payloadItems = [];
      for (const id of ids) {
        const it = byId.get(id);
        if (!it) continue;
        const isActiveFocus = (id === activeItemId && viewMode === 'focus' && editor && editor.doc);
        const doc = isActiveFocus ? editor.doc : it.doc;
        if (isGIFItem(it)) {
          if (gifNeedsCompose(doc)) {
            const { segments, gifEdit } = isActiveFocus
              ? await buildGIFComposeArgsForActive(doc)
              : await buildGIFComposeArgsForItem(it);
            payloadItems.push({ itemId: it.id, segments, gifEdit });
          } else {
            payloadItems.push({ itemId: it.id });
          }
        } else {
          const hasAnn = Boolean(doc && Array.isArray(doc.annotations) && doc.annotations.length > 0);
          const frame = (doc && doc.canvas && doc.canvas.frame) || 'none';
          const pad = (doc && doc.canvas && doc.canvas.padding) || 0;
          if (hasAnn || frame !== 'none' || pad > 0) {
            const dataUrl = isActiveFocus
              ? editor.exportPNGDataURL()
              : (await renderItemToPNGDataURL(it)).dataUrl;
            payloadItems.push({ itemId: it.id, pngBase64: dataUrl });
          } else {
            payloadItems.push({ itemId: it.id });
          }
        }
      }
      if (!payloadItems.length) return;
      const res = await api('/api/drag-out', { items: payloadItems });
      if (res && res.dropped) {
        showToast(res.count > 1 ? `已拖出 ${res.count} 张图片到外部应用` : '已拖出图片到外部应用');
      }
    } catch (err) {
      showToast('跨软件拖出失败：' + err.message);
    } finally {
      externalDragBusy = false;
    }
  }

  async function readClipboardDataURLsFromBrowser() {
    if (!navigator.clipboard || typeof navigator.clipboard.read !== 'function') return [];
    const urls = [];
    const clipItems = await navigator.clipboard.read();
    for (const item of clipItems) {
      const imgType = item.types.find(t => t.startsWith('image/'));
      if (!imgType) continue;
      const blob = await item.getType(imgType);
      const dataUrl = await new Promise((resolve, reject) => {
        const r = new FileReader();
        r.onload = () => resolve(r.result);
        r.onerror = reject;
        r.readAsDataURL(blob);
      });
      if (dataUrl) urls.push(dataUrl);
    }
    return urls;
  }

  async function pasteClipboardDataURLs(urls, docPt = null) {
    if (!editor || !editor.doc || !urls || urls.length === 0) return 0;
    let added = 0;
    for (let i = 0; i < urls.length; i++) {
      try {
        const img = await loadImage(urls[i]);
        const pos = docPt ? { x: docPt.x + i * 24, y: docPt.y + i * 24 } : {};
        editor.addSticker(urls[i], { ...pos, width: img.naturalWidth, height: img.naturalHeight });
        added++;
      } catch {}
    }
    return added;
  }

  async function readClipboardImageEntries() {
    try {
      const res = await api('/api/clipboard');
      const clipImgs = ((res && res.images) || []).filter(im => im && im.dataUrl);
      if (clipImgs.length > 0) {
        return clipImgs.map(im => ({
          dataUrl: im.dataUrl,
          title: im.title || '',
        }));
      }
    } catch {}
    try {
      const urls = await readClipboardDataURLsFromBrowser();
      return urls.map(u => ({ dataUrl: u, title: '' }));
    } catch {}
    return [];
  }

  async function pasteClipboardAsSticker(docPt = null) {
    if (!editor || !editor.doc) return;
    const entries = await readClipboardImageEntries();
    const urls = entries.map(e => e.dataUrl).filter(Boolean);
    if (urls.length === 0) {
      showToast('剪贴板暂无图片');
      return;
    }
    const added = await pasteClipboardDataURLs(urls, docPt);
    if (added > 0) {
      showToast('已粘贴为上层贴纸，可拖拽缩放与编号（Ctrl+Shift+V 可贴为独立图片）');
    } else {
      showToast('剪贴板暂无图片');
    }
  }

  async function pasteClipboardAsNewItem({ dropPos = null, afterItemID = '', enterFocus = false, rawEntries = null } = {}) {
    if (!workspace || !workspace.project) {
      showToast('请先打开或创建一个项目');
      return 0;
    }
    const entries = Array.isArray(rawEntries) && rawEntries.length > 0
      ? rawEntries
      : await readClipboardImageEntries();
    if (!entries.length) {
      showToast('剪贴板暂无图片');
      return 0;
    }
    setAutoSaveStatus('saving');
    let added = 0;
    let lastItem = null;
    let hasGIF = false;
    try {
      for (let i = 0; i < entries.length; i++) {
        const ent = entries[i];
        if (!ent || !ent.dataUrl) continue;
        const isGif = ent.dataUrl.startsWith('data:image/gif');
        if (isGif) hasGIF = true;
        const ext = isGif ? '.gif' : '.png';
        const payload = {
          name: (ent.title || `clipboard-${Date.now()}`) + ext,
          base64: ent.dataUrl,
        };
        if (dropPos) {
          payload.boardX = Math.round(dropPos.x + i * 36);
          payload.boardY = Math.round(dropPos.y + i * 36);
        }
        const targetAfter = lastItem ? lastItem.id : afterItemID;
        if (targetAfter) payload.afterItemId = targetAfter;
        const res = await api('/api/items/upload', payload);
        if (res && res.addedItem) {
          lastItem = res.addedItem;
          added++;
        }
      }
      if (added > 0) {
        const ws = await api('/api/workspace');
        await applyWorkspace(ws, true);
        setAutoSaveStatus('saved');
        if (enterFocus && lastItem) {
          await enterFocusMode(lastItem.id);
        }
        showToast(hasGIF
          ? '已粘贴为独立动态 GIF 图片'
          : (added > 1 ? `已粘贴 ${added} 张独立图片` : '已粘贴为独立图片'));
      } else {
        setAutoSaveStatus('saved');
        showToast('剪贴板暂无图片');
      }
    } catch (err) {
      setAutoSaveStatus('saved');
      showToast('粘贴独立图片失败：' + err.message);
    }
    return added;
  }

  function isSpreadsheetFile(file) {
    if (!file || !file.name) return false;
    return /\.(xlsx|csv|tsv)$/i.test(file.name);
  }

  function readFileAsDataURL(file) {
    return new Promise((resolve, reject) => {
      const r = new FileReader();
      r.onload = () => resolve(r.result);
      r.onerror = () => reject(new Error('读取文件失败'));
      r.readAsDataURL(file);
    });
  }

  function parseHTMLTableMatrix(html) {
    if (!html || !/<table[\s>]/i.test(html)) return null;
    try {
      const doc = new DOMParser().parseFromString(html, 'text/html');
      const table = doc.querySelector('table');
      if (!table) return null;
      const rows = [];
      table.querySelectorAll('tr').forEach(tr => {
        const cells = Array.from(tr.querySelectorAll('th,td')).map(td => (td.innerText || td.textContent || '').trim());
        if (cells.some(c => c !== '')) rows.push(cells);
      });
      if (rows.length === 0) return null;
      const maxC = Math.max(...rows.map(r => r.length));
      if (maxC < 1) return null;
      return rows.map(r => {
        const padded = r.slice();
        while (padded.length < maxC) padded.push('');
        return padded;
      });
    } catch {
      return null;
    }
  }

  function looksLikeTabularPlainText(text) {
    const s = (text || '').trim();
    if (!s) return false;
    const lines = s.split(/\r?\n/).filter(l => l.trim() !== '');
    if (lines.length === 0) return false;
    // Excel / WPS / Feishu tab-separated
    if (lines.some(l => l.includes('\t'))) return true;
    // Markdown pipe table
    if (lines.length >= 2 && lines[0].includes('|') && /^\|?[\s:\-\|]+\|?$/.test(lines[1].trim()) && lines[1].includes('-')) return true;
    // Multi-line CSV with consistent commas
    if (lines.length >= 2 && lines.every(l => (l.match(/,/g) || []).length >= 1)) return true;
    return false;
  }

  async function uploadFiles(files, dropWorldPt = null) {
    setAutoSaveStatus('saving');
    let addedCount = 0;
    let addedTables = 0;
    let lastItem = null;
    for (let i = 0; i < files.length; i++) {
      const f = files[i];
      if (isSpreadsheetFile(f)) {
        try {
          const base64 = await readFileAsDataURL(f);
          const center = dropWorldPt || board.getViewportCenterWorld();
          const res = await api('/api/tables/import', {
            filename: f.name,
            base64,
            firstRowHeader: true,
            x: Math.round(center.x - 420 + addedTables * 50),
            y: Math.round(center.y - 180 + addedTables * 50),
          });
          await applyWorkspace(res, true);
          addedTables++;
        } catch (err) {
          showToast(`导入表格 ${f.name} 失败：` + err.message);
        }
        continue;
      }
      if (!f.type.startsWith('image/')) continue;
      const base64 = await readFileAsDataURL(f);
      const body = { name: f.name, base64 };
      if (dropWorldPt) {
        body.boardX = dropWorldPt.x + i * 60;
        body.boardY = dropWorldPt.y + i * 60;
      }
      const res = await api('/api/items/upload', body);
      await applyWorkspace(res, true);
      addedCount++;
      lastItem = res.addedItem;
    }
    setAutoSaveStatus('saved');
    if (addedTables > 0 && addedCount === 0) {
      showToast(`已导入 ${addedTables} 张表格到《${workspace.project.name}》，点击表头「批量生图」即可拼接生图`);
    } else if (addedCount > 0) {
      showToast(`已添加 ${addedCount} 张图片${addedTables ? `、${addedTables} 张表格` : ''}到《${workspace.project.name}》`);
      if (viewMode === 'focus' && lastItem) await enterFocusMode(lastItem.id);
    }
  }

  async function openCaptureModal(mode = 'fullpage') {
    $('capture-modal').classList.add('open');
    $('cap-fullpage').checked = mode === 'fullpage';
    try {
      const [tRes, wRes] = await Promise.all([api('/api/targets'), api('/api/windows')]);
      const chips = $('cap-targets');
      chips.innerHTML = '';
      for (const t of (tRes.targets || [])) {
        const b = document.createElement('button');
        b.className = 'chip';
        b.textContent = t.name || t.id;
        b.onclick = () => { $('cap-query').value = t.name || t.id; $('cap-window').value = ''; };
        chips.appendChild(b);
      }
      const sel = $('cap-window');
      sel.innerHTML = '<option value="">-- 不选窗口（按上方 URL / 应用名抓拍） --</option>';
      for (const w of (wRes.windows || [])) {
        if (w.width < 180 || w.height < 100) continue;
        if ((w.title || '').includes('handraw-mark-')) continue;
        const opt = document.createElement('option');
        opt.value = w.title;
        opt.textContent = `${w.title} (${w.processName || 'app'})`;
        sel.appendChild(opt);
      }
    } catch {}
    $('cap-query').focus();
  }

  async function openProjectHub() {
    const menu = $('proj-menu');
    const btn = $('btn-proj-hub');
    if (!menu) return;
    if (menu.classList.contains('open')) {
      closeProjectMenu();
      return;
    }
    if ($('lang-menu')) $('lang-menu').classList.remove('open');
    menu.classList.add('open');
    if (btn) {
      btn.classList.add('open');
      btn.setAttribute('aria-expanded', 'true');
    }
    renderProjectHubList();
    try {
      const fresh = await api('/api/workspace');
      workspace.projects = fresh.projects || workspace.projects;
      workspace.project = fresh.project || workspace.project;
      renderProjectHeader();
      if (menu.classList.contains('open')) renderProjectHubList();
    } catch {}
  }

  function openHotkeysModal() {
    const hk = workspace.hotkeys || {};
    $('hk-region').value = hk.region || 'Alt+Shift+A';
    $('hk-window').value = hk.window || 'Alt+Shift+W';
    $('hk-fullpage').value = hk.fullPage || 'Alt+Shift+F';
    $('hk-orb').value = hk.toggleOrb || 'Alt+Shift+B';
    $('hotkey-modal').classList.add('open');
  }

  // ==================== 1. AI Image Endpoint Configuration Modal ====================
  function getAIConfig() {
    const c = workspace.aiConfig || {};
    return {
      baseUrl: c.baseUrl || 'https://api.openai.com/v1',
      apiKey: c.apiKey !== undefined ? c.apiKey : '',
      model: c.model || 'gpt-image-1',
      defaultSize: c.defaultSize || '1024x1024',
      styleSuffix: c.styleSuffix || '',
      timeoutSec: c.timeoutSec || 120,
    };
  }

  function updateBatchEndpointPill() {
    const cfg = getAIConfig();
    const pill = $('bg-endpoint-pill');
    if (pill) {
      let host = cfg.baseUrl.replace(/^https?:\/\//i, '').replace(/\/v1.*$/i, '');
      pill.textContent = `${cfg.model} · ${host}`;
      pill.title = `${cfg.baseUrl} (${cfg.model})`;
    }
  }

  function populateAIConfigForm(cfg) {
    $('ai-cfg-url').value = cfg.baseUrl;
    $('ai-cfg-key').value = cfg.apiKey;
    $('ai-cfg-key').type = 'password';
    $('ai-cfg-toggle-key').textContent = '显示';
    $('ai-cfg-model').value = cfg.model;
    $('ai-cfg-size').value = cfg.defaultSize || '1024x1024';
    $('ai-cfg-timeout').value = String(cfg.timeoutSec || 120);
    $('ai-cfg-suffix').value = cfg.styleSuffix || '';
  }

  async function openAIConfigModal() {
    populateAIConfigForm(getAIConfig());
    $('ai-cfg-status').style.display = 'none';
    $('ai-config-modal').classList.add('open');
    try {
      const res = await api('/api/ai/config');
      if (res && res.aiConfig) {
        workspace.aiConfig = res.aiConfig;
        populateAIConfigForm(getAIConfig());
      }
    } catch {}
  }

  function readAIConfigForm() {
    return {
      baseUrl: $('ai-cfg-url').value.trim(),
      apiKey: $('ai-cfg-key').value.trim(),
      model: $('ai-cfg-model').value.trim(),
      defaultSize: $('ai-cfg-size').value || '1024x1024',
      styleSuffix: $('ai-cfg-suffix').value.trim(),
      timeoutSec: parseInt($('ai-cfg-timeout').value, 10) || 120,
    };
  }

  // ==================== 2. Excel / CSV / Paste Table Import Modal ====================
  let impState = {
    filename: '',
    base64: '',
    sheets: [],
    sheetIndex: 0,
    matrix: [],
  };

  function openTableImportModal(targetTableId = '') {
    impState = { filename: '', base64: '', sheets: [], sheetIndex: 0, matrix: [] };
    $('imp-file-input').value = '';
    $('imp-paste-area').value = '';
    $('imp-tbl-title').value = '';
    $('imp-tbl-header').checked = true;
    $('imp-sheet-row').style.display = 'none';
    $('imp-sheet-select').innerHTML = '';

    const targetSel = $('imp-tbl-target');
    targetSel.innerHTML = '<option value="">新建画布表格</option>';
    for (const t of ((workspace.project && workspace.project.tables) || [])) {
      const opt = document.createElement('option');
      opt.value = t.id;
      opt.textContent = `追加到已有表格：${t.title || '未命名表格'} (${(t.rows || []).length} 行)`;
      targetSel.appendChild(opt);
    }
    targetSel.value = targetTableId || '';
    renderImportPreview();
    $('table-import-modal').classList.add('open');
  }

  function renderImportPreview() {
    const box = $('imp-preview-box');
    const meta = $('imp-preview-meta');
    const btn = $('imp-tbl-confirm');
    const mat = impState.matrix || [];
    if (mat.length === 0) {
      meta.textContent = '等待选择文件或粘贴表格…';
      box.innerHTML = '<div class="imp-preview-empty">支持 .xlsx、.csv、.tsv、Excel/WPS 复制粘贴及 Markdown 表格，导入后可直接拼接多列批量 AI 生图。</div>';
      btn.disabled = true;
      return;
    }
    const useHeader = $('imp-tbl-header').checked;
    const colCount = mat[0].length;
    const headers = useHeader
      ? mat[0].map((h, i) => (h || '').trim() || `列 ${i + 1}`)
      : mat[0].map((_, i) => `列 ${i + 1}`);
    const bodyRows = useHeader ? mat.slice(1) : mat;
    meta.textContent = `共 ${bodyRows.length} 行数据 × ${colCount} 列${impState.filename ? ` · ${impState.filename}` : ''}`;
    btn.disabled = false;

    const tbl = document.createElement('table');
    tbl.className = 'imp-preview-table';
    const thead = document.createElement('thead');
    const htr = document.createElement('tr');
    for (const h of headers) {
      const th = document.createElement('th');
      th.textContent = h;
      htr.appendChild(th);
    }
    thead.appendChild(htr);
    tbl.appendChild(thead);

    const tbody = document.createElement('tbody');
    const maxPreview = Math.min(bodyRows.length, 10);
    for (let i = 0; i < maxPreview; i++) {
      const tr = document.createElement('tr');
      for (let j = 0; j < colCount; j++) {
        const td = document.createElement('td');
        td.textContent = (bodyRows[i] && bodyRows[i][j]) || '';
        td.title = td.textContent;
        tr.appendChild(td);
      }
      tbody.appendChild(tr);
    }
    if (bodyRows.length > maxPreview) {
      const tr = document.createElement('tr');
      const td = document.createElement('td');
      td.colSpan = colCount;
      td.style.cssText = 'text-align:center;color:var(--ink-muted);font-style:italic;';
      td.textContent = `… 还有 ${bodyRows.length - maxPreview} 行将在导入时一并写入`;
      tr.appendChild(td);
      tbody.appendChild(tr);
    }
    tbl.appendChild(tbody);
    box.innerHTML = '';
    box.appendChild(tbl);
  }

  async function loadSpreadsheetFileIntoModal(file, sheetIndex = 0) {
    if (!file) return;
    try {
      const base64 = await readFileAsDataURL(file);
      impState.filename = file.name;
      impState.base64 = base64;
      const res = await api('/api/tables/parse-import', {
        filename: file.name,
        base64,
        sheetIndex,
      });
      impState.sheets = res.sheets || [];
      impState.sheetIndex = res.sheetIndex || 0;
      impState.matrix = res.matrix || [];

      if (!$('imp-tbl-title').value.trim()) {
        $('imp-tbl-title').value = file.name.replace(/\.[^.]+$/, '');
      }
      if (impState.sheets.length > 1) {
        $('imp-sheet-row').style.display = 'flex';
        const sel = $('imp-sheet-select');
        sel.innerHTML = '';
        impState.sheets.forEach((sn, idx) => {
          const opt = document.createElement('option');
          opt.value = String(idx);
          opt.textContent = sn;
          sel.appendChild(opt);
        });
        sel.value = String(impState.sheetIndex);
      } else {
        $('imp-sheet-row').style.display = 'none';
      }
      renderImportPreview();
    } catch (err) {
      showToast('解析文件失败：' + err.message);
    }
  }

  let impParseTimer = null;
  function schedulePastePreviewParse() {
    clearTimeout(impParseTimer);
    impParseTimer = setTimeout(async () => {
      const text = $('imp-paste-area').value;
      if (!text.trim()) {
        if (!impState.base64) {
          impState.matrix = [];
          renderImportPreview();
        }
        return;
      }
      impState.base64 = '';
      impState.filename = '';
      $('imp-sheet-row').style.display = 'none';
      try {
        const res = await api('/api/tables/parse-import', { text });
        impState.matrix = res.matrix || [];
        renderImportPreview();
      } catch {
        impState.matrix = [];
        renderImportPreview();
      }
    }, 180);
  }

  // ==================== 3. Multi-Cell Splice Batch AI Image Generation Modal ====================
  let bgState = {
    tableId: '',
    mode: 'rows', // 'rows' | 'cells'
    selectedColIds: [],
    selectedRowIds: new Set(),
    customPrompts: {}, // rowId -> user-edited prompt override
    rowStatus: {},     // rowId -> { state: 'idle'|'running'|'done'|'error', url, err }
    freePicked: [],    // [{ rowId, colId, text }]
    running: false,
    stopRequested: false,
    templateManual: false,
  };

  function getBatchTable() {
    if (!workspace.project || !workspace.project.tables) return null;
    return workspace.project.tables.find(t => t.id === bgState.tableId) || null;
  }

  function cellPlainText(cell) {
    if (!cell) return '';
    const parts = [];
    if (cell.tag && cell.tag.text) parts.push(cell.tag.text.trim());
    if (cell.text && cell.text.trim()) parts.push(cell.text.trim());
    return parts.join(' ').trim();
  }

  function decodeSeparator(val) {
    return val === '\\n' ? '\n' : val;
  }

  function buildAutoTemplate(tbl) {
    const sep = decodeSeparator($('bg-sep').value || '，');
    const colMap = new Map((tbl.columns || []).map(c => [c.id, c.name || c.id]));
    const parts = bgState.selectedColIds
      .map(cid => colMap.get(cid))
      .filter(Boolean)
      .map(name => `{{${name}}}`);
    return parts.join(sep);
  }

  function renderRowPrompt(tbl, row) {
    if (bgState.customPrompts[row.id] !== undefined) {
      return bgState.customPrompts[row.id];
    }
    const tpl = ($('bg-template').value || '').trim();
    const sep = decodeSeparator($('bg-sep').value || '，');
    let out = '';
    if (tpl) {
      out = tpl.replace(/\{\{\s*([^}]+?)\s*\}\}/g, (_, colName) => {
        const col = (tbl.columns || []).find(c => (c.name || '').trim() === colName.trim() || c.id === colName.trim());
        if (!col) return '';
        return cellPlainText(row.cells && row.cells[col.id]);
      });
      // Clean redundant duplicate separators when a cell is empty
      out = out.replace(/([，,；;]\s*){2,}/g, '$1').replace(/^[，,；;\s]+|[，,；;\s]+$/g, '');
    } else {
      const parts = [];
      for (const cid of bgState.selectedColIds) {
        const txt = cellPlainText(row.cells && row.cells[cid]);
        if (txt) parts.push(txt);
      }
      out = parts.join(sep);
    }
    const suffix = ($('bg-style-suffix').value || '').trim();
    if (out && suffix && !out.includes(suffix)) {
      out = `${out}，${suffix}`;
    }
    return out.trim();
  }

  function openBatchGenModal(tableId) {
    const tbl = ((workspace.project && workspace.project.tables) || []).find(t => t.id === tableId);
    if (!tbl) { showToast('未找到目标表格'); return; }
    const cfg = getAIConfig();
    bgState = {
      tableId: tbl.id,
      mode: 'rows',
      selectedColIds: [],
      selectedRowIds: new Set(),
      customPrompts: {},
      rowStatus: {},
      freePicked: [],
      running: false,
      stopRequested: false,
      templateManual: false,
    };

    // Smartly pre-select text-heavy columns (skip columns named 截图/图片/成图 or containing mostly images)
    const cols = tbl.columns || [];
    const rows = tbl.rows || [];
    const imgColRe = /(成图|图片|截图|配图|视觉|image|img|pic)/i;
    let guessTargetCol = '__NEW__';
    for (const c of cols) {
      let imgCount = 0;
      let txtCount = 0;
      for (const r of rows) {
        const cell = r.cells && r.cells[c.id];
        if (cell && cell.imageAsset) imgCount++;
        if (cellPlainText(cell)) txtCount++;
      }
      if (imgColRe.test(c.name || '') && guessTargetCol === '__NEW__') {
        guessTargetCol = c.id;
      }
      if (!imgColRe.test(c.name || '') && txtCount > 0 && imgCount === 0) {
        bgState.selectedColIds.push(c.id);
      }
    }
    if (bgState.selectedColIds.length === 0) {
      bgState.selectedColIds = cols.slice(0, Math.min(3, cols.length)).map(c => c.id);
    }
    for (const r of rows) {
      bgState.selectedRowIds.add(r.id);
    }

    $('bg-modal-title').textContent = `表格拼接批量生图 · ${tbl.title || '未命名表格'}`;
    updateBatchEndpointPill();
    $('bg-size').value = cfg.defaultSize || '1024x1024';
    $('bg-style-suffix').value = cfg.styleSuffix || '';
    $('bg-sep').value = '，';
    $('bg-template').value = buildAutoTemplate(tbl);
    $('bg-add-board').checked = false;
    $('bg-progress-wrap').style.display = 'none';
    $('bg-stop').style.display = 'none';
    $('bg-start').disabled = false;
    $('bg-start').textContent = '开始批量生图';

    // Populate target image column selector
    const tSel = $('bg-target-col');
    tSel.innerHTML = '<option value="__NEW__">+ 自动新建「AI 成图」列</option>';
    for (const c of cols) {
      const opt = document.createElement('option');
      opt.value = c.id;
      opt.textContent = `写入已有列：${c.name || c.id}`;
      tSel.appendChild(opt);
    }
    tSel.value = guessTargetCol;

    switchBatchMode('rows');
    renderBatchColChips();
    renderBatchTaskList();
    renderBatchFreeGrid();
    $('batch-gen-modal').classList.add('open');
  }

  function switchBatchMode(mode) {
    bgState.mode = mode;
    $('bg-mode-tabs').querySelectorAll('button').forEach(b => b.classList.toggle('active', b.dataset.mode === mode));
    $('bg-pane-rows').style.display = mode === 'rows' ? 'flex' : 'none';
    $('bg-pane-cells').style.display = mode === 'cells' ? 'flex' : 'none';
    $('bg-start').style.display = mode === 'rows' ? 'inline-flex' : 'none';
  }

  function renderBatchColChips() {
    const tbl = getBatchTable();
    if (!tbl) return;
    const wrap = $('bg-col-chips');
    wrap.innerHTML = '';
    for (const col of (tbl.columns || [])) {
      const ord = bgState.selectedColIds.indexOf(col.id);
      const active = ord >= 0;
      const chip = document.createElement('button');
      chip.type = 'button';
      chip.className = 'bg-col-chip' + (active ? ' active' : '');
      chip.innerHTML = active
        ? `<span class="bg-ord">${ord + 1}</span><span>${col.name || col.id}</span>`
        : `<span>+ ${col.name || col.id}</span>`;
      chip.onclick = () => {
        const idx = bgState.selectedColIds.indexOf(col.id);
        if (idx >= 0) bgState.selectedColIds.splice(idx, 1);
        else bgState.selectedColIds.push(col.id);
        if (!bgState.templateManual) {
          $('bg-template').value = buildAutoTemplate(tbl);
        }
        bgState.customPrompts = {};
        renderBatchColChips();
        renderBatchTaskList();
      };
      wrap.appendChild(chip);
    }
  }

  function renderBatchTaskList() {
    const tbl = getBatchTable();
    if (!tbl) return;
    const list = $('bg-task-list');
    list.innerHTML = '';
    const rows = tbl.rows || [];
    const targetColId = $('bg-target-col').value;

    let selectedCount = 0;
    rows.forEach((row, idx) => {
      const checked = bgState.selectedRowIds.has(row.id);
      if (checked) selectedCount++;
      const st = bgState.rowStatus[row.id] || { state: 'idle' };
      const existingImg = targetColId !== '__NEW__' && row.cells && row.cells[targetColId] && row.cells[targetColId].imageAsset;
      const thumbURL = st.url || (existingImg ? `/api/assets/${existingImg}` : '');

      const item = document.createElement('div');
      item.className = `bg-task-row ${st.state || 'idle'}`;

      const cb = document.createElement('input');
      cb.type = 'checkbox';
      cb.checked = checked;
      cb.disabled = bgState.running;
      cb.onchange = () => {
        if (cb.checked) bgState.selectedRowIds.add(row.id);
        else bgState.selectedRowIds.delete(row.id);
        updateBatchSelSummary();
      };

      const num = document.createElement('span');
      num.className = 'bg-task-idx';
      num.textContent = `#${idx + 1}`;

      const promptInp = document.createElement('input');
      promptInp.className = 'bg-task-prompt';
      promptInp.value = renderRowPrompt(tbl, row);
      promptInp.placeholder = '（此行拼接结果为空，勾选更多列或手动填写）';
      promptInp.disabled = bgState.running;
      promptInp.oninput = (e) => {
        bgState.customPrompts[row.id] = e.target.value;
      };

      const statusBox = document.createElement('div');
      statusBox.className = 'bg-task-status';
      if (thumbURL) {
        const img = document.createElement('img');
        img.className = 'bg-thumb';
        img.src = thumbURL;
        statusBox.appendChild(img);
      }
      const badge = document.createElement('span');
      badge.className = `bg-badge ${st.state || 'idle'}`;
      if (st.state === 'running') badge.textContent = '生成中…';
      else if (st.state === 'done') badge.textContent = '已完成';
      else if (st.state === 'error') {
        badge.textContent = '失败';
        badge.title = st.err || '';
      } else {
        badge.textContent = existingImg ? '已有图' : '待生成';
      }
      statusBox.appendChild(badge);

      if (st.state === 'error' && !bgState.running) {
        const retry = document.createElement('button');
        retry.type = 'button';
        retry.className = 'btn btn-outline';
        retry.style.cssText = 'padding:2px 6px;font-size:11px;';
        retry.textContent = '重试';
        retry.onclick = () => runBatchRows([row.id]);
        statusBox.appendChild(retry);
      }

      item.append(cb, num, promptInp, statusBox);
      list.appendChild(item);
    });
    updateBatchSelSummary();
  }

  function updateBatchSelSummary() {
    const tbl = getBatchTable();
    const total = tbl ? (tbl.rows || []).length : 0;
    $('bg-sel-summary').textContent = `已选 ${bgState.selectedRowIds.size} / ${total} 行`;
  }

  function renderBatchFreeGrid() {
    const tbl = getBatchTable();
    if (!tbl) return;
    const wrap = $('bg-free-grid');
    const cols = tbl.columns || [];
    const rows = tbl.rows || [];
    const table = document.createElement('table');
    table.className = 'bg-free-table';
    const thead = document.createElement('thead');
    const htr = document.createElement('tr');
    const corner = document.createElement('th');
    corner.textContent = '#';
    corner.style.width = '36px';
    htr.appendChild(corner);
    for (const c of cols) {
      const th = document.createElement('th');
      th.textContent = c.name || c.id;
      htr.appendChild(th);
    }
    thead.appendChild(htr);
    table.appendChild(thead);

    const tbody = document.createElement('tbody');
    rows.forEach((r, ri) => {
      const tr = document.createElement('tr');
      const rth = document.createElement('td');
      rth.style.cssText = 'background:var(--paper);font-family:var(--font-mono);font-size:11.5px;color:var(--ink-muted);text-align:center;border-right:1px solid var(--line);border-bottom:1px solid var(--line);';
      rth.textContent = String(ri + 1);
      tr.appendChild(rth);

      for (const c of cols) {
        const txt = cellPlainText(r.cells && r.cells[c.id]);
        const td = document.createElement('td');
        const pickIdx = bgState.freePicked.findIndex(p => p.rowId === r.id && p.colId === c.id);
        td.className = 'bg-free-cell' + (pickIdx >= 0 ? ' picked' : '');
        if (pickIdx >= 0) {
          const ord = document.createElement('span');
          ord.className = 'bg-free-ord';
          ord.textContent = String(pickIdx + 1);
          td.appendChild(ord);
        }
        const span = document.createElement('span');
        span.textContent = txt || '（空）';
        if (!txt) span.style.color = '#B0A79C';
        td.appendChild(span);
        td.onclick = () => {
          const idx = bgState.freePicked.findIndex(p => p.rowId === r.id && p.colId === c.id);
          if (idx >= 0) {
            bgState.freePicked.splice(idx, 1);
          } else {
            if (!txt) { showToast('该单元格暂无文字可拼接'); return; }
            bgState.freePicked.push({ rowId: r.id, colId: c.id, text: txt });
          }
          syncFreePickedPrompt();
          renderBatchFreeGrid();
        };
        tr.appendChild(td);
      }
      tbody.appendChild(tr);
    });
    table.appendChild(tbody);
    wrap.innerHTML = '';
    wrap.appendChild(table);
  }

  function syncFreePickedPrompt() {
    const sep = decodeSeparator($('bg-sep').value || '，');
    let joined = bgState.freePicked.map(p => p.text).filter(Boolean).join(sep);
    const suffix = ($('bg-style-suffix').value || '').trim();
    if (joined && suffix && !joined.includes(suffix)) {
      joined = `${joined}，${suffix}`;
    }
    $('bg-free-prompt').value = joined;
  }

  async function runBatchRows(onlyRowIds = null) {
    const tbl = getBatchTable();
    if (!tbl || bgState.running) return;
    const rows = (tbl.rows || []).filter(r => onlyRowIds ? onlyRowIds.includes(r.id) : bgState.selectedRowIds.has(r.id));
    const queue = [];
    for (const r of rows) {
      const prompt = renderRowPrompt(tbl, r);
      if (prompt) queue.push({ row: r, prompt });
    }
    if (queue.length === 0) {
      showToast('没有可生成的行：请勾选至少一行并确保拼接后的提示词非空');
      return;
    }

    bgState.running = true;
    bgState.stopRequested = false;
    $('bg-start').disabled = true;
    $('bg-stop').style.display = 'inline-flex';
    $('bg-progress-wrap').style.display = 'flex';

    let targetColId = $('bg-target-col').value;
    const isNewCol = targetColId === '__NEW__';
    const newColName = 'AI 成图';
    const size = $('bg-size').value || '1024x1024';
    const addToBoard = $('bg-add-board').checked;
    const concurrency = Math.max(1, Math.min(3, parseInt($('bg-concurrency').value, 10) || 2));

    let completed = 0;
    let okCount = 0;
    let failCount = 0;
    const total = queue.length;
    const updateProgress = () => {
      $('bg-progress-fill').style.width = `${Math.round((completed / total) * 100)}%`;
      $('bg-progress-text').textContent = `${completed} / ${total}`;
    };
    updateProgress();

    let cursor = 0;
    const worker = async () => {
      while (!bgState.stopRequested) {
        const myIdx = cursor++;
        if (myIdx >= queue.length) break;
        const job = queue[myIdx];
        bgState.rowStatus[job.row.id] = { state: 'running' };
        renderBatchTaskList();
        try {
          const res = await api('/api/tables/generate-cell-image', {
            tableId: tbl.id,
            rowId: job.row.id,
            targetColId: isNewCol ? '' : targetColId,
            newColName,
            prompt: job.prompt,
            size,
            writeToCell: true,
            addToBoard,
          });
          if (res.targetColId && isNewCol) {
            targetColId = res.targetColId;
          }
          await applyWorkspace(res, true);
          bgState.rowStatus[job.row.id] = { state: 'done', url: res.url || '' };
          okCount++;
        } catch (err) {
          bgState.rowStatus[job.row.id] = { state: 'error', err: err.message };
          failCount++;
        }
        completed++;
        updateProgress();
        renderBatchTaskList();
      }
    };

    const workers = [];
    for (let i = 0; i < Math.min(concurrency, queue.length); i++) {
      workers.push(worker());
    }
    await Promise.all(workers);

    bgState.running = false;
    $('bg-start').disabled = false;
    $('bg-stop').style.display = 'none';
    renderBatchTaskList();
    setAutoSaveStatus('saved');
    showToast(`批量生图完成：成功 ${okCount} 张${failCount ? `，失败 ${failCount} 张` : ''}`);
  }

  // Multi-Image Collage / Stitch Studio Modal
  const collageState = {
    open: false,
    source: 'board', // 'board' | 'slide'
    afterItemID: '',
    items: [],        // ordered array of prepared entries
    mode: 'horizontal', // 'horizontal' | 'vertical' | 'grid'
    columns: 2,
    fit: 'normalize', // 'normalize' | 'justify' | 'original'
    gap: 12,
    bg: '#FFFDF9',
    includeAnnotations: true,
    outerPadding: true,
    rounded: true,
    userReordered: false,
    busy: false,
    loadSeq: 0,
  };

  function itemHasVisualEdits(item) {
    const doc = item && item.doc;
    if (!doc) return false;
    const hasAnn = Array.isArray(doc.annotations) && doc.annotations.length > 0;
    const frame = (doc.canvas && doc.canvas.frame) || 'none';
    const pad = (doc.canvas && doc.canvas.padding) || 0;
    return hasAnn || frame !== 'none' || pad > 0;
  }

  function getCollageRenderEntries() {
    return collageState.items.map(rec => {
      const useAnn = collageState.includeAnnotations && rec.annSource;
      const src = useAnn ? rec.annSource : rec.rawImg;
      const w = useAnn ? rec.annW : rec.rawW;
      const h = useAnn ? rec.annH : rec.rawH;
      return { id: rec.item.id, title: rec.item.title || '', source: src, width: w, height: h };
    }).filter(e => e.source && e.width > 0 && e.height > 0);
  }

  function getCollageTitle() {
    const modeLabel = collageState.mode === 'vertical' ? '竖拼' : (collageState.mode === 'grid' ? '宫格拼图' : '横拼');
    return `${modeLabel}-${collageState.items.length}张`;
  }

  function syncCollageControlUI() {
    const setSegActive = (wrapId, attr, val) => {
      const wrap = $(wrapId);
      if (!wrap) return;
      wrap.querySelectorAll('button').forEach(b => {
        b.classList.toggle('active', String(b.dataset[attr]) === String(val));
      });
    };
    setSegActive('col-mode-seg', 'mode', collageState.mode);
    setSegActive('col-cols-seg', 'cols', collageState.columns);
    setSegActive('col-fit-seg', 'fit', collageState.fit);
    setSegActive('col-gap-seg', 'gap', collageState.gap);
    const isGrid = collageState.mode === 'grid';
    if (!isGrid && collageState.fit === 'justify') {
      collageState.fit = 'normalize';
    }
    const colsGroup = $('col-grid-cols-group');
    if (colsGroup) colsGroup.style.display = isGrid ? 'flex' : 'none';
    const justBtn = $('col-fit-justify');
    if (justBtn) justBtn.style.display = isGrid ? 'inline-flex' : 'none';
    const normBtn = $('col-fit-norm');
    if (normBtn) {
      const label = isGrid ? '严格对齐' : '自适应对齐';
      normBtn.textContent = window.I18N ? window.I18N.tr(label) : label;
    }
    setSegActive('col-fit-seg', 'fit', collageState.fit);
    const bgWrap = $('col-bg-swatches');
    if (bgWrap) {
      bgWrap.querySelectorAll('button').forEach(b => {
        b.classList.toggle('active', b.dataset.bg === collageState.bg);
      });
    }
    if ($('col-opt-ann')) $('col-opt-ann').checked = collageState.includeAnnotations;
    if ($('col-opt-pad')) $('col-opt-pad').checked = collageState.outerPadding;
    if ($('col-opt-round')) $('col-opt-round').checked = collageState.rounded;
  }

  function renderCollagePreview() {
    const canvas = $('col-preview-canvas');
    if (!canvas || !window.HandrawCollage) return;
    const entries = getCollageRenderEntries();
    if (entries.length === 0) {
      if ($('col-meta-pill')) $('col-meta-pill').textContent = `${collageState.items.length} 张`;
      return;
    }
    const layout = window.HandrawCollage.renderToCanvas(canvas, entries, {
      mode: collageState.mode,
      columns: collageState.columns,
      fit: collageState.fit,
      gap: collageState.gap,
      bg: collageState.bg,
      outerPadding: collageState.outerPadding,
      rounded: collageState.rounded,
      maxPreviewDim: 1400,
    });
    if ($('col-meta-pill')) {
      $('col-meta-pill').textContent = `${entries.length} 张 · ${layout.width} × ${layout.height} px`;
    }
  }

  let dragThumbIdx = -1;
  function renderCollageOrderStrip() {
    const strip = $('col-order-strip');
    if (!strip) return;
    strip.innerHTML = '';
    collageState.items.forEach((rec, idx) => {
      const card = document.createElement('div');
      card.className = 'collage-thumb';
      card.draggable = true;
      card.title = rec.item.title || `图片 ${idx + 1}`;

      const badge = document.createElement('span');
      badge.className = 'collage-thumb-badge';
      badge.textContent = String(idx + 1);

      const img = document.createElement('img');
      img.className = 'collage-thumb-img';
      img.src = rec.thumbUrl;
      img.alt = rec.item.title || '';
      img.draggable = false;

      const actions = document.createElement('div');
      actions.className = 'collage-thumb-actions';

      const prevBtn = document.createElement('button');
      prevBtn.type = 'button';
      prevBtn.className = 'collage-thumb-btn';
      prevBtn.textContent = '←';
      prevBtn.title = '前移一位';
      prevBtn.disabled = idx === 0;
      prevBtn.onclick = (e) => {
        e.stopPropagation();
        if (idx <= 0) return;
        const tmp = collageState.items[idx - 1];
        collageState.items[idx - 1] = collageState.items[idx];
        collageState.items[idx] = tmp;
        collageState.userReordered = true;
        renderCollageOrderStrip();
        renderCollagePreview();
      };

      const nextBtn = document.createElement('button');
      nextBtn.type = 'button';
      nextBtn.className = 'collage-thumb-btn';
      nextBtn.textContent = '→';
      nextBtn.title = '后移一位';
      nextBtn.disabled = idx === collageState.items.length - 1;
      nextBtn.onclick = (e) => {
        e.stopPropagation();
        if (idx >= collageState.items.length - 1) return;
        const tmp = collageState.items[idx + 1];
        collageState.items[idx + 1] = collageState.items[idx];
        collageState.items[idx] = tmp;
        collageState.userReordered = true;
        renderCollageOrderStrip();
        renderCollagePreview();
      };

      actions.append(prevBtn, nextBtn);
      card.append(badge, img, actions);

      card.addEventListener('dragstart', (e) => {
        dragThumbIdx = idx;
        card.classList.add('dragging');
        if (e.dataTransfer) {
          e.dataTransfer.effectAllowed = 'move';
          e.dataTransfer.setData('text/plain', String(idx));
        }
      });
      card.addEventListener('dragend', () => {
        dragThumbIdx = -1;
        strip.querySelectorAll('.collage-thumb').forEach(el => el.classList.remove('dragging', 'drag-over'));
      });
      card.addEventListener('dragover', (e) => {
        e.preventDefault();
        if (dragThumbIdx >= 0 && dragThumbIdx !== idx) {
          card.classList.add('drag-over');
        }
      });
      card.addEventListener('dragleave', () => card.classList.remove('drag-over'));
      card.addEventListener('drop', (e) => {
        e.preventDefault();
        card.classList.remove('drag-over');
        if (dragThumbIdx < 0 || dragThumbIdx === idx) return;
        const [moved] = collageState.items.splice(dragThumbIdx, 1);
        collageState.items.splice(idx, 0, moved);
        collageState.userReordered = true;
        dragThumbIdx = -1;
        renderCollageOrderStrip();
        renderCollagePreview();
      });

      strip.appendChild(card);
    });
  }

  function closeCollageModal() {
    collageState.open = false;
    const modal = $('collage-modal');
    if (modal) modal.classList.remove('open');
  }

  async function openCollageModal(items, opts = {}) {
    const list = (items || []).filter(Boolean);
    if (list.length < 2) {
      showToast('请先选中至少 2 张图片再拼图');
      return;
    }
    if (!window.HandrawCollage) {
      showToast('拼图模块未加载');
      return;
    }
    const seq = ++collageState.loadSeq;
    collageState.open = true;
    collageState.source = opts.source || 'board';
    collageState.afterItemID = opts.afterItemID || '';
    collageState.mode = 'horizontal';
    collageState.columns = window.HandrawCollage.autoGridColumns(list.length);
    collageState.fit = 'normalize';
    collageState.gap = 12;
    collageState.bg = '#FFFDF9';
    collageState.includeAnnotations = true;
    collageState.outerPadding = true;
    collageState.rounded = true;
    collageState.userReordered = collageState.source === 'slide';
    collageState.busy = false;

    const ordered = collageState.userReordered
      ? list.slice()
      : window.HandrawCollage.sortItemsForMode(list, collageState.mode);

    collageState.items = ordered.map(item => ({
      item,
      thumbUrl: `/api/items/${encodeURIComponent(item.id)}/asset`,
      rawImg: null,
      rawW: (item.doc && item.doc.canvas && item.doc.canvas.width) || item.width || 0,
      rawH: (item.doc && item.doc.canvas && item.doc.canvas.height) || item.height || 0,
      annSource: null,
      annW: 0,
      annH: 0,
    }));

    syncCollageControlUI();
    renderCollageOrderStrip();
    const modal = $('collage-modal');
    if (modal) modal.classList.add('open');
    if ($('col-loading')) $('col-loading').style.display = 'flex';
    if ($('col-meta-pill')) $('col-meta-pill').textContent = `${ordered.length} 张 · 准备中…`;

    try {
      await ensureFonts();
      const stamp = Date.now();
      await Promise.all(collageState.items.map(async (rec) => {
        const url = `/api/items/${encodeURIComponent(rec.item.id)}/asset?t=${stamp}`;
        const img = await loadImage(url);
        rec.rawImg = img;
        rec.rawW = img.naturalWidth || img.width || rec.rawW || 1;
        rec.rawH = img.naturalHeight || img.height || rec.rawH || 1;
        if (itemHasVisualEdits(rec.item) && window.HandrawRenderer) {
          if (window.HandrawRenderer.preloadDocumentAssets) {
            await window.HandrawRenderer.preloadDocumentAssets(rec.item.doc);
          }
          const off = document.createElement('canvas');
          const docW = (rec.item.doc && rec.item.doc.canvas && rec.item.doc.canvas.width) || rec.rawW;
          const dpr = Math.max(1, Math.min(2, rec.rawW / Math.max(1, docW) || 2));
          window.HandrawRenderer.renderDocument(off, img, rec.item.doc, dpr);
          rec.annSource = off;
          rec.annW = off.width;
          rec.annH = off.height;
        } else {
          rec.annSource = img;
          rec.annW = rec.rawW;
          rec.annH = rec.rawH;
        }
      }));
    } catch (err) {
      if (seq === collageState.loadSeq) {
        showToast('加载拼图图片失败：' + (err.message || err));
      }
    } finally {
      if (seq === collageState.loadSeq) {
        if ($('col-loading')) $('col-loading').style.display = 'none';
        renderCollagePreview();
      }
    }
  }

  function renderFullResCollageDataURL() {
    const entries = getCollageRenderEntries();
    if (entries.length < 2) throw new Error('至少需要 2 张有效图片');
    const off = document.createElement('canvas');
    const layout = window.HandrawCollage.renderToCanvas(off, entries, {
      mode: collageState.mode,
      columns: collageState.columns,
      fit: collageState.fit,
      gap: collageState.gap,
      bg: collageState.bg,
      outerPadding: collageState.outerPadding,
      rounded: collageState.rounded,
      maxPreviewDim: 0,
    });
    return { dataUrl: off.toDataURL('image/png'), width: layout.width, height: layout.height };
  }

  function setCollageBusy(flag) {
    collageState.busy = flag;
    ['col-add-board', 'col-copy-clip', 'col-export-png'].forEach(id => {
      const b = $(id);
      if (b) b.disabled = flag;
    });
  }

  function bindUI() {
    // 12-Language Switcher (Topbar Globe Button)
    const syncLanguageUI = () => {
      if (!window.I18N) return;
      syncBrandVersion();
      const cur = window.I18N.getLanguage();
      const meta = window.I18N.getLangMeta(cur);
      const lbl = $('lang-btn-label');
      if (lbl) lbl.textContent = meta.short || 'EN';
      const menu = $('lang-menu');
      if (!menu) return;
      menu.innerHTML = '';
      for (const lang of window.I18N.LANGUAGES) {
        const btn = document.createElement('button');
        btn.type = 'button';
        btn.className = 'lang-item' + (lang.code === cur ? ' active' : '');
        btn.dataset.lang = lang.code;
        btn.innerHTML = `<span>${lang.nativeName}</span><span class="lang-item-code">${lang.code}</span>`;
        btn.onclick = async (e) => {
          e.stopPropagation();
          menu.classList.remove('open');
          await window.I18N.setLanguage(lang.code, { persist: true });
          syncLanguageUI();
          if (board) board.render();
          renderFilmstrip();
          updateStatusBar();
          if (viewMode === 'focus' && editor) editor.render();
        };
        menu.appendChild(btn);
      }
    };
    const btnLang = $('btn-lang');
    const langMenu = $('lang-menu');
    if (btnLang && langMenu) {
      btnLang.onclick = (e) => {
        e.stopPropagation();
        closeProjectMenu();
        syncLanguageUI();
        langMenu.classList.toggle('open');
      };
      window.addEventListener('mousedown', (e) => {
        if (!e.target.closest('#lang-wrap')) langMenu.classList.remove('open');
      });
      window.addEventListener('keydown', (e) => {
        if (e.key === 'Escape') langMenu.classList.remove('open');
      });
    }
    if (window.I18N && window.I18N.onChange) {
      window.I18N.onChange(() => syncLanguageUI());
    }

    // GitHub Auto-Update Icon & Modal
    let latestUpdate = null;
    const syncUpdateUI = (st) => {
      if (!st) return;
      latestUpdate = st;
      const btn = $('btn-update');
      if (btn) {
        const show = Boolean(st.hasUpdate);
        btn.style.display = show ? 'inline-flex' : 'none';
        btn.classList.toggle('busy', st.state === 'downloading' || st.state === 'applying');
        if (show) {
          const ver = st.latestVersion ? `v${st.latestVersion}` : '';
          const tip = ver ? `发现新版本 ${ver}，点击更新` : '发现新版本，点击更新';
          btn.title = window.I18N ? window.I18N.tr(tip) : tip;
        }
      }
      const curEl = $('upd-cur-ver');
      const newEl = $('upd-new-ver');
      if (st.currentVersion) {
        appVersion = String(st.currentVersion).replace(/^v/, '');
        syncBrandVersion();
      }
      if (curEl) curEl.textContent = st.currentVersion ? `v${st.currentVersion}` : 'v1.1.11';
      if (newEl) newEl.textContent = st.latestVersion ? `v${st.latestVersion}` : '';

      const notesEl = $('upd-notes');
      if (notesEl) {
        notesEl.textContent = (st.releaseNotes || '').trim() || (window.I18N ? window.I18N.tr('暂无详细更新说明。') : '暂无详细更新说明。');
      }

      const progWrap = $('upd-progress-wrap');
      const progFill = $('upd-progress-fill');
      const progStatus = $('upd-progress-status');
      const progPct = $('upd-progress-pct');
      const errEl = $('upd-err');
      const applyBtn = $('upd-apply');

      const busy = st.state === 'downloading' || st.state === 'applying';
      if (progWrap) progWrap.style.display = busy ? 'block' : 'none';
      if (progFill) progFill.style.width = `${Math.max(0, Math.min(100, st.progress || 0))}%`;
      if (progPct) progPct.textContent = `${st.progress || 0}%`;
      if (progStatus) {
        progStatus.textContent = st.state === 'applying'
          ? '下载完成，正在替换并自动重启…'
          : '正在从 GitHub 下载更新…';
      }
      if (errEl) {
        if (st.state === 'error' && st.error) {
          errEl.style.display = 'block';
          errEl.textContent = `${window.I18N ? window.I18N.tr('下载失败') : '下载失败'}: ${st.error}`;
        } else {
          errEl.style.display = 'none';
          errEl.textContent = '';
        }
      }
      if (applyBtn) {
        applyBtn.disabled = busy;
      }
    };
    window.__syncUpdateUI = syncUpdateUI;

    const btnUpdate = $('btn-update');
    if (btnUpdate) {
      btnUpdate.onclick = () => {
        if (latestUpdate) syncUpdateUI(latestUpdate);
        $('update-modal').classList.add('open');
      };
    }
    const closeUpdateModal = () => $('update-modal').classList.remove('open');
    if ($('upd-close')) $('upd-close').onclick = closeUpdateModal;
    if ($('upd-later')) $('upd-later').onclick = closeUpdateModal;
    if ($('upd-open-gh')) {
      $('upd-open-gh').onclick = () => {
        const url = (latestUpdate && latestUpdate.releaseUrl) || 'https://github.com/yang0/handraw-mark/releases';
        api('/api/open-url', { url }).catch(() => window.open(url, '_blank'));
      };
    }
    if ($('upd-apply')) {
      $('upd-apply').onclick = async () => {
        if (!latestUpdate || !latestUpdate.hasUpdate) return;
        if (!latestUpdate.canAutoApply || !latestUpdate.downloadUrl) {
          const url = latestUpdate.releaseUrl || 'https://github.com/yang0/handraw-mark/releases';
          api('/api/open-url', { url }).catch(() => window.open(url, '_blank'));
          return;
        }
        try {
          const res = await api('/api/update/apply', {});
          if (res && res.status) syncUpdateUI(res.status);
        } catch (err) {
          showToast(err.message || '启动更新失败');
        }
      };
    }
    window.addEventListener('keydown', (e) => {
      if (e.key === 'Escape') {
        closeUpdateModal();
        closeDiagnosticsModal();
        closeCollageModal();
      }
    });

    // Diagnostic Logs & User Feedback Modal
    let latestDiagReport = null;
    let clientErrCount = 0;
    function sendClientDiagLog(level, source, message, detail) {
      if (clientErrCount >= 20) return;
      clientErrCount += 1;
      fetch('/api/diagnostics/client-log', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          level: level || 'error',
          source: source || 'main',
          message: String(message || '').slice(0, 600),
          detail: String(detail || '').slice(0, 600),
        }),
      }).catch(() => {});
    }
    window.addEventListener('error', (e) => {
      sendClientDiagLog('error', 'main', e.message || 'uncaught error', `${e.filename || ''}:${e.lineno || 0}:${e.colno || 0}`);
    });
    window.addEventListener('unhandledrejection', (e) => {
      const reason = e && e.reason;
      sendClientDiagLog('error', 'main', (reason && reason.message) || String(reason || 'unhandled rejection'), reason && reason.stack ? String(reason.stack).slice(0, 400) : '');
    });

    function formatBytesShort(n) {
      if (!n || n <= 0) return '0 B';
      if (n < 1024) return `${n} B`;
      if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`;
      return `${(n / (1024 * 1024)).toFixed(2)} MB`;
    }
    function renderDiagnosticsReport(rep) {
      latestDiagReport = rep || null;
      if ($('diag-ver')) $('diag-ver').textContent = (rep && rep.version) ? (String(rep.version).startsWith('v') ? rep.version : `v${rep.version}`) : '-';
      if ($('diag-os')) $('diag-os').textContent = (rep && rep.osVersion) ? `${rep.osVersion} (${rep.arch || ''})` : '-';
      if ($('diag-display')) $('diag-display').textContent = (rep && rep.display) || '-';
      if ($('diag-path')) $('diag-path').textContent = (rep && rep.logPath) || '-';
      if ($('diag-size')) $('diag-size').textContent = rep ? formatBytesShort(rep.logSize) : '';
      const pre = $('diag-log-pre');
      if (pre) {
        pre.textContent = (rep && rep.tail && rep.tail.trim()) ? rep.tail : '暂无运行日志记录';
        pre.scrollTop = pre.scrollHeight;
      }
    }
    async function refreshDiagnostics() {
      try {
        const res = await fetch('/api/diagnostics', { cache: 'no-store' });
        if (!res.ok) throw new Error('读取日志失败');
        const rep = await res.json();
        renderDiagnosticsReport(rep);
      } catch (err) {
        if ($('diag-log-pre')) $('diag-log-pre').textContent = `加载日志失败：${err.message || err}`;
      }
    }
    function openDiagnosticsModal() {
      const modal = $('diagnostics-modal');
      if (!modal) return;
      modal.classList.add('open');
      refreshDiagnostics();
    }
    function closeDiagnosticsModal() {
      const modal = $('diagnostics-modal');
      if (modal) modal.classList.remove('open');
    }
    if ($('brand-ver')) {
      $('brand-ver').onclick = openDiagnosticsModal;
      $('brand-ver').addEventListener('keydown', (e) => {
        if (e.key === 'Enter' || e.key === ' ') {
          e.preventDefault();
          openDiagnosticsModal();
        }
      });
    }
    if ($('diag-close')) $('diag-close').onclick = closeDiagnosticsModal;
    if ($('diagnostics-modal')) {
      $('diagnostics-modal').addEventListener('click', (e) => {
        if (e.target === $('diagnostics-modal')) closeDiagnosticsModal();
      });
    }
    if ($('diag-refresh')) $('diag-refresh').onclick = refreshDiagnostics;
    if ($('diag-open-file')) {
      $('diag-open-file').onclick = async () => {
        try {
          await api('/api/diagnostics/open', {});
        } catch (err) {
          showToast(err.message || '打开日志文件失败');
        }
      };
    }
    if ($('diag-clear')) {
      $('diag-clear').onclick = async () => {
        try {
          const rep = await api('/api/diagnostics/clear', {});
          renderDiagnosticsReport(rep);
          showToast('运行日志已清空');
        } catch (err) {
          showToast(err.message || '清空日志失败');
        }
      };
    }
    if ($('diag-copy-report')) {
      $('diag-copy-report').onclick = async () => {
        if (!latestDiagReport) await refreshDiagnostics();
        const text = (latestDiagReport && latestDiagReport.markdown) || '';
        if (!text) return;
        let copied = false;
        try {
          if (navigator.clipboard && navigator.clipboard.writeText) {
            await navigator.clipboard.writeText(text);
            copied = true;
          }
        } catch (_) {}
        if (!copied) {
          try {
            await api('/api/clipboard/text', { text });
            copied = true;
          } catch (err) {
            showToast(err.message || '复制诊断报告失败');
            return;
          }
        }
        showToast('已复制诊断报告，可直接粘贴发送反馈');
      };
    }

    // Dedicated New Project Modal (accessible directly from Topbar + Project Hub)
    const updateNewProjPreview = () => {
      const name = ($('np-name').value || '').trim() || (window.I18N ? window.I18N.tr('未命名项目') : '未命名项目');
      const parent = ($('np-parent-dir').value || '').trim() || workspace.defaultProjectsRoot || '';
      const useSub = $('np-create-subfolder').checked;
      const slug = name.replace(/[<>:"/\\|?*]/g, '-').replace(/^[.\s_-]+|[.\s_-]+$/g, '') || 'project';
      const sep = parent.includes('/') && !parent.includes('\\') ? '/' : '\\';
      const cleanParent = parent.replace(/[\\/]+$/, '');
      const fullDir = cleanParent ? (useSub ? `${cleanParent}${sep}${slug}` : cleanParent) : slug;
      const pv = $('np-preview-path');
      pv.textContent = '';
      pv.append(document.createTextNode('项目将保存到：'));
      const b = document.createElement('b');
      b.textContent = `${fullDir}${sep}project.hmark.json`;
      pv.append(b);
    };

    const openNewProjectModal = () => {
      closeProjectMenu();
      $('np-name').value = '';
      $('np-parent-dir').value = (workspace.uiState && workspace.uiState.lastProjectParent) || workspace.defaultProjectsRoot || '';
      $('np-create-subfolder').checked = true;
      updateNewProjPreview();
      $('new-proj-modal').classList.add('open');
      setTimeout(() => $('np-name').focus(), 40);
    };

    $('btn-new-proj').onclick = openNewProjectModal;
    $('np-close').onclick = () => $('new-proj-modal').classList.remove('open');
    $('np-cancel').onclick = () => $('new-proj-modal').classList.remove('open');
    $('np-name').addEventListener('input', updateNewProjPreview);
    $('np-parent-dir').addEventListener('input', updateNewProjPreview);
    $('np-create-subfolder').addEventListener('change', updateNewProjPreview);
    $('np-pick-dir').onclick = async () => {
      try {
        const res = await api('/api/projects/pick-dir', {});
        if (res && !res.canceled && res.dir) {
          $('np-parent-dir').value = res.dir;
          updateNewProjPreview();
        }
      } catch (err) {
        showToast(err.message || '打开目录选择框失败');
      }
    };
    const submitNewProject = async () => {
      const name = $('np-name').value.trim();
      const parentDir = $('np-parent-dir').value.trim();
      const createSubfolder = $('np-create-subfolder').checked;
      if (!name) { showToast('请输入项目名称'); $('np-name').focus(); return; }
      if (!parentDir) { showToast('请先选择项目保存目录'); $('np-pick-dir').click(); return; }
      setAutoSaveStatus('saving');
      try {
        const res = await api('/api/projects', { name, parentDir, createSubfolder });
        $('new-proj-modal').classList.remove('open');
        activeItemId = null;
        await applyWorkspace(res, false);
        enterBoardMode();
        setAutoSaveStatus('saved');
        showToast('已创建项目：' + res.project.name);
      } catch (err) {
        showToast('创建失败：' + err.message);
      }
    };
    $('np-submit').onclick = submitNewProject;
    $('np-name').addEventListener('keydown', (e) => {
      if (e.key === 'Enter') { e.preventDefault(); submitNewProject(); }
    });

    // Project Dropdown Menu (anchored directly below #btn-proj-hub)
    $('btn-proj-hub').onclick = (e) => {
      e.stopPropagation();
      openProjectHub();
    };
    window.addEventListener('mousedown', (e) => {
      if (!e.target.closest('#proj-wrap')) closeProjectMenu();
      if (!e.target.closest('#export-menu') && !e.target.closest('#export-split') && !e.target.closest('#export-all-split')) {
        closeExportMenu();
      }
    });
    $('proj-open-external').onclick = async () => {
      try {
        const res = await api('/api/projects/open-dir', {});
        if (!res.canceled) {
          closeProjectMenu();
          activeItemId = null;
          await applyWorkspace(res, false);
          enterBoardMode();
          showToast('已打开项目：' + res.project.name);
        }
      } catch (err) { showToast(err.message); }
    };
    $('proj-copy-path').onclick = async () => {
      const ok = await copyProjectPath(workspace.project && workspace.project.dir, $('proj-copy-path'));
      if (ok) {
        setTimeout(() => closeProjectMenu(), 420);
      }
    };
    $('proj-reveal-active').onclick = async () => {
      try {
        await api('/api/projects/reveal', {});
        closeProjectMenu();
      } catch (err) { showToast(err.message); }
    };
    if ($('proj-open-diag')) {
      $('proj-open-diag').onclick = () => {
        closeProjectMenu();
        openDiagnosticsModal();
      };
    }

    // Dual view mode switcher
    $('mode-board').onclick = () => enterBoardMode();
    $('mode-focus').onclick = () => enterFocusMode(activeItemId);
    $('btn-back-board').onclick = () => enterBoardMode();
    $('btn-slide-play').onclick = () => openPPTPlayer(true);
    $('btn-slide-blank').onclick = () => createBlankPage();
    $('btn-slide-add').onclick = () => $('btn-import-img').click();
    if ($('btn-slide-copy')) $('btn-slide-copy').onclick = () => copySlideSelection('copy');
    if ($('btn-slide-cut')) $('btn-slide-cut').onclick = () => copySlideSelection('cut');
    if ($('btn-slide-del')) $('btn-slide-del').onclick = () => deleteSlideItems(getSelectedSlideIds());
    if ($('btn-slide-clear')) {
      $('btn-slide-clear').onclick = () => {
        slideSelectedIds = activeItemId ? new Set([activeItemId]) : new Set();
        syncSlideSelectionUI();
      };
    }
    if ($('btn-clip-paste')) {
      $('btn-clip-paste').onclick = () => {
        if (viewMode === 'board' && board) {
          pasteCardClipboard({ dropPos: board.getViewportCenterWorld() });
        } else {
          pasteCardClipboard({ afterItemID: activeItemId || '' });
        }
      };
    }
    if ($('btn-clip-clear')) {
      $('btn-clip-clear').onclick = () => {
        clearCardClipboard();
        showToast('已清空卡片剪贴板');
      };
    }
    if ($('slide-list')) {
      $('slide-list').addEventListener('contextmenu', (ev) => {
        if (ev.target.closest('.slide-card')) return;
        ev.preventDefault();
        const menu = [];
        if (cardClipboard && cardClipboard.totalCount > 0) {
          menu.push({
            icon: 'paste',
            label: `粘贴卡片到此项目 (${cardClipboard.totalCount} 项)`,
            shortcut: 'Ctrl+V',
            action: () => pasteCardClipboard({ afterItemID: activeItemId || '' }),
          });
        }
        menu.push({
          icon: 'img',
          label: '粘贴剪贴板图片为独立页面',
          shortcut: 'Ctrl+Shift+V',
          action: () => pasteClipboardAsNewItem({ afterItemID: activeItemId || '', enterFocus: viewMode === 'focus' }),
        });
        openContextMenu(ev.clientX, ev.clientY, menu);
      });
    }
    if ($('viewport')) {
      $('viewport').addEventListener('mousedown', () => { slideRailFocused = false; });
    }
    $('btn-slide-toggle').onclick = () => {
      const rail = $('slide-rail');
      const collapsed = rail.classList.toggle('collapsed');
      $('btn-slide-toggle').textContent = collapsed ? '»' : '«';
      scheduleUIStateSave({ slideRailCollapsed: collapsed });
      setTimeout(() => fitFocusZoom(), 200);
    };

    // PPT Presentation Player controls
    $('ppt-prev').onclick = (e) => { e.stopPropagation(); pptStep(-1); };
    $('ppt-next').onclick = (e) => { e.stopPropagation(); pptStep(1); };
    $('ppt-edge-prev').onclick = (e) => { e.stopPropagation(); pptStep(-1); };
    $('ppt-edge-next').onclick = (e) => { e.stopPropagation(); pptStep(1); };
    $('ppt-btn-strip').onclick = (e) => { e.stopPropagation(); togglePPTStrip(); };
    $('ppt-btn-laser').onclick = (e) => { e.stopPropagation(); togglePPTLaser(); };
    $('ppt-btn-blackout').onclick = (e) => { e.stopPropagation(); togglePPTBlackout(); };
    $('ppt-btn-fullscreen').onclick = (e) => { e.stopPropagation(); setPPTFullscreen(!pptState.fullscreen); };
    $('ppt-btn-exit').onclick = (e) => { e.stopPropagation(); closePPTPlayer(); };
    $('ppt-blackout').onclick = (e) => { e.stopPropagation(); togglePPTBlackout(false); };
    $('ppt-stage').addEventListener('click', (e) => {
      if (e.target.closest('.ppt-edge-btn') || e.target.closest('.ppt-hud') || e.target.closest('.ppt-strip')) return;
      if (pptState.blackout) { togglePPTBlackout(false); return; }
      pptStep(1);
    });
    $('ppt-overlay').addEventListener('mousemove', (e) => {
      if (!pptState.open) return;
      showPPTHud();
      if (pptState.laser) {
        const dot = $('ppt-laser');
        dot.style.left = e.clientX + 'px';
        dot.style.top = e.clientY + 'px';
      }
    });
    $('ppt-overlay').addEventListener('wheel', (e) => {
      if (!pptState.open || e.target.closest('.ppt-strip')) return;
      e.preventDefault();
      const now = Date.now();
      if (now - pptState.wheelCooldown < 240) return;
      pptState.wheelCooldown = now;
      if (e.deltaY > 0) pptStep(1); else if (e.deltaY < 0) pptStep(-1);
    }, { passive: false });
    window.addEventListener('resize', () => {
      if (pptState.open) renderPPTSlide(false);
    });
    document.addEventListener('fullscreenchange', () => {
      if (!pptState.open) return;
      const inFs = !!document.fullscreenElement;
      if (!inFs && pptState.fullscreen) {
        // Keep desktop fullscreen state synced if user pressed browser Esc
        pptState.fullscreen = false;
        $('ppt-btn-fullscreen').textContent = '全屏';
        $('ppt-btn-fullscreen').classList.remove('active');
        api('/api/host/action', { action: 'set-fullscreen', fullscreen: false }).catch(() => {});
      }
      renderPPTSlide(false);
    });

    // Board dock actions
    const triggerSnip = async (mode) => {
      try { await api('/api/snip/start', { mode }); } catch (err) { showToast(err.message); }
    };
    $('btn-snip-region').onclick = () => triggerSnip('region');
    $('empty-snip').onclick = () => triggerSnip('region');
    $('btn-capture-web').onclick = () => triggerSnip('scroll');
    $('empty-capture').onclick = () => triggerSnip('scroll');
    $('btn-add-note').onclick = () => addBoardNote();
    $('empty-note').onclick = () => addBoardNote();
    $('btn-add-table').onclick = () => addBoardTable();
    $('btn-ai-settings').onclick = () => openAIConfigModal();

    // AI Image Config Modal bindings
    $('ai-cfg-close').onclick = () => $('ai-config-modal').classList.remove('open');
    $('ai-cfg-toggle-key').onclick = () => {
      const inp = $('ai-cfg-key');
      const showing = inp.type === 'text';
      inp.type = showing ? 'password' : 'text';
      $('ai-cfg-toggle-key').textContent = showing ? '显示' : '隐藏';
    };
    $('ai-cfg-presets').querySelectorAll('.chip').forEach(ch => {
      ch.onclick = () => {
        $('ai-cfg-url').value = ch.dataset.url || '';
        if (ch.dataset.key !== undefined && ch.dataset.key !== '') $('ai-cfg-key').value = ch.dataset.key;
        $('ai-cfg-model').value = ch.dataset.model || '';
      };
    });
    $('ai-cfg-model-chips').querySelectorAll('.chip').forEach(ch => {
      ch.onclick = () => { $('ai-cfg-model').value = ch.dataset.m || ''; };
    });
    $('ai-cfg-reset').onclick = () => {
      $('ai-cfg-url').value = 'https://api.openai.com/v1';
      $('ai-cfg-key').value = '';
      $('ai-cfg-model').value = 'gpt-image-1';
      $('ai-cfg-size').value = '1024x1024';
      $('ai-cfg-timeout').value = '120';
      $('ai-cfg-suffix').value = '';
    };
    $('ai-cfg-test').onclick = async () => {
      const box = $('ai-cfg-status');
      box.style.display = 'block';
      box.className = 'ai-status-box';
      box.textContent = '正在测试接口连通性…';
      try {
        const res = await api('/api/ai/test', readAIConfigForm());
        box.className = 'ai-status-box ' + (res.ok ? 'ok' : 'err');
        box.innerHTML = '';
        const msg = document.createElement('div');
        msg.textContent = res.message || (res.ok ? '连接成功' : '连接失败');
        box.appendChild(msg);
        if (res.models && res.models.length > 0) {
          const chips = document.createElement('div');
          chips.className = 'chip-list';
          chips.style.marginTop = '6px';
          res.models.slice(0, 12).forEach(m => {
            const b = document.createElement('button');
            b.type = 'button';
            b.className = 'chip';
            b.textContent = m;
            b.onclick = () => { $('ai-cfg-model').value = m; };
            chips.appendChild(b);
          });
          box.appendChild(chips);
        }
      } catch (err) {
        box.className = 'ai-status-box err';
        box.textContent = '测试失败：' + err.message;
      }
    };
    $('ai-cfg-save').onclick = async () => {
      try {
        const res = await api('/api/ai/config', readAIConfigForm());
        workspace.aiConfig = res.aiConfig;
        updateBatchEndpointPill();
        $('ai-config-modal').classList.remove('open');
        showToast(`已保存 AI 生图接口：${res.aiConfig.model} @ ${res.aiConfig.baseUrl}`);
      } catch (err) {
        showToast('保存配置失败：' + err.message);
      }
    };
    $('ai-quick-go').onclick = async () => {
      const prompt = $('ai-quick-prompt').value.trim();
      if (!prompt) { showToast('请先输入生图提示词'); return; }
      const btn = $('ai-quick-go');
      btn.disabled = true;
      btn.textContent = '生图中…';
      try {
        const form = readAIConfigForm();
        const center = board.getViewportCenterWorld();
        const res = await api('/api/ai/generate-image', {
          prompt,
          title: 'AI · ' + prompt.slice(0, 14),
          size: form.defaultSize,
          baseUrl: form.baseUrl,
          apiKey: form.apiKey,
          model: form.model,
          boardX: Math.round(center.x - 240),
          boardY: Math.round(center.y - 240),
        });
        await applyWorkspace(res, true);
        $('ai-config-modal').classList.remove('open');
        showToast('AI 生图完成，已添加到项目画布！');
      } catch (err) {
        showToast('AI 生图失败：' + err.message);
      } finally {
        btn.disabled = false;
        btn.textContent = '立即生图';
      }
    };

    // Table Import Modal bindings (Excel / CSV / Paste)
    $('imp-tbl-close').onclick = () => $('table-import-modal').classList.remove('open');
    $('imp-pick-file').onclick = (e) => { e.stopPropagation(); $('imp-file-input').click(); };
    $('imp-dropzone').onclick = () => $('imp-file-input').click();
    $('imp-dropzone').addEventListener('dragover', (e) => { e.preventDefault(); $('imp-dropzone').classList.add('dragover'); });
    $('imp-dropzone').addEventListener('dragleave', () => $('imp-dropzone').classList.remove('dragover'));
    $('imp-dropzone').addEventListener('drop', (e) => {
      e.preventDefault();
      $('imp-dropzone').classList.remove('dragover');
      const f = e.dataTransfer && e.dataTransfer.files && e.dataTransfer.files[0];
      if (f) loadSpreadsheetFileIntoModal(f, 0);
    });
    $('imp-file-input').onchange = (e) => {
      const f = e.target.files && e.target.files[0];
      if (f) loadSpreadsheetFileIntoModal(f, 0);
    };
    $('imp-sheet-select').onchange = async () => {
      const idx = parseInt($('imp-sheet-select').value, 10) || 0;
      if (!impState.base64) return;
      try {
        const res = await api('/api/tables/parse-import', {
          filename: impState.filename,
          base64: impState.base64,
          sheetIndex: idx,
        });
        impState.sheetIndex = res.sheetIndex || idx;
        impState.matrix = res.matrix || [];
        renderImportPreview();
      } catch (err) {
        showToast('切换工作表失败：' + err.message);
      }
    };
    $('imp-paste-area').addEventListener('paste', (e) => {
      const html = e.clipboardData && e.clipboardData.getData('text/html');
      const mat = parseHTMLTableMatrix(html);
      if (mat && mat.length > 0) {
        e.preventDefault();
        impState.base64 = '';
        impState.filename = '剪贴板表格';
        impState.matrix = mat;
        $('imp-sheet-row').style.display = 'none';
        $('imp-paste-area').value = mat.map(r => r.join('\t')).join('\n');
        renderImportPreview();
      }
    });
    $('imp-paste-area').addEventListener('input', schedulePastePreviewParse);
    $('imp-tbl-header').addEventListener('change', renderImportPreview);
    $('imp-tbl-clear').onclick = () => {
      impState = { filename: '', base64: '', sheets: [], sheetIndex: 0, matrix: [] };
      $('imp-file-input').value = '';
      $('imp-paste-area').value = '';
      $('imp-sheet-row').style.display = 'none';
      renderImportPreview();
    };
    $('imp-tbl-confirm').onclick = async () => {
      if (!impState.matrix || impState.matrix.length === 0) return;
      setAutoSaveStatus('saving');
      try {
        const center = board.getViewportCenterWorld();
        const targetId = $('imp-tbl-target').value || '';
        const res = await api('/api/tables/import', {
          title: $('imp-tbl-title').value.trim() || impState.filename.replace(/\.[^.]+$/, '') || '导入表格',
          matrix: impState.matrix,
          firstRowHeader: $('imp-tbl-header').checked,
          targetTableId: targetId,
          x: Math.round(center.x - 450),
          y: Math.round(center.y - 200),
        });
        await applyWorkspace(res, true);
        $('table-import-modal').classList.remove('open');
        setAutoSaveStatus('saved');
        showToast(targetId ? '已追加表格数据到目标表' : `已导入表格「${res.table.title}」（${res.table.rows.length} 行 × ${res.table.columns.length} 列）`);
      } catch (err) {
        showToast('导入表格失败：' + err.message);
      }
    };

    // Multi-Cell Batch AI Image Generation Modal bindings
    $('bg-close').onclick = () => {
      if (bgState.running && !window.confirm('批量生图正在进行中，确定停止并关闭吗？')) return;
      bgState.stopRequested = true;
      $('batch-gen-modal').classList.remove('open');
    };
    $('bg-open-ai-cfg').onclick = () => openAIConfigModal();
    $('bg-mode-tabs').querySelectorAll('button').forEach(b => {
      b.onclick = () => switchBatchMode(b.dataset.mode);
    });
    $('bg-sep').onchange = () => {
      const tbl = getBatchTable();
      if (tbl && !bgState.templateManual) $('bg-template').value = buildAutoTemplate(tbl);
      bgState.customPrompts = {};
      renderBatchTaskList();
      syncFreePickedPrompt();
    };
    $('bg-reset-tpl').onclick = () => {
      const tbl = getBatchTable();
      if (!tbl) return;
      bgState.templateManual = false;
      bgState.customPrompts = {};
      $('bg-template').value = buildAutoTemplate(tbl);
      renderBatchTaskList();
    };
    $('bg-template').addEventListener('input', () => {
      bgState.templateManual = true;
      bgState.customPrompts = {};
      renderBatchTaskList();
    });
    $('bg-style-suffix').addEventListener('input', () => {
      bgState.customPrompts = {};
      renderBatchTaskList();
      syncFreePickedPrompt();
    });
    $('bg-target-col').onchange = () => renderBatchTaskList();
    $('bg-sel-all').onclick = () => {
      const tbl = getBatchTable();
      if (!tbl) return;
      bgState.selectedRowIds = new Set((tbl.rows || []).map(r => r.id));
      renderBatchTaskList();
    };
    $('bg-sel-none').onclick = () => {
      bgState.selectedRowIds.clear();
      renderBatchTaskList();
    };
    $('bg-sel-empty').onclick = () => {
      const tbl = getBatchTable();
      if (!tbl) return;
      const cid = $('bg-target-col').value;
      bgState.selectedRowIds = new Set(
        (tbl.rows || []).filter(r => cid === '__NEW__' || !(r.cells && r.cells[cid] && r.cells[cid].imageAsset)).map(r => r.id)
      );
      renderBatchTaskList();
    };
    $('bg-start').onclick = () => runBatchRows(null);
    $('bg-stop').onclick = () => {
      bgState.stopRequested = true;
      showToast('正在停止剩余生图任务…');
    };
    $('bg-free-clear').onclick = () => {
      bgState.freePicked = [];
      $('bg-free-prompt').value = '';
      renderBatchFreeGrid();
    };
    $('bg-free-run').onclick = async () => {
      const prompt = $('bg-free-prompt').value.trim();
      if (!prompt) { showToast('请先点击上方单元格拼接提示词'); return; }
      const btn = $('bg-free-run');
      const st = $('bg-free-status');
      btn.disabled = true;
      st.textContent = '正在 AI 生图…';
      try {
        const center = board.getViewportCenterWorld();
        const res = await api('/api/ai/generate-image', {
          prompt,
          title: $('bg-free-title').value.trim() || ('AI · ' + prompt.slice(0, 14)),
          size: $('bg-size').value || '1024x1024',
          boardX: Math.round(center.x - 240),
          boardY: Math.round(center.y - 240),
        });
        await applyWorkspace(res, true);
        st.textContent = '✓ 已生成并添加到画布！';
        showToast('跨单元拼接生图成功，已添加到项目画布');
      } catch (err) {
        st.textContent = '生图失败：' + err.message;
        showToast('生图失败：' + err.message);
      } finally {
        btn.disabled = false;
      }
    };
    $('btn-board-undo').onclick = () => boardUndo();
    $('btn-board-redo').onclick = () => boardRedo();

    $('btn-add-section').onclick = () => {
      if (board.selected.size > 0) {
        addBoardSection();
      } else {
        board.setDrawSectionMode(!board.drawSectionMode);
        $('btn-add-section').classList.toggle('active', board.drawSectionMode);
        if (board.drawSectionMode) showToast('在画布上拖拽画一个组织区域框（或先框选元素再点此按钮）');
      }
    };
    $('sel-wrap-section').onclick = () => addBoardSection();
    if ($('sel-collage')) {
      $('sel-collage').onclick = () => {
        if (!board) return;
        const info = board.getSelectionInfo();
        const selItems = (info && info.entries || []).filter(e => e.kind === 'item' && e.obj).map(e => e.obj);
        if (selItems.length < 2) {
          showToast('请先在画布中选中至少 2 张图片');
          return;
        }
        openCollageModal(selItems, { source: 'board' });
      };
    }

    // Collage Studio Modal event bindings
    if ($('col-close')) $('col-close').onclick = closeCollageModal;
    if ($('col-cancel')) $('col-cancel').onclick = closeCollageModal;
    if ($('collage-modal')) {
      $('collage-modal').addEventListener('click', (e) => {
        if (e.target === $('collage-modal')) closeCollageModal();
      });
    }
    if ($('col-mode-seg')) {
      $('col-mode-seg').querySelectorAll('button').forEach(btn => {
        btn.onclick = () => {
          const nextMode = btn.dataset.mode || 'horizontal';
          collageState.mode = nextMode;
          if (!collageState.userReordered && collageState.source === 'board' && window.HandrawCollage) {
            const sortedItems = window.HandrawCollage.sortItemsForMode(
              collageState.items.map(r => r.item),
              nextMode,
            );
            const byId = new Map(collageState.items.map(r => [r.item.id, r]));
            collageState.items = sortedItems.map(it => byId.get(it.id)).filter(Boolean);
            renderCollageOrderStrip();
          }
          syncCollageControlUI();
          renderCollagePreview();
        };
      });
    }
    if ($('col-cols-seg')) {
      $('col-cols-seg').querySelectorAll('button').forEach(btn => {
        btn.onclick = () => {
          collageState.columns = Number(btn.dataset.cols) || 2;
          syncCollageControlUI();
          renderCollagePreview();
        };
      });
    }
    if ($('col-fit-seg')) {
      $('col-fit-seg').querySelectorAll('button').forEach(btn => {
        btn.onclick = () => {
          collageState.fit = btn.dataset.fit || 'normalize';
          syncCollageControlUI();
          renderCollagePreview();
        };
      });
    }
    if ($('col-gap-seg')) {
      $('col-gap-seg').querySelectorAll('button').forEach(btn => {
        btn.onclick = () => {
          collageState.gap = Number(btn.dataset.gap) || 0;
          syncCollageControlUI();
          renderCollagePreview();
        };
      });
    }
    if ($('col-bg-swatches')) {
      $('col-bg-swatches').querySelectorAll('button').forEach(btn => {
        btn.onclick = () => {
          collageState.bg = btn.dataset.bg || '#FFFDF9';
          syncCollageControlUI();
          renderCollagePreview();
        };
      });
    }
    if ($('col-opt-ann')) {
      $('col-opt-ann').onchange = (e) => {
        collageState.includeAnnotations = Boolean(e.target.checked);
        renderCollagePreview();
      };
    }
    if ($('col-opt-pad')) {
      $('col-opt-pad').onchange = (e) => {
        collageState.outerPadding = Boolean(e.target.checked);
        renderCollagePreview();
      };
    }
    if ($('col-opt-round')) {
      $('col-opt-round').onchange = (e) => {
        collageState.rounded = Boolean(e.target.checked);
        renderCollagePreview();
      };
    }

    if ($('col-copy-clip')) {
      $('col-copy-clip').onclick = async () => {
        if (collageState.busy) return;
        setCollageBusy(true);
        try {
          const { dataUrl } = renderFullResCollageDataURL();
          await api('/api/clipboard', { pngBase64: dataUrl });
          showToast('已复制高清拼图到剪贴板');
        } catch (err) {
          showToast('复制拼图失败：' + (err.message || err));
        } finally {
          setCollageBusy(false);
        }
      };
    }

    if ($('col-export-png')) {
      $('col-export-png').onclick = async () => {
        if (collageState.busy) return;
        setCollageBusy(true);
        try {
          const { dataUrl } = renderFullResCollageDataURL();
          const title = getCollageTitle();
          const res = await api('/api/items/export', {
            itemId: '',
            title,
            pngBase64: dataUrl,
            saveAs: false,
          });
          if (res && res.path) lastExportedPath = res.path;
          showToast('已导出拼图到 exports：' + (res && res.path ? res.path : ''));
        } catch (err) {
          showToast('导出拼图失败：' + (err.message || err));
        } finally {
          setCollageBusy(false);
        }
      };
    }

    if ($('col-add-board')) {
      $('col-add-board').onclick = async () => {
        if (collageState.busy) return;
        setCollageBusy(true);
        setAutoSaveStatus('saving');
        try {
          const { dataUrl } = renderFullResCollageDataURL();
          const title = getCollageTitle();
          const payload = {
            name: `${title}.png`,
            base64: dataUrl,
          };
          if (collageState.source === 'board') {
            let maxRight = -Infinity;
            let minY = Infinity;
            for (const rec of collageState.items) {
              const it = rec.item;
              const ix = Number.isFinite(it.boardX) ? it.boardX : (Number.isFinite(it.x) ? it.x : 0);
              const iy = Number.isFinite(it.boardY) ? it.boardY : (Number.isFinite(it.y) ? it.y : 0);
              const sc = Number.isFinite(it.boardScale) && it.boardScale > 0 ? it.boardScale : 1;
              const iw = ((it.doc && it.doc.canvas && it.doc.canvas.width) || it.width || 480) * sc;
              if (ix + iw > maxRight) maxRight = ix + iw;
              if (iy < minY) minY = iy;
            }
            if (Number.isFinite(maxRight) && Number.isFinite(minY)) {
              payload.boardX = Math.round(maxRight + 72);
              payload.boardY = Math.round(minY);
            }
          } else if (collageState.afterItemID) {
            payload.afterItemId = collageState.afterItemID;
          }

          const res = await api('/api/items/upload', payload);
          const addedItem = res && res.addedItem;
          const ws = await api('/api/workspace');
          await applyWorkspace(ws, true);
          setAutoSaveStatus('saved');
          closeCollageModal();

          if (addedItem) {
            if (viewMode === 'focus' && collageState.source === 'slide') {
              await enterFocusMode(addedItem.id);
              showToast(`已生成「${title}」并加入项目`);
            } else if (board) {
              board.selected.clear();
              board.selected.add(`item:${addedItem.id}`);
              board._notifySelection();
              showToast(`已生成「${title}」加入画布（双击可继续标注）`);
            }
          }
        } catch (err) {
          setAutoSaveStatus('saved');
          showToast('生成拼图失败：' + (err.message || err));
        } finally {
          setCollageBusy(false);
        }
      };
    }
    $('btn-stickers-board').onclick = () => openStickerModal('library');
    $('btn-stickers-focus').onclick = () => openStickerModal('library');

    // Sticker Modal & AI Batch Generator / Slicer bindings
    $('sticker-close').onclick = () => $('sticker-modal').classList.remove('open');
    $('sticker-tabs').querySelectorAll('button').forEach(btn => {
      btn.onclick = () => switchStickerTab(btn.dataset.tab);
    });
    $('forge-presets').querySelectorAll('.chip').forEach(ch => {
      ch.onclick = () => {
        $('forge-topic').value = ch.dataset.topic || ch.textContent;
        if (!$('forge-pack-name').value.trim()) $('forge-pack-name').value = ch.textContent;
      };
    });
    $('forge-grid').addEventListener('change', drawForgePreview);
    $('forge-upload-btn').onclick = () => $('forge-file-input').click();
    $('forge-file-input').onchange = (e) => {
      const f = e.target.files && e.target.files[0];
      if (!f) return;
      const r = new FileReader();
      r.onload = async () => {
        forgeSheetDataURL = r.result;
        forgeSheetImg = await loadImage(forgeSheetDataURL);
        drawForgePreview();
        $('forge-slice-btn').disabled = false;
        if (!$('forge-pack-name').value.trim()) {
          $('forge-pack-name').value = f.name.replace(/\.[^.]+$/, '');
        }
      };
      r.readAsDataURL(f);
      e.target.value = '';
    };
    $('forge-gen-btn').onclick = async () => {
      const topic = $('forge-topic').value.trim();
      if (!topic) { showToast('请先输入要批量生成的 Icon / 表情包主题'); $('forge-topic').focus(); return; }
      const { cols, rows } = parseForgeGrid();
      const btn = $('forge-gen-btn');
      btn.disabled = true;
      btn.textContent = `AI 正在生成 ${cols}×${rows} 合图…`;
      try {
        const res = await api('/api/stickers/generate-sheet', { topic, cols, rows, size: '1024x1024' });
        forgeSheetDataURL = res.dataUrl;
        forgeSheetImg = await loadImage(forgeSheetDataURL);
        drawForgePreview();
        $('forge-slice-btn').disabled = false;
        if (!$('forge-pack-name').value.trim()) $('forge-pack-name').value = topic.slice(0, 12);
        showToast(`已生成 ${cols}×${rows} 多格合图！核对红色裁剪线后点「一键裁剪入库」`);
      } catch (err) {
        showToast('AI 生成合图失败：' + err.message);
      } finally {
        btn.disabled = false;
        btn.textContent = 'AI 一键生成多格合图';
      }
    };
    $('forge-slice-btn').onclick = async () => {
      if (!forgeSheetDataURL) return;
      const { cols, rows } = parseForgeGrid();
      const packName = $('forge-pack-name').value.trim() || $('forge-topic').value.trim().slice(0, 14) || '自定义贴纸包';
      const removeBg = $('forge-removebg').checked;
      const btn = $('forge-slice-btn');
      btn.disabled = true;
      btn.textContent = '批量裁剪抠图中…';
      try {
        const res = await api('/api/stickers/slice', {
          sheetBase64: forgeSheetDataURL,
          packName, cols, rows, padRatio: 0.02, removeBg,
        });
        stickerPacksCache = res.packs || [];
        renderStickerPacks();
        switchStickerTab('library');
        showToast(`成功裁剪并入库 ${res.count} 枚透明手绘贴纸！`);
      } catch (err) {
        showToast('批量裁剪失败：' + err.message);
      } finally {
        btn.disabled = false;
        btn.textContent = '一键裁剪入库';
      }
    };

    bindCropCanvasEvents();

    const triggerImport = async () => {
      try {
        const res = await api('/api/items/open-dialog', {});
        if (!res.canceled) {
          await applyWorkspace(res, true);
          setAutoSaveStatus('saved');
          if (res.addedItem) showToast('已加入项目：' + res.addedItem.title);
        }
      } catch { $('file-input').click(); }
    };
    $('btn-import-img').onclick = triggerImport;
    $('empty-import').onclick = triggerImport;
    $('empty-blank').onclick = () => createBlankPage({ afterItemId: '', enterFocus: true });
    $('file-input').onchange = (e) => {
      uploadFiles(Array.from(e.target.files || []));
      e.target.value = '';
    };

    $('btn-arrange-grid').onclick = async () => {
      setAutoSaveStatus('saving');
      const res = await api('/api/projects/arrange', { mode: 'grid' });
      await applyWorkspace(res, false);
      board.fitAll();
      setAutoSaveStatus('saved');
      showToast('已按网格整齐排列');
    };
    $('btn-arrange-row').onclick = async () => {
      setAutoSaveStatus('saving');
      const res = await api('/api/projects/arrange', { mode: 'row' });
      await applyWorkspace(res, false);
      board.fitAll();
      setAutoSaveStatus('saved');
      showToast('已按横向流程排列');
    };
    $('btn-board-pan').onclick = () => {
      const next = !board.handMode;
      board.setHandMode(next);
      if (next) {
        showToast('抓手模式：按住鼠标拖动画布，松开自动切回选择（也可按住 空格 + 鼠标左键 抓取）');
      }
    };
    $('btn-export-all').onclick = async () => {
      const btn = $('btn-export-all');
      btn.disabled = true;
      try {
        const res = await api('/api/items/export-all', {});
        if (res.exported && res.exported.length) lastExportedPath = res.exported[0];
        showToast(`已批量导出 ${res.count} 张可逆 PNG 到 exports/（按 Ctrl+Shift+C 可复制项目地址）`);
      } catch (err) {
        showToast('批量导出失败：' + err.message);
      } finally { btn.disabled = false; }
    };
    $('btn-export-all-menu').onclick = (e) => {
      e.stopPropagation();
      openExportMenu($('btn-export-all-menu'), $('export-all-split'), false);
    };
    $('btn-export-menu').onclick = (e) => {
      e.stopPropagation();
      openExportMenu($('btn-export-menu'), $('export-split'), true);
    };
    $('exp-open-dir').onclick = async () => {
      closeExportMenu();
      await revealProjectFolder('exports');
    };
    $('exp-open-proj').onclick = async () => {
      closeExportMenu();
      await revealProjectFolder('');
    };
    $('exp-copy-proj-path').onclick = async () => {
      await copyProjectPath(workspace.project && workspace.project.dir, $('exp-copy-proj-path'));
      setTimeout(() => closeExportMenu(), 350);
    };

    // Capture modal
    $('cap-cancel').onclick = () => $('capture-modal').classList.remove('open');
    $('cap-snip-win').onclick = () => { $('capture-modal').classList.remove('open'); triggerSnip('window'); };
    $('cap-go').onclick = async () => {
      const query = $('cap-query').value.trim();
      const windowTitle = $('cap-window').value.trim();
      const fullPage = $('cap-fullpage').checked;
      if (!query && !windowTitle) { showToast('请输入网页 URL、应用名或选择一个窗口'); return; }
      $('cap-go').disabled = true;
      $('cap-go').textContent = fullPage && !windowTitle ? '整页滚动抓拍中…' : '抓拍中…';
      try {
        setAutoSaveStatus('saving');
        const res = await api('/api/capture', { query, windowTitle, fullPage });
        $('capture-modal').classList.remove('open');
        await applyWorkspace(res, true);
        setAutoSaveStatus('saved');
        if (res.addedItem) {
          showToast('抓拍成功，已自动保存到当前项目');
          await enterFocusMode(res.addedItem.id);
        }
      } catch (err) {
        showToast('抓拍失败：' + err.message);
      } finally {
        $('cap-go').disabled = false;
        $('cap-go').textContent = '抓拍并加入项目';
      }
    };

    // Orb & Hotkeys
    $('btn-orb-toggle').onclick = async () => {
      try {
        const res = await api('/api/host/action', { action: 'toggle-orb' });
        workspace.orbVisible = Boolean(res.orbVisible);
        $('orb-dot').classList.toggle('on', workspace.orbVisible);
        showToast(workspace.orbVisible ? '桌面悬浮截屏球已显示' : '桌面悬浮截屏球已隐藏');
      } catch (err) { showToast(err.message); }
    };
    $('btn-hotkeys').onclick = openHotkeysModal;
    $('hk-cancel').onclick = () => $('hotkey-modal').classList.remove('open');
    $('hk-save').onclick = async () => {
      try {
        const hk = {
          region: $('hk-region').value.trim(),
          window: $('hk-window').value.trim(),
          fullPage: $('hk-fullpage').value.trim(),
          toggleOrb: $('hk-orb').value.trim(),
        };
        const res = await api('/api/hotkeys', hk);
        workspace.hotkeys = res.hotkeys;
        $('hotkey-modal').classList.remove('open');
        showToast(res.warnings && res.warnings.length ? ('已保存（部分冲突：' + res.warnings[0] + '）') : '全局快捷键已生效');
      } catch (err) { showToast('保存快捷键失败：' + err.message); }
    };

    // Focus Dock Tools
    $('focus-dock').querySelectorAll('button[data-tool]').forEach(btn => {
      btn.addEventListener('click', () => {
        $('focus-dock').querySelectorAll('button[data-tool]').forEach(b => b.classList.remove('active'));
        btn.classList.add('active');
        editor.setTool(btn.dataset.tool);
      });
    });

    $('btn-undo').onclick = () => editor.undo();
    $('btn-redo').onclick = () => editor.redo();
    $('btn-save').onclick = () => exportCurrentItem(false);
    if ($('btn-export-mp4')) {
      $('btn-export-mp4').onclick = () => {
        closeExportMenu();
        exportCurrentItemAsMP4(false);
      };
    }
    $('btn-save-as').onclick = () => {
      closeExportMenu();
      exportCurrentItem(true);
    };

    // Zoom (topbar buttons + smooth cursor-centered mouse wheel zoom & middle-drag pan in Focus mode)
    const zoomFocusAt = (nextZoom, clientX, clientY) => {
      if (!editor || !editor.doc) return;
      const vp = $('viewport');
      const wrap = $('stage-wrap');
      const prevZoom = editor.zoom || 1;
      const clamped = Math.max(0.15, Math.min(5.0, nextZoom));
      if (Math.abs(clamped - prevZoom) < 0.0005) return;

      let anchorX = null, anchorY = null, offsetInVpX = 0, offsetInVpY = 0;
      if (vp && wrap && typeof clientX === 'number' && typeof clientY === 'number') {
        const vpRect = vp.getBoundingClientRect();
        const wrapRect = wrap.getBoundingClientRect();
        anchorX = (clientX - wrapRect.left) / prevZoom;
        anchorY = (clientY - wrapRect.top) / prevZoom;
        offsetInVpX = clientX - vpRect.left;
        offsetInVpY = clientY - vpRect.top;
      }

      editor.setZoom(clamped);
      if (vp && wrap && anchorX !== null) {
        const vpRect = vp.getBoundingClientRect();
        const newWrapRect = wrap.getBoundingClientRect();
        const curClientX = newWrapRect.left + anchorX * editor.zoom;
        const curClientY = newWrapRect.top + anchorY * editor.zoom;
        vp.scrollLeft += Math.round(curClientX - (vpRect.left + offsetInVpX));
        vp.scrollTop += Math.round(curClientY - (vpRect.top + offsetInVpY));
      }
      updateStatusBar();
    };

    document.addEventListener('pointerdown', (e) => {
      if (!e.target.closest || !e.target.closest('#slide-rail')) {
        slideRailFocused = false;
      }
    });
    const focusVp = $('viewport');
    if (focusVp) {
      focusVp.addEventListener('wheel', (e) => {
        if (viewMode !== 'focus' || pptState.open) return;
        if (e.target && e.target.closest('.inline-editor')) return;
        e.preventDefault();
        const step = e.ctrlKey
          ? Math.exp(-e.deltaY * 0.008)
          : (e.deltaY < 0 ? 1.12 : 1 / 1.12);
        zoomFocusAt((editor ? editor.zoom : 1) * step, e.clientX, e.clientY);
      }, { passive: false });

      // Middle-mouse drag to pan zoomed Focus canvas smoothly
      let focusPan = null;
      focusVp.addEventListener('pointerdown', (e) => {
        if (viewMode !== 'focus' || e.button !== 1) return;
        e.preventDefault();
        focusPan = { sx: e.clientX, sy: e.clientY, sl: focusVp.scrollLeft, st: focusVp.scrollTop };
        focusVp.classList.add('panning');
      });
      window.addEventListener('pointermove', (e) => {
        if (!focusPan) return;
        focusVp.scrollLeft = focusPan.sl - (e.clientX - focusPan.sx);
        focusVp.scrollTop = focusPan.st - (e.clientY - focusPan.sy);
      });
      window.addEventListener('pointerup', () => {
        if (!focusPan) return;
        focusPan = null;
        focusVp.classList.remove('panning');
      });
    }

    $('btn-zoom-in').onclick = () => {
      if (viewMode === 'board') board.setZoom(board.zoom * 1.18);
      else editor.setZoom(editor.zoom * 1.18);
      updateStatusBar();
    };
    $('btn-zoom-out').onclick = () => {
      if (viewMode === 'board') board.setZoom(board.zoom * 0.85);
      else editor.setZoom(editor.zoom / 1.18);
      updateStatusBar();
    };
    $('btn-zoom-fit').onclick = () => {
      if (viewMode === 'board') board.fitAll();
      else fitFocusZoom();
      updateStatusBar();
    };

    // Inspector bindings
    $('prop-item-title').addEventListener('change', async (e) => {
      const val = e.target.value.trim();
      const it = getActiveItem();
      if (!it || !val) return;
      it.title = val;
      setAutoSaveStatus('saving');
      await api('/api/items/update-meta', { itemId: it.id, title: val }).catch(() => {});
      setAutoSaveStatus('saved');
      renderFilmstrip();
      updateStatusBar();
    });
    $('prop-text').addEventListener('input', (e) => {
      mutateSelected(a => {
        if (a.label) {
          a.label.text = e.target.value;
          editor.syncCalloutArrow(a);
        }
      }, false);
    });
    $('prop-text').addEventListener('change', () => editor.commitHistory());
    const nextUnusedStepNumber = () => {
      const used = new Set(((editor.doc && editor.doc.annotations) || []).map(a => a.number || 0).filter(n => n > 0));
      let n = 1;
      while (used.has(n)) n++;
      return n;
    };
    $('prop-number').addEventListener('input', (e) => {
      const v = Math.max(0, Math.min(99, parseInt(e.target.value, 10) || 0));
      mutateSelected(a => { a.number = a.type === 'badge' ? Math.max(1, v) : v; });
    });
    $('btn-num-clear').onclick = () => mutateSelected(a => { a.number = 0; });
    $('btn-num-auto').onclick = () => mutateSelected(a => { a.number = nextUnusedStepNumber(); });
    $('btn-num-dec').onclick = () => mutateSelected(a => {
      const min = a.type === 'badge' ? 1 : 0;
      a.number = Math.max(min, (a.number || 0) - 1);
    });
    $('btn-num-inc').onclick = () => mutateSelected(a => {
      a.number = Math.min(99, (a.number || 0) + 1);
    });
    $('prop-note-fills').querySelectorAll('.swatch').forEach(sw => {
      sw.onclick = () => mutateSelected(a => { a.fill = sw.dataset.fill; });
    });
    $('prop-colors').querySelectorAll('.swatch').forEach(sw => {
      sw.onclick = () => mutateSelected(a => { a.color = sw.dataset.color; });
    });
    $('prop-color-custom').addEventListener('input', (e) => {
      mutateSelected(a => { a.color = e.target.value; }, false);
    });
    $('prop-color-custom').addEventListener('change', () => editor.commitHistory());
    $('prop-stroke').addEventListener('input', (e) => {
      const v = parseFloat(e.target.value);
      $('val-stroke').textContent = String(v);
      mutateSelected(a => { a.strokeWidth = v; }, false);
    });
    $('prop-stroke').addEventListener('change', () => editor.commitHistory());
    $('prop-rough').addEventListener('input', (e) => {
      const v = parseFloat(e.target.value);
      $('val-rough').textContent = String(v);
      mutateSelected(a => { a.roughness = v; }, false);
    });
    $('prop-rough').addEventListener('change', () => editor.commitHistory());
    const applyLabelFontSize = (rawVal, commit = false) => {
      const parsed = parseInt(rawVal, 10);
      if (!Number.isFinite(parsed)) return;
      const v = Math.max(12, Math.min(400, parsed));
      $('prop-fontsize').value = Math.min(200, v);
      if ($('prop-fontsize-num') && document.activeElement !== $('prop-fontsize-num')) {
        $('prop-fontsize-num').value = v;
      }
      setActiveSeg('prop-fontsize-presets', String(v));
      mutateSelected(a => {
        if (a.label) {
          a.label.fontSize = v;
          editor.syncCalloutArrow(a);
        }
      }, commit);
    };
    $('prop-fontsize').addEventListener('input', (e) => {
      applyLabelFontSize(e.target.value, false);
    });
    $('prop-fontsize').addEventListener('change', () => editor.commitHistory());
    if ($('prop-fontsize-num')) {
      $('prop-fontsize-num').addEventListener('input', (e) => {
        const parsed = parseInt(e.target.value, 10);
        if (Number.isFinite(parsed) && parsed >= 12) {
          applyLabelFontSize(parsed, false);
        }
      });
      $('prop-fontsize-num').addEventListener('change', (e) => {
        const parsed = parseInt(e.target.value, 10);
        const v = Number.isFinite(parsed) ? Math.max(12, Math.min(400, parsed)) : 24;
        e.target.value = v;
        applyLabelFontSize(v, true);
      });
    }
    bindSeg('prop-fontsize-presets', val => {
      applyLabelFontSize(val, true);
      if ($('prop-fontsize-num')) $('prop-fontsize-num').value = parseInt(val, 10);
    });

    function bindSeg(id, handler) {
      const el = $(id);
      if (!el) return;
      el.querySelectorAll('button').forEach(btn => { btn.onclick = () => handler(btn.dataset.val); });
    }
    bindSeg('prop-label-style', val => {
      const sel = editor.getSelected();
      if (sel && sel.type === 'text') editor._lastTextStyle = val;
      mutateSelected(a => { if (a.label) a.label.style = val; });
    });
    bindSeg('prop-arrow-bend-dir', val => mutateSelected(a => {
      if (!a.arrow) return;
      const cur = getArrowBend(a.arrow);
      const mag = Math.max(40, Math.abs(cur));
      if (val === 'left') setArrowBend(a.arrow, -mag);
      else if (val === 'right') setArrowBend(a.arrow, mag);
      else if (val === 'straight') setArrowBend(a.arrow, 0);
      else if (val === 'flip') setArrowBend(a.arrow, cur === 0 ? -40 : -cur);
    }));
    $('prop-arrow-bend').addEventListener('input', (e) => {
      const v = parseInt(e.target.value, 10);
      $('val-arrow-bend').textContent = Math.abs(v) < 4 ? '平直' : (v < 0 ? `左弯 ${Math.abs(v)}` : `右弯 ${v}`);
      mutateSelected(a => { if (a.arrow) setArrowBend(a.arrow, v); }, false);
    });
    $('prop-arrow-bend').addEventListener('change', () => editor.commitHistory());
    const revBtn = $('btn-arrow-reverse');
    if (revBtn) {
      revBtn.onclick = () => mutateSelected(a => reverseArrow(a));
    }
    bindSeg('prop-arrow-head', val => mutateSelected(a => { if (a.arrow) a.arrow.head = val; }));
    bindSeg('prop-highlight', val => mutateSelected(a => { a.highlight = val; }));
    bindSeg('prop-redact-style', val => mutateSelected(a => { a.redactStyle = val; }));
    bindSeg('prop-frame', val => {
      if (!editor.doc) return;
      editor.doc.canvas.frame = val;
      editor.commitHistory();
      editor.render();
      fitFocusZoom();
      syncCanvasInspector();
    });
    $('prop-frame-title').addEventListener('input', (e) => {
      if (!editor.doc) return;
      editor.doc.canvas.title = e.target.value;
      editor.render();
    });
    $('prop-frame-title').addEventListener('change', () => editor.commitHistory());

    $('btn-dup').onclick = () => editor.duplicateSelected();
    $('btn-delete').onclick = () => editor.deleteSelected();

    // Focus Inspector Layering & Grouping buttons
    $('btn-f-front').onclick = () => editor.reorderSelected('front');
    $('btn-f-forward').onclick = () => editor.reorderSelected('forward');
    $('btn-f-backward').onclick = () => editor.reorderSelected('backward');
    $('btn-f-back').onclick = () => editor.reorderSelected('back');
    $('btn-f-group').onclick = () => { if (editor.groupSelected()) showToast('已组合所选标注'); };
    $('btn-f-ungroup').onclick = () => { if (editor.ungroupSelected()) showToast('已解散标注组合'); };

    // Board Floating Selection Context Bar buttons
    $('sel-group').onclick = () => { if (board.groupSelected()) showToast('已组合所选元素'); };
    $('sel-ungroup').onclick = () => { if (board.ungroupSelected()) showToast('已解散组合'); };
    $('sel-front').onclick = () => board.reorderSelection('front');
    $('sel-forward').onclick = () => board.reorderSelection('forward');
    $('sel-backward').onclick = () => board.reorderSelection('backward');
    $('sel-back').onclick = () => board.reorderSelection('back');
    $('sel-align-left').onclick = () => board.alignSelected('left');
    $('sel-align-center').onclick = () => board.alignSelected('centerX');
    $('sel-align-top').onclick = () => board.alignSelected('top');
    $('sel-align-dist').onclick = () => board.alignSelected('distributeX');
    $('sel-dup').onclick = () => duplicateBoardSelection();
    $('sel-del').onclick = () => deleteBoardSelection();

    const vp = $('viewport');
    vp.addEventListener('dragover', (e) => { e.preventDefault(); vp.classList.add('drag-over'); });
    vp.addEventListener('dragleave', () => vp.classList.remove('drag-over'));
    vp.addEventListener('drop', (e) => {
      e.preventDefault();
      vp.classList.remove('drag-over');
      const files = Array.from((e.dataTransfer && e.dataTransfer.files) || []);
      if (files.length > 0) uploadFiles(files);
    });

    // Global Ctrl+V paste image OR Excel/CSV/Markdown table directly onto Project Board!
    let lastDirectPasteAt = 0;
    window.addEventListener('paste', async (e) => {
      const tag = (e.target && e.target.tagName) || '';
      if (tag === 'INPUT' || tag === 'TEXTAREA') return;
      if (Date.now() - lastCardPasteAt < 300 || Date.now() - lastDirectPasteAt < 300) {
        e.preventDefault();
        return;
      }
      const items = Array.from((e.clipboardData && e.clipboardData.items) || []);
      const imgs = items.filter(it => it.type && it.type.startsWith('image/')).map(it => it.getAsFile()).filter(Boolean);
      if (imgs.length > 0) {
        e.preventDefault();
        if (viewMode === 'focus' && !document.querySelector('.modal-backdrop.open')) {
          const urls = [];
          for (const f of imgs) {
            try { urls.push(await readFileAsDataURL(f)); } catch {}
          }
          if (slideRailFocused) {
            await pasteClipboardAsNewItem({
              afterItemID: activeItemId || '',
              enterFocus: true,
              rawEntries: urls.map(u => ({ dataUrl: u, title: '' })),
            });
            return;
          }
          const added = await pasteClipboardDataURLs(urls, null);
          if (added > 0) showToast('已粘贴为上层贴纸，可拖拽缩放与编号（Ctrl+Shift+V 可贴为独立图片）');
          return;
        }
        const pt = viewMode === 'board' ? board.getViewportCenterWorld() : null;
        uploadFiles(imgs, pt);
        return;
      }
      if (viewMode === 'focus') {
        if (!document.querySelector('.modal-backdrop.open')) {
          if (slideRailFocused && cardClipboard && cardClipboard.totalCount > 0) {
            e.preventDefault();
            pasteCardClipboard({ afterItemID: activeItemId || '' });
            return;
          }
          const hasText = (e.clipboardData && (e.clipboardData.getData('text/plain') || e.clipboardData.getData('text/html')));
          if (!hasText) {
            e.preventDefault();
            if (slideRailFocused) {
              pasteClipboardAsNewItem({ afterItemID: activeItemId || '', enterFocus: true });
            } else {
              pasteClipboardAsSticker(null);
            }
          }
        }
        return;
      }
      if (viewMode !== 'board') return;
      if (document.querySelector('.modal-backdrop.open')) return;
      const html = e.clipboardData && e.clipboardData.getData('text/html');
      const plain = e.clipboardData && e.clipboardData.getData('text/plain');
      if (!html && !plain) {
        e.preventDefault();
        if (cardClipboard && cardClipboard.totalCount > 0) {
          pasteCardClipboard({ dropPos: board.getViewportCenterWorld() });
          return;
        }
        await pasteClipboardAsNewItem({ dropPos: board.getViewportCenterWorld(), enterFocus: false });
        return;
      }
      const htmlMat = parseHTMLTableMatrix(html);
      if (htmlMat && htmlMat.length > 0 && (htmlMat.length > 1 || htmlMat[0].length > 1)) {
        e.preventDefault();
        setAutoSaveStatus('saving');
        try {
          const center = board.getViewportCenterWorld();
          const res = await api('/api/tables/import', {
            title: '粘贴表格',
            matrix: htmlMat,
            firstRowHeader: true,
            x: Math.round(center.x - 450),
            y: Math.round(center.y - 180),
          });
          await applyWorkspace(res, true);
          setAutoSaveStatus('saved');
          showToast(`已直接粘贴创建表格（${res.table.rows.length} 行 × ${res.table.columns.length} 列）`);
        } catch (err) {
          showToast('粘贴表格失败：' + err.message);
        }
        return;
      }
      if (looksLikeTabularPlainText(plain)) {
        e.preventDefault();
        setAutoSaveStatus('saving');
        try {
          const center = board.getViewportCenterWorld();
          const res = await api('/api/tables/import', {
            title: '粘贴表格',
            text: plain,
            firstRowHeader: true,
            x: Math.round(center.x - 450),
            y: Math.round(center.y - 180),
          });
          await applyWorkspace(res, true);
          setAutoSaveStatus('saved');
          showToast(`已直接粘贴创建表格（${res.table.rows.length} 行 × ${res.table.columns.length} 列）`);
        } catch (err) {
          showToast('粘贴表格失败：' + err.message);
        }
      }
    });

    // Keyboard shortcuts
    const keyToolMap = {
      v: 'select', m: 'marquee', c: 'callout', s: 'note', a: 'arrow', p: 'pen', t: 'text',
      r: 'rect', o: 'ellipse', n: 'badge', h: 'highlight', x: 'redact',
    };
    window.addEventListener('keydown', (e) => {
      const tag = (e.target && e.target.tagName) || '';
      const inpType = (e.target && e.target.type) || '';
      const typing = tag === 'TEXTAREA' || (tag === 'INPUT' && !['range', 'checkbox', 'radio', 'color', 'button'].includes(inpType));

      // PPT Presentation Player captures all keys while open
      if (pptState.open) {
        if (e.key === 'Escape') {
          e.preventDefault();
          if (pptState.blackout) togglePPTBlackout(false);
          else closePPTPlayer();
          return;
        }
        if (e.key === 'ArrowRight' || e.key === 'ArrowDown' || e.key === 'PageDown' || e.key === ' ' || e.key === 'Enter') {
          e.preventDefault(); pptStep(1); return;
        }
        if (e.key === 'ArrowLeft' || e.key === 'ArrowUp' || e.key === 'PageUp' || e.key === 'Backspace') {
          e.preventDefault(); pptStep(-1); return;
        }
        if (e.key === 'Home') { e.preventDefault(); pptGoTo(0); return; }
        if (e.key === 'End') {
          const items = (workspace.project && workspace.project.items) || [];
          e.preventDefault(); pptGoTo(Math.max(0, items.length - 1)); return;
        }
        const pk = e.key.toLowerCase();
        if (pk === 'f') { e.preventDefault(); setPPTFullscreen(!pptState.fullscreen); return; }
        if (pk === 'l') { e.preventDefault(); togglePPTLaser(); return; }
        if (pk === 'g') { e.preventDefault(); togglePPTStrip(); return; }
        if (pk === 'b') { e.preventDefault(); togglePPTBlackout(); return; }
        return;
      }

      // F5 starts PPT from Slide 1; Shift+F5 starts from current slide
      if (e.key === 'F5' && !typing) {
        e.preventDefault();
        openPPTPlayer(e.shiftKey);
        return;
      }

      if (e.key === 'Escape') {
        closeContextMenu();
        if (board && board.handMode) { board.setHandMode(false); return; }
        if (board && board.drawSectionMode) { board.setDrawSectionMode(false); $('btn-add-section').classList.remove('active'); return; }
        if ($('ai-config-modal').classList.contains('open')) { $('ai-config-modal').classList.remove('open'); return; }
        if ($('table-import-modal').classList.contains('open')) { $('table-import-modal').classList.remove('open'); return; }
        if ($('batch-gen-modal').classList.contains('open')) {
          if (!bgState.running) $('batch-gen-modal').classList.remove('open');
          return;
        }
        if ($('sticker-modal').classList.contains('open')) { $('sticker-modal').classList.remove('open'); return; }
        if ($('crop-modal').classList.contains('open')) { $('crop-modal').classList.remove('open'); cropCtxState = null; return; }
        if ($('capture-modal').classList.contains('open')) { $('capture-modal').classList.remove('open'); return; }
        if ($('proj-menu') && $('proj-menu').classList.contains('open')) { closeProjectMenu(); return; }
        if ($('export-menu') && $('export-menu').classList.contains('open')) { closeExportMenu(); return; }
        if ($('new-proj-modal').classList.contains('open')) { $('new-proj-modal').classList.remove('open'); return; }
        if ($('hotkey-modal').classList.contains('open')) { $('hotkey-modal').classList.remove('open'); return; }
        if (!typing && viewMode === 'focus') {
          if (gifTimeline && gifTimeline.expanded) {
            gifTimeline.closeDrawer();
            return;
          }
          enterBoardMode();
          return;
        }
        if (!typing && viewMode === 'board') {
          if (board.selected.size > 0) board.clearSelection();
          else if (cardClipboard) { clearCardClipboard(); showToast('已取消卡片剪贴板'); }
          return;
        }
      }
      if (typing) return;

      if (e.shiftKey && e.key === '!') {
        e.preventDefault();
        if (viewMode === 'board') board.fitAll(); else fitFocusZoom();
        return;
      }

      if ((e.ctrlKey || e.metaKey) && e.shiftKey && e.key.toLowerCase() === 'c') {
        const sel = window.getSelection && window.getSelection();
        if (!sel || sel.isCollapsed) {
          e.preventDefault();
          copyProjectPath(workspace.project && workspace.project.dir);
          return;
        }
      }

      if ((e.ctrlKey || e.metaKey) && e.shiftKey && e.key.toLowerCase() === 'v') {
        e.preventDefault();
        lastDirectPasteAt = Date.now();
        if (viewMode === 'focus') {
          pasteClipboardAsNewItem({ afterItemID: activeItemId || '', enterFocus: true });
        } else if (viewMode === 'board' && board) {
          pasteClipboardAsNewItem({ dropPos: board.getViewportCenterWorld(), enterFocus: false });
        }
        return;
      }

      if (viewMode === 'board') {
        const mod = e.ctrlKey || e.metaKey;
        const k = e.key.toLowerCase();
        if (mod && k === 'z') {
          e.preventDefault();
          if (e.shiftKey) boardRedo(); else boardUndo();
          return;
        }
        if (mod && k === 'y') {
          e.preventDefault();
          boardRedo();
          return;
        }
        if (mod && k === 'g') {
          e.preventDefault();
          if (e.shiftKey) { if (board.ungroupSelected()) showToast('已解散组合'); }
          else { if (board.groupSelected()) showToast('已组合所选元素'); }
          return;
        }
        if (mod && (e.key === ']' || e.key === '}')) {
          e.preventDefault();
          board.reorderSelection(e.shiftKey ? 'front' : 'forward');
          return;
        }
        if (mod && (e.key === '[' || e.key === '{')) {
          e.preventDefault();
          board.reorderSelection(e.shiftKey ? 'back' : 'backward');
          return;
        }
        if (mod && k === 'a') { e.preventDefault(); board.selectAll(); return; }
        if (mod && k === 'c') {
          if (board.selected.size > 0) {
            e.preventDefault();
            copyBoardSelection('copy');
          }
          return;
        }
        if (mod && k === 'x') {
          if (board.selected.size > 0) {
            e.preventDefault();
            copyBoardSelection('cut');
          }
          return;
        }
        if (mod && k === 'v') {
          if (cardClipboard && cardClipboard.totalCount > 0) {
            e.preventDefault();
            lastCardPasteAt = Date.now();
            pasteCardClipboard({ dropPos: board.getViewportCenterWorld() });
          }
          return;
        }
        if (mod && k === 'd') { e.preventDefault(); duplicateBoardSelection(); return; }
        if (e.key === 'Delete' || e.key === 'Backspace') {
          if (board.selected.size > 0) { e.preventDefault(); deleteBoardSelection(); }
          return;
        }
        if (k === 's' && !mod && !e.altKey) {
          e.preventDefault();
          addBoardNote();
        } else if (k === 'g' && !mod && !e.altKey) {
          e.preventDefault();
          addBoardTable();
        } else if (k === 'f' && !mod && !e.altKey) {
          e.preventDefault();
          $('btn-add-section').click();
        } else if (k === 'h' && !mod && !e.altKey) {
          e.preventDefault();
          $('btn-board-pan').click();
        } else if (k === 'v' && !mod && !e.altKey) {
          e.preventDefault();
          if (board.handMode) board.setHandMode(false);
          if (board.drawSectionMode) {
            board.setDrawSectionMode(false);
            $('btn-add-section').classList.remove('active');
          }
        }
        return;
      }

      const mod = e.ctrlKey || e.metaKey;
      const k = e.key.toLowerCase();
      if (mod && k === 's') { e.preventDefault(); exportCurrentItem(e.shiftKey); return; }
      if (mod && k === 'z') {
        e.preventDefault();
        if (e.shiftKey) { if (editor.canRedo()) { editor.redo(); showToast('已重做标注'); } }
        else { if (editor.canUndo()) { editor.undo(); showToast('已撤销标注'); } }
        return;
      }
      if (mod && k === 'y') {
        e.preventDefault();
        if (editor.canRedo()) { editor.redo(); showToast('已重做标注'); }
        return;
      }
      if (mod && k === 'c') {
        e.preventDefault();
        if (slideRailFocused) copySlideSelection('copy');
        else copyPNG();
        return;
      }
      if (mod && k === 'x') {
        if (slideRailFocused) {
          e.preventDefault();
          copySlideSelection('cut');
        }
        return;
      }
      if (mod && k === 'v') {
        if (slideRailFocused && cardClipboard && cardClipboard.totalCount > 0) {
          e.preventDefault();
          lastCardPasteAt = Date.now();
          pasteCardClipboard({ afterItemID: activeItemId || '' });
        }
        return;
      }
      if (mod && k === 'a') {
        e.preventDefault();
        if (slideRailFocused) {
          const items = (workspace.project && workspace.project.items) || [];
          slideSelectedIds = new Set(items.map(it => it.id));
          syncSlideSelectionUI();
        } else {
          editor.selectAll();
        }
        return;
      }
      if (mod && k === 'd') { e.preventDefault(); editor.duplicateSelected(); return; }
      if (mod && k === 'g') {
        e.preventDefault();
        if (e.shiftKey) { if (editor.ungroupSelected()) showToast('已解散标注组合'); }
        else { if (editor.groupSelected()) showToast('已组合所选标注'); }
        return;
      }
      if (mod && (e.key === ']' || e.key === '}')) {
        e.preventDefault();
        editor.reorderSelected(e.shiftKey ? 'front' : 'forward');
        return;
      }
      if (mod && (e.key === '[' || e.key === '{')) {
        e.preventDefault();
        editor.reorderSelected(e.shiftKey ? 'back' : 'backward');
        return;
      }
      if (e.key === 'PageUp' || (e.altKey && e.key === 'ArrowUp')) { e.preventDefault(); stepFocusSlide(-1); return; }
      if (e.key === 'PageDown' || (e.altKey && e.key === 'ArrowDown')) { e.preventDefault(); stepFocusSlide(1); return; }
      if (gifTimeline && gifTimeline.isGIF && !mod && !e.altKey) {
        if (e.key === ' ') { e.preventDefault(); gifTimeline.toggleAnyPlay(); return; }
        if (gifTimeline.expanded) {
          if (e.key === ',') { e.preventDefault(); gifTimeline.stepFrame(-1); return; }
          if (e.key === '.') { e.preventDefault(); gifTimeline.stepFrame(1); return; }
        }
      }
      if (e.shiftKey && !mod && !e.altKey && k === 'n') { e.preventDefault(); createBlankPage(); return; }
      if (e.key === 'Delete' || e.key === 'Backspace') {
        if (slideRailFocused) {
          const selIds = getSelectedSlideIds();
          if (selIds.length > 0) {
            e.preventDefault();
            deleteSlideItems(selIds);
          }
          return;
        }
        if (editor.selectedIds.size > 0) {
          e.preventDefault();
          editor.deleteSelected();
        }
        return;
      }
      if (slideRailFocused && !e.shiftKey && !mod && !e.altKey && (e.key === 'ArrowUp' || e.key === 'ArrowDown')) {
        e.preventDefault();
        stepFocusSlide(e.key === 'ArrowUp' ? -1 : 1);
        return;
      }
      const step = e.shiftKey ? 10 : 2;
      if (e.key === 'ArrowLeft') { e.preventDefault(); editor.nudgeSelected(-step, 0); return; }
      if (e.key === 'ArrowRight') { e.preventDefault(); editor.nudgeSelected(step, 0); return; }
      if (e.key === 'ArrowUp') { e.preventDefault(); editor.nudgeSelected(0, -step); return; }
      if (e.key === 'ArrowDown') { e.preventDefault(); editor.nudgeSelected(0, step); return; }

      const tool = keyToolMap[e.key.toLowerCase()];
      if (tool && !e.ctrlKey && !e.metaKey && !e.altKey) {
        const btn = $('focus-dock').querySelector(`button[data-tool="${tool}"]`);
        if (btn) btn.click();
      }
    });
  }

  function connectSSE() {
    const es = new EventSource('/api/events');
    es.onmessage = async (ev) => {
      try {
        const msg = JSON.parse(ev.data);
        if (msg.type === 'server_shutdown') {
          es.close();
          return;
        } else if (msg.type === 'project_changed' || msg.type === 'item_added') {
          const fresh = await api('/api/workspace');
          await applyWorkspace(fresh, true);
          setAutoSaveStatus('saved');
          if (msg.type === 'item_added' && msg.payload && msg.payload.source === 'gif') {
            showToast('已收录录制的 GIF 到当前项目');
          } else if (msg.type === 'item_added' && msg.payload && msg.payload.source === 'orb') {
            showToast(`桌面悬浮球拖入 +${msg.payload.count || 1} 张图片到当前项目`);
          } else if (msg.type === 'item_added' && msg.payload && msg.payload.source === 'scroll') {
            const fr = msg.payload.frames || 1;
            const hh = msg.payload.height ? ` · 高 ${msg.payload.height}px` : '';
            showToast(`滚动长截屏完成（已智能拼接 ${fr} 帧${hh}）`);
          }
        } else if (msg.type === 'scroll_capture_progress' && msg.payload) {
          if (msg.payload.status === 'error') {
            showToast(msg.payload.error || '滚动长截屏失败');
          }
        } else if (msg.type === 'focus_item' && msg.payload && msg.payload.itemId) {
          const fresh = await api('/api/workspace');
          await applyWorkspace(fresh, true);
          await enterFocusMode(msg.payload.itemId);
        } else if (msg.type === 'open_capture_modal') {
          openCaptureModal((msg.payload && msg.payload.mode) || 'fullpage');
        } else if (msg.type === 'language_changed' && msg.payload && msg.payload.language) {
          if (window.I18N) {
            await window.I18N.setLanguage(msg.payload.language, { persist: false });
            syncBrandVersion();
            if (board) board.render();
            renderFilmstrip();
            updateStatusBar();
            if (viewMode === 'focus' && editor) editor.render();
          }
        } else if (msg.type === 'update_status' && msg.payload) {
          if (typeof window.__syncUpdateUI === 'function') {
            window.__syncUpdateUI(msg.payload);
          }
        } else if (msg.type === 'orb_visibility' && msg.payload) {
          workspace.orbVisible = Boolean(msg.payload.visible);
          $('orb-dot').classList.toggle('on', workspace.orbVisible);
        }
      } catch {}
    };
  }

  async function init() {
    board = new window.ProjectBoard({
      container: $('board-viewport'),
      worldEl: $('board-world'),
      onOpenItem: (id) => enterFocusMode(id),
      onMoveItem: (id, x, y) => {
        setAutoSaveStatus('saving');
        api('/api/items/update-meta', { itemId: id, boardX: x, boardY: y })
          .then(() => setAutoSaveStatus('saved'))
          .catch(() => {});
      },
      onScaleItem: (id, scale) => {
        setAutoSaveStatus('saving');
        api('/api/items/scale', { itemId: id, scale })
          .then(() => setAutoSaveStatus('saved'))
          .catch(() => {});
      },
      onCropItem: (item) => openCropModal(item),
      onRenameItem: async (id, title) => {
        setAutoSaveStatus('saving');
        await api('/api/items/update-meta', { itemId: id, title });
        const fresh = await api('/api/workspace');
        await applyWorkspace(fresh, true);
        setAutoSaveStatus('saved');
      },
      onDeleteItem: async (id) => {
        if (!window.confirm('确定从当前项目删除这张图片吗？')) return;
        pushBoardUndoSnapshot();
        setAutoSaveStatus('saving');
        const fresh = await api('/api/items/delete', { itemId: id });
        if (activeItemId === id) activeItemId = null;
        await applyWorkspace(fresh, true);
        setAutoSaveStatus('saved');
      },
      onExportItem: (item) => exportBoardItem(item),
      onUpdateNote: (note) => {
        setAutoSaveStatus('saving');
        api('/api/notes/update', note)
          .then(() => setAutoSaveStatus('saved'))
          .catch(() => setAutoSaveStatus('saving', '保存重试中'));
      },
      onDeleteNote: async (noteId) => {
        pushBoardUndoSnapshot();
        setAutoSaveStatus('saving');
        await api('/api/notes/delete', { id: noteId });
        if (workspace.project && workspace.project.notes) {
          workspace.project.notes = workspace.project.notes.filter(n => n.id !== noteId);
        }
        updateBoardEmptyVisibility();
        board.render();
        updateStatusBar();
        setAutoSaveStatus('saved');
      },
      onUpdateTable: (tbl) => {
        setAutoSaveStatus('saving');
        api('/api/tables/update', tbl)
          .then(() => setAutoSaveStatus('saved'))
          .catch(() => setAutoSaveStatus('saving', '保存重试中'));
      },
      onDeleteTable: async (tblId) => {
        if (!window.confirm('确定删除这张表格吗？')) return;
        pushBoardUndoSnapshot();
        setAutoSaveStatus('saving');
        await api('/api/tables/delete', { id: tblId });
        if (workspace.project && workspace.project.tables) {
          workspace.project.tables = workspace.project.tables.filter(t => t.id !== tblId);
        }
        updateBoardEmptyVisibility();
        board.render();
        updateStatusBar();
        setAutoSaveStatus('saved');
      },
      onUploadCellImage: async (file) => {
        const base64 = await new Promise((resolve) => {
          const r = new FileReader();
          r.onload = () => resolve(r.result);
          r.readAsDataURL(file);
        });
        setAutoSaveStatus('saving');
        const res = await api('/api/assets/upload', { prefix: 'cell', base64 });
        setAutoSaveStatus('saved');
        return res.asset || '';
      },
      onOpenURL: (url) => {
        api('/api/open-url', { url }).catch(() => window.open(url, '_blank'));
      },
      onOpenTableBatchGen: (tblId) => openBatchGenModal(tblId),
      onOpenTableImport: (tblId) => openTableImportModal(tblId),
      onCreateSectionRect: (rect) => {
        $('btn-add-section').classList.remove('active');
        addBoardSection(rect);
      },
      onHandModeChange: (active) => {
        const panBtn = $('btn-board-pan');
        if (panBtn) panBtn.classList.toggle('active', active);
        if (active && $('btn-add-section')) $('btn-add-section').classList.remove('active');
      },
      onUpdateSection: (sec) => {
        setAutoSaveStatus('saving');
        api('/api/sections/update', sec)
          .then(() => setAutoSaveStatus('saved'))
          .catch(() => {});
      },
      onDeleteSection: async (secId) => {
        pushBoardUndoSnapshot();
        setAutoSaveStatus('saving');
        await api('/api/sections/delete', { id: secId });
        if (workspace.project && workspace.project.sections) {
          workspace.project.sections = workspace.project.sections.filter(s => s.id !== secId);
        }
        updateBoardEmptyVisibility();
        board.render();
        updateStatusBar();
        setAutoSaveStatus('saved');
        showToast('已移除组织区域框（框内元素均已保留）');
      },
      onDropFilesAt: (files, pt) => uploadFiles(files, pt),
      onDragOutItems: (ids) => startExternalDragForItems(ids),
      onBatchPatch: (patches) => {
        setAutoSaveStatus('saving');
        api('/api/board/batch', { patches })
          .then(() => setAutoSaveStatus('saved'))
          .catch(() => setAutoSaveStatus('saving', '保存重试中'));
      },
      onDuplicateObject: (kind, id) => {
        board.selectObject(kind, id);
        duplicateBoardSelection();
      },
      onDropElementToCell: async (payload) => {
        pushBoardUndoSnapshot();
        setAutoSaveStatus('saving');
        try {
          const fresh = await api('/api/tables/drop-element', payload);
          board.clearSelection();
          await applyWorkspace(fresh, true);
          setAutoSaveStatus('saved');
          showToast(payload.kind === 'item'
            ? (payload.keepOriginal ? '已复制图片到表格单元格' : '已将图片收入表格单元格（点图片右上角可取出回画布）')
            : (payload.keepOriginal ? '已复制贴纸内容到单元格' : '已将 Note 贴纸收入表格单元格'));
        } catch (err) {
          showToast('放入表格失败：' + err.message);
        }
      },
      onExtractCellImage: async (tableId, rowId, colId) => {
        pushBoardUndoSnapshot();
        setAutoSaveStatus('saving');
        try {
          const fresh = await api('/api/tables/extract-cell', { tableId, rowId, colId });
          await applyWorkspace(fresh, true);
          setAutoSaveStatus('saved');
          showToast('已将单元格图片取出到画布');
        } catch (err) {
          showToast('取出图片失败：' + err.message);
        }
      },
      onSelectionChange: (info) => updateBoardSelectionBar(info),
      onContextMenu: (ctx) => showBoardContextMenu(ctx),
      onBeforeMutate: () => pushBoardUndoSnapshot(),
      onViewChange: (bs) => {
        if (viewMode === 'board') {
          updateStatusBar();
          scheduleBoardViewportSave(bs);
        }
      },
    });

    editor = new window.MarkEditor({
      baseCanvas: $('base-canvas'),
      overlayCanvas: $('overlay-canvas'),
      gifBgEl: $('gif-bg'),
      inlineEditor: $('inline-editor'),
      onChange: (doc) => {
        scheduleDocSave(doc);
        updateStatusBar();
        renderFilmstrip();
        if (gifTimeline && gifTimeline.isGIF) gifTimeline.syncDocState();
      },
      onSelect: (ann) => {
        syncInspector(ann);
        if (gifTimeline && gifTimeline.expanded) gifTimeline.syncSelection();
      },
      onContextMenu: (ctx) => showFocusContextMenu(ctx),
    });

    if (window.GIFTimelineController) {
      gifTimeline = new window.GIFTimelineController({
        editor,
        onDocChange: () => {
          if (editor && editor.doc) {
            scheduleDocSave(editor.doc);
            updateStatusBar();
          }
        },
        onSelectAnnotation: (ann) => syncInspector(ann),
        onStateChange: ({ expanded, playing, layoutChanged }) => {
          syncFocusMediaControls(true, !playing);
          if (layoutChanged) {
            requestAnimationFrame(() => fitFocusZoom());
          }
        },
      });
    }

    const origSetTool = editor.setTool.bind(editor);
    editor.setTool = (t) => {
      origSetTool(t);
      $('focus-dock').querySelectorAll('button[data-tool]').forEach(b => {
        b.classList.toggle('active', b.dataset.tool === t);
      });
    };

    bindUI();
    connectSSE();

    try {
      await ensureFonts();
      const data = await api('/api/workspace');
      if (window.I18N) {
        const initLang = data.language || (data.uiState && data.uiState.language) || 'en-US';
        await window.I18N.init(initLang);
      }
      if (data.update && typeof window.__syncUpdateUI === 'function') {
        window.__syncUpdateUI(data.update);
      }
      uiRestoring = true;
      try {
        const ui = data.uiState || {};
        if (ui.slideRailCollapsed) {
          $('slide-rail').classList.add('collapsed');
          $('btn-slide-toggle').textContent = '»';
        }
        await applyWorkspace(data, false);
        // Restore remembered viewMode (single-image focus vs infinite board) when no one-shot jump was requested
        if (!data.initialFocus && ui.viewMode === 'focus') {
          const items = (workspace.project && workspace.project.items) || [];
          if (items.length > 0) {
            const targetId = items.some(i => i.id === ui.activeItemId) ? ui.activeItemId : items[0].id;
            await enterFocusMode(targetId);
          }
        }
      } finally {
        uiRestoring = false;
      }
      setAutoSaveStatus('saved', '已自动保存');
    } catch (err) {
      showToast('加载工作台失败：' + err.message);
    }
  }

  window.addEventListener('DOMContentLoaded', init);
})();
