[English (US)](README.md) · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja-JP.md) · [한국어](README.ko-KR.md) · [Deutsch](README.de-DE.md) · **Français** · [Español](README.es-ES.md) · [Português](README.pt-BR.md) · [Русский](README.ru-RU.md) · [Italiano](README.it-IT.md) · [العربية](README.ar-SA.md)

# Handraw Mark

Un logiciel de **gestion et d'annotation de captures d'écran conçu sur mesure pour les agents IA**.

Collectez vos images manuellement via la barre flottante ou laissez l'IA prendre les captures, confiez-lui ensuite l'annotation automatique, puis parcourez et organisez le tout en **mode diaporama PPT** ou sur un **canevas infini** — tout en gardant la main pour ajuster chaque détail.

![Espace de gestion et d'annotation de captures conçu pour les agents IA](docs/screenshots/fr-FR/01-hero-focus.webp)

---

## Workflow principal

### 1. Capturer & collecter : barre flottante (4 modes) ou capture IA

<img src="docs/screenshots/fr-FR/05-orb-bar.webp" alt="Barre flottante sur le bureau" width="320">

- **Barre flottante de bureau (4 façons manuelles de collecter des images)** :
  - Capture de fenêtre aimantée au clic ou sélection libre (`Alt+Shift+A`)
  - Collage en un clic depuis le presse-papiers — images ou fichiers copiés (`Alt+Shift+W`)
  - Capture longue par défilement inter-applications avec assemblage auto (`Alt+Shift+F`)
  - Glisser-déposer direct d'images web, locales ou issues de messageries sur la barre
- **Capture par l'IA** : connectez Claude Code, Cursor ou Codex via `handraw-mark mcp` pour que l'agent ouvre votre application ou page web et capture automatiquement un écran ou une séquence d'actions.

### 2. Annoter automatiquement les captures avec l'IA

Une fois les captures ajoutées, l'IA repère les boutons et zones clés, évite les libellés et trace des flèches manuscrites, numéros d'étapes, surlignages et floutages de clés sensibles, en direct sur votre tableau.

Toutes les annotations restent des vecteurs modifiables au sein de PNG réversibles : déplacez une flèche à tout moment ou réimportez un ancien PNG pour l'éditer sans refaire de capture.

### 3. Deux modes de gestion et de consultation des captures

#### 1) Navigation vue par vue en mode PPT

Parcourez vos captures une par une dans la pellicule latérale, réordonnez-les par glisser-déposer ou faites défiler toute la série en mode diaporama PPT plein écran.

![Consultation vue par vue en mode PPT](docs/screenshots/fr-FR/04-ppt-present.webp)

#### 2) Gestion et vue d'ensemble sur le canevas infini

Disposez vos captures côte à côte sur un tableau infini, regroupez-les en sections, ajoutez des notes adhésives et centralisez visuels, textes, liens et statuts dans des tableaux riches.

![Gestion multi-captures sur le canevas infini](docs/screenshots/fr-FR/02-ai-board.webp)

![Tableau de suivi des captures sur le canevas](docs/screenshots/fr-FR/03-table-review.webp)

---

## Connecter votre agent IA (MCP)

Ajoutez Handraw Mark dans votre client compatible MCP (Claude Code, Cursor, Codex ou Windsurf) :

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

Exemple de prompt :

> Ouvre la console locale, capture à la suite Configuration, Stratégie et Journaux, puis annote les boutons principaux avec des flèches rouges, floute la clé API et organise le tout sur mon tableau.

<details>
<summary>Voir les 15 outils MCP intégrés</summary>

| Catégorie | Outils | Rôle |
| :--- | :--- | :--- |
| Projets | `list_projects` / `create_project` / `switch_project` / `get_project` | Créer, changer et lire les projets |
| Détection | `discover_target` / `list_windows` | Repérer applications locales, fenêtres et URL |
| Capture auto | `capture_and_annotate` / `capture_sequence` | Capture simple ou séquence interactive avec annotation intelligente |
| Annotation & Export | `annotate_item` / `crop_item` / `delete_item` / `export_project` | Annoter sur place, recadrer et exporter en PNG |
| Canevas & IA | `add_note` / `add_table` / `generate_image` | Ajouter notes, tableaux ou visuels IA en direct |

</details>

---

## Démarrage rapide

- **Exécution directe** : téléchargez `handraw-mark.exe` depuis les [Releases](https://github.com/yang0/handraw-mark/releases) et double-cliquez pour lancer — fonctionne hors ligne, mémorise l'état de la fenêtre et signale les mises à jour GitHub via une icône pulsante.
- **Compiler depuis les sources** (Go 1.26+) :

```bash
go build -o handraw-mark.exe ./cmd/handraw-mark
```

| Raccourci | Action |
| :--- | :--- |
| `Alt+Shift+A` | Capturer une zone ou une fenêtre |
| `Alt+Shift+W` | Coller l'image du presse-papiers |
| `Alt+Shift+F` | Capture longue avec défilement |
| `Alt+Shift+B` | Afficher / masquer la barre flottante |

---

## Stockage & Langues

- **Dossiers locaux ouverts** : chaque projet est stocké dans son propre répertoire (`project.hmark.json` + `assets/` + `exports/`), prêt pour Git sans dépendance cloud.
- **12 langues** : anglais (US) par défaut, bascule instantanée sans rechargement vers le français, chinois (simplifié/traditionnel), japonais, coréen, allemand, espagnol, portugais, russe, italien et arabe (interface RTL avec canevas verrouillé en LTR).
