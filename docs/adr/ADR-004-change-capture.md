---
id: ADR-004
topicId: change-capture
scope:
  projectId: architecture-manage-plugin
status: Accepted
acceptedAt: 2026-12-22
recordedAt: 2026-12-14
decision: |-
  Agent는 대화 중 설계 질문이 생기면 커밋을 기다리지 않고 Review를 연다. ADR 관리 작업을 시작하거나 재개할 때 har sync scan으로 기본 브랜치의 변경을 조회한다. Agent가 코드와 기존 결정을 대조한 뒤 har sync apply로 필요한 Review와 프로젝트별 검토 지점 하나를 함께 저장한다. 플러그인은 Git 훅을 설치하지 않는다.
---

# ADR-004 · 기본 브랜치의 변경 조회와 검토 결과 저장을 분리한다

## 맥락

로컬에서 직접 커밋하고 작업 종료를 알리지 않은 채 세션을 닫는 경우가 잦다. 종료 시점이나 PR에만 의존하면 미커밋 변경과 대화 중 결정이 누락된다.

## 초기 제안에서 바뀐 점

처음에는 post-commit 훅으로 커밋마다 후보를 만들고 재개 시 미커밋 파일까지 검사하려 했다. 이 방식은 기존 훅과의 조율이 필요하고 폐기할 실험까지 검토 대상으로 남길 수 있다. 세션 종료나 PR에만 의존하는 방식도 강제 종료와 로컬 직접 커밋을 놓친다.

[ADR-002](ADR-002-agent-cli.md)의 역할 분담에 따라 CLI는 비교 범위와 파일 목록을 제공하고 Agent는 실제 동작이 바뀌었는지 판단한다. 두 명령 사이에서 기존 Review를 재사용할지, 새 질문이 필요한지 검토할 수 있다.

## 검토 지점과 한계

기능 브랜치는 기본 브랜치에 반영된 결과를 검토한다. 직접 커밋도 같은 범위에 포함한다. 후보가 없으면 사유를 남기고, 미결 Review가 있어도 분석과 저장이 끝났으면 지점을 갱신한다. 분석이 불완전하거나 저장이 실패하면 지점을 유지한다. 조회 전용 작업은 scan에서 멈춘다.

검사는 로컬에서 확인할 수 있는 기본 브랜치 이력에 한정된다. 기록하지 않은 대화나 미커밋 상태로 사라진 실험은 복원할 수 없다. 실제 누락이 반복되면 훅 도입을 재검토한다.

## 설계 근거

- adr-harness의 HAR-008, HAR-009, HAR-079, HAR-081에서 역할 분담, 미결 인계, 검토 지점과 질문 단위를 참고했다.
- [Git 검토 절차](../../plugins/architecture-manage-plugin/skills/adr-management/references/sync.md) · [CLI 구현](../../plugins/architecture-manage-plugin/tools/har/sync.go)

[결정 목록](README.md)
