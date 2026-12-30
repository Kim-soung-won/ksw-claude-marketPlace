# Review 기록 절차

[프로젝트별 등록 판단](../SKILL.md#프로젝트별-등록-판단)을 먼저 적용한다. 설정 생성과 최초 쓰기는 해당 프로젝트 등록을 명시적으로 승인한 뒤 진행한다. 이미 받은 승인을 다시 요구하지 않는다.

실행 파일은 플러그인 내부에서 찾고 작업 디렉터리는 대상 프로젝트로 유지한다. 별도 DB가 필요하면 모든 명령에 같은 HAR_DB 환경 변수를 사용한다. 최초 구축이나 기존 v2 DB를 백업하고 공통 사전으로 이관할 때 `har init`을 실행한다. 신규 프로젝트의 .architecture/project.yaml에는 고유 projectId를 두고, 필요하면 `timeZone`(IANA 이름)과 실제 개발 시작일 `startedOn`(YYYY-MM-DD)을 둔다. 처음 기록할 때 DB에 고정되며 이후 값이 달라지면 warnings로 알린다. 등록 여부는 `har context`나 `har sync scan`의 projectRegistered로 확인한다. false이면 해당 프로젝트의 등록 승인이 있는지 확인한다. 첫 쓰기가 프로젝트를 등록하면 결과의 warnings에 표시된다. 작업 위치와 Git 원격도 함께 남겨, 다른 프로젝트가 같은 경로·원격을 쓰면 경고한다. 경고가 나오면 임의로 귀속하지 말고 개발자에게 확인한다. 기존 Markdown이 있다면 [이관 절차](import.md)에 따라 `har import --check --docs docs/adr`부터 실행한다. 기존 ADR이 누락된 상태에서 최초 결정으로 기록하지 않는다.

HAR은 하네스 자체의 결정을 담은 ADR이다. `har`는 CLI 명령이다. 기존 순번 ID(ADR-001, HAR-001 등)는 유지하고 신규 ADR은 `har id`의 22자 UUID를 그대로 쓴다. 문서 파일명은 `<ID>.md`로 둔다. 중앙 저장소 전체에서 같은 ID를 다른 문서에 사용하지 않는다.

## 한 질문 열기

아래 값은 예시다. 실제 질문과 기존 Topic ID를 사용한다. 모든 명령은 JSON을 반환한다. --project는 명시한 프로젝트 소유다. 생략하면 현재 저장소의 프로젝트를 읽는다.

```sh
har review list --all --topic graph-renderer
har review start --topic graph-renderer --question '대규모 그래프에도 SVG를 유지할까?'
```

기본은 프로젝트 전체 범위다. 특정 화면·모듈에만 적용하고 다른 영역은 달리 정할 수 있는 질문이면 `--area screen=admin`처럼 키와 값을 지정한다. 여러 개를 반복할 수 있고 projectId와 common은 쓸 수 없다. 세부 범위 Review는 프로젝트 전체 결정과 별개로 열리며 needsReview가 함께 표시될 수 있다. 응답 id를 RID에 넣는다. 같은 질문과 범위의 미결·유예 건은 기존 ID를 반환한다. 유예 건이면 먼저 아래 비교와 재개 절차를 따른다. 기록이 필요한 발화를 표준 입력으로 전달한다. 처음 append하기 전에 현재 세션의 최초 관련 질문까지 확인한다. 중간에 다른 업무가 섞이면 건너뛰고 관련 발화만 대화 순서대로 넣는다. 이후에는 새 발화만 추가한다.

CLI 입력의 sourceKey는 발화마다 필요한 중복 방지 키다. 원본 위치와 무관한 고유값을 한 번 생성해 재시도에도 유지한다. 원본 세션 ID·파일 경로·발화 순번을 기록하거나 키에 넣지 않는다. seq는 Review 내부 순서다. 같은 키와 원문은 중복 저장되지 않는다. 다른 원문이 들어오면 묶음 전체가 취소된다. 민감한 입력을 명령행이나 셸 기록에 노출하지 않는다.

```sh
har review append --id "$RID" <<'JSON'
[
  {"speaker":"assistant","sourceKey":"demo-1","original":"어떤 규모에서 느려졌어?"},
  {"speaker":"user","sourceKey":"demo-2","original":"노드 천 개에서 다시 측정해보자."}
]
JSON
har review show --id "$RID"
```

## 유예와 재개

```sh
har review defer --id "$RID" --reason '노드 천 개에서 측정한 결과가 필요함'
har review show --id "$RID"
```

start 결과에 needsReview가 참이면 현행 판본을 하나로 정할 수 없어 기준 판본 없이 열린 것이다. 예외·공통 채택·여러 ADR 등 원인을 원문으로 확인하고, 해소될 때까지 adopt는 거부된다. 기록은 그대로 이어간다. baseAdrId와 baseRevisionId는 시작 당시 기준이다. currentAdrId와 currentRevisionId는 지금 적용되는 결정의 식별에 사용한다. 판본 ID가 null이면 해당 시점에 유효한 판본이 없다. changed가 참이면 각 판본을 `har "$ADR_ID" --revision "$REVISION_ID" --raw`로 비교한다. latestRevisionId가 현재 판본과 다르면 발효 대기 중인 판본도 확인한다. 세부 범위, 여러 ADR 후보, PIN·FOLLOW 등으로 needsReview가 표시되면 수동 검토가 필요하다.

실제로 논의를 이어갈 때만 `har review resume --id "$RID"`를 실행한다. 기준 판본과 지난 유예 사유는 유지된다. 이후 발화를 append한다. 채택이나 기각으로 완료하기 전에 [재검토할 대안](knowledge.md#비교한-대안)을 선별해 연결한다. 제안을 기각했다면 `har review reject --id "$RID" --reason "$REASON"`으로 마친다. 사유를 모르면 미확인으로 기록한다. 기각으로 ADR을 생성하지 않는다.

## 채택

첫 결정은 `har id`로 새 ID를 발급하고 docs/adr 아래에 해당 ID와 .md로 파일명을 만든다. 기존 결정은 같은 파일을 편집한다. 다음 예시의 꺾쇠 항목과 날짜를 실제 값으로 바꾼다. 세부 범위 Review라면 scope에 같은 키를 그대로 둔다(예: `{projectId: "<프로젝트 ID>", screen: admin}`). 새 세부 범위 결정은 같은 Topic에 기존 결정이 있어도 새 ID로 채택할 수 있다. 기존 결정을 일부 범위에서만 대체하면 `supersedes: [{adrId: "<기존 ID>", reason: "<이유>", details: {scope: {screen: admin}}}]`처럼 details.scope를 쓴다. 부분 대체된 결정은 조회 시 needsReview로 표시되며 어느 범위에 무엇이 적용되는지 원문으로 확인한다. 날짜만 있는 효력일은 project.yaml의 timeZone(없으면 Asia/Seoul) 자정이다.

```markdown
---
id: "<ADR ID>"
topicId: graph-renderer
status: Accepted
scope: {projectId: "<프로젝트 ID>"}
recordedAt: "2026-12-22"
effectiveFrom: "2026-12-22"
reviewId: "<RID>"
decision: "<채택한 선택과 적용 조건>"
---

# 그래프 렌더링 방식

## 이유

<도입 계기, 목표, 검증된 제약과 근거>

## 검토한 대안

<대안별 제외 이유와 재검토할 조건>

## 영향과 검증

<예상 효과와 비용, 실제로 측정한 조건·단위·결과를 구분>

## 변경 이력

<개정일, 변경 이유, 이전 판본 ID>
```

당시 대화를 모르는 독자도 이해하도록 결정문은 YAML decision에 한 번만 기록한다. 의존 관계가 있으면 YAML에 dependsOn 목록으로 adrId와 reason을 기록한다. 뒤늦게 발견했다면 discoveredAt도 쓴다. 빈 절은 제거한다. 공개할 수 없는 세부 근거는 로컬 Review에만 남긴다.

채택하기 전에 다음을 확인한다.

- `har review show --id "$RID"`의 utterances에 대안과 근거를 설명한 Agent의 답변이 전문으로 있는지 본다. 빠졌으면 append로 보완한다. 뒤늦게 넣은 발화는 순서가 뒤로 밀리므로 그 사실을 알린다. 현재 세션에서 원문을 찾을 수 없으면 누락을 알린다.
- 검토한 대안마다 [선별 기준](knowledge.md#비교한-대안)을 적용한다. ADR 본문에 다시 검토할 조건을 적은 대안은 빠뜨리지 않고 판단한다. 등록한 대안 또는 등록할 대안이 없다는 판단을 채택 결과와 함께 알린다.

저장소에서 기본 브랜치를 확인하고 `git show "$DEFAULT_REF:$FILE"`로 확정 커밋의 원문과 대상 파일을 비교한다. FILE은 저장소 기준 상대 경로다. 일치하지 않거나 병합 여부가 불명확하면 후보로 둔다. CLI는 Git 상태나 개발자의 의사를 판정하지 않는다. 동일 파일을 import로 먼저 등록하지 않는다.

첫 채택은 다음 명령을 사용한다.

```sh
har review adopt --id "$RID" --file "$FILE" --reason "$REASON"
```

개정은 비교를 끝낸 현재 판본 ID를 명시한다.

```sh
har review adopt --id "$RID" --file "$FILE" --reason "$REASON" --expect "$CURRENT_REVISION_ID"
```

결과의 resultRevisionId로 저장된 원문을 조회한다. 관계나 판본 검증에 실패하면 SQLite 변경은 함께 취소되며 Git 파일은 그대로 남는다. 충돌 시 최신 ID만 바꿔 재실행하지 않는다.

## C4 요소에 연결

저장소에 C4 모델이 있으면 ADR 문서를 쓰거나 대체·폐기하는 같은 작업에서 [참조 기준](../../../resources/adr-links.md)에 따라 요소의 `adrs`를 고친다. 기능 브랜치에서 문서를 쓰는 시점에 하며 DB 채택을 기다리지 않는다.

## 기존 ADR의 일부 분리

기존 결정을 독립적으로 채택·기각·유예할 수 있는 새 질문으로 분리할 때만 사용한다. 새 ADR의 frontmatter에 아래 관계를 넣는다.

```yaml
extractedFrom:
  - adrId: ADR-001
    reason: 만료 정책의 성능과 데이터 지연을 독립적으로 검토한다.
    details:
      originRevisionId: "<원본 ADR에서 확인한 판본 ID>"
      part: "상품 목록 캐시 TTL"
```

- `har history ADR-001`에서 분리 전 판본을 고르고 `har ADR-001 --revision "$ORIGIN" --raw`로 해당 항목을 확인한다. 예시 ID는 실제 값으로 바꾼다. 원본이 중앙 DB에 없으면 판본 ID를 추정하지 않는다.
- 새 Topic의 ADR 본문에는 초기 결정과 관련 근거만 요약하고 이후 선택과 구분한다. 원본은 남은 결정과 새 관리 위치를 명시해 별도 개정한다. 두 저장 결과를 확인하고 일부만 처리됐다면 미완료 대상을 알린다.
- 원본별로 한 항목을 쓴다. 같은 판본에서 여러 내용을 분리하면 part에 함께 적는다. 새 ADR을 개정할 때도 최초 출처를 유지한다. 출처만으로 dependsOn, supersedes, 역방향 관계를 추가하지 않는다. 효력과 재검토 후보는 바뀌지 않는다.
