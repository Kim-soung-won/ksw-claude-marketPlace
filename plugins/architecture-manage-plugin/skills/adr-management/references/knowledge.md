# 부가 기록

모든 명령은 대상 프로젝트 루트에서 실행하고 JSON을 반환한다. 입력은 표준 입력의 JSON 하나다. 프로젝트 등록을 승인한 경우에만 아래 기준에 따른 대안 등록과 Review 연결을 개별 승인 없이 수행한다. 그 외 쓰기는 개발자가 기록에 동의한 범위에서만 수행한다. 미확인 값은 추측하지 않고 `미확인`으로 적는다.

## 실험·장애 근거

```sh
har evidence add <<'JSON'
{"kind":"experiment","reviewId":"<RID>","alternativeId":"<선택>","revisionId":"<선택>",
 "data":{"measuredAt":"2026-12-22","environment":"로컬 M3","conditions":"노드 1000개","metric":"p95 렌더 시간","unit":"ms","result":"120"}}
JSON
```

- experiment에는 measuredAt, environment, conditions, metric, unit, result가 모두 필요하다. 지표의 의미가 모호하면 metric에 정의까지 적는다.
- incident에는 symptom, requested(요청한 조치), applied(실제 적용 여부와 내용), resolved(해소 여부)가 필요하다. 응급 롤백은 아래 [검토 절차](design.md)의 순서를 따르고 요청·적용·해소를 그대로 남긴다.
- reviewId나 revisionId 중 하나는 있어야 한다. 특정 대안의 측정이면 alternativeId를 함께 준다. 완료한 Review에는 연결할 수 없다. 저장된 근거는 `har review show`와 ADR 조회의 evidence에 나온다.

## 비교한 대안

발견한 대안은 모두 검토에 제시하고 관련 논의는 Review 원문에 보존한다. 다음 기준은 별도 검색을 위한 Alternative 등록과 연결에만 적용한다. 조회 전용 요청과 개발자의 명시적 기록 제외 지시를 지킨다.

1. 개발자가 다시 검토하자고 명시한 대안은 그 요청을 근거로 보존한다. 그 외에는 **판단을 바꿀 구체적인 조건**과 **다시 쓸 수 있는 근거**(측정 결과, 실패 원인, 제약 등)가 모두 있는지 확인한다.
2. 기준이 부족해도 별도 보존의 구체적인 가치를 설명할 수 있으면 예외로 기록한다. 어떤 기준이 부족하고 원문에서 확인한 무엇을 나중에 어떻게 활용할 수 있는지 retentionReason에 남긴다. 예를 들어 전환 조건이 미정이어도 사라질 재현 환경에서 관찰한 장애를 다시 찾을 수 있다. 막연한 가능성만 있으면 Review 원문에만 둔다.
3. Review가 완료되기 전에 `har review show`의 alternatives에서 이 Review에 이미 연결한 대안을 확인한다. 이름이 달라도 설계가 같으면 다시 저장하지 않는다. 다른 Review의 대안은 history로 조회하고, 설계가 같으면 기존 ID로 연결한다. history의 --name은 이름 전체가 일치해야 찾으므로 빈 결과만으로 대안이 없다고 단정하지 않는다. 완료한 Review를 임의로 다시 열지 않는다.

```sh
har alternative history --name "Cursor 페이지네이션"
har alternative add <<'JSON'
{"reviewId":"<RID>","name":"Cursor 페이지네이션","design":"마지막 정렬 키 기준 조회",
 "role":"subject","context":"새 상품 추가 시 중복","retentionReason":"대량 목록을 다시 설계할 때",
 "extends":[{"id":"<기존 대안 ID>","reason":"단일 키 커서를 복합 키로 확장"}]}
JSON
```

- role은 검토 대상이면 subject, 비교군이면 comparison이다. context는 이 Review에서 고려한 이유, retentionReason은 재검토 요청, 다시 볼 조건과 근거 또는 예외로 보존하는 이유다. 미확인 조건은 추측하지 않는다.
- 새 대안은 기본적으로 공통으로 저장해 다른 프로젝트에서도 찾을 수 있다. 프로젝트 고유 설계면 `"projectOnly": true`를 준다. 이미 있는 대안은 name·design 없이 `"id"`만 지정해 연결한다.
- 이름만 같다고 같은 대안으로 보지 않는다. history의 design과 각 Review의 context를 비교한 뒤 연결한다. 관계는 extends(확장)와 relatedTo(관련)이며 이유가 필요하다.

### 저장 결과 안내

- 저장 결과를 확인한 뒤 같은 작업의 답변에서 대안별로 이름, 관찰이나 발언의 출처(Review ID 또는 원문 링크), 다시 볼 이유를 알린다. 관찰과 예상을 구분한다. 예외는 부족한 기준과 보존 가치도 설명한다. 기존 연결은 신규 등록과 구분한다.
- 실패하면 미저장 사실과 원인을 알린다. 사후 안내에 답변이나 별도 완료 명령을 요구하지 않는다. 이후 개발자가 제외하거나 판단을 교정해도 원문과 실험 근거를 보존한다.
- 대안을 기록했다는 이유로 ADR을 개정하거나 Review를 유예·채택·기각하지 않는다. 설계의 최종 선택은 개발자에게 맡긴다.

## 판단 교정

```sh
har correction add <<'JSON'
{"initialJudgment":"처음 판단","correctedJudgment":"바로잡은 판단","reason":"근거","revisionId":"<선택>","reviewId":"<선택>","glossaryId":"<선택>"}
JSON
har correction list
```

- 개발자가 Agent의 판단을 바로잡으면 원래 판단과 교정 내용을 그대로 남긴다. 기존 판본은 수정하지 않는다.
- 다른 프로젝트로 잘못 귀속된 ADR은 먼저 올바른 프로젝트에 같은 결정을 기록하고, 그 판본을 revisionId로 가리키는 교정을 남긴다. 삭제 대상과 영향(관계·Review·근거가 없는지)을 개발자에게 보여 주고 승인을 받은 뒤 `har correction delete-adr --correction "$CID" --adr "$WRONG_ID" --confirm "$WRONG_ID"`를 실행한다. 다른 기록이 참조하면 삭제는 거부된다.

## 용어

```sh
har term find order
har term domain <<'JSON'
{"name":"금액","constraint":"0 이상 정수, 원 단위"}
JSON
har term add <<'JSON'
{"englishName":"order amount","meaningScope":"주문","definition":"주문 총액","domain":"금액",
 "words":[{"spelling":"amount","meaning":"금액","abbreviation":"amt","abbreviationUsage":"DB 컬럼"}],
 "forms":[{"kind":"example","spelling":"order_amt","usage":"DB 컬럼"}]}
JSON
```

- 새 이름을 짓기 전에 `term find`로 공통 정의를 먼저 찾는다. 같은 이름이 여러 도메인에 있으면 meaningScope와 기준 사건을 확인한다.
- englishName의 단어마다 구성 단어가 자동 연결된다. 처음 쓰는 단어는 words에 뜻을 준다. 같은 의미 범위에 같은 이름이 있으면 기존 정의를 보존하고 거부되므로 차이를 개발자와 검토한다.
- 용어 명령은 프로젝트 설정 없이 동작하며 프로젝트를 DB에 등록하지 않는다. 사전은 공통 정의만 보관한다. meaningScope는 의미를 구분하는 도메인이다. 프로젝트 전용 관례는 코드에서 확인한다. 약어는 초기 후보를 개발자가 승인한 뒤 등록하고 이후에는 축약 필요가 생길 때까지 영문 전체 이름을 쓴다.
- 단순 조합은 재사용한다. 조합에 고유한 의미·제약·약어가 있을 때만 별도 복합어를 등록한다. forms의 kind는 abbreviation·source·example·candidate 중 하나다.
- 코드값은 `har term code`로 `{"groupTermId","meaning","definition","code"}`를 저장한다. 다른 외부 코드가 필요하면 프로젝트의 계약 문서와 변환 코드에 대응을 둔다. 용어의 projectOnly와 코드의 projectException은 지원하지 않는다.
- [동사 선택 지침](verbs.md)에 따라 구현과 호출부를 대조한다.

## 공통 원칙과 일반 공통 결정, 분기

공통 ADR은 scope가 `{common: true}`다. `policy: true`는 공통 원칙(policy)을 나타내며, 생략하거나 false이면 일반 공통 결정(optional)이다. 두 분류의 조회와 채택 절차는 동일하다. 공통 원칙의 신설·변경·폐기는 개발자가 승인한다.

```sh
har common list
har reference follow "<공통 ADR ID>" --at 2026-12-22T00:00:00Z
har reference fork --parent "<원본 프로젝트>" --at 2026-12-22T00:00:00Z
har reference list
```

- `common list`는 종류, follow 여부, 적용 후보 상태(applied·notAdopted·followedNotEffective), 프로젝트 ADR과의 관계를 보여 준다. 미채택 결정은 참고할 수 있다.
- 같은 주제에 미채택 공통 원칙이 있다는 이유만으로 새 Review에 관계를 요구하지 않는다. FOLLOW 또는 PIN으로 참조한 결정이 있으면 needsReview를 확인하고, 대체·철회·예외의 실제 범위를 검토한다.
- follow는 공통 결정을 적용하기 시작한 시점을 남기고, 이후 발효되는 새 판본을 따른다. 개발자가 채택을 승인한 경우에만 실행한다.
- fork는 다른 프로젝트를 기반으로 시작한 파생 프로젝트에서 한 번만 실행한다. 분기 시점에 원본 프로젝트에서 효력이 시작됐고 대체·폐기되지 않은 결정을 모두 그 시점 판본으로 고정(PIN)한다. 원본이 이후 바뀌어도 고정한 판본이 유지된다. 고정한 결정은 이 프로젝트의 새 ADR에서 supersedes·retires로 대체·폐기할 수 있다.
- 채택과 분기 기록은 지울 수 없다. 공통 결정을 더 이상 따르지 않으면 retires를 가진 프로젝트 ADR로 남긴다.

## 기기 간 병합

다른 기기에서 `har backup "$FILE"`로 만든 백업을 가져와 합친다.

```sh
har merge --from "$FILE" --check
har merge --from "$FILE"
```

- 한쪽에만 있는 판본·Review·발화·근거·대안·용어·교정을 더한다. 양쪽에서 같은 문서를 따로 이관한 판본은 원문과 효력이 같으면 하나로 본다. 반복 실행해도 중복되지 않는다.
- 같은 판본 뒤에 기기마다 다른 개정이 있거나, Review 상태·사유가 서로 다르거나, 같은 발화 순번에 다른 원문이 있으면 충돌이다. 충돌이 하나라도 있으면 아무것도 저장하지 않고 목록을 반환한다. 한쪽 기기에서 정리(예: 두 원문을 비교해 새 판본으로 통합)한 뒤 다시 실행한다.
- 완료된 Review는 완료 상태를 우선한다. 작업 위치(workspace)는 기기마다 다르므로 옮기지 않는다. 처음 옮기는 기기라면 `har init` 후 병합한다.
