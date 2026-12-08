[English (US)](README.md) · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · **日本語** · [한국어](README.ko-KR.md) · [Deutsch](README.de-DE.md) · [Français](README.fr-FR.md) · [Español](README.es-ES.md) · [Português](README.pt-BR.md) · [Русский](README.ru-RU.md) · [Italiano](README.it-IT.md) · [العربية](README.ar-SA.md)

# Handraw Mark（手書き注釈スタジオ）

**ソフトウェア操作マニュアルや画面解説図**を作成するためのデスクトップツールです。

内蔵 MCP 経由で AI エージェントに画面撮影と手書き風注釈の下書きを任せ、無限ボードへリアルタイム同期したうえで人間が確認・微調整・一括書き出しできます。もちろん手動での撮影・注釈・プレゼンにも対応します。

![単一画面の手書き注釈・微調整エディタ](docs/screenshots/ja-JP/01-hero-focus.webp)

---

## 主な活用シーン

### 1. AI が手順書の下書きを作成し、人間が仕上げる

Claude Code / Cursor / Codex から指示を出すだけで、`handraw-mark mcp` が対象画面を開き、操作ステップごとに連続撮影して UI 要素に合わせた手書き矢印と番号バッジをボードへリアルタイム配置します。

ボード上で全体構成を確認しながら、文字に被った矢印を動かしたり、注釈文やモザイクを微調整して連番 PNG を一括書き出しできます。

![3 ステップの操作マニュアル構成ボード](docs/screenshots/ja-JP/02-ai-board.webp)

### 2. UI 変更時も古い解説画像をそのまま修正（可逆 PNG）

書き出した PNG にはベクター注釈データがロスレスで埋め込まれます。

後日アプリの画面や文言が変わっても、その PNG をアプリへドラッグ＆ドロップし直すだけで矢印やテキストを再編集できます。

### 3. 複数画面の整理とそのままプレゼン発表

無限ボード上のリッチテーブルで各ステップの画面・解説・ドキュメントリンク・レビュー状態をまとめて管理できます（Markdown/CSV 取り込みや AI 一括画像生成にも対応）。

![マニュアル手順レビューテーブル](docs/screenshots/ja-JP/03-table-review.webp)

複数画面を PPT スライドショー形式で切り替えながら提示できます。

![全画面スライドショーとレーザーポインター](docs/screenshots/ja-JP/04-ppt-present.webp)

---

## AI エージェント連携（MCP）

MCP 対応クライアント（Claude Code / Cursor / Codex / Windsurf）に以下を追加します：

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

プロンプト例：

> ローカルの開発画面を開き、設定確認・配信方式選択・実行ログの 3 ステップを連続撮影して、主要ボタンを赤い手書き矢印で指し、API キーをモザイク処理してボードへ同期してください。

<details>
<summary>内蔵 15 個の MCP ツール一覧を見る</summary>

| カテゴリ | ツール | 用途 |
| :--- | :--- | :--- |
| プロジェクト | `list_projects` / `create_project` / `switch_project` / `get_project` | プロジェクト作成・切替・状態取得 |
| ターゲット検出 | `discover_target` / `list_windows` | ローカルアプリ・ウィンドウ・URL の自動検出 |
| 自動撮影 | `capture_and_annotate` / `capture_sequence` | 単発撮影およびマルチステップ操作の連続撮影・自動注釈 |
| 編集・書き出し | `annotate_item` / `crop_item` / `delete_item` / `export_project` | 既存画像の注釈更新・切り抜き・PNG 一括書き出し |
| ボード連携 | `add_note` / `add_table` / `generate_image` | 付箋メモ・表・AI 生成画像のリアルタイム追加 |

</details>

---

## クイックスタート

- **単体実行**：`handraw-mark.exe` をダブルクリックするだけですぐ起動します。完全オフラインで動作し、ウィンドウ位置・表示モード・直前のプロジェクトを自動記憶します。
- **ソースからビルド**（Go 1.26 以上）：

```bash
go build -o handraw-mark.exe ./cmd/handraw-mark
```

- **フローティングバー＆ショートカット**：画像ドロップで即取り込み、1 キーで撮影

<img src="docs/screenshots/ja-JP/05-orb-bar.webp" alt="デスクトップフローティングバー" width="320">

| ショートカット | 機能 |
| :--- | :--- |
| `Alt+Shift+A` | 範囲選択 / ウィンドウ吸着キャプチャ |
| `Alt+Shift+W` | クリップボード画像をプロジェクトへ貼り付け |
| `Alt+Shift+F` | スクロール長尺キャプチャ |
| `Alt+Shift+B` | フローティングバーの表示 / 非表示 |

---

## データ保存と対応言語

- **純ローカル保存**：プロジェクトごとに独立フォルダ（`project.hmark.json` + `assets/` + `exports/`）で管理され、Git での履歴管理も容易です。
- **12 言語対応**：初期言語は英語（`English (US)`）。右上の言語ボタンからリロードなしで日本語・中国語（簡体/繁体）・韓国語・欧州主要言語・アラビア語（RTL UI + LTR 固定キャンバス）へ即座に切り替えられます。
