"""Localized demo content for generating clean, focused per-language README screenshots."""

DEMO_LOCALES = {
    "zh-CN": {
        "lang_code": "zh-CN",
        "project_name": "软件教程示例",
        "watermark": "示例软件截图 · 标注演示",
        "section_title": "新手入门教程 · 3 步分镜（AI 自动初稿）",
        "slides": [
            {
                "title": "01 配置参数并一键发布",
                "browser_title": "示例软件截图 · demo.example.com / 工作流发布台",
                "callout": "第 1 步：点这里一键发布",
                "mock": {
                    "brand": "CloudFlow",
                    "nav": ["工作台", "发布流程", "版本历史", "团队成员", "API 凭证"],
                    "heading": "工作流发布控制台",
                    "sub": "确认发布环境与凭证后，点击右上角按钮启动部署",
                    "cta": "一键发布",
                    "secondary": "预览配置",
                    "kpis": [
                        ("本周发布", "128 次", "+18%"),
                        ("平均耗时", "14 秒", "正常"),
                        ("在线节点", "12 / 12", "健康"),
                    ],
                    "chart_title": "近 7 日部署成功率（%）",
                    "api_label": "生产环境 API Key（发布截图前请打码）",
                    "api_val": "sk-live-88a9-f4c2-91e7-44b0-demo",
                    "status_badge": "运行正常",
                },
            },
            {
                "title": "02 选择发布模式与环境",
                "browser_title": "示例软件截图 · demo.example.com / 环境选择",
                "callout": "第 2 步：勾选灰度发布",
                "mock": {
                    "brand": "CloudFlow",
                    "heading": "选择发布策略",
                    "sub": "首次上线建议先开启 10% 灰度流量，确认无误后再全量放开",
                    "cards": [
                        ("灰度发布（10% 流量）", "先向内部测试账号开放，5 分钟无报错再切全量", "推荐"),
                        ("标准全量发布", "直接替换全部线上节点，适合常规文案与样式更新", "常规"),
                        ("定时发布", "指定低峰期自动切换版本，支持失败自动回滚", "计划任务"),
                    ],
                },
            },
            {
                "title": "03 查看执行日志与结果",
                "browser_title": "示例软件截图 · demo.example.com / 发布日志",
                "callout": "第 3 步：确认 3 项检查全部通过",
                "mock": {
                    "brand": "CloudFlow · 发布日志",
                    "prompt": "任务 #2048 已触发 · 目标环境：Production (ap-east-1)",
                    "steps": [
                        ("01 · 构建镜像", "依赖校验与静态资源打包完成（耗时 4.2s）"),
                        ("02 · 健康检查", "12 个边缘节点全部返回 HTTP 200"),
                        ("03 · 流量切换", "线上入口已切换至 v2.4.0，旧版本保留可回滚"),
                    ],
                    "done": "发布成功：当前线上版本 v2.4.0",
                },
            },
        ],
        "table": {
            "title": "新手教程步骤审核表",
            "columns": ["步骤", "界面截图", "操作说明", "审核状态"],
            "rows": [
                {
                    "name": "01 配置参数与发布",
                    "thumb_note": "发布台主界面",
                    "desc": "标出「一键发布」按钮与指标区，对底部 API Key 做马赛克打码",
                    "tag": ("已审核", "green"),
                    "status_note": "可直接导出",
                    "link": ("帮助文档 §1", "https://github.com"),
                    "bg": "none",
                },
                {
                    "name": "02 选择发布策略",
                    "thumb_note": "策略选择页",
                    "desc": "框选推荐的灰度发布卡片，提醒首次上线不要直接全量",
                    "tag": ("待微调箭头", "orange"),
                    "status_note": "箭头略靠右",
                    "link": ("帮助文档 §2", "https://github.com"),
                    "bg": "yellow",
                },
                {
                    "name": "03 核对发布日志",
                    "thumb_note": "执行日志页",
                    "desc": "标出 3 项自动检查通过的状态栏，确认版本号已更新",
                    "tag": ("已审核", "green"),
                    "status_note": "可直接导出",
                    "link": ("帮助文档 §3", "https://github.com"),
                    "bg": "green",
                },
            ],
        },
    }
}
