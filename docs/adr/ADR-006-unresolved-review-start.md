---
id: ADR-006
topicId: review-anchor-resolution
scope:
  projectId: architecture-manage-plugin
status: Accepted
acceptedAt: 2026-12-22
recordedAt: 2026-12-22
decision: |-
  - **Review 시작과 채택을 분리한다.** 현행 판본이 모호하면 `review start`는 기준 판본(`base_revision_id`) 없이 Review를 열고 결과에 `needsReview: true`를 표시한다. 같은 질문과 범위의 기존 Review가 있으면 그 ID를 그대로 재사용한다. `sync apply`도 같은 동작을 따른다.
  - **`review adopt`는 모호한 상태에서 계속 거부한다.** 현행 판본을 확인하지 않은 자동 확정을 막기 위해서다. 원인을 원문으로 확인하고 해소한 뒤에 채택한다.
  - **같은 프로젝트의 폐기는 확정한다.** 효력일이 확정된 `retires` 판본이 선택되면 대상 결정의 selection은 `retired`다. `har context`는 이 결정을 전달 대상과 보류 목록에서 모두 뺀다. 폐기된 Topic에서 Review를 시작하면 기준 판본이 없는 새 검토로 열린다.
  - **폐기를 판단할 수 없으면 여전히 보류한다.** 폐기 판본의 효력일이 없거나 폐기 대상이 다른 결정으로도 대체됐으면 needs_review로 둔다.
---

# ADR-006 · 현행 판본이 모호해도 Review는 열고, 같은 프로젝트의 폐기는 확정한다

## 맥락

HAR 82건과 플러그인 구현을 대조한 결과 두 가지 문제가 확인됐다.

1. `har review start`는 시작 시점의 현행 판본을 기준으로 고정한다. 현행 판본을 하나로 정할 수 없으면 오류를 반환했다. 다음 경우가 해당한다.
   - 같은 Topic에 승인된 예외(`exceptionTo`)가 있음
   - 공통 결정을 FOLLOW·PIN으로 채택함
   - 같은 Topic에 ADR이 둘 이상 있음

   `sync apply`도 새 후보를 만들 때 같은 경로를 사용한다. 그래서 한 건이라도 실패하면 트랜잭션 전체가 롤백되고 검토 지점도 넘어가지 않았다. 승인된 예외는 재승인 없이 적용한다는 HAR-003과 맞지 않았다. 감지한 설계 후보를 빠짐없이 남긴다는 HAR-011·079의 목적과도 맞지 않았다.
2. 같은 프로젝트 안에서 `retires`로 폐기한 결정이 "폐기됨"으로 계산되지 않았다. 조회와 `har context`에서 계속 needs_review로 남았다. 폐기를 제대로 기록해도 Agent는 매번 수동 검토로 안내받았다. 이는 HAR-044와 맞지 않았다. 폐기를 계산하는 경로는 공통 결정의 FOLLOW 철회에만 있었다.

## 검토한 대안

- **모호하면 계속 시작을 거부한다:** 잘못된 기준이 고정될 위험은 없다. 대신 기록 자체가 사라지고, sync는 검토 지점을 넘기지 못해 같은 변경을 반복해서 다시 검토하게 된다.
- **모호하면 후보 중 하나를 기준으로 고른다:** Review는 열 수 있다. 하지만 HAR-082가 금지한 임의 선택이 되고, 재개할 때 비교 기준이 틀어진다.
- **폐기를 공통 FOLLOW 철회와 같은 방식으로만 계산한다:** 프로젝트 자체 ADR의 폐기를 표현할 경로가 없어 HAR-044를 충족하지 못한다.

## 예상 결과

예외나 공통 채택이 있는 Topic에서도 설계 후보와 대화 원문을 즉시 남길 수 있다. sync는 검토 지점을 정상적으로 넘긴다. 기준 판본이 없는 Review는 재개할 때 `changed` 비교를 할 수 없다. 그래서 Agent가 `har review show`의 needsReview를 보고 원문을 직접 대조해야 한다.

폐기 후 같은 Topic에 새 ADR을 채택하면 그 Topic에는 ADR이 둘이 된다. 그러면 이후 Review는 needsReview로 열린다. Topic당 ADR 여러 건과 세부 범위를 다루는 방식은 별도로 정한다.

## 구현과 검증

- 모호한 경우의 시작 처리: `tools/har/review.go`의 `start`와 `current`
- 폐기 계산: `tools/har/query.go`의 `resolve`와 `tools/har/context.go`의 `contextSummary`
- 회귀 테스트: `tools/har/integration_test.go`의 `TestRetiredWithinProject`와 `TestAmbiguousReviewStart`
- Agent 안내: `skills/adr-analysis/SKILL.md`와 `skills/adr-management/references/record.md`

## 재검토 조건

기준 판본 없이 열린 Review가 오래 해소되지 않고 쌓이면 재검토한다. 세부 범위 지원으로 모호함의 대부분이 사라지는 경우에도 시작 시점에 후보 판본 목록을 함께 고정하는 방식을 검토한다.

## 관련 근거

[ADR-002](ADR-002-agent-cli.md) · [ADR-004](ADR-004-change-capture.md) · [Review 기록 절차](../../plugins/architecture-manage-plugin/skills/adr-management/references/record.md)

[결정 목록](README.md)
