# 기존 결정 이관

기존 기록에 이관 권한이 있는 경우에만 진행한다. 조사 요청에는 원본 읽기나 임시 조회를 사용한다.

1. 대상 프로젝트 루트의 `.architecture/project.yaml`에서 projectId를 확인한다. 원본과 별도로 채택된 문서만 모은 디렉터리를 준비한다. 제안과 유예 문서는 자동으로 Accepted로 바꾸지 않는다.
2. `har import --check --docs docs/adr`로 검사한다. 현재 디렉터리 바로 아래 README.md를 제외한 모든 .md가 대상이다. 파일명은 `<ID>.md` 또는 `<ID>-제목.md`로 둔다. 기존 중앙 DB가 있으면 트랜잭션 안에서 검사 후 롤백하고, 없으면 메모리 DB를 쓴다. 성공 시 wouldImport는 예상 건수다. 원본 파일은 변경하지 않는다.
3. 오류가 있으면 [양식](record.md)에 맞춰 사본을 보정한다. id, topicId, status, scope, recordedAt, decision을 확인한다. 문자열 scope는 실제 소유 범위를 확인한 후 `{projectId: ...}` 또는 `{common: true}` 객체로 변환한다. 화면·모듈 같은 세부 범위만 적용되는 문서는 범위를 넓히지 말고 `{projectId: ..., screen: ...}`처럼 세부 키를 함께 둔다. 기록일과 효력일을 구분하고 모르는 효력일은 추측하지 않는다. 참조 대상 누락, ID 중복, 기존 판본 차이가 있으면 대조 후 다시 검사한다.
4. 기존 DB는 `har backup "$NEW_BACKUP_FILE"`로 새 경로에 백업한다. 처음이라면 `har init` 후 `har import --docs docs/adr`을 실행한다. 기존 DB에도 검사한 명령에서 --check만 빼고 실행한다. 결과의 added, unchanged, revisionsAdded와 `har history "$ID"`를 확인한다.
5. 과거 판본까지 최초 이관할 경우 검사와 실행 모두에 `--archive docs/adr-history`를 추가한다. SHA256SUMS에는 각 보관본의 SHA-256과 파일명(`<ID>-r1.md`부터 연속된 순서)을 넣는다. 기존 저장소에 과거 판본을 뒤늦게 끼워 넣지 않는다.

확정된 기존 문서 한 건의 변경은 `har import "$ID" --docs docs/adr --expect "$HEAD_REVISION" --reason "$REASON" --check`로 검사한다. HEAD_REVISION은 history의 head다. 기존 원문과 비교해 의미가 바뀐 경우에만 --check를 빼고 실행한다. 진행 중인 Review의 채택은 review adopt를 사용한다.
