[English (US)](README.md) · [简体中文](README.zh-CN.md) · **繁體中文** · [日本語](README.ja-JP.md) · [한국어](README.ko-KR.md) · [Deutsch](README.de-DE.md) · [Français](README.fr-FR.md) · [Español](README.es-ES.md) · [Português](README.pt-BR.md) · [Русский](README.ru-RU.md) · [Italiano](README.it-IT.md) · [العربية](README.ar-SA.md)

# 手繪圖註（Handraw Mark）

專為 **AI Agent** 量身打造的截圖、GIF 錄影與標註管理軟體。

可透過桌面懸浮球以多種方式手動收圖或錄製 GIF，或直接交由 AI 自動截圖，截完後再讓 AI 自動標註，並透過 **PPT 單圖瀏覽模式** 或 **無限畫布** 管理與瀏覽所有素材——同時保留人工微調控制權。

![手繪圖註 AI 截圖管理與標註工作台](docs/screenshots/zh-TW/01-hero-focus.webp)

---

## 核心工作流

### 1. 截圖、錄 GIF 與收圖：桌面懸浮球多種收納 / AI 自動截圖

<img src="docs/screenshots/zh-TW/05-orb-bar.webp" alt="桌面懸浮球" width="320">

- **桌面懸浮球（支援 5 種手動採集與收圖方式）**：
  - 滑鼠懸停自動吸附視窗、單擊截視窗或拖曳框選截圖（`Alt+Shift+A`）
  - 跨應用（瀏覽器 / 聊天軟體 / 任意桌面視窗）捲動長截圖並自動拼接（`Alt+Shift+F`）
  - 一鍵**錄製區域 GIF 動圖**（同步錄下游標軌跡、結束自動收錄進目前專案，Windows）
  - 透過快速鍵（`Alt+Shift+W`）或右鍵選單將剪貼簿圖片或複製檔案貼圖入庫
  - 直接將網頁圖片、本機檔案或對話圖片拖放到懸浮球上即自動收錄
- **AI 自動截圖**：透過內建 `handraw-mark mcp` 串接 Claude Code、Cursor 或 Codex，讓 AI 自動開啟本機應用或網頁，依步驟單張擷取或連續截圖。

#### GIF 區域錄影、即時標註與動圖匯出（Windows）

點擊懸浮球上的 **GIF** 按鈕（或右鍵懸浮球 / 系統匣選單選擇「錄製 GIF」），拖曳框選螢幕區域即可開始錄影：錄影外框不入鏡、完整記錄滑鼠游標，以 10 FPS 最長錄製 30 秒。停止後自動儲存至專案 `exports/` 並靜默收錄到目前專案，無需切換視窗打斷工作。GIF 在無限畫布、單圖編輯器與 PPT 模式中都能即時循環播放，可隨時暫停並疊加手繪箭頭、步驟編號、螢光標記、遮罩或貼圖，一鍵**合成匯出含標註的動態 GIF**。

![使用手繪圖註錄製、疊加手繪標註與馬賽克並合成匯出的動態 GIF 示範](docs/screenshots/zh-TW/06-gif-demo.gif)

**實用案例說明：**

- **回報 Bug 與 PR 審查**：錄下 6 秒介面異常或互動重現步驟（含滑鼠點擊軌跡），在單圖畫面加上紅色手繪箭頭與說明，匯出帶標註的 GIF 直接貼到 GitHub Issue、Linear 或 Slack，省去反覆文字解釋。
- **操作教學與 SOP 文件**：錄製拖曳排序或選單操作流程，直接疊加 `1` `2` `3` 步驟編號與重點框，匯出輕量循環 GIF 嵌入 Notion、Markdown 或部落格文章，免轉檔也免外掛播放器。
- **微互動與 AI 成果對比**：將多段錄製的 GIF 與靜態截圖並排放在無限畫布或對比表格中，清楚檢視改版前後的動效差異或 AI Agent 執行過程，開會時按 F5 即可用 PPT 模式輪播展示。

### 2. 截完圖後讓 AI 自動標註

截圖收錄後，AI 可自動辨識元件座標、避讓文字並繪製手繪箭頭、步驟編號、螢光標示與敏感資料遮罩，即時同步至桌面視窗。

所有標註皆為可隨時拖曳微調的向量圖層（同樣適用於動態 GIF）；匯出的高畫質 PNG 無損內嵌向量原始資料，拖回軟體即可繼續編修，不必重截重畫。

### 3. 兩種素材管理與瀏覽方式

#### 1）PPT 模式單圖瀏覽

可在左側投影片欄單張切換瀏覽靜態截圖與動態 GIF、拖曳調整順序，並支援多圖以 PPT 模式輪播展示。

![PPT 模式單圖瀏覽與輪播展示](docs/screenshots/zh-TW/04-ppt-present.webp)

#### 2）無限畫布管理與瀏覽

將多張截圖與循環播放的 GIF 平鋪在同一張無限畫布上統籌，結合區域框分群、便利貼與富媒體表格統一管理畫面、操作說明、文件連結與審核狀態。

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

- **免安裝執行**：自 [Releases](https://github.com/yang0/handraw-mark/releases) 下載 Windows 單檔 `handraw-mark.exe` 或 macOS 版 `handraw-mark-darwin-arm64.zip`（支援 Apple Silicon M1–M6）/ `amd64.zip`，離線即開即用，自動記憶視窗狀態，並支援 GitHub 呼吸燈圖示一鍵更新。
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
