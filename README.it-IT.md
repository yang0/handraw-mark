[English (US)](README.md) · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja-JP.md) · [한국어](README.ko-KR.md) · [Deutsch](README.de-DE.md) · [Français](README.fr-FR.md) · [Español](README.es-ES.md) · [Português](README.pt-BR.md) · [Русский](README.ru-RU.md) · **Italiano** · [العربية](README.ar-SA.md)

# Handraw Mark

Uno strumento desktop per creare **tutorial software e guide visive annotate**.

Affida al tuo agente IA tramite MCP la cattura degli schermi e la bozza delle annotazioni a mano libera in tempo reale sulla lavagna, mantenendo il controllo per rivedere, rifinire ed esportare tutto in blocco — oppure gestisci tutto manualmente.

![Editor a schermata singola con annotazioni a mano](docs/screenshots/it-IT/01-hero-focus.webp)

---

## Casi d'uso principali

### 1. L'IA prepara la bozza del tutorial, tu rivedi e rifinisci

Invia un prompt in Claude Code, Cursor o Codex. Con `handraw-mark mcp`, l'IA apre l'app o la pagina, cattura ogni passaggio, posiziona frecce e numeri sui pulsanti e aggiorna la tua lavagna in diretta.

Controlla l'intera sequenza su un'unica lavagna, sposta le frecce che coprono il testo, correggi le etichette, oscura le chiavi sensibili ed esporta i PNG numerati in un clic.

![Storyboard di 3 passaggi sulla lavagna infinita](docs/screenshots/it-IT/02-ai-board.webp)

### 2. Aggiorna le vecchie guide quando cambia la UI (PNG reversibile)

Ogni PNG esportato conserva al suo interno l'intera scena vettoriale senza perdite.

Se l'interfaccia cambia o devi correggere una nota, trascina il vecchio PNG in Handraw Mark per modificare frecce e testi senza rifare gli screenshot.

### 3. Organizza guide complete e presentale subito

Raccogli schermate, descrizioni, link alla documentazione e stato di revisione nelle tabelle sulla lavagna (con importazione Markdown/CSV e generazione immagini IA).

![Tabella di revisione dei passaggi](docs/screenshots/it-IT/03-table-review.webp)

Mostra più schermate in sequenza con la modalità presentazione PPT.

![Presentazione a schermo intero con puntatore laser](docs/screenshots/it-IT/04-ppt-present.webp)

---

## Collega il tuo agente IA (MCP)

Aggiungi Handraw Mark a qualsiasi client compatibile MCP (Claude Code, Cursor, Codex o Windsurf):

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

Esempio di prompt:

> Apri la console locale, cattura in sequenza le viste Configurazione, Strategia e Log, indica i pulsanti principali con frecce rosse, oscura la chiave API e sincronizza sulla lavagna per la revisione.

<details>
<summary>Mostra tutti i 15 strumenti MCP integrati</summary>

| Categoria | Strumenti | Funzione |
| :--- | :--- | :--- |
| Progetti | `list_projects` / `create_project` / `switch_project` / `get_project` | Creare, cambiare e leggere i progetti |
| Rilevamento | `discover_target` / `list_windows` | Rilevare app locali, finestre e URL |
| Cattura auto | `capture_and_annotate` / `capture_sequence` | Cattura singola o sequenza interattiva con annotazione automatica |
| Modifica & Export | `annotate_item` / `crop_item` / `delete_item` / `export_project` | Aggiornare vettori sul posto, ritagliare ed esportare PNG |
| Lavagna & IA | `add_note` / `add_table` / `generate_image` | Aggiungere note, tabelle o immagini IA in tempo reale |

</details>

---

## Avvio rapido

- **Esecuzione diretta**: fai doppio clic su `handraw-mark.exe` — funziona offline e ricorda dimensioni finestra, modalità e ultimo progetto.
- **Compilazione da sorgenti** (Go 1.26+):

```bash
go build -o handraw-mark.exe ./cmd/handraw-mark
```

- **Barra flottante e scorciatoie globali**: trascina le immagini sulla barra o cattura da tastiera

<img src="docs/screenshots/it-IT/05-orb-bar.webp" alt="Barra flottante desktop" width="320">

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
