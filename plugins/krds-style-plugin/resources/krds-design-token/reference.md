# 디자인 토큰 상세

출처: 「디지털 정부서비스 UI/UX 가이드라인(2025.08)」 205~216쪽.

## 정의와 사용 이유 (205~207쪽)

- 디자인 시스템에서 반복 사용되는 디자인 속성을 추상화된 값의 변수로 정의한 코드다.
- KRDS 토큰은 디지털 취약계층을 고려해 설계되어 표준형 기관은 바로 적용할 수 있고, 확장형 기관은 부처 특성에 맞는 색상·모양을 테스트해 적용하면서 접근성 기준을 지키기 쉽다.

| 이유 | 내용 |
|---|---|
| 일관성 유지 | 표준형은 토큰을 그대로 사용. 확장형은 자유도가 있으나 KRDS 스타일 가이드와 토큰을 기반으로 관리하면 설계 원칙을 지킬 수 있다. |
| 협업 강화 | 디자이너와 개발자가 같은 공통 언어로 디자인을 이해·적용한다. |
| 접근성·표준화 | 명도 대비 관련 요소를 토큰으로 표준화해 접근성 기준 준수를 돕는다. |

## 토큰 흐름 (208쪽)

디자인 툴 토큰 → JSON 추출 → CSS 변수 변환 → HTML 적용. 디자인 툴이나 CSS에서 토큰 값을 고치면 HTML에 바로 반영된다.

## 토큰 레벨 (209~212쪽)

primitive 값을 바꾸면 참조하는 모든 스타일이 자동 갱신된다.

### primitive token

- color·typo·space·radius 등 기본 속성. primary·secondary·gray의 0~100 팔레트, 서체·굵기·사이즈, 간격 수치(4, 8, 16, 20 …).
- 다른 토큰의 참조 대상이므로 **직접 사용하지 않는다**.
- 예: `primary-50`, `gray-5`, `number-4`

### semantic token

- primitive를 참조해 특정 맥락의 의미·상태·역할을 나타낸다. 배경 색상, 아이콘 색상, 카드 내부 패딩, 작은 컴포넌트의 래디어스 등.
- 예: `color-icon-primary`, `color-border-gray-light`, `padding-card-large`, `title-body-medium`

### component token

- 버튼·입력 필드·카드 등 특정 컴포넌트에 직접 적용되는 속성으로 semantic을 참조한다. 버튼 색상·라인 색상, 인풋 래디어스 등.
- 예: `--namespace-component--theme-type-size-modifier`
- 디자인 툴은 시멘틱까지, 컴포넌트 토큰은 코드에서 정의한다(역할 분리). 디자인 툴의 input·button 등 이름이 붙은 토큰은 맥락적 의미를 부여한 시멘틱 토큰으로 본다.

## 표기 규칙 (213~214쪽)

큰 개념에서 세부 요소로 좁혀 간다.

### 시멘틱 토큰

```text
namespace - theme - category - component - type - modifier
```

시스템 네임스페이스, 테마, 카테고리, 속성, 변형 상태 등을 포함하며 디자인 툴에서 정의한다.

### 컴포넌트 토큰

```text
--namespace-component--theme-type-modifier
```

- 컴포넌트명을 다른 속성보다 먼저 쓰고 그 뒤에 대시 2개(`--`)를 붙여 구분한다.
- 네이밍 규칙을 지키되 새 속성은 가능하면 CSS 속성명을 차용한다.
- padding·margin에서 좌우가 같으면 `-x`, 상하가 같으면 `-y`. 예: `--namespace-component--type-padding-x`

### 사용 예

CSS 변수로 바로 정의:

```css
.krds-btn {
  --krds-btn--primary-background: var(--krds-color-button-primary-fill);
  --krds-btn--primary-color: var(--krds-color-text-inverse);
  --krds-btn--medium-padding-x: var(--krds-padding-6);
  background: var(--krds-btn--primary-background);
  color: var(--krds-btn--primary-color);
  padding-inline: var(--krds-btn--medium-padding-x);
}
```

SCSS 배열 + `@each`로 사이즈·컬러별 출력:

```scss
$krds-btn-sizes: (
  small: (height: 40px, padding-x: var(--krds-padding-5)),
  medium: (height: 48px, padding-x: var(--krds-padding-6)),
);
.krds-btn {
  @each $size, $props in $krds-btn-sizes {
    @each $prop, $value in $props {
      --krds-btn--#{$size}-#{$prop}: #{$value};
    }
  }
}
```

변수명과 값은 표기 규칙을 보여 주기 위한 예시다. 실제 시멘틱 토큰 이름은 프로젝트의 KRDS 토큰 JSON을 따른다.

- 컴포넌트 토큰은 각 CSS 컴포넌트 클래스 안에서 정의해 독립 관리한다.
- 레이아웃형 컴포넌트(헤더, 푸터 등)와 외부 플러그인 컴포넌트(캐러셀)는 컴포넌트 토큰을 따로 두지 않고 시멘틱 토큰으로 반영한다.

## 모드 전환 (215~216쪽)

Figma 라이브러리(local variable)에서 모드를 전환할 수 있다.

| 모드 | 전환 대상 |
|---|---|
| 선명한 화면 모드 (mode) | 보더 값, 색상. 기본/선명한 화면 두 모드가 적용되어 있고 고대비 명도 기준을 준수 |
| 반응형 모드 (responsive) | 글자 사이즈, 간격, 카드 패딩. 디바이스 large·small 대응 |

코드에서는 모드별 토큰을 같은 시멘틱 이름으로 재정의한다(속성 선택자 또는 미디어 쿼리).
