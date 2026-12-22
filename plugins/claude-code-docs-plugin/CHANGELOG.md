# Changelog — claude-code-docs-plugin

## [0.7.0] - 2026-12-22

### 제거
- 공식 문서 사본을 삭제했다: `subagent-docs/`, `skill-docs/`, `skill-best-practices/`, `mcp-docs/`,
  `claude-code-hooks` 스킬. 받아 온 시점이 기록되지 않아 낡아도 드러나지 않았고, 필요한 페이지 하나를
  조회하는 것보다 컨텍스트를 더 썼다.
- `claude-skill-creator`·`hook-manager`·`mcp-server-creator` 에이전트와 Codex 템플릿을 삭제했다. 격리할
  이유가 문서 사본을 품는 데 있었으므로, 사본이 빠진 뒤에는 `claude-maintenance` 스킬로 메인에서 직접 수행한다.

### 추가
- `resources/official-docs.md`: 공식 문서 조회 규칙(설치 버전 확인, 공식 도메인 한정, 페이지 직접 열기,
  미확인 규격 구분, 근거 링크)과 주제별 진입점.

### 변경
- 서브에이전트·스킬·훅·MCP 작성 절차와 스펙 체크리스트가 규격을 공식 문서에서 확인하도록 바꿨다.
  저장소 규약(자격 증명 평문 금지, 기존 설정 병합, 경로 변수, 사용자 구성 명령 미실행 등)은 유지했다.

## [0.6.0] - 2026-12-22

### 제거
- `subagent-creator` 에이전트(Claude 정의·Codex 템플릿)를 제거했다. subagent 작성은 결과를 대화에서
  바로 확인·수정해야 하므로 `claude-maintenance` 스킬로 메인 에이전트가 직접 수행한다.
  절차 원본 `resources/subagent-creator/procedure.md`는 유지한다.

### 변경
- `subagent-evaluator`를 원문을 모르는 독자로 다시 설계했다. 정답 없이 받은 라우팅 시험(에이전트
  description 목록 + 요청 문장)과 본문 시험(정의 경로 + 과제)에 문서만 근거로 답하고, 판정·개선안은
  내지 않는다. 도구는 `Read, Grep, Glob`로 좁혔다.
- 기존 evaluator의 스펙 검사를 `resources/subagent-creator/spec-checklist.md`로 옮겼다. 작성 직후
  게이트와 기존 정의 점검(메인에서 읽기 전용)에 쓰며, 매번 문서 전부를 읽던 강제 대신
  `subagent-docs/index.md` 라우팅을 따른다.
- 메인 쪽 이해도 확인 절차 `resources/subagent-creator/comprehension-check.md`를 추가했다. 의도를 아는
  메인이 시험과 정답을 만들고, 독자의 답과 대조해 다르게 읽히거나 판단할 수 없는 문구를 고친다.
- `claude-maintenance` 스킬 업무 표, subagent-cost-auditor·hook-manager·mcp-server-creator·
  claude-skill-creator 절차의 역할 안내를 새 구조에 맞췄다.

## [0.5.0] - 2026-09-28

### 변경
- 6개 에이전트(claude-skill-creator, hook-manager, mcp-server-creator, subagent-cost-auditor,
  subagent-creator, subagent-evaluator)의 업무 절차를 호스트 중립 원본
  `resources/<agent>/procedure.md`로 옮겼다. Claude 에이전트 본문, Codex 에이전트,
  `claude-maintenance` 스킬이 모두 이 문서를 직접 읽는다.
- Codex 에이전트 템플릿(`codex/agents/*.json`)은 Claude frontmatter에서 생성한다
  (`scripts/generate-codex-agents.js`). 설명·sandbox를 따로 손으로 쓰지 않는다.
- 이 플러그인의 호스트 적용 규칙(대상 규격은 Claude Code 그대로 유지 등)을 각 절차의
  "호스트 참고" 절로 옮기고 `codex/runtime.md`를 삭제했다.

## [0.4.0] - 2026-09-10

- Codex 카탈로그와 공통 스킬 배포 지원.
- Codex 실행 규약·에이전트 등록 또는 스킬 호출 경로 정리.

형식: [Keep a Changelog](https://keepachangelog.com/ko/1.1.0/) · 버전: [SemVer](https://semver.org/lang/ko/)

이 플러그인의 `version` 은 사용자 측 `/plugin marketplace update` 가 갱신을 인식하는 유일한
키다. patch 는 커밋 시 pre-commit 훅이 자동으로 올리고, minor·major 는 직접 올린다 — 판단
기준과 기록 방법은 루트 [README](../../README.md#버전과-changelog) 참고.

## [0.3.2] - 2026-08-06

CHANGELOG 도입 기준선이다. 이 버전까지의 변경 내역은 `git log -- plugins/claude-code-docs-plugin/` 에 있다.
아래는 0.3.2 시점에 이 플러그인이 제공하는 것이다.

### 에이전트
- `claude-skill-creator` — SKILL.md 를 공식 규격에 맞게 생성·검토
- `subagent-creator` — 서브에이전트 정의 생성·수정
- `subagent-evaluator` — 기존 정의의 스펙 준수 진단(리포트만)
- `subagent-cost-auditor` — 정의의 컨텍스트 비용·위임 입도 감사(유지/스킬 전환/삭제 판정)
- `hook-manager` — hook 설정 작성·수정·스코프 판단
- `mcp-server-creator` — MCP 서버 연결·구성

### 스킬
- `claude-code-hooks` — hook 이벤트·matcher·종료코드·구조화 출력 기준 문서
- `claude-code-jsonl` — 세션 JSONL 위치·구조·파싱 규칙·이벤트 분류
