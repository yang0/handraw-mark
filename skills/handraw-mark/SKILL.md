---
name: handraw-mark
description: 手绘图注（handraw-mark）智能截图标注与项目画布 Skill。当用户要求「截图并标注箭头/文字」「多步操作连拍教学截图」「截网页整页/窗口」「在画布中裁剪/缩放图片」「批量导出项目画板」「在项目画布添加 Note 贴纸或带图片/链接/彩色类型标签的表格」「用 AI 调用手绘图注」「启动手绘图注桌面悬浮球」时使用。支持 CLI 与标准 stdio MCP Server（handraw-mark mcp），并可实时同步到打开中的桌面画布。
---

# 手绘图注（handraw-mark）Agent Skill

**手绘图注**是单文件 Go + Wails v3 桌面工作台，原生支持 AI 通过 **CLI** 或 **标准 MCP Server（`handraw-mark mcp`）** 直接驱动，且所有操作通过 `~/.handraw-mark/live.json` **实时热同步**到用户已打开的桌面画布。

## 二进制位置

1. PATH 中的 `handraw-mark`（或 `handraw-mark.exe`）
2. 本地解压目录中的 `handraw-mark.exe`

---

## 方式一：MCP Server 接入（推荐，任何 MCP 客户端通用）

在 Claude Code / Antigravity / Cursor / Codex 配置中添加：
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
已暴露 **21 个标准 MCP 工具**：
- 项目与跨项目迁移：`list_projects`、`create_project`、`switch_project`、`get_project`、`transfer_cards`（跨项目或同项目批量复制/剪切截图、GIF、Note、表格卡片）、`delete_item`、`export_project`（一键批量高清导出项目全部画板）
- 发现、抓图与素材导入：`discover_target`、`list_windows`、`capture_and_annotate`（支持多步 `steps`、`box:`/`css:`、方向提示、打码与原地更新）、`capture_sequence`（单会话多步交互连拍整套教学分镜）、`add_media_file`（导入本地 PNG/JPG/WebP/GIF 到画布）、`add_blank_page`（新建空白手绘页）
- 标注与画布对象：`annotate_item`（原地更新已有画板标注，支持 GIF 分段 `startFrame`/`endFrame`）、`crop_item`、`add_note`、`add_table`、`generate_image`（对接 OpenAI 兼容图像生成接口）
- GIF 时间线剪辑与视频导出：`get_gif_info`（读取帧数/时长/裁剪/倍速与标注时间区间）、`edit_gif_timeline`（非破坏性裁剪起止帧、倍速与分段标注区间调整）、`export_media`（单卡高清导出带分段手绘标注的 **GIF 动图**、**H.264 MP4 视频**（优先 WebCodecs，自动回退 ffmpeg）或 **PNG 静图**）

---

## 方式二：CLI 快速命令

```powershell
# 1. 自动发现客户端/网页 -> 抓图（支持 --step 多步交互、--full-page 整页）-> 手绘标注 -> 热同步到画布
handraw-mark shoot --target "手绘风客户端" `
  --mark "redact:css:#btn-economy:blur" `
  --mark "四格治愈漫画:先选漫画模板 @bottom @blue @step=1" `
  --frame paper --project active --item-title "01 首页选择模板" --out marked.png

# 2. 单会话多步剧本连拍整套教学分镜（--script flow.json 或多个 --step click/fill/press/wait/scroll/snap）
handraw-mark shoot --script flow.json --out-dir ./slides --project active

# 3. 原地更新画布中已有画板的标注（不产生重复卡片），并重新导出 PNG
handraw-mark render --item-id item-xxx --project active --elements raw.elements.json `
  --mark "带入生图工作台:点这里进入工作台 @top" --out fixed.png

# 4. 批量导出当前项目全部画板（包含桌面端人工拖拽微调后的最新矢量标注）
handraw-mark project export --project active --out-dir ./slides

# 5. 向当前项目画布添加 Note 贴纸 / 富媒体表格 / AI 生图
handraw-mark note add --title "操作提示" --text "1. 先选模板\n2. 输入剧情" --color yellow
handraw-mark table add --title "分镜脚本表" --tint blue
handraw-mark ai-image --prompt "暖纸手绘风插画图标" --title "概念草图"

# 6. 管理项目（均自动热同步桌面端）/ 打开桌面端或仅悬浮球
handraw-mark project list | new "项目名" | use "项目名" | add a.png | delete-item <itemId> | export --out-dir ./slides
handraw-mark          # 打开主窗口 + 悬浮球
handraw-mark orb      # 仅常驻桌面悬浮球（右键隐藏，拖拽移动，拖图入库）
```

### `--mark` 扩展语法（CLI 与 MCP 通用）
- **类型前缀**（默认 `callout`）：`callout:`、`badge:`（数字圆标）、`rect:`、`ellipse:`、`highlight:`、`redact:`（隐私打码，支持 `:mosaic` / `:blur` / `:ink-bar`）
- **定位方式**：按钮文字关键词、`css:#selector`、`box:x,y,w,h`
- **修饰符**（写在标注文本后，空格分隔或紧贴末尾）：
  - 摆放方向：`@top`、`@bottom`、`@left`、`@right`、`@tl`、`@tr`、`@bl`、`@br`
  - 单条配色：`@red`、`@blue`、`@green`、`@orange`、`@purple`、`@ink` 或 `#RRGGBB`
  - 标签/框样式：`@sticky`、`@halo`、`@pill`、`@plain`、`@ellipse`、`@underline`、`@no-box`
  - 角标序号：`@step=1`（或 `@1`）

## 视觉自检规范
AI 生成或标注截图后，交付前须用 `read_file` 目视检查成品 PNG，确认箭头精准、手写字清晰无遮挡，并在回复中给出可点击路径与二次编辑命令 `handraw-mark open "<路径>"`。
