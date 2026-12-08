package capture

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"

	"github.com/yang0/handraw-mark/internal/schema"
)

// WebAction represents a single automated browser step in a multi-step capture sequence.
type WebAction struct {
	Type     string   `json:"type"`               // click | fill | press | wait | scroll | snap
	Target   string   `json:"target,omitempty"`   // text, placeholder, aria-label, or "css:#selector"
	Value    string   `json:"value,omitempty"`    // text value for fill, key for press, offset for scroll
	WaitMs   int      `json:"waitMs,omitempty"`   // optional wait after action (or duration for wait)
	Name     string   `json:"name,omitempty"`     // frame filename slug for snap
	Title    string   `json:"title,omitempty"`    // frame/card title for snap
	Marks    []string `json:"marks,omitempty"`    // optional annotation specs for snap
	FullPage bool     `json:"fullPage,omitempty"` // optional full-page screenshot for snap
}

// ActionLog records the execution outcome of one WebAction step.
type ActionLog struct {
	Index  int    `json:"index"`
	Type   string `json:"type"`
	Target string `json:"target,omitempty"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail,omitempty"`
}

// SequenceFrame holds one captured frame from a multi-step sequence.
type SequenceFrame struct {
	Name    string         `json:"name"`
	Title   string         `json:"title,omitempty"`
	Marks   []string       `json:"marks,omitempty"`
	Capture *CaptureResult `json:"-"`
}

// SequenceResult holds all captured frames and action diagnostics from CaptureWebSequence.
type SequenceResult struct {
	Frames     []SequenceFrame
	ActionLogs []ActionLog
}

// ParseStepFlag parses a concise CLI --step expression into a WebAction.
// Supported forms:
//
//	click:<text or css:#sel>
//	fill:<target>=<value>
//	press:<Enter|Escape|Tab|...>
//	wait:<ms or css:#sel>
//	scroll:<pixels|top|bottom|css:#sel>
//	snap:<name>[:<title>]
func ParseStepFlag(spec string) (WebAction, error) {
	raw := strings.TrimSpace(spec)
	if raw == "" {
		return WebAction{}, errors.New("empty step")
	}
	idx := strings.IndexByte(raw, ':')
	if idx <= 0 {
		return WebAction{}, fmt.Errorf("invalid step %q: expected type:arg (e.g. click:按钮, fill:#id=文本, wait:800, snap:01-home)", raw)
	}
	kind := strings.ToLower(strings.TrimSpace(raw[:idx]))
	arg := strings.TrimSpace(raw[idx+1:])

	switch kind {
	case "click":
		if arg == "" {
			return WebAction{}, errors.New("click step requires target")
		}
		return WebAction{Type: "click", Target: arg}, nil
	case "fill", "type", "input":
		eq := strings.IndexByte(arg, '=')
		if eq <= 0 {
			return WebAction{}, fmt.Errorf("fill step %q requires target=value", raw)
		}
		return WebAction{
			Type:   "fill",
			Target: strings.TrimSpace(arg[:eq]),
			Value:  arg[eq+1:],
		}, nil
	case "press", "key":
		if arg == "" {
			return WebAction{}, errors.New("press step requires key name")
		}
		return WebAction{Type: "press", Value: arg}, nil
	case "wait", "sleep":
		if arg == "" {
			return WebAction{Type: "wait", WaitMs: 800}, nil
		}
		if ms, err := strconv.Atoi(arg); err == nil && ms >= 0 {
			return WebAction{Type: "wait", WaitMs: ms}, nil
		}
		return WebAction{Type: "wait", Target: arg}, nil
	case "scroll":
		if arg == "" {
			return WebAction{Type: "scroll", Value: "500"}, nil
		}
		if strings.HasPrefix(strings.ToLower(arg), "css:") {
			return WebAction{Type: "scroll", Target: arg}, nil
		}
		return WebAction{Type: "scroll", Value: arg}, nil
	case "snap", "shot", "capture":
		if arg == "" {
			return WebAction{Type: "snap"}, nil
		}
		name := arg
		title := ""
		if colon := strings.IndexAny(arg, ":："); colon > 0 {
			sepLen := 1
			if strings.HasPrefix(arg[colon:], "：") {
				sepLen = len("：")
			}
			name = strings.TrimSpace(arg[:colon])
			title = strings.TrimSpace(arg[colon+sepLen:])
		}
		return WebAction{Type: "snap", Name: name, Title: title}, nil
	default:
		return WebAction{}, fmt.Errorf("unknown step type %q (supported: click, fill, press, wait, scroll, snap)", kind)
	}
}

type WebOptions struct {
	URL       string
	Width     int
	Height    int
	DPR       float64
	WaitMs    int
	WaitSel   string
	ClickText string
	Steps     []WebAction
	FullPage  bool
	Timeout   time.Duration
}

type CaptureResult struct {
	PNG        []byte
	Width      int
	Height     int
	DPR        float64
	Elements   *schema.ElementMap
	SourceKind string
	SourceURL  string
	PageTitle  string
	ActionLogs []ActionLog
}

const extractElementsJS = `(() => {
  const vw = window.innerWidth;
  const vh = window.innerHeight;
  const seen = new Set();
  const out = [];

  const interactiveSel = [
    'button', 'a', 'input', 'select', 'textarea',
    '[role="button"]', '[role="link"]', '[role="tab"]', '[role="menuitem"]',
    '[data-action]', '[data-view]', '[onclick]',
    '.btn', '.pill-btn', '.icon-btn', '.nav-item', '.tab'
  ].join(',');

  function isVisible(el) {
    const st = window.getComputedStyle(el);
    if (!st || st.display === 'none' || st.visibility === 'hidden' || parseFloat(st.opacity) < 0.05) {
      return false;
    }
    const r = el.getBoundingClientRect();
    if (r.width < 4 || r.height < 4) return false;
    if (r.right < 0 || r.bottom < 0 || r.left > vw || r.top > vh) return false;
    return true;
  }

  function makeSelector(el) {
    if (el.id) return '#' + CSS.escape(el.id);
    const parts = [];
    let cur = el;
    for (let depth = 0; cur && cur.nodeType === 1 && depth < 4; depth++) {
      let part = cur.tagName.toLowerCase();
      if (cur.id) {
        parts.unshift('#' + CSS.escape(cur.id));
        break;
      }
      if (cur.classList && cur.classList.length > 0) {
        part += '.' + Array.from(cur.classList).slice(0, 2).map(c => CSS.escape(c)).join('.');
      }
      parts.unshift(part);
      cur = cur.parentElement;
    }
    return parts.join(' > ');
  }

  function addEl(el, clickable) {
    if (seen.has(el) || !isVisible(el)) return;
    seen.add(el);
    const r = el.getBoundingClientRect();
    const rawText = (el.innerText || el.value || '').replace(/\s+/g, ' ').trim();
    const text = rawText.length > 80 ? rawText.slice(0, 80) : rawText;
    const aria = (el.getAttribute('aria-label') || '').trim();
    const title = (el.getAttribute('title') || '').trim();
    if (!clickable && !text && !aria && !title) return;
    out.push({
      id: el.id || '',
      tag: el.tagName.toLowerCase(),
      role: el.getAttribute('role') || '',
      text: text,
      ariaLabel: aria,
      title: title,
      selector: makeSelector(el),
      clickable: clickable,
      rect: {
        x: Math.round(r.left * 10) / 10,
        y: Math.round(r.top * 10) / 10,
        w: Math.round(r.width * 10) / 10,
        h: Math.round(r.height * 10) / 10
      }
    });
  }

  document.querySelectorAll(interactiveSel).forEach(el => addEl(el, true));

  document.querySelectorAll('h1, h2, h3, h4, p, label, span, img, svg').forEach(el => {
    if (out.length > 350) return;
    const r = el.getBoundingClientRect();
    if (r.width > vw * 0.85 && r.height > vh * 0.5) return;
    addEl(el, false);
  });

  return JSON.stringify({
    url: location.href,
    title: document.title || '',
    viewportW: vw,
    viewportH: vh,
    dpr: window.devicePixelRatio || 1,
    elements: out
  });
})()`

// CaptureWeb navigates to opts.URL via headless Chromium/Edge, runs any optional
// click/steps actions, extracts visible DOM elements, and returns a high-DPI PNG screenshot.
func CaptureWeb(parentCtx context.Context, opts WebOptions) (*CaptureResult, error) {
	seq, err := CaptureWebSequence(parentCtx, opts)
	if err != nil {
		return nil, err
	}
	if len(seq.Frames) == 0 || seq.Frames[len(seq.Frames)-1].Capture == nil {
		return nil, errors.New("capture produced no frame")
	}
	res := seq.Frames[len(seq.Frames)-1].Capture
	res.ActionLogs = seq.ActionLogs
	return res, nil
}

// CaptureWebSequence navigates to opts.URL in a single persistent browser session,
// runs opts.Steps in order, and captures one frame per "snap" step (or one final frame
// automatically if no explicit "snap" step is included).
func CaptureWebSequence(parentCtx context.Context, opts WebOptions) (*SequenceResult, error) {
	if strings.TrimSpace(opts.URL) == "" {
		return nil, errors.New("url is required")
	}
	if opts.Width <= 0 {
		opts.Width = 1440
	}
	if opts.Height <= 0 {
		opts.Height = 900
	}
	if opts.DPR <= 0 {
		opts.DPR = 2
	}
	if opts.WaitMs <= 0 {
		opts.WaitMs = 1400
	}
	if opts.Timeout <= 0 {
		if len(opts.Steps) > 2 {
			opts.Timeout = 90 * time.Second
		} else {
			opts.Timeout = 45 * time.Second
		}
	}

	ctx, cancel := context.WithTimeout(parentCtx, opts.Timeout)
	defer cancel()

	allocOpts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("hide-scrollbars", true),
		chromedp.Flag("no-first-run", true),
		chromedp.Flag("no-default-browser-check", true),
		chromedp.Flag("force-device-scale-factor", fmt.Sprintf("%.2f", opts.DPR)),
		chromedp.WindowSize(opts.Width, opts.Height),
	)
	if browserPath := FindBrowser(); browserPath != "" {
		allocOpts = append(allocOpts, chromedp.ExecPath(browserPath))
	}

	allocCtx, allocCancel := chromedp.NewExecAllocator(ctx, allocOpts...)
	defer allocCancel()

	tabCtx, tabCancel := chromedp.NewContext(allocCtx)
	defer tabCancel()

	initSteps := []chromedp.Action[chromedp.Void]{
		chromedp.EmulateViewport(int64(opts.Width), int64(opts.Height), chromedp.EmulateScale(opts.DPR)),
		chromedp.Navigate(opts.URL),
		chromedp.WaitReady(chromedp.CSS("body")),
	}
	if opts.WaitSel != "" {
		initSteps = append(initSteps, chromedp.WaitVisible(chromedp.CSS(opts.WaitSel)))
	}
	initSteps = append(initSteps,
		chromedp.Sleep(time.Duration(opts.WaitMs)*time.Millisecond),
	)

	if err := chromedp.Do(tabCtx, initSteps...); err != nil {
		return nil, fmt.Errorf("navigate %s: %w", opts.URL, err)
	}

	// Wait for web fonts if available
	_, _ = chromedp.Run(tabCtx, chromedp.Evaluate[bool](`document.fonts ? document.fonts.ready.then(() => true) : true`, chromedp.EvalAwaitPromise))

	// Build unified action list (legacy ClickText prepended if present)
	var actions []WebAction
	if strings.TrimSpace(opts.ClickText) != "" {
		actions = append(actions, WebAction{Type: "click", Target: strings.TrimSpace(opts.ClickText), WaitMs: 800})
	}
	actions = append(actions, opts.Steps...)

	hasExplicitSnap := false
	for _, act := range actions {
		if strings.EqualFold(strings.TrimSpace(act.Type), "snap") {
			hasExplicitSnap = true
			break
		}
	}

	result := &SequenceResult{}
	snapIdx := 0

	for i, act := range actions {
		kind := strings.ToLower(strings.TrimSpace(act.Type))
		switch kind {
		case "click":
			ok, detail := runClickAction(tabCtx, act.Target)
			result.ActionLogs = append(result.ActionLogs, ActionLog{
				Index: i + 1, Type: "click", Target: act.Target, OK: ok, Detail: detail,
			})
			waitMs := act.WaitMs
			if waitMs <= 0 {
				waitMs = 650
			}
			_ = chromedp.Do(tabCtx, chromedp.Sleep(time.Duration(waitMs)*time.Millisecond))

		case "fill", "type", "input":
			ok, detail := runFillAction(tabCtx, act.Target, act.Value)
			result.ActionLogs = append(result.ActionLogs, ActionLog{
				Index: i + 1, Type: "fill", Target: act.Target, OK: ok, Detail: detail,
			})
			waitMs := act.WaitMs
			if waitMs <= 0 {
				waitMs = 300
			}
			_ = chromedp.Do(tabCtx, chromedp.Sleep(time.Duration(waitMs)*time.Millisecond))

		case "press", "key":
			ok, detail := runPressAction(tabCtx, act.Value)
			result.ActionLogs = append(result.ActionLogs, ActionLog{
				Index: i + 1, Type: "press", Target: act.Value, OK: ok, Detail: detail,
			})
			waitMs := act.WaitMs
			if waitMs <= 0 {
				waitMs = 500
			}
			_ = chromedp.Do(tabCtx, chromedp.Sleep(time.Duration(waitMs)*time.Millisecond))

		case "wait", "sleep":
			ok, detail := runWaitAction(tabCtx, act.Target, act.WaitMs)
			result.ActionLogs = append(result.ActionLogs, ActionLog{
				Index: i + 1, Type: "wait", Target: act.Target, OK: ok, Detail: detail,
			})

		case "scroll":
			ok, detail := runScrollAction(tabCtx, act.Target, act.Value)
			result.ActionLogs = append(result.ActionLogs, ActionLog{
				Index: i + 1, Type: "scroll", Target: act.Target, OK: ok, Detail: detail,
			})
			waitMs := act.WaitMs
			if waitMs <= 0 {
				waitMs = 350
			}
			_ = chromedp.Do(tabCtx, chromedp.Sleep(time.Duration(waitMs)*time.Millisecond))

		case "snap", "shot", "capture":
			if act.WaitMs > 0 {
				_ = chromedp.Do(tabCtx, chromedp.Sleep(time.Duration(act.WaitMs)*time.Millisecond))
			}
			snapIdx++
			full := act.FullPage || opts.FullPage
			capRes, err := snapshotCurrentTab(tabCtx, opts.Width, opts.Height, opts.DPR, full)
			if err != nil {
				return nil, fmt.Errorf("snap #%d (%s): %w", snapIdx, act.Name, err)
			}
			name := strings.TrimSpace(act.Name)
			if name == "" {
				name = fmt.Sprintf("frame-%02d", snapIdx)
			}
			title := strings.TrimSpace(act.Title)
			if title == "" {
				title = capRes.PageTitle
			}
			result.Frames = append(result.Frames, SequenceFrame{
				Name:    name,
				Title:   title,
				Marks:   act.Marks,
				Capture: capRes,
			})
			result.ActionLogs = append(result.ActionLogs, ActionLog{
				Index: i + 1, Type: "snap", Target: name, OK: true, Detail: title,
			})
		default:
			result.ActionLogs = append(result.ActionLogs, ActionLog{
				Index: i + 1, Type: kind, Target: act.Target, OK: false, Detail: "unsupported action type",
			})
		}
	}

	if !hasExplicitSnap {
		capRes, err := snapshotCurrentTab(tabCtx, opts.Width, opts.Height, opts.DPR, opts.FullPage)
		if err != nil {
			return nil, err
		}
		result.Frames = append(result.Frames, SequenceFrame{
			Name:    "frame-01",
			Title:   capRes.PageTitle,
			Capture: capRes,
		})
	}

	return result, nil
}

func runClickAction(tabCtx context.Context, target string) (bool, string) {
	t := strings.TrimSpace(target)
	if t == "" {
		return false, "empty target"
	}
	js := fmt.Sprintf(`(() => {
		const raw = %q;
		const isVisible = (el) => {
			if (!el) return false;
			const st = window.getComputedStyle(el);
			if (!st || st.display === 'none' || st.visibility === 'hidden' || parseFloat(st.opacity) < 0.05) return false;
			const r = el.getBoundingClientRect();
			return r.width >= 2 && r.height >= 2;
		};
		let hit = null;
		if (raw.toLowerCase().startsWith('css:')) {
			const sel = raw.slice(4).trim();
			hit = document.querySelector(sel);
		} else {
			const q = raw.toLowerCase();
			const els = Array.from(document.querySelectorAll('button, a, [role="button"], [role="tab"], [role="menuitem"], .nav-item, .home-scene-pill, [data-action], [data-view], label, input[type="submit"], input[type="button"]'))
				.filter(isVisible);
			// Prefer exact text match first, then shortest substring match
			hit = els.find(el => ((el.innerText || el.getAttribute('aria-label') || el.getAttribute('title') || '').trim().toLowerCase()) === q);
			if (!hit) {
				const matches = els.filter(el => ((el.innerText || el.getAttribute('aria-label') || el.getAttribute('title') || '').toLowerCase()).includes(q));
				matches.sort((a, b) => (a.innerText || '').length - (b.innerText || '').length);
				hit = matches[0] || null;
			}
		}
		if (!hit) return JSON.stringify({ok: false, detail: 'element not found'});
		hit.scrollIntoView({block: 'center', inline: 'nearest'});
		hit.click();
		const label = (hit.innerText || hit.getAttribute('aria-label') || hit.id || hit.tagName || '').replace(/\s+/g, ' ').trim().slice(0, 60);
		return JSON.stringify({ok: true, detail: label});
	})()`, t)
	out, err := chromedp.Run(tabCtx, chromedp.Evaluate[string](js))
	if err != nil {
		return false, err.Error()
	}
	var res struct {
		OK     bool   `json:"ok"`
		Detail string `json:"detail"`
	}
	_ = json.Unmarshal([]byte(out), &res)
	return res.OK, res.Detail
}

func runFillAction(tabCtx context.Context, target, value string) (bool, string) {
	t := strings.TrimSpace(target)
	if t == "" {
		return false, "empty target"
	}
	js := fmt.Sprintf(`(() => {
		const raw = %q;
		const val = %q;
		let hit = null;
		if (raw.toLowerCase().startsWith('css:')) {
			hit = document.querySelector(raw.slice(4).trim());
		} else if (raw.startsWith('#') || raw.startsWith('.') || raw.startsWith('[')) {
			hit = document.querySelector(raw);
		}
		if (!hit) {
			const q = raw.toLowerCase();
			const inputs = Array.from(document.querySelectorAll('textarea, input:not([type="hidden"]):not([type="checkbox"]):not([type="radio"]), [contenteditable="true"]'));
			hit = inputs.find(el => {
				const ph = (el.getAttribute('placeholder') || '').toLowerCase();
				const aria = (el.getAttribute('aria-label') || '').toLowerCase();
				const name = (el.getAttribute('name') || '').toLowerCase();
				const id = (el.id || '').toLowerCase();
				return id === q || name === q || ph.includes(q) || aria.includes(q) || id.includes(q);
			}) || null;
		}
		if (!hit) return JSON.stringify({ok: false, detail: 'input not found'});
		hit.scrollIntoView({block: 'center', inline: 'nearest'});
		hit.focus();
		if (hit.isContentEditable) {
			hit.textContent = val;
		} else {
			const proto = hit.tagName === 'TEXTAREA' ? HTMLTextAreaElement.prototype : HTMLInputElement.prototype;
			const desc = Object.getOwnPropertyDescriptor(proto, 'value');
			if (desc && desc.set) {
				desc.set.call(hit, val);
			} else {
				hit.value = val;
			}
		}
		hit.dispatchEvent(new Event('input', {bubbles: true}));
		hit.dispatchEvent(new Event('change', {bubbles: true}));
		return JSON.stringify({ok: true, detail: hit.id || hit.tagName.toLowerCase()});
	})()`, t, value)
	out, err := chromedp.Run(tabCtx, chromedp.Evaluate[string](js))
	if err != nil {
		return false, err.Error()
	}
	var res struct {
		OK     bool   `json:"ok"`
		Detail string `json:"detail"`
	}
	_ = json.Unmarshal([]byte(out), &res)
	return res.OK, res.Detail
}

func runPressAction(tabCtx context.Context, keyName string) (bool, string) {
	k := strings.TrimSpace(keyName)
	var mapped string
	switch strings.ToLower(k) {
	case "enter", "return":
		mapped = kb.Enter
	case "escape", "esc":
		mapped = kb.Escape
	case "tab":
		mapped = kb.Tab
	case "backspace":
		mapped = kb.Backspace
	case "arrowdown", "down":
		mapped = kb.ArrowDown
	case "arrowup", "up":
		mapped = kb.ArrowUp
	case "space":
		mapped = " "
	default:
		mapped = k
	}
	if mapped == "" {
		return false, "empty key"
	}
	if err := chromedp.Do(tabCtx, chromedp.KeyEvent(mapped)); err != nil {
		return false, err.Error()
	}
	return true, k
}

func runWaitAction(tabCtx context.Context, target string, waitMs int) (bool, string) {
	t := strings.TrimSpace(target)
	if t != "" {
		timeout := 15 * time.Second
		if waitMs > 0 {
			timeout = time.Duration(waitMs) * time.Millisecond
		}
		if strings.HasPrefix(strings.ToLower(t), "css:") {
			sel := strings.TrimSpace(t[4:])
			jsCheck := fmt.Sprintf(`(() => {
				const el = document.querySelector(%q);
				if (!el) return false;
				const r = el.getBoundingClientRect();
				return r.width > 0 && r.height > 0;
			})()`, sel)
			_, err := chromedp.Run(tabCtx, chromedp.Poll[bool](jsCheck, chromedp.WithPollingInterval(120*time.Millisecond), chromedp.WithPollingTimeout(timeout)))
			if err != nil {
				return false, fmt.Sprintf("wait selector %s timed out", sel)
			}
			return true, sel
		}
		// Wait for text to appear anywhere in visible document
		jsText := fmt.Sprintf(`(document.body && (document.body.innerText || '').toLowerCase().includes(%q))`, strings.ToLower(t))
		_, err := chromedp.Run(tabCtx, chromedp.Poll[bool](jsText, chromedp.WithPollingInterval(120*time.Millisecond), chromedp.WithPollingTimeout(timeout)))
		if err != nil {
			return false, fmt.Sprintf("wait text %q timed out", t)
		}
		return true, t
	}
	if waitMs <= 0 {
		waitMs = 800
	}
	_ = chromedp.Do(tabCtx, chromedp.Sleep(time.Duration(waitMs)*time.Millisecond))
	return true, fmt.Sprintf("%dms", waitMs)
}

func runScrollAction(tabCtx context.Context, target, value string) (bool, string) {
	t := strings.TrimSpace(target)
	v := strings.TrimSpace(value)
	js := fmt.Sprintf(`(() => {
		const target = %q;
		const val = %q;
		if (target.toLowerCase().startsWith('css:')) {
			const el = document.querySelector(target.slice(4).trim());
			if (!el) return JSON.stringify({ok: false, detail: 'scroll target not found'});
			el.scrollIntoView({behavior: 'instant', block: 'center'});
			return JSON.stringify({ok: true, detail: target});
		}
		const scrollTarget = document.querySelector('#main, main') || document.scrollingElement || document.documentElement;
		const lower = val.toLowerCase();
		if (lower === 'top') {
			window.scrollTo(0, 0);
			if (scrollTarget) scrollTarget.scrollTop = 0;
			return JSON.stringify({ok: true, detail: 'top'});
		}
		if (lower === 'bottom') {
			const maxY = Math.max(document.body.scrollHeight, scrollTarget ? scrollTarget.scrollHeight : 0);
			window.scrollTo(0, maxY);
			if (scrollTarget) scrollTarget.scrollTop = maxY;
			return JSON.stringify({ok: true, detail: 'bottom'});
		}
		const n = parseInt(val, 10);
		if (!Number.isNaN(n)) {
			if (scrollTarget && scrollTarget.scrollHeight > scrollTarget.clientHeight + 20) {
				scrollTarget.scrollTop = n;
			} else {
				window.scrollTo(0, n);
			}
			return JSON.stringify({ok: true, detail: 'y=' + n});
		}
		return JSON.stringify({ok: false, detail: 'invalid scroll value'});
	})()`, t, v)
	out, err := chromedp.Run(tabCtx, chromedp.Evaluate[string](js))
	if err != nil {
		return false, err.Error()
	}
	var res struct {
		OK     bool   `json:"ok"`
		Detail string `json:"detail"`
	}
	_ = json.Unmarshal([]byte(out), &res)
	return res.OK, res.Detail
}

func snapshotCurrentTab(tabCtx context.Context, width, height int, dpr float64, fullPage bool) (*CaptureResult, error) {
	elemJSON, err := chromedp.Run(tabCtx, chromedp.Evaluate[string](extractElementsJS))
	if err != nil {
		return nil, fmt.Errorf("extract DOM elements: %w", err)
	}

	var em schema.ElementMap
	if elemJSON != "" {
		_ = json.Unmarshal([]byte(elemJSON), &em)
	}
	if em.ViewportW == 0 {
		em.ViewportW = width
	}
	if em.ViewportH == 0 {
		em.ViewportH = height
	}

	var shot []byte
	finalH := em.ViewportH
	if fullPage {
		const warmupScrollJS = `(async () => {
			const maxH = Math.min(16000, Math.max(document.body.scrollHeight, document.documentElement.scrollHeight));
			const step = Math.max(400, Math.floor(window.innerHeight * 0.85));
			for (let y = 0; y < maxH; y += step) {
				window.scrollTo(0, y);
				await new Promise(r => setTimeout(r, 120));
			}
			window.scrollTo(0, 0);
			await new Promise(r => setTimeout(r, 250));
			return Math.min(16000, Math.max(document.body.scrollHeight, document.documentElement.scrollHeight, window.innerHeight));
		})()`
		if scrollH, sErr := chromedp.Run(tabCtx, chromedp.Evaluate[int](warmupScrollJS, chromedp.EvalAwaitPromise)); sErr == nil && scrollH > finalH {
			finalH = scrollH
		}
		shot, err = chromedp.Run(tabCtx, chromedp.FullScreenshot(100))
	} else {
		shot, err = chromedp.Run(tabCtx, chromedp.CaptureScreenshot())
	}
	if err != nil {
		return nil, fmt.Errorf("capture screenshot: %w", err)
	}

	if fullPage && finalH > em.ViewportH {
		em.ViewportH = finalH
	}
	if em.DPR <= 0 {
		em.DPR = dpr
	}

	return &CaptureResult{
		PNG:        shot,
		Width:      em.ViewportW,
		Height:     em.ViewportH,
		DPR:        em.DPR,
		Elements:   &em,
		SourceKind: "web",
		SourceURL:  em.URL,
		PageTitle:  em.Title,
	}, nil
}
