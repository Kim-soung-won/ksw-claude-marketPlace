# krds-component-plugin

KRDS(범정부 UI/UX 디자인시스템)의 **컴포넌트**를 컴포넌트별 스킬로 명세한 플러그인이다.
정부·공공 서비스 화면을 설계·구현·검수할 때 필요한 컴포넌트 스킬만 골라 읽는다.

원본: 행정안전부 「디지털 정부서비스 UI/UX 가이드라인(2025.08)」 Ⅳ. 컴포넌트(217~752쪽).
각 문서에 원문 쪽수를 적었다. 원문 규칙을 재구성해 요약했으며, 판단이 애매하면 원문을 확인한다.

색상·타이포그래피·형태·레이아웃·아이콘·엘리베이션·선명한 화면 모드·디자인 토큰 값은
[`krds-style-plugin`](../krds-style-plugin/)이 담당한다. 두 플러그인을 함께 설치하는 것을 권장한다.

## 스킬

진입점은 `krds-component-overview`다. 그룹별 컴포넌트 목록과 비슷한 컴포넌트 간 선택 기준을 안내한다.

| 그룹 | 스킬 |
|---|---|
| 아이덴티티 | `krds-masthead`, `krds-identifier`, `krds-header`, `krds-footer` |
| 탐색 | `krds-skip-link`, `krds-main-menu`, `krds-breadcrumb`, `krds-side-navigation`, `krds-in-page-navigation`, `krds-pagination`, `krds-tab-bars` |
| 레이아웃·표현 | `krds-structured-list`, `krds-critical-alerts`, `krds-calendar`, `krds-disclosure`, `krds-modal`, `krds-badge`, `krds-accordion`, `krds-image`, `krds-carousel`, `krds-tab`, `krds-table`, `krds-splash-screen`, `krds-text-list` |
| 액션 | `krds-link`, `krds-button` |
| 선택 | `krds-radio-button`, `krds-checkbox`, `krds-select`, `krds-tag`, `krds-toggle-switch` |
| 피드백 | `krds-step-indicator`, `krds-spinner` |
| 도움 | `krds-help-panel`, `krds-tutorial-panel`, `krds-contextual-help`, `krds-coach-mark`, `krds-tooltip` |
| 입력 | `krds-date-input`, `krds-textarea`, `krds-text-input`, `krds-file-upload` |
| 설정 | `krds-language-switcher`, `krds-resize` |
| 콘텐츠 | `krds-accessible-multimedia`, `krds-visually-hidden` |

## 구성

- `skills/<스킬>/SKILL.md` — 호출 조건, 언제 쓰나, 구조, 핵심 규칙, 접근성·상호작용 핵심, 검수 체크리스트.
- `resources/<스킬>/reference.md` — 원문 섹션별 상세(용례·구조·사용성·접근성 근거·키보드 상호작용). 근거나 세부 항목이 필요할 때만 읽는다.
