"""Render all 12 localized README files in the AI-Agent screenshot management & annotation flow."""
from pathlib import Path

from readme_texts_1 import READMES_PART1
from readme_texts_2 import READMES_PART2

ROOT = Path(__file__).resolve().parents[2]
ALL_READMES = {**READMES_PART1, **READMES_PART2}

LANG_NAV = [
    ("en-US", "English (US)", "README.md"),
    ("zh-CN", "简体中文", "README.zh-CN.md"),
    ("zh-TW", "繁體中文", "README.zh-TW.md"),
    ("ja-JP", "日本語", "README.ja-JP.md"),
    ("ko-KR", "한국어", "README.ko-KR.md"),
    ("de-DE", "Deutsch", "README.de-DE.md"),
    ("fr-FR", "Français", "README.fr-FR.md"),
    ("es-ES", "Español", "README.es-ES.md"),
    ("pt-BR", "Português", "README.pt-BR.md"),
    ("ru-RU", "Русский", "README.ru-RU.md"),
    ("it-IT", "Italiano", "README.it-IT.md"),
    ("ar-SA", "العربية", "README.ar-SA.md"),
]


def render_nav(cur_code: str) -> str:
    parts = []
    for code, label, href in LANG_NAV:
        if code == cur_code:
            parts.append(f"**{label}**")
        else:
            parts.append(f"[{label}]({href})")
    return " · ".join(parts)


def render_readme(code: str, data: dict) -> str:
    shot_dir = f"docs/screenshots/{code}"
    nav = render_nav(code)

    orb_bullets = "\n".join(f"  - {b}" for b in data["s1_orb_bullets"])
    gif_section = ""
    if "s1_gif_h" in data:
        gif_cases = "\n".join(f"- {c}" for c in data["s1_gif_cases"])
        gif_alt = data.get("alt_gif", data["s1_gif_h"])
        gif_section = (
            f"\n#### {data['s1_gif_h']}\n\n"
            f"{data['s1_gif_p']}\n\n"
            f"![{gif_alt}]({shot_dir}/06-gif-demo.gif)\n\n"
            f"**{data['s1_gif_cases_title']}**\n\n"
            f"{gif_cases}\n"
        )
    tools_rows = "\n".join(
        f"| {cat} | {tools} | {desc} |" for cat, tools, desc in data["mcp_tools"]
    )
    hk_rows = "\n".join(
        f"| {k} | {v} |" for k, v in data["hotkeys"]
    )

    body = f"""{nav}

# {data["title"]}

{data["lead_1"]}

{data["lead_2"]}

![{data["alt_hero"]}]({shot_dir}/01-hero-focus.webp)

---

## {data["h_flow"]}

### {data["s1_h"]}

<img src="{shot_dir}/05-orb-bar.webp" alt="{data["alt_orb"]}" width="320">

- {data["s1_orb_title"]}
{orb_bullets}
- {data["s1_ai"]}
{gif_section}
### {data["s2_h"]}

{data["s2_p1"]}

{data["s2_p2"]}

### {data["s3_h"]}

#### {data["s3_ppt_h"]}

{data["s3_ppt_p"]}

![{data["alt_ppt"]}]({shot_dir}/04-ppt-present.webp)

#### {data["s3_board_h"]}

{data["s3_board_p"]}

![{data["alt_board"]}]({shot_dir}/02-ai-board.webp)

![{data["alt_table"]}]({shot_dir}/03-table-review.webp)

---

## {data["h_mcp"]}

{data["mcp_intro"]}

```json
{{
  "mcpServers": {{
    "handraw-mark": {{
      "command": "C:\\\\path\\\\to\\\\handraw-mark.exe",
      "args": ["mcp"]
    }}
  }}
}}
```

{data["mcp_prompt_label"]}

> {data["mcp_prompt"]}

<details>
<summary>{data["mcp_details_summary"]}</summary>

| {data["mcp_th"][0]} | {data["mcp_th"][1]} | {data["mcp_th"][2]} |
| :--- | :--- | :--- |
{tools_rows}

</details>

---

## {data["h_start"]}

- {data["start_run"]}
- {data["start_build"]}

```bash
go build -o handraw-mark.exe ./cmd/handraw-mark
```

| {data["hk_th"][0]} | {data["hk_th"][1]} |
| :--- | :--- |
{hk_rows}

---

## {data["h_meta"]}

- {data["meta_storage"]}
- {data["meta_i18n"]}
"""
    return body


def main():
    for code, data in ALL_READMES.items():
        dst = ROOT / data["file"]
        dst.write_text(render_readme(code, data), encoding="utf-8")
        print(f"Wrote {data['file']}")


if __name__ == "__main__":
    main()
