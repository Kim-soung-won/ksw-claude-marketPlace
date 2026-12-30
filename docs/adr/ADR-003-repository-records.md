---
id: ADR-003
topicId: record-storage
scope:
  projectId: architecture-manage-plugin
status: Accepted
acceptedAt: 2026-12-22
recordedAt: 2026-12-14
decision: |-
  플러그인은 프로젝트의 docs/adr/에 있는 Markdown을 편집·공유하고, har CLI로 개인 중앙 SQLite에 결정 판본과 관계, Review 및 근거를 저장한다. 단순 문서 편집은 Git에 남기고 결정의 의미가 바뀌면 새 판본을 기록한다. 대화 원문과 비공개 근거는 Git에 싣지 않는다.
---

# ADR-003 · Git의 ADR 문서와 중앙 SQLite의 기록을 나눈다

## 맥락

프로젝트 결정은 코드 변경과 함께 검토할 수 있어야 한다. 여러 저장소에서 참조하는 공통 정책과 개인 작업 중의 미확인 후보는 공유 범위가 다르다.

## 초기 제안에서 바뀐 점

처음에는 Git 문서로부터 검색 인덱스를 재생성하려 했다. 하지만 공개 문서만으로는 어떤 대안을 검토했는지, 어느 판본을 보고 판단했는지, 비공개 근거가 무엇이었는지 복원할 수 없다. SQLite를 별도로 백업해야 하는 이유다.

반대로 SQLite에만 저장하면 중앙 DB에 접근할 수 없는 환경에서 코드와 함께 결정을 검토하기 어렵다. 두 저장 경로를 두는 비용으로 문서와 DB의 차이를 확인하는 절차가 필요해졌다.

## 적용

기존 문서는 `har import --check`로 먼저 검사한다. 같은 ID의 원문이 다르면 현재 판본과 비교하고, 의미 있는 개정에는 기준 판본과 변경 사유를 남긴다. Git 커밋만으로 SQLite에 새 판본이 생기지는 않는다. 공통 결정의 적용 방식은 [ADR-008](ADR-008-common-policy-split.md)을 따른다.

## 설계 근거

- adr-harness의 HAR-019, HAR-078, HAR-080에서 중앙 보관, Git 공유, 판본 생성 기준을 참고했다.
- [기존 기록 이관](../../plugins/architecture-manage-plugin/skills/adr-management/references/import.md) · [Review 기록](../../plugins/architecture-manage-plugin/skills/adr-management/references/record.md)

[결정 목록](README.md)
