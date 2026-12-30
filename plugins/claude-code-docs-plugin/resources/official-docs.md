# Claude Code 공식 문서 조회

이 플러그인은 Claude Code 규격(필드 이름, 허용 값, 기본값, 이벤트, 설정 위치)을 사본으로 보관하지
않는다. 규격이 필요한 시점에 공식 문서의 해당 페이지를 직접 읽는다. 이 플러그인에 남아 있는
문서는 공식 문서에 없는 판단 기준과 저장소 규약뿐이다.

## 조회 규칙

1. **실제 환경부터 확인한다.** `claude --version`과 관련 하위 명령의 `--help`(예: `claude mcp --help`),
   대상 설정 파일을 읽는다. 인증 값은 응답에 노출하지 않는다.
2. **공식 페이지를 연다.** Claude Code에서는 내장 `claude-code-guide` 에이전트를 쓸 수 있으면 질문과
   함께 위임한다. 그렇지 않으면 아래 진입점의 페이지를 웹 조회 도구로 직접 연다. 페이지 주소가
   바뀌었으면 [문서 목차](https://code.claude.com/docs/llms.txt)에서 찾는다.
3. **검색 결과만으로 규격을 확정하지 않는다.** 웹 검색을 쓰면 `code.claude.com`, `platform.claude.com`,
   `docs.claude.com`으로 범위를 좁히고, 결과에 나온 페이지를 열어 본문으로 확인한다. 블로그·포럼·
   다른 제품 문서의 설명으로 필드·동작을 정하지 않는다.
4. **이번 작업에 필요한 절만 읽는다.** 한 필드를 고치는 요청이면 그 필드가 있는 절만 확인한다.
5. **버전 차이를 다룬다.** 문서가 설명하는 동작이 설치 버전보다 새로우면 그 차이를 알리고, 설치된
   버전에서 동작하는 방법을 택한다.
6. **확인하지 못한 것은 그렇게 말한다.** 공식 문서에 접근할 수 없으면 로컬에서 확인한 사실과 미확인
   규격을 구분해 보고하고, 최신 규격을 확인했다고 말하지 않는다. 기억에 의존해 필드를 만들어 내지 않는다.
7. **근거를 남긴다.** 결과 보고에 참고한 페이지 주소를 적는다.

## 진입점

| 주제 | 페이지 |
|---|---|
| 서브에이전트 | https://code.claude.com/docs/en/sub-agents |
| 스킬 | https://code.claude.com/docs/en/skills |
| 스킬 작성 모범 사례 | https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices |
| 훅 안내·레퍼런스 | https://code.claude.com/docs/en/hooks-guide · https://code.claude.com/docs/en/hooks |
| MCP | https://code.claude.com/docs/en/mcp |
| 플러그인 | https://code.claude.com/docs/en/plugins/overview · 매니페스트 https://code.claude.com/docs/en/plugins/manifest-reference |
| 마켓플레이스 | https://code.claude.com/docs/en/plugins/marketplace-reference |
| 설정 | https://code.claude.com/docs/en/settings · https://code.claude.com/docs/en/settings-reference |
| 메모리(CLAUDE.md) | https://code.claude.com/docs/en/memory |

목록에 없는 주제는 문서 목차에서 찾는다. 페이지 주소 끝에 `.md`를 붙이면 마크다운 본문을 받을 수 있다.
