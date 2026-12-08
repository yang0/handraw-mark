[English (US)](README.md) · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja-JP.md) · [한국어](README.ko-KR.md) · [Deutsch](README.de-DE.md) · [Français](README.fr-FR.md) · **Español** · [Português](README.pt-BR.md) · [Русский](README.ru-RU.md) · [Italiano](README.it-IT.md) · [العربية](README.ar-SA.md)

# Handraw Mark

Una aplicación de escritorio para crear **tutoriales de software y guías visuales paso a paso**.

Deja que un agente de IA capture pantallas y trace el borrador de anotaciones a mano mediante MCP en tu pizarra, y conserva el control para revisar, ajustar detalles y exportar todo en lote — o hazlo todo manualmente.

![Editor de anotación manual sobre una captura](docs/screenshots/es-ES/01-hero-focus.webp)

---

## Casos de uso habituales

### 1. La IA genera el borrador del tutorial; tú revisas y afinas

Escribe una instrucción en Claude Code, Cursor o Codex. Con `handraw-mark mcp`, la IA abre la aplicación o web, captura cada paso, añade flechas y números sobre los controles y lo envía al instante a tu pizarra.

Revisa todo el recorrido en un mismo lienzo, mueve cualquier flecha que tape un texto, ajusta llamadas, pixeliza claves privadas y exporta todos los PNG numerados de una vez.

![Guion gráfico de 3 pasos en la pizarra infinita](docs/screenshots/es-ES/02-ai-board.webp)

### 2. Actualiza capturas antiguas cuando cambie la interfaz (PNG reversible)

Cada PNG exportado guarda intactos todos los vectores editables en su interior.

Cuando el producto cambie de aspecto o necesites corregir un rótulo, arrastra el PNG antiguo de vuelta a Handraw Mark y edita flechas o textos sin repetir la captura.

### 3. Organiza guías largas y presenta directamente desde la app

Reúne capturas, notas de cada paso, enlaces de ayuda y estado de revisión en tablas visuales (con importación Markdown/CSV y generación de imágenes por IA).

![Tabla de revisión del tutorial en la pizarra](docs/screenshots/es-ES/03-table-review.webp)

Presenta varias pantallas en modo diapositivas PPT.

![Modo presentación a pantalla completa con puntero láser](docs/screenshots/es-ES/04-ppt-present.webp)

---

## Conecta tu agente de IA (MCP)

Añade Handraw Mark en cualquier cliente compatible con MCP (Claude Code, Cursor, Codex o Windsurf):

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

Prompt de ejemplo:

> Abre el panel local, captura en orden las vistas Configuración, Estrategia y Registros, señala los botones clave con flechas rojas, pixeliza la clave API y sincronízalo en mi pizarra para revisarlo.

<details>
<summary>Ver las 15 herramientas MCP integradas</summary>

| Categoría | Herramientas | Función |
| :--- | :--- | :--- |
| Proyectos | `list_projects` / `create_project` / `switch_project` / `get_project` | Crear, cambiar y leer proyectos |
| Detección | `discover_target` / `list_windows` | Detectar apps locales, ventanas y URLs |
| Captura auto | `capture_and_annotate` / `capture_sequence` | Captura única o secuencia interactiva con anotación inteligente |
| Edición y Export | `annotate_item` / `crop_item` / `delete_item` / `export_project` | Actualizar vectores, recortar y exportar PNG en lote |
| Pizarra e IA | `add_note` / `add_table` / `generate_image` | Añadir notas adhesivas, tablas o imágenes IA en tiempo real |

</details>

---

## Inicio rápido

- **Ejecución directa**: haz doble clic en `handraw-mark.exe`. Funciona sin conexión y recuerda el tamaño de ventana, vista y último proyecto.
- **Compilar desde código fuente** (Go 1.26+):

```bash
go build -o handraw-mark.exe ./cmd/handraw-mark
```

- **Barra flotante y atajos globales**: suelta imágenes encima o captura con una tecla

<img src="docs/screenshots/es-ES/05-orb-bar.webp" alt="Barra flotante de escritorio" width="320">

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
