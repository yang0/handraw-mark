[English (US)](README.md) · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja-JP.md) · [한국어](README.ko-KR.md) · **Deutsch** · [Français](README.fr-FR.md) · [Español](README.es-ES.md) · [Português](README.pt-BR.md) · [Русский](README.ru-RU.md) · [Italiano](README.it-IT.md) · [العربية](README.ar-SA.md)

# Handraw Mark

Eine **Screenshot-Verwaltungs- und Annotationssoftware, maßgeschneidert für KI-Agenten**.

Sammeln Sie Bilder auf vielfältige Weise manuell über die schwebende Floating Bar oder lassen Sie eine KI Screenshots aufnehmen, beauftragen Sie die KI anschließend mit den Anmerkungen und verwalten Sie alles wahlweise in der **Einzelbild-PPT-Ansicht** oder auf einem **unendlichen Canvas**.

![Screenshot-Verwaltung und Hand-Annotation für KI-Agenten](docs/screenshots/de-DE/01-hero-focus.webp)

---

## Zentraler Workflow

### 1. Aufnehmen & Sammeln: Floating Bar (4 Wege) oder KI-Capture

<img src="docs/screenshots/de-DE/05-orb-bar.webp" alt="Desktop Floating Bar" width="320">

- **Desktop Floating Bar (4 manuelle Wege zur Bildaufnahme)**:
  - Fenster-Snap per Klick oder freie Bereichsauswahl (`Alt+Shift+A`)
  - Ein-Klick-Einfügen aus der Zwischenablage – Bilder oder kopierte Dateien (`Alt+Shift+W`)
  - App-übergreifende Scroll-Aufnahme mit automatischem Stitching (`Alt+Shift+F`)
  - Webbilder, lokale Dateien oder Chat-Bilder direkt auf die Leiste ziehen und ablegen
- **KI-Aufnahme**: Verbinden Sie Claude Code, Cursor oder Codex über `handraw-mark mcp` – der Agent öffnet Ihre App oder Webseite und nimmt Einzelschritte oder ganze Klickfolgen selbstständig auf.

### 2. Nach der Aufnahme automatisch von der KI beschriften lassen

Nach dem Capture erkennt die KI UI-Elemente, weicht Texten aus und setzt handgezeichnete Pfeile, Schrittnummern, Markierungen sowie API-Key-Verpixelungen – live synchronisiert ins Board.

Jede Markierung bleibt als editierbarer Vektor im reversiblen PNG erhalten: Sie können Pfeile jederzeit verschieben oder alte exportierte PNGs später ohne Neuaufnahme direkt weiterbearbeiten.

### 3. Zwei Wege zur Screenshot-Verwaltung und Ansicht

#### 1) Einzelbild-Ansicht im PPT-Modus

Blättern Sie links Bild für Bild durch alle Screenshots, sortieren Sie Folien per Drag-and-drop oder präsentieren Sie die Serie direkt im Vollbild-PPT-Modus.

![Einzelbild-Ansicht und Präsentation im PPT-Modus](docs/screenshots/de-DE/04-ppt-present.webp)

#### 2) Verwaltung und Überblick auf dem unendlichen Canvas

Ordnen Sie Screenshots nebeneinander in Bereichen, ergänzen Sie Haftnotizen und verwalten Sie Bilder, Erklärungen, Links und Status-Tags strukturiert in Canvas-Tabellen.

![Unendliches Board zur Organisation mehrerer Screenshots](docs/screenshots/de-DE/02-ai-board.webp)

![Canvas-Tabelle zur Verwaltung von Screenshots und Notizen](docs/screenshots/de-DE/03-table-review.webp)

---

## KI-Agenten anbinden (MCP)

Fügen Sie Handraw Mark in Ihrem MCP-Client (Claude Code, Cursor, Codex oder Windsurf) hinzu:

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

Beispiel-Prompt:

> Öffne das lokale Dashboard, nimm nacheinander die Ansichten Konfiguration, Strategie und Protokoll auf, beschrifte danach die Haupt-Buttons mit roten Pfeilen, verpixele den API-Key und ordne alles auf dem Board an.

<details>
<summary>Alle 15 integrierten MCP-Tools anzeigen</summary>

| Kategorie | Tools | Funktion |
| :--- | :--- | :--- |
| Projekte | `list_projects` / `create_project` / `switch_project` / `get_project` | Board-Projekte verwalten und auslesen |
| Erkennung | `discover_target` / `list_windows` | Lokale Desktop-Apps, Fenster und URLs erkennen |
| Aufnahme | `capture_and_annotate` / `capture_sequence` | Einzelaufnahme oder mehrstufige Klick-Sequenz mit Auto-Annotation |
| Annotation & Export | `annotate_item` / `crop_item` / `delete_item` / `export_project` | KI-Markierungen vor Ort anpassen, zuschneiden und als PNG exportieren |
| Canvas & KI | `add_note` / `add_table` / `generate_image` | Haftnotizen, Tabellen oder KI-Grafiken live aufs Board setzen |

</details>

---

## Schnellstart

- **Direkt starten**: Laden Sie `handraw-mark.exe` aus den [Releases](https://github.com/yang0/handraw-mark/releases) herunter und starten Sie per Doppelklick – 100 % offline, mit Fensterspeicher und pulsierendem GitHub-Update-Symbol.
- **Aus Quellcode kompilieren** (Go 1.26+):

```bash
go build -o handraw-mark.exe ./cmd/handraw-mark
```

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
