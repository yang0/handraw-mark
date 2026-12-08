**English (US)** · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja-JP.md) · [한국어](README.ko-KR.md) · [Deutsch](README.de-DE.md) · [Français](README.fr-FR.md) · [Español](README.es-ES.md) · [Português](README.pt-BR.md) · [Русский](README.ru-RU.md) · [Italiano](README.it-IT.md) · [العربية](README.ar-SA.md)

# Handraw Mark

A desktop tool for creating **software tutorials and annotated UI guides**.

Let an AI agent capture screens and draft hand-drawn annotations via built-in MCP, sync them straight to your board, then review, tweak, and batch-export—or capture and annotate everything manually.

![Single-image hand-drawn annotation editor](docs/screenshots/en-US/01-hero-focus.webp)

---

## Common Workflows

### 1. AI drafts the tutorial, you review and polish

Send a prompt in Claude Code, Cursor, or Codex. Through `handraw-mark mcp`, the agent opens your app or webpage, captures each step, and places hand-drawn arrows and step numbers around UI controls—streaming live onto your board.

Review the full sequence on one canvas, drag any arrow that overlaps text, edit callouts, blur sensitive keys, and batch-export numbered PNGs.

![3-step software tutorial storyboard on the infinite board](docs/screenshots/en-US/02-ai-board.webp)

### 2. Update old tutorial images when your UI ships changes (Reversible PNG)

Exported PNGs embed the full vector annotation scene losslessly.

When your interface changes later, drop an old PNG back into Handraw Mark to move arrows and edit labels without retaking screenshots.

### 3. Organize multi-screen guides and present right from the app

Track screenshots, step notes, doc links, and review status in board tables (supports Markdown/CSV import and batch AI image generation).

![Tutorial step review table on the canvas](docs/screenshots/en-US/03-table-review.webp)

Present multiple screens in PPT slideshow mode.

![Fullscreen slideshow presentation with laser pointer](docs/screenshots/en-US/04-ppt-present.webp)

---

## Connect Your AI Agent (MCP)

Add Handraw Mark to any MCP-compatible client (Claude Code, Cursor, Codex, or Windsurf):

```json
{
  "mcpServers": {
    "handraw-mark": {
      "command": "E:\\path\\to\\handraw-mark.exe",
      "args": ["mcp"]
    }
  }
}
```

Example prompt:

> Open the local dashboard, capture the Configure, Rollout, and Logs screens in sequence, highlight the primary buttons with red hand-drawn arrows, redact the API key, and sync everything to my board for review.

<details>
<summary>View all 15 built-in MCP tools</summary>

| Category | Tools | Purpose |
| :--- | :--- | :--- |
| Projects | `list_projects` / `create_project` / `switch_project` / `get_project` | Create, switch, and read board projects |
| Discovery | `discover_target` / `list_windows` | Detect local desktop apps, windows, and URLs |
| Capture | `capture_and_annotate` / `capture_sequence` | Single capture or multi-step interactive capture with smart annotation placement |
| Edit & Export | `annotate_item` / `crop_item` / `delete_item` / `export_project` | Update annotations in place, crop, and batch-export PNGs |
| Canvas & AI | `add_note` / `add_table` / `generate_image` | Add sticky notes, rich tables, or AI-generated visuals live to the board |

</details>

---

## Quick Start

- **Run standalone**: Double-click `handraw-mark.exe`—works 100% offline and remembers window size, view mode, and your last project.
- **Build from source** (Go 1.26+):

```bash
go build -o handraw-mark.exe ./cmd/handraw-mark
```

- **Floating Bar & global hotkeys**: drop images straight onto the pill bar or trigger captures anywhere

<img src="docs/screenshots/en-US/05-orb-bar.webp" alt="Desktop Floating Bar" width="320">

| Shortcut | Action |
| :--- | :--- |
| `Alt+Shift+A` | Snip region or snap to window |
| `Alt+Shift+W` | Paste clipboard image into project |
| `Alt+Shift+F` | Scrolling window capture |
| `Alt+Shift+B` | Show / hide Floating Bar |

---

## Storage & Languages

- **Plain local folders**: Each project lives in its own directory (`project.hmark.json` + `assets/` + `exports/`), ready for Git with zero cloud lock-in.
- **12 languages**: Defaults to English (US) with instant zero-reload switching across English, Chinese (Simplified & Traditional), Japanese, Korean, German, French, Spanish, Portuguese, Russian, Italian, and Arabic (RTL UI with LTR-locked canvas coordinates).
