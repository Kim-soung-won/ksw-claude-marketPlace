---
name: krds-design-token
description: KRDS 디자인 토큰을 정의·명명·변환하거나 코드에 적용할 때 사용한다. primitive·semantic·component 3단계 토큰 레벨, 디자인 툴 JSON → CSS 변수 흐름, 시멘틱 토큰과 컴포넌트 토큰(--namespace-component--theme-type-modifier) 표기 규칙, -x/-y 축약, SCSS 배열과 @each 출력, 선명한 화면 모드와 반응형 모드 전환을 다룬다. "KRDS 토큰 이름 지어줘", "컴포넌트 토큰 만들어줘", "토큰 JSON을 CSS 변수로", "primitive 토큰 직접 써도 돼?", "고대비 모드 토큰 전환" 같은 요청에 적용한다.
---

# KRDS 디자인 토큰 (Design token)

출처: 「디지털 정부서비스 UI/UX 가이드라인(2025.08)」 205~216쪽. 표기 규칙 예시와 SCSS 패턴은 [디자인 토큰 상세](../../resources/krds-design-token/reference.md)를 읽는다.

## 핵심 규칙

1. 토큰은 색상·글자·간격·그림자 등 스타일 속성을 변수로 코드화한 것이다. 표준형은 KRDS 토큰을 **그대로** 쓰고, 확장형은 KRDS 토큰 구조를 기반으로 기관 값을 바꿔 쓴다.
2. 흐름: 디자인 툴의 토큰 → **JSON 추출** → **CSS 변수 변환** → HTML 적용.
3. **레벨**

| 레벨 | 정의 | 예 | 직접 사용 |
|---|---|---|---|
| primitive | 팔레트·서체·굵기·크기·간격 수치 | `primary-50`, `gray-5`, `number-4` | 하지 않음 |
| semantic | primitive를 참조해 맥락·역할 부여 | `color-icon-primary`, `color-border-gray-light` | 함 |
| component | semantic을 참조해 특정 컴포넌트에 적용 | `--namespace-component--theme-type-size-modifier` | 함(코드에서 정의) |

4. 디자인 툴에서는 **시멘틱까지만** 정의하고 컴포넌트 토큰은 **코드에서** 정의한다. 디자인 툴에 input·button 같은 이름이 있어도 시멘틱 토큰으로 본다.
5. **시멘틱 표기**: `namespace-theme-category-component-type-modifier`.
6. **컴포넌트 표기**: `--namespace-component--theme-type-modifier`. 컴포넌트명을 맨 앞에 두고 뒤에 대시 2개(`--`)로 구분, 새 속성명은 CSS 속성명을 차용, 좌우 같으면 `-x`, 상하 같으면 `-y`.
7. 컴포넌트 토큰은 각 컴포넌트 CSS 클래스 안에서 정의해 독립 관리한다. 사이즈·컬러별 반복은 SCSS 배열 + `@each`로 출력할 수 있다.
8. 레이아웃형 컴포넌트(헤더·푸터 등)와 외부 플러그인 컴포넌트(캐러셀)는 컴포넌트 토큰 없이 시멘틱 토큰을 직접 쓴다.
9. **모드**: mode(기본/선명한 화면 — 보더 값·색상 전환), responsive(large/small — 글자 크기·간격·카드 패딩 전환).

## 검수 체크리스트

- [ ] 컴포넌트·화면 코드가 primitive 토큰을 직접 참조하지 않는다.
- [ ] 컴포넌트 토큰이 semantic 토큰을 참조하고 표기 규칙을 지킨다.
- [ ] 선명한 화면 모드·반응형 전환이 토큰 재정의로 이루어진다.
- [ ] 하드코딩된 색·크기·간격 값이 없다.
