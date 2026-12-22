# subagent 정의 스펙 체크리스트

subagent 정의(.md)가 공식 스펙과 저장소 작성 기준을 지키는지 확인하는 기준이다.
링크는 이 문서 디렉터리 기준 상대 경로다.

이 체크리스트는 두 시점에 쓴다.

| 시점 | 쓰임 |
|---|---|
| 작성 직후 게이트 | [subagent 작성 절차](procedure.md)로 정의를 만들거나 고친 뒤, 제시·저장 전에 대상 파일 하나를 확인한다. FAIL이면 고친 뒤 다시 확인한다. |
| 정의 점검 | 사용자가 기존 정의의 스펙 문제를 물을 때 메인 에이전트가 읽기 전용으로 수행하고 아래 리포트로 보고한다. 사용자가 수정을 요청할 때만 작성 절차로 고친다. |

## 근거 문서 읽기

항목의 판정 근거는 [subagent-docs/index.md](subagent-docs/index.md)의 라우팅 표가 가리키는
하위 문서와 [authoring-best-practices.md](authoring-best-practices.md)다. 대상 정의가 실제로 쓰는
필드에 해당하는 문서만 읽는다(예: `tools`·`hooks`를 쓰면 capabilities.md, `model`·저장 범위는
scope-and-fields.md). 문서에 없는 규칙을 추측해 이슈로 등록하지 않는다.

## 점검 대상 수집 (정의 점검)

파일 경로나 이름이 주어지면 그 파일만, 아니면 아래 범위를 모두 수집한다.

```bash
git rev-parse --show-toplevel 2>/dev/null || pwd
find . -path "*/.claude/agents/*.md" 2>/dev/null
find ~/.claude/agents -name "*.md" 2>/dev/null
find . -path "*/plugins/*/agents/*.md" 2>/dev/null
```

## A. Frontmatter 스펙

| 항목 | 검사 내용 |
|------|----------|
| 필수 필드 | `name`, `description`이 존재하는가 |
| `name` 형식 | 소문자+하이픈 kebab-case인가. 같은 범위 내 다른 파일과 이름이 충돌하지 않는가 |
| `tools`/`disallowedTools` | 나열된 도구명이 실재하는가, MCP 패턴(`mcp__server`, `mcp__server__*`) 문법이 올바른가 |
| `model` | 문서가 허용하는 별칭·전체 모델 ID·`inherit` 중 하나인가 |
| `permissionMode` | 지원되는 값인가. 플러그인 `agents/` 안의 파일이면 로드 시 무시된다 |
| `hooks`/`mcpServers` | 플러그인 subagent라면 로드 시 무시된다 — 선언돼 있으면 죽은 설정이다 |
| `color` | 지원되는 색 중 하나인가 |
| 존재하지 않는 필드 | 문서에 없는 frontmatter 키를 쓰지 않았는가 |

## B. Description 위임 조건 (authoring-best-practices.md 1절)

| 항목 | 검사 내용 |
|------|----------|
| 라벨 여부 | "~하는 에이전트" 한 줄로 끝나지 않고 "~할 때 사용/위임하라" 조건문이 있는가 |
| 트리거 구체성 | 실제 사용자 발화·작업 시점 기준으로 조건이 쓰였는가 |
| 선제적 호출 | 선제 위임이 필요한 성격인데 그런 표현이 없는가 |
| example | 트리거 상황을 보여주는 example이 최소 1개 있는가 |
| 부정 경계문 | 형제 에이전트명·배제 도메인을 부정문으로 description에 넣지 않았는가 |

## C. 시스템 프롬프트 (authoring-best-practices.md 2절)

| 항목 | 검사 내용 |
|------|----------|
| 단일 책임 | 서로 다른 성격의 작업이 한 프롬프트에 섞여 있지 않은가 |
| 출력 형식 | 반환 형식이 메인 에이전트가 추가 파싱 없이 쓸 수 있을 만큼 명시돼 있는가 |

## D. 도구 스코핑 (authoring-best-practices.md 3절)

| 항목 | 검사 내용 |
|------|----------|
| 관찰 전용 여부 | 파일 수정이 필요 없는 역할인데 `tools` 생략으로 Write/Edit이 열려 있는가 |
| 불필요한 MCP/Bash | 프롬프트에서 쓰지 않는 MCP 서버나 넓은 셸 접근이 열려 있는가 |
| 명시적 선택 | `tools` 생략이 의도적 선택인지 단순 누락인지 |

## 등급

| 등급 | 기준 |
|------|------|
| CRITICAL | 스펙 위반으로 오작동·설정 무효화가 생긴다 — 필수 필드 누락, `name` 충돌, 없는 도구명·잘못된 MCP 패턴, 지원되지 않는 `model`, 플러그인 subagent의 `hooks`/`mcpServers`/`permissionMode`, 위임 조건을 읽을 수 없는 라벨형 description |
| WARNING | 라우팅·실행 품질이 떨어진다 — example 부재, 부정 경계문, 선제 호출 표현 부재, 책임 혼재, 반환 형식 미지정, 관찰 전용인데 Write/Edit 열림 |
| SUGGESTION | 개선 여지 — `color` 미지정, 리소스 분리 여지, 선택 필드 활용 여지 |

작성 직후 게이트에서는 CRITICAL과 WARNING을 FAIL로 보고 고친다. SUGGESTION은 사용자에게 알린다.

## 정의 점검 리포트 형식

```
## Subagent 정의 점검

검토 범위: {파일 1개 / 전체} — {n}개 파일

### CRITICAL ({n}건)
| 파일 | 항목 | 내용 | 근거 문서 |

### WARNING ({n}건)
| 파일 | 항목 | 내용 | 근거 문서 |

### SUGGESTION ({n}건)
| 파일 | 항목 | 내용 |

### 개선 계획
1. `{파일}` — {필드}: {before} → {after}

> 수정을 원하면 요청하세요. subagent 작성 절차로 개선 계획을 적용합니다.
```

이슈가 없으면 표 대신 "이상 없음"과 확인한 파일 목록을 적는다.
description이 의도대로 읽히는지는 스펙 문제가 아니다. 그것은
[이해도 확인](comprehension-check.md)으로 확인한다.
