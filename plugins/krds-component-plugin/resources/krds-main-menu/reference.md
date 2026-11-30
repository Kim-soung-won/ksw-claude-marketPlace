# 메인 메뉴 상세

출처: 「디지털 정부서비스 UI/UX 가이드라인(2025.08)」 Ⅳ. 컴포넌트 > 탐색 > 02. 메인 메뉴(263~279쪽).

## 개요 (263~270쪽)

메인 메뉴는 사용자가 서비스의 정보 구조를 탐색할 때 가장 많이 쓰는 메뉴다. 보통 헤더와 함께 거의 모든 화면에 제공되며 자주 방문하거나 중요한 화면으로 가는 링크를 담는다. 빈번한 일차 이동 수단이므로 쓰기 쉽게 설계해야 한다.

### 유형

| 플랫폼 | 유형 | 사용 조건 | 쪽 |
|---|---|---|---|
| PC | 단순 링크 | 하위 수준 메뉴가 없을 때 | 263 |
| PC | 드롭다운 | 2~3수준 메뉴가 있을 때(유형 1·유형 2 두 가지 배치 예시) | 264 |
| PC | 설명이 포함된 드롭다운 | 레이블이 어려운 용어·낯선 단어이거나 레이블만으로 화면 콘텐츠를 파악하기 어려울 때 | 265 |
| Mobile | 상단 탭 | 1~2수준 메뉴 | 266 |
| Mobile | 사이드 탭 | 2수준 이상 메뉴 | 267 |
| Mobile | 집중 탐색 레이어 | 사용자가 주로 특정 카테고리만 탐색하거나 3수준 이상 정보 구조일 때. 기본 화면에서 가장 하위 수준 메뉴를 실행하면 그 메뉴의 하위 목록만 보이는 화면으로 전환된다 | 268 |

### 구조 — PC (269쪽)

| 번호 | 요소 | 설명 |
|---|---|---|
| 1 | 레이블 | 메뉴 이름. 하위 수준이 없으면 링크, 있으면 버튼으로 동작 |
| 2 | 꺾쇠 아이콘 | 드롭다운 확장/축소 상태 표시 |
| 3 | 활성화된 메뉴 식별자 | 드롭다운이 확장된 메뉴의 변별성을 높이는 시각 단서 |
| 4 | 드롭다운 영역 | 하위 수준 메뉴를 담는 컨테이너 |
| 5 | 제목 | 드롭다운 영역의 제목. 최하위 수준 메뉴와 바로 연결된 요소가 제목이 된다 |
| 6 | 설명 | 레이블 이해를 돕는 간단한 설명 텍스트 |
| 7 | 유틸리티 링크 | 활성 메뉴와 관련해 자주 찾는 메뉴, 도움이 될 정보·링크 |

### 구조 — Mobile (270쪽)

| 번호 | 요소 | 설명 |
|---|---|---|
| 1 | 햄버거 아이콘 | 메뉴 레이어를 여는 아이콘 버튼 |
| 2 | 유틸리티 링크 | 화면 크기 조정, 언어 선택, 로그인, 자주 쓰는 메뉴 등 |
| 3 | 섹션 탐색 버튼 | 메뉴 섹션 구성을 확인·탐색하는 버튼. 정보 구조 깊이에 따라 레이어 상단 또는 왼쪽에 고정 |
| 4 | 레이블 | 메뉴 이름. 링크로 동작 |
| 5 | 검색어 입력 필드와 검색 버튼 | 메뉴가 많거나 구조가 깊을 때 메뉴 탐색을 돕는 부분 검색 |
| 6 | 상위 메뉴 이동 링크 | 하위 목록에서 기본 메뉴 레이어로 돌아가는 버튼(원문이 '링크'라는 이름에 '버튼'이라 설명한다) |

## 사용성 가이드라인 (271~275쪽)

1. **드롭다운 영역 안 레이블은 좌측 정렬한다.**(272쪽) 본문 그리드 기준 가장 왼쪽부터 하위 링크 목록을 배치해 항상 같은 위치에서 스캔하게 한다. 피해야 할 사례는 하위 목록을 해당 1수준 메뉴 아래에 맞춰 띄운 배치다.
2. **드롭다운 최대 높이는 뷰포트를 넘지 않게 하고, 넘으면 스크롤을 만든다.**(273쪽) 목록이 뷰포트 높이를 넘으면 브라우저 기본 스크롤이 아닌 드롭다운 영역 스크롤로 탐색하게 한다. 브라우저 스크롤을 쓰면 1수준 레이블이나 배경 마스크를 눌러 닫기까지 동작이 많고, 닫은 뒤 본문 중간부터 보게 된다.
3. **링크의 활성화·선택 상태를 명확히 구분한다.**(274쪽) 현재 화면이 사이트 구조 어디인지 알도록 활성 메뉴 링크를 구분한다.
4. **드롭다운 영역에 제목을 제공한다.**(274쪽) 어떤 메뉴의 하위 목록을 보는지 직관적으로 알게 한다. 원문은 "사이드 메뉴에 메인 화면이 존재하는 경우 제목은 링크로 사용될 수 있다"고 쓴다. 맥락상 해당 메뉴 그룹에 대표(메인) 화면이 있을 때 제목을 링크로 쓸 수 있다는 뜻으로 보이나 원문 표현을 그대로 옮긴다.
5. **링크 개수를 최소화한다.**(274쪽) 꼭 필요한 링크만 두어 빠르게 파악하고 선택 혼동을 막는다.
6. **정보 구조를 적절히 반영해 메인 메뉴를 구성하고 최대 3수준을 쓴다.**(275쪽) 구조가 깊은데 메뉴가 지나치게 간결하면 원하는 정보에 접근하기 어렵다.
7. **링크명에 이해하기 쉬운 용어를 쓴다.**(275쪽) 전문 용어·낯선 용어는 탐색 시간을 늘리고 원하는 화면을 못 찾게 한다.
8. **링크는 우선순위에 따라 배치한다.**(275쪽) 이용 빈도가 높고 중요한 링크일수록 좌측에 둔다.
9. **마우스오버로 드롭다운을 확장하지 않는다.**(275쪽) 작은 영역에 마우스를 고정하기 어려운 사용자가 있고 터치 스크린에서는 마우스오버가 동작하지 않는다. 클릭이나 키보드 탐색으로 확장한다.

## 플랫폼에 대한 고려 사항 (276쪽)

1. **화면 너비가 충분하면 1수준 메뉴 전체를 볼 수 있게 표현한다.** 모바일에서는 별도 페이지·영역으로 메뉴를 숨기고 햄버거 아이콘으로 열 수 있다. 피해야 할 사례는 넓은 화면에서도 1수준 메뉴를 숨긴 경우다.

## 접근성 가이드라인 (277~278쪽)

| # | 지침 | 근거 |
|---|---|---|
| 1 | 메뉴 전체 컨테이너를 `<nav>`로 감싸거나 `role="navigation"`으로 지정해 내비게이션임을 알린다. `aria-label="메인 메뉴"`를 주면 역할이 더 명확하다. | KWCAG 2.2 제목 제공, WCAG 2.1 Info and Relationships(원문에 수준 표기 없음, 다른 항목 기준 A) |
| 2 | `<h2>`~`<h6>`, `<ul>`, `<li>`로 메뉴 링크의 계층 구조를 표현한다. | KWCAG 2.2 제목 제공, WCAG 2.1 Info and Relationships (A) |
| 3 | 활성 메뉴 정보를 `aria-current`로 스크린 리더에 전달한다. 드롭다운이 활성화된 상태에는 `aria-current="true"`, 현재 화면 링크에는 `aria-current="page"`. | WCAG 2.1 Name, Role, Value (A) |
| 4 | 메뉴 링크를 키보드로 접근할 수 있게 하고, 키보드로 드롭다운을 실행·탐색할 수 있는지 점검한다. | KWCAG 2.2 키보드 사용 보장, WCAG 2.1 Keyboard (A), No Keyboard Trap (A) |
| 5 | 키보드 초점이 메뉴 계층 순서대로 이동하게 한다. 계층을 표현하지 않거나 초점 순서를 임의로 조작하면 보조 기술 사용자가 혼동한다. | KWCAG 2.2 초점 이동과 표시, WCAG 2.1 Focus Order (A) |

## 상호작용 가이드라인 (279쪽)

### 메뉴 영역 확장 및 축소

| 입력 | 동작 |
|---|---|
| Click | 메뉴를 클릭하면 하위 메뉴가 펼쳐진다. 활성 1수준 메뉴를 다시 클릭하거나 헤더·메인 메뉴 영역 밖을 클릭하면 접힌다 |
| Enter | 초점을 가진 메뉴에서 누르면 하위 메뉴가 펼쳐지고, 활성 1수준 메뉴에서 다시 누르면 접힌다 |
| Esc | 펼친 드롭다운이 모두 접히고 그 상위 1수준 메뉴로 초점이 이동한다 |

원문은 이 표에서 '메뉴 링크'라고 부르지만, 구조 설명상 하위 수준이 있는 레이블은 버튼으로 동작한다.

### 메뉴 링크 탐색

| 입력 | 동작 |
|---|---|
| Tab | 1수준 메뉴 링크에 순차 접근 |
| ↑, ↓ | 초점을 받아 활성화된 메뉴의 하위 목록을 순회. 첫 항목에서 ↑는 마지막 항목으로, 마지막 항목에서 ↓는 첫 항목으로 이동 |

## 구현 예

```html
<nav class="krds-main-menu" aria-label="메인 메뉴">
  <ul>
    <li>
      <button type="button" aria-expanded="false" aria-controls="menu-policy">정책</button>
      <div id="menu-policy" class="krds-main-menu__dropdown" hidden>
        <h2>정책</h2>
        <ul>
          <li><a href="/policy/field">분야별 정책</a></li>
          <li><a href="/policy/target" aria-current="page">대상별 정책</a></li>
          <li><a href="/policy/plan">업무 계획</a></li>
        </ul>
      </div>
    </li>
    <li><a href="/news">뉴스/보도자료</a></li>
  </ul>
</nav>
```

```css
.krds-main-menu__dropdown {
  max-height: calc(100vh - var(--header-height));
  overflow-y: auto;
}
```

```js
const nav = document.querySelector('.krds-main-menu');

function setOpen(trigger, open) {
  trigger.setAttribute('aria-expanded', String(open));
  if (open) trigger.setAttribute('aria-current', 'true');
  else trigger.removeAttribute('aria-current');
  document.getElementById(trigger.getAttribute('aria-controls')).hidden = !open;
}

function closeAll() {
  nav.querySelectorAll('[aria-expanded="true"]').forEach((t) => setOpen(t, false));
}

nav.addEventListener('click', (event) => {
  const trigger = event.target.closest('button[aria-controls]');
  if (!trigger) return;
  const open = trigger.getAttribute('aria-expanded') !== 'true';
  closeAll();
  setOpen(trigger, open);
});

nav.addEventListener('keydown', (event) => {
  const openTrigger = nav.querySelector('[aria-expanded="true"]');
  if (!openTrigger) return;
  if (event.key === 'Escape') {
    closeAll();
    openTrigger.focus();
    return;
  }
  if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return;
  const links = [...document.getElementById(openTrigger.getAttribute('aria-controls')).querySelectorAll('a')];
  const index = links.indexOf(document.activeElement);
  const step = event.key === 'ArrowDown' ? 1 : -1;
  const next = index === -1 ? (step === 1 ? 0 : links.length - 1) : (index + step + links.length) % links.length;
  event.preventDefault();
  links[next].focus();
});

document.addEventListener('click', (event) => {
  if (!event.target.closest('#header')) closeAll();
});
```

`aria-current="true"`를 펼친 1수준 버튼에 붙이는 방식과 `--header-height` 변수는 구현 선택이다. 원문은 활성 드롭다운에 `aria-current="true"`를 준다는 것과 뷰포트를 넘지 않는 최대 높이만 규정한다.
