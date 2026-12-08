[English (US)](README.md) · [简体中文](README.zh-CN.md) · **繁體中文** · [日本語](README.ja-JP.md) · [한국어](README.ko-KR.md) · [Deutsch](README.de-DE.md) · [Français](README.fr-FR.md) · [Español](README.es-ES.md) · [Português](README.pt-BR.md) · [Русский](README.ru-RU.md) · [Italiano](README.it-IT.md) · [العربية](README.ar-SA.md)

# 手繪圖註（Handraw Mark）

專為 **AI Agent** 量身打造的截圖管理與標註軟體。

可透過桌面懸浮球以多種方式手動收圖，或直接交由 AI 自動截圖，截完後再讓 AI 自動標註，並透過 **PPT 單圖瀏覽模式** 或 **無限畫布** 管理與瀏覽所有截圖——同時保留人工微調控制權。

![手繪圖註 AI 截圖管理與標註工作台](docs/screenshots/zh-TW/01-hero-focus.webp)

---

## 核心工作流

### 1. 截圖與收圖：桌面懸浮球多種收納 / AI 自動截圖

<img src="docs/screenshots/zh-TW/05-orb-bar.webp" alt="桌面懸浮球" width="320">

- **桌面懸浮球（支援 4 種手動收圖方式）**：
  - 滑鼠懸停自動吸附視窗、單擊截視窗或拖曳框選截圖（`Alt+Shift+A`）
  - 一鍵將剪貼簿中的圖片或複製的檔案貼圖入庫（`Alt+Shift+W`）
  - 跨應用（瀏覽器 / 聊天軟體 / 任意桌面視窗）捲動長截圖並自動拼接（`Alt+Shift+F`）
  - 直接將網頁圖片、本機檔案或對話圖片拖放到懸浮球上即自動收錄
- **AI 自動截圖**：透過內建 `handraw-mark mcp` 串接 Claude Code、Cursor 或 Codex，讓 AI 自動開啟本機應用或網頁，依步驟單張擷取或連續截圖。

### 2. 截完圖後讓 AI 自動標註

截圖收錄後，AI 可自動辨識元件座標、避讓文字並繪製手繪箭頭、步驟編號、螢光標示與敏感資料遮罩，即時同步至桌面視窗。

所有標註皆為可隨時拖曳微調的向量圖層；匯出的高畫質 PNG 無損內嵌向量原始資料，拖回軟體即可繼續編修，不必重截重畫。

### 3. 兩種截圖管理與瀏覽方式

#### 1）PPT 模式單圖瀏覽

可在左側投影片欄單張切換瀏覽、拖曳調整順序，並支援多圖以 PPT 模式輪播展示。

![PPT 模式單圖瀏覽與輪播展示](docs/screenshots/zh-TW/04-ppt-present.webp)

#### 2）無限畫布管理與瀏覽

將多張截圖平鋪在同一張無限畫布上統籌，結合區域框分群、便利貼與富媒體表格統一管理截圖、操作說明、文件連結與審核狀態。

![無限畫布管理與瀏覽多步截圖](docs/screenshots/zh-TW/02-ai-board.webp)

![無限畫布表格管理截圖與說明](docs/screenshots/zh-TW/03-table-review.webp)

---

## 串接 AI Agent（MCP）

在支援 MCP 的用戶端（Claude Code / Cursor / Codex / Windsurf）加入設定：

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

指令範例：

> 開啟本機控制台，依序連拍設定、發佈策略與日誌 3 個畫面，截完圖後用紅色手繪箭頭標出主要按鈕並將 API Key 打碼，同步到畫布。

<details>
<summary>檢視內建的 15 個 MCP 工具</summary>

| 分類 | 工具 | 說明 |
| :--- | :--- | :--- |
| 專案管理 | `list_projects` / `create_project` / `switch_project` / `get_project` | 管理並讀取專案畫布 |
| 目標探索 | `discover_target` / `list_windows` | 探索本機應用、視窗與網址 |
| 自動截圖 | `capture_and_annotate` / `capture_sequence` | 單張擷取或單次工作階段多步連拍並自動標註 |
| 標註匯出 | `annotate_item` / `crop_item` / `delete_item` / `export_project` | AI 原地更新標註、裁切並批次匯出 PNG |
| 畫布管理 | `add_note` / `add_table` / `generate_image` | 即時於畫布新增便利貼、表格或 AI 配圖 |

</details>

---

## 快速上手

- **免安裝執行**：自 [Releases](https://github.com/yang0/handraw-mark/releases) 下載單檔 `handraw-mark.exe` 雙擊即可離線使用，自動記憶視窗與上次檢視模式，並支援 GitHub 呼吸燈圖示一鍵更新。
- **從原始碼建置**（Go 1.26+）：

```bash
go build -o handraw-mark.exe ./cmd/handraw-mark
```

| 快速鍵 | 功能 |
| :--- | :--- |
| `Alt+Shift+A` | 區域 / 視窗吸附截圖 |
| `Alt+Shift+W` | 貼上剪貼簿圖片至專案 |
| `Alt+Shift+F` | 跨視窗捲動長截圖 |
| `Alt+Shift+B` | 顯示 / 隱藏桌面懸浮球 |

---

## 儲存與語系

- **純本機專案目錄**：每個專案皆存為獨立資料夾（`project.hmark.json` + `assets/` + `exports/`），無雲端綁定，可直接納入 Git 版控。
- **12 國語系**：預設美式英文（`English (US)`），可於右上角即時切換繁簡中文、日、韓、德、法、西、葡、俄、義及阿拉伯語（支援 RTL 介面且畫布座標維持 LTR）。
