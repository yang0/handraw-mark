"""Generate high-craft, per-language README showcase screenshots for Handraw Mark.

Usage:
    python tools/genreadme/capture_screenshots.py --lang zh-CN
"""
import argparse
import base64
import json
import os
import shutil
import subprocess
import tempfile
import time
import urllib.request
from pathlib import Path
from playwright.sync_api import sync_playwright

from locales_demo import DEMO_LOCALES

ROOT = Path(__file__).resolve().parents[2]
EXE = ROOT / "handraw-mark.exe"
OUT_BASE = ROOT / "docs" / "screenshots"
PORT = 19890
BASE = f"http://127.0.0.1:{PORT}"


def wait_server(url: str, timeout: float = 15.0):
    deadline = time.time() + timeout
    while time.time() < deadline:
        try:
            with urllib.request.urlopen(url, timeout=1.5) as resp:
                if resp.status == 200:
                    return
        except Exception:
            time.sleep(0.25)
    raise RuntimeError(f"Server did not start at {url}")


def api_post(path: str, payload: dict):
    data = json.dumps(payload).encode("utf-8")
    req = urllib.request.Request(
        f"{BASE}{path}",
        data=data,
        headers={"Content-Type": "application/json"},
        method="POST",
    )
    with urllib.request.urlopen(req, timeout=15) as resp:
        return json.loads(resp.read().decode("utf-8"))


def api_get(path: str):
    with urllib.request.urlopen(f"{BASE}{path}", timeout=15) as resp:
        return json.loads(resp.read().decode("utf-8"))


def render_html_png(page, html: str, width: int = 1200, height: int = 720) -> bytes:
    page.set_viewport_size({"width": width, "height": height})
    page.set_content(html, wait_until="load")
    page.wait_for_timeout(120)
    return page.screenshot(type="png")


def build_mock_dashboard_html(m: dict) -> str:
    nav_html = "".join(
        f'<div class="nav-item {"active" if i == 0 else ""}">'
        f'<span class="dot"></span><span>{label}</span></div>'
        for i, label in enumerate(m["nav"])
    )
    kpi_html = "".join(
        f'''<div class="kpi">
          <div class="kpi-lbl">{lbl}</div>
          <div class="kpi-row"><span class="kpi-val">{val}</span><span class="kpi-tag">{tag}</span></div>
        </div>'''
        for lbl, val, tag in m["kpis"]
    )
    return f"""<!doctype html>
<html><head><meta charset="utf-8"><style>
  * {{ box-sizing: border-box; margin: 0; padding: 0; font-family: "PingFang SC", "Microsoft YaHei", "Segoe UI", sans-serif; }}
  body {{ width: 1200px; height: 720px; background: #F8FAFC; color: #0F172A; display: flex; overflow: hidden; }}
  .side {{ width: 226px; background: #FFFFFF; border-right: 1px solid #E2E8F0; padding: 24px 16px; display: flex; flex-direction: column; gap: 22px; }}
  .brand {{ display: flex; align-items: center; gap: 10px; font-weight: 800; font-size: 17px; color: #0F172A; padding: 0 8px; }}
  .brand-ico {{ width: 32px; height: 32px; border-radius: 9px; background: linear-gradient(135deg, #2563EB, #7C3AED); display: flex; align-items: center; justify-content: center; color: #fff; font-weight: 900; }}
  .nav {{ display: flex; flex-direction: column; gap: 6px; }}
  .nav-item {{ display: flex; align-items: center; gap: 10px; padding: 10px 12px; border-radius: 10px; font-size: 14px; color: #475569; font-weight: 500; }}
  .nav-item.active {{ background: #EFF6FF; color: #1D4ED8; font-weight: 700; }}
  .nav-item .dot {{ width: 8px; height: 8px; border-radius: 50%; background: currentColor; opacity: 0.6; }}
  .main {{ flex: 1; padding: 28px 34px; display: flex; flex-direction: column; gap: 22px; }}
  .hdr {{ display: flex; justify-content: space-between; align-items: center; }}
  .hdr h1 {{ font-size: 24px; font-weight: 800; letter-spacing: -0.02em; }}
  .hdr p {{ font-size: 13.5px; color: #64748B; margin-top: 4px; }}
  .actions {{ display: flex; gap: 12px; align-items: center; }}
  .btn {{ padding: 10px 18px; border-radius: 10px; font-size: 14px; font-weight: 700; border: 1px solid #CBD5E1; background: #fff; color: #334155; }}
  .btn-cta {{ background: linear-gradient(135deg, #2563EB, #4F46E5); color: #fff; border: none; box-shadow: 0 6px 18px rgba(37,99,235,0.28); }}
  .kpis {{ display: grid; grid-template-columns: repeat(3, 1fr); gap: 18px; }}
  .kpi {{ background: #fff; border: 1px solid #E2E8F0; border-radius: 14px; padding: 18px 20px; box-shadow: 0 2px 8px rgba(15,23,42,0.03); }}
  .kpi-lbl {{ font-size: 13px; color: #64748B; font-weight: 600; }}
  .kpi-row {{ display: flex; align-items: baseline; justify-content: space-between; margin-top: 10px; }}
  .kpi-val {{ font-size: 28px; font-weight: 800; color: #0F172A; }}
  .kpi-tag {{ font-size: 12px; font-weight: 700; padding: 3px 9px; border-radius: 999px; background: #DCFCE7; color: #15803D; }}
  .panel {{ flex: 1; background: #fff; border: 1px solid #E2E8F0; border-radius: 16px; padding: 20px 24px; display: flex; flex-direction: column; justify-content: space-between; }}
  .panel-top {{ display: flex; justify-content: space-between; align-items: center; }}
  .panel-top h2 {{ font-size: 16px; font-weight: 700; }}
  .badge {{ font-size: 12px; font-weight: 700; color: #059669; background: #ECFDF5; border: 1px solid #A7F3D0; padding: 4px 10px; border-radius: 999px; }}
  .api-bar {{ display: flex; align-items: center; justify-content: space-between; background: #F8FAFC; border: 1px dashed #CBD5E1; border-radius: 11px; padding: 12px 16px; margin-top: 10px; }}
  .api-k {{ font-size: 13px; color: #475569; font-weight: 600; }}
  .api-v {{ font-family: ui-monospace, Consolas, monospace; font-size: 13.5px; color: #0F172A; background: #E2E8F0; padding: 5px 12px; border-radius: 7px; font-weight: 700; letter-spacing: 0.02em; }}
</style></head><body>
  <aside class="side">
    <div class="brand"><div class="brand-ico">N</div><span>{m["brand"]}</span></div>
    <nav class="nav">{nav_html}</nav>
  </aside>
  <main class="main">
    <div class="hdr">
      <div><h1>{m["heading"]}</h1><p>{m["sub"]}</p></div>
      <div class="actions">
        <div class="btn">{m["secondary"]}</div>
        <div class="btn btn-cta">{m["cta"]}</div>
      </div>
    </div>
    <div class="kpis">{kpi_html}</div>
    <div class="panel">
      <div class="panel-top">
        <h2>{m["chart_title"]}</h2>
        <span class="badge">● {m["status_badge"]}</span>
      </div>
      <svg width="100%" height="210" viewBox="0 0 860 210" fill="none">
        <defs>
          <linearGradient id="g1" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stop-color="#3B82F6" stop-opacity="0.26"/>
            <stop offset="100%" stop-color="#3B82F6" stop-opacity="0.01"/>
          </linearGradient>
        </defs>
        <line x1="20" y1="40" x2="840" y2="40" stroke="#F1F5F9" stroke-width="1.5"/>
        <line x1="20" y1="95" x2="840" y2="95" stroke="#F1F5F9" stroke-width="1.5"/>
        <line x1="20" y1="150" x2="840" y2="150" stroke="#F1F5F9" stroke-width="1.5"/>
        <path d="M 30 165 C 120 155, 170 118, 250 122 C 340 126, 400 72, 490 78 C 580 84, 650 38, 740 44 C 790 47, 815 28, 835 22 L 835 190 L 30 190 Z" fill="url(#g1)"/>
        <path d="M 30 165 C 120 155, 170 118, 250 122 C 340 126, 400 72, 490 78 C 580 84, 650 38, 740 44 C 790 47, 815 28, 835 22" stroke="#2563EB" stroke-width="3.5" stroke-linecap="round"/>
        <circle cx="250" cy="122" r="5.5" fill="#fff" stroke="#2563EB" stroke-width="3"/>
        <circle cx="490" cy="78" r="5.5" fill="#fff" stroke="#2563EB" stroke-width="3"/>
        <circle cx="740" cy="44" r="6" fill="#2563EB" stroke="#fff" stroke-width="3"/>
      </svg>
      <div class="api-bar">
        <span class="api-k">{m["api_label"]}</span>
        <span class="api-v">{m["api_val"]}</span>
      </div>
    </div>
  </main>
</body></html>"""


def build_mock_compare_html(m: dict) -> str:
    colors = [("#FEF3C7", "#B45309", "#F59E0B"), ("#DBEAFE", "#1D4ED8", "#3B82F6"), ("#F3E8FF", "#6D28D9", "#8B5CF6")]
    cards_html = ""
    for i, (title, desc, pill) in enumerate(m["cards"]):
        bg, fg, bd = colors[i % 3]
        cards_html += f'''
        <div class="card" style="border-top: 4px solid {bd};">
          <span class="pill" style="background:{bg};color:{fg};">{pill}</span>
          <h3>{title}</h3>
          <p>{desc}</p>
          <div class="mini-preview">
            <div class="mp-bar"></div>
            <div class="mp-grid"><div></div><div></div><div></div></div>
          </div>
        </div>'''
    return f"""<!doctype html>
<html><head><meta charset="utf-8"><style>
  * {{ box-sizing: border-box; margin: 0; padding: 0; font-family: "PingFang SC", "Microsoft YaHei", "Segoe UI", sans-serif; }}
  body {{ width: 1200px; height: 720px; background: linear-gradient(180deg, #FFFDF9, #F5F2EA); color: #1E1B18; padding: 44px 52px; display: flex; flex-direction: column; gap: 30px; }}
  .top {{ display: flex; justify-content: space-between; align-items: flex-end; }}
  .top h1 {{ font-size: 32px; font-weight: 800; }}
  .top p {{ font-size: 15px; color: #64748B; margin-top: 8px; }}
  .brand {{ font-size: 13px; font-weight: 700; color: #B74227; background: #FCE6DF; padding: 6px 14px; border-radius: 999px; }}
  .grid {{ flex: 1; display: grid; grid-template-columns: repeat(3, 1fr); gap: 24px; }}
  .card {{ background: #fff; border: 1px solid rgba(30,27,24,0.1); border-radius: 18px; padding: 26px; display: flex; flex-direction: column; gap: 14px; box-shadow: 0 10px 26px rgba(30,27,24,0.06); }}
  .pill {{ align-self: flex-start; font-size: 12px; font-weight: 700; padding: 4px 11px; border-radius: 999px; }}
  .card h3 {{ font-size: 20px; font-weight: 800; }}
  .card p {{ font-size: 14px; line-height: 1.65; color: #57534E; flex: 1; }}
  .mini-preview {{ background: #F8F6F1; border-radius: 12px; padding: 14px; display: flex; flex-direction: column; gap: 10px; }}
  .mp-bar {{ height: 14px; width: 62%; background: #E7E2D8; border-radius: 6px; }}
  .mp-grid {{ display: grid; grid-template-columns: repeat(3, 1fr); gap: 8px; }}
  .mp-grid div {{ height: 64px; background: #EFEAE0; border-radius: 8px; }}
</style></head><body>
  <div class="top">
    <div><h1>{m["heading"]}</h1><p>{m["sub"]}</p></div>
    <span class="brand">{m["brand"]}</span>
  </div>
  <div class="grid">{cards_html}</div>
</body></html>"""


def build_mock_mcp_html(m: dict) -> str:
    steps_html = "".join(
        f'''<div class="step">
          <div class="step-ico">✓</div>
          <div><div class="tool">{tool}</div><div class="desc">{desc}</div></div>
        </div>'''
        for tool, desc in m["steps"]
    )
    return f"""<!doctype html>
<html><head><meta charset="utf-8"><style>
  * {{ box-sizing: border-box; margin: 0; padding: 0; font-family: "PingFang SC", "Microsoft YaHei", "Segoe UI", sans-serif; }}
  body {{ width: 1200px; height: 720px; background: #0F172A; color: #F8FAFC; padding: 44px 56px; display: flex; flex-direction: column; gap: 24px; }}
  .hdr {{ display: flex; justify-content: space-between; align-items: center; border-bottom: 1px solid rgba(255,255,255,0.1); padding-bottom: 18px; }}
  .hdr h1 {{ font-size: 22px; font-weight: 800; color: #FFFDF9; }}
  .pill {{ font-family: ui-monospace, Consolas, monospace; font-size: 12.5px; color: #34D399; background: rgba(16,185,129,0.14); border: 1px solid rgba(52,211,153,0.35); padding: 5px 12px; border-radius: 999px; }}
  .user-msg {{ align-self: flex-end; max-width: 78%; background: linear-gradient(135deg, #2563EB, #4F46E5); color: #fff; padding: 16px 22px; border-radius: 18px 18px 4px 18px; font-size: 16px; line-height: 1.6; box-shadow: 0 8px 24px rgba(37,99,235,0.3); }}
  .agent-card {{ background: #1E293B; border: 1px solid rgba(148,163,184,0.2); border-radius: 18px; padding: 24px 28px; display: flex; flex-direction: column; gap: 16px; }}
  .step {{ display: flex; align-items: center; gap: 14px; background: rgba(15,23,42,0.55); border: 1px solid rgba(148,163,184,0.14); padding: 14px 18px; border-radius: 12px; }}
  .step-ico {{ width: 28px; height: 28px; border-radius: 50%; background: #10B981; color: #052E16; font-weight: 900; display: flex; align-items: center; justify-content: center; flex-shrink: 0; }}
  .tool {{ font-family: ui-monospace, Consolas, monospace; font-size: 14px; font-weight: 700; color: #38BDF8; }}
  .desc {{ font-size: 14px; color: #CBD5E1; margin-top: 3px; }}
  .done {{ font-size: 15.5px; font-weight: 700; color: #A7F3D0; padding-top: 4px; }}
</style></head><body>
  <div class="hdr"><h1>{m["brand"]}</h1><span class="pill">MCP stdio · handraw-mark.exe mcp</span></div>
  <div class="user-msg">{m["prompt"]}</div>
  <div class="agent-card">{steps_html}<div class="done">✨ {m["done"]}</div></div>
</body></html>"""


def to_data_url(png_bytes: bytes) -> str:
    return "data:image/png;base64," + base64.b64encode(png_bytes).decode("ascii")


def capture_locale(lang_code: str):
    if lang_code not in DEMO_LOCALES:
        raise SystemExit(f"Unsupported demo locale: {lang_code}")
    cfg = DEMO_LOCALES[lang_code]
    out_dir = OUT_BASE / lang_code
    out_dir.mkdir(parents=True, exist_ok=True)

    tmp_home = Path(tempfile.gettempdir()) / f"HandrawMark-{lang_code}"
    shutil.rmtree(tmp_home, ignore_errors=True)
    tmp_home.mkdir(parents=True, exist_ok=True)
    env = os.environ.copy()
    env["HANDRAW_MARK_HOME"] = str(tmp_home)
    proc = subprocess.Popen(
        [str(EXE), "web", "--no-open", "--port", str(PORT)],
        cwd=str(ROOT),
        env=env,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
    )
    try:
        wait_server(f"{BASE}/api/workspace")
        # 1. Switch language & create localized showcase project
        api_post("/api/ui/state", {"language": lang_code})
        api_post("/api/projects", {"name": cfg["project_name"]})

        with sync_playwright() as p:
            try:
                browser = p.chromium.launch(headless=True, channel="msedge")
            except Exception:
                browser = p.chromium.launch(headless=True, channel="chrome")

            # Generate 3 high-craft realistic mock UI PNGs
            mock_page = browser.new_page(device_scale_factor=2)
            png1 = render_html_png(mock_page, build_mock_dashboard_html(cfg["slides"][0]["mock"]))
            png2 = render_html_png(mock_page, build_mock_compare_html(cfg["slides"][1]["mock"]))
            png3 = render_html_png(mock_page, build_mock_mcp_html(cfg["slides"][2]["mock"]))
            mock_page.close()

            # Upload 3 slides
            u1 = api_post("/api/items/upload", {"name": cfg["slides"][0]["title"] + ".png", "base64": to_data_url(png1)})
            item1 = u1["addedItem"]
            u2 = api_post("/api/items/upload", {"name": cfg["slides"][1]["title"] + ".png", "base64": to_data_url(png2)})
            item2 = u2["addedItem"]
            u3 = api_post("/api/items/upload", {"name": cfg["slides"][2]["title"] + ".png", "base64": to_data_url(png3)})
            item3 = u3["addedItem"]

            # Also upload thumbnails as cell assets for our Rich Table!
            c1 = api_post("/api/assets/upload", {"prefix": "cell", "base64": to_data_url(png1)})["asset"]
            c2 = api_post("/api/assets/upload", {"prefix": "cell", "base64": to_data_url(png2)})["asset"]
            c3 = api_post("/api/assets/upload", {"prefix": "cell", "base64": to_data_url(png3)})["asset"]

            # Annotate Slide 1 richly (Callout + Step Badges 1/2/3 + Highlighter + Redact + Hand-torn Note)
            s1 = cfg["slides"][0]
            doc1 = item1["doc"]
            doc1["canvas"]["frame"] = "browser"
            doc1["canvas"]["padding"] = 34
            doc1["canvas"]["title"] = s1["browser_title"]
            doc1["annotations"] = [
                {
                    "id": "ann-callout-cta",
                    "type": "callout",
                    "color": "#C93B2B",
                    "strokeWidth": 3.2,
                    "roughness": 1.35,
                    "seed": 412,
                    "targetBox": {"x": 994, "y": 24, "w": 176, "h": 48},
                    "highlight": "round-rect",
                    "arrow": {
                        "style": "curved",
                        "from": {"x": 790, "y": 290},
                        "to": {"x": 1030, "y": 76},
                        "control": {"x": 965, "y": 230},
                        "head": "sketch-filled",
                    },
                    "label": {
                        "text": s1["callout"],
                        "x": 520,
                        "y": 258,
                        "fontSize": 24,
                        "fontFamily": "marker",
                        "style": "sticky-paper",
                        "align": "center",
                    },
                },
                {
                    "id": "ann-hl-kpi",
                    "type": "highlight",
                    "color": "#FACC15",
                    "opacity": 0.42,
                    "seed": 118,
                    "rect": {"x": 270, "y": 152, "w": 175, "h": 42},
                },
                {
                    "id": "ann-badge-1",
                    "type": "badge",
                    "color": "#C93B2B",
                    "number": 1,
                    "center": {"x": 990, "y": 24},
                    "radius": 20,
                    "seed": 71,
                },
                {
                    "id": "ann-badge-2",
                    "type": "badge",
                    "color": "#2563EB",
                    "number": 2,
                    "center": {"x": 254, "y": 114},
                    "radius": 20,
                    "seed": 72,
                },
                {
                    "id": "ann-badge-3",
                    "type": "badge",
                    "color": "#1F7A4D",
                    "number": 3,
                    "center": {"x": 756, "y": 644},
                    "radius": 20,
                    "seed": 73,
                },
                {
                    "id": "ann-redact-key",
                    "type": "redact",
                    "redactStyle": "mosaic",
                    "color": "#1E1B18",
                    "seed": 901,
                    "rect": {"x": 782, "y": 635, "w": 330, "h": 34},
                },
                {
                    "id": "ann-text-redact",
                    "type": "text",
                    "color": "#1F7A4D",
                    "seed": 211,
                    "label": {
                        "text": s1["text_tag"],
                        "x": 850,
                        "y": 562,
                        "fontSize": 22,
                        "fontFamily": "marker",
                        "style": "pill",
                        "align": "center",
                    },
                },
                {
                    "id": "ann-note-corner",
                    "type": "note",
                    "color": "#8B5E34",
                    "fill": "yellow",
                    "seed": 505,
                    "rect": {"x": 286, "y": 465, "w": 315, "h": 135},
                    "label": {
                        "text": s1["note_text"],
                        "x": 286,
                        "y": 465,
                        "fontSize": 22,
                        "fontFamily": "marker",
                        "style": "plain",
                        "align": "left",
                    },
                },
            ]
            api_post("/api/items/update-doc", {"itemId": item1["id"], "doc": doc1})

            # Annotate Slide 2 cleanly
            s2 = cfg["slides"][1]
            doc2 = item2["doc"]
            doc2["canvas"]["frame"] = "paper"
            doc2["canvas"]["padding"] = 30
            doc2["annotations"] = [
                {
                    "id": "ann2-callout",
                    "type": "callout",
                    "color": "#C93B2B",
                    "strokeWidth": 3.2,
                    "roughness": 1.35,
                    "seed": 612,
                    "targetBox": {"x": 62, "y": 182, "w": 344, "h": 460},
                    "highlight": "round-rect",
                    "arrow": {
                        "style": "curved",
                        "from": {"x": 520, "y": 122},
                        "to": {"x": 388, "y": 212},
                        "control": {"x": 450, "y": 140},
                        "head": "sketch-filled",
                    },
                    "label": {
                        "text": s2["callout"],
                        "x": 510,
                        "y": 64,
                        "fontSize": 24,
                        "fontFamily": "marker",
                        "style": "sticky-paper",
                        "align": "center",
                    },
                },
                {
                    "id": "ann2-badge",
                    "type": "badge",
                    "color": "#C93B2B",
                    "number": 1,
                    "center": {"x": 74, "y": 192},
                    "radius": 22,
                    "seed": 74,
                },
            ]
            api_post("/api/items/update-doc", {"itemId": item2["id"], "doc": doc2})

            # Annotate Slide 3 cleanly
            s3 = cfg["slides"][2]
            doc3 = item3["doc"]
            doc3["canvas"]["frame"] = "browser"
            doc3["canvas"]["padding"] = 28
            doc3["canvas"]["title"] = s3["browser_title"]
            doc3["annotations"] = [
                {
                    "id": "ann3-callout",
                    "type": "callout",
                    "color": "#F59E0B",
                    "strokeWidth": 3.2,
                    "roughness": 1.35,
                    "seed": 812,
                    "targetBox": {"x": 74, "y": 255, "w": 1052, "h": 370},
                    "highlight": "round-rect",
                    "arrow": {
                        "style": "curved",
                        "from": {"x": 280, "y": 180},
                        "to": {"x": 320, "y": 255},
                        "control": {"x": 260, "y": 225},
                        "head": "sketch-filled",
                    },
                    "label": {
                        "text": s3["callout"],
                        "x": 84,
                        "y": 115,
                        "fontSize": 24,
                        "fontFamily": "marker",
                        "style": "sticky-paper",
                        "align": "center",
                    },
                }
            ]
            api_post("/api/items/update-doc", {"itemId": item3["id"], "doc": doc3})

            # Arrange clean editorial layout on Infinite Board with crisp Section header spacing:
            api_post(
                "/api/board/batch",
                {
                    "patches": [
                        {"kind": "item", "id": item1["id"], "x": 100, "y": 136, "scale": 0.50},
                        {"kind": "item", "id": item2["id"], "x": 750, "y": 136, "scale": 0.50},
                        {"kind": "item", "id": item3["id"], "x": 1400, "y": 136, "scale": 0.50},
                    ]
                },
            )
            api_post(
                "/api/sections",
                {
                    "title": cfg["section_title"],
                    "x": 60,
                    "y": 24,
                    "width": 1990,
                    "height": 530,
                    "color": "paper",
                },
            )
            api_post(
                "/api/notes",
                {
                    "title": cfg["board_note"]["title"],
                    "text": cfg["board_note"]["text"],
                    "x": 60,
                    "y": 592,
                    "width": 470,
                    "height": 345,
                    "color": "yellow",
                    "font": "hand",
                    "fontSize": 22,
                },
            )

            tbl_cfg = cfg["table"]
            cols = [
                {"id": "c1", "name": tbl_cfg["columns"][0], "width": 230},
                {"id": "c2", "name": tbl_cfg["columns"][1], "width": 210},
                {"id": "c3", "name": tbl_cfg["columns"][2], "width": 470},
                {"id": "c4", "name": tbl_cfg["columns"][3], "width": 210},
            ]
            cell_imgs = [c1, c2, c3]
            rows = []
            for idx, r in enumerate(tbl_cfg["rows"]):
                rows.append(
                    {
                        "id": f"r{idx+1}",
                        "cells": {
                            "c1": {"text": r["name"], "bgColor": r["bg"]},
                            "c2": {"imageAsset": cell_imgs[idx], "text": r.get("thumb_note", ""), "bgColor": "none"},
                            "c3": {
                                "text": r["desc"],
                                "links": [{"title": r["link"][0], "url": r["link"][1]}],
                                "bgColor": "none",
                            },
                            "c4": {
                                "tag": {"text": r["tag"][0], "color": r["tag"][1]},
                                "text": r.get("status_note", ""),
                                "bgColor": r["bg"],
                            },
                        },
                    }
                )
            api_post(
                "/api/tables",
                {
                    "title": tbl_cfg["title"],
                    "headerTint": "red",
                    "x": 575,
                    "y": 592,
                    "scale": 1.0,
                    "columns": cols,
                    "rows": rows,
                },
            )
            # Set exact Hero Board camera so everything sits cleanly above the floating dock
            api_post("/api/projects/board-state", {"panX": 182, "panY": 24, "zoom": 0.51})

            # Open main app at crisp 1440x860 @2x HiDPI
            context = browser.new_context(viewport={"width": 1440, "height": 860}, device_scale_factor=2)
            page = context.new_page()
            page.goto(BASE, wait_until="domcontentloaded")
            page.wait_for_function(f"() => window.I18N && document.documentElement.lang === '{lang_code}'")
            page.wait_for_timeout(900)
            page.screenshot(path=str(out_dir / "01-hero-board.png"))
            print("Saved", out_dir / "01-hero-board.png")

            # Shot 5a: 12-Language Switcher open on Hero Board
            page.click("#btn-lang")
            page.wait_for_timeout(250)
            page.screenshot(path=str(out_dir / "05-languages.png"))
            print("Saved", out_dir / "05-languages.png")
            page.keyboard.press("Escape")
            page.wait_for_timeout(150)

            # Shot 4: Close-up of Rich Media Table + Sticky Note using real Space+Drag pan and zoom buttons!
            page.click("#btn-zoom-in")
            page.click("#btn-zoom-in")
            page.wait_for_timeout(150)
            page.keyboard.down("Space")
            page.mouse.move(720, 620)
            page.mouse.down()
            page.mouse.move(740, 260, steps=12)
            page.mouse.up()
            page.keyboard.up("Space")
            page.wait_for_timeout(300)
            page.screenshot(path=str(out_dir / "04-table-notes.png"))
            print("Saved", out_dir / "04-table-notes.png")

            # Shot 2: Single-Image Focus Editor (Slide 1 with full organic hand-inked annotations + inspector)
            page.click("#mode-focus")
            page.wait_for_timeout(750)
            page.screenshot(path=str(out_dir / "02-focus-annotate.png"))
            print("Saved", out_dir / "02-focus-annotate.png")

            # Shot 3: Fullscreen PPT Presentation Player with Laser Pointer & Slide Strip!
            page.click("#btn-ppt-play")
            page.wait_for_timeout(550)
            # Toggle slide strip open & laser pointer on, move mouse onto slide for glowing red laser dot
            page.click("#ppt-btn-strip")
            page.click("#ppt-btn-laser")
            page.mouse.move(940, 290)
            page.wait_for_timeout(250)
            page.screenshot(path=str(out_dir / "03-ppt-present.png"))
            print("Saved", out_dir / "03-ppt-present.png")
            page.keyboard.press("Escape")
            page.wait_for_timeout(200)

            # Shot 5b: Desktop Floating Orb rendered crisply on a warm paper showcase card
            orb_page = context.new_page()
            orb_page.set_viewport_size({"width": 440, "height": 130})
            orb_page.goto(f"{BASE}/orb.html", wait_until="domcontentloaded")
            orb_page.wait_for_function(f"() => window.I18N && document.documentElement.lang === '{lang_code}'")
            orb_page.wait_for_timeout(350)
            # Give a soft warm paper dot backdrop around the transparent orb window for crisp README display
            orb_page.evaluate(
                """() => {
                  document.documentElement.style.background = '#F6F3EC';
                  document.body.style.background = 'radial-gradient(#D8D1C4 1.1px, transparent 1.1px) 0 0 / 16px 16px, #F6F3EC';
                }"""
            )
            orb_page.wait_for_timeout(120)
            orb_page.screenshot(path=str(out_dir / "05-floating-orb.png"))
            print("Saved", out_dir / "05-floating-orb.png")

            browser.close()
    finally:
        proc.terminate()
        try:
            proc.wait(timeout=5)
        except Exception:
            proc.kill()
        shutil.rmtree(tmp_home, ignore_errors=True)


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--lang", default="zh-CN")
    args = parser.parse_args()
    capture_locale(args.lang)
