[English (US)](README.md) · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja-JP.md) · **한국어** · [Deutsch](README.de-DE.md) · [Français](README.fr-FR.md) · [Español](README.es-ES.md) · [Português](README.pt-BR.md) · [Русский](README.ru-RU.md) · [Italiano](README.it-IT.md) · [العربية](README.ar-SA.md)

# Handraw Mark

**소프트웨어 사용 가이드 및 화면 설명 이미지** 제작을 위한 데스크톱 도구입니다.

내장 MCP를 통해 AI 에이전트가 화면 캡처와 손글씨 스타일 주석 초안을 자동으로 만들고 보드에 실시간 동기화하면, 사람이 검토·미세 조정 후 일괄 내보낼 수 있습니다. 물론 모든 과정을 직접 수동으로 캡처하고 꾸밀 수도 있습니다.

![단일 화면 손그림 주석 및 미세 조정 에디터](docs/screenshots/ko-KR/01-hero-focus.webp)

---

## 주요 활용 시나리오

### 1. AI가 튜토리얼 초안을 잡고, 사람이 검토·수정

Claude Code, Cursor, Codex에서 한 줄만 지시하면 `handraw-mark mcp`가 대상 화면을 열어 단계별로 연속 캡처하고 컨트롤 좌표에 맞춰 손그림 화살표와 번호 배지를 보드에 실시간 추가합니다.

무한 보드에서 전체 흐름을 확인하며 글자를 가리는 화살표를 드래그해 옮기고, 설명 문구 수정 및 민감 정보 모자이크 후 번호가 매겨진 PNG로 한 번에 내보내세요.

![3단계 소프트웨어 가이드 스토리보드](docs/screenshots/ko-KR/02-ai-board.webp)

### 2. UI가 바뀌어도 기존 가이드 이미지를 바로 수정 (가역 PNG)

내보낸 PNG 파일에는 전체 벡터 주석 데이터가 무손실로 포함됩니다.

추후 앱 화면이 업데이트되거나 문구를 고쳐야 할 때 기존 PNG를 다시 불러오면 새로 캡처할 필요 없이 화살표와 텍스트를 그대로 편집할 수 있습니다.

### 3. 다중 화면 정리 및 바로 프레젠테이션

무한 보드 위 리치 테이블에서 단계별 캡처 이미지, 설명, 문서 링크, 검수 상태를 한곳에서 관리합니다(Markdown/CSV 가져오기 및 열 단위 AI 이미지 일괄 생성 지원).

![가이드 단계 검수 테이블](docs/screenshots/ko-KR/03-table-review.webp)

여러 화면을 PPT 슬라이드쇼 모드로 넘기며 바로 발표할 수 있습니다.

![전체 화면 PPT 발표 및 레이저 포인터](docs/screenshots/ko-KR/04-ppt-present.webp)

---

## AI 에이전트 연동 (MCP)

MCP 지원 클라이언트(Claude Code / Cursor / Codex / Windsurf)에 아래 설정을 추가하세요:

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

프롬프트 예시:

> 로컬 콘솔을 열어 설정·배포 전략·실행 로그 3개 화면을 순서대로 캡처하고, 주요 버튼에 빨간 손그림 화살표를 달고 API 키를 모자이크 처리해 내 보드로 동기화해 줘.

<details>
<summary>내장된 15개 MCP 도구 보기</summary>

| 분류 | 도구 | 설명 |
| :--- | :--- | :--- |
| 프로젝트 | `list_projects` / `create_project` / `switch_project` / `get_project` | 프로젝트 생성·전환 및 보드 상태 조회 |
| 대상 탐색 | `discover_target` / `list_windows` | 로컬 데스크톱 앱, 창, URL 자동 탐색 |
| 자동 캡처 | `capture_and_annotate` / `capture_sequence` | 단일 캡처 또는 다단계 인터랙션 연속 촬영 및 자동 주석 |
| 편집·내보내기 | `annotate_item` / `crop_item` / `delete_item` / `export_project` | 제자리 주석 수정, 자르기 및 PNG 일괄 내보내기 |
| 보드 협업 | `add_note` / `add_table` / `generate_image` | 스티커 메모, 테이블, AI 생성 이미지 실시간 추가 |

</details>

---

## 빠른 시작

- **단독 실행**: `handraw-mark.exe`를 더블클릭하면 오프라인에서 바로 실행되며 창 크기, 마지막 보기 모드, 최근 프로젝트를 자동 기억합니다.
- **소스에서 빌드** (Go 1.26+):

```bash
go build -o handraw-mark.exe ./cmd/handraw-mark
```

- **플로팅 바 & 전역 단축키**: 이미지를 바로 드래그해 담거나 단축키로 즉시 실행

<img src="docs/screenshots/ko-KR/05-orb-bar.webp" alt="데스크톱 플로팅 바" width="320">

| 단축키 | 기능 |
| :--- | :--- |
| `Alt+Shift+A` | 영역 지정 / 창 자동 스냅 캡처 |
| `Alt+Shift+W` | 클립보드 이미지 바로 붙여넣기 |
| `Alt+Shift+F` | 스크롤 긴 화면 캡처 |
| `Alt+Shift+B` | 플로팅 바 표시 / 숨기기 |

---

## 저장 방식 및 지원 언어

- **로컬 폴더 저장**: 각 프로젝트는 독립 폴더(`project.hmark.json` + `assets/` + `exports/`)로 저장되어 클라우드 종속 없이 Git으로 관리할 수 있습니다.
- **12개 언어 지원**: 기본 언어는 영어(`English (US)`)이며 상단 지구본 버튼으로 한국어, 중국어(간체/번체), 일본어, 유럽 주요 언어 및 아랍어(RTL UI + LTR 고정 캔버스)로 새로고침 없이 전환됩니다.
