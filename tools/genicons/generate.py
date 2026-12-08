"""Generate unified Handraw Mark (手绘图注) multi-resolution icons from master SVGs.

Produces:
  - internal/desktop/icon.png             (512x512 RGBA from web/img/logo.svg)
  - internal/desktop/tray.png             (64x64 RGBA from optical-small web/img/logo-sm.svg)
  - packaging/windows/handraw-mark.ico    (16, 24, 32 from logo-sm.svg; 48, 64, 128, 256 from logo.svg)
  - Optional --preview <png>              (multi-size light/dark contact sheet)

Usage:
  python tools/genicons/generate.py
  python tools/genicons/generate.py --preview path/to/preview.png
"""
from __future__ import annotations

import argparse
import io
import struct
from pathlib import Path

from PIL import Image, ImageDraw
from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parents[2]
LOGO_MASTER = ROOT / "web" / "img" / "logo.svg"
LOGO_SMALL = ROOT / "web" / "img" / "logo-sm.svg"


def render_svg_png(browser, svg_text: str, size: int, supersample: int = 2) -> Image.Image:
    """Render SVG via Chromium Skia with supersampling and transparent background."""
    page = browser.new_page(
        viewport={"width": size, "height": size},
        device_scale_factor=supersample,
    )
    html = (
        "<!doctype html><html><head><style>"
        "html,body{margin:0;padding:0;width:100%;height:100%;background:transparent;overflow:hidden;}"
        "svg{display:block;width:100%;height:100%;}"
        f"</style></head><body>{svg_text}</body></html>"
    )
    page.set_content(html)
    raw = page.screenshot(omit_background=True, type="png")
    page.close()
    img = Image.open(io.BytesIO(raw)).convert("RGBA")
    if img.size != (size, size):
        img = img.resize((size, size), Image.Resampling.LANCZOS)
    return img


def write_ico(path: Path, images: list[Image.Image]) -> None:
    """Write a standard multi-resolution Windows ICO (32-bit BGRA DIB <=48px, PNG >=64px)."""
    entries: list[tuple[int, int, bytes]] = []
    for img in images:
        w, h = img.size
        assert w == h and w <= 256
        if w <= 48:
            pixels = img.tobytes("raw", "BGRA")
            row_bytes = w * 4
            xor_rows = b"".join(
                pixels[(y * row_bytes):((y + 1) * row_bytes)]
                for y in range(h - 1, -1, -1)
            )
            and_stride = ((w + 31) // 32) * 4
            and_rows = b"\x00" * (and_stride * h)
            header = struct.pack(
                "<IIIHHIIIIII",
                40,
                w,
                h * 2,
                1,
                32,
                0,
                len(xor_rows) + len(and_rows),
                0, 0, 0, 0,
            )
            payload = header + xor_rows + and_rows
        else:
            buf = io.BytesIO()
            img.save(buf, format="PNG", optimize=True)
            payload = buf.getvalue()
        entries.append((w, h, payload))

    count = len(entries)
    out = bytearray(struct.pack("<HHH", 0, 1, count))
    offset = 6 + 16 * count
    for w, h, payload in entries:
        out.extend(struct.pack(
            "<BBBBHHII",
            0 if w == 256 else w,
            0 if h == 256 else h,
            0, 0, 1, 32,
            len(payload),
            offset,
        ))
        offset += len(payload)
    for _, _, payload in entries:
        out.extend(payload)

    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_bytes(bytes(out))


def build_preview_sheet(sized: dict[int, Image.Image], sibling_256: Image.Image | None = None) -> Image.Image:
    """Create a light/dark visual contact sheet showing 256/128/64/48/32/24/16px + 2x zoomed small sizes."""
    W, H = 980, 620
    sheet = Image.new("RGBA", (W, H), (247, 245, 240, 255))
    draw = ImageDraw.Draw(sheet)

    # Bottom half dark taskbar/desktop simulation
    draw.rectangle([(0, H // 2), (W, H)], fill=(28, 29, 34, 255))
    draw.line([(0, H // 2), (W, H // 2)], fill=(180, 175, 168, 255), width=2)

    sizes = [256, 64, 48, 32, 24, 16]
    for half_idx, y_base in enumerate([24, H // 2 + 24]):
        label_color = (40, 36, 32, 255) if half_idx == 0 else (238, 236, 230, 255)
        x = 28
        for sz in sizes:
            im = sized[sz]
            y_pos = y_base + (256 - sz) // 2
            sheet.alpha_composite(im, (x, y_pos))
            draw.text((x, y_base + 262), f"{sz}px", fill=label_color)
            x += sz + 26

        # Also show sibling handraw-client icon side-by-side at 64px & 32px for suite cohesion check
        if sibling_256 is not None:
            sx = W - 190
            draw.text((sx, y_base + 6), "Suite Pair (64 & 32px)", fill=label_color)
            s64 = sibling_256.resize((64, 64), Image.Resampling.LANCZOS)
            s32 = sibling_256.resize((32, 32), Image.Resampling.LANCZOS)
            sheet.alpha_composite(s64, (sx, y_base + 34))
            sheet.alpha_composite(sized[64], (sx + 78, y_base + 34))
            sheet.alpha_composite(s32, (sx + 16, y_base + 122))
            sheet.alpha_composite(sized[32], (sx + 94, y_base + 122))
            # 16px side-by-side
            s16 = sibling_256.resize((16, 16), Image.Resampling.LANCZOS)
            sheet.alpha_composite(s16, (sx + 24, y_base + 178))
            sheet.alpha_composite(sized[16], (sx + 102, y_base + 178))

    return sheet


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--preview", type=Path, default=None, help="Optional path to save visual preview sheet PNG")
    args = parser.parse_args()

    master_svg = LOGO_MASTER.read_text(encoding="utf-8")
    small_svg = LOGO_SMALL.read_text(encoding="utf-8")

    with sync_playwright() as p:
        try:
            browser = p.chromium.launch(channel="msedge")
        except Exception:
            browser = p.chromium.launch()

        sm_16 = render_svg_png(browser, small_svg, 16, supersample=4)
        sm_24 = render_svg_png(browser, small_svg, 24, supersample=4)
        sm_32 = render_svg_png(browser, small_svg, 32, supersample=4)
        sm_64 = render_svg_png(browser, small_svg, 64, supersample=2)

        lg_48 = render_svg_png(browser, master_svg, 48, supersample=2)
        lg_64 = render_svg_png(browser, master_svg, 64, supersample=2)
        lg_128 = render_svg_png(browser, master_svg, 128, supersample=2)
        lg_256 = render_svg_png(browser, master_svg, 256, supersample=2)
        lg_512 = render_svg_png(browser, master_svg, 512, supersample=2)
        browser.close()

    icon_png = ROOT / "internal" / "desktop" / "icon.png"
    tray_png = ROOT / "internal" / "desktop" / "tray.png"
    lg_512.save(icon_png, format="PNG", optimize=True)
    sm_64.save(tray_png, format="PNG", optimize=True)

    win_ico = ROOT / "packaging" / "windows" / "handraw-mark.ico"
    write_ico(win_ico, [sm_16, sm_24, sm_32, lg_48, lg_64, lg_128, lg_256])

    print(f"Wrote {icon_png} ({icon_png.stat().st_size} bytes)")
    print(f"Wrote {tray_png} ({tray_png.stat().st_size} bytes)")
    print(f"Wrote {win_ico} ({win_ico.stat().st_size} bytes)")

    if args.preview:
        sibling_path = ROOT.parent / "handraw-client" / "internal" / "desktop" / "icon.png"
        sibling_img = Image.open(sibling_path).convert("RGBA") if sibling_path.exists() else None
        sheet = build_preview_sheet(
            {16: sm_16, 24: sm_24, 32: sm_32, 48: lg_48, 64: lg_64, 128: lg_128, 256: lg_256},
            sibling_256=sibling_img,
        )
        args.preview.parent.mkdir(parents=True, exist_ok=True)
        sheet.save(args.preview, format="PNG", optimize=True)
        print(f"Wrote preview {args.preview}")


if __name__ == "__main__":
    main()
