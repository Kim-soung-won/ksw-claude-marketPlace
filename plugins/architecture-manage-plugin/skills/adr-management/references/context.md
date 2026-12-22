# 작업 전 결정 전달

1. 프로젝트와 상위 원칙의 적용 범위를 확인한다. `har context`는 현재 시점에 이 프로젝트가 소유하거나 FOLLOW·PIN으로 참조하는 판본을 조사한다. 특정 시점은 `har context --at 2026-12-22T00:00:00Z`처럼 지정한다.
2. decisions의 ID, revisionId, decision, scope, origin을 먼저 읽는다. origin이 own이면 프로젝트 결정, policy면 모든 프로젝트에 기본 적용되는 상위 정책, common이면 follow한 선택적 공통 결정, inherited면 분기로 고정한 판본이다. 상위 정책은 alwaysRead가 없어도 항상 전달된다. 예외·전제가 중요하면 `har "$ID" --revision "$REVISION_ID" --raw`로 원문을 확인한다. 상속 원본 열람이 제한되면 원본 프로젝트를 확인할 때까지 판단을 보류한다. needsReview는 적용 여부를 확정할 수 없는 항목이다. 충돌한 후보, 세부 범위와 효력일을 확인하고 임의로 하나를 고르지 않는다. 결과의 startedOn은 project.yaml에서 고정된 실제 개발 시작일이며 신규 프로젝트 판단에 쓴다.
3. 빈 결과로 관련 설계가 없다고 단정하지 않는다. 아직 이관하지 않은 프로젝트 Markdown과 현재 작업의 관련 결정을 별도로 확인한다. 기능 브랜치 초안을 확정된 정책으로 간주하지 않는다.
4. 작성·개정 시 여러 작업에 영향을 주거나 늦게 발견하면 복구 비용이 큰 제약은 Agent가 별도 승인 없이 YAML에 `alwaysRead: true`를 지정한다. 예를 들어 개인정보 로그 금지 원칙이 해당한다. 개별 화면의 차트 방식은 생략하거나 false로 둔다. 변경 이유는 한 줄로 알린다. 이 필드는 전달 시점만 정하며 승인·효력·강제성을 부여하지 않는다.
5. `har context`는 DB에 저장된 판본 원문에서 alwaysRead를 읽는다. Markdown만 고치면 반영되지 않는다. alwaysRead만 바꿔도 전달 대상이 달라지므로 의미가 바뀐 편집으로 보고 `har import "$ID" --docs docs/adr --expect "$HEAD_REVISION" --reason "$REASON"`으로 새 판본을 남긴다. 먼저 --check로 검사한다.
