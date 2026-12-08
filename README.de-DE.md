[English (US)](README.md) · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja-JP.md) · [한국어](README.ko-KR.md) · **Deutsch** · [Français](README.fr-FR.md) · [Español](README.es-ES.md) · [Português](README.pt-BR.md) · [Русский](README.ru-RU.md) · [Italiano](README.it-IT.md) · [العربية](README.ar-SA.md)

# Handraw Mark

Ein Desktop-Werkzeug für **Software-Anleitungen und kommentierte UI-Screenshots**.

Lassen Sie KI-Agenten über das integrierte MCP automatisch Screenshots aufnehmen und handgezeichnete Hinweise entwerfen, alles live auf Ihr Board synchronisieren – und behalten Sie beim Prüfen, Feintuning und Export die volle Kontrolle.

![Einzelbild-Editor mit handgezeichneten Anmerkungen](docs/screenshots/de-DE/01-hero-focus.webp)

---

## Typische Einsatzszenarien

### 1. KI erstellt den Entwurf, Sie prüfen und korrigieren

Geben Sie in Claude Code, Cursor oder Codex eine kurze Anweisung ein. Über `handraw-mark mcp` öffnet die KI Ihre Anwendung, fotografiert jeden Schritt, setzt handgezeichnete Pfeile sowie Schrittnummern an die UI-Elemente und streamt alles live auf Ihr Board.

Auf dem endlosen Board sehen Sie den gesamten Ablauf, verschieben überlappende Pfeile per Drag-and-drop, passen Texte an, verpixeln sensible Keys und exportieren alle Folien durchnummeriert als PNG.

![3-Schritte-Tutorial auf dem unendlichen Board](docs/screenshots/de-DE/02-ai-board.webp)

### 2. Alte Doku-Bilder nach UI-Updates direkt nachbessern (Reversibles PNG)

Exportierte PNG-Dateien betten die komplette Vektor-Szene verlustfrei ein.

Ändert sich später die Oberfläche oder ein Hinweis, ziehen Sie einfach die alte PNG zurück in Handraw Mark und passen Pfeile sowie Beschriftungen direkt neu an.

### 3. Mehrteilige Guides strukturieren und direkt präsentieren

Verwalten Sie Screenshots, Erklärungen, Doku-Links und Freigabestatus in Board-Tabellen (inkl. Markdown/CSV-Import und KI-Batch-Bildgenerierung).

![Prüftabelle für Tutorial-Schritte](docs/screenshots/de-DE/03-table-review.webp)

Mehrere Screenshots lassen sich direkt im PPT-Präsentationsmodus vorführen.

![Vollbild-Präsentation mit Laserpointer](docs/screenshots/de-DE/04-ppt-present.webp)

---

## KI-Agenten anbinden (MCP)

Fügen Sie Handraw Mark in Ihrem MCP-Client (Claude Code, Cursor, Codex oder Windsurf) hinzu:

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

Beispiel-Prompt:

> Öffne das lokale Dashboard, erfasse nacheinander die Ansichten Konfiguration, Rollout-Strategie und Protokoll, markiere die Haupt-Buttons mit roten Hand-Pfeilen, verpixele den API-Key und synchronisiere alles auf mein Board.

<details>
<summary>Alle 15 integrierten MCP-Tools anzeigen</summary>

| Kategorie | Tools | Funktion |
| :--- | :--- | :--- |
| Projekte | `list_projects` / `create_project` / `switch_project` / `get_project` | Board-Projekte verwalten und auslesen |
| Erkennung | `discover_target` / `list_windows` | Lokale Desktop-Apps, Fenster und URLs erkennen |
| Aufnahme | `capture_and_annotate` / `capture_sequence` | Einzelaufnahme oder mehrstufige Klick-Sequenz mit Auto-Annotation |
| Pflege & Export | `annotate_item` / `crop_item` / `delete_item` / `export_project` | Vektoren aktualisieren, zuschneiden und als PNG-Serie exportieren |
| Board & KI | `add_note` / `add_table` / `generate_image` | Haftnotizen, Tabellen oder KI-Grafiken live aufs Board setzen |

</details>

---

## Schnellstart

- **Direkt starten**: `handraw-mark.exe` per Doppelklick öffnen – 100 % offline, merkt sich Fenstergröße, Ansichtsmodus und letztes Projekt.
- **Aus Quellcode kompilieren** (Go 1.26+):

```bash
go build -o handraw-mark.exe ./cmd/handraw-mark
```

- **Floating Bar & Hotkeys**: Bilder direkt auf die Leiste ziehen oder per Taste aufnehmen

<img src="docs/screenshots/de-DE/05-orb-bar.webp" alt="Desktop Floating Bar" width="320">

| Tastenkürzel | Aktion |
| :--- | :--- |
| `Alt+Shift+A` | Bereich oder Fenster-Snap aufnehmen |
| `Alt+Shift+W` | Zwischenablage-Bild ins Projekt einfügen |
| `Alt+Shift+F` | Scroll-Aufnahme ganzer Fenster |
| `Alt+Shift+B` | Floating Bar ein- / ausblenden |

---

## Speicherformat & Sprachen

- **Saubere lokale Ordner**: Jedes Projekt liegt in einem eigenen Verzeichnis (`project.hmark.json` + `assets/` + `exports/`) – ideal für Git, ohne Cloud-Zwang.
- **12 Sprachen**: Standardmäßig Englisch (US), per Klick ohne Neustart umschaltbar auf Deutsch, Chinesisch (Vereinfacht/Traditionell), Japanisch, Koreanisch, Französisch, Spanisch, Portugiesisch, Russisch, Italienisch und Arabisch (RTL-UI bei LTR-gesperrter Canvas).
