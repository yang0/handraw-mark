[English (US)](README.md) · **简体中文** · [繁體中文](README.zh-TW.md) · [日本語](README.ja-JP.md) · [한국어](README.ko-KR.md) · [Deutsch](README.de-DE.md) · [Français](README.fr-FR.md) · [Español](README.es-ES.md) · [Português](README.pt-BR.md) · [Русский](README.ru-RU.md) · [Italiano](README.it-IT.md) · [العربية](README.ar-SA.md)

# 手绘图注（Handraw Mark）

专为 **AI Agent** 量身定制的截图管理与标注软件。

可以通过桌面悬浮球用多种方式手动收图，也可以让 AI 自动截图，截完图后交给 AI 自动标注，再通过 **PPT 单图浏览模式** 或 **无限画布** 管理与浏览全部截图——人工随时保留微调控制权。

![手绘图注 AI 截图管理与标注工作台](docs/screenshots/zh-CN/01-hero-focus.webp)

---

## 核心工作流

### 1. 截屏与收图：桌面悬浮球多种收纳 / AI 自动截图

<img src="docs/screenshots/zh-CN/05-orb-bar.webp" alt="桌面悬浮球" width="320">

- **桌面悬浮球（支持 4 种手动收图方式）**：
  - 悬停自动吸附窗口、单击截窗口或拖拽框选截屏（`Alt+Shift+A`）
  - 一键将剪贴板里的图片或复制的文件贴图入库（`Alt+Shift+W`）
  - 跨应用（浏览器 / 微信 / 任意桌面窗口）滚动截长图并自动拼接（`Alt+Shift+F`）
  - 直接把网页图片、本地文件或聊天图片拖到悬浮球上即自动收录
- **AI 自动截图**：通过内置 `handraw-mark mcp` 接入 Claude Code、Cursor 或 Codex，让 AI 自动打开本地应用或网页，按步骤单张抓拍或连续截屏。

### 2. 截完图后让 AI 自动标注

截图进入项目后，AI 可自动识别界面控件位置、避让文字并画好手绘弯曲箭头、步骤序号、荧光高亮和敏感信息马赛克，实时同步到桌面窗口。

所有标注均为可随时拖动微调的矢量元素；导出的高清 PNG 无损内嵌矢量源码，拖回软件就能继续修改，不用重新截图。

### 3. 两种截图管理与浏览方式

#### 1）PPT 模式单图浏览

可在左侧幻灯片栏逐张切换查看、拖拽调整页序，支持多图用 PPT 模式轮播展示。

![PPT 模式单图浏览与轮播展示](docs/screenshots/zh-CN/04-ppt-present.webp)

#### 2）无限画布管理与浏览

将多张截图平铺在同一张无限画布上统筹，配合区域框分组、便签贴纸和富媒体表格统一管理截图、操作说明、文档链接与审核状态。

![无限画布统筹与浏览多步截图](docs/screenshots/zh-CN/02-ai-board.webp)

![无限画布富媒体表格管理截图](docs/screenshots/zh-CN/03-table-review.webp)

---

## 接入 AI Agent（MCP）

在支持 MCP 的客户端（Claude Code / Cursor / Codex / Windsurf）中添加配置：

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

示例指令：

> 打开本地工作台，按步骤连拍配置、选择发布策略、查看日志 3 个页面，截完图后用红色手绘箭头标出关键按钮并打码 API Key，同步到画布。

<details>
<summary>查看内置的 15 个 MCP 工具</summary>

| 分类 | 工具 | 说明 |
| :--- | :--- | :--- |
| 项目管理 | `list_projects` / `create_project` / `switch_project` / `get_project` | 管理并读取项目画布 |
| 目标发现 | `discover_target` / `list_windows` | 发现本地应用、窗口与网页 |
| 自动抓图 | `capture_and_annotate` / `capture_sequence` | 单步抓图或单会话多步交互连拍并自动标注 |
| 标注导出 | `annotate_item` / `crop_item` / `delete_item` / `export_project` | AI 原地更新标注、裁剪并批量导出 PNG |
| 画布管理 | `add_note` / `add_table` / `generate_image` | 向画布添加便签、表格或 AI 生成配图 |

</details>

---

## 快速上手

- **直接运行**：前往 [Releases](https://github.com/yang0/handraw-mark/releases) 下载单文件 `handraw-mark.exe` 双击即可使用，离线运行，自动记忆窗口与上次状态，并支持从 GitHub 检测更新（呼吸灯图标提示一键升级）。
- **源码编译**（Go 1.26+）：

```bash
go build -o handraw-mark.exe ./cmd/handraw-mark
```

| 快捷键 | 功能 |
| :--- | :--- |
| `Alt+Shift+A` | 区域 / 窗口吸附截屏 |
| `Alt+Shift+W` | 剪贴板图片一键贴图入库 |
| `Alt+Shift+F` | 跨应用窗口滚动截长图 |
| `Alt+Shift+B` | 显示 / 隐藏桌面悬浮球 |

---

## 存储与语言

- **纯本地项目目录**：每个项目保存为独立文件夹（`project.hmark.json` + `assets/` + `exports/`），无云端依赖，可直接用 Git 管理。
- **12 国语言**：默认美式英文（`English (US)`），顶部地球按钮支持中、繁、日、韩、德、法、西、葡、俄、意、阿实时零刷新切换（阿拉伯语支持 RTL 布局且画布坐标保持 LTR）。
