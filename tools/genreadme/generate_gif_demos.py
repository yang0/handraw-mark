"""Generate per-language animated GIF demos (composited by Handraw Mark's real GIF export engine)
and refresh 05-orb-bar.webp (showing the new GIF record icon) for all 12 localized READMEs.

Usage:
    python tools/genreadme/generate_gif_demos.py --lang zh-CN
    python tools/genreadme/generate_gif_demos.py --all
"""
import argparse
import base64
import io
import json
import os
import shutil
import subprocess
import tempfile
import time
import urllib.request
from pathlib import Path

from PIL import Image
from playwright.sync_api import sync_playwright

from capture_screenshots import font_stack_for, save_webp, wait_server, watermark_overlay_html
from locales_demo import DEMO_LOCALES_PART1
from locales_demo_more import DEMO_LOCALES_PART2

DEMO_LOCALES = {**DEMO_LOCALES_PART1, **DEMO_LOCALES_PART2}
ROOT = Path(__file__).resolve().parents[2]
EXE = ROOT / "handraw-mark.exe"
OUT_BASE = ROOT / "docs" / "screenshots"
PORT = 19892
BASE = f"http://127.0.0.1:{PORT}"

W, H = 860, 516


def api_post(path: str, payload: dict):
    data = json.dumps(payload).encode("utf-8")
    req = urllib.request.Request(
        f"{BASE}{path}",
        data=data,
        headers={"Content-Type": "application/json"},
        method="POST",
    )
    with urllib.request.urlopen(req, timeout=30) as resp:
        return json.loads(resp.read().decode("utf-8"))


def build_animated_dashboard_html(m: dict, watermark: str, lang: str, d: str) -> str:
    fonts = font_stack_for(lang)
    nav_html = "".join(
        f'<div class="nav-item {"active" if i == 0 else ""}">'
        f'<span class="dot"></span><span>{label}</span></div>'
        for i, label in enumerate(m["nav"])
    )
    kpi_html = "".join(
        f'''<div class="kpi" id="kpi-{i}">
          <div class="kpi-lbl">{lbl}</div>
          <div class="kpi-row"><span class="kpi-val" id="kpi-val-{i}">{val}</span><span class="kpi-tag" id="kpi-tag-{i}">{tag}</span></div>
        </div>'''
        for i, (lbl, val, tag) in enumerate(m["kpis"])
    )
    side_border = "border-left: 1px solid #E2E8F0;" if d == "rtl" else "border-right: 1px solid #E2E8F0;"
    return f"""<!doctype html>
<html lang="{lang}" dir="{d}"><head><meta charset="utf-8"><style>
  * {{ box-sizing: border-box; margin: 0; padding: 0; font-family: {fonts}; }}
  body {{ width: {W}px; height: {H}px; background: #F8FAFC; color: #0F172A; display: flex; overflow: hidden; position: relative; }}
  .side {{ width: 168px; background: #FFFFFF; {side_border} padding: 18px 12px; display: flex; flex-direction: column; gap: 16px; flex-shrink: 0; }}
  .brand {{ display: flex; align-items: center; gap: 8px; font-weight: 800; font-size: 15px; color: #0F172A; padding: 0 6px; }}
  .brand-ico {{ width: 26px; height: 26px; border-radius: 7px; background: linear-gradient(135deg, #2563EB, #4F46E5); display: flex; align-items: center; justify-content: center; color: #fff; font-weight: 900; font-size: 13px; }}
  .nav {{ display: flex; flex-direction: column; gap: 4px; }}
  .nav-item {{ display: flex; align-items: center; gap: 8px; padding: 8px 10px; border-radius: 8px; font-size: 12.5px; color: #475569; font-weight: 500; }}
  .nav-item.active {{ background: #EFF6FF; color: #1D4ED8; font-weight: 700; }}
  .nav-item .dot {{ width: 6px; height: 6px; border-radius: 50%; background: currentColor; opacity: 0.6; flex-shrink: 0; }}
  .main {{ flex: 1; padding: 20px 24px; display: flex; flex-direction: column; gap: 14px; min-width: 0; }}
  .hdr {{ display: flex; justify-content: space-between; align-items: center; gap: 12px; }}
  .hdr h1 {{ font-size: 19px; font-weight: 800; letter-spacing: -0.02em; }}
  .hdr p {{ font-size: 11.5px; color: #64748B; margin-top: 3px; }}
  .actions {{ display: flex; gap: 9px; align-items: center; flex-shrink: 0; }}
  .btn {{ padding: 8px 13px; border-radius: 8px; font-size: 12px; font-weight: 700; border: 1px solid #CBD5E1; background: #fff; color: #334155; white-space: nowrap; transition: none; }}
  .btn-cta {{ background: linear-gradient(135deg, #2563EB, #4F46E5); color: #fff; border: none; box-shadow: 0 5px 14px rgba(37,99,235,0.28); padding: 8px 16px; position: relative; }}
  .btn-cta.hover {{ filter: brightness(1.08); box-shadow: 0 7px 20px rgba(37,99,235,0.40); transform: translateY(-1px); }}
  .btn-cta.pressed {{ transform: scale(0.96); filter: brightness(0.95); }}
  .btn-cta.done {{ background: linear-gradient(135deg, #059669, #10B981); box-shadow: 0 5px 14px rgba(16,185,129,0.32); }}
  .kpis {{ display: grid; grid-template-columns: repeat(3, 1fr); gap: 12px; }}
  .kpi {{ background: #fff; border: 1px solid #E2E8F0; border-radius: 12px; padding: 12px 14px; }}
  .kpi.flash {{ border-color: #34D399; background: #F0FDF4; }}
  .kpi-lbl {{ font-size: 11px; color: #64748B; font-weight: 600; }}
  .kpi-row {{ display: flex; align-items: baseline; justify-content: space-between; margin-top: 6px; }}
  .kpi-val {{ font-size: 20px; font-weight: 800; color: #0F172A; }}
  .kpi-tag {{ font-size: 10.5px; font-weight: 700; padding: 2px 8px; border-radius: 999px; background: #DCFCE7; color: #15803D; }}
  .panel {{ flex: 1; background: #fff; border: 1px solid #E2E8F0; border-radius: 14px; padding: 14px 18px; display: flex; flex-direction: column; justify-content: space-between; }}
  .panel-top {{ display: flex; justify-content: space-between; align-items: center; gap: 10px; }}
  .panel-top h2 {{ font-size: 13.5px; font-weight: 700; }}
  .badge {{ font-size: 11.5px; font-weight: 700; color: #059669; background: #ECFDF5; border: 1px solid #A7F3D0; padding: 3px 10px; border-radius: 999px; white-space: nowrap; }}
  .badge.deploying {{ color: #1D4ED8; background: #EFF6FF; border-color: #93C5FD; }}
  .badge.live {{ color: #047857; background: #D1FAE5; border-color: #34D399; }}
  .deploy-bar-wrap {{ height: 28px; display: flex; align-items: center; gap: 10px; background: #F8FAFC; border: 1px solid #E2E8F0; border-radius: 8px; padding: 0 12px; }}
  .deploy-track {{ flex: 1; height: 8px; border-radius: 999px; background: #E2E8F0; overflow: hidden; }}
  .deploy-fill {{ height: 100%; width: 0%; border-radius: 999px; background: linear-gradient(90deg, #2563EB, #10B981); }}
  .deploy-pct {{ font-family: ui-monospace, Consolas, monospace; font-size: 11.5px; font-weight: 700; color: #334155; min-width: 44px; text-align: right; direction: ltr; }}
  .api-bar {{ display: flex; align-items: center; justify-content: space-between; background: #F8FAFC; border: 1px dashed #CBD5E1; border-radius: 9px; padding: 9px 12px; }}
  .api-k {{ font-size: 11.5px; color: #475569; font-weight: 600; }}
  .api-v {{ font-family: ui-monospace, Consolas, monospace; font-size: 11.5px; color: #0F172A; background: #E2E8F0; padding: 4px 10px; border-radius: 6px; font-weight: 700; direction: ltr; }}
  .cursor {{ position: fixed; left: 0; top: 0; width: 22px; height: 22px; pointer-events: none; z-index: 12000; transform: translate(320px, 270px); filter: drop-shadow(0 2px 3px rgba(0,0,0,0.35)); }}
  .ripple {{ position: fixed; width: 14px; height: 14px; border-radius: 50%; border: 3px solid #2563EB; pointer-events: none; z-index: 11900; opacity: 0; transform: translate(-50%, -50%) scale(0.4); }}
</style></head><body>
  <aside class="side">
    <div class="brand"><div class="brand-ico">C</div><span>{m["brand"]}</span></div>
    <nav class="nav">{nav_html}</nav>
  </aside>
  <main class="main">
    <div class="hdr">
      <div><h1>{m["heading"]}</h1><p>{m["sub"]}</p></div>
      <div class="actions">
        <div class="btn">{m["secondary"]}</div>
        <div class="btn btn-cta" id="btn-cta">{m["cta"]}</div>
      </div>
    </div>
    <div class="kpis">{kpi_html}</div>
    <div class="panel">
      <div class="panel-top">
        <h2>{m["chart_title"]}</h2>
        <span class="badge" id="status-badge">● {m["status_badge"]}</span>
      </div>
      <svg width="100%" height="118" viewBox="0 0 640 118" fill="none">
        <defs>
          <linearGradient id="g1" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stop-color="#3B82F6" stop-opacity="0.22"/>
            <stop offset="100%" stop-color="#3B82F6" stop-opacity="0.01"/>
          </linearGradient>
        </defs>
        <line x1="12" y1="28" x2="628" y2="28" stroke="#F1F5F9" stroke-width="1.2"/>
        <line x1="12" y1="62" x2="628" y2="62" stroke="#F1F5F9" stroke-width="1.2"/>
        <line x1="12" y1="96" x2="628" y2="96" stroke="#F1F5F9" stroke-width="1.2"/>
        <path d="M 16 96 C 95 88, 155 66, 230 70 C 310 74, 385 40, 470 36 C 540 32, 590 22, 622 16 L 622 108 L 16 108 Z" fill="url(#g1)"/>
        <path id="chart-line" d="M 16 96 C 95 88, 155 66, 230 70 C 310 74, 385 40, 470 36 C 540 32, 590 22, 622 16" stroke="#2563EB" stroke-width="3" stroke-linecap="round"/>
        <circle cx="230" cy="70" r="4.5" fill="#fff" stroke="#2563EB" stroke-width="2.5"/>
        <circle cx="470" cy="36" r="4.5" fill="#fff" stroke="#2563EB" stroke-width="2.5"/>
        <circle id="chart-tip" cx="622" cy="16" r="5" fill="#2563EB" stroke="#fff" stroke-width="2.5"/>
      </svg>
      <div class="deploy-bar-wrap" id="deploy-wrap">
        <div class="deploy-track"><div class="deploy-fill" id="deploy-fill"></div></div>
        <span class="deploy-pct" id="deploy-pct">0%</span>
      </div>
      <div class="api-bar">
        <span class="api-k">{m["api_label"]}</span>
        <span class="api-v" id="api-v">{m["api_val"]}</span>
      </div>
    </div>
  </main>
  <div class="ripple" id="ripple"></div>
  <svg class="cursor" id="cursor" viewBox="0 0 24 24" fill="none">
    <path d="M4 2.5L4 19.5L8.6 15.2L11.8 21.5L14.5 20.1L11.3 13.8L17.4 13.8L4 2.5Z" fill="#0F172A" stroke="#FFFFFF" stroke-width="1.8" stroke-linejoin="round"/>
  </svg>
  {watermark_overlay_html(watermark, dark=False)}
</body></html>"""


def record_demo_gif_frames(page, cfg: dict) -> tuple[bytes, dict]:
    """Capture 22 smooth interactive frames of the localized dashboard and return (raw_gif_bytes, rects)."""
    lang = cfg["lang_code"]
    d = cfg["dir"]
    m = cfg["slides"][0]["mock"]
    html = build_animated_dashboard_html(m, cfg["watermark"], lang, d)

    page.set_viewport_size({"width": W, "height": H})
    page.set_content(html, wait_until="load")
    page.wait_for_timeout(120)

    rects = page.evaluate(
        """() => {
          const out = {};
          for (const sel of ['#btn-cta', '#status-badge', '#deploy-wrap', '#api-v']) {
            const el = document.querySelector(sel);
            if (el) {
              const r = el.getBoundingClientRect();
              out[sel] = { x: Math.round(r.left), y: Math.round(r.top), w: Math.round(r.width), h: Math.round(r.height) };
            }
          }
          return out;
        }"""
    )

    cta = rects["#btn-cta"]
    cx = cta["x"] + cta["w"] // 2
    cy = cta["y"] + cta["h"] // 2
    sx = 310 if d != "rtl" else 560
    sy = 275

    # Frame specs: (cursor_x, cursor_y, cta_state, ripple_scale, ripple_op, pct, badge_state, kpi_bump, delay_ms)
    frames_spec = []
    # 0..5: smooth cursor glide to Deploy CTA
    for i in range(6):
        t = i / 5.0
        ease = t * t * (3 - 2 * t)
        x = int(sx + (cx - sx) * ease)
        y = int(sy + (cy - sy) * ease)
        frames_spec.append((x, y, "hover" if i >= 4 else "", 0.0, 0.0, 0, "idle", False, 110))
    # 6..8: click press + expanding blue ripple
    frames_spec.append((cx, cy, "pressed", 0.9, 0.95, 8, "deploying", False, 130))
    frames_spec.append((cx, cy, "hover", 2.0, 0.55, 22, "deploying", False, 110))
    frames_spec.append((cx, cy, "", 3.0, 0.0, 38, "deploying", False, 110))
    # 9..14: deployment progress fills 54 -> 100%, cursor glides gracefully toward status badge
    sb = rects["#status-badge"]
    bx = sb["x"] + sb["w"] // 2
    by = sb["y"] + sb["h"] + 28
    pcts = [54, 70, 84, 94, 100, 100]
    for idx, pct in enumerate(pcts):
        t = idx / 5.0
        x = int(cx + (bx - cx) * t)
        y = int(cy + (by - cy) * t)
        is_done = pct == 100
        frames_spec.append((x, y, "done" if is_done else "", 0.0, 0.0, pct, "live" if is_done else "deploying", is_done, 130 if not is_done else 220))
    # 15..18: hold on completed live state so readers absorb the result before looping
    frames_spec.append((bx, by, "done", 0.0, 0.0, 100, "live", True, 700))

    raw_imgs = []
    durations = []
    orig_badge = m["status_badge"]
    orig_kpi0 = m["kpis"][0][1]
    bumped_kpi0 = orig_kpi0.replace("128", "129") if "128" in orig_kpi0 else (orig_kpi0 + "+")

    for (x, y, cta_state, r_scale, r_op, pct, b_state, kpi_bump, delay_ms) in frames_spec:
        page.evaluate(
            """([x, y, ctaState, rScale, rOp, pct, bState, kpiBump, cx, cy, origBadge, origKpi, bumpedKpi]) => {
              const cur = document.getElementById('cursor');
              cur.style.transform = `translate(${x}px, ${y}px)`;
              const btn = document.getElementById('btn-cta');
              btn.className = 'btn btn-cta' + (ctaState ? ' ' + ctaState : '');
              const rip = document.getElementById('ripple');
              rip.style.left = cx + 'px';
              rip.style.top = cy + 'px';
              rip.style.opacity = String(rOp);
              rip.style.transform = `translate(-50%, -50%) scale(${rScale})`;
              document.getElementById('deploy-fill').style.width = pct + '%';
              document.getElementById('deploy-pct').textContent = pct + '%';
              const badge = document.getElementById('status-badge');
              if (bState === 'deploying') {
                badge.className = 'badge deploying';
                badge.textContent = '● v2.4.0 · ' + pct + '%';
              } else if (bState === 'live') {
                badge.className = 'badge live';
                badge.textContent = '✓ v2.4.0 · ' + origBadge;
              } else {
                badge.className = 'badge';
                badge.textContent = '● ' + origBadge;
              }
              const kpi0 = document.getElementById('kpi-0');
              const kpiVal0 = document.getElementById('kpi-val-0');
              kpi0.className = 'kpi' + (kpiBump ? ' flash' : '');
              kpiVal0.textContent = kpiBump ? bumpedKpi : origKpi;
              const tip = document.getElementById('chart-tip');
              if (tip) tip.setAttribute('fill', bState === 'live' ? '#10B981' : '#2563EB');
            }""",
            [x, y, cta_state, r_scale, r_op, pct, b_state, kpi_bump, cx, cy, orig_badge, orig_kpi0, bumped_kpi0],
        )
        png = page.screenshot(type="png")
        im = Image.open(io.BytesIO(png)).convert("RGB")
        raw_imgs.append(im)
        durations.append(delay_ms)

    # Quantize frames using a shared adaptive palette so the raw GIF is clean & lightweight
    pal_img = raw_imgs[-1].quantize(colors=240, method=Image.Quantize.MEDIANCUT)
    q_frames = [im.quantize(palette=pal_img, dither=Image.Dither.NONE) for im in raw_imgs]
    buf = io.BytesIO()
    q_frames[0].save(
        buf,
        format="GIF",
        save_all=True,
        append_images=q_frames[1:],
        duration=durations,
        loop=0,
        optimize=True,
    )
    return buf.getvalue(), rects


def generate_for_locale(lang_code: str, browser, exe_path: Path):
    cfg = DEMO_LOCALES[lang_code]
    d = cfg.get("dir", "ltr")
    is_rtl = (d == "rtl")
    out_dir = OUT_BASE / lang_code
    out_dir.mkdir(parents=True, exist_ok=True)

    tmp_home = Path(tempfile.mkdtemp(prefix=f"hmark_gifdemo_{lang_code}_"))
    env = os.environ.copy()
    env["HANDRAW_MARK_HOME"] = str(tmp_home)

    proc = subprocess.Popen(
        [str(exe_path), "web", "--no-open", "--port", str(PORT)],
        cwd=str(ROOT),
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        env=env,
    )
    try:
        wait_server(f"{BASE}/api/workspace")
        api_post("/api/ui/state", {"language": lang_code})
        api_post("/api/projects", {"name": cfg["project_name"]})

        context = browser.new_context(viewport={"width": 1280, "height": 820}, device_scale_factor=1)
        try:
            # 1. Record raw animated GIF of the localized sample app
            mock_page = context.new_page()
            raw_gif, rects = record_demo_gif_frames(mock_page, cfg)
            mock_page.close()

            # 2. Import raw GIF into Handraw Mark project
            b64_gif = "data:image/gif;base64," + base64.b64encode(raw_gif).decode("ascii")
            added = api_post(
                "/api/items/upload",
                {
                    "name": cfg["slides"][0]["title"] + ".gif",
                    "base64": b64_gif,
                },
            )
            item = added["addedItem"]
            item_id = item["id"]

            # 3. Attach genuine Handraw Mark hand-drawn vector annotations aligned to DOM rects
            cta = rects["#btn-cta"]
            sb = rects["#status-badge"]
            dw = rects["#deploy-wrap"]
            apiv = rects["#api-v"]

            cta_cx = cta["x"] + cta["w"] / 2
            lbl_x = 395 if not is_rtl else 435
            from_x = 560 if not is_rtl else 455
            ctrl_x = (from_x + cta_cx) / 2 + (55 if not is_rtl else -55)
            b1_x = cta["x"] + cta["w"] - 4 if not is_rtl else cta["x"] + 4
            b2_x = apiv["x"] - 22 if not is_rtl else apiv["x"] + apiv["w"] + 22

            doc = item["doc"]
            doc["canvas"]["frame"] = "none"
            doc["canvas"]["padding"] = 0
            doc["annotations"] = [
                {
                    "id": "ann-callout-cta",
                    "type": "callout",
                    "color": "#C93B2B",
                    "strokeWidth": 3.0,
                    "roughness": 1.3,
                    "seed": 412,
                    "targetBox": {"x": cta["x"] - 4, "y": cta["y"] - 4, "w": cta["w"] + 8, "h": cta["h"] + 8},
                    "highlight": "round-rect",
                    "arrow": {
                        "style": "curved",
                        "from": {"x": from_x, "y": 248},
                        "to": {"x": cta_cx, "y": cta["y"] + cta["h"] + 6},
                        "control": {"x": ctrl_x, "y": 175},
                        "head": "sketch-filled",
                    },
                    "label": {
                        "text": cfg["slides"][0]["callout"],
                        "x": lbl_x,
                        "y": 228,
                        "fontSize": 20,
                        "fontFamily": "marker",
                        "style": "sticky-paper",
                        "align": "center",
                    },
                },
                {
                    "id": "ann-badge-1",
                    "type": "badge",
                    "color": "#C93B2B",
                    "number": 1,
                    "center": {"x": b1_x, "y": cta["y"] - 2},
                    "radius": 17,
                    "seed": 71,
                },
                {
                    "id": "ann-hl-status",
                    "type": "highlight",
                    "color": "#F59E0B",
                    "opacity": 0.28,
                    "seed": 219,
                    "rect": {"x": sb["x"] - 5, "y": sb["y"] - 4, "w": sb["w"] + 10, "h": sb["h"] + 8},
                },
                {
                    "id": "ann-box-progress",
                    "type": "rect",
                    "color": "#2563EB",
                    "strokeWidth": 2.2,
                    "roughness": 1.1,
                    "seed": 318,
                    "rect": {"x": dw["x"] - 3, "y": dw["y"] - 3, "w": dw["w"] + 6, "h": dw["h"] + 6},
                },
                {
                    "id": "ann-badge-2",
                    "type": "badge",
                    "color": "#1F7A4D",
                    "number": 2,
                    "center": {"x": b2_x, "y": apiv["y"] + apiv["h"] / 2},
                    "radius": 16,
                    "seed": 73,
                },
                {
                    "id": "ann-redact-key",
                    "type": "redact",
                    "redactStyle": "mosaic",
                    "color": "#1E1B18",
                    "seed": 901,
                    "rect": {"x": apiv["x"] - 2, "y": apiv["y"] - 2, "w": apiv["w"] + 4, "h": apiv["h"] + 4},
                },
            ]
            api_post("/api/items/update-doc", {"itemId": item_id, "doc": doc})

            # 4. Open Handraw Mark Focus Editor & export via REAL multi-frame GIF compositor
            app_page = context.new_page()
            app_page.goto(f"{BASE}/", wait_until="domcontentloaded")
            app_page.wait_for_function(f"() => window.I18N && document.documentElement.lang === '{lang_code}'", timeout=15000)
            app_page.wait_for_timeout(500)
            app_page.click("#mode-focus")
            app_page.wait_for_timeout(700)

            # Click the real Export GIF button (#btn-save) and wait for /api/items/export to finish
            with app_page.expect_response(lambda r: "/api/items/export" in r.url and r.status == 200, timeout=30000) as resp_info:
                app_page.click("#btn-save")
            exp_json = resp_info.value.json()
            exported_gif = Path(exp_json["path"])
            if not exported_gif.exists():
                raise RuntimeError(f"Expected exported GIF at {exported_gif}")

            dest_gif = out_dir / "06-gif-demo.gif"
            shutil.copy2(exported_gif, dest_gif)
            app_page.close()

            # 5. Refresh 05-orb-bar.webp showing the updated Floating Bar (with GIF button!)
            orb_page = context.new_page()
            orb_page.set_viewport_size({"width": 360, "height": 100})
            orb_page.goto(f"{BASE}/orb.html", wait_until="domcontentloaded")
            orb_page.wait_for_function(f"() => window.I18N && document.documentElement.lang === '{lang_code}'", timeout=15000)
            orb_page.wait_for_timeout(320)
            orb_page.evaluate(
                """() => {
                  const gifBtn = document.getElementById('btn-gif');
                  const orb = document.getElementById('orb');
                  if (gifBtn) gifBtn.hidden = false;
                  if (orb) orb.classList.add('has-gif');
                  document.documentElement.style.background = '#F6F3EC';
                  document.body.style.background = 'radial-gradient(#D8D1C4 1.1px, transparent 1.1px) 0 0 / 16px 16px, #F6F3EC';
                }"""
            )
            orb_page.wait_for_timeout(120)
            save_webp(orb_page.screenshot(type="png"), out_dir / "05-orb-bar.webp", quality=90)
            orb_page.close()

            print(
                f"[{lang_code}] Generated 06-gif-demo.gif ({dest_gif.stat().st_size/1024:.1f} KB) "
                f"& refreshed 05-orb-bar.webp ({(out_dir/'05-orb-bar.webp').stat().st_size/1024:.1f} KB)"
            )
        finally:
            context.close()
    finally:
        proc.terminate()
        try:
            proc.wait(timeout=5)
        except Exception:
            proc.kill()
        shutil.rmtree(tmp_home, ignore_errors=True)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--lang", default="zh-CN")
    parser.add_argument("--all", action="store_true")
    args = parser.parse_args()

    langs = list(DEMO_LOCALES.keys()) if args.all else [args.lang]
    with sync_playwright() as p:
        browser = p.chromium.launch(headless=True, channel="chrome")
        try:
            for code in langs:
                generate_for_locale(code, browser, EXE)
        finally:
            browser.close()


if __name__ == "__main__":
    main()
