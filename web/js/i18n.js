// Handraw Mark Universal i18n Engine (12 Idiomatic Locales, Default: en-US)
// Supports declarative keys, live zero-reload DOM sync, RTL Arabic safety, and dynamic templates.
(function (global) {
  'use strict';

  const DEFAULT_LANG = 'en-US';
  const LANGUAGES = [
    { code: 'en-US', nativeName: 'English (US)', short: 'EN', dir: 'ltr' },
    { code: 'zh-CN', nativeName: '简体中文', short: '简中', dir: 'ltr' },
    { code: 'zh-TW', nativeName: '繁體中文（台灣）', short: '繁中', dir: 'ltr' },
    { code: 'ja-JP', nativeName: '日本語', short: 'JA', dir: 'ltr' },
    { code: 'ko-KR', nativeName: '한국어', short: 'KO', dir: 'ltr' },
    { code: 'de-DE', nativeName: 'Deutsch', short: 'DE', dir: 'ltr' },
    { code: 'fr-FR', nativeName: 'Français', short: 'FR', dir: 'ltr' },
    { code: 'es-ES', nativeName: 'Español', short: 'ES', dir: 'ltr' },
    { code: 'pt-BR', nativeName: 'Português (Brasil)', short: 'PT', dir: 'ltr' },
    { code: 'ru-RU', nativeName: 'Русский', short: 'RU', dir: 'ltr' },
    { code: 'it-IT', nativeName: 'Italiano', short: 'IT', dir: 'ltr' },
    { code: 'ar-SA', nativeName: 'العربية', short: 'AR', dir: 'rtl' },
  ];

  const SKIP_TEXT_SELECTORS = [
    '.ab-title',
    '.slide-title',
    '.sticky-title',
    '.sticky-body',
    '.ctbl-title',
    '.ctbl-text',
    '.ctbl-col-name',
    '.sec-title',
    '.proj-pill-name',
    '.proj-name',
    '.ppt-title',
    '.ppt-strip-cap',
    '.inline-editor',
    '[data-no-i18n]',
  ].join(',');

  const CJK_RE = /[\u4e00-\u9fff]/;

  const cache = new Map();
  let curLang = DEFAULT_LANG;
  let curPack = null;
  let enPack = null;
  let observer = null;
  let applying = false;
  const listeners = new Set();

  function normalizeLang(lang) {
    const s = String(lang || '').trim().toLowerCase().replace(/_/g, '-');
    if (!s || s.startsWith('en')) return 'en-US';
    if (s === 'zh-tw' || s === 'zh-hk' || s === 'zh-hant') return 'zh-TW';
    if (s.startsWith('zh')) return 'zh-CN';
    if (s.startsWith('ja')) return 'ja-JP';
    if (s.startsWith('ko')) return 'ko-KR';
    if (s.startsWith('de')) return 'de-DE';
    if (s.startsWith('fr')) return 'fr-FR';
    if (s.startsWith('es')) return 'es-ES';
    if (s.startsWith('pt')) return 'pt-BR';
    if (s.startsWith('ru')) return 'ru-RU';
    if (s.startsWith('it')) return 'it-IT';
    if (s.startsWith('ar')) return 'ar-SA';
    return DEFAULT_LANG;
  }

  function getLangMeta(code) {
    const norm = normalizeLang(code);
    return LANGUAGES.find(l => l.code === norm) || LANGUAGES[0];
  }

  async function loadPack(code) {
    const norm = normalizeLang(code);
    if (cache.has(norm)) return cache.get(norm);
    const res = await fetch(`/locales/${encodeURIComponent(norm)}.json?v=1`, { cache: 'no-cache' });
    if (!res.ok) throw new Error(`Failed to load locale ${norm}`);
    const data = await res.json();
    cache.set(norm, data);
    return data;
  }

  function formatVars(template, vars) {
    if (!vars) return template;
    return String(template).replace(/\{(\w+)\}/g, (_, k) => (vars[k] !== undefined && vars[k] !== null ? String(vars[k]) : ''));
  }

  function lookupPhrase(raw, pack) {
    if (!pack || !pack.phrases) return null;
    if (Object.prototype.hasOwnProperty.call(pack.phrases, raw)) return pack.phrases[raw];
    const trimmed = raw.trim();
    if (trimmed !== raw && Object.prototype.hasOwnProperty.call(pack.phrases, trimmed)) {
      const leading = raw.slice(0, raw.indexOf(trimmed));
      const trailing = raw.slice(raw.indexOf(trimmed) + trimmed.length);
      return leading + pack.phrases[trimmed] + trailing;
    }
    return null;
  }

  function applyPattern(str, pack) {
    if (!pack || !Array.isArray(pack.patterns)) return null;
    for (const pat of pack.patterns) {
      if (!pat || typeof pat.re !== 'string' || typeof pat.out !== 'string') continue;
      if (!pat._re) pat._re = new RegExp(pat.re);
      const m = str.match(pat._re);
      if (m) {
        return pat.out.replace(/\$(\d+)/g, (_, idx) => {
          const val = m[Number(idx)];
          return val !== undefined ? val : '';
        });
      }
    }
    return null;
  }

  function translateSegment(str, pack) {
    if (!str || typeof str !== 'string') return str;
    if (!CJK_RE.test(str)) return str;
    const direct = lookupPhrase(str, pack);
    if (direct !== null) return direct;
    const patHit = applyPattern(str, pack);
    if (patHit !== null) return patHit;

    // Split compound status strings joined by " · " or "："
    if (str.includes(' · ')) {
      const parts = str.split(' · ');
      let changed = false;
      const mapped = parts.map(p => {
        const t = translateSegment(p, pack);
        if (t !== p) changed = true;
        return t;
      });
      if (changed) return mapped.join(' · ');
    }

    // Prefix match for "XXX：detail" or "XXX: detail"
    const colonIdx = str.indexOf('：');
    if (colonIdx > 0 && colonIdx < 24) {
      const prefix = str.slice(0, colonIdx + 1);
      const rest = str.slice(colonIdx + 1);
      const pDirect = lookupPhrase(prefix, pack) || lookupPhrase(prefix.slice(0, -1), pack);
      if (pDirect) {
        const sep = pDirect.endsWith(':') || pDirect.endsWith('：') || pDirect.endsWith(' ') ? '' : ': ';
        const tRest = CJK_RE.test(rest) ? translateSegment(rest.trim(), pack) : rest.trim();
        return `${pDirect}${sep}${tRest}`.trim();
      }
    }
    return str;
  }

  function tr(str) {
    if (!str || typeof str !== 'string') return str;
    if (curLang === 'zh-CN') return str;
    const res = translateSegment(str, curPack);
    if (res !== str) return res;
    if (enPack && curPack !== enPack) {
      const enRes = translateSegment(str, enPack);
      if (enRes !== str) return enRes;
    }
    return str;
  }

  function t(key, vars) {
    let val = (curPack && curPack.ui && curPack.ui[key]) || (enPack && enPack.ui && enPack.ui[key]);
    if (val === undefined) val = tr(key);
    return formatVars(val, vars);
  }

  function shouldSkipTextNode(node) {
    const p = node.parentElement;
    if (!p) return true;
    const tag = p.tagName;
    if (tag === 'SCRIPT' || tag === 'STYLE' || tag === 'TEXTAREA' || tag === 'CODE') return true;
    if (p.closest && p.closest('[data-no-i18n]')) return true;
    // Do not translate user-authored titles/content, except default project name
    if (p.matches && p.matches(SKIP_TEXT_SELECTORS)) {
      const raw = (node.__i18nOrig !== undefined ? node.__i18nOrig : node.nodeValue || '').trim();
      if (raw !== '默认项目' && raw !== '未命名画面' && raw !== '手绘图注' && raw !== '便签笔记') {
        return true;
      }
    }
    return false;
  }

  function translateElementAttrs(el) {
    if (!el || el.nodeType !== 1) return;
    if (el.hasAttribute && el.hasAttribute('data-no-i18n')) return;
    if (el.dataset && el.dataset.i18n) {
      const v = t(el.dataset.i18n);
      if (el.textContent !== v) el.textContent = v;
    }
    if (el.dataset && el.dataset.i18nTitle) {
      const v = t(el.dataset.i18nTitle);
      if (el.getAttribute('title') !== v) el.setAttribute('title', v);
    }
    if (el.dataset && el.dataset.i18nPlaceholder) {
      const v = t(el.dataset.i18nPlaceholder);
      if (el.getAttribute('placeholder') !== v) el.setAttribute('placeholder', v);
    }

    for (const attr of ['title', 'placeholder', 'aria-label', 'alt']) {
      if (!el.hasAttribute(attr)) continue;
      const cur = el.getAttribute(attr) || '';
      const origKey = `__i18nAttr_${attr}`;
      const rendKey = `__i18nAttrRend_${attr}`;
      if (el[origKey] === undefined) {
        if (CJK_RE.test(cur)) el[origKey] = cur;
        else continue;
      } else if (cur !== el[rendKey] && CJK_RE.test(cur)) {
        // Dynamic code updated this attribute with a fresh Chinese string
        el[origKey] = cur;
      }
      const next = tr(el[origKey]);
      el[rendKey] = next;
      if (next !== cur) el.setAttribute(attr, next);
    }
  }

  function translateTextNode(node) {
    if (!node || node.nodeType !== 3) return;
    if (shouldSkipTextNode(node)) return;
    const cur = node.nodeValue || '';
    if (!cur.trim()) return;
    if (node.__i18nOrig === undefined) {
      if (CJK_RE.test(cur)) node.__i18nOrig = cur;
      else return;
    } else if (cur !== node.__i18nRendered && CJK_RE.test(cur)) {
      // Dynamic JS updated this text node to a new Chinese string
      node.__i18nOrig = cur;
    }
    const next = tr(node.__i18nOrig);
    node.__i18nRendered = next;
    if (next !== cur) node.nodeValue = next;
  }

  function applyDOM(root) {
    const target = root || document.body;
    if (!target) return;
    applying = true;
    try {
      if (document.title) {
        if (document.__i18nTitleOrig === undefined && CJK_RE.test(document.title)) {
          document.__i18nTitleOrig = document.title;
        }
        if (document.__i18nTitleOrig) {
          const nt = tr(document.__i18nTitleOrig);
          if (nt !== document.title) document.title = nt;
        }
      }
      if (target.nodeType === 1) translateElementAttrs(target);
      const walker = document.createTreeWalker(target, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT);
      let node = walker.nextNode();
      while (node) {
        if (node.nodeType === 1) translateElementAttrs(node);
        else if (node.nodeType === 3) translateTextNode(node);
        node = walker.nextNode();
      }
    } finally {
      applying = false;
    }
  }

  function startObserver() {
    if (observer || !document.body) return;
    observer = new MutationObserver((mutations) => {
      if (applying) return;
      applying = true;
      try {
        for (const m of mutations) {
          if (m.type === 'characterData') {
            translateTextNode(m.target);
          } else if (m.type === 'attributes') {
            translateElementAttrs(m.target);
          } else if (m.type === 'childList') {
            for (const added of m.addedNodes) {
              if (added.nodeType === 3) {
                translateTextNode(added);
              } else if (added.nodeType === 1) {
                translateElementAttrs(added);
                const walker = document.createTreeWalker(added, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT);
                let n = walker.nextNode();
                while (n) {
                  if (n.nodeType === 1) translateElementAttrs(n);
                  else if (n.nodeType === 3) translateTextNode(n);
                  n = walker.nextNode();
                }
              }
            }
          }
        }
      } finally {
        applying = false;
      }
    });
    observer.observe(document.body, {
      subtree: true,
      childList: true,
      characterData: true,
      attributes: true,
      attributeFilter: ['title', 'placeholder', 'aria-label'],
    });
  }

  function installDialogWrappers() {
    if (global.__i18nDialogsInstalled) return;
    global.__i18nDialogsInstalled = true;
    const origConfirm = global.confirm.bind(global);
    const origPrompt = global.prompt.bind(global);
    global.confirm = (msg) => origConfirm(tr(String(msg || '')));
    global.prompt = (msg, defVal) => origPrompt(tr(String(msg || '')), defVal);
  }

  async function setLanguage(lang, { persist = false } = {}) {
    const code = normalizeLang(lang);
    const meta = getLangMeta(code);
    if (!enPack) {
      try { enPack = await loadPack(DEFAULT_LANG); } catch {}
    }
    if (code === 'zh-CN') {
      try { curPack = await loadPack('zh-CN'); } catch { curPack = { phrases: {}, patterns: [], ui: {} }; }
    } else {
      curPack = await loadPack(code);
    }
    curLang = code;
    document.documentElement.lang = code;
    document.documentElement.dir = meta.dir || 'ltr';
    applyDOM(document.body);
    startObserver();

    listeners.forEach(fn => {
      try { fn(code, meta); } catch {}
    });

    if (persist) {
      fetch('/api/ui/state', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ language: code }),
      }).catch(() => {});
    }
    return code;
  }

  async function init(lang) {
    installDialogWrappers();
    let initial = lang;
    if (!initial) {
      try {
        const res = await fetch('/api/workspace');
        if (res.ok) {
          const data = await res.json();
          initial = data.language || (data.uiState && data.uiState.language) || DEFAULT_LANG;
        }
      } catch {}
    }
    await setLanguage(initial || DEFAULT_LANG, { persist: false });
    return curLang;
  }

  global.I18N = {
    LANGUAGES,
    DEFAULT_LANG,
    normalizeLang,
    getLangMeta,
    getLanguage: () => curLang,
    init,
    setLanguage,
    t,
    tr,
    applyDOM,
    onChange: (fn) => { listeners.add(fn); return () => listeners.delete(fn); },
  };
})(window);
