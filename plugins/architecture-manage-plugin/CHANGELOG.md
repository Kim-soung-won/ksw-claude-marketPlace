# Changelog — architecture-manage-plugin

## [0.11.1] - 2026-12-30

### 변경
- 미뤄 둔 설계 질문을 다시 꺼낼 때 주제와 현재 동작, 정할 것을 예시와 함께 먼저 설명한다.
- 대안과 근거를 설명한 Agent의 답변도 Review에 전문으로 남기고, 채택 전에 빠진 발화와 다시 볼 대안을 확인한다.
- 원격이 없는 저장소에서 기본 브랜치를 정하는 방법을 추가하고, Git 변경 검토를 마치지 못하면 알린다.
- 검토나 ADR 작성에서 구현으로 넘어갈 때 새 이름을 공통 용어 사전에서 조회한다.

`decision-map`에서 실제로 사용한 세션을 분석해 찾은 문제를 보완한다.

## [0.11.0] - 2026-12-30

### 추가
- C4 요소의 `adrs`에 그 요소를 바꿀 때 다시 봐야 하는 ADR의 ID와 이유를 적는다. 연결 기준과 고치는 시점을 `resources/adr-links.md`에 두고 C4·ADR 스킬에서 따른다.
- `schema/check-adr-links.mjs`가 없는 ADR, 채택되지 않았거나 대체·폐기된 ADR을 가리키는 참조를 찾는다. 빠진 참조는 찾지 못한다.
- C4 요소의 `group`에 묶음 이름을 적는다. 검증기가 `adrs`와 `group`의 형식을 확인한다.

### 변경
- 공통 ADR을 새로 만들거나 채택하도록 안내하지 않는다. 여러 프로젝트의 규칙은 표준 문서에 두고, 설계에 영향을 주면 프로젝트의 ADR에 이유를 남긴다. 기존 명령과 기록은 유지한다.
- C4 모델에서 DB 같은 데이터 저장소를 가장 아래 단계로 두고 테이블을 컴포넌트로 넣지 않는다.
- C4 Modelizer 앱이 `verifiedCommit`, `adrs`, `group`을 가져오기·편집·내보내기에서 유지한다.

## [0.10.0] - 2026-12-26

### 추가
- C4 모델 파일에 `verifiedCommit`을 둔다. 모델 전체를 코드와 대조한 기본 브랜치의 커밋이며 검증기가 형식을 확인한다.
- `syncing-c4-model`에 병합 뒤 확인 절차를 추가하고 ADR의 Git 변경 검토에서 이어서 수행한다.
- ADR에 등록할 때 C4 `designIntent`의 결정·미결 질문·용어를 하나씩 확인받아 옮기는 절차를 추가한다.

### 변경
- C4 모델에는 구현된 구조만 담는다. 채택했지만 구현하지 않은 구조는 넣지 않는다.
- ADR에 등록된 프로젝트에서는 결정·미결 질문·용어를 `designIntent`에 새로 쓰지 않고 ADR에 기록한다. 구조를 바꾸거나 이유를 설명하기 전에 ADR을 조회한다.
- `c4-schema-reader`가 모델의 확인 커밋을 알린다.

## [0.9.4] - 2026-12-26

### 변경
- `adr-analysis`에서 조사하던 중 전제나 제약이 바뀐 설계 상담으로 이어지면 `adr-management`로 전환해 Review에 기록하도록 안내한다. Codex가 서버 증설 상담에서 조회 스킬만 읽고 기록을 남기지 않던 문제를 보완한다.

## [0.9.3] - 2026-12-24

### 수정
- `har review show`와 `har review resume`이 Review에 연결된 대안을 alternatives로 반환한다. 같은 대안을 다른 이름으로 다시 저장하지 않도록 등록 전 확인 절차에 반영했다.

## [0.9.2] - 2026-12-24

### 변경
- 개발자가 정하지 않은 설계 선택은 관련 구현 전에 추천안과 함께 묻는다. 미등록 프로젝트에서는 등록 여부와 같은 응답에서 묻는다.
- 열린 Review의 결정을 보완하는 요구는 같은 Review와 ADR에 통합하고, 별도 대안을 비교해 따로 결론 낼 질문만 분리한다.
- 함수·API 계약이나 동작을 바꾸는 결정은 호출부가 하나여도 프로젝트 전체 범위로 연다.
- 개발자가 Agent의 앞선 설계 판단을 바로잡으면 같은 턴에 교정으로 기록한다. 조회 스킬에서 시작한 대화도 기록으로 전환한다.

## [0.9.1] - 2026-12-24

### 변경
- 프로젝트 등록은 명시적 승인 후 진행한다. 거절은 저장하지 않고 같은 세션에서 해당 프로젝트에 공통 용어·네이밍 지원만 제공한다.
- 코드 변경이 없는 설계 상담에서 단순 탐색과 구체적인 검토를 구분한다. 검토가 시작되면 현재 세션에서 첫 질문까지 관련 원문만 선별하며 원본 위치를 저장하지 않는다.

## [0.9.0] - 2026-12-24

### 추가
- 기존 ADR에서 분리한 항목을 extractedFrom으로 기록한다. 분리 당시 판본의 소속을 검사하고 양방향 조회에 분리 항목과 원본 판본 ID를 표시한다.
- SQLite v4는 테이블 22개를 유지한다. 기존 v2·v3 DB는 백업한 후 har init으로 이관한다.

## [0.8.3] - 2026-12-24

### 변경
- adr-management 설명에 기능 구현 시 새 함수나 응답 필드를 만드는 경우를 명시하고, 첫 수정 전 공통 용어와 동사를 확인하도록 안내했다.

## [0.8.2] - 2026-12-24

### 수정
- `har term` 명령이 프로젝트 설정 없이 동작한다. 설정 없는 저장소에서도 공통 사전을 조회하며, 용어를 등록해도 프로젝트가 DB에 생기지 않는다.
- 명명·용어 조회만 하는 작업에서는 Git 변경 검토(sync)를 실행하지 않는다. 작업 시작 3단계의 관리 작업 범위를 명시했다.
- `har context`와 `har sync scan`이 projectRegistered를 반환한다. DB에 없는 프로젝트에 처음 쓰기 전에는 개발자에게 등록을 확인하고, 첫 쓰기가 프로젝트를 등록하면 warnings로 알린다.
- 용어 조회가 실패해도 다른 프로젝트 ID를 빌리거나 SQLite를 직접 읽지 않도록 안내했다.

## [0.8.1] - 2026-12-23

### 변경
- 동기화 방향과 가져오기·내보내기, 변경 적용과 확정, 검증과 참·거짓 판단의 명명 기준을 정리했다.
- 저장은 save를 기본으로 하고 영속성이나 저장 위치가 중요할 때 persist와 store를 선택하도록 안내했다.
- edit, set, update, change의 선택 기준과 구체적인 업무 동사를 우선하는 예시를 추가했다.
- 활성화는 activate를 기본으로 하고 재활성화 전용 절차가 있을 때만 reactivate를 쓰도록 정했다. 보관 해제와 복원은 unarchive와 restore로 구분했다.
- 동사 사전에 deactivate, archive, purge를 추가하고 hardDelete와 purge를 삭제 방식과 보존 종료 목적에 따라 구분했다.
- 동사 사전에 새 대상 생성과 기존 대상 편입을 구분하는 기준을 추가했다. 생성 위치가 중요한 경우의 명명 예시도 포함했다.
- 대상 삭제와 관계 해제를 구분하고, 호출자가 삭제 방식을 선택할 수 있을 때만 softDelete와 hardDelete를 사용하도록 안내한다.

## [0.8.0] - 2026-12-23

### 변경
- Agent가 ADR 탐색 시점과 분량을 정한다. `har context`는 요청 시 유효한 결정을 조회한다. 기존 alwaysRead 필드만 고치면 새 판본을 만들지 않는다.
- 공통 원칙은 `har common list`에서 분류로만 표시한다. 기존에 표시만으로 적용되던 원칙은 자동 승계되지 않는다. 프로젝트가 계속 따르기로 한 항목만 명시적으로 follow한다.
- 공통 사전 전환으로 SQLite 형식이 3으로 바뀌었다. 기존 DB는 백업 후 `har init`으로 이관한다. 프로젝트 전용 용어나 코드 예외가 남아 있으면 이관이 중단된다.
- 동사 선택 지침과 약어 역검색을 추가했다. 재검토할 대안은 저장 후 선별 이유를 알린다.

## [0.7.0] - 2026-12-22

### 추가
- 플러그인만 복사해 CLI를 다시 빌드할 수 있도록 Go 소스, SQLite 스키마, 테스트와 빌드 스크립트를 tools/har에 포함했다.
- 프로젝트 ADR과 HAR을 조회하는 adr-analysis와 검토·채택·개정을 담당하는 adr-management를 추가했다.
- macOS Apple Silicon용 bin/har와 의존성 고지를 포함했다. 중앙 SQLite에 판본, 관계와 검토 근거를 보존한다.
- 기본 브랜치의 Git 변경을 분석하고 후보와 검토 지점을 함께 저장한다. Git 훅을 설치하지 않는다.
- `har context`로 작업 전에 적용되는 결정과 `alwaysRead` 대상을 확정 판본 기준으로 조회한다.
- `har import --check`로 기존 ADR Markdown의 이관 호환성을 롤백 검사하고, 이관 절차(references/import.md)를 추가했다.
- 세부 범위 결정: scope에 화면·모듈 키를 둘 수 있고 `review start --area key=value`로 세부 범위 Review를 연다. `supersedes`의 details.scope로 부분 대체를 기록한다. 이런 Topic은 needsReview로 보수적으로 계산한다.
- 공통 ADR을 상위 정책(`policy: true`, 등록 없이 모든 프로젝트에 적용하고 항상 전달)과 선택적 공통 결정(follow한 프로젝트만)으로 나눴다. `har common list`로 공통 ADR과 이 프로젝트의 적용 상태를 조회한다. 신규 프로젝트 절차가 시작할 때 공통 ADR을 보여 준다.
- `har reference follow|fork|list`로 공통 결정 채택과 파생 프로젝트 분기(PIN)를 등록한다. 고정한 원본 결정은 파생 프로젝트 ADR에서 대체·폐기할 수 있다.
- `har evidence add`로 실험·장애 근거를 필수 항목과 함께 Review·판본·대안에 연결한다.
- `har alternative add|history`로 설계 대안을 독립 기록하고 다른 프로젝트의 검토 이력까지 조회한다.
- `har correction add|list|delete-adr`로 판단 교정을 남기고, 승인된 오귀속 ADR만 교정 근거와 함께 삭제한다.
- `har term add|domain|code|find`로 공통 우선 용어 사전, 구성 단어, 약어, 코드값과 프로젝트 예외를 관리한다.
- project.yaml의 `timeZone`·`startedOn`을 DB에 고정해 효력일 계산과 `har context`에 쓰고, 작업 위치·Git 원격이 다른 프로젝트와 겹치면 경고한다.
- ADR 조회에 역방향 관계(referencedBy)와 상대 결정의 현재 상태, 같은 Topic의 Review, 판본 근거 요약을 포함했다.
- `har merge --from`으로 다른 기기의 백업을 병합한다. 같은 문서의 독립 이관은 하나로 보고, 충돌이 있으면 전체를 보류한다.
- 검토 절차에 영역별 복원 인터뷰, 확인 표, 업무 규칙 분리, 응급 롤백, 발견 이전 발화, 의존 결정 검토 단계를 추가했다.

### 변경
- ADR 스킬이 `har`를 PATH에서 직접 호출한다. PATH에 없을 때만 스킬 기준 `../../bin/har`를 쓴다. 조회 명령(common·reference·correction list, alternative history, term find 포함)만 `allowed-tools`로 허용한다.
- HAR·ADR 용어와 순번·22자 ID 체계를 스킬에 정의했다. `-`로 시작하는 22자 ID를 옵션으로 해석하던 문제를 고쳤다.
- 현행 판본이 모호한 Topic(승인된 예외, 공통 채택, 여러 ADR)에서도 `review start`와 `sync apply`가 실패하지 않고 기준 판본 없이 Review를 열어 `needsReview`를 표시한다. `adopt`는 거부하되, 세부 범위이거나 기존 결정을 supersedes·retires·exceptionTo로 명시한 새 ID의 ADR만 허용한다.
- 같은 프로젝트에서 효력이 확정된 `retires`의 대상을 `retired`로 계산한다. 조회·`har context`·Review 시작이 영구 보류 대신 폐기로 처리한다.
- README에 HAR 기능별 명령과 남은 제약을 밝혔다. alwaysRead 단독 변경도 새 판본으로 남긴다.
- C4 스킬의 검증기 경로를 대상 프로젝트의 `.claude/schema/`에서 플러그인의 `schema/`로 바꿨다. c4-schema-reader를 쓸 수 없으면 같은 절차 문서를 직접 따른다.

## [0.6.0] - 2026-09-28

### 변경
- c4-schema-reader 업무 절차를 호스트 중립 원본 `resources/c4-schema-reader/procedure.md`로 옮겼다.
  Claude 에이전트 본문과 Codex 에이전트가 모두 이 문서를 직접 읽는다.
- Codex 에이전트 템플릿(`codex/agents/c4-schema-reader.json`)은 Claude frontmatter에서 생성한다
  (`scripts/generate-codex-agents.js`). 설명·sandbox를 따로 손으로 쓰지 않는다.
- 스킬의 스키마 경로 규칙(`.claude/schema`)과 Codex용 `codex/runtime.md`는 그대로 유지한다.

## [0.5.2] - 2026-09-28

- Codex `interface.shortDescription`이 글자 수로 잘려 단어 중간에서 끊기던 것을 요약문으로 교체했다.
- `c4-modeling` 스킬의 질문 규칙을 호스트 중립 표현(호스트의 질문 도구)으로 바꿨다.

## [0.5.1] - 2026-09-14

### 변경
- 세 진입점(c4-modeling·syncing-c4-model·c4-schema-reader)의 description 트리거를
  `C4`·`JSON` 전문용어 밖으로 넓혔다 — `아키텍처 다이어그램`·`시스템 구조도`·
  `서비스 구성도`(+`서비스 연결도`) 자연어 동의어를 세 곳 모두에 심고, 의도를 가르는
  동사(생성=만들다/그리다, 갱신=동기화/반영, 읽기=파악/설명)를 각자 긍정 트리거로 보강했다.

## [0.5.0] - 2026-09-14

### 변경
- 스킬·검증기의 리소스 경로 표기를 `<플러그인 루트>/schema/` → `.claude/schema/`로
  통일하고, `validate.mjs` 사용법·에러 메시지도 같은 경로로 맞췄다.
- `c4-modeling` — 입력 형식을 `argument-hint` frontmatter로 옮기고, 선택지형 질문을
  `AskUserQuestion`으로 묻도록 명시했다.
- `syncing-c4-model` — `allowed-tools`에 `Bash(python3 -m json.tool *)`를 추가하고,
  형제 스킬·에이전트 참조를 `.claude/` 경로로 정리했다.

### 제거
- `c4-briefing` 스킬 — 브리핑 역할을 `c4-schema-reader` 에이전트 직접 호출로 대체하고
  래퍼 스킬을 제거했다.

## [0.4.0] - 2026-09-10

- Codex 카탈로그와 공통 스킬 배포 지원.
- Codex 실행 규약·에이전트 등록 또는 스킬 호출 경로 정리.

형식: [Keep a Changelog](https://keepachangelog.com/ko/1.1.0/) · 버전: [SemVer](https://semver.org/lang/ko/)

이 플러그인의 `version` 은 사용자 측 `/plugin marketplace update` 가 갱신을 인식하는 유일한
키다. patch 는 커밋 시 pre-commit 훅이 자동으로 올리고, minor·major 는 직접 올린다 — 판단
기준과 기록 방법은 루트 [README](../../README.md#버전과-changelog) 참고.

## [0.3.0] - 2026-09-10

구조 개편 — 소스코드 전용 생성 에이전트와 문답 전용 스킬을 하나의 대화형 모델링
스킬로 통합하고, 스키마 권위 소스를 번들 JSON Schema + 검증기로 옮겼다.

### 추가
- `c4-modeling` 스킬 — 메인 세션 안에서 대화로 C4 JSON을 만들어 완성한다. 개발자뿐
  아니라 기획자·디자이너·고객 등 페르소나별 입력 언어를 C4 개념으로 번역하며, 지정한
  자료(코드·기획서·API 스펙·인프라 설정)를 세션에서 직접 읽어 초안을 만들고 대화로
  채운다. 매 턴 `designIntent`(결정·이유·용어·미결·범위밖)를 1급 자산으로 함께 기록한다.
- `schema/c4-model.schema.json` + `schema/validate.mjs` — 앱 코드(`c4ModelFile.ts`)에서
  생성된 JSON Schema를 스키마의 **단일 진실 소스**로 번들하고, id 고유성·계층 참조·
  connection 동일 레벨·deployment 3계층 부모·`designIntent.why` 강제까지 기계 검증한다.
- `syncing-c4-model/reference.md` — 동기화 스킬 전용 스키마 참조.

### 변경
- `syncing-c4-model` — 검증을 눈으로 하지 않고 번들 `validate.mjs`로 기계 검증하도록
  절차를 고쳤다. 전체 재생성·신규 생성은 `c4-modeling` 스킬에 위임한다.

### 제거
- `c4-schema-generator` 에이전트 — 소스코드 분석 생성 역할을 `c4-modeling` 스킬의
  "자료 읽기" 단계로 흡수했다.
- `/c4-interview` 스킬 — 문답식 모델링을 `c4-modeling` 스킬로 통합했다.
- `resources/c4-model/schema-spec.md` — 스펙 권위 소스를 `schema/`(생성된 JSON Schema)로
  옮기고, 사람용 요약은 `skills/c4-modeling/reference/schema-spec.md`로 이관했다.

## [0.2.1] - 2026-09-04

### 변경
- `c4-schema-generator` — 분석 근거를 애플리케이션 소스코드로 단정하지 않도록 확장.
  IaC(Terraform 등)·docker-compose·Helm 차트·k8s 매니페스트만 있는 저장소도 대상으로
  판별하며, 유형별 근거 수집 규칙(compose services, Terraform resource → 관리형 서비스
  매핑, Chart dependencies·probe → healthCheck 등)을 추가했다. 배포 정의만으로 내부
  구현을 알 수 없는 앱 컨테이너는 technology를 추측하지 않고 분석 한계로 보고한다.

## [0.2.0] - 2026-09-04

### 에이전트
- `c4-schema-generator` — 소스코드 프로젝트를 구조 파일 위주로 분석해 C4 Modelizer
  schemaVersion 2 flat JSON을 생성한다. 노드별 technology 카탈로그 id·healthCheck 후보
  추출, 레이어드 흐름 position 배치를 포함한다.
- `c4-schema-reader` — 기존 C4 모델 JSON을 읽고 스키마 검증·참조 무결성 확인 후,
  상위 에이전트가 후속 작업 컨텍스트로 바로 쓸 수 있는 아키텍처 브리핑을 반환한다 (읽기 전용).

### 스킬
- `/c4-interview` — 개발자와 다중 턴 질의응답으로 C4 JSON을 점진적으로 채우는 인터뷰
  모델링. 매 턴 저장·커버리지 표·다음 질문 루프.
- `syncing-c4-model` — 코드 수정 중 아키텍처 영향 변경(노드·외부 의존성·통신·기술 스택·
  컴포넌트 변화)이 생기면 같은 턴에 C4 JSON을 증분 동기화한다.

### 리소스
- `resources/c4-model/schema-spec.md` — schemaVersion 2 flat 스키마·technology 카탈로그·
  position 배치·healthCheck·검증 체크리스트의 **단일 소스 스펙**. 에이전트·스킬 본문에
  중복 기술하던 스펙(구 syncing-c4-model/reference.md 포함)을 이 파일로 통합했다.

## [0.1.0] - 2026-09-04

플러그인 신설 — 매니페스트(`plugin.json`)와 마켓플레이스 등록만 포함한 빈 골격.
