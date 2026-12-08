[English (US)](README.md) · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja-JP.md) · **한국어** · [Deutsch](README.de-DE.md) · [Français](README.fr-FR.md) · [Español](README.es-ES.md) · [Português](README.pt-BR.md) · [Русский](README.ru-RU.md) · [Italiano](README.it-IT.md) · [العربية](README.ar-SA.md)

# Handraw Mark

**AI 에이전트에 맞춰 설계된 스크린샷 관리 및 주석 소프트웨어**입니다.

데스크톱 플로팅 바로 다양한 방법으로 직접 이미지를 수집하거나 AI에게 자동 캡처를 맡긴 뒤, 찍은 스크린샷에 AI가 자동으로 주석을 달게 하고 **PPT 단일 슬라이드 보기** 또는 **무한 캔버스** 두 가지 방식으로 관리·탐색할 수 있습니다.

![AI 에이전트용 스크린샷 관리 및 손그림 주석 워크스페이스](docs/screenshots/ko-KR/01-hero-focus.webp)

---

## 핵심 워크플로

### 1. 캡처 및 수집: 데스크톱 플로팅 바(4가지 방식) / AI 자동 캡처

<img src="docs/screenshots/ko-KR/05-orb-bar.webp" alt="데스크톱 플로팅 바" width="320">

- **데스크톱 플로팅 바(4가지 수동 이미지 수집 방식)**:
  - 창 자동 스냅 클릭 또는 드래그 영역 지정 캡처 (`Alt+Shift+A`)
  - 클립보드의 이미지나 복사한 파일을 한 번에 붙여넣기 (`Alt+Shift+W`)
  - 브라우저·메신저·데스크톱 앱 스크롤 긴 화면 자동 이어붙이기 (`Alt+Shift+F`)
  - 웹 이미지·로컬 파일·채팅 이미지를 플로팅 바 위로 끌어다 놓아 즉시 등록
- **AI 자동 캡처**: 내장 `handraw-mark mcp`로 Claude Code, Cursor, Codex를 연결하면 AI가 로컬 앱이나 웹페이지를 열어 단일 화면 또는 다단계 흐름을 자동으로 촬영합니다.

### 2. 캡처 후 AI 자동 주석 달기

스크린샷이 추가되면 AI가 UI 컨트롤 좌표를 파악해 글자를 가리지 않도록 손그림 화살표, 순서 배지, 형광펜, 민감 정보 모자이크를 자동 배치하고 화면에 실시간 반영합니다.

모든 주석은 언제든 드래그로 미세 조정할 수 있는 벡터 데이터로 저장되며, 내보낸 가역 PNG를 다시 끌어다 놓으면 재촬영 없이 바로 수정할 수 있습니다.

### 3. 두 가지 스크린샷 관리 및 탐색 방식

#### 1) PPT 모드 단일 화면 탐색

왼쪽 슬라이드 목록에서 한 장씩 넘겨 보거나 드래그로 순서를 바꿀 수 있으며, 여러 이미지를 PPT 슬라이드쇼 모드로 바로 전환해 발표할 수 있습니다.

![PPT 모드 단일 화면 탐색 및 슬라이드쇼](docs/screenshots/ko-KR/04-ppt-present.webp)

#### 2) 무한 캔버스 관리 및 탐색

여러 스크린샷을 무한 캔버스에 한눈에 펼쳐 두고 섹션으로 묶거나, 스티커 메모와 캔버스 테이블로 이미지·설명·문서 링크·검수 상태를 통합 관리합니다.

![무한 캔버스로 여러 스크린샷 통합 관리](docs/screenshots/ko-KR/02-ai-board.webp)

![캔버스 테이블 기반 스크린샷 및 설명 관리](docs/screenshots/ko-KR/03-table-review.webp)

---

## AI 에이전트 연동 (MCP)

MCP 지원 클라이언트(Claude Code / Cursor / Codex / Windsurf)에 아래 설정을 추가하세요:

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

프롬프트 예시:

> 로컬 콘솔을 열어 설정·배포 전략·실행 로그 3개 화면을 캡처한 다음, 주요 버튼에 빨간 손그림 화살표를 달고 API 키를 모자이크 처리해 보드에 정리해 줘.

<details>
<summary>내장된 15개 MCP 도구 보기</summary>

| 분류 | 도구 | 설명 |
| :--- | :--- | :--- |
| 프로젝트 | `list_projects` / `create_project` / `switch_project` / `get_project` | 프로젝트 생성·전환 및 보드 상태 조회 |
| 대상 탐색 | `discover_target` / `list_windows` | 로컬 데스크톱 앱, 창, URL 자동 탐색 |
| 자동 캡처 | `capture_and_annotate` / `capture_sequence` | 단일 캡처 또는 다단계 인터랙션 연속 촬영 및 자동 주석 |
| 주석·내보내기 | `annotate_item` / `crop_item` / `delete_item` / `export_project` | AI 제자리 주석 수정, 자르기 및 PNG 일괄 내보내기 |
| 캔버스 관리 | `add_note` / `add_table` / `generate_image` | 스티커 메모, 테이블, AI 생성 이미지 실시간 추가 |

</details>

---

## 빠른 시작

- **단독 실행**: [Releases](https://github.com/yang0/handraw-mark/releases)에서 `handraw-mark.exe`를 받아 더블클릭하면 오프라인으로 실행되며, 창 상태 기억 및 GitHub 새 버전 알림(숨쉬는 아이콘)을 지원합니다.
- **소스에서 빌드** (Go 1.26+):

```bash
go build -o handraw-mark.exe ./cmd/handraw-mark
```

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
