---
name: claude-maintenance
description: Claude Code용 서브에이전트·스킬·훅·MCP를 작성하거나, 서브에이전트 정의의 스펙 점검·의도대로 읽히는지 이해도 확인·컨텍스트 비용 진단을 요청할 때 사용한다. "서브에이전트 만들어줘", "agent.md 스펙 문제 있어?", "이 description 의도대로 읽히는지 확인해줘", "에이전트 비용 감사해줘" 같은 요청에 쓴다.
---

# claude-maintenance

요청에 맞는 업무 하나를 고른다. 각 업무 절차의 원본은 아래 문서다.

| 업무 | 수행 | 원본 절차 |
|---|---|---|
| Claude Code용 서브에이전트 정의를 공식 규격에 맞게 작성·수정한다. | 직접 수행 | [subagent 작성](../../resources/subagent-creator/procedure.md) |
| 기존 서브에이전트 정의의 스펙 준수를 읽기 전용으로 점검하고 리포트한다. | 직접 수행 | [정의 점검](../../resources/subagent-creator/spec-checklist.md) |
| 서브에이전트 정의가 의도를 모르는 독자에게도 같은 뜻으로 읽히는지 확인한다. | 시험·대조는 직접, 읽기는 `subagent-evaluator`에 위임 | [이해도 확인](../../resources/subagent-creator/comprehension-check.md) |
| Claude Code용 서브에이전트의 컨텍스트 구성과 비용 근거를 감사한다. | `subagent-cost-auditor`에 위임 | [subagent-cost-auditor](../../resources/subagent-cost-auditor/procedure.md) |
| Claude Code용 스킬과 참조 자료를 작성·수정한다. | `claude-skill-creator`에 위임 | [claude-skill-creator](../../resources/claude-skill-creator/procedure.md) |
| Claude Code용 훅 설정과 스크립트를 작성하거나 진단한다. | `hook-manager`에 위임 | [hook-manager](../../resources/hook-manager/procedure.md) |
| Claude Code에 연결할 MCP 서버·설정을 작성하거나 진단한다. | `mcp-server-creator`에 위임 | [mcp-server-creator](../../resources/mcp-server-creator/procedure.md) |

"직접 수행"은 현재 에이전트가 절차 문서를 읽고 그대로 수행한다.

"위임"은 해당 에이전트가 등록되어 있고 위임 도구를 쓸 수 있을 때 요청·대상 경로·범위를 전달해
위임하고, 반환된 결과를 그대로 전달한다. 에이전트를 쓸 수 없으면 원본 절차를 읽고 현재 에이전트가
직접 수행한다. 단, 이해도 확인은 예외다. 독자 에이전트를 쓸 수 없으면 생략하고 그 사실을 알린다
(의도를 아는 현재 에이전트가 대신 읽으면 확인이 되지 않는다).

결과는 절차 문서가 지정한 형식을 따른다.
