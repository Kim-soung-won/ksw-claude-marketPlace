---
id: ADR-007
topicId: har-write-features
scope:
  projectId: architecture-manage-plugin
status: Accepted
acceptedAt: 2026-12-22
recordedAt: 2026-12-22
decision: |-
  각 기능을 `har`의 하위 명령으로 연다. 계산이 모호한 곳에서는 자동으로 판정하지 않고 사람의 확인을 요구한다.

  1. **세부 범위.** scope에 projectId 외 키를 허용한다. 세부 범위가 있는 판본과, details.scope로 부분 대체된 결정은 조회·`context`에서 needsReview로 둔다. 범위가 겹치는지 계산하는 규칙은 HAR에도 확정되지 않았다. 그래서 잘못 적용하기보다 확인을 요청한다. 새 세부 범위 ADR은 기존 결정이 있는 Topic에서도 `--expect` 없이 채택할 수 있다. 모호한 Topic에서 새 ID로 채택하는 조건은 ADR-008에서 좁혔다.
  2. **분기 고정.** `reference fork`는 스키마의 fork_policy가 고른 판본만 PIN한다. 파생 프로젝트가 고정한 원본 결정을 supersedes할 때는 프로젝트 간 관계 금지의 예외로 둔다.
  3. **오귀속 삭제.** 판본 삭제 트리거의 `correction_for`는 프로세스 안의 승인 목록에 있는 ADR에만 교정 ID를 돌려준다. `correction delete-adr`만 이 목록을 채운다. 같은 ADR ID를 `--confirm`에 다시 써야 하고, 다른 기록이 참조하면 거부한다. 트리거는 교정이 올바른 프로젝트의 같은 Topic 판본을 가리키는지도 검사한다.
  4. **병합.** `merge`는 백업 DB를 붙여 한쪽에만 있는 행을 더한다. 같은 문서를 따로 이관해 원문과 효력이 같은 판본은 하나로 본다. 이를 가리키는 행의 판본 ID도 바꿔 적는다. 충돌이 하나라도 있으면 전체를 롤백하고 목록만 반환한다. Review는 완료 쪽을 우선하고, 상태가 같으면 빈 사유만 채운다. workspace는 기기마다 다른 값이므로 옮기지 않는다.
  5. **시간대·시작일.** project.yaml의 값은 처음 기록할 때 DB에 고정한다. 이후 달라지면 경고만 한다. 이미 저장된 효력일을 다시 계산하지 않기 위해서다.
---

# ADR-007 · 스키마만 있던 HAR 기능을 보수적인 쓰기 명령으로 연다

## 맥락

0.7.0 작업 중 HAR 82건과 대조한 결과, 스키마에는 있으나 CLI·스킬이 없는 기능이 여럿이었다. 세부 범위, FOLLOW·PIN, 대안, 교정, 근거, 용어, 시간대·작업 위치, 역방향 조회, 기기 간 병합이 해당한다. Agent는 이 기능들을 Review 발화로만 남기거나 미지원이라고 알려야 했다. 직접 SQL을 쓰면 판본 불변 트리거와 검증을 우회할 위험이 있었다.

## 검토한 대안

- 세부 범위를 겹침 규칙으로 자동 계산: 화면·모듈 키의 의미가 프로젝트마다 달라 오판 위험이 커서 보류했다.
- 병합 충돌 시 한쪽 우선(최근 기록 우선): HAR-019는 상충하는 근거를 잃지 않을 것을 요구한다. 기기 시각도 믿을 수 없어 기각했다.
- 오귀속 삭제를 위해 트리거 제거: 판본 보존 원칙 전체를 약하게 만들어 기각했다.

## 결과

- 쓰기 명령은 `allowed-tools`에 넣지 않아 매번 승인을 받는다. 조회 명령(reference·correction list, alternative history, term find)만 허용했다.
- 세부 범위가 많은 프로젝트에서는 needsReview가 늘어난다. 범위 계산 규칙을 정하면 새 결정으로 대체한다.
- 병합 충돌은 사람이 한쪽 기기에서 정리해야 한다.

## 구현과 테스트

`tools/har`의 project.go, reference.go, evidence.go, alternative.go, correction.go, glossary.go, merge.go에 구현했다. 테스트는 integration_test.go(TestProjectSettings, TestNarrowScope, TestReferences)와 features_test.go(근거·역방향 조회, 대안, 교정 삭제, 용어, 두 기기 병합, 같은 문서 독립 이관)에 있다.
