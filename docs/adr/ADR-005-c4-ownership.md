---
id: ADR-005
topicId: model-ownership
scope:
  projectId: architecture-manage-plugin
status: Accepted
acceptedAt: 2026-12-22
recordedAt: 2026-12-14
decision: |-
  플러그인은 시스템 구조를 C4 모델에서 관리하고 설계 선택과 대체 이력은 ADR에서 관리한다. C4 모델을 가져오거나 복원·삭제해도 그 작업만으로 ADR을 채택·철회·삭제하거나 적용 범위를 바꾸지 않는다. C4 요소 연결 없이도 ADR을 기록하고 조회할 수 있어야 한다.
---

# ADR-005 · C4 모델 복원과 ADR의 결정 이력을 독립적으로 관리한다

## 맥락

C4 모델은 designIntent.decisions에 결정과 이유를 담을 수 있다. 과거 모델을 복원할 때 결정 이력까지 함께 되돌리면 A에서 B로 전환했다가 다시 A를 선택한 이유를 잃을 수 있다.

## 초기 제안에서 바뀐 점

모델 안에 모든 결정을 함께 두면 파일 하나로 전달하기 쉽다. 하지만 구조를 A에서 B로 바꿨다가 A로 복원할 때, B를 선택하고 철회한 경위까지 과거 상태로 되돌릴 위험이 있다. 모델 복원 후 실제 설계 방향까지 바뀌었다면 별도로 Review를 열어 판단한다.

## 유예한 사항

기존 `designIntent.decisions`의 원문과 ID는 유지한다. 프로젝트·모델·요소 ID로 연결하는 방식, 기존 결정을 ADR 후보로 대조하고 이관하는 절차, 양방향 조회와 동기화 시점은 아직 정하지 않았다. C4 Modelizer에서 결정 이력을 표시하거나 모델을 다시 가져오는 흐름을 설계할 때 중복과 연결 단절을 함께 검토한다.

## 설계 근거

- adr-harness의 HAR-038에서 ADR 적용 범위를 C4 요소와 독립적으로 정의한다는 원칙을 참고했다.
- [C4 모델 스키마](../../plugins/architecture-manage-plugin/schema/c4-model.schema.json) · [ADR 저장 방식](ADR-003-repository-records.md)

[결정 목록](README.md)
