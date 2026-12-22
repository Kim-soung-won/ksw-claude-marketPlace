# Architecture Manage 설계 결정

기록일은 문서를 작성한 날짜다. 채택은 설계 방향에 대한 합의를 뜻한다. 구현·배포 여부는 별도로 확인한다. 제안은 검토 중인 선택지다.

| ID | 결정 | 상태 |
| --- | --- | --- |
| [ADR-001](001-extend-plugin.md) | 기존 Architecture Manage 플러그인을 확장한다 | 채택 |
| [ADR-002](002-agent-cli.md) | Agent와 로컬 CLI의 책임을 분리한다 | 채택 |
| [ADR-003](003-repository-records.md) | 프로젝트 ADR 원본을 Git 저장소에서 관리한다 | 제안 |
| [ADR-004](004-change-capture.md) | 커밋과 작업 재개 시 변경 누락을 검사한다 | 제안 |
| [ADR-005](005-c4-ownership.md) | ADR과 C4의 원본 및 변경 이력을 분리한다 | 제안 |
| [ADR-006](006-unresolved-review-start.md) | 현행 판본이 모호해도 Review는 열고, 같은 프로젝트의 폐기는 확정한다 | 채택 |
| [ADR-007](007-har-write-features.md) | 스키마만 있던 HAR 기능을 보수적인 쓰기 명령으로 연다 | 채택 |
| [ADR-008](008-common-policy-split.md) | 공통 ADR을 상위 정책과 선택적 공통 결정으로 나눈다 | 채택 |

## 검토 순서

로컬 동기화는 ADR-002와 ADR-004를 함께 검토한다. 원본과 참조의 경계는 ADR-003과 ADR-005를 함께 검토한다. 이 목록의 번호는 학습용 예시와 독립적이다.

채택한 결정을 바꿀 때는 기존 이유를 보존하고 새 기록에서 대체 대상과 적용 범위, 효력일을 명시한다. 결정일을 모르면 기록일로 채우지 않는다.
