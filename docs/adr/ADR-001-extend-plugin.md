---
id: ADR-001
topicId: plugin-boundary
scope:
  projectId: architecture-manage-plugin
status: Accepted
recordedAt: 2026-12-14
decision: |-
  기존 architecture-manage-plugin을 ADR 관리의 확장 지점으로 채택한다. 변경 감지 결과는 공유하되 C4 갱신과 ADR 검토의 처리 결과를 각각 관리한다. 첫 적용 대상은 이 플러그인 자체의 설계 기록이다.
---

# ADR-001 · 기존 Architecture Manage 플러그인을 확장한다

## 맥락

코드 변경에 따른 C4 갱신이 누락되어 사용자가 직접 갱신을 요청하는 경우가 있었다. ADR도 같은 코드 변경에서 영향을 받는다. 현재 0.6.0에는 C4 모델 생성과 동기화 스킬, 모델 해석 절차, JSON 검증기가 있다.

## 검토한 대안

독립 ADR 플러그인은 배포 주기를 분리할 수 있다. 다만 두 플러그인이 같은 변경을 감지하면 대상 프로젝트 설정과 미처리 기록을 맞추는 절차가 추가된다.

## 예상 결과

두 기능이 같은 프로젝트 설정과 변경 근거를 사용할 수 있다. 반면 공통 부분의 오류가 두 기능에 영향을 줄 수 있어 ADR을 사용하지 않는 프로젝트에서도 기존 C4 기능을 검증해야 한다.

## 재검토 조건

ADR만 사용하는 팀이 별도 배포를 요구하거나 두 기능의 의존성 때문에 한쪽의 업데이트가 반복해서 지연되면 분리를 재검토한다.

## 관련 근거

2026년 12월 14일 설계 논의에서 선택한 확장 방향이다. [기존 플러그인 변경 이력](../../plugins/architecture-manage-plugin/CHANGELOG.md)과 [공통 실행 절차](../../plugins/architecture-manage-plugin/codex/runtime.md)를 참고한다.

[결정 목록](README.md)
