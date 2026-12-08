[English (US)](README.md) · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja-JP.md) · [한국어](README.ko-KR.md) · [Deutsch](README.de-DE.md) · [Français](README.fr-FR.md) · [Español](README.es-ES.md) · **Português** · [Русский](README.ru-RU.md) · [Italiano](README.it-IT.md) · [العربية](README.ar-SA.md)

# Handraw Mark

Uma ferramenta desktop para criar **tutoriais de software e guias visuais anotados**.

Deixe seu agente de IA capturar telas e montar o rascunho com setas feitas à mão via MCP direto no seu quadro, mantendo o controle para revisar, ajustar e exportar tudo — ou faça tudo manualmente.

![Editor de anotação à mão em captura única](docs/screenshots/pt-BR/01-hero-focus.webp)

---

## Casos de uso práticos

### 1. A IA gera o rascunho do tutorial; você revisa e finaliza

Envie um pedido no Claude Code, Cursor ou Codex. Pelo `handraw-mark mcp`, a IA abre o app ou site, captura cada etapa, posiciona setas e números nos botões certos e envia ao vivo para o seu quadro.

Veja toda a sequência em uma única tela, arraste setas que cubram textos, edite legendas, borre chaves sensíveis e exporte todos os PNGs numerados de uma só vez.

![Roteiro visual do tutorial em 3 passos no quadro infinito](docs/screenshots/pt-BR/02-ai-board.webp)

### 2. Atualize imagens antigas quando o produto mudar (PNG reversível)

Os PNGs exportados guardam toda a cena vetorial intacta dentro do próprio arquivo.

Se a interface mudar depois, basta arrastar o PNG antigo de volta para o Handraw Mark e ajustar setas ou textos sem precisar refazer o print.

### 3. Organize guias completos e apresente direto do app

Reúna capturas, instruções, links da documentação e status de revisão em tabelas no quadro (com importação Markdown/CSV e geração de imagens por IA).

![Tabela de revisão do tutorial no quadro](docs/screenshots/pt-BR/03-table-review.webp)

Apresente várias telas em modo de slides PPT.

![Apresentação em tela cheia com apontador laser](docs/screenshots/pt-BR/04-ppt-present.webp)

---

## Conecte seu agente de IA (MCP)

Adicione o Handraw Mark em qualquer cliente MCP (Claude Code, Cursor, Codex ou Windsurf):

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

Exemplo de prompt:

> Abra o painel local, capture em sequência as telas Configurar, Estratégia e Logs, destaque os botões principais com setas vermelhas, oculte a chave API e sincronize no meu quadro para revisão.

<details>
<summary>Ver todas as 15 ferramentas MCP integradas</summary>

| Categoria | Ferramentas | Função |
| :--- | :--- | :--- |
| Projetos | `list_projects` / `create_project` / `switch_project` / `get_project` | Gerenciar e ler projetos do quadro |
| Descoberta | `discover_target` / `list_windows` | Detectar apps locais, janelas e URLs |
| Captura auto | `capture_and_annotate` / `capture_sequence` | Captura única ou sequência interativa com marcação automática |
| Edição e Export | `annotate_item` / `crop_item` / `delete_item` / `export_project` | Editar vetores no local, recortar e exportar PNGs em lote |
| Quadro e IA | `add_note` / `add_table` / `generate_image` | Adicionar notas, tabelas ou imagens geradas por IA ao vivo |

</details>

---

## Como começar

- **Execução direta**: clique duas vezes em `handraw-mark.exe` — funciona 100% offline e lembra o tamanho da janela, modo de visualização e último projeto.
- **Compilar do código-fonte** (Go 1.26+):

```bash
go build -o handraw-mark.exe ./cmd/handraw-mark
```

- **Barra flutuante e atalhos globais**: solte imagens na barra ou capture com um atalho

<img src="docs/screenshots/pt-BR/05-orb-bar.webp" alt="Barra flutuante na área de trabalho" width="320">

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
