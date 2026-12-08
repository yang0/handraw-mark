[English (US)](README.md) · [简体中文](README.zh-CN.md) · **繁體中文** · [日本語](README.ja-JP.md) · [한국어](README.ko-KR.md) · [Deutsch](README.de-DE.md) · [Français](README.fr-FR.md) · [Español](README.es-ES.md) · [Português](README.pt-BR.md) · [Русский](README.ru-RU.md) · [Italiano](README.it-IT.md) · [العربية](README.ar-SA.md)

# 手繪圖註（Handraw Mark）

專為製作**軟體操作教學與介面說明圖**打造的桌面工具。

可透過內建 MCP 讓 AI 自動擷取畫面與繪製標註初稿，即時同步至畫布，再由人工審核、拖曳微調並批次匯出；亦可全程手動截圖、標註與簡報展示。

![單張手繪標註與微調介面](docs/screenshots/zh-TW/01-hero-focus.webp)

---

## 常見使用情境

### 1. AI 產出教學初稿，人工把關微調

在 Claude Code、Cursor 或 Codex 輸入一句指令，AI 會呼叫 `handraw-mark mcp` 開啟目標畫面、依步驟連拍擷取，並依照元件座標繪製手繪箭頭與步驟編號，即時推送到桌面畫布。

在畫布上一次檢視所有步驟，拖曳避開遮擋文字的箭頭、修改說明文字或補上機密遮罩，確認後即可批次匯出編號 PNG。

![3 步驟軟體教學分鏡畫布](docs/screenshots/zh-TW/02-ai-board.webp)

### 2. 介面改版後直接翻修舊教學圖（可逆 PNG）

匯出的高解析度 PNG 會無損內嵌完整向量標註資料。

日後軟體改版或需要修改文字與箭頭時，只要將舊 PNG 拖回手繪圖註即可繼續編輯，不必重新截圖重畫。

### 3. 多圖教學彙整與現場直接簡報

在無限畫布上透過表格統一管理每個步驟的截圖、操作說明、文件連結與審核狀態（支援匯入 Markdown/CSV，亦可指定欄位由 AI 批次生圖）。

![教學步驟審核總表](docs/screenshots/zh-TW/03-table-review.webp)

支援多圖以 PPT 模式輪播展示。

![全螢幕簡報與雷射筆模式](docs/screenshots/zh-TW/04-ppt-present.webp)

---

## 串接 AI Agent（MCP）

於支援 MCP 的用戶端（Claude Code / Cursor / Codex / Windsurf）加入設定：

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

指令範例：

> 開啟本機控制台，依序連拍設定參數、選擇發佈策略、檢查日誌 3 個畫面，以紅色箭頭標出重點按鈕並將 API Key 打碼，同步到畫布待我審核。

<details>
<summary>檢視內建的 15 個 MCP 工具</summary>

| 分類 | 工具 | 說明 |
| :--- | :--- | :--- |
| 專案管理 | `list_projects` / `create_project` / `switch_project` / `get_project` | 管理並讀取專案畫布 |
| 目標探索 | `discover_target` / `list_windows` | 探索本機應用程式、視窗與網址 |
| 自動擷取 | `capture_and_annotate` / `capture_sequence` | 單張擷取或單次工作階段多步連拍並自動標註 |
| 審核匯出 | `annotate_item` / `crop_item` / `delete_item` / `export_project` | 原地微調標註、裁切並批次匯出 PNG |
| 畫布協作 | `add_note` / `add_table` / `generate_image` | 即時於畫布新增便利貼、表格或 AI 配圖 |

</details>

---

## 快速上手

- **免安裝執行**：雙擊 `handraw-mark.exe` 即可離線使用，自動記憶視窗尺寸、上次模式與專案路徑。
- **從原始碼建置**（Go 1.26+）：

```bash
go build -o handraw-mark.exe ./cmd/handraw-mark
```

- **桌面懸浮球與全域快速鍵**：支援拖圖入庫與單鍵觸發

<img src="docs/screenshots/zh-TW/05-orb-bar.webp" alt="桌面懸浮球" width="320">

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
