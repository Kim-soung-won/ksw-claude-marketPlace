# Architecture Manage

Claude Code와 Codex에서 C4 모델과 아키텍처 설계 결정 기록을 다룬다. 두 호스트가 같은 스킬과 실행 파일을 사용한다.

| 요청 예시 | 진입점 |
|---|---|
| 코드에서 시스템과 배포 구성을 모델링해 줘 | [c4-modeling](skills/c4-modeling/SKILL.md) |
| 구현 변경을 기존 C4 모델에 반영해 줘 | [syncing-c4-model](skills/syncing-c4-model/SKILL.md) |
| 이 시점에 유효한 ADR과 선택 이유를 확인해 줘 | [adr-analysis](skills/adr-analysis/SKILL.md) |
| 기본 브랜치의 설계 변경을 검토하고 후보를 남겨 줘 | [adr-management](skills/adr-management/SKILL.md) |

C4 모델 해석은 c4-schema-reader 에이전트가 맡는다.

## C4와 ADR의 역할

C4 모델은 지금 구현된 구조를, ADR은 그 구조를 정한 과정과 이력을 담는다. ADR에 등록된 프로젝트에서는 결정·미결 질문·용어의 원본이 ADR이고, 등록되지 않은 프로젝트에서는 모델 파일의 `designIntent`에 기록한다. C4 요소의 `adrs`에는 [기준](resources/adr-links.md)에 따라 관련 ADR의 ID와 이유만 적는다. 요소가 많으면 `group`으로 묶음 이름을 적는다. C4 Modelizer 앱은 두 필드를 유지하지만 아직 화면에 표시하지 않는다.

모델은 작업 중에 고치고 병합 뒤에 한 번 더 확인한다. 어느 커밋까지 확인했는지는 모델 파일의 `verifiedCommit`에 남긴다. ADR 검토 지점은 C4 확인 완료를 의미하지 않는다. C4 Modelizer 앱은 이 값을 가져오기·편집·내보내기에서 그대로 유지한다.

## 용어와 식별자

ADR은 아키텍처 설계 결정을 담은 문서다. HAR은 이 하네스 자체의 결정을 구분하던 ADR 번호다. 소문자 `har`는 실행 명령이다. 기존 `ADR-001`, `HAR-001` 등 세 자리 이상 순번은 유지한다. 신규 문서는 `har id`로 발급한 22자 URL 안전 UUID를 그대로 사용한다. ID는 중앙 DB 전체에서 고유하며 대소문자를 구분한다. 예시 번호를 다른 프로젝트에 재사용하지 않는다.

## 실행 경로

Claude Code는 활성 플러그인의 bin을 Bash 도구 PATH에 추가한다. 명령 예시는 `har`로 표기한다. Codex와 일반 셸에서는 동봉한 bin/har의 절대 경로를 사용할 수 있다. 조회용 고정 명령만 스킬 권한 목록에 포함했다. 실제 허용은 호스트 정책에 따른다.

## ADR 시작하기

동봉한 bin/har는 macOS Apple Silicon용이다. Git 변경 분석에는 Git이 필요하다. 다른 환경에서는 Markdown을 직접 확인한다. C4 검증기는 기존대로 Node.js로 실행한다.

ADR 관리는 프로젝트별로 명시적 승인을 받는다. 단순 개발이나 명명에 등록이 필요하지 않다. 설계 사건이 발생했거나 직접 관리를 요청했을 때만 등록을 제안한다. 거절은 저장하지 않으며 해당 세션의 해당 프로젝트에서는 공통 용어·네이밍 지원만 유지한다. [등록 판단](skills/adr-management/SKILL.md#프로젝트별-등록-판단)은 Agent 지침이다. CLI 쓰기 명령을 직접 실행하면 프로젝트가 등록될 수 있다.

1. 승인한 대상 프로젝트에 `.architecture/project.yaml`을 두고 `projectId: inventory`처럼 고유하고 안정적인 ID를 정한다. 새 프로젝트에서는 `har id`로 생성할 수 있다. 같은 프로젝트를 다른 경로에서 열 때도 ID를 유지한다.
2. 대상 프로젝트에서 플러그인의 bin/har를 실행한다. 최초 구축에는 `har init`을 사용한다. 기존 v2·v3 DB는 `har backup 새파일경로` 후 `har init`으로 이관한다. 분리 관계를 포함한 형식(user_version 4)은 22개 테이블이다. 프로젝트 전용 용어나 외부 코드 예외가 남아 있으면 변환을 보류한다. 병합할 이전 백업은 복사본을 먼저 이관한다.
3. 기존 문서는 [이관 절차](skills/adr-management/references/import.md)에 따라 `har import --check --docs docs/adr`로 검사하고 채택된 문서만 가져온다. 새 결정은 [검토 및 채택 절차](skills/adr-management/references/record.md)를 따른다. 프로젝트에는 채택한 Markdown을 두고 비공개 검토 대화는 개인 SQLite에 보관한다.

```sh
har --doctor
har init
har status
har review list
```

DB를 분리하려면 모든 명령에 동일한 HAR_DB 환경 변수를 설정한다. 기본 DB는 사용자 설정 디렉터리의 architecture-manage-plugin/adr.sqlite3이다. 패키지에 개인 DB나 사용자 프로젝트의 결정 기록을 포함하지 않는다.

## 작업에 맞는 ADR 탐색

`har context`는 요청할 때 프로젝트에 유효한 결정을 주제와 함께 조회한다. [조회 지침](skills/adr-management/references/context.md)에 따라 Agent가 탐색 시점과 범위를 정한다. 기존 `alwaysRead`는 무시한다. 여러 프로젝트가 함께 지키는 규칙은 ADR로 만들지 않고 표준 문서로 관리한다.

## 지원 범위

HAR에서 설계한 기능은 아래 명령으로 기록한다. 테이블이 있다는 이유로 직접 SQL을 실행하지 않는다. 사용법은 [기록 절차](skills/adr-management/references/record.md)와 [부가 기록](skills/adr-management/references/knowledge.md)을 따른다.

| 기능 | 관련 HAR | 명령 | 남은 제약 |
|---|---|---|---|
| 결정 일부 분리 | 047, 080 | [extractedFrom 기록](skills/adr-management/references/record.md), history, --revision | 원본 판본이 있는 DB가 필요하다. 이력 복원은 ID를 보존하는 백업을 사용한다. |
| 세부 범위(화면·모듈) 결정과 부분 대체 | 003, 037, 043, 082 | `review start --area`, scope 세부 키, `supersedes` details.scope | 세부 범위·부분 대체가 얽힌 Topic은 자동으로 적용 범위를 계산하지 않고 needsReview로 알린다 |
| 파생 프로젝트 분기(PIN) | 052 | `reference fork`, `reference list` | 분기 기록은 지울 수 없다 |
| 예전 공통 ADR 조회 | 075 | `common list`, `reference list` | 새로 만들거나 채택하도록 안내하지 않는다. 명령과 저장된 기록은 남아 있다 |
| C4 요소의 ADR 참조 | 038 | [참조 기준](resources/adr-links.md), `schema/check-adr-links.mjs` | 적힌 참조만 검사하며 빠진 참조는 Agent가 찾는다 |
| 설계 대안의 독립 기록과 다른 프로젝트 검토 조회 | 064~070, 072 | `alternative add`, `alternative history`, `review show`의 alternatives | Agent가 설계와 맥락을 대조해 재검토 대안을 기록하고 근거와 예외 사유를 사후 안내한다 |
| 판단 교정과 오귀속 ADR 삭제 | 017, 071, 074, 077 | `correction add`, `correction list`, `correction delete-adr` | 다른 기록이 참조하는 ADR은 삭제할 수 없다 |
| 장애·실험 근거 | 004, 014, 029, 040 | `evidence add`, `review show`, ADR 조회의 evidence | 근거 수정·삭제는 지원하지 않는다 |
| 용어 사전과 명명 점검 | 015, 016, 054~062, 073 | `term add`, `term domain`, `term code`, `term find` | 프로젝트 설정 없이 동작하고 프로젝트를 등록하지 않는다. 코드의 이름을 자동으로 훑어 점검하지는 않는다 |
| 작업 위치·Remote 대조, 개발 시작일, 프로젝트 시간대 | 003, 051, 063 | project.yaml의 `timeZone`·`startedOn`, 쓰기 명령의 warnings(신규 프로젝트 등록 포함), `context`·`sync scan`의 projectRegistered, `context`의 startedOn | 한 번 고정한 시간대·시작일은 CLI로 바꾸지 않는다 |
| 역방향 관계와 관련 속성 조회 | 031, 032, 048 | ADR 조회의 referencedBy·reviews·evidence | 의존 결정의 영향 판단은 Agent와 개발자가 한다 |
| 기기 간 DB 병합과 복원 | 019 | `backup`, `merge --from`, `merge --check` | 충돌이 있으면 전체를 보류한다. 한쪽 기기에서 정리한 뒤 다시 병합한다 |

구현 방향을 바꾼 판단은 저장소의 [설계 결정](../../docs/adr/README.md)에 남긴다.

## 변경 검토

[Git 검토 절차](skills/adr-management/references/sync.md)에 따라 관리 스킬을 실행할 때 기본 브랜치의 변경을 확인한다. Agent가 실제 변경과 기존 검토를 대조하고 CLI가 필요한 검토와 지점을 함께 저장한다. Git 훅과 상시 프로세스는 설치하지 않는다. 원격을 자동으로 가져오지 않으므로 검사 범위는 로컬에 있는 커밋까지다. 개발자가 직접 내린 결정과 검토에 필요한 근거를 구분한다.

## CLI 개발

[Go 소스, SQLite 스키마와 테스트](tools/har/README.md)를 플러그인 안에 함께 둔다. 플러그인 루트에서 `./tools/har/build.sh`를 실행하면 `bin/har`와 의존성 고지 파일이 갱신된다. 동봉한 실행 파일을 그대로 사용할 때는 Go 설치가 필요 없다.
