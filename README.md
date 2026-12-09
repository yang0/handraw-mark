**English (US)** · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja-JP.md) · [한국어](README.ko-KR.md) · [Deutsch](README.de-DE.md) · [Français](README.fr-FR.md) · [Español](README.es-ES.md) · [Português](README.pt-BR.md) · [Русский](README.ru-RU.md) · [Italiano](README.it-IT.md) · [العربية](README.ar-SA.md)

# Handraw Mark

A **screenshot management and annotation tool built for AI Agents**.

Collect screenshots manually via the desktop Floating Bar or let an AI agent capture them for you, have the AI auto-annotate the shots, then manage and browse everything in **PPT single-slide view** or on an **infinite canvas**—while keeping full control to fine-tune any detail.

![Handraw Mark AI-ready screenshot annotation and slide manager](docs/screenshots/en-US/01-hero-focus.webp)

---

## Core Workflow

### 1. Capture & Collect: Floating Bar (4 Ways) or AI Auto-Capture

<img src="docs/screenshots/en-US/05-orb-bar.webp" alt="Desktop Floating Bar" width="320">

- **Desktop Floating Bar (4 ways to collect images manually)**:
  - Window-snap & region snip (`Alt+Shift+A`)
  - One-click paste from system clipboard images or copied files (`Alt+Shift+W`)
  - Cross-app scrolling capture for browsers, chat apps, and desktop windows (`Alt+Shift+F`)
  - Drag and drop any web image, local file, or chat image directly onto the bar
- **AI auto-capture**: Connect via `handraw-mark mcp` and let Claude Code, Cursor, or Codex open your app or webpage and capture single screens or multi-step flows automatically.

### 2. Annotate: Let AI Mark Up Your Screenshots (Editable Anytime)

Once screenshots enter a project, the AI detects UI control bounds, avoids covering text, and adds hand-drawn curved arrows, step badges, highlights, and sensitive-data redactions—syncing live to your window.

Every mark remains an editable vector inside reversible PNGs: drag any arrow to adjust, edit labels, or drop an exported PNG back in later without retaking screenshots.

### 3. Manage & Browse Screenshots in Two Ways

#### 1) Single-Image PPT Slideshow Mode

Browse screenshots one slide at a time from the left filmstrip, reorder pages by dragging, or cycle through multi-screen decks in PPT slideshow mode.

![PPT slideshow mode for browsing screenshots](docs/screenshots/en-US/04-ppt-present.webp)

#### 2) Infinite Canvas Management & Review

Lay out all screenshots side by side on an infinite board—group steps into sections, attach sticky notes, and organize screenshots, notes, links, and status tags in canvas tables.

![Infinite canvas organizing multi-step screenshots](docs/screenshots/en-US/02-ai-board.webp)

![Rich canvas table managing screenshots and review notes](docs/screenshots/en-US/03-table-review.webp)

---

## Connect Your AI Agent (MCP)

Add Handraw Mark to any MCP-compatible client (Claude Code, Cursor, Codex, or Windsurf):

```json
{
  "mcpServers": {
    "handraw-mark": {
      "command": "C:\\path\\to\\handraw-mark.exe",
      "args": ["mcp"]
    }
  }
}
```

Example prompt:

> Open the local dashboard, capture the Configure, Rollout, and Logs screens in sequence, annotate the primary buttons with red hand-drawn arrows, redact the API key, and organize them on my board.

<details>
<summary>View all 15 built-in MCP tools</summary>

| Category | Tools | Purpose |
| :--- | :--- | :--- |
| Projects | `list_projects` / `create_project` / `switch_project` / `get_project` | Create, switch, and read board projects |
| Discovery | `discover_target` / `list_windows` | Detect local desktop apps, windows, and URLs |
| Capture | `capture_and_annotate` / `capture_sequence` | Single capture or multi-step interactive capture with smart annotation placement |
| Annotate & Export | `annotate_item` / `crop_item` / `delete_item` / `export_project` | Annotate in place, crop, and batch-export PNGs |
| Canvas & AI | `add_note` / `add_table` / `generate_image` | Add sticky notes, rich tables, or AI-generated visuals live to the board |

</details>

---

## Quick Start

- **Windows (portable)**: Download `handraw-mark.exe` from [Releases](https://github.com/yang0/handraw-mark/releases) and double-click to launch—runs offline, remembers window layout/mode, and auto-checks GitHub for updates with a subtle breathing icon.
- **macOS (Apple Silicon & Intel)**: Download `handraw-mark-darwin-arm64.zip` (M1–M4) or `handraw-mark-darwin-amd64.zip` (Intel) from [Releases](https://github.com/yang0/handraw-mark/releases), unzip, and drag `手绘图注.app` to `Applications`. For the first unsigned launch, right-click → **Open** (or allow via **System Settings → Privacy & Security**).
- **Build from source** (Go 1.26+):

```bash
go build -o handraw-mark.exe ./cmd/handraw-mark
```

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

---

## Code Signing Policy & License

- Free code signing provided by [SignPath.io](https://signpath.io/), certificate by [SignPath Foundation](https://signpath.org/).
- Binary verification, signing governance, and privacy disclosures: see [SECURITY.md](SECURITY.md).
- Licensed under the [MIT License](LICENSE).
