# 화면 크기 조정 상세

출처: 「디지털 정부서비스 UI/UX 가이드라인(2025.08)」 Ⅳ. 컴포넌트 > 설정 > 02. 화면 크기 조정(727~736쪽).

## 개요 (727~728쪽)

화면 크기 조정은 텍스트를 포함한 화면 정보를 확대·축소하는 요소다. 읽을 수 있는 글자 크기와 조작할 수 있는 요소 크기는 사용자마다 다르다. 기기·사용자 에이전트 설정으로 표시 방식을 바꿀 수 있지만, 이 기능이 필요한 사용자는 관련 설정을 찾기 어려울 가능성이 높으므로 서비스 자체에서 제공하고 접근하기 쉽게 만드는 것이 중요하다.

### 구조 (727~728쪽)

| 번호 | 요소 | 설명 |
|---|---|---|
| 1 | 아이콘과 레이블 | 화면 크기 조정 옵션 목록을 실행하는 버튼의 이름 |
| 2 | 옵션 | 선택 가능한 배율 목록 |
| 2-a | 작게 | 90% 축소 |
| 2-b | 보통 | 100%, 기본 크기 |
| 2-c | 조금 크게 | 110% 확대 |
| 2-d | 크게 | 130% 확대 |
| 2-e | 가장 크게 | 150% 확대 |
| 3 | 선택값 | 옵션 목록에서 선택한 값 |

728쪽은 구조 그림만 있다.

## 사용성 가이드라인 (729~732쪽)

1. **옵션 레이블을 명확하게 제공한다.** (730쪽) 텍스트 레이블 없이 글자 크기를 보여 주는 아이콘이나 배율만 표시하면 이해하기 어려울 수 있으므로 설명적 레이블을 함께 준다.
2. **옵션을 5개 이내로 제공한다.** (731쪽) 서비스 특성에 따라 확대·축소 옵션을 더하거나 뺄 수 있다. 옵션이 많을수록 인지 부담이 커지므로 5개 이내가 바람직하다.
3. **반응형 레이아웃 사용을 고려한다.** (732쪽) 1920×1080 모니터에서 사용자 에이전트 확대로 400%까지 확대하면 뷰포트 너비가 480px로 줄어 모바일 레이아웃으로 전환된다. DPR(Device Pixel Ratio) 2인 고해상도 모니터는 200% 확대 시 뷰포트 너비가 480px가 된다. 확대 시 콘텐츠를 문제없이 표시하려면 반응형 레이아웃이 유리하다.

## 플랫폼 고려사항 (733쪽)

모바일 애플리케이션에서는 ‘화면 크기 조정’ 컴포넌트 대신 사용자에게 익숙한 설정 화면에서 동등한 기능을 제공할 수 있다.

## 접근성 가이드라인 (734쪽)

| # | 지침 | 근거 |
|---|---|---|
| 1 | 화면 크기를 조정해도 콘텐츠가 가려지거나 기능이 손실되지 않게 한다. 기본 크기의 콘텐츠·기능은 조정된 배율에서도 접근할 수 있어야 한다. 모든 것을 기본 배율과 같은 방식으로 쓸 필요는 없으며, 모바일 레이아웃에서 메인 메뉴가 햄버거 메뉴로 바뀌듯 접근 방식은 달라질 수 있으나 내용이 변형되면 안 된다 | WCAG 2.1 Resize Text (AA), Reflow (AA) |
| 2 | 확대했을 때 스크롤은 단일 방향으로 유지·생성되게 한다. 뷰포트가 좁아졌는데 배치가 조정되지 않아 영역 밖으로 밀려 스크롤이 생기면 읽는 데 더 많은 노력이 든다. 단, 이미지·멀티미디어·표처럼 본래 양방향으로 배치되는 콘텐츠와 모바일 레이아웃은 세로·가로 스크롤을 함께 쓸 수 있다 | WCAG 2.1 Reflow (AA) |

## 상호작용 가이드라인 (735~736쪽)

| 구분 | 입력 | 동작 |
|---|---|---|
| 목록 확장·축소 | Click | 컨테이너를 Click 하면 옵션 목록 확장/축소. 확장 상태에서 레이블·컨테이너·옵션 목록이 아닌 영역을 Click 하면 축소 |
| 목록 확장·축소 | Enter, Space | 컨테이너에 초점이 있으면 옵션 목록 확장/축소 |
| 목록 확장·축소 | Esc | 옵션 목록을 축소하고 컨테이너로 초점 이동 |
| 탐색 | Tab, Shift+Tab | 접근 가능해야 함 |
| 탐색 | Scroll | 옵션 목록에 스크롤이 생긴 경우 상/하 이동 |
| 옵션 선택 | Click | 옵션을 Click 하면 선택값 변경 |
| 옵션 선택 | Enter | 옵션에 초점이 있으면 해당 값을 선택하고 목록 축소 |
| 옵션 선택 | ↑, ↓ | 컨테이너에 초점이 있고 목록이 축소된 경우 이전/다음 옵션으로 선택값 변경 |

## 구현 예

```html
<div class="krds-resize">
  <button type="button" aria-expanded="false" aria-controls="resize-list">
    <svg aria-hidden="true" focusable="false" width="20" height="20">…</svg>
    화면 크기 <span data-selected>보통</span>
  </button>
  <ul id="resize-list" hidden>
    <li><button type="button" data-scale="0.9" aria-pressed="false">작게</button></li>
    <li><button type="button" data-scale="1" aria-pressed="true">보통</button></li>
    <li><button type="button" data-scale="1.1" aria-pressed="false">조금 크게</button></li>
    <li><button type="button" data-scale="1.3" aria-pressed="false">크게</button></li>
    <li><button type="button" data-scale="1.5" aria-pressed="false">가장 크게</button></li>
  </ul>
</div>
```

```css
html { font-size: calc(100% * var(--krds-scale, 1)); }
```

```js
const root = document.documentElement;
document.querySelectorAll('#resize-list [data-scale]').forEach((option) => {
  option.addEventListener('click', () => {
    root.style.setProperty('--krds-scale', option.dataset.scale);
    document.querySelectorAll('#resize-list [data-scale]').forEach((o) => o.setAttribute('aria-pressed', String(o === option)));
    document.querySelector('.krds-resize [data-selected]').textContent = option.textContent;
  });
});
```

루트 글자 크기를 바꾸는 방식은 `rem` 단위로 설계된 레이아웃에서만 전체가 함께 커진다. 원문은 구현 방식을 정하지 않으며, 어떤 방식이든 접근성 가이드라인 1·2(콘텐츠 손실 없음, 단일 방향 스크롤)를 확인한다.
