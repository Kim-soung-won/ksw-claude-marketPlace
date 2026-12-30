# 공통 동사 사전

[공통 용어 조회와 등록](knowledge.md)

명명 전 관련 용어만 `har term find`로 확인한다. 컬럼·API 필드·DTO·지역 변수·불리언·이벤트에는 같은 개념과 기준 사건을 유지한다. 함수는 구현과 호출부를 함께 읽고 변경 후 이름을 다시 점검한다.

같은 책임을 가진 코드에서 명확한 관례를 찾으면 그 범위에서 계승한다. 혼용될 때는 단순 빈도보다 계층과 실제 동작 차이를 확인한다. 구별할 근거가 부족하면 새 코드에 공통 기준을 적용하고 최초 적용 이유를 알린다. 기존 이름을 일괄 변경하거나 프로젝트 관례를 사전에 등록하지 않는다.

새 함수의 이름은 호출자가 기대하는 결과를 기준으로 정한다. 아래 항목은 공통 권장 표현이며 업무 동사를 별도로 등록할 필요는 없다.

## 조회와 준비 · 확정

| 동사 | 사용 기준 | C4 편집기 예시 |
|---|---|---|
| `get` | 현재 보유한 값에 접근한다. | `getActiveDiagram()`은 편집기 상태에서 현재 다이어그램을 읽는다. |
| `find` | 조건에 맞는 대상을 탐색한다. | `findNodeById(nodes, id)`는 주어진 목록에서 ID가 일치하는 노드를 찾는다. |
| `fetch` | 외부 API에 데이터를 요청한다. | `fetchDiagram(id)`는 서버에 다이어그램을 요청하고 데이터를 반환한다. |
| `load` | 데이터를 적재하거나 초기화해 사용할 수 있는 상태로 만든다. | `loadDiagram(id)`는 편집기에 모델을 적재하고 탐색 인덱스를 준비한다. |

## 여러 동작이 겹칠 때의 적용 예시

편집기가 다이어그램을 열 때 아래 순서로 동작한다고 가정한다.

1. `loadDiagram(id)`이 캐시를 확인한다. 데이터가 없으면 내부에서 `fetchDiagram(id)`을 호출한다.
2. 모델과 인덱스를 준비한 뒤 해당 다이어그램을 활성화한다. 이 시점에 `loadDiagram`이 완료된다.
3. `getActiveDiagram()`으로 활성 모델을 읽고 `findNodeById(nodes, id)`로 특정 노드를 찾는다.

이 사례에서 서버 응답을 받았어도 인덱스 생성이 실패하면 `fetchDiagram`은 성공하고 `loadDiagram`은 실패한다. 캐시가 있어 요청을 생략해도 편집기 준비를 담당하는 함수 이름은 `loadDiagram`이다.

## 해석의 한계

함수 이름만으로 동기·비동기 여부나 검색 실패 시 반환값을 확정할 수 없다. 타입과 호출부를 함께 확인한다. `retrieve`는 별도 공통 권장 동사로 두지 않는다. 새 이름은 실제 동작에 맞춰 `get`, `find`, `fetch`, `load` 중에서 고른다.

## 생성과 추가 · 확정

함수 이름의 목적어가 호출 전에 이미 존재했는지 확인한다. 신규 코드에서 대상을 생성하면 `create`를 기본으로 쓴다. 생성과 등록이 한 번에 이루어져도 이 기준을 유지한다. 생성 위치나 소속이 호출자의 선택과 동작에 중요하면 이름에 위치를 밝힌다.

| 호출자가 기대하는 결과 | 이름 예시 |
|---|---|
| 새 노드를 만든다. 저장 위치는 문맥으로 충분히 드러난다. | `createNode(input)` |
| 지정한 다이어그램에 새 노드를 만든다. 대상 다이어그램을 명시해야 한다. | `createNodeInDiagram(diagramId, input)` |
| 기존 노드를 다이어그램에 편입한다. 노드의 정체성은 유지된다. | `addNodeToDiagram(diagramId, nodeId)` |

관계를 저장하기 위해 ID를 발급해도 기존 노드를 편입했다면 `addNodeToDiagram`을 쓴다. 연결 자체를 새로 만드는 것이 목적이라면 `createDiagramMembership`이 적절하다. 함수의 반환값만 보고 판단하지 말고 구현과 호출부를 대조한다. 기존 코드의 일관된 관례는 해당 범위에서 유지한다.

## 삭제와 제거 · 확정

호출자가 다루는 대상과 그 대상의 소유 범위를 먼저 확인한다. 저장소에서 물리적으로 행이 사라지는지보다 호출이 끝났을 때 업무상 무엇이 사라지는지를 기준으로 이름을 정한다.

| 호출자가 기대하는 결과 | 이름 예시 |
|---|---|
| 대상 자체를 업무상 삭제한다. 내부적으로 삭제 시각만 기록해도 같은 이름을 쓴다. | `deleteUser(userId)` |
| 기존 사용자는 유지하고 프로젝트 소속만 해제한다. | `removeUserFromProject(projectId, userId)` |
| 호출자가 논리 삭제와 물리 삭제를 모두 선택할 수 있다. | `softDeleteUser(userId)`, `hardDeleteUser(userId)` |
| 한 노드와 그 하위 트리 전체를 삭제한다. | `deleteNodeTree(nodeId)` |

동일한 호출 경계에서 삭제 방식을 선택할 수 있을 때만 softDelete와 hardDelete를 구분한다. 내부 정리 작업이 별도로 존재해도 일반 호출자가 사용하는 이름은 delete로 유지한다. 복구 가능 여부, 하위 대상과 관계에 미치는 영향은 구현과 계약을 확인한다.

관계 행을 물리적으로 지워도 사용자를 프로젝트에서 제외하는 동작은 remove다. 반대로 멤버십 레코드 자체가 관리 대상이라면 `deleteMembership(membershipId)`로 표현할 수 있다.

## 비활성화·보관·영구 정리 · 확정

호출이 끝난 뒤 대상의 사용 가능 여부와 보존 범위를 기준으로 이름을 정한다.

| 동사 | 호출자가 기대하는 결과 | 예시 |
|---|---|---|
| `deactivate` | 대상을 유지하면서 기능이나 사용 자격을 중단한다. | `deactivateUser(userId)` |
| `archive` | 일상적인 작업 대상에서 제외하고 과거 기록을 조회할 수 있게 보존한다. | `archiveProject(projectId)` |
| `purge` | 보존을 종료한 데이터를 지정된 범위에서 영구적으로 정리한다. | `purgeExpiredSessions(cutoff)` |

`hardDelete`는 호출자가 선택한 물리적 삭제 방식을 나타낸다. `purge`는 보존 종료에 따른 정리 목적을 나타낸다. 단건과 일괄 처리 모두 같은 기준을 적용한다.

예를 들어 `hardDeleteUser(userId)`는 사용자 레코드를 물리적으로 삭제한다. `purgeUserData(userId)`는 한 사용자의 데이터라도 보존이 끝난 범위만 영구 정리한다. 원본, 이력, 파생 데이터, 백업 중 무엇을 삭제하고 무엇을 남기는지 호출 계약에 명시한다.

## 복구와 재활성화 · 확정

| 동사 | 호출자가 기대하는 결과 | 예시 |
|---|---|---|
| `activate` | 대상을 활성화한다. 최초 활성화와 재활성화에 같은 로직을 사용하면 둘 다 이 이름을 쓴다. | `activateUser(userId)` |
| `reactivate` | 비활성화된 대상을 다시 활성화할 때만 필요한 별도 절차를 수행한다. | `reactivateUser(userId)` |
| `unarchive` | 보관 상태를 해제해 일상적인 작업 대상으로 되돌린다. | `unarchiveProject(projectId)` |
| `restore` | 논리 삭제된 대상을 복구하거나 과거 판본의 상태를 복원한다. | `restoreProject(projectId)`, `restoreDiagramRevision(revisionId)` |

이전에 활성 상태였다는 사실만으로 `reactivate`를 따로 정의하지 않는다. 예를 들어 재활성화할 때만 정지 사유가 해소됐는지 확인해야 한다면 `reactivate`를 쓴다.

보관 해제와 삭제 복구를 모두 지원하면 `unarchiveProject`와 `restoreProject`로 구분한다. `purge`로 영구 정리한 범위에는 복구 동작을 정의하지 않는다.

## 수정과 변경 · 확정

호출자가 요청한 업무 동작이 명확하면 그 동사를 우선한다. 예를 들어 주문을 승인하는 함수는 `approveOrder(orderId)`로 표현한다. 임의의 상태값을 저장하는 함수에 승인이라는 의미를 부여하지 않는다. 업무 동사 예시는 개별 표준 항목으로 등록하지 않아도 사용할 수 있다.

| 동사 | 호출자가 기대하는 결과 | 예시 |
|---|---|---|
| `edit` | 편집을 시작한다. 저장 완료를 뜻하지 않는다. | `editDiagram(id)` |
| `set` | 지정한 값을 그대로 설정한다. | `setSelectedNode(id)` |
| `update` | 기존 대상의 속성을 갱신한다. 속성 수는 기준이 아니다. | `updateNode(id, data)` |
| `change` | 업무 규칙을 거쳐 값을 변경한다. 더 구체적인 동사가 있으면 우선한다. | `changePassword(current, next)` |

단순한 입력 검증만으로 업무 동작을 추정하지 않는다. `modify`는 별도 공통 권장 동사로 두지 않는다.

## 저장 · 확정

저장은 `save`를 기본으로 한다. 호출자가 영속성이나 저장 위치를 구분해야 할 때만 다른 동사를 사용한다.

| 동사 | 호출자가 기대하는 결과 | 예시 |
|---|---|---|
| `save` | 현재 작업 내용을 저장한다. | `saveDiagram(diagram)` |
| `persist` | 실행이 끝난 뒤에도 다시 읽을 수 있도록 영속 저장소에 기록한다. | `persistDiagramSnapshot(snapshot)` |
| `store` | 특정 저장 공간에 값을 넣는다. 대상이 중요하면 이름에 드러낸다. | `storeDiagramInCache(diagram)` |

내부에서 SQLite를 사용해도 호출자가 일반적인 저장만 요청한다면 `save`로 충분하다. `store`만으로 메모리 저장이나 영속 저장을 단정하지 않는다.

## 동기화와 변경 반영 · 확정

| 동사 | 호출자가 기대하는 결과 | 예시 |
|---|---|---|
| `sync` | 정해진 기준에 따라 두 상태의 차이를 해소한다. | `syncModelFromSourceCode()` |
| `apply` | 준비한 변경을 대상에 반영한다. | `applyLayoutChanges(changes)` |
| `commit` | 모아 둔 변경을 하나의 단위로 확정한다. | `commitEditingSession()` |
| `import` | 외부 자료를 내부에서 사용할 수 있게 가져온다. | `importDiagram(file)` |
| `export` | 내부 자료를 외부에서 사용할 형태로 내보낸다. | `exportDiagram(diagram)` |

- 원본과 대상이 바뀌면 결과가 달라지고 호출 문맥에서 방향을 알기 어렵다면 `From`이나 `To`로 명시한다. `syncModelFromSourceCode`는 코드를 기준으로 모델을 갱신한다. 양방향 동기화는 충돌 시 어느 값을 유지할지 계약에 명시한다.
- 한 번 가져오거나 내보내는 작업에는 `import`나 `export`를 쓴다. `sync`라는 이름만으로 양방향 처리나 자동 반복을 가정하지 않는다.
- 편집기에서 레이아웃을 적용한 뒤에도 취소할 수 있다면 적용과 세션 확정은 별개다. `apply`만으로 영속 저장을, `commit`만으로 배포나 원격 반영을 추정하지 않는다.

예를 들어 `har sync scan`은 검토 범위를 조회한다. `har sync apply`는 검토 결과를 반영하고 마지막 검토 지점을 갱신한다. 내부의 `tx.Commit()`은 두 작업을 SQLite에서 함께 확정한다. 이 과정에서 Git 커밋을 생성하거나 ADR을 채택하지 않는다.

## 검증과 판단 · 확정

| 동사 | 호출자가 기대하는 결과 | 예시 |
|---|---|---|
| `validate` | 입력이나 대상이 명시된 형식과 규칙을 충족하는지 검사한다. | `validateAdrMetadata(input)` |
| `verify` | 주장이나 결과를 독립적인 기준 또는 근거와 대조한다. | `verifyRevisionChecksum(revision, expected)` |
| `check` | 특정 조건을 점검하고 결과를 보고한다. 더 정확한 동사가 있으면 우선한다. | `checkServiceHealth()` |
| `assert` | 반드시 성립해야 하는 조건이 깨지면 해당 처리를 실패시킨다. | `assertValidRevision(revision)` |

참·거짓으로 답하는 질문은 다음 형태를 우선한다. 검사 실패와 근거 부족을 구분해야 한다면 사유나 미확인 상태를 표현할 수 있는 결과를 반환한다.

| 표현 | 판단 기준 | 예시 |
|---|---|---|
| `is` | 현재 상태나 속성 | `isArchived(project)` |
| `has` | 소유·포함·존재 여부 | `hasPendingReviews(project)` |
| `can` | 현재 권한과 조건에서 실행 가능 여부 | `canEditDiagram(user, diagram)` |
| `should` | 정책상 실행하는 것이 적절한지 | `shouldSyncModel(changes)` |

예를 들어 `canSyncModel`이 참이어도 변경이 없다면 `shouldSyncModel`은 거짓일 수 있다. 판단하는 함수 안에서 동기화를 시작하지 않는다. 검증 함수가 오류를 반환하는지 예외를 던지는지는 타입과 호출부에서 확인한다.
