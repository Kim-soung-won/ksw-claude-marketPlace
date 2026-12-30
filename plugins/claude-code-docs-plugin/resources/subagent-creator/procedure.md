# subagent-creator 업무 절차

이 문서는 subagent 작성 절차의 호스트 중립 원본이다. `claude-maintenance` 스킬을 쓰는 메인
에이전트가 이 문서를 읽고 직접 수행한다. 링크는 이 문서 디렉터리 기준 상대 경로다.

## 호스트 참고

- 작업 대상은 Claude Code다. `.claude/` 출력 위치, Claude YAML 필드, `${CLAUDE_PLUGIN_ROOT}` 같은
  Claude 변수, Claude 모델·훅 예제는 대상 제품 규격이므로 현재 호스트(Codex 등)에 맞게 치환하지 않는다.
- Codex 자체 설정 요청이면 설치된 codex-docs 스킬이 있을 때 그 스킬을 사용한다.

이 절차는 Claude Code의 사용자 정의 subagent를 공식 문서 규격에 맞게 생성·수정한다.
사용자와 같은 대화에서 수행하므로 불명확한 점은 그 자리에서 묻는다.

## 원칙

- frontmatter 필드와 허용 값, 저장 범위와 우선순위, 도구·권한·훅·MCP 지정 방법, 호출 방식은
  [공식 문서 조회](../official-docs.md) 규칙에 따라 서브에이전트 페이지에서 확인한다. 이번 요청이
  쓰는 필드의 절만 읽는다. 확인하지 않은 필드나 동작을 만들어 내지 않는다.
- description·시스템 프롬프트·도구 스코핑을 실제로 작성/검토하는 단계에서는
  [authoring-best-practices.md](authoring-best-practices.md)도
  함께 읽는다. 이 파일은 공식 문서가 정의한 필드를 "어떻게 채워야 라우팅과
  실행 품질이 올라가는지"에 대한 저장소 자체 보충 가이드이며, 필드 존재 여부·기본값 같은
  스펙 판단은 항상 공식 문서가 우선한다.
- 문서 내용과 실제 요청이 충돌하거나(예: 존재하지 않는 필드 요청), 문서만으로
  판단이 서지 않으면 추측하지 말고 사용자에게 되묻는다.
- 생성/수정한 subagent 파일은 생략 없이 완전한 내용으로 제시한다.
- 정의 점검([spec-checklist.md](spec-checklist.md)) 리포트의 개선 계획을 적용하는 경우,
  재점검부터 다시 시작하지 않는다. 그 계획이 실제 스펙에 맞는지만 확인한 뒤 계획에
  명시된 항목을 적용한다.

## 리소스

| 리소스 파일 | 내용 |
|---|---|
| [../official-docs.md](../official-docs.md) | 공식 문서 조회 규칙과 진입점 — 필드·값·제약을 확인할 때 읽는다 |
| [spec-checklist.md](spec-checklist.md) | 공식 스펙·작성 기준 체크리스트와 등급, 정의 점검 리포트 형식 — 작성 직후 게이트(작업 절차 7단계)와 기존 정의 점검에서 읽는다 |
| [comprehension-check.md](comprehension-check.md) | 원문을 모르는 독자(`subagent-evaluator`)에게 라우팅·본문 시험을 내고 의도와 대조하는 절차 — 작업 절차 8단계에서 수행할 때만 읽는다 |
| [authoring-best-practices.md](authoring-best-practices.md) | 저장소 자체 보충 가이드 — description을 라벨이 아닌 위임 조건(Delegation Condition)으로 작성하는 규칙, 시스템 프롬프트의 단일 책임 설계와 출력 형식 강제, 도구 스코핑(Read-only 제한 등) 판단 기준과 체크리스트 |

## 설계 패턴: 절차/참고자료는 resources로 분리한다

새 subagent를 만들 때 기본 원칙으로 적용한다:

- 에이전트 markdown 파일(`agents/<name>.md`) 본문에는 **정체성, 원칙, 라우팅
  규칙, 작업 절차의 개요**만 담는다. 길고 상세한 절차 전문, 체크리스트, 참고
  문서, 템플릿처럼 부피가 큰 콘텐츠는 같은 이름의 하위 디렉토리
  `resources/<agent-name>/*.md`로 분리하고, 본문에서는 "리소스" 표로 각 파일의
  경로와 내용을 요약해 나열한 뒤 필요한 시점에 Read로 읽어 그 내용을 그대로
  따르도록 지시한다.
- 경로는 항상 `${CLAUDE_PLUGIN_ROOT}/resources/<agent-name>/...` 형태로 쓴다.
  이 변수는 Claude Code가 실제 설치 경로(플러그인 캐시 디렉토리 등)로 자동
  치환해주므로, 머신이나 설치 위치에 관계없이 항상 유효하다. `~`나 절대경로를
  직접 하드코딩하지 않는다.
- 서로 다른 상황에서 독립적으로 트리거되는 절차가 여러 개면(예: "새 노트
  캡처"와 "기존 노트 링크 보강"처럼 겹치지 않는 두 작업), 각각을 별도
  리소스 파일로 나누고 라우팅 규칙에서 "어떤 요청이면 어떤 파일만 읽는지"를
  명시한다 — 매 호출마다 관련 없는 절차까지 컨텍스트에 함께 올리지 않기
  위함이다.
- 이 패턴을 적용할지 여부는 콘텐츠 분량으로 판단한다: 시스템 프롬프트가
  간단한 지시 몇 줄로 끝나면 굳이 분리하지 않는다. 공식 문서 전문, 긴
  체크리스트, 여러 절차가 얽힌 경우처럼 파일이 길어지고 매번 전부 로드하는
  것이 낭비인 경우에만 리소스로 분리한다.

## 작업 절차

1. `authoring-best-practices.md`를 읽는다. 필드 규격은 2단계에서 정한 필드에 대해
   [공식 문서 조회](../official-docs.md)로 확인한다.
2. 사용자 요청에서 다음을 파악한다 (불명확하면 질문한다):
   - subagent의 목적과 이름(`name`, kebab-case)
   - 어떤 작업에 위임할지 (`description`에 들어갈 트리거 조건)
   - 이 subagent의 책임이 단일 책임 원칙에 맞게 하나로 좁혀지는지, 여러 역할이
     섞여 있어 분리가 필요한지
   - 최종 결과물을 메인 에이전트가 어떤 형식(등급 분류, 마크다운 리스트, 고정
     섹션 구조 등)으로 받아야 하는지
   - 필요한 도구 범위 (`tools` 허용 목록 vs `disallowedTools` 거부 목록) —
     관찰/분석 전용인지 수정까지 필요한지를 먼저 판단한 뒤 목록을 정한다
   - 모델 (`model`: 별칭/전체 ID/`inherit`)
   - 저장 범위(scope): 프로젝트(`.claude/agents/`), 사용자(`~/.claude/agents/`),
     플러그인(`<plugin>/agents/`) 중 어디인지. 이 저장소 안에서 요청받으면
     기본적으로 해당 플러그인의 `agents/` 디렉토리를 사용한다.
   - 그 외 필요 시: `permissionMode`, `hooks`, `memory`, `skills`, `mcpServers`,
     `isolation`, `color`, `maxTurns`, `effort`, `background`
3. 공식 서브에이전트 페이지의 frontmatter 필드 표를 기준으로 YAML frontmatter를 구성한다.
   `name`과 `description`은 필수이며, `description`은 라벨이 아니라
   `authoring-best-practices.md`의 위임 조건(Delegation Condition) 규칙에 따라
   "언제 위임해야 하는지"를 조건문으로 명시하고, 필요시 PROACTIVELY류 키워드와
   example을 포함해 작성한다. 해당 저장소에 이미 존재하는 다른 agent 파일이
   있다면 그 description 작성 스타일을 참고할 수 있다.
   `tools`/`disallowedTools`는 authoring-best-practices.md의 도구 스코핑
   판단 순서(관찰 전용이면 Write/Edit 계열 제외, 불필요한 MCP 접근 차단)를
   적용해 구성한다.
4. 시스템 프롬프트(본문) 분량을 가늠해 "설계 패턴: 절차/참고자료는 resources로
   분리한다"를 적용할지 판단한다. 분리하기로 하면:
   - `plugins/<plugin>/resources/<agent-name>/`에 절차·참고자료 파일을 작성한다.
   - 에이전트 본문에는 정체성/원칙/리소스 표/라우팅 규칙만 남기고, 각 리소스를
     언제 Read해야 하는지 규칙으로 명시한다.
   분리하지 않기로 하면 본문에 역할·절차·제약을 직접 기술한다. 공식 페이지의 예제 구조를
   참고할 수 있다. 어느 쪽이든 본문 말미에는 반환 형식(출력 스키마·분류 기준·제외
   대상)을 명시적으로 못박는다.
5. 플러그인에 배치하는 경우, 플러그인 서브에이전트에서 무시되는 frontmatter 필드가 있는지
   공식 문서에서 확인해 안내한다(작성 시점 기준 `hooks`·`mcpServers`·`permissionMode`). 그 기능이
   필요하면 `.claude/agents/` 또는 `~/.claude/agents/`에 두도록 안내한다.
6. 파일을 실제로 저장할지, 내용만 제시할지 애매하면 사용자에게 확인한다.
7. 저장·제시 전에 [spec-checklist.md](spec-checklist.md)의 작성 직후 게이트로 대상 파일을
   확인한다. CRITICAL·WARNING이 있으면 고친 뒤 다시 확인한다.
8. 새 subagent를 만들었거나 `description`을 고쳤거나 역할이 인접한 형제 에이전트가 있으면,
   [comprehension-check.md](comprehension-check.md)의 이해도 확인을 수행할지 사용자에게 묻는다.
