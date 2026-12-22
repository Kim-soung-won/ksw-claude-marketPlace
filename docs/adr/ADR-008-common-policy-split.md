---
id: ADR-008
topicId: common-adr-kinds
scope:
  projectId: architecture-manage-plugin
status: Accepted
acceptedAt: 2026-12-22
recordedAt: 2026-12-22
decision: |-
  1. 공통 ADR 머리말에 `policy: true`를 두면 상위 정책이다. 판본마다 원문에 저장되므로 개정으로 지정·해제하고 이력이 남는다. 프로젝트 소유 ADR에는 쓸 수 없다.
  2. 상위 정책은 등록 없이 모든 프로젝트의 적용 후보가 된다(`origin: policy`). alwaysRead가 없어도 `har context`로 항상 전달한다.
  3. 상위 정책에서 벗어나려면 프로젝트 ADR에 supersedes(대체), retires(이 프로젝트에서 제외), exceptionTo(예외)를 명시한다. 공통 ADR은 수정하지 않는다.
  4. 상위 정책이 있는 Topic의 프로젝트 Review는 FOLLOW와 같이 needsReview로 연다. 채택은 기존처럼 거부하되, 세부 범위이거나 기존 결정과의 관계(supersedes·retires·exceptionTo)를 명시한 새 ID의 ADR은 허용한다. 0.7.0 작업 중 세부 범위 지원과 함께 넣었던 "새 ID면 모호해도 채택 허용"을 이 조건으로 좁혔다.
  5. `har common list`로 공통 ADR 전체와 종류, 이 프로젝트의 적용 상태와 관계를 조회한다. 신규 프로젝트 절차는 이 목록으로 시작한다.
---

# ADR-008 · 공통 ADR을 상위 정책과 선택적 공통 결정으로 나눈다

## 맥락

HAR-003은 "상위 정책을 먼저 확인하고 승인된 범위에만 예외를 적용한다"고 정했다. HAR-075는 "선택적으로 채택하는 공통 결정"을 FOLLOW로 따른다고 정하면서, 상위 정책의 적용은 별도로 확인한다고 했다. 두 종류를 구분한 것이다.

0.7.0 구현에는 FOLLOW만 있었다. 모든 공통 ADR이 `reference follow`로 등록해야 적용됐다. 그래서 새 프로젝트는 공통 원칙 없이 백지에서 시작했다. 공통 ADR 목록을 볼 명령도, 시작할 때 고르는 절차도 없었다.

## 검토한 대안

- 모든 공통 ADR을 기본 적용: 선택적으로 채택한다는 HAR-075와 맞지 않고, 취향에 가까운 공통 결정까지 강제된다.
- 상위 정책을 별도 테이블로 관리: 지정 이력을 원문 판본과 따로 관리해야 한다. 원문의 머리말 필드로 두면 import·adopt·병합 경로를 그대로 쓴다.
- 프로젝트 생성 시 상위 정책을 자동 FOLLOW: 이후 새로 지정된 정책이 기존 프로젝트에 적용되지 않는다.

## 결과

- 상위 정책 지정은 모든 프로젝트에 즉시 영향을 준다. 지정과 해제는 개발자의 명시적 승인으로만 한다(HAR-007).
- HAR-003의 "신규 프로젝트 여부는 실제 개발 시작일로 판단"은 정책 적용 대상을 가르는 데 쓰지 않는다. 기준이 HAR에도 정해지지 않아 모든 프로젝트에 적용하고, 필요하면 새 결정으로 정한다.
- 판정은 SQL 함수 `adr_flag`가 판본 원문의 머리말을 읽어 한다. 스키마는 바꾸지 않았다.

## 구현과 테스트

`tools/har`의 corpus.go(검증, `adr_flag`), effective_candidates.sql(policy 후보), context.go(항상 전달, 철회), review.go(needsReview, 채택 조건), common.go(`common list`). 테스트는 features_test.go의 TestPolicyAndOptionalCommon이다. 등록 없는 적용, 프로젝트 소유 policy 거부, 목록 상태, follow, 관계 없는 채택 거부, supersedes 대체, 다른 프로젝트 유지, retires 제외, follow한 공통 결정의 대체를 확인한다.
