[English (US)](README.md) · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · **日本語** · [한국어](README.ko-KR.md) · [Deutsch](README.de-DE.md) · [Français](README.fr-FR.md) · [Español](README.es-ES.md) · [Português](README.pt-BR.md) · [Русский](README.ru-RU.md) · [Italiano](README.it-IT.md) · [العربية](README.ar-SA.md)

# Handraw Mark

**AI Agent のために作られたスクリーンショット管理・注釈ソフト**です。

フローティングバーで多彩な方法から手動取り込みするか AI に自動撮影を任せ、撮影後は AI に手書き注釈を付けさせ、**PPT 単票スライド表示** または **無限ボード** の 2 通りの方法で管理・閲覧できます（いつでも人の手で微調整可能）。

![AI Agent 向けスクリーンショット管理・手書き注釈ワークスペース](docs/screenshots/ja-JP/01-hero-focus.webp)

---

## 基本ワークフロー

### 1. 撮影・取り込み：フローティングバー（4 通りの方法）／ AI 自動撮影

<img src="docs/screenshots/ja-JP/05-orb-bar.webp" alt="デスクトップフローティングバー" width="320">

- **デスクトップフローティングバー（手動での 4 通りの取り込み方法）**：
  - ウィンドウ吸着・範囲指定キャプチャ（`Alt+Shift+A`）
  - クリップボード内の画像やコピー済みファイルをワンクリック取込（`Alt+Shift+W`）
  - ブラウザやチャットアプリなどのスクロール長尺キャプチャ・自動結合（`Alt+Shift+F`）
  - Web 画像・ローカルファイル・チャット画像をバー上へドラッグ＆ドロップして即登録
- **AI 自動撮影**：内蔵 `handraw-mark mcp` 経由で Claude Code・Cursor・Codex に指示するだけで、ローカルアプリや Web 画面を開いて単発または連続ステップ撮影を行います。

### 2. 撮影後に AI が自動で手書き注釈を付与

取り込んだスクリーンショットに対し、AI が UI 要素の位置を認識して文字を避けながら手書き風矢印・番号バッジ・ハイライト・機密モザイクを配置し、開いているボードへ即座に同期します。

すべての注釈はいつでもドラッグで微調整できるベクター情報として保存され、書き出した可逆 PNG をアプリに戻せば再撮影なしで再編集できます。

### 3. 2 通りのスクリーンショット管理・閲覧スタイル

#### 1）PPT モードによる単票閲覧・プレゼン

左側のスライド一覧から 1 枚ずつ切り替えて確認したりドラッグで順番を入れ替えたりでき、複数枚をそのまま PPT モードでスライドショー表示できます。

![PPT モードでの単票閲覧・スライドショー](docs/screenshots/ja-JP/04-ppt-present.webp)

#### 2）無限ボードによる俯瞰管理・閲覧

無限ボード上にスクリーンショットを並べてセクションで整理し、付箋メモやリッチテーブルを使って画面・説明文・関連リンク・確認ステータスを一元管理できます。

![無限ボードでの複数スクリーンショット管理](docs/screenshots/ja-JP/02-ai-board.webp)

![無限ボード上の表による手順・状態管理](docs/screenshots/ja-JP/03-table-review.webp)

---

## AI エージェント連携（MCP）

MCP 対応クライアント（Claude Code / Cursor / Codex / Windsurf）に以下を追加します：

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

プロンプト例：

> ローカルの管理画面を開き、設定・ロールアウト方式・ログの 3 画面を順に撮影してから、主要ボタンへ赤い手書き矢印を付け API キーをモザイク処理してボードへ同期してください。

<details>
<summary>内蔵 15 個の MCP ツール一覧を見る</summary>

| カテゴリ | ツール | 用途 |
| :--- | :--- | :--- |
| プロジェクト | `list_projects` / `create_project` / `switch_project` / `get_project` | プロジェクト作成・切替・状態取得 |
| ターゲット検出 | `discover_target` / `list_windows` | ローカルアプリ・ウィンドウ・URL の自動検出 |
| 自動撮影 | `capture_and_annotate` / `capture_sequence` | 単発撮影およびマルチステップ操作の連続撮影・自動注釈 |
| 注釈・書き出し | `annotate_item` / `crop_item` / `delete_item` / `export_project` | 既存画像の注釈更新・切り抜き・PNG 一括書き出し |
| ボード管理 | `add_note` / `add_table` / `generate_image` | 付箋メモ・表・AI 生成画像のリアルタイム追加 |

</details>

---

## クイックスタート

- **単体実行**：[Releases](https://github.com/yang0/handraw-mark/releases) から `handraw-mark.exe` をダウンロードしてダブルクリックするだけですぐ起動します。オフライン動作でウィンドウ配置を記憶し、GitHub の新版を検知すると呼吸アニメーション付きアイコンで通知します。
- **ソースからビルド**（Go 1.26 以上）：

```bash
go build -o handraw-mark.exe ./cmd/handraw-mark
```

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
