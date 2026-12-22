---
id: ADR-002
topicId: execution-boundary
scope:
  projectId: architecture-manage-plugin
status: Accepted
acceptedAt: 2026-12-15
recordedAt: 2026-12-14
decision: |-
  CLI는 변경 수집, 변경 경로와 의존성 차이에 따른 규칙 기반 분류, 후보 저장, 중복 제거, 검증과 재실행을 담당한다. Agent는 대화 중 확인한 근거를 즉시 저장하고, 후보를 해석해 필요한 질문과 ADR 초안을 작성한다. 초기 CLI는 별도 모델 API나 상시 프로세스 없이 동작하도록 한다.
---

# ADR-002 · Agent와 로컬 CLI의 책임을 분리한다

## 맥락

Agent 세션은 예고 없이 종료될 수 있다. 파일 변경은 다시 찾을 수 있어도 대화에만 나온 선택 이유는 코드만으로 확정하기 어렵다.

## 검토한 대안

스킬만 사용하면 설치가 간단하지만 호출되지 않은 작업의 기록이 빠질 수 있다. 상시 실행기는 세션 밖에서도 분석할 수 있으나 별도 실행 환경과 비용 관리가 필요하다.

## 예상 결과

분류 결과는 검토 후보이며 기술 도입의 목적이나 정책 채택을 확정하지 않는다. 세션이 끊겨도 저장한 후보를 다시 읽을 수 있다. Agent가 꺼진 동안에는 의미 분석이 지연되고, CLI 설치와 버전 호환성 관리가 필요하다. 저장 전 사라진 대화는 복구할 수 없다.

## 재검토 조건

다음 세션까지 분석을 미루는 것이 배포에 영향을 주거나 여러 장치에서 미결 후보 공유가 필요해지면 실행 방식을 재검토한다.

## 관련 근거

[ADR-001](ADR-001-extend-plugin.md) · [기존 Node 검증기](../../plugins/architecture-manage-plugin/schema/validate.mjs)

[결정 목록](README.md)
