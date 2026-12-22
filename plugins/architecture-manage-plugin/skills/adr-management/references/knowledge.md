# 부가 기록

모든 명령은 대상 프로젝트 루트에서 실행하고 JSON을 반환한다. 입력은 표준 입력의 JSON 하나다. 쓰기 명령은 개발자가 기록에 동의한 내용만 저장한다. 미확인 값은 추측하지 않고 `미확인`으로 적는다.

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

```sh
har alternative add <<'JSON'
{"reviewId":"<RID>","name":"Cursor 페이지네이션","design":"마지막 정렬 키 기준 조회",
 "role":"subject","context":"새 상품 추가 시 중복","retentionReason":"대량 목록을 다시 설계할 때",
 "extends":[{"id":"<기존 대안 ID>","reason":"단일 키 커서를 복합 키로 확장"}]}
JSON
har alternative history --name "Cursor 페이지네이션"
```

- role은 검토 대상이면 subject, 비교군이면 comparison이다. context는 이 Review에서 고려한 이유, retentionReason은 다시 볼 조건이다.
- 새 대안은 기본적으로 공통으로 저장해 다른 프로젝트에서도 찾을 수 있다. 프로젝트 고유 설계면 `"projectOnly": true`를 준다. 이미 있는 대안은 name·design 없이 `"id"`만 지정해 연결한다.
- 이름만 같다고 같은 대안으로 보지 않는다. history의 design과 각 Review의 context를 비교한 뒤 연결한다. 관계는 extends(확장)와 relatedTo(관련)이며 이유가 필요하다.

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

- 새 이름을 짓기 전에 `term find`로 공통 정의를 먼저 찾는다. 결과는 프로젝트 정의, 공통 정의 순이다.
- englishName의 단어마다 구성 단어가 자동 연결된다. 처음 쓰는 단어는 words에 뜻을 준다. 같은 의미 범위에 같은 이름이 있으면 기존 정의를 보존하고 거부되므로 차이를 개발자와 검토한다.
- 프로젝트에서만 쓰는 용어는 `"projectOnly": true`를 준다. forms의 kind는 abbreviation·source·example·candidate 중 하나다. 코드값은 `har term code`로 `{"groupTermId","meaning","definition","code"}`를 저장하고, 외부 연동 때문에 다른 값을 써야 하면 projectException에 boundary·externalCode·reason을 준다.

## 상위 정책, 선택적 공통 결정, 분기

공통 ADR(scope `{common: true}`)은 두 종류다.

| 종류 | 표시 | 적용 | 벗어나는 방법 |
|---|---|---|---|
| 상위 정책 | 머리말 `policy: true` | 등록 없이 모든 프로젝트에 적용, 작업 전 항상 전달 | 프로젝트 ADR의 supersedes(대체)·retires(적용 제외)·exceptionTo(예외) |
| 선택적 공통 결정 | policy 없음 | `har reference follow`로 고른 프로젝트에만 적용 | 같음. 또는 follow하지 않음 |

```sh
har common list
har reference follow "<공통 ADR ID>" --at 2026-12-22T00:00:00Z
har reference fork --parent "<원본 프로젝트>" --at 2026-12-22T00:00:00Z
har reference list
```

- `common list`는 공통 ADR마다 kind(policy·optional), alwaysRead, follow 여부, 이 프로젝트의 state(applied·notAdopted·followedNotEffective), 이 프로젝트 ADR과의 관계를 보여 준다.
- 상위 정책 지정과 해제는 공통 원칙의 신설·변경이므로 개발자의 명시적 승인을 받는다. Agent가 비슷한 사례를 근거로 policy를 붙이지 않는다. 개정은 판본을 새로 남기므로 이전 판본의 지정 여부는 보존된다.
- 상위 정책이나 follow한 공통 결정이 있는 Topic에서 프로젝트 Review를 열면 needsReview로 열린다. 이 프로젝트만 다르게 가려면 새 ID의 ADR에 대상 공통 ADR을 supersedes·retires·exceptionTo로 명시해 채택한다. 관계를 밝히지 않은 문서는 채택이 거부된다. 공통 ADR 자체는 수정하지 않으며 다른 프로젝트에는 그대로 적용된다.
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
