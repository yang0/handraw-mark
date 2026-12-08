[English (US)](README.md) · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja-JP.md) · [한국어](README.ko-KR.md) · [Deutsch](README.de-DE.md) · [Français](README.fr-FR.md) · [Español](README.es-ES.md) · **Português** · [Русский](README.ru-RU.md) · [Italiano](README.it-IT.md) · [العربية](README.ar-SA.md)

# Handraw Mark

Um software de **gerenciamento e anotação de capturas de tela feito sob medida para agentes de IA**.

Reúna imagens manualmente de várias formas pela barra flutuante ou deixe a IA tirar os prints, peça à IA para anotar tudo automaticamente e navegue ou organize suas capturas no **modo apresentação PPT** ou em um **quadro infinito**, mantendo o controle manual a qualquer momento.

![Gerenciador e editor de capturas feito para agentes de IA](docs/screenshots/pt-BR/01-hero-focus.webp)

---

## Fluxo principal

### 1. Capturar e coletar: barra flutuante (4 formas) ou captura por IA

<img src="docs/screenshots/pt-BR/05-orb-bar.webp" alt="Barra flutuante na área de trabalho" width="320">

- **Barra flutuante na área de trabalho (4 maneiras manuais de adicionar imagens)**:
  - Captura rápida com encaixe automático em janelas ou seleção livre (`Alt+Shift+A`)
  - Colagem direta da área de transferência: imagens ou arquivos copiados (`Alt+Shift+W`)
  - Captura longa com rolagem automática em navegadores e apps desktop (`Alt+Shift+F`)
  - Arrastar e soltar imagens da web, arquivos locais ou prints de chat direto na barra
- **Captura por IA**: conecte Claude Code, Cursor ou Codex via `handraw-mark mcp` para que o agente abra o aplicativo ou site e capture telas avulsas ou fluxos passo a passo automaticamente.

### 2. Depois de capturar, peça para a IA anotar

Com as capturas no projeto, a IA identifica os controles da interface, evita cobrir textos e adiciona setas desenhadas à mão, números de etapa, destaques e desfoque em chaves sensíveis em tempo real.

Cada anotação continua editável em formato vetorial dentro de PNGs reversíveis: ajuste setas quando quiser ou solte um PNG antigo de volta no app para editar sem refazer o print.

### 3. Duas formas de gerenciar e visualizar capturas

#### 1) Visualização individual em modo PPT

Navegue tela por tela pela barra lateral, reordene slides arrastando ou apresente várias capturas em sequência no modo slides PPT.

![Navegação individual no modo apresentação PPT](docs/screenshots/pt-BR/04-ppt-present.webp)

#### 2) Organização e visão geral no quadro infinito

Disponha todas as capturas lado a lado em um quadro infinito com seções, notas adesivas e tabelas para gerenciar imagens, explicações, links e status.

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

- **Execução direta**: baixe `handraw-mark.exe` em [Releases](https://github.com/yang0/handraw-mark/releases) e clique duas vezes — roda offline, lembra janela e modo e notifica atualizações do GitHub com um ícone pulsante.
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
