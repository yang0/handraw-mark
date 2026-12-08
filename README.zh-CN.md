<p align="center">
  <a href="README.md">English (US)</a> ·
  <b>简体中文</b> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja-JP.md">日本語</a> ·
  <a href="README.ko-KR.md">한국어</a> ·
  <a href="README.de-DE.md">Deutsch</a> ·
  <a href="README.fr-FR.md">Français</a> ·
  <a href="README.es-ES.md">Español</a> ·
  <a href="README.pt-BR.md">Português</a> ·
  <a href="README.ru-RU.md">Русский</a> ·
  <a href="README.it-IT.md">Italiano</a> ·
  <a href="README.ar-SA.md">العربية</a>
</p>

<p align="center">
  <img src="web/img/logo.svg" alt="手绘图注 Handraw Mark" width="92" height="92">
</p>

<h1 align="center">手绘图注 · Handraw Mark</h1>

<p align="center">
  <strong>别再让你的截图发完就变成废图。</strong><br>
  把 <b>手绘风截图标注</b>、<b>FigJam 无限项目画布</b>、<b>一键全屏 PPT 放映</b> 与 <b>AI Agent (MCP) 协同</b> 装进一个离线单文件。
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Version-v1.0.0-C93B2B?style=flat-square" alt="Version v1.0.0">
  <img src="https://img.shields.io/badge/Go_1.26_+_Wails_v3-单文件离线运行-2563EB?style=flat-square" alt="Go + Wails">
  <img src="https://img.shields.io/badge/Languages-12_国语言含_RTL-1F7A4D?style=flat-square" alt="12 Languages">
  <img src="https://img.shields.io/badge/MCP_Server-15_个原生_AI_工具-7C3AED?style=flat-square" alt="MCP Server">
</p>

<p align="center">
  <a href="#30-秒极速上手">🚀 30 秒上手</a> ·
  <a href="#核心能力全景演示">✨ 核心演示</a> ·
  <a href="#让-ai-agent-替你截图画箭头原生-mcp">🤖 AI MCP 接入</a> ·
  <a href="#快捷键速查表">⌨️ 快捷键</a>
</p>

<br>

<p align="center">
  <img src="docs/screenshots/zh-CN/01-hero-board.png" alt="手绘图注无限项目画布全景" width="100%">
</p>

---

## 为什么做完一次图，你就再也回不去传统截图工具？

传统截图工具只解决「截下来发出去」，然后你的桌面就堆满了 `微信图片_2026xxxx.png`——文字写错一个字只能重截，做教程还要把图一张张拖进 PPT 或 Figma 重新排版。

**手绘图注（Handraw Mark）** 把「截屏 → 整理 → 手绘标注 → 演示 → 复用」串成一条 10 秒闭环：

| 你以前的痛点 | 手绘图注的解法 |
| :--- | :--- |
| 导出的 PNG 箭头歪了、字写错了，只能重来 | **可逆 PNG 黑科技**：导出时自动把矢量标注无损写进 PNG，随时拖回软件继续改箭头、改文字 |
| 几十张教程图散落在桌面，毫无上下文 | **FigJam 级无限项目画布**：截图、区域框、便签贴纸、富媒体表格铺在同一张暖纸上，改动原子自动保存 |
| 讲方案前还得专门打开 PowerPoint 贴图排版 | **一键 `F5` 全屏放映**：左侧拖拽排序，直接进入暗色影院 PPT 模式，自带**激光笔**与**黑屏暂停** |
| 微信/网页长图拼图麻烦、贴图入库繁琐 | **桌面悬浮球**：悬停吸附截屏、**剪贴板一键贴图入库**、跨应用滚动截长图、拖图即收 |
| AI 只能吐大段纯文字教程，不会帮你出图 | **内置 15 个 MCP 工具**：Claude / Cursor / Codex 一句话自动抓图、画手绘箭头、建评审表并实时上画布 |
| 怕云端订阅、怕数据泄露、怕重型软件卡顿 | **单文件绿色运行**：100% 本地目录（`project.hmark.json`），支持离线手写体，可随时用 Git 管理 |

---

## 核心能力全景演示

### 1. 有机手绘墨线标注 + 装裱级成图 + 可逆 PNG

告别生硬冰冷的系统红框。手绘图注内置多段笔触拟合算法与离线手写字体，每一条弯曲箭头、纸片批注、手撕胶带贴纸、序号徽章、荧光高亮与敏感信息马赛克，都有自然的纸笔生命力。

- **所见即装裱**：一键套用 **暖纸留白** 或 **手绘浏览器外框**，发公众号、发 X、写文档无需再二次美化；
- **越用越顺手**：拖动箭头中段绿点自由弯曲弧度；标注序号点完自动回选择态；滚轮以光标为中心 `15%–500%` 丝滑缩放；
- **真正可逆**：导出的高清 PNG 内嵌无损 `hmMk` 矢量数据，半年后把图片拖回软件，依然可以修改每一个箭头和文字。

<p align="center">
  <img src="docs/screenshots/zh-CN/02-focus-annotate.png" alt="单图手绘精修与装裱外框" width="100%">
</p>

---

### 2. 截图秒变全屏 PPT：自带激光笔，直接开讲

开产品评审会、做技术分享、录操作演示？不需要再把截图一张张粘进 Keynote / PowerPoint。

- 左侧幻灯片导览栏**拖拽直接调整页序**，右键一键删除（支持撤销找回）；
- 按 **`F5`**（从首页）或 **`Shift+F5`**（从当前页）瞬间进入暗色影院全屏放映；
- 内置 **`L` 激光笔模式**、**`G` 底部页面导览条**、**`B` 黑屏暂停**与顶部进度条，讲完按 `Esc` 立刻回到编辑态继续改图。

<p align="center">
  <img src="docs/screenshots/zh-CN/03-ppt-present.png" alt="一键全屏 PPT 放映与激光笔演示" width="100%">
</p>

---

### 3. FigJam 风格富媒体画布表格 + 便签贴纸 + AI 批量生图

不只是画图，更是你的视觉资料统筹台。

- **单元格无所不能**：同一个表格里同时放**预览截图**（支持从画布直接把图拖进格子里，点右上角还能随时取出）、多行说明、可点击外部链接与彩色类型标签；
- **一键结构化导入**：支持直接粘贴或导入 Markdown / CSV / Excel，自动生成画布表格；
- **内置 AI 生图与表格批量出图**：接入兼容 OpenAI 的图像接口后，可在表格里选定提示词列，一键为整张表批量生成配图并自动填格。

<p align="center">
  <img src="docs/screenshots/zh-CN/04-table-notes.png" alt="富媒体画布表格与便签贴纸" width="100%">
</p>

---

### 4. 桌面常驻悬浮球：截屏、贴图、滚屏长图，一触即达

无需反复切换窗口，轻量悬浮药丸安静停靠在桌面边缘（支持 DWM 零延迟拖拽与右键原生菜单隐藏）：

<p align="center">
  <img src="docs/screenshots/zh-CN/05-floating-orb.png" alt="桌面常驻悬浮球" width="380">
</p>

- **剪刀图标（`Alt+Shift+A`）**：悬停自动吸附窗口、单击截窗口、拖拽框选区域；
- **剪贴板贴图（`Alt+Shift+W`）**：把刚用微信/系统复制的图片或文件一键存入当前项目；
- **滚动截长图（`Alt+Shift+F`）**：支持浏览器、微信、任意桌面窗口自动滚屏与智能无缝拼接；
- **拖图即入库**：直接把微信、浏览器或文件夹里的图片拖到悬浮球上，瞬间同步到当前画布。

---

### 5. 12 国地道母语界面，一键零刷新切换

面向全球团队与创作者打造。首次启动默认使用地道美式英文（`English (US)`），点击右上角地球按钮即可零刷新切换 **12 种语言**，主窗口、系统托盘、悬浮球与原生文件对话框全链路实时同步：

- **支持语言**：`English (US)` · `简体中文` · `繁體中文（台灣）` · `日本語` · `한국어` · `Deutsch` · `Français` · `Español` · `Português (Brasil)` · `Русский` · `Italiano` · `العربية`
- **阿拉伯语 RTL 专业适配**：界面导航、工具栏与状态栏自动镜像为从右到左排版，同时锁定画布与放映视口为 LTR 坐标系，确保手绘箭头与坐标零错位。

<p align="center">
  <img src="docs/screenshots/zh-CN/05-languages.png" alt="12 国语言一键切换菜单" width="100%">
</p>

---

## 让 AI Agent 替你截图画箭头（原生 MCP）

手绘图注内置标准 **stdio MCP Server**（`handraw-mark.exe mcp`），并通过本地实时桥接与你打开着的桌面窗口联动——**AI 调一次工具，你的画布实时长出一张带手绘箭头的教程图**。

### 10 秒接入 Claude Code / Cursor / Codex / Windsurf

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

配置完成后，你可以直接对 AI 说：
> *「打开我的本地前端页面，连拍登录、创建任务、导出结果 3 个步骤，用红色手绘箭头标出关键按钮，顺便在画布上建一张上线评审表。」*

<details>
<summary><b>展开查看内置的 15 个 MCP 工具清单</b></summary>

| 分类 | 工具名 | 作用 |
| :--- | :--- | :--- |
| **项目管理** | `list_projects` / `create_project` / `switch_project` / `get_project` | 列出、新建、切换项目并读取完整画布结构 |
| **目标发现** | `discover_target` / `list_windows` | 自动发现本地桌面应用、可见窗口与网页 URL |
| **自动抓图与连拍** | `capture_and_annotate` / `capture_sequence` | 单步抓图或单会话多步交互连拍（支持 click/fill/scroll/snap），自动按 DOM 坐标避让标注 |
| **原地精修与导出** | `annotate_item` / `crop_item` / `delete_item` / `export_project` | 原地更新矢量标注、裁剪画板、批量高清导出编号 PNG |
| **画布统筹与生图** | `add_note` / `add_table` / `generate_image` | 向打开中的画布实时添加 Note 便签、富媒体表格或 AI 生成配图 |

</details>

---

## 30 秒极速上手

### 方式一：直接运行绿色单文件（推荐）

无需安装运行时、无需登录账号，直接双击 `handraw-mark.exe` 即可打开工作台与桌面悬浮球；软件自动记忆上次窗口尺寸、画布/单图模式与最近项目目录，下次打开无缝续接。

### 方式二：从源码编译（Go 1.26+）

```bash
# 克隆仓库并构建 Windows 桌面版（自带嵌入图标、前端与离线手写字体）
go build -o handraw-mark.exe ./cmd/handraw-mark

# 仅构建无界面 CLI / Web / MCP 版本
go build -tags nogui -o handraw-mark-cli.exe ./cmd/handraw-mark
```

### 常用 CLI 命令

```bash
handraw-mark                           # 启动桌面工作台 + 悬浮球
handraw-mark orb                       # 仅启动桌面悬浮球与系统托盘（极低占用）
handraw-mark web --port 8080           # 在浏览器中打开工作台
handraw-mark mcp                       # 启动标准 stdio MCP Server
handraw-mark inspect ./demo.png        # 检查一张 PNG 是否包含可逆手绘矢量源码
handraw-mark project export            # 将当前项目全部画板批量高清导出为 PNG
```

---

## 快捷键速查表

| 场景 | 快捷键 | 功能 |
| :--- | :--- | :--- |
| **全局桌面** | `Alt+Shift+A` | 区域 / 窗口吸附截屏 |
| **全局桌面** | `Alt+Shift+W` | 剪贴板图片一键贴图入库 |
| **全局桌面** | `Alt+Shift+F` | 跨应用窗口滚动截长图 |
| **全局桌面** | `Alt+Shift+B` | 显示 / 隐藏桌面悬浮球 |
| **画布 & 单图** | `Space + 拖拽` / `中键拖拽` | 自由平移画布 |
| **画布 & 单图** | `Ctrl + 滚轮` / `0` | 缩放画布 / 适配全屏视野 |
| **PPT 放映** | `F5` / `Shift+F5` | 从首页 / 从当前页全屏放映 |
| **PPT 放映** | `←` `→` / `L` / `G` / `B` / `Esc` | 翻页 / 激光笔 / 页面条 / 黑屏 / 退出 |

---

## 本地透明存储，数据永远属于你

每个项目都是一个干净独立的文件夹，不绑架你的资产，随时可打包分享或纳入 Git 仓库：

```text
My Project/
├── project.hmark.json   # 画布布局、标注矢量、Note 贴纸、富媒体表格与区域框
├── assets/              # 原始底图、裁剪备份与表格缩略图
└── exports/             # 批量导出的高清可逆 PNG（内嵌 hmMk 矢量块）
```

<p align="center">
  <sub>用画笔的温度表达想法，用工程的速度交付结果 · <b>Handraw Mark v1.0.0</b></sub>
</p>
