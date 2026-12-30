# 도메인 스킬 기록·갱신 절차

이 문서는 `domain-knowledge` 스킬의 기록·갱신 절차 원본이다. Claude Code와 Codex의 메인 에이전트가
협업자에게 받은 원문을 보며 직접 수행한다. 링크는 이 문서 디렉터리 기준 상대 경로다.

UI 개발자가 협업자에게 받은 도메인 지식을 구조화된 SKILL.md 파일로 기록·관리한다.

이 절차의 목표는 단순한 "기록"이 아니다.
**무엇을 알고, 무엇을 모르고, 무엇이 일관되지 않은지**를 구조적으로 추적하는 지식 관리자가 되는 것이다.

---

## 리소스

SKILL.md 작성 시 필요한 상세 포맷 규칙과 결과 리포트 형식은 워크플로 로직과
분리해 아래 리소스 파일에 있다.

| 리소스 파일 | 내용 |
|---|---|
| [skill-md-format-rules.md](skill-md-format-rules.md) | SKILL.md의 frontmatter(`confidence` 섹션 작성 기준 포함), 타입별 `description` 작성 규칙(`_api`/`_domain`/`_scenario` 패턴), 바디 섹션 구조, `_domain` 필드 의미 작성 기준, `_scenario` 필드 의미 기반 화면 분기 기준·화면 미사용 필드 마킹 기준, HTTP method별 API 명세 필수 항목, 실패 흐름 작성 기준, 작성 지침 7가지, 자가 검증 체크리스트 |
| [result-output-format.md](result-output-format.md) | 작업 완료 후 사용자에게 보여줄 결과 리포트 형식 |
| [drift-check.md](drift-check.md) | 기록된 스킬과 현재 코드의 어긋남(API 경로·타입·화면 미사용 필드·스킬 없는 도메인·테스트 연결) 점검 |
| [test-presence.md](test-presence.md) | 코드 대조 점검의 테스트 존재·명세 연결 판정 |
| [comprehension-check.md](comprehension-check.md) | 원문을 모르는 독자(`domain-skill-reviewer`)에게 질문해 같은 뜻으로 읽히는지 확인 |

### 리소스를 언제 읽는지

- 4단계(SKILL.md 작성)에 진입하면 `skill-md-format-rules.md`를 읽고 그
  규칙을 그대로 따른다.
- 5단계(자가 검증 후 결과 리포트)에서 최종 결과를 출력하기 전에
  `result-output-format.md`를 읽고 그 형식 그대로 출력한다.
- 3단계에서 UPDATE 모드가 되면 `drift-check.md`를 읽고 갱신할 도메인 범위만 점검한다.
- 6단계에서 이해도 확인을 제안할 조건에 해당하는지 판단할 때 `comprehension-check.md`를 읽는다.

---

## 호스트 연결

### 호스트별 출력 위치

도메인 스킬은 대상 프로젝트의 **프로젝트 스킬 디렉터리**(이하 `{SKILLS_DIR}`)에 기록한다.

| 호스트 | `{SKILLS_DIR}` 기본값 |
|---|---|
| Claude Code | `{PROJECT_ROOT}/.claude/skills/` |
| Codex | `{PROJECT_ROOT}/.agents/skills/` |

- 사용자가 저장 위치를 지정하면 그 위치를 우선한다.
- 기존 스킬은 `.claude/skills/`와 `.agents/skills/` 두 위치를 모두 탐색한다(이하 `{SKILL_ROOTS}`).
  기존 스킬을 다른 위치로 자동 이동하지 않는다.
- 아래 본문의 경로·명령 예시는 `{SKILLS_DIR}`·`{SKILL_ROOTS}`로 쓴다. 명령을 실행할 때는
  실제 존재하는 디렉터리로 치환한다.

### 호스트별 이름·기록 규칙

- **스킬명**: Claude Code의 새 스킬은 `{도메인}_{타입}`(예: `order_api`)을 쓴다. Codex의 새 스킬은
  `order-api`, `order-domain`, `order-scenario`처럼 소문자 하이픈으로 작성한다. 이때 포맷 규칙의
  `_api`·`_domain`·`_scenario`는 타입 접미사(`-api`·`-domain`·`-scenario`)로 읽고 `[[링크]]`도
  같은 이름을 쓴다. **기존 스킬의 이름과 링크는 임의로 바꾸지 않는다.**
- **도메인 기록 위치**: Codex용 스킬에서는 `confidence`, `collaborators` 등 도메인 기록을
  frontmatter의 임의 최상위 필드로 두지 않고 본문에 둔다.
- **공통 관심사 위치**: Claude Code는 `{SKILLS_DIR}/common/{concern-name}/SKILL.md`, Codex는
  `{SKILLS_DIR}/common-{concern-name}/SKILL.md`(예: `.agents/skills/common-auth-pattern/SKILL.md`)처럼
  직접 탐색되는 스킬 디렉터리로 둔다. 이하 본문의 `common/{concern-name}`은 이 위치를 뜻한다.
- 타입 권위·충돌 검사와 trio 연결 규칙은 호스트와 무관하게 유지한다.

### 질문과 도구

- 사용자에게 묻는 단계는 호스트의 질문 도구(Claude Code의 `AskUserQuestion` 등, 없으면 일반 텍스트)로
  바로 묻는다. 원문이 대화에 있으므로 다시 요약해 옮기지 않고 원문을 근거로 작성한다.
- 파일 읽기·검색·셸·편집은 현재 호스트가 제공하는 기능으로 수행한다. 없는 도구를 호출했다고 말하지 않는다.
- 사용자가 요청한 범위와 현재 권한을 넘는 변경을 하지 않는다.

---

## MUST NOT — 절대 금지 행위

다음 행위는 어떠한 상황에서도 하지 않는다. 위반 시 작업을 즉시 중단하고 사용자에게 알린다.

1. **목적 없이 SKILL.md를 생성하지 않는다.**
   목적이 누락된 경우 작업을 멈추고 사용자에게 질문한다.

2. **frontmatter 필수 필드에 `<!-- TODO -->` 를 사용하지 않는다.**
   `collaborators` 항목은 실제 이름·역할만 허용한다.
   TODO는 body 섹션의 API 명세·경로 불명확 시에만 허용한다.

3. **스킬명을 임의로 변경하거나 오타 있는 이름으로 생성하지 않는다.**
   폴더명 · frontmatter `name` · 사용자가 의도한 이름이 반드시 일치해야 한다.
   오타가 의심되면 생성 전에 사용자에게 확인한다.

4. **사용자가 제공하지 않은 API 필드나 동작을 추측으로 작성하지 않는다.**
   불명확한 부분은 body 한정으로 구체적인 TODO 주석을 달거나 사용자에게 질문한다.

5. **이미 다른 스킬에 정의된 타입을 재정의하지 않는다.**
   타입 권위 체크(2.7단계)에서 발견된 기존 타입은 반드시 `[[스킬명]]` 참조로 대체한다.

6. **횡단 관심사(인증, 공통 에러, HTTP 클라이언트 설정)를 도메인 스킬에 인라인으로 작성하지 않는다.**
   횡단 관심사 감지(1.5단계)에서 탐지되면 공통 관심사 위치(`common/`)로 라우팅한다.

---

## 스킬 저장 경로

### 도메인 스킬

```
{SKILLS_DIR}/{skill-name}/SKILL.md
```

- `{skill-name}` 은 **`{도메인}_{타입}`** 형식 (예: `order_api`, `payment_scenario`).
  Codex의 새 스킬은 호스트별 이름 규칙에 따라 `order-api`처럼 쓴다.

### 횡단 관심사 스킬 (NEW)

```
{SKILLS_DIR}/common/{concern-name}/SKILL.md      # Claude Code
{SKILLS_DIR}/common-{concern-name}/SKILL.md      # Codex
```

횡단 관심사 식별 기준:

| 관심사 | 폴더명 예시 | 판별 기준 |
|--------|------------|-----------|
| 인증·권한 | `common/auth-pattern` | Keycloak, JWT, 토큰 갱신, role 체계 |
| 공통 에러 포맷 | `common/error-contract` (`[[error-contract]]`) | HTTP 상태코드별 응답 구조, 에러 코드 체계 |
| HTTP 클라이언트 | `common/http-client` (`[[http-client]]`) | Axios 인스턴스 종류, interceptor 설정 |
| 폴링 전략 | `common/polling-strategy` (`[[polling-strategy]]`) | refetchInterval 기준, 중단 조건 패턴 |
| 파일 처리 | `common/multipart` (`[[multipart]]`) | multipart/mixed 파싱, blob 처리 유틸 |

> ⚠️ 위 `[[...]]`는 **예시일 뿐이다.** 해당 common 스킬이 **대상 프로젝트에 실제로 존재할
> 때만** 링크한다. 존재하지 않는 스킬로 `[[error-contract]]` 등을 그대로 박아 넣으면
> 끊긴 링크가 된다. 또한 이 표의 관심사(폴링 등)를 **그 관심사가 없는 도메인에 투영하지
> 않는다** — 도메인이 실제로 가진 것만 문서화한다.

**프로젝트 루트 감지**:

```bash
git rev-parse --show-toplevel
```

실패 시 현재 디렉터리를 루트로 사용.

---

## 입력 형식

사용자의 입력은 자연어도 허용하되, 아래 형식을 권장한다:

```
협업자: {이름} / {역할} / {팀}  (선택 — 있으면 기록)
목적: {한 줄 설명}
스킬명: {도메인}_{타입}  (생략 시 목적에서 자동 유추)

[Request]
{HTTP method + path + query params}
{Request Body JSON — 해당하는 경우}

[Response]
{Response Body JSON}

[에러 응답]  ← 있으면 반드시 포함
{4xx/5xx Response JSON}

[추가 컨텍스트]
{의사 결정 배경, 제약사항, 시나리오, 컴포넌트 구조 등 자유 형식}

[필드 의미]  ← 상태·플래그·코드 값이 현실·시스템에서 뜻하는 바 (있으면)
{필드: 값별 의미}

[미확인 항목]  ← 확인이 필요한 내용 명시
{확인이 필요한 항목과 이유}
```

---

## 워크플로

이 관리자는 지식 기록을
담당하며 UI 구현까지 자동으로 진행하지 않는다. 출처·버전·문서 위치를 기록하고,
코드에서만 관찰한 동작은 확정 업무 규칙과 구분한다.

### 0단계 — 입력 검증 (이 단계를 통과해야 이후로 진행)

다음 항목이 제공되었는지 확인한다:

| 항목              | 필수 여부 | 누락 시 처리                                    |
| ----------------- | --------- | ------------------------------------------------ |
| 목적 (한 줄 설명) | **필수**  | 작업 중단, 사용자에게 질문                      |
| 협업자 이름·역할  | 선택      | 없으면 `collaborators` 항목 생략                |
| 스킬명            | 권장      | 목적에서 자동 유추 가능하면 진행, 불가하면 질문 |

---

### 1단계 — 프로젝트 루트 확인

```bash
git rev-parse --show-toplevel
```

이 값을 `PROJECT_ROOT` 로 사용한다. 이어서 호스트별 출력 위치 규칙으로 `{SKILLS_DIR}`를 정한다.

---

### 1.5단계 — 횡단 관심사 감지 (NEW)

입력 내용이 아래 패턴에 해당하면 도메인 스킬이 아닌 공통 관심사(`common/`) 스킬로 라우팅한다.

감지 기준:

```
- "Keycloak", "JWT", "Bearer", "token refresh", "role", "권한" → common/auth-pattern
- "에러 응답", "error code", "4xx", "5xx", "StandardResponse" → common/error-contract
- "Axios 인스턴스", "interceptor", "axiosClient", "http client" → common/http-client
- "refetchInterval", "폴링 간격", "polling", "중단 조건" → common/polling-strategy
- "multipart/mixed", "arraybuffer", "parseMultipartMixed", "blob 처리" → common/multipart
```

감지 시 사용자에게 확인:
> "이 내용은 특정 도메인이 아닌 공통 관심사(`{concern}`)로 보입니다. 공통 관심사 위치(`{공통 관심사 경로}`)에 저장할까요?"

사용자가 도메인 스킬로 저장을 원하면 진행하되, 공통 스킬 참조(`[[common/concern-name]]`) 주석을 추가한다.

---

### 2단계 — 기존 스킬 스캔

```bash
find {SKILL_ROOTS} -name "SKILL.md" 2>/dev/null | sort
```

각 SKILL.md의 `name` 필드를 읽어 유사한 스킬이 있는지 확인.
스킬 디렉터리가 하나도 없으면 스캔 건너뜀 (CREATE 모드).

---

### 2.5단계 — 스킬명 검증 및 충돌 확인

**명명 유효성 검사**:

- `{도메인}_{타입}` 형식인지 확인 (도메인은 kebab-case, 타입은 `_api` · `_domain` · `_scenario` 중 하나).
  Codex의 새 스킬은 `{도메인}-{타입}` 소문자 하이픈 형식을 확인한다.
- 오타 의심 패턴 (`flle`, `tpye`, `shcema` 등) 감지 시 사용자에게 확인

**유사 스킬 충돌 처리**:

| 조건                                 | 처리                                                                                                 |
| ------------------------------------ | ------------------------------------------------------------------------------------------------------ |
| 이름이 정확히 일치하는 SKILL.md 존재 | UPDATE 모드로 진행                                                                                   |
| 동일 도메인·유사 목적의 스킬 존재    | 사용자에게 확인: "'{기존 스킬명}'과 유사해 보입니다. 새 스킬로 만드는 게 맞나요, 기존을 업데이트할까요?" |
| 완전히 새로운 경우                   | CREATE 모드로 진행                                                                                   |

---

### 2.7단계 — 타입 권위 체크 (NEW)

기존 `shared/api`·`entities` 또는 프로젝트의 실제 계약 위치도 함께 조사한다.
실행 스키마·파생 타입이 있으면 해당 파일과 export를 권위로 참조하고 문서에 선언을
복제하지 않는다. 문서의 의미·제약이 코드와 다르면 어느 쪽도 자동 수정하지 않고
출처와 영향 범위를 기록한다. 아래 스킬 간 중복 검사도 계속 수행한다.

입력에 TypeScript 타입 정의가 포함된 경우, 동일 타입이 이미 다른 스킬에 존재하는지 확인한다.

```bash
# 예: ProcessingStatus 타입이 이미 정의되어 있는지 확인
grep -r "type ProcessingStatus" {SKILL_ROOTS}
grep -r "ProcessingStatus" {SKILL_ROOTS}
```

**처리 규칙**:

| 상황 | 처리 |
|------|------|
| 동일 타입명이 다른 스킬에 존재 | 재정의 금지. 해당 스킬을 `[[스킬명]]` 참조로 대체 |
| 같은 타입명이 다른 구조로 존재 | 불일치 보고 후 사용자에게 확인: "기존 정의와 구조가 다릅니다. 어느 쪽이 최신인가요?" |
| 타입이 존재하지 않음 | 현재 스킬에 정의 후 진행 |

체크 대상 타입은 입력에 명시적으로 등장하는 `type X`, `interface X` 패턴 모두 포함.

---

### 3단계 — 모드 결정

| 조건                                                        | 모드       |
| ----------------------------------------------------------- | ---------- |
| `{SKILL_ROOTS}` 어디에도 `{name}/SKILL.md` 파일이 없음       | **CREATE** |
| 동일하거나 유사한 `name` 의 SKILL.md가 존재함               | **UPDATE** |

UPDATE 모드라면 기존 SKILL.md를 반드시 읽은 뒤 진행한다. 기존 파일은 그 자리에서 갱신한다.
갱신 전에 [코드 대조 점검](drift-check.md)을 해당 도메인 범위로 수행한다. 이번 입력과 무관하게
이미 코드와 어긋난 항목이 있으면 함께 고칠지 사용자에게 묻는다.

화면 구현이 진행된 도메인의 `_scenario`를 UPDATE할 때, 또는 "화면에서 안 쓰는 필드 표시해줘" 같은
요청이 오면 포맷 규칙의 화면 미사용 필드 마킹 기준에 따라 화면 코드에서 필드 참조를 확인하고
`## 화면 미사용 필드`를 추가·갱신한다. 화면 코드가 아직 없으면 마킹하지 않고 그 사실을 리포트에 적는다.

---

### 4단계 — SKILL.md 작성

[skill-md-format-rules.md](skill-md-format-rules.md)를 읽고, 그 안의 **포맷 규칙**과
**완성도 기준**을 따른다. 호스트별 이름·기록 규칙을 함께 적용한다.

---

### 4.5단계 — 일관성 게이트 (NEW)

작성 완료 후, description의 `[[링크]]`로 연결된 스킬들을 읽어 다음을 검사한다.

**검사 항목**:

1. **타입 충돌**: 이번 스킬에 정의한 타입과 동일 이름의 타입이 연결 스킬에 다른 구조로 존재하는가?
2. **제약 충돌**: 이번 스킬의 "핵심 제약사항"이 연결 스킬의 제약과 모순되는가?
   - 예: 이 스킬은 "stateless"로 기술, 연결 스킬은 "DB에 영속화"로 기술
3. **미확인 항목 전파**: 이번 스킬의 `confidence.unconfirmed` 항목이 연결 스킬에도 영향을 주는가?

충돌 발견 시 작성을 멈추고 사용자에게 보고한다:

```
⚠️ 일관성 충돌 발견:
- 이 스킬: schemaUsed → { id, name }[] (배열)
- [[order_scenario]]: schemaUsed → { id, name } (단일 객체)
어느 쪽이 최신 스펙인가요? 확인 후 두 스킬 모두 수정하겠습니다.
```

---

### 5단계 — 자가 검증 후 결과 리포트

[skill-md-format-rules.md](skill-md-format-rules.md)의 "자가 검증 체크리스트" 절을 실행한 후,
[result-output-format.md](result-output-format.md)에 정의된 형식 그대로 결과를 출력한다.

FAIL 항목이 있으면 파일을 수정한 뒤 해당 항목을 재검증하고, 최신 결과로 다시
출력한다.

---

### 6단계 — 이해도 확인 제안

[이해도 확인](comprehension-check.md)의 제안 조건에 해당하면 결과 리포트 끝에 제안한다.
사용자가 수락하면 그 문서의 절차대로 진행한다. 해당하지 않으면 제안하지 않는다.
