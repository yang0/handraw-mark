[English (US)](README.md) · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja-JP.md) · [한국어](README.ko-KR.md) · [Deutsch](README.de-DE.md) · [Français](README.fr-FR.md) · **Español** · [Português](README.pt-BR.md) · [Русский](README.ru-RU.md) · [Italiano](README.it-IT.md) · [العربية](README.ar-SA.md)

# Handraw Mark

Un software de **gestión y anotación de capturas de pantalla diseñado a medida para agentes de IA**.

Recopila imágenes manualmente de varias formas con la barra flotante o deja que la IA tome las pantallas, pídele después que añada las anotaciones y revisa todo en **modo presentación PPT** o sobre una **pizarra infinita**, conservando siempre el control manual.

![Gestor y editor de capturas diseñado para agentes de IA](docs/screenshots/es-ES/01-hero-focus.webp)

---

## Flujo de trabajo principal

### 1. Capturar y recopilar: barra flotante (4 modos) o captura con IA

<img src="docs/screenshots/es-ES/05-orb-bar.webp" alt="Barra flotante de escritorio" width="320">

- **Barra flotante de escritorio (4 formas manuales de añadir imágenes)**:
  - Captura inteligente con ajuste automático a ventana o región libre (`Alt+Shift+A`)
  - Pegado en un clic desde el portapapeles: imágenes o archivos copiados (`Alt+Shift+W`)
  - Captura larga con desplazamiento en navegadores y apps de escritorio (`Alt+Shift+F`)
  - Arrastrar y soltar imágenes web, archivos locales o capturas de chat sobre la barra
- **Captura con IA**: conecta Claude Code, Cursor o Codex mediante `handraw-mark mcp` para que el agente abra tu aplicación o web y capture pantallas individuales o flujos paso a paso.

### 2. Anotar automáticamente las capturas con IA

Con las capturas ya guardadas, la IA detecta la posición de los controles, evita tapar textos y dibuja flechas a mano, números de paso, resaltados y pixelado de claves privadas en tiempo real.

Cada anotación sigue siendo un vector editable dentro de archivos PNG reversibles: mueve cualquier flecha en cualquier momento o vuelve a arrastrar un PNG exportado para editarlo sin repetir capturas.

### 3. Dos formas de gestionar y ver tus capturas

#### 1) Vista individual en modo PPT

Navega captura a captura desde la barra lateral, reordena las diapositivas arrastrando o recorre varias pantallas en modo presentación PPT.

![Navegación individual en modo presentación PPT](docs/screenshots/es-ES/04-ppt-present.webp)

#### 2) Gestión y vista general en pizarra infinita

Organiza todas tus capturas juntas en una pizarra infinita con secciones, notas adhesivas y tablas para controlar capturas, descripciones, enlaces y estado de revisión.

![Organización de múltiples capturas en la pizarra infinita](docs/screenshots/es-ES/02-ai-board.webp)

![Tabla en la pizarra para gestionar capturas y notas](docs/screenshots/es-ES/03-table-review.webp)

---

## Conecta tu agente de IA (MCP)

Añade Handraw Mark en cualquier cliente compatible con MCP (Claude Code, Cursor, Codex o Windsurf):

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

Prompt de ejemplo:

> Abre el panel local, captura en orden las vistas Configuración, Estrategia y Registros, después anota los botones clave con flechas rojas, pixeliza la clave API y organízalo todo en mi pizarra.

<details>
<summary>Ver las 15 herramientas MCP integradas</summary>

| Categoría | Herramientas | Función |
| :--- | :--- | :--- |
| Proyectos | `list_projects` / `create_project` / `switch_project` / `get_project` | Crear, cambiar y leer proyectos |
| Detección | `discover_target` / `list_windows` | Detectar apps locales, ventanas y URLs |
| Captura auto | `capture_and_annotate` / `capture_sequence` | Captura única o secuencia interactiva con anotación automática |
| Anotación y Export | `annotate_item` / `crop_item` / `delete_item` / `export_project` | Anotar sobre la imagen, recortar y exportar PNG en lote |
| Pizarra e IA | `add_note` / `add_table` / `generate_image` | Añadir notas, tablas o imágenes IA en tiempo real |

</details>

---

## Inicio rápido

- **Ejecución directa**: descarga `handraw-mark.exe` desde [Releases](https://github.com/yang0/handraw-mark/releases) y haz doble clic; funciona sin conexión, recuerda ventana y modo, y avisa de nuevas versiones en GitHub con un icono pulsante.
- **Compilar desde código fuente** (Go 1.26+):

```bash
go build -o handraw-mark.exe ./cmd/handraw-mark
```

| Atajo | Acción |
| :--- | :--- |
| `Alt+Shift+A` | Capturar región o ventana |
| `Alt+Shift+W` | Pegar imagen del portapapeles |
| `Alt+Shift+F` | Captura larga con desplazamiento |
| `Alt+Shift+B` | Mostrar / ocultar barra flotante |

---

## Almacenamiento e idiomas

- **Carpetas locales abiertas**: cada proyecto se guarda en su propio directorio (`project.hmark.json` + `assets/` + `exports/`), listo para Git y sin nube obligatoria.
- **12 idiomas**: inglés (EE. UU.) por defecto, con cambio instantáneo sin recarga entre español, chino (simplificado/tradicional), japonés, coreano, alemán, francés, portugués, ruso, italiano y árabe (UI RTL con lienzo LTR).
