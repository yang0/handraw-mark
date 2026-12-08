[English (US)](README.md) · **简体中文** · [繁體中文](README.zh-TW.md) · [日本語](README.ja-JP.md) · [한국어](README.ko-KR.md) · [Deutsch](README.de-DE.md) · [Français](README.fr-FR.md) · [Español](README.es-ES.md) · [Português](README.pt-BR.md) · [Русский](README.ru-RU.md) · [Italiano](README.it-IT.md) · [العربية](README.ar-SA.md)

# 手绘图注（Handraw Mark）

用于制作**软件使用教程和界面说明图**的桌面工具。

你可以让 AI 通过内置 MCP 自动完成抓图与手绘标注初稿，实时推送到画布，再由人工审核、拖动微调和批量导出；也可以全程手动截屏、标注和演示。

![单图手绘标注与微调界面](docs/screenshots/zh-CN/01-hero-focus.png)

---

## 典型使用场景

### 1. AI 生成软件教程初稿，人来审核微调

在 Claude Code、Cursor 或 Codex 中发一句话，AI 调用 `handraw-mark mcp` 自动打开目标界面、连拍多步操作、按控件位置画好手绘箭头与序号，并实时同步到你打开的画布。

你在画布上通览全部步骤，拖动调整挡住文字的箭头、修改批注、补充敏感信息打码，确认无误后一键批量导出编号 PNG。

![3 步软件教程分镜画布](docs/screenshots/zh-CN/02-ai-board.png)

### 2. 软件改版后直接翻修旧教程图（可逆 PNG）

导出的高清 PNG 会无损内嵌完整矢量标注数据。

后续软件界面改版或需要修改箭头与文字时，把旧 PNG 拖回手绘图注，所有标注都能继续拖动和编辑，不用重新截图重画。

### 3. 多图教程整理与会议直接演示

在无限画布上用表格统一管理每一步的界面截图、文字说明、文档链接和审核状态（支持导入 Markdown/CSV，也支持按列调用 AI 批量生图）。

![教程步骤审核表格](docs/screenshots/zh-CN/03-table-review.png)

左侧拖拽调好页序后，按 `F5` 直接进入全屏暗色演示模式，支持激光笔（`L`）和黑屏暂停（`B`），不用再把截图粘贴到 PPT 里。

![全屏演示与激光笔模式](docs/screenshots/zh-CN/04-ppt-present.png)

---

## 接入 AI Agent（MCP）

在支持 MCP 的客户端（Claude Code / Cursor / Codex / Windsurf）中添加配置：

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

示例指令：

> 打开本地工作台，按步骤连拍配置、选择发布策略、查看日志 3 个页面，用红色箭头标出关键按钮并打码 API Key，同步到画布等我审核。

<details>
<summary>查看内置的 15 个 MCP 工具</summary>

| 分类 | 工具 | 说明 |
| :--- | :--- | :--- |
| 项目管理 | `list_projects` / `create_project` / `switch_project` / `get_project` | 管理并读取项目画布 |
| 目标发现 | `discover_target` / `list_windows` | 发现本地应用、窗口与网页 |
| 自动抓图 | `capture_and_annotate` / `capture_sequence` | 单步抓图或单会话多步交互连拍并自动标注 |
| 审核导出 | `annotate_item` / `crop_item` / `delete_item` / `export_project` | 原地修改标注、裁剪并批量导出 PNG |
| 画布协同 | `add_note` / `add_table` / `generate_image` | 向画布添加便签、表格或 AI 生成配图 |

</details>

---

## 快速上手

- **直接运行**：双击单文件 `handraw-mark.exe` 即可使用，离线运行，自动记忆窗口大小、上次模式与项目目录。
- **源码编译**（Go 1.26+）：

```bash
go build -o handraw-mark.exe ./cmd/handraw-mark
```

- **桌面悬浮球与全局快捷键**：支持拖图入库和单键调用

<img src="docs/screenshots/zh-CN/05-orb-bar.png" alt="桌面悬浮球" width="320">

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
