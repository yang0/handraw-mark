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
  <strong>做软件使用教程，还要一张张手动截图、画箭头、写说明？</strong><br>
  <b>AI 时代，把抓图与界面标注交给 AI 自动完成——而你，保留随时审核与顺手微调的最终控制权。</b>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Version-v1.0.0-C93B2B?style=flat-square" alt="Version v1.0.0">
  <img src="https://img.shields.io/badge/Human--in--the--Loop-AI_自动标注_+_人工画布精修-7C3AED?style=flat-square" alt="Human in the loop">
  <img src="https://img.shields.io/badge/MCP_Server-15_个原生_AI_工具-2563EB?style=flat-square" alt="MCP Server">
  <img src="https://img.shields.io/badge/Languages-12_国语言含_RTL-1F7A4D?style=flat-square" alt="12 Languages">
</p>

<p align="center">
  <a href="#ai-干粗活你把最后一关3-步产出软件教程">🎯 核心工作流</a> ·
  <a href="#10-秒接入-ai-agent原生-mcp-实时联动画布">🤖 AI MCP 接入</a> ·
  <a href="#人工审核与精修同样顺手到极致">✨ 功能演示</a> ·
  <a href="#30-秒极速上手">🚀 快速上手</a>
</p>

<br>

<p align="center">
  <img src="docs/screenshots/zh-CN/01-hero-board.png" alt="手绘图注无限项目画布：软件教程分镜与评审总表" width="100%">
</p>

---

## AI 干粗活，你把最后一关：3 步产出软件教程

写一份清晰的软件操作教程、产品帮助文档或功能发布指南，最耗时的从来不是写字，而是**反复点界面 → 截图 → 框选按钮 → 画箭头写标注 → 产品一改版全部重做**。

而如果完全交给纯自动化脚本出图，往往又会遇到「箭头挡住关键文字」「说明不够口语」「想微调一个像素却得重跑整套提示词」的尴尬。

**手绘图注（Handraw Mark）** 专为 **AI 时代的软件教程创作** 而生——打通 **「AI 自动抓图标注（MCP） ↔ 人工无限画布审核精修（GUI）」** 实时闭环：

1. **🤖 第一步：让 AI 自动操作软件、连拍截图并打好手绘初稿**
   在 Claude Code / Cursor / Codex 中发一句话，AI 通过内置 MCP 工具自动打开网页或桌面窗口、按教程步骤连续点击截屏、精准读取按钮坐标、自动避让排版并画好手绘箭头与序号——**每生成一页，实时推送到你打开的桌面画布上**。
2. **👀 第二步：人在无限画布上全局审核，顺手微调不满意的细节**
   整套教程分镜平铺在同一张暖纸画布上，流程顺不顺一眼看穿。某个箭头位置想挪一点？某句批注想改得更地道？敏感 API Key 想补个马赛克？**直接双击拖动即可修改**，所有标注均为原生矢量，改完原子自动保存。
3. **🚀 第三步：一键批量导出高清教程图，或直接全屏当 PPT 讲**
   审核拍板后，一键批量导出带序号、带暖纸/浏览器装裱的高清 PNG（且**内嵌矢量源码，后续改版拖回来继续改**）；开评审会或录屏讲解时，按 `F5` 直接进入暗色全屏 PPT 放映模式，自带激光笔开讲。

| 对比维度 | 传统纯手动做教程 | 纯 AI 脚本 / 命令行出图 | 手绘图注（AI 自动 + 人工精修） |
| :--- | :--- | :--- | :--- |
| **多步抓图与标注** | 手动点一步截一张、逐个画箭头 | AI 批量生成，但容易遮挡错位 | **AI 自动连拍 + 坐标避让初稿，秒级上画布** |
| **审核与二次修改** | 改一个字就要重新截图重画 | 只能改提示词盲抽重跑 | **全矢量实时微调，所见即所得，保留 100% 掌控权** |
| **视觉质感** | 生硬红框，像 bug 报告 | 样式死板，缺乏阅读引导感 | **有机手绘墨线 + 纸片批注 + 暖纸/浏览器装裱** |
| **成稿复编辑性** | 导出即死图，改版全作废 | 依赖原始脚本环境 | **可逆 PNG（内嵌 `hmMk` 矢量块），拖回软件随时再改** |
| **多图统筹与演示** | 散落在文件夹，演示需另做 PPT | 只有一堆静态文件 | **FigJam 无限画布 + 富媒体表格 + `F5` 激光笔全屏放映** |

---

## 10 秒接入 AI Agent（原生 MCP 实时联动画布）

手绘图注内置标准 **stdio MCP Server**（`handraw-mark.exe mcp`），并通过本地热桥接自动发现你正在运行的桌面窗口。**AI 在终端里调工具，你在桌面画布里看着教程一步步长出来，随时可以接管微调。**

### 配置片段（Claude Code / Cursor / Codex / Windsurf / Antigravity 通用）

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

配置完成后，直接对你的 AI 助手说：

> *「帮我给这个产品做一套 3 步新手教程：打开工作台，依次连拍总览、发布流程和设置页，用红色手绘箭头标出关键按钮、打码 API Key，同步到我打开的手绘图注画布上，等我审核完再批量导出。」*

<details>
<summary><b>展开查看内置的 15 个 MCP 工具清单</b></summary>

| 分类 | 工具名 | 作用 |
| :--- | :--- | :--- |
| **项目管理** | `list_projects` / `create_project` / `switch_project` / `get_project` | 列出、新建、切换教程项目并读取完整画布结构 |
| **目标发现** | `discover_target` / `list_windows` | 自动发现本地桌面客户端、可见窗口与网页 URL |
| **自动抓图与连拍** | `capture_and_annotate` / `capture_sequence` | 单步抓图或单会话多步交互连拍（支持 click/fill/scroll/snap），自动读取 DOM 坐标避让标注 |
| **原地审核与导出** | `annotate_item` / `crop_item` / `delete_item` / `export_project` | 原地更新矢量标注、精准裁剪画板、批量高清导出编号 PNG |
| **画布统筹与生图** | `add_note` / `add_table` / `generate_image` | 向打开中的画布实时添加 Note 便签、富媒体评审表或 AI 生成配图 |

</details>

---

## 人工审核与精修，同样顺手到极致

不管是由 AI 先帮你做好 80% 初稿，还是你亲自从头制作教程，手绘图注都把视觉打磨体验做到了极简与顺手：

### 1. 有机手绘墨线标注 + 装裱外框 + 可逆 PNG

专为教程阅读体验设计的手绘引擎：每一条弯曲箭头、纸片批注、手撕胶带贴纸、序号徽章、荧光高亮与敏感信息马赛克都拥有自然的纸笔呼吸感。

- **微调零阻力**：拖动箭头中段绿点即可自由弯曲弧度；序号标完自动切回选择态；滚轮以光标为中心 `15%–500%` 丝滑缩放；
- **一键出版级装裱**：切换 **暖纸留白** 或 **手绘浏览器外框**，直接贴进公众号、飞书、Notion、GitHub 文档就很好看；
- **可逆 PNG**：导出的每张教程图都无损内嵌完整矢量工程，半年后软件 UI 改版或发现错别字，把 PNG 拖回手绘图注就能接着改。

<p align="center">
  <img src="docs/screenshots/zh-CN/02-focus-annotate.png" alt="单图手绘精修与装裱外框" width="100%">
</p>

---

### 2. 教程分镜秒变全屏 PPT：自带激光笔，直接演示

做完软件教程，刚好要在团队评审会、客户培训或录屏视频里讲一遍？无需再把图一张张贴进 PowerPoint。

- 左侧幻灯片导览栏**拖拽直接调整步骤顺序**，右键随时删除（支持撤销）；
- 按 **`F5`**（从第 1 步）或 **`Shift+F5`**（从当前页）瞬间进入暗色影院全屏放映；
- 内置 **`L` 激光笔模式**、**`G` 底部页面导览条**、**`B` 黑屏暂停**与底部进度条，发现问题按 `Esc` 立刻退回标注界面修改。

<p align="center">
  <img src="docs/screenshots/zh-CN/03-ppt-present.png" alt="一键全屏 PPT 放映与激光笔演示" width="100%">
</p>

---

### 3. FigJam 风格富媒体表格 + 便签 + AI 批量生图

写大型教程或竞品对比时，画布不仅能放截图，还能用 **组织区域框**、**手写便签贴纸** 和 **富媒体画布表格** 把所有资料结构化管起来：

- **图文并茂单元格**：表格里可直接拖入画布截图（点右上角随时取出回画布）、填写多行说明、附加可点击文档链接与彩色状态标签；
- **快速导入导出**：支持粘贴 Markdown / CSV / Excel 直接生成画布表格；
- **AI 批量配图**：配置兼容 OpenAI 的图像接口后，可在表格中指定提示词列，一键为整张表批量生成教程插图并自动填格。

<p align="center">
  <img src="docs/screenshots/zh-CN/04-table-notes.png" alt="富媒体画布表格与便签贴纸" width="100%">
</p>

---

### 4. 桌面常驻悬浮球：手动补图、贴图、滚屏长图同样顺手

人工补充截图时，轻量悬浮球常驻桌面边缘（支持 DWM 零延迟拖动、右键原生菜单隐藏），随用随收：

<p align="center">
  <img src="docs/screenshots/zh-CN/05-floating-orb.png" alt="桌面常驻悬浮球" width="380">
</p>

- **区域/窗口吸附截屏（`Alt+Shift+A`）**：鼠标悬停自动高亮吸附目标窗口，单击截取窗口或拖拽框选区域；
- **剪贴板贴图入库（`Alt+Shift+W`）**：把刚复制的图片或文件一键收入当前教程项目；
- **跨应用滚动截长图（`Alt+Shift+F`）**：支持浏览器、微信、任意桌面软件自动滚屏与智能无缝拼接；
- **拖图即入库**：直接将本地或聊天窗口里的图片拖到悬浮球上，即刻加入当前画布。

---

### 5. 12 国地道母语界面，服务全球产品文档团队

首次启动默认使用地道美式英文（`English (US)`），右上角地球菜单支持 **12 国语言一键零刷新切换**，主窗口、系统托盘、悬浮球与系统原生对话框全链路同步：

- **支持语言**：`English (US)` · `简体中文` · `繁體中文（台灣）` · `日本語` · `한국어` · `Deutsch` · `Français` · `Español` · `Português (Brasil)` · `Русский` · `Italiano` · `العربية`
- **阿拉伯语 RTL 专业适配**：导航栏、工具栏与状态栏自动镜像为从右到左排版，同时锁定画布与放映视口为 LTR 坐标系，确保箭头与坐标零错位。

<p align="center">
  <img src="docs/screenshots/zh-CN/05-languages.png" alt="12 国语言一键切换菜单" width="100%">
</p>

---

## 30 秒极速上手

### 方式一：绿色单文件直接运行（推荐）

单个离线可执行文件（Go 1.26 + Wails v3，内置离线手写体），无需安装、无需登录云端账号。双击 `handraw-mark.exe` 即可使用；软件自动记忆窗口大小、画布/单图模式与上次项目位置，下次启动无缝续接。

### 方式二：从源码编译（Go 1.26+）

```bash
# 构建 Windows 桌面版（自带嵌入图标、前端与离线手写字体）
go build -o handraw-mark.exe ./cmd/handraw-mark

# 仅构建无界面 CLI / Web / MCP 版本
go build -tags nogui -o handraw-mark-cli.exe ./cmd/handraw-mark
```

### 常用 CLI 命令

```bash
handraw-mark                           # 启动桌面工作台 + 悬浮球
handraw-mark orb                       # 仅常驻桌面悬浮球与系统托盘
handraw-mark web --port 8080           # 在浏览器中打开工作台
handraw-mark mcp                       # 启动标准 stdio MCP Server（供 AI Agent 调用）
handraw-mark inspect ./tutorial.png    # 检查 PNG 是否包含可逆手绘矢量源码
handraw-mark project export            # 将当前教程项目全部画面批量高清导出为 PNG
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
| **PPT 放映** | `F5` / `Shift+F5` | 从第 1 页 / 从当前页全屏放映 |
| **PPT 放映** | `←` `→` / `L` / `G` / `B` / `Esc` | 翻页 / 激光笔 / 页面条 / 黑屏 / 退出 |

---

## 透明本地存储，教程资产永远属于你

每个教程项目都是一个干净独立的本地目录，无任何云端锁定，随时可打包分享或直接纳入 Git 版本管理：

```text
Software Tutorial/
├── project.hmark.json   # 画布布局、标注矢量、Note 贴纸、富媒体表格与区域框
├── assets/              # 原始底图、裁剪备份与表格缩略图
└── exports/             # 批量导出的高清可逆 PNG（内嵌 hmMk 矢量块）
```

<p align="center">
  <sub>AI 负责效率，人来把控质感 · <b>Handraw Mark v1.0.0</b></sub>
</p>
