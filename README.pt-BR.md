[English (US)](README.md) · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja-JP.md) · [한국어](README.ko-KR.md) · [Deutsch](README.de-DE.md) · [Français](README.fr-FR.md) · [Español](README.es-ES.md) · **Português** · [Русский](README.ru-RU.md) · [Italiano](README.it-IT.md) · [العربية](README.ar-SA.md)

# Handraw Mark

Um software de **gerenciamento e anotação de capturas de tela e GIFs feito sob medida para agentes de IA**.

Reúna prints e grave GIFs manualmente pela barra flutuante ou deixe a IA capturar tudo, peça à IA para anotar automaticamente e navegue ou organize suas capturas no **modo apresentação PPT** ou em um **quadro infinito**, mantendo o controle manual a qualquer momento.

![Gerenciador e editor de capturas feito para agentes de IA](docs/screenshots/pt-BR/01-hero-focus.webp)

---

## Fluxo principal

### 1. Capturar, gravar GIF e coletar: barra flutuante (5 formas) ou captura por IA

<img src="docs/screenshots/pt-BR/05-orb-bar.webp" alt="Barra flutuante na área de trabalho" width="320">

- **Barra flutuante na área de trabalho (5 maneiras manuais de coletar mídia)**:
  - Captura rápida com encaixe automático em janelas ou seleção livre (`Alt+Shift+A`)
  - Captura longa com rolagem automática em navegadores e apps desktop (`Alt+Shift+F`)
  - **Gravação de GIF por área** em um clique, com cursor visível e coleta automática no projeto (Windows)
  - Colar imagens ou arquivos da área de transferência por atalho (`Alt+Shift+W`) ou menu de contexto
  - Arrastar e soltar imagens da web, arquivos locais ou prints de chat direto na barra
- **Captura por IA**: conecte Claude Code, Cursor ou Codex via `handraw-mark mcp` para que o agente abra o aplicativo ou site e capture telas avulsas ou fluxos passo a passo automaticamente.

#### Gravação de GIF, anotação ao vivo e exportação animada (Windows)

Clique no botão **GIF** da barra flutuante (ou use o clique direito / bandeja do sistema), selecione qualquer região da tela e grave a 10 FPS por até 30 segundos com o cursor do mouse incluído e uma moldura discreta que não entra na gravação. Ao parar, o GIF é salvo em `exports/` e adicionado automaticamente ao projeto ativo sem roubar o foco da sua janela. Ele roda ao vivo no quadro infinito, no editor individual e no modo PPT: pause quando quiser para desenhar setas, passos numerados, destaques, desfoque ou figurinhas e exporte um **GIF animado com todas as anotações aplicadas em cada quadro**.

![GIF animado gravado, anotado à mão e exportado diretamente com o Handraw Mark](docs/screenshots/pt-BR/06-gif-demo.gif)

**Casos práticos de uso:**

- **Relatos de bugs e revisão de PRs**: grave um problema de interface em 6 segundos mostrando o clique do mouse, aponte o botão com defeito usando uma seta vermelha e um texto curto, exporte o GIF anotado e jogue direto no GitHub Issues, Linear ou Slack.
- **Tutoriais e documentação de produto**: registre um fluxo de arrastar e soltar ou menus em sequência, adicione marcadores (`1` `2` `3`) e destaques sobre o loop e incorpore o GIF leve no Notion ou Markdown sem precisar de player de vídeo.
- **Comparação de animações e execuções de IA**: coloque vários GIFs ao lado de capturas estáticas no quadro infinito ou em uma tabela comparativa para avaliar microinterações antes/depois ou execuções de agentes de IA, e apresente em tela cheia no modo PPT.

### 2. Depois de capturar, peça para a IA anotar

Com as capturas no projeto, a IA identifica os controles da interface, evita cobrir textos e adiciona setas desenhadas à mão, números de etapa, destaques e desfoque em chaves sensíveis em tempo real.

Cada anotação continua editável em formato vetorial dentro de PNGs reversíveis (e também se sobrepõe a GIFs animados): ajuste setas quando quiser ou solte um PNG antigo de volta no app para editar sem refazer o print.

### 3. Duas formas de gerenciar e visualizar capturas

#### 1) Visualização individual em modo PPT

Navegue tela por tela entre imagens e GIFs pela barra lateral, reordene slides arrastando ou apresente várias capturas em sequência no modo slides PPT.

![Navegação individual no modo apresentação PPT](docs/screenshots/pt-BR/04-ppt-present.webp)

#### 2) Organização e visão geral no quadro infinito

Disponha todas as capturas e GIFs em loop lado a lado em um quadro infinito com seções, notas adesivas e tabelas para gerenciar mídia, explicações, links e status.

![Organização de múltiplas capturas no quadro infinito](docs/screenshots/pt-BR/02-ai-board.webp)

![Tabela no quadro para gerenciar capturas e revisões](docs/screenshots/pt-BR/03-table-review.webp)

---

## Conecte seu agente de IA (MCP)

Adicione o Handraw Mark em qualquer cliente MCP (Claude Code, Cursor, Codex ou Windsurf):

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

Exemplo de prompt:

> Abra o painel local, capture em sequência Configurar, Estratégia e Logs, depois anote os botões principais com setas vermelhas, oculte a chave API e organize tudo no meu quadro.

<details>
<summary>Ver todas as 15 ferramentas MCP integradas</summary>

| Categoria | Ferramentas | Função |
| :--- | :--- | :--- |
| Projetos | `list_projects` / `create_project` / `switch_project` / `get_project` | Gerenciar e ler projetos do quadro |
| Descoberta | `discover_target` / `list_windows` | Detectar apps locais, janelas e URLs |
| Captura auto | `capture_and_annotate` / `capture_sequence` | Captura única ou sequência interativa com anotação automática |
| Anotação e Export | `annotate_item` / `crop_item` / `delete_item` / `export_project` | Editar marcações no local, recortar e exportar PNGs |
| Quadro e IA | `add_note` / `add_table` / `generate_image` | Adicionar notas, tabelas ou imagens IA ao vivo |

</details>

---

## Como começar

- **Execução direta**: baixe `handraw-mark.exe` (Windows) ou `handraw-mark-darwin-arm64.zip` / `amd64.zip` (macOS Apple Silicon M1–M6 e Intel) em [Releases](https://github.com/yang0/handraw-mark/releases) — roda offline, lembra janela e modo e notifica atualizações do GitHub com um ícone pulsante.
- **Compilar do código-fonte** (Go 1.26+):

```bash
go build -o handraw-mark.exe ./cmd/handraw-mark
```

| Atalho | Ação |
| :--- | :--- |
| `Alt+Shift+A` | Capturar área ou janela |
| `Alt+Shift+W` | Colar imagem da área de transferência |
| `Alt+Shift+F` | Captura longa com rolagem |
| `Alt+Shift+B` | Exibir / ocultar barra flutuante |

---

## Armazenamento e Idiomas

- **Pastas locais simples**: cada projeto fica em seu diretório (`project.hmark.json` + `assets/` + `exports/`), pronto para Git e sem depender da nuvem.
- **12 idiomas**: inglês (EUA) por padrão, com troca instantânea sem recarregar para português (Brasil), chinês (simplificado/tradicional), japonês, coreano, alemão, francês, espanhol, russo, italiano e árabe (interface RTL com quadro LTR).
