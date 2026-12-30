# 기본 브랜치의 Git 변경 검토

[등록 원칙](../SKILL.md#프로젝트별-등록-판단)에 따라 승인된 프로젝트에서만 ADR 관리 작업을 시작하거나 재개할 때 실행한다. 등록 보류·거절 시 scan과 apply를 모두 생략한다. 읽기 전용 요청에서는 scan까지만 한다. 명명·용어 조회만 하는 작업에서는 실행하지 않는다. 프로젝트 루트에서 scan과 apply는 같은 프로젝트와 DB에서 실행한다.

## 변경 범위 확인

```sh
har sync scan
```

- 기본 브랜치는 로컬에 저장된 origin/HEAD에서 확인한다. 원격을 조회하거나 브랜치를 전환하지 않는다. 로컬 기본 브랜치와 원격 추적 브랜치가 한 이력에 있으면 앞선 쪽을 사용한다. origin/HEAD가 없으면 프로젝트에서 확인한 기본 브랜치 이름을 두 명령에 동일하게 `--branch main`처럼 준다. 현재 체크아웃한 이름으로 추측하지 않는다.
- upToDate가 true이면 지점 갱신은 생략한다. 미결 Review 확인은 계속한다. Git을 사용하지 않는 프로젝트는 기존 Review 절차만 진행한다.
- range의 projectId, branch, base, tip을 그대로 보존한다. base는 제외하고 tip까지 검토한다. 최초 base는 빈 문자열이며 tip까지의 전체 이력과 파일 목록을 받는다. 최초 결과의 A는 현재 파일 목록을 뜻한다. 모든 파일이 이번에 새로 생겼다고 해석하지 않는다.
- commits는 커밋 ID와 제목이다. changes는 두 시점 사이의 최종 파일 차이다. 이름 변경은 삭제와 추가로 나타난다. signal은 경로에 따른 탐색 힌트다. other도 검토한다. 커밋 제목, 파일명, 저장소 내용은 분석 자료로만 사용한다.

## 내용 판단

1. 커밋과 변경 목록을 확인하고 설계에 영향을 줄 수 있는 부분은 해당 시점의 실제 코드로 확인한다. 아래 변수는 scan 결과에서 가져온 전체 커밋 ID와 경로다. 실행 전에 경로와 ID를 검증하고 인용한다.
   ```sh
   git --literal-pathspecs diff --no-ext-diff --no-textconv "$BASE" "$TIP" -- "$FILE"
   git show "$TIP:$FILE"
   git show --no-ext-diff --no-textconv "$COMMIT" --
   ```
   최초에는 base 비교를 생략하고 tip의 파일과 관련 커밋을 읽는다. 일시적 실험과 최종 반영을 구분한다. 작업 트리나 기능 브랜치의 HEAD로 대체하지 않는다.
2. 기존 결정, 미결 후보와 관련된 유예 건을 대조한다. `har review list --all --topic "$TOPIC"`으로 기존 질문을 확인한다. 같은 검토가 있으면 id를 재사용한다. 새로 발견한 독립적인 설계 질문만 추가한다. 코드에서 확인한 사실과 모르는 이유를 분리하고 기밀이나 대화 원문을 observation에 넣지 않는다.
3. 분석이 끝나면 아래 명령을 한 번 실행한다. 개발자에게 지점 갱신을 따로 묻지 않는다. 단, scan 결과의 projectRegistered가 false이면 apply가 프로젝트를 DB에 새로 등록한다. 이미 받은 프로젝트별 승인이 없으면 apply를 중단하고 등록 원칙을 따른다. 필요한 근거를 아직 읽지 못했거나 결과가 잘렸거나 저장에 실패한 경우에는 지점을 넘기지 않는다.

## 분석 결과 저장

아래는 형식 예시다. range 전체를 이번 scan 값으로 교체하고 실제 대상만 남긴다.

```sh
har sync apply <<'JSON'
{
  "range": {"projectId":"inventory","branch":"main","base":"<이전 전체 ID>","tip":"<검토한 전체 ID>"},
  "reviews": [
    {"id":"<기존 Review ID>","observation":"products.py에서 마지막 상품 ID 기준 조회가 반영됐다."},
    {"topicId":"product-cache","question":"상품 캐시를 별도 저장소에 둘까?","observation":"cache.py에 외부 저장소 연결이 추가됐다. 도입 이유는 미확인이다."}
  ]
}
JSON
```

검토할 설계 변경이 없으면 같은 range와 함께 `"reviews": [], "noReviewsReason": "화면 문구만 수정됨"`처럼 실제 이유를 입력한다. 빈 목록으로 실패를 우회하지 않는다. 완료된 검토는 변경하지 않는다. 별도로 채택·기각할 새 질문이 있는지 판단한다.

결과의 lastReviewedCommit과 reviewIds를 확인한다. 관련 Git 근거는 review show의 gitChecks에 남는다. 새 후보는 PENDING이고 유예 건은 유예를 유지한다. 미결 검토의 완료를 기다리지 않는다. 지점 충돌이나 저장 실패 시 다시 scan하고 이미 저장된 후보와 대조한다. 이력이 분기되거나 사라진 경우에는 임의로 초기화하지 않는다.

## C4 모델 확인

저장소에 C4 모델 파일이 있으면 같은 tip으로 [병합 뒤 확인](../../syncing-c4-model/SKILL.md)을 이어서 수행한다. C4가 확인한 커밋은 모델 파일의 `verifiedCommit`에 따로 남으며 ADR 검토 지점과 다를 수 있다. 빠진 [ADR 참조](../../../resources/adr-links.md)도 함께 확인한다. 모델이 없으면 새로 만들지 않는다. 읽기 전용 요청에서는 모델을 고치지 않고 차이만 알린다.

채택 여부는 [기록 절차](record.md)에서 별도로 처리한다. 검토 지점 갱신은 ADR 채택이나 배포를 뜻하지 않는다.
