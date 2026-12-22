# Changelog — agent-factory-plugin

## [0.16.1] - 2026-12-22

### 변경
- 커밋 캡처 훅이 근거로 가리키던 삭제된 `claude-code-hooks` 스킬 대신 공식 훅 문서를 가리킨다.

## [0.16.0] - 2026-09-28

### 변경
- session-feedback-summarizer 업무 절차를 호스트 중립 원본
  `resources/session-feedback-summarizer/procedure.md`로 옮겼다. Claude 에이전트 본문, Codex 에이전트,
  `session-feedback` 스킬이 모두 이 문서를 직접 읽는다.
- Codex 전용 규칙(공식 훅 입력 기반 자체 JSONL, transcript 파싱 금지, `source_runtime`·
  `measurement_limits` 해석, 미측정 비용을 0으로 해석 금지, 기본 범위 현재 프로젝트, 서버 전송·
  성공분 삭제는 명시 요청 시에만)을 절차의 「캡처 출처별 해석 규칙」·「Codex에서 실행할 때」 절로 합쳤다.
- Codex 에이전트 템플릿(`codex/agents/session-feedback-summarizer.json`)은 Claude frontmatter에서
  생성한다(`scripts/generate-codex-agents.js`). 설명·sandbox를 따로 손으로 쓰지 않는다.
- Codex가 Claude 정의를 번역해 읽을 필요가 없어져 `codex/runtime.md`를 삭제했다.

## [0.15.1] - 2026-09-28

- Codex `interface.shortDescription`이 글자 수로 잘려 단어 중간에서 끊기던 것을 요약문으로 교체했다.

## [0.15.0] - 2026-09-10

- Codex 카탈로그와 공통 스킬 배포 지원.
- Codex 실행 규약·에이전트 등록 또는 스킬 호출 경로 정리.

형식: [Keep a Changelog](https://keepachangelog.com/ko/1.1.0/) · 버전: [SemVer](https://semver.org/lang/ko/)

이 플러그인의 `version` 은 사용자 측 `/plugin marketplace update` 가 갱신을 인식하는 유일한
키다. patch 는 커밋 시 pre-commit 훅이 자동으로 올리고, minor·major 는 직접 올린다 — 판단
기준과 기록 방법은 루트 [README](../../README.md#버전과-changelog) 참고.

## [0.14.1] - 2026-08-06

CHANGELOG 도입 기준선이다. 이 버전까지의 변경 내역은 `git log -- plugins/agent-factory-plugin/` 에 있다.
아래는 0.14.1 시점에 이 플러그인이 제공하는 것이다.

### 훅
- `capture-commit-session` (PostToolUse) — 커밋마다 세션 JSONL 의 델타 구간을 사용자 레벨
  큐에 적재한다. 유령 커밋 기록과 세션 경계를 넘는 중복을 막는 4중 가드를 둔다.
- `allow-factory-paths` (PreToolUse) — 이 플러그인이 소유한 경로(`~/.agent-factory/`)와
  번들 스크립트 실행에 한해 권한을 자동 허용한다. 그 밖에는 판정하지 않는다.

### 스크립트
- `distill-session` — 적재된 델타에서 노이즈를 걷어내고, 턴별 컨텍스트 시계열과 급상승
  원인 라벨(도구 결과·사용자 입력)을 뽑는다.

### 에이전트
- `session-feedback-summarizer` — distill 결과를 근거로 세션 요약과 에이전트 사용 피드백을
  기록 파일로 남긴다.

### MCP
- Observer 서버 조회 도구 9종(전부 읽기 전용).

### 계약
- 이 플러그인은 작업 레포에 아무것도 쓰지 않는다. 산출물은 전부 `~/.agent-factory/` 에 둔다.
- 훅은 어떤 경우에도 커밋을 막지 않는다(항상 exit 0). 실패는 `errors.jsonl` 로만 남긴다.

### 검증
- `capture-commit-session` 회귀 테스트 39건 추가. 훅을 자식 프로세스로 띄워 실제 hook JSON 을
  먹이고 큐 적재·skip 사유로 판정한다. 두 번 회귀했던 커밋 명령 판정(`git -C … commit`,
  개행 구분자)과 4중 가드, 열화 환경에서의 exit 0 계약을 케이스로 고정했다.
