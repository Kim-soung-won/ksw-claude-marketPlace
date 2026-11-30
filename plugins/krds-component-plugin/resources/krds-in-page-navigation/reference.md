# 콘텐츠 내 탐색 상세

출처: 「디지털 정부서비스 UI/UX 가이드라인(2025.08)」 Ⅳ. 컴포넌트 > 탐색 > 05. 콘텐츠 내 탐색(308~316쪽).

## 개요 (308~310쪽)

콘텐츠 내 탐색은 본문 구조를 훑어보고 원하는 콘텐츠로 빠르게 이동하게 하는 탐색 수단이다. 스크롤 시 특정 위치에 고정돼 목차 역할을 하고, 항목을 클릭하면 연결된 섹션으로 스크롤된다.

### 용례

| 구분 | 경우 | 설명 |
|---|---|---|
| 적합 | 구조화된 콘텐츠이며 화면이 길 때 | 3개 이상 개별 섹션 또는 뷰포트 높이 3배를 넘는 본문 |
| 부적합 | 화면이 짧을 때 | 스크롤이 거의 필요 없으면 제공하지 않아도 된다 |
| 부적합 | 콘텐츠가 구조화되지 않았을 때 | 계층이 없는 본문에는 쓸 수 없다 |
| 부적합 | 무한 스크롤 사용 시 | 구현할 수 없고 실용성이 없다 |
| 부적합 | 서비스 정보 구조 탐색 | 사이드 메뉴 등 서브 메뉴를 쓴다 |
| 부적합 | 필터 목록 표시 | 콘텐츠 필터 목록에 쓰지 않는다 |

### 구조 (310쪽)

| 번호 | 요소 | 설명 |
|---|---|---|
| 1 | 제목 | 목록 제목. '이 페이지의 구성', '목차' 같은 설명적 제목으로 기능 이해를 돕는다 |
| 2 | 개요 목록 | 본문 섹션 제목 링크 목록. 클릭하면 해당 섹션으로 이동 |
| 3 | 활성화 상태 인디케이터 | 탐색 중인 섹션을 알리는 시각 표시. 사용자가 해당 섹션에 있을 때 활성화 |

## 사용성 가이드라인 (311~312쪽)

1. **적절한 너비로 표현한다.** 충분히 넓고, 텍스트 길이에 따라 줄 바꿈이 생기지 않는 일관된 너비로 정의해 버튼·다른 컨트롤과 혼동되지 않게 한다.
2. **본문 우측에 표시한다.** 자연스러운 읽기 순서를 고려해 본문 다음에 둔다. 왼쪽→오른쪽으로 읽는 한글 화면에서는 기본 콘텐츠 오른쪽이 적절하다.
3. **개요 목록 텍스트는 연결된 섹션 제목과 일치시킨다.**
4. **목록 수준은 최대 3단계까지 쓴다.** 지나치게 세분하면 구조 파악이 어렵다. 가능하면 1단계로 구성한다.

## 플랫폼에 대한 고려 사항 (313쪽)

1. **모바일에서는 제목과 본문 사이에 둔다.** 너비가 부족하면 특정 위치에 고정하지 않는다. 구조가 복잡해 목록이 길면 디스클로저 같은 확장 가능한 섹션으로 제공할 수 있다.

## 접근성 가이드라인 (314~315쪽)

| # | 지침 | 근거 |
|---|---|---|
| 1 | 키보드로 접근·조작 가능하게 한다. Tab으로 항목 탐색, Enter로 링크 실행, 호버·포커스 상태를 마우스와 키보드 모두로 활성화할 수 있어야 한다. | KWCAG 2.2 키보드 사용 보장, WCAG 2.1 Keyboard (A) |
| 2 | 제목과 본문 사이(본문 전)에 마크업해 구조 파악 후 섹션에 바로 접근하게 한다. | KWCAG 2.2 콘텐츠의 선형화, WCAG 2.1 Meaningful Sequence (A), Consistent Navigation (AA) |
| 3 | 키보드로 링크를 실행하면 화면과 함께 초점이 해당 섹션으로 이동한다. 마우스로 실행하면 초점은 선택한 링크에 유지된다. | KWCAG 2.2 초점 이동과 표시, WCAG 2.1 Focus Order (A) |
| 4 | 링크 목록에 `<h1>`을 쓰지 않는다. 화면 대표 제목 `<h1>`과 중복된다. | KWCAG 2.2 제목 제공, WCAG 2.1 Info and Relationships (A) |

사용성 2(시각적으로 본문 우측)와 접근성 2(마크업은 본문 앞)는 시각 배치와 DOM 순서를 각각 규정한다. DOM에서는 본문 앞에 두고 CSS 그리드 등으로 우측에 표시하면 둘을 함께 충족한다.

## 상호작용 가이드라인 (316쪽)

| 구분 | 입력 | 동작 |
|---|---|---|
| 목록 탐색 | Tab, Shift+Tab | 링크를 순차 탐색 |
| 섹션 이동 | Click | 해당 섹션으로 화면 스크롤 |
| 섹션 이동 | Enter, Space | 초점이 있는 링크의 섹션으로 스크롤하고, 섹션 제목 또는 섹션 자체로 초점 이동 |

원문은 Space 키 실행도 명시한다. 네이티브 `<a>`는 Space로 실행되지 않으므로 이 표를 따르려면 Space 처리를 추가해야 한다.

## 구현 예

```html
<div class="page-layout">
  <h1>여권 발급 안내</h1>
  <nav class="krds-in-page-nav" aria-labelledby="toc-title">
    <h2 id="toc-title">이 페이지의 구성</h2>
    <ul>
      <li><a href="#target">발급 대상</a></li>
      <li><a href="#documents">구비 서류</a></li>
      <li><a href="#fee">수수료</a></li>
    </ul>
  </nav>
  <main class="content">
    <section id="target"><h2 tabindex="-1">발급 대상</h2>…</section>
  </main>
</div>
```

```css
.page-layout { display: grid; grid-template-columns: 1fr 16rem; }
.page-layout h1 { grid-column: 1 / -1; }
.krds-in-page-nav { grid-column: 2; grid-row: 2; position: sticky; top: 0; align-self: start; }
.content { grid-column: 1; grid-row: 2; }
@media (max-width: 768px) {
  .page-layout { grid-template-columns: 1fr; }
  .krds-in-page-nav, .content { grid-column: 1; grid-row: auto; position: static; }
}
```

```js
const toc = document.querySelector('.krds-in-page-nav');
toc.addEventListener('keydown', (event) => {
  const link = event.target.closest('a');
  if (!link || (event.key !== 'Enter' && event.key !== ' ')) return;
  event.preventDefault();
  const heading = document.querySelector(link.hash).querySelector('h2, h3, h4');
  heading.scrollIntoView();
  heading.focus();
});
```

- 키보드 실행은 섹션 제목으로 초점을 옮기고, 마우스 클릭은 기본 앵커 이동으로 두어 초점이 링크에 남게 한다.
- 활성 섹션 인디케이터는 `IntersectionObserver`로 보이는 섹션을 감지해 해당 링크에 클래스를 붙이는 방식으로 구현할 수 있다.
