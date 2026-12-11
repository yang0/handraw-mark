[English (US)](README.md) · **简体中文** · [繁體中文](README.zh-TW.md) · [日本語](README.ja-JP.md) · [한국어](README.ko-KR.md) · [Deutsch](README.de-DE.md) · [Français](README.fr-FR.md) · [Español](README.es-ES.md) · [Português](README.pt-BR.md) · [Русский](README.ru-RU.md) · [Italiano](README.it-IT.md) · [العربية](README.ar-SA.md)

# 手绘图注（Handraw Mark）

专为 **AI Agent** 量身定制的截图、GIF 录屏与标注管理软件。

可以通过桌面悬浮球用多种方式手动收图或录制 GIF，也可以让 AI 自动截图，截完图后交给 AI 自动标注，再通过 **PPT 单图浏览模式** 或 **无限画布** 管理与浏览全部素材——人工随时保留微调控制权。

![手绘图注 AI 截图管理与标注工作台](docs/screenshots/zh-CN/01-hero-focus.webp)

---

## 核心工作流

### 1. 截屏、录 GIF 与收图：桌面悬浮球多种收纳 / AI 自动截图

<img src="docs/screenshots/zh-CN/05-orb-bar.webp" alt="桌面悬浮球" width="320">

- **桌面悬浮球（支持 5 种手动采集与收图方式）**：
  - 悬停自动吸附窗口、单击截窗口或拖拽框选截屏（`Alt+Shift+A`）
  - 跨应用（浏览器 / 微信 / 任意桌面窗口）滚动截长图并自动拼接（`Alt+Shift+F`）
  - 一键**录制区域 GIF 动图**（带鼠标指针录制、结束自动收录进当前项目，Windows）
  - 通过快捷键（`Alt+Shift+W`）或右键菜单将剪贴板里的图片或文件贴图入库
  - 直接把网页图片、本地文件或聊天图片拖到悬浮球上即自动收录
- **AI 自动截图**：通过内置 `handraw-mark mcp` 接入 Claude Code、Cursor 或 Codex，让 AI 自动打开本地应用或网页，按步骤单张抓拍或连续截屏。

#### GIF 区域录屏、直接标注与动图导出（Windows）

点击悬浮球上的 **GIF** 图标（或右键悬浮球 / 系统托盘菜单选择「录制 GIF」），拖拽框选任意屏幕区域即可开录：红线录制框自动避开采集不入画、完整保留鼠标光标轨迹，以 10 帧/秒最长录制 30 秒。点击停止后，动图不仅自动保存到项目 `exports/` 目录，还会静默收录进当前项目并在悬浮球上轻提示「✓ GIF 已收录」（不打断当前窗口）。GIF 在无限画布、单图编辑器和 PPT 模式中均可实时播放，可随时暂停并在动图上叠加手绘箭头、步骤序号、高亮、马赛克或表情贴纸，最终一键**合成导出带标注的动态 GIF**。

![使用手绘图注录制、叠加手绘标注与马赛克并合成导出的动态 GIF 演示](docs/screenshots/zh-CN/06-gif-demo.gif)

**典型使用案例：**

- **提 Bug / PR 代码评审**：用 5～8 秒录下界面错位或点击无响应的复现过程（带鼠标点击路径），在单图模式里加上红色手绘箭头和说明文字，导出带标注的 GIF 直接拖进 GitHub Issue、飞书或企业微信，开发一眼看懂。
- **操作教程 / 产品文档配图**：录制一段拖拽排序或菜单联动操作，直接给动图叠加 `1` `2` `3` 步骤序号与高亮框，导出轻量循环 GIF 插入公众号文章、Markdown 或 Notion，无需转视频也不用外链播放器。
- **交互动效对比 / AI 效果展示**：把多段录制的 GIF 与静态截图一起平铺在无限画布或对比表格里，并排审阅改版前后的微交互或 AI Agent 执行效果，汇报时还能直接按 F5 进 PPT 全屏轮播。

### 2. 截完图后让 AI 自动标注

截图进入项目后，AI 可自动识别界面控件位置、避让文字并画好手绘弯曲箭头、步骤序号、荧光高亮和敏感信息马赛克，实时同步到桌面窗口。

所有标注均为可随时拖动微调的矢量元素（同样支持叠加在动态 GIF 之上）；导出的高清 PNG 无损内嵌矢量源码，拖回软件就能继续修改，不用重新截图。

### 3. 两种素材管理与浏览方式

#### 1）PPT 模式单图浏览

可在左侧幻灯片栏逐张切换查看静态截图与动态 GIF、拖拽调整页序，支持多图用 PPT 模式轮播展示。

![PPT 模式单图浏览与轮播展示](docs/screenshots/zh-CN/04-ppt-present.webp)

#### 2）无限画布管理与浏览

将多张截图与循环播放的 GIF 平铺在同一张无限画布上统筹，配合区域框分组、便签贴纸和富媒体表格统一管理画面、操作说明、文档链接与审核状态。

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

- **直接运行**：前往 [Releases](https://github.com/yang0/handraw-mark/releases) 下载 Windows 单文件 `handraw-mark.exe` 或 macOS 包 `handraw-mark-darwin-arm64.zip`（支持 Apple Silicon M1–M6）/ `amd64.zip`，开箱离线运行，自动记忆窗口状态，并支持从 GitHub 呼吸灯图标一键检测更新。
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
