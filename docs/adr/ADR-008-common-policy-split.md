---
id: ADR-008
topicId: common-adr-kinds
scope:
  projectId: architecture-manage-plugin
status: Accepted
acceptedAt: 2026-12-22
recordedAt: 2026-12-23
effectiveFrom: 2026-12-23
decision: |-
  공통 ADR의 policy 표시는 공통 원칙을 식별하는 데만 사용한다. 공통 원칙과 일반 공통 결정은 모두 프로젝트의 명시적 FOLLOW로 채택한다. Agent는 업무에 따라 탐색 시점과 범위를 정한다. har context는 요청할 때 유효한 프로젝트 결정을 조회하며 alwaysRead에 따라 선별하지 않는다.
---

# ADR-008 · 공통 원칙의 분류와 프로젝트 채택을 분리한다

## 맥락과 개정 이유

2026-12-22의 초기 구현은 공통 원칙을 모든 프로젝트에 적용하고 작업 전에 전달했다. 같은 주제의 미채택 원칙도 검토를 보류하게 했고, 전달 설정만 바뀌어도 Review의 기준 판본과 차이가 생겼다. 프로토타입에서는 Agent가 별도 지시 없이 관련 기록을 찾아 활용하는지 관찰한다.

## 2026-12-23 개정

- 공통 원칙을 구분할 수 있도록 `har common list`의 kind를 유지한다. 프로젝트 소유 ADR에는 `policy: true`를 허용하지 않는다. 분류만으로 참조를 만들거나 Review에 관계를 요구하지 않는다.
- 선택한 공통 결정의 최신 유효 판본 추종, 분기 시 PIN, 승인된 예외와 효력 검사는 유지한다. 기존 자동 적용 항목에는 소급하여 FOLLOW를 만들지 않는다.
- 기존 원문을 보존한다. 폐지된 alwaysRead만 바뀌면 새 판본을 만들지 않는다. 전체 목록을 의무적으로 읽는 방안은 작업마다 불필요한 조회를 유발하므로 채택하지 않았다.

## 근거와 확인

adr-harness의 HAR-003, HAR-075, HAR-076, HAR-080을 참고했다. [탐색 지침](../../plugins/architecture-manage-plugin/skills/adr-management/references/context.md)과 TestContext, TestPolicyAndOptionalCommon에서 구현을 확인한다. 초기 결정은 Git 커밋 b0c69e1에 보존돼 있다.
