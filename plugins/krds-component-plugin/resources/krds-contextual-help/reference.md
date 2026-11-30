# 맥락적 도움말 상세

출처: 「디지털 정부서비스 UI/UX 가이드라인(2025.08)」 Ⅳ. 컴포넌트 > 도움 > 03. 맥락적 도움말(620~635쪽).

## 개요 (620~622쪽)

컴포넌트 주변에 배치되어 그 컴포넌트의 상태나 관련 상세 정보를 제공한다. 정보 아이콘이나 도움 아이콘 버튼으로 사용자가 요청할 때만 화면에 표시된다.

### 용례 (620쪽)

| 구분 | 경우 |
|---|---|
| 사용하기 적합하지 않은 경우 | **컨트롤 요소의 레이블을 제공할 때**: 텍스트 레이블 없는 아이콘 단독 컨트롤의 레이블은 툴팁이 적절하다. |
| 사용하기 적합하지 않은 경우 | **과업 완료에 필요한 중요한 정보를 전달할 때**: 발견하지 못할 수 있으므로 팝오버에 숨기지 않는다. 인라인 도움말이나 도움 패널이 적합하다. |
| 사용하기 적합하지 않은 경우 | **간단한 추가 정보를 제공할 때**: 툴팁이나 인라인 도움말이 적절하다. |

원문에는 '사용하기 적합한 경우' 항목이 없다. 인라인 도움말은 이 가이드라인에서 별도 컴포넌트로 정의되지 않았으며 본문 안에 직접 표시하는 안내 텍스트를 뜻한다.

### 유형 (621쪽)

| 유형 | 아이콘 | 설명 | 예 |
|---|---|---|---|
| 정보 제공 | 정보(i) | 컴포넌트·레이블 옆에서 해당 요소의 부가 정보나 알면 도움이 되는 정보를 전달. 본문은 간략하지만 요소에 대한 구체적 안내를 담는다 | 비활성 컨트롤을 현재 쓸 수 없는 이유 |
| 도움 제공 | 물음표(?) | 사용자의 과업을 적극적으로 돕는 정보. 컴포넌트 자체나 이용에 관한 상세·심층 정보를 주며 이미지·동영상·링크 포함 가능 | 입력 방법 설명, 전문 용어 해설 |

### 구조 (622쪽)

| 번호 | 요소 | 설명 |
|---|---|---|
| 1 | 아이콘 버튼 | 도움말 표시를 토글. 유형에 따라 정보(i)·물음표(?) 아이콘 |
| 2 | 컨테이너 | 도움말 영역과 배경을 구분 |
| 3 | 제목 | 도움말 제목 |
| 4 | 본문 | 구체적 설명. 보통 짧은 단락이며 링크 포함 가능 |
| 5 | 닫기 버튼 | 컨테이너 안의 x 아이콘 버튼 |

## 사용성 가이드라인 (623~629쪽)

1. **아이콘 버튼은 도움을 줄 요소 주변에 둔다.** (624쪽) 컴포넌트나 레이블 옆에 두어 연관성을 명확히 한다.
2. **팝오버가 화면을 벗어나지 않게 한다.** (625쪽) 화면 밖에 배치되어 내부 콘텐츠가 가려지지 않게 한다.
3. **팝오버가 본문의 중요 콘텐츠를 가리지 않게 한다.** (626쪽) 활성화 버튼과 대상 본문 요소를 가리지 않는 표시 방향을 정한다.
4. **필수 정보를 맥락적 도움말에서만 제공하지 않는다.** (627쪽) 발견하지 못할 수 있으므로 필수 정보는 요약해 본문에 두고, 이용을 쉽게 하는 정보를 도움말로 준다.
5. **맥락적 도움말에서 다른 맥락적 도움말이나 모달을 실행하지 않는다.** (628쪽) 여러 팝업을 동시에 열거나 팝오버를 중첩하지 않고, 모달을 띄우지 않아 복잡성을 피한다.
6. **도움말 내부 링크는 새 창으로 연다.** (628쪽) 현재 과업 맥락이 끊기지 않게 한다.
7. **맥락적 도움말과 도움 패널을 함께 쓰지 않는다.** (629쪽) 한 과업 흐름에서 동시에 쓰면 인터페이스 작동 방식을 혼동한다.

## 플랫폼 고려사항 (630쪽)

- **모든 화면 크기에서 팝오버가 완전히 표시되는지 확인한다.** 특정 너비에서 화면 밖으로 배치되면 적절한 위치로 바꾼다.

## 접근성 가이드라인 (631~633쪽)

| # | 지침 | 근거 |
|---|---|---|
| 1 | 아이콘과 인접 배경 간 명도 대비 3:1 이상. | KWCAG 2.2 텍스트 콘텐츠의 명도 대비, WCAG 2.1 Non-text Contrast (AA) |
| 2 | 아이콘 버튼마다 용도를 이해할 수 있는 이름을 준다. | KWCAG 2.2 적절한 링크 텍스트, WCAG 2.1 Non-text Content (A), Name, Role, Value (A) |
| 3 | 이름은 고유하고 적절해야 한다. 버튼 주변에 대상 본문 내용이 없으면 그 정보를 이름에 포함하고, 다른 아이콘 버튼과 혼동되지 않게 한다. | KWCAG 2.2 적절한 링크 텍스트, WCAG 2.1 Headings and Labels (AA) |
| 4 | 사용자가 요청할 때만 실행한다. 화면 로딩 직후 자동 활성화 등 의도치 않은 실행을 하지 않는다. | KWCAG 2.2 사용자 요구에 따른 실행, WCAG 2.1 On Focus (A), On Input (A) |
| 5 | 팝오버 콘텐츠를 관련 아이콘 버튼 다음 요소로 제공한다. | KWCAG 2.2 콘텐츠의 선형화, WCAG 2.1 Meaningful Sequence (A) |
| 6 | 팝오버에 링크가 있으면 활성화 시 초점을 팝오버 내부 대화형 요소로 옮기고, 키보드 함정이 없게 한다. | KWCAG 2.2 초점 이동과 표시, WCAG 2.1 Focus Order (A), No Keyboard Trap (A) |
| 7 | 아이콘 버튼 크기를 44×44px(CSS 픽셀) 이상으로 하는 방안을 고려한다. 문장 끝 아이콘 버튼은 예외. | KWCAG 2.2 조작 가능, WCAG 2.1 Target Size (AAA) |

## 상호작용 가이드라인 (634~635쪽)

| 구분 | 입력 | 동작 |
|---|---|---|
| 실행 | Click | 아이콘 버튼을 누르면 도움말 표시 |
| 실행 | Enter, Space | 아이콘 버튼에 초점이 있을 때 도움말 표시 |
| 내부 탐색 | Tab | 팝오버 활성 상태에서 내부 링크를 순차 탐색 |
| 닫기 | Click | 아이콘 버튼 또는 팝오버 바깥 본문 영역을 누르면 숨김, 초점은 관련 아이콘 버튼으로 |
| 닫기 | Esc | 초점 위치와 상관없이 숨김, 초점은 관련 아이콘 버튼으로 |
| 닫기 | Enter, Space | 아이콘 버튼에 초점이 있을 때 숨김, 초점은 관련 아이콘 버튼으로 |

원문 630~631쪽 머리글에 '사용성 가이드라인'·'플랫폼에 대한 고려 사항' 표기가 섞여 있으나 내용 구분은 위와 같다.

## 구현 예

```html
<label for="bldg-type">건물 구분</label>
<button type="button" class="krds-ctx-help__btn" aria-expanded="false" aria-controls="help-bldg" aria-label="건물 구분 도움말">
  <svg aria-hidden="true" focusable="false">…</svg>
</button>
<div id="help-bldg" class="krds-ctx-help__popover" role="group" aria-labelledby="help-bldg-title" hidden>
  <h3 id="help-bldg-title">건물 구분이 무엇인가요?</h3>
  <p>… <a href="/guide/building" target="_blank" rel="noopener">자세히 보기 (새 창)</a></p>
  <button type="button" class="krds-ctx-help__close" aria-label="건물 구분 도움말 닫기">×</button>
</div>
```

```js
function setupContextualHelp(btn) {
  const pop = document.getElementById(btn.getAttribute('aria-controls'));
  const toggle = (open) => {
    pop.hidden = !open;
    btn.setAttribute('aria-expanded', String(open));
    if (open) pop.querySelector('a, button')?.focus();
    else btn.focus();
  };
  btn.addEventListener('click', () => toggle(pop.hidden));
  pop.querySelector('.krds-ctx-help__close').addEventListener('click', () => toggle(false));
  document.addEventListener('keydown', (e) => {
    if (e.key === 'Escape' && !pop.hidden) toggle(false);
  });
  document.addEventListener('click', (e) => {
    if (!pop.hidden && !pop.contains(e.target) && !btn.contains(e.target)) toggle(false);
  });
}
```
