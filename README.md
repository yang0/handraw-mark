# 手绘图注 · handraw-mark

<p align="center">
  <img src="web/img/logo.svg" alt="手绘图注" width="96" height="96">
</p>

**手绘风智能截图标注 + Figma/FigJam 风格无限项目画布 + 桌面悬浮球 + 原生 AI MCP 接入**（Go 1.26 + Wails v3 单文件，内置 Windows 应用图标与离线手写体）。

## 核心特性

1. **桌面常驻悬浮球 & 全局快捷键**：
   - 左侧六点把手支持 Windows DWM 零延迟原生拖动，**右键弹出系统原生菜单可一键隐藏悬浮球**；
   - 支持悬停窗口吸附截屏（`Alt+Shift+A`）、按窗口截屏（`Alt+Shift+W`）、网页整页长截图（`Alt+Shift+F`）、显隐悬浮球（`Alt+Shift+B`）；
   - 将图片直接拖到悬浮球上即自动加入当前项目。
2. **项目管理中心 & 全链路原子自动保存**：
   - 每个项目独立目录（`project.hmark.json` + `assets/` + `exports/`），随时打开之前保存的任意项目文件夹或清单文件；
   - 所有改动原子自动保存，顶部实时显示「已自动保存」状态。
3. **画布多维创作（图片缩放裁剪 + Note 贴纸 + 富媒体彩色表格）**：
   - 画布中的图片支持右下角拖拽自由缩放，点击「裁剪」可精确截取区域并自动偏移已有标注（保留未裁剪原图可一键复原）；
   - 无限画布与单图精修双视图均支持 **Note 贴纸**（5 色纸张 + 楷体/手写体）；
   - 支持 **FigJam/Miro 风格画布表格**：单元格内可放图片（支持直接拖图入格）、多行文字、可点击外部链接，并用彩色类型标签与单元格底色区分内容类型。
4. **原生 AI 调用能力（MCP Server + 实时画布同步）**：
   - 内置标准 stdio MCP Server：`handraw-mark.exe mcp`（11 个结构化工具，覆盖项目管理、自动抓图标注、裁剪、加贴纸、加表格与调用本地 `gpt-image-2.6` 生图）；
   - 通过 `~/.handraw-mark/live.json` 与打开中的「手绘图注」窗口联动，AI 操作实时呈现在画布上。

## MCP 配置示例

```json
{
  "mcpServers": {
    "handraw-mark": {
      "command": "E:\\projectHome\\handraw-mark\\handraw-mark.exe",
      "args": ["mcp"]
    }
  }
}
```
