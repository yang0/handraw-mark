# `.hmark.json` 场景格式参考

当需要精细控制每个箭头、文字、步骤徽章、荧光高亮或打码时，可生成 `.hmark.json` 后调用 `handraw-mark render --image raw.png --spec scene.hmark.json --out marked.png`。

```json
{
  "version": 1,
  "canvas": {
    "width": 1440,
    "height": 900,
    "devicePixelRatio": 2,
    "frame": "paper",
    "title": "手绘风生图工作台"
  },
  "theme": {
    "preset": "balsamiq-warm",
    "fontFamily": "marker",
    "defaultColor": "#C93B2B",
    "roughness": 1.5,
    "strokeWidth": 3.2
  },
  "annotations": [
    {
      "id": "ann-1",
      "type": "callout",
      "targetBox": { "x": 1310, "y": 14, "w": 88, "h": 34 },
      "highlight": "round-rect",
      "arrow": {
        "style": "curved",
        "from": { "x": 1190, "y": 132 },
        "to": { "x": 1345, "y": 55 },
        "control": { "x": 1290, "y": 120 },
        "head": "sketch-open"
      },
      "label": {
        "text": "点这里登录",
        "x": 1060,
        "y": 114,
        "fontSize": 25,
        "fontFamily": "marker",
        "style": "sticky-paper",
        "align": "center"
      },
      "color": "#C93B2B",
      "strokeWidth": 3.2,
      "roughness": 1.5,
      "seed": 4219
    }
  ]
}
```

## 支持的标注类型（`type`）

| `type` | 说明 | 关键字段 |
| --- | --- | --- |
| `callout` | 组合批注（目标框 + 手绘箭头 + 手写标签） | `targetBox`, `highlight` (`round-rect`/`ellipse`/`underline`/`none`), `arrow`, `label` |
| `arrow` | 独立手绘箭头 | `arrow` (`style`: `curved`/`straight`/`elbow`, `from`, `to`, `control`) |
| `text` | 独立手写文字/便签 | `label` (`text`, `x`, `y`, `fontSize`, `fontFamily`: `marker`/`kai`/`system`, `style`: `sticky-paper`/`halo`/`pill`/`plain`) |
| `rect` / `ellipse` | 手绘方框 / 手绘圆圈 | `rect` (`x`, `y`, `w`, `h`) |
| `badge` | 手绘步骤数字圆章 | `number`, `center` (`x`, `y`), `radius` |
| `highlight` | 荧光笔半透明高亮 | `rect`, `color` (推荐 `#F5C431`) |
| `redact` | 隐私打码 | `rect`, `redactStyle` (`mosaic`/`blur`/`ink-bar`) |
