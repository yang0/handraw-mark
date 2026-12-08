[English (US)](README.md) · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja-JP.md) · [한국어](README.ko-KR.md) · [Deutsch](README.de-DE.md) · **Français** · [Español](README.es-ES.md) · [Português](README.pt-BR.md) · [Русский](README.ru-RU.md) · [Italiano](README.it-IT.md) · [العربية](README.ar-SA.md)

# Handraw Mark

Un outil de bureau conçu pour réaliser des **tutoriels logiciels et des guides visuels annotés**.

Confiez la capture et le premier jet d'annotations dessinées à la main à votre agent IA via MCP, recevez le tout en direct sur votre tableau, puis vérifiez, ajustez et exportez en un clic — ou travaillez entièrement à la main.

![Éditeur d'annotation manuscrite sur une capture](docs/screenshots/fr-FR/01-hero-focus.webp)

---

## Cas d'usage concrets

### 1. L'IA prépare le brouillon, vous gardez le dernier mot

Envoyez une instruction dans Claude Code, Cursor ou Codex. Via `handraw-mark mcp`, l'agent ouvre l'interface cible, capture chaque étape, place des flèches et numéros autour des boutons et synchronise le résultat en temps réel sur votre tableau.

Passez l'ensemble en revue sur un seul espace, déplacez une flèche qui gêne un libellé, corrigez un texte, floutez une clé sensible puis exportez toute la série en PNG numérotés.

![Storyboard du tutoriel en 3 étapes sur le tableau infini](docs/screenshots/fr-FR/02-ai-board.webp)

### 2. Mettre à jour un ancien tutoriel après une refonte (PNG réversible)

Chaque PNG exporté embarque sans perte toutes les annotations vectorielles.

Si votre interface évolue, glissez simplement l'ancien PNG dans Handraw Mark pour déplacer les flèches et modifier les textes sans refaire de capture.

### 3. Structurer plusieurs écrans et présenter directement

Centralisez captures, consignes, liens de doc et statuts de relecture dans des tableaux sur le canevas (import Markdown/CSV et génération d'images IA par colonne inclus).

![Tableau de relecture des étapes du guide](docs/screenshots/fr-FR/03-table-review.webp)

Affichez vos écrans en mode diaporama PPT plein écran.

![Présentation plein écran avec pointeur laser](docs/screenshots/fr-FR/04-ppt-present.webp)

---

## Connecter votre agent IA (MCP)

Ajoutez Handraw Mark dans votre client compatible MCP (Claude Code, Cursor, Codex ou Windsurf) :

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

Exemple de prompt :

> Ouvre la console locale, capture à la suite les écrans Configuration, Stratégie et Journaux, pointe les boutons clés avec des flèches rouges, floute la clé API et synchronise le tout sur mon tableau pour relecture.

<details>
<summary>Voir les 15 outils MCP intégrés</summary>

| Catégorie | Outils | Rôle |
| :--- | :--- | :--- |
| Projets | `list_projects` / `create_project` / `switch_project` / `get_project` | Créer, changer et lire les projets |
| Détection | `discover_target` / `list_windows` | Repérer applications locales, fenêtres et URL |
| Capture auto | `capture_and_annotate` / `capture_sequence` | Capture simple ou séquence interactive avec placement intelligent |
| Relecture & Export | `annotate_item` / `crop_item` / `delete_item` / `export_project` | Modifier les vecteurs sur place, recadrer et exporter en lot |
| Tableau & IA | `add_note` / `add_table` / `generate_image` | Ajouter notes adhésives, tableaux ou visuels générés par IA |

</details>

---

## Démarrage rapide

- **Exécution directe** : double-cliquez sur `handraw-mark.exe` — fonctionne hors ligne et mémorise la taille de fenêtre, la vue et le dernier projet.
- **Compiler depuis les sources** (Go 1.26+) :

```bash
go build -o handraw-mark.exe ./cmd/handraw-mark
```

- **Barre flottante & raccourcis globaux** : déposez vos images dessus ou capturez au clavier

<img src="docs/screenshots/fr-FR/05-orb-bar.webp" alt="Barre flottante sur le bureau" width="320">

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
