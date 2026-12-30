---
name: claude-maintenance
description: Claude Code용 서브에이전트·스킬·훅·MCP 서버 설정을 만들거나 고칠 때, 서브에이전트 정의의 스펙을 점검하거나 의도대로 읽히는지 확인할 때, 서브에이전트의 컨텍스트 비용을 진단할 때 사용한다. "서브에이전트 만들어줘", "SKILL.md 추가해줘", "PostToolUse로 포맷터 걸어줘", "settings.json에 hook 넣어줘", "Sentry MCP 연결해줘", "plugin.json에 mcpServers 넣어줘", "agent.md 스펙 문제 있어?", "이 description 의도대로 읽히는지 확인해줘", "에이전트 비용 감사해줘" 같은 요청에 쓴다.
---

# claude-maintenance

요청에 맞는 업무 하나를 고른다. 제품 규격은 사본 없이 [공식 문서 조회](../../resources/official-docs.md)
규칙에 따라 필요한 페이지만 확인한다.

| 업무 | 수행 | 원본 절차 |
|---|---|---|
| 서브에이전트 정의를 작성·수정한다. | 직접 수행 | [서브에이전트 작성](../../resources/subagent-creator/procedure.md) |
| 기존 서브에이전트 정의의 스펙 준수를 읽기 전용으로 점검한다. | 직접 수행 | [정의 점검](../../resources/subagent-creator/spec-checklist.md) |
| 서브에이전트 정의가 의도를 모르는 독자에게도 같은 뜻으로 읽히는지 확인한다. | 시험·대조는 직접, 읽기는 `subagent-evaluator`에 위임 | [이해도 확인](../../resources/subagent-creator/comprehension-check.md) |
| 스킬(SKILL.md)과 지원 파일을 작성·수정한다. | 직접 수행 | [스킬 작성](../../resources/claude-skill-creator/procedure.md) |
| 훅 설정과 스크립트를 작성하거나 진단한다. | 직접 수행 | [훅 작성](../../resources/hook-manager/procedure.md) |
| MCP 서버 설정을 연결·수정하거나 진단한다. | 직접 수행 | [MCP 서버 연결](../../resources/mcp-server-creator/procedure.md) |
| 서브에이전트의 컨텍스트 구성과 비용 근거를 실사용 기록으로 감사한다. | `subagent-cost-auditor`에 위임 | [비용 감사](../../resources/subagent-cost-auditor/procedure.md) |

"직접 수행"은 현재 에이전트가 절차 문서를 읽고 그대로 수행한다.

"위임"은 해당 에이전트가 등록되어 있고 위임 도구를 쓸 수 있을 때 요청·대상 경로·범위를 전달하고,
반환된 결과를 그대로 전달한다. 비용 감사는 에이전트를 쓸 수 없으면 원본 절차를 직접 수행한다.
이해도 확인은 예외다. 독자 에이전트를 쓸 수 없으면 생략하고 그 사실을 알린다(의도를 아는 현재
에이전트가 대신 읽으면 확인이 되지 않는다).
