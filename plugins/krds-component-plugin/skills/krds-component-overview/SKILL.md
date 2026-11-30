---
name: krds-component-overview
description: KRDS(범정부 UI/UX 디자인시스템) 컴포넌트로 정부·공공 서비스 화면을 구성하거나 검수할 때, 필요한 UI 요소가 어떤 KRDS 컴포넌트에 해당하는지 고르고 해당 컴포넌트 스킬로 안내한다. 아이덴티티·탐색·레이아웃·표현·액션·선택·피드백·도움·입력·설정·콘텐츠 10개 그룹 46종의 목록과 비슷한 컴포넌트 간 선택 기준을 다룬다. "KRDS 컴포넌트로 화면 짜줘", "이건 어떤 KRDS 컴포넌트 써야 해?", "정부 사이트 화면 컴포넌트 검수", "아코디언이랑 디스클로저 차이" 같은 요청에 적용한다.
---

# KRDS 컴포넌트 안내

출처: 「디지털 정부서비스 UI/UX 가이드라인(2025.08)」 Ⅳ. 컴포넌트(217~752쪽). 컴포넌트는 과업과 무관하게 일관되게 쓰이는 UI의 가장 작은 단위이며, 각 컴포넌트 가이드는 용례·구조·사용성·접근성·상호작용·플랫폼 고려 사항을 다룬다.

## 적용 순서

1. 화면에 필요한 UI 요소를 아래 표에서 찾아 해당 스킬만 읽는다.
2. 색·글자·radius·간격·엘리베이션 값은 `krds-style-plugin`의 스타일 스킬을 따른다. 표준형·확장형 판정은 `krds-style-overview`.
3. 검수할 때는 각 스킬의 검수 체크리스트를 화면 단위로 모아 보고한다.

## 컴포넌트 목록

| 그룹 | 컴포넌트 → 스킬 |
|---|---|
| 아이덴티티 | 공식 배너 `krds-masthead` · 운영기관 식별자 `krds-identifier` · 헤더 `krds-header` · 푸터 `krds-footer` |
| 탐색 | 건너뛰기 링크 `krds-skip-link` · 메인 메뉴 `krds-main-menu` · 브레드크럼 `krds-breadcrumb` · 사이드 메뉴 `krds-side-navigation` · 콘텐츠 내 탐색 `krds-in-page-navigation` · 페이지네이션 `krds-pagination` · 탭바 `krds-tab-bars` |
| 레이아웃·표현 | 구조화 목록 `krds-structured-list` · 긴급 공지 `krds-critical-alerts` · 달력 `krds-calendar` · 디스클로저 `krds-disclosure` · 모달 `krds-modal` · 배지 `krds-badge` · 아코디언 `krds-accordion` · 이미지 `krds-image` · 캐러셀 `krds-carousel` · 탭 `krds-tab` · 표 `krds-table` · 스플래시 스크린 `krds-splash-screen` · 텍스트 목록 `krds-text-list` |
| 액션 | 링크 `krds-link` · 버튼 `krds-button` |
| 선택 | 라디오 버튼 `krds-radio-button` · 체크박스 `krds-checkbox` · 셀렉트 `krds-select` · 태그 `krds-tag` · 토글 스위치 `krds-toggle-switch` |
| 피드백 | 단계 표시기 `krds-step-indicator` · 스피너 `krds-spinner` |
| 도움 | 도움 패널 `krds-help-panel` · 따라하기 패널 `krds-tutorial-panel` · 맥락적 도움말 `krds-contextual-help` · 코치마크 `krds-coach-mark` · 툴팁 `krds-tooltip` |
| 입력 | 날짜 입력 필드 `krds-date-input` · 텍스트 영역 `krds-textarea` · 텍스트 입력 필드 `krds-text-input` · 파일 업로드 `krds-file-upload` |
| 설정 | 언어 변경 `krds-language-switcher` · 화면 크기 조정 `krds-resize` |
| 콘텐츠 | 접근 가능한 미디어 `krds-accessible-multimedia` · 숨긴 콘텐츠 `krds-visually-hidden` |

## 자주 헷갈리는 선택

비슷한 컴포넌트 사이에서 고를 때는 두 스킬의 "언제 쓰나"를 함께 읽고 판단한다.

| 상황 | 비교할 스킬 |
|---|---|
| 기능 실행 vs 화면 이동 | `krds-button` · `krds-link` |
| 단일 선택 vs 복수 선택 vs 즉시 켜고 끄기 | `krds-radio-button` · `krds-checkbox` · `krds-toggle-switch` · `krds-select` |
| 접고 펼치는 콘텐츠 | `krds-accordion` · `krds-disclosure` · `krds-tab` |
| 페이지 상단 탭 vs 앱 하단 탭 | `krds-tab` · `krds-tab-bars` |
| 짧은 설명 vs 맥락 도움 vs 긴 도움 | `krds-tooltip` · `krds-contextual-help` · `krds-help-panel` · `krds-tutorial-panel` · `krds-coach-mark` |
| 사이트 전역 경고 vs 대화창 | `krds-critical-alerts` · `krds-modal` |
| 목록 표현 | `krds-text-list` · `krds-structured-list` · `krds-table` |
