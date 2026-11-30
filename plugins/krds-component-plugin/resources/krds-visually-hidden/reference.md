# 숨긴 콘텐츠 상세

출처: 「디지털 정부서비스 UI/UX 가이드라인(2025.08)」 Ⅳ. 컴포넌트 > 콘텐츠 > 02. 숨긴 콘텐츠(747~751쪽).

## 개요 (747쪽)

숨긴 콘텐츠는 화면에 보이지 않지만 스크린 리더 사용자는 읽을 수 있게 설계한 컴포넌트다. 정안 사용자에게 불필요한 설명을 주지 않으면서 스크린 리더 사용자에게 시각 콘텐츠·상호작용 상태 등의 추가 정보를 전달한다.

원문 페이지 머리말이 '설정'으로 찍혀 있을 수 있으나 목차상 '콘텐츠' 그룹 02번이다.

### 용례 (747쪽)

| 구분 | 경우 |
|---|---|
| 사용하기 적합한 경우 | 텍스트가 아닌 콘텐츠에 대한 복잡한 설명 제공 / 지시 사항 전달·조작 방식 설명 / 요소나 화면의 상태 변화 정보 전달 |
| 사용하기 적합하지 않은 경우 | 전달하는 정보가 간결한 이미지 콘텐츠 / 요소에 접근 가능한 이름을 전달하려는 경우 |

## 사용성 가이드라인 (748~751쪽)

1. **숨긴 콘텐츠 대신 주변 정보나 시각 표시를 우선 고려한다.** (749쪽) 숨김 콘텐츠가 필요한 사용자 다수는 스크린 리더 음성과 화면 시각 정보를 함께 본다. 누구나 확인할 수 있게 시각적으로 표시하는 것이 바람직하며, 부가 설명이나 비텍스트 콘텐츠 설명이 필요할 때만 숨긴 텍스트를 준다.
2. **시맨틱 마크업을 한다.** (749쪽) 의미·역할에 맞는 태그를 쓰면 별도 설명 없이도 스크린 리더가 정보 특성(표·목록·제목 등)을 전달한다. 대부분의 스크린 리더는 주요 태그별 탐색 단축키나 단위별 탐색을 지원해 효율적으로 탐색할 수 있다.
3. **스크린 리더 탐지를 막는 스타일을 쓰지 않는다.** (749쪽) `visibility:hidden`·`display:none`은 시각적 플로에서 요소를 제거해 모두가 볼 수 없고 스크린 리더도 무시한다. 적절한 시각적 숨김 스타일을 쓰고 이 두 속성은 쓰지 않는다. 원문은 "코드 예제를 참조"하라고 하지만 추출 텍스트에는 코드 예제가 없다(아래 구현 예는 원문 규칙에 맞춰 작성).
4. **숨긴 콘텐츠의 크기 지정에 유의한다.** (750쪽) `width:0`, `height:0`, `font-size:0`, `line-height:0`은 마크업 태그와 스크린 리더 종류에 따라 정보가 무시될 수 있으므로 쓰지 않는다.
5. **대화형 요소를 숨길 때 상대적 위치 지정에 유의한다.** (750쪽) `<label>`·`<input>` 같은 대화형 요소를 `text-indent`·`top`·`left` 등으로 본래 영역 밖으로 옮기면 키보드나 스크린 리더 가상 초점이 접근할 때 포커스 링을 확인할 수 없다. 별도 값 대신 `top`·`left`를 `auto`로 유지한다.
6. **대화형 요소를 숨길 때 크기 지정에 유의한다.** (750쪽) 높이·너비를 1px로 지정하면 포커스 링을 확인할 수 없다. 시각적으로 표시할 대체 요소와 숨긴 대화형 요소의 크기를 같게 유지하고 `z-index`·`opacity`로 숨긴다. 키보드 사용자가 포커스 링을 볼 수 있게 별도 `outline`을 제공한다.
7. **서비스 언어를 바꿀 때 숨긴 텍스트의 언어도 바뀌게 한다.** (751쪽) 화면에 보이지 않아 번역·검토 과정에서 놓치기 쉽다.
8. **텍스트 편집기에 숨긴 콘텐츠 옵션을 제공한다.** (751쪽) 내·외부 작성자가 스크린 리더 사용자용 부가 설명을 넣을 수 있도록 입력란이나 관련 기능을 가진 편집기를 채택한다.
9. **스크린 리더 테스트를 수행한다.** (751쪽) 사용자 에이전트·스크린 리더는 주기적으로 업데이트되어 호환되지 않을 수 있다. 다양한 스크린 리더(예: SenseReader, VoiceOver, TalkBack)와 브라우저(예: Chrome, Edge, Safari) 조합으로 정기 테스트한다.

원문은 이 컴포넌트에 별도의 구조·접근성·상호작용 가이드라인 섹션을 두지 않았다.

## 구현 예

비대화형 텍스트 숨김(규칙 3·4 준수: `display:none`·`visibility:hidden`·크기 0 미사용).

```css
.krds-visually-hidden {
  position: absolute;
  inline-size: 1px;
  block-size: 1px;
  margin: -1px;
  padding: 0;
  overflow: hidden;
  clip-path: inset(50%);
  white-space: nowrap;
  border: 0;
}
```

1px 기법은 비대화형 텍스트에만 쓴다. 대화형 요소에는 규칙 6에 따라 쓰지 않는다.

대화형 요소 숨김(규칙 5·6 준수: 제자리·같은 크기·`opacity`·`z-index`·별도 `outline`).

```html
<span class="krds-check">
  <input type="checkbox" id="agree">
  <span class="krds-check__box" aria-hidden="true"></span>
  <label for="agree">개인정보 수집에 동의합니다</label>
</span>
```

```css
.krds-check { position: relative; display: inline-flex; align-items: center; gap: 8px; }
.krds-check input {
  position: absolute;
  inline-size: 24px;
  block-size: 24px;
  margin: 0;
  opacity: 0;
  z-index: 1;
}
.krds-check__box { inline-size: 24px; block-size: 24px; border: 1px solid currentColor; }
.krds-check input:focus-visible + .krds-check__box { outline: 2px solid currentColor; outline-offset: 2px; }
```

```html
<figure>
  <img src="complaints-2024.png" alt="2024년 월별 민원 처리 건수 막대 그래프" aria-describedby="chart-desc">
  <p id="chart-desc" class="krds-visually-hidden">1월 1,200건에서 시작해 7월 2,100건으로 가장 많았고, 12월 1,500건으로 줄었습니다.</p>
</figure>
<p class="krds-visually-hidden" aria-live="polite" id="upload-status"></p>
```

대화형 요소 예에서 `top`·`left`는 지정하지 않아 `auto`로 남는다. 마지막 예는 비텍스트 콘텐츠의 복잡한 설명과 상태 변화 안내(용례의 적합한 경우)다. 요소의 이름 자체를 숨긴 텍스트로 주는 것은 용례상 적합하지 않으므로 `<label>`·`aria-label` 등을 쓴다.
