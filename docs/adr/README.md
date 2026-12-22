# Architecture Manage 설계 결정

기록일은 문서를 작성한 날짜다. 채택은 설계 방향에 대한 합의를 뜻한다. 구현·배포 여부는 별도로 확인한다.

## 채택된 결정

| ID | 결정 | 상태 |
| --- | --- | --- |
| [ADR-001](ADR-001-extend-plugin.md) | 기존 Architecture Manage 플러그인을 확장한다 | 채택 |
| [ADR-002](ADR-002-agent-cli.md) | Agent와 로컬 CLI의 책임을 분리한다 | 채택 |
| [ADR-003](ADR-003-repository-records.md) | Git의 ADR 문서와 중앙 SQLite의 기록을 나눈다 | 채택 |
| [ADR-004](ADR-004-change-capture.md) | 기본 브랜치의 변경 조회와 검토 결과 저장을 분리한다 | 채택 |
| [ADR-005](ADR-005-c4-ownership.md) | C4 모델 복원과 ADR의 결정 이력을 독립적으로 관리한다 | 채택 |
| [ADR-006](ADR-006-unresolved-review-start.md) | 현행 판본이 모호해도 Review는 열고, 같은 프로젝트의 폐기는 확정한다 | 채택 |
| [ADR-007](ADR-007-har-write-features.md) | 스키마만 있던 HAR 기능을 보수적인 쓰기 명령으로 연다 | 채택 |
| [ADR-008](ADR-008-common-policy-split.md) | 공통 ADR을 상위 정책과 선택적 공통 결정으로 나눈다 | 채택 |

## HAR 인용 원칙

`adr-harness`와 `architecture-manage-plugin`은 독립된 프로젝트다. HAR은 여러 구현체가 참고할 수 있는 하네스 설계 기록이다. 플러그인 ADR에는 이 구현에서 선택한 방식과 이유를 적고, 관련 HAR은 소유 프로젝트와 ID로 본문에 인용한다. 인용만으로 공통 정책을 채택하거나 판본을 계승하지 않는다. HAR이 바뀌면 플러그인의 선택에 미치는 영향을 검토한 뒤 변경 여부를 결정한다.

## 검토 이력

2026-12-14의 초기 제안 세 건을 2026-12-22에 다시 검토했다. ADR-003과 ADR-004는 저장 및 변경 검토 방식을 수정해 채택했다. ADR-005는 원본과 이력의 관리 책임을 확정하고 C4 연결·이관 방식은 유예했다. 초기 제안 원문은 Git 커밋 `89a7183`의 `docs/adr/`에 보존되어 있다.

채택한 결정을 바꿀 때는 기존 이유를 보존하고 새 기록에서 대체 대상과 적용 범위, 효력일을 명시한다. 결정일을 모르면 기록일로 채우지 않는다.

## 이관 검사

저장소 루트에서 `plugins/architecture-manage-plugin/bin/har import --check --project architecture-manage-plugin --docs docs/adr`를 실행한다. 채택일과 효력일은 별개이며 확인되지 않은 효력일은 생략한다.
