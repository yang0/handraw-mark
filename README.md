**English (US)** · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja-JP.md) · [한국어](README.ko-KR.md) · [Deutsch](README.de-DE.md) · [Français](README.fr-FR.md) · [Español](README.es-ES.md) · [Português](README.pt-BR.md) · [Русский](README.ru-RU.md) · [Italiano](README.it-IT.md) · [العربية](README.ar-SA.md)

# Handraw Mark

A **screenshot, GIF & annotation tool built for AI Agents**.

Collect screenshots and animated GIFs manually via the desktop Floating Bar or let an AI agent capture them for you, have the AI auto-annotate the shots, then manage and browse everything in **PPT single-slide view** or on an **infinite canvas**—while keeping full control to fine-tune any detail.

![Handraw Mark AI-ready screenshot annotation and slide manager](docs/screenshots/en-US/01-hero-focus.webp)

---

## Core Workflow

### 1. Capture & Collect: Floating Bar (5 Ways) or AI Auto-Capture

<img src="docs/screenshots/en-US/05-orb-bar.webp" alt="Desktop Floating Bar" width="320">

- **Desktop Floating Bar (5 ways to collect media manually)**:
  - Window-snap & region snip (`Alt+Shift+A`)
  - Cross-app scrolling capture for browsers, chat apps, and desktop windows (`Alt+Shift+F`)
  - One-click **GIF screen recording** with cursor capture and automatic project collection (Windows)
  - Paste clipboard images or copied files via hotkey (`Alt+Shift+W`) or right-click menu
  - Drag and drop any web image, local file, or chat image directly onto the bar
- **AI auto-capture**: Connect via `handraw-mark mcp` and let Claude Code, Cursor, or Codex open your app or webpage and capture single screens or multi-step flows automatically.

#### Animated GIF Recording, Live Annotation & Export (Windows)

Click the **GIF** button on the Floating Bar (or right-click the bar / system tray), drag any screen region, and record at 10 FPS for up to 30 seconds with the mouse cursor included and a subtle border that never appears in the recording. Once stopped, the GIF is saved to `exports/` and automatically collected into your active project—playing live on the Infinite Board, Focus Editor, and PPT mode. Pause any moment to draw arrows, step badges, highlights, redactions, or pasted stickers, then export a **composited animated GIF** with every annotation baked into all frames.

![Annotated animated GIF recorded and exported directly with Handraw Mark](docs/screenshots/en-US/06-gif-demo.gif)

**Real-world use cases:**

- **Bug reports & PR reviews**: Record a 6-second UI glitch with cursor movement, draw a red hand-drawn arrow and callout on the broken control, export the annotated GIF, and drop it straight into GitHub Issues, Linear, or Slack.
- **Product tutorials & SOP docs**: Capture a drag-and-drop or multi-click workflow, overlay step numbers (`1` `2` `3`) and highlight boxes on the looping GIF, and embed it directly into Markdown, Notion, or help docs without needing a video player.
- **UI animation & AI run comparison**: Place recorded GIFs beside static screenshots on the Infinite Board or inside a canvas table to compare before/after micro-interactions and AI agent runs side by side, or present them in fullscreen PPT mode.

### 2. Annotate: Let AI Mark Up Your Screenshots (Editable Anytime)

Once screenshots enter a project, the AI detects UI control bounds, avoids covering text, and adds hand-drawn curved arrows, step badges, highlights, and sensitive-data redactions—syncing live to your window.

Every mark remains an editable vector inside reversible PNGs (and overlays cleanly onto animated GIFs): drag any arrow to adjust, edit labels, or drop an exported PNG back in later without retaking screenshots.

### 3. Manage & Browse Screenshots in Two Ways

#### 1) Single-Image PPT Slideshow Mode

Browse screenshots and animated GIFs one slide at a time from the left filmstrip, reorder pages by dragging, or cycle through multi-screen decks in PPT slideshow mode.

![PPT slideshow mode for browsing screenshots](docs/screenshots/en-US/04-ppt-present.webp)

#### 2) Infinite Canvas Management & Review

Lay out all screenshots and looping GIFs side by side on an infinite board—group steps into sections, attach sticky notes, and organize media, notes, links, and status tags in canvas tables.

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

- **Run standalone**: Download `handraw-mark.exe` (Windows) or `handraw-mark-darwin-arm64.zip` / `amd64.zip` (macOS Apple Silicon M1–M6 & Intel) from [Releases](https://github.com/yang0/handraw-mark/releases)—runs offline, remembers window layout/mode, and auto-checks GitHub for updates with a subtle breathing icon.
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
