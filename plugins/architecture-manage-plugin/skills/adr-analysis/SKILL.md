---
name: adr-analysis
description: 기존 ADR·HAR의 채택 이유와 효력, 대체 경로를 조회하거나 코드·문서·Git 이력에서 설계 후보의 근거를 조사할 때 사용한다. “이 결정이 아직 유효해?”, “조회 방식을 바꾼 이유를 찾아줘” 같은 질문에 사실과 추론을 구분해 답한다.
allowed-tools: Bash(har --doctor), Bash(har status), Bash(har context), Bash(har context *), Bash(har history *), Bash(har review list), Bash(har review list *), Bash(har review show *), Bash(har sync scan), Bash(har sync scan *), Bash(har common list), Bash(har common list *), Bash(har reference list), Bash(har reference list *), Bash(har alternative history *), Bash(har term find *), Bash(har correction list), Bash(har correction list *)
---

# ADR과 HAR 조사

현재 세션에서 개발자가 해당 프로젝트의 ADR 등록을 거절했다면 자동 조사와 ADR 기반 설계 개입을 생략한다. 공통 용어와 네이밍 지원만 유지하고 등록을 다시 권하지 않는다.

HAR은 하네스 자체의 결정을 구분한 ADR이다. `har`는 실행 명령이다. 기존 순번(ADR-001, HAR-001 등)과 신규 22자 UUID 모두 저장된 ID 그대로 조회한다.

프로젝트 루트에서 실행한다. Claude Code에서는 플러그인의 bin/har가 PATH에 연결되므로 `har`를 직접 호출한다. Codex 등에서 경로가 없거나 동명 명령과 충돌하면 이 SKILL.md가 있는 디렉터리 기준 `../../bin/har`의 절대 경로를 인용해 사용한다. 동봉한 실행 파일은 macOS Apple Silicon용이다.

- 환경은 `har --doctor`, 중앙 DB의 상태는 `har status`로 확인한다. 프로젝트는 저장소의 `.architecture/project.yaml`에서 찾는다. 프로젝트가 불분명하면 이름이나 경로만으로 귀속을 추정하지 않는다.
- 작업에 맞춰 [조회 경로](../adr-management/references/context.md)를 선택한다. `har context`는 필요할 때 프로젝트 결정을 살펴보는 도구다. 공통 원칙의 분류와 프로젝트의 실제 채택 여부를 구분한다.
- 예시 ID는 실제 프로젝트의 문서 ID로 바꾼다. 기본 조회는 `har ADR-001`처럼 한다. 특정 시점은 `--at 2026-12-22T00:00:00Z`로 지정한다. 날짜만 주어지면 project.yaml의 timeZone(없으면 Asia/Seoul) 자정을 UTC로 변환한다.
- `selection`이 `superseded`면 원래 결정과 `supersededBy`의 현재 결정을 구분하고 `replacementPath`로 근거를 찾는다. `retired`면 효력이 확정된 `retires` 결정으로 폐기된 것이므로 현행 결정으로 전달하지 않고 폐기한 결정을 함께 알린다. `needs_review`이면 어느 한 결정을 임의로 선택하지 않는다. 후보 수는 유효 결정 수와 다르다.
- 조회 결과의 related는 이 결정이 가리키는 관계, referencedBy는 이 결정을 가리키는 프로젝트·공통 결정이다. 각 항목의 decision과 selection으로 상대 결정이 지금도 유효한지 함께 알린다. 중앙 DB 조회에는 같은 Topic의 reviews와 판본에 연결된 evidence 요약도 포함된다. 전제가 바뀌는 변경이면 referencedBy 중 dependsOn 항목부터 검토 대상으로 알린다.
- 대안을 과거에 검토했는지는 `har alternative history --name "$NAME"`으로 찾는다. 공통 대안은 다른 프로젝트의 Review 사용 이력도 나온다. 이름이 같아도 설계가 다를 수 있으므로 design과 context를 비교한다. 용어·약어·코드값은 `har term find "$QUERY"`로 공통 정의를 먼저 확인한다. 공통 ADR 전체와 이 프로젝트의 적용 상태는 `har common list`, 채택과 분기 기록은 `har reference list`, 과거 판단 교정은 `har correction list`로 확인한다.
- 이전 판본과 당시 관계는 `har history ADR-002`으로 확인한다. 이유나 대안은 `har ADR-002 --revision "$REVISION_ID" --raw`로 판본 원문을 읽는다. 효력일이 없는 과거 기록은 적용 시점을 추측하지 않는다.
- 사용자가 작업 중인 Markdown을 확인하려 하거나 DB를 사용할 수 없으면 `har --project "$PROJECT_ID" --docs "$ADR_DIR" ADR-001`로 지정한 문서만 임시 조회한다. 중앙 DB와 다른 결과가 나올 수 있음을 밝힌다. 실행 파일을 쓸 수 없으면 원문을 직접 확인한다.

메인 Agent와 조사 담당자는 같은 절차를 사용한다. 원문, 관련 결정, 코드와 변경 이력을 조사 목적에 맞게 선택한다. 확인한 사실, 근거 경로와 시점, 추론과 미확인 사항을 구분해 자연어로 보고한다. 기록이 없는 결정을 새로 남기는 작업은 메인 Agent의 adr-management가 맡는다.

조사 중 실제 프로젝트의 전제나 제약이 바뀌어 기존 선택을 다시 검토하게 되면 답변만 하고 끝내지 않는다. 예를 들어 외부 협력사도 접속하기로 정해져 로그인 방식을 다시 논의하는 경우다. 메인 Agent가 [adr-management](../adr-management/SKILL.md)로 전환해 같은 턴에 Review를 열고 관련 발화를 기록한다. 코드를 고치지 말라는 요청은 구현만 보류하라는 뜻이며 기록 제외가 아니다. 기존 결정의 이유나 효력만 묻는 조회와 가능성만 살펴보는 질문은 기록하지 않는다. 등록되지 않은 프로젝트라면 adr-management의 등록 확인을 먼저 따른다.

조사 결과를 개발자가 틀렸다고 바로잡으면 조사에서 끝내지 않고 메인 Agent가 [adr-management](../adr-management/SKILL.md)의 판단 교정으로 전환해 같은 턴에 기록한다.

조사 단계에서는 DB 초기화나 가져오기, 백업을 실행하지 않는다. 확인한 결정과 실제 구현·배포 상태를 구분한다.

## 분리 이력 조회

`extractedFrom`은 역사적 출처다. 새 ADR의 related에서 details.part, reason, details.originRevisionId와 originDecision(원본 판본 전체의 결정문)을 구분한다. 원문은 `har "$ID" --revision "$ORIGIN" --raw`로 확인한다. 원본의 referencedBy에서 분리된 ADR을 찾는다. 이 관계만으로 현재 의존, 대체, 폐기나 재검토를 추론하지 않는다. Markdown 임시 조회에는 과거 판본 ID가 없으므로 출처 검증은 원본 이력이 있는 DB에서 한다.
