---
id: ADR-005
topicId: model-ownership
scope: architecture-manage-plugin
status: proposed
recordedAt: 2026-12-14
---

# ADR-005 · ADR과 C4의 원본 및 변경 이력을 분리한다

## 맥락

C4 모델은 designIntent.decisions에 결정과 이유를 담을 수 있다. 과거 모델을 복원할 때 결정 이력까지 함께 되돌리면 A에서 B로 전환했다가 다시 A를 선택한 이유를 잃을 수 있다.

## 결정 제안

구조의 원본은 C4 모델에, 결정과 대체 이력의 원본은 ADR에 둔다. 프로젝트·모델·요소 식별자로 연결한다. 기존 designIntent는 원문과 ID를 보존하고 ADR 후보로 대조한다. 모델 가져오기만으로 ADR을 삭제하거나 채택하지 않는다.

## 검토한 대안

결정을 모두 모델에 포함하면 파일 하나로 전달하기 쉽지만 여러 모델이 공유하는 결정의 편집과 복원 기준이 모호해진다.

## 예상 결과

모델을 복원해도 결정 이력을 따라갈 수 있다. 요소 삭제와 이름 변경으로 연결이 끊길 수 있어 재연결 절차가 필요하다. 오프라인 요약에는 원본 ID와 기준 시점을 포함한다.

## 재검토 조건

같은 모델 재가져오기에서 ADR이 중복되거나 과거 모델 복원 후 최신 결정의 연결을 복원할 수 없으면 참조 체계를 재검토한다.

## 관련 근거

[ADR-003](003-repository-records.md) · [C4 모델 스키마](../../plugins/architecture-manage-plugin/schema/c4-model.schema.json)

[결정 목록](README.md)
