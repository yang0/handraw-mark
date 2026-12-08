[English (US)](README.md) · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja-JP.md) · [한국어](README.ko-KR.md) · [Deutsch](README.de-DE.md) · [Français](README.fr-FR.md) · [Español](README.es-ES.md) · [Português](README.pt-BR.md) · [Русский](README.ru-RU.md) · **Italiano** · [العربية](README.ar-SA.md)

# Handraw Mark

Un software di **gestione e annotazione degli screenshot progettato su misura per gli agenti IA**.

Raccogli schermate manualmente in vari modi tramite la barra flottante oppure lascia che sia l'IA a scattare le immagini, fai aggiungere le annotazioni all'IA e gestisci o consulta tutto in **modalità presentazione PPT** o su una **lavagna infinita**, mantenendo sempre il controllo per ritoccare ogni dettaglio.

![Gestione e annotazione screenshot pensata per agenti IA](docs/screenshots/it-IT/01-hero-focus.webp)

---

## Flusso di lavoro principale

### 1. Cattura e raccolta: barra flottante (4 modi) o cattura con IA

<img src="docs/screenshots/it-IT/05-orb-bar.webp" alt="Barra flottante desktop" width="320">

- **Barra flottante sul desktop (4 modi manuali per raccogliere immagini)**:
  - Aggancio automatico alle finestre o selezione libera dell'area (`Alt+Shift+A`)
  - Incollaggio rapido dagli appunti di immagini o file copiati (`Alt+Shift+W`)
  - Cattura lunga a scorrimento per browser e app desktop (`Alt+Shift+F`)
  - Trascinamento diretto di immagini web, file locali o immagini di chat sulla barra
- **Cattura con IA**: collega Claude Code, Cursor o Codex tramite `handraw-mark mcp` per far aprire all'agente la tua app o pagina web e catturare singole viste o sequenze passo passo.

### 2. Fai annotare gli screenshot all'IA subito dopo la cattura

Una volta acquisite le immagini, l'IA individua i controlli UI, evita di coprire i testi e disegna frecce a mano, numeri progressivi, evidenziatori e oscuramento di dati sensibili in tempo reale.

Ogni annotazione resta un vettore modificabile dentro PNG reversibili: sposta qualsiasi freccia quando vuoi o trascina di nuovo un vecchio PNG nell'app per aggiornarlo senza rifare gli screenshot.

### 3. Due modi per gestire e sfogliare gli screenshot

#### 1) Visualizzazione singola in modalità PPT

Sfoglia gli screenshot uno alla volta dalla barra laterale, riordina le diapositive trascinando oppure presenta l'intera sequenza in modalità presentazione PPT.

![Consultazione singola in modalità presentazione PPT](docs/screenshots/it-IT/04-ppt-present.webp)

#### 2) Gestione e panoramica sulla lavagna infinita

Disponi tutte le schermate su una lavagna infinita divise in sezioni, aggiungi note adesive e organizza immagini, spiegazioni, link e stati di revisione in tabelle ricche.

![Organizzazione di più schermate sulla lavagna infinita](docs/screenshots/it-IT/02-ai-board.webp)

![Tabella sulla lavagna per gestire schermate e note](docs/screenshots/it-IT/03-table-review.webp)

---

## Collega il tuo agente IA (MCP)

Aggiungi Handraw Mark a qualsiasi client compatibile MCP (Claude Code, Cursor, Codex o Windsurf):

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

Esempio di prompt:

> Apri la console locale, cattura in sequenza Configurazione, Strategia e Log, poi annota i pulsanti principali con frecce rosse, oscura la chiave API e organizza tutto sulla lavagna.

<details>
<summary>Mostra tutti i 15 strumenti MCP integrati</summary>

| Categoria | Strumenti | Funzione |
| :--- | :--- | :--- |
| Progetti | `list_projects` / `create_project` / `switch_project` / `get_project` | Creare, cambiare e leggere i progetti |
| Rilevamento | `discover_target` / `list_windows` | Rilevare app locali, finestre e URL |
| Cattura auto | `capture_and_annotate` / `capture_sequence` | Cattura singola o sequenza interattiva con annotazione automatica |
| Annotazione & Export | `annotate_item` / `crop_item` / `delete_item` / `export_project` | Aggiornare vettori sul posto, ritagliare ed esportare PNG |
| Lavagna & IA | `add_note` / `add_table` / `generate_image` | Aggiungere note, tabelle o immagini IA in tempo reale |

</details>

---

## Avvio rapido

- **Esecuzione diretta**: scarica `handraw-mark.exe` da [Releases](https://github.com/yang0/handraw-mark/releases) e fai doppio clic — funziona offline, ricorda finestra e modalità e segnala gli aggiornamenti GitHub con un'icona pulsante.
- **Compilazione da sorgenti** (Go 1.26+):

```bash
go build -o handraw-mark.exe ./cmd/handraw-mark
```

| Scorciatoia | Azione |
| :--- | :--- |
| `Alt+Shift+A` | Cattura area o finestra |
| `Alt+Shift+W` | Incolla immagine dagli appunti |
| `Alt+Shift+F` | Cattura lunga a scorrimento |
| `Alt+Shift+B` | Mostra / nascondi barra flottante |

---

## Archiviazione e Lingue

- **Cartelle locali trasparenti**: ogni progetto vive nella propria directory (`project.hmark.json` + `assets/` + `exports/`), pronto per Git senza vincoli cloud.
- **12 lingue**: inglese (USA) predefinito, cambio istantaneo senza ricaricamento verso italiano, cinese (semplificato/tradizionale), giapponese, coreano, tedesco, francese, spagnolo, portoghese, russo e arabo (UI RTL con canvas LTR).
