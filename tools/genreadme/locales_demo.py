"""Localized demo content for generating per-language Handraw Mark README screenshots."""

DEMO_LOCALES = {
    "zh-CN": {
        "lang_code": "zh-CN",
        "project_name": "AI 产品发布演示",
        "section_title": "核心教学分镜 · 3 步成稿",
        "slides": [
            {
                "title": "01 工作台总览与一键发布",
                "browser_title": "studio.handraw.app / 自动化工作台",
                "callout": "点这里一键发布，\n自动同步到项目画布！",
                "note_title": "手绘小贴士",
                "note_text": "所有标注均可二次编辑\n导出 PNG 自带矢量源码",
                "text_tag": "敏感 Key 自动马赛克",
                "mock": {
                    "brand": "NovaFlow Studio",
                    "nav": ["工作台总览", "智能工作流", "素材资产库", "团队评审", "API 凭证"],
                    "heading": "自动化发布控制台",
                    "sub": "实时监控截图、标注与多端分发进度",
                    "cta": "一键发布工作流",
                    "secondary": "预览幻灯片",
                    "kpis": [
                        ("本周出图量", "1,284", "+38%"),
                        ("平均耗时", "12 秒", "-74%"),
                        ("团队复编辑率", "94.6%", "可逆 PNG"),
                    ],
                    "chart_title": "近 7 日教程与演示产出趋势",
                    "api_label": "生产环境 API Key",
                    "api_val": "sk-live-88a9-f4c2-91e7-44b0-handraw",
                    "status_badge": "实时同步中",
                },
            },
            {
                "title": "02 团队评审与多版本对比",
                "browser_title": "studio.handraw.app / 版本评审",
                "callout": "拖拽即可重新排序，\n按 F5 直接全屏当 PPT 讲！",
                "mock": {
                    "brand": "NovaFlow Studio",
                    "heading": "v2.0 改版视觉对比",
                    "sub": "把竞品截图、评审意见和上线计划放到同一张画布",
                    "cards": [
                        ("方案 A · 暖纸手绘风", "手绘墨线 + 纸框装裱，公众号与教程点击率提升 2.1x", "推荐方案"),
                        ("方案 B · 极简卡片流", "高信息密度排版，适合产品文档与 Changelog", "备选方案"),
                        ("方案 C · 暗色放映模式", "自带激光笔与进度条，评审会直接演示无需做 PPT", "演示专用"),
                    ],
                },
            },
            {
                "title": "03 AI Agent (MCP) 联动实况",
                "browser_title": "Claude / Cursor + Handraw Mark MCP",
                "callout": "一句话让 AI 自动抓图、\n加箭头并实时上画布！",
                "mock": {
                    "brand": "AI Agent MCP 协同",
                    "prompt": "帮我打开登录页和控制台，按步骤连拍 3 张教程图，标出核心按钮并整理成评审表格。",
                    "steps": [
                        ("capture_sequence", "已自动连拍 3 张高清界面并定位 DOM 坐标"),
                        ("annotate_item", "已注入 6 条手绘箭头与序号徽章，零重叠避让"),
                        ("add_table", "已生成《上线评审表》并实时热同步至桌面画布"),
                    ],
                    "done": "全部完成！已在手绘图注窗口实时呈现，可随时微调或导出。",
                },
            },
        ],
        "board_note": {
            "title": "为什么换手绘图注？",
            "text": "① 截图不再是一次性死图\n   导出的 PNG 拖回来还能改箭头\n② 10 秒把截图变成手绘 PPT\n   按 F5 自带激光笔直接开讲\n③ 悬浮球贴图 + 滚动截长图\n   微信/网页滚屏拼接一键入库",
        },
        "table": {
            "title": "核心功能评审与素材总表",
            "columns": ["功能模块", "演示缩略图", "亮点说明", "当前状态"],
            "rows": [
                {
                    "name": "无限画布 + 便签表格",
                    "thumb_note": "画布全景预览",
                    "desc": "把截图、贴纸、链接、富媒体表格铺在同一张画布上统筹",
                    "tag": ("主推卖点", "red"),
                    "status_note": "支持自由缩放与分组",
                    "link": ("项目画布指南", "https://github.com"),
                    "bg": "none",
                },
                {
                    "name": "一键全屏 PPT 放映",
                    "thumb_note": "暗色影院演示",
                    "desc": "左侧拖拽排序，F5 直接暗色全屏放映 + 激光笔 + 黑屏暂停",
                    "tag": ("效率神器", "green"),
                    "status_note": "F5 / Shift+F5 瞬启",
                    "link": ("快捷键清单", "https://github.com"),
                    "bg": "green",
                },
                {
                    "name": "AI MCP 实时协同",
                    "thumb_note": "15 个内置工具",
                    "desc": "Claude / Cursor 直接驱动抓图、加箭头、建表格并热同步画布",
                    "tag": ("AI 原生", "purple"),
                    "status_note": "stdio 标准协议",
                    "link": ("MCP 接入文档", "https://github.com"),
                    "bg": "purple",
                },
            ],
        },
        "orb_caption": "桌面悬浮球：拖图入库 · 剪贴板贴图 · 窗口吸附截屏 · 滚动截长图",
    }
}
