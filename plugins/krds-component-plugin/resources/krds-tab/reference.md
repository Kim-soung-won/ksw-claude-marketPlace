# 탭 상세

출처: 「디지털 정부서비스 UI/UX 가이드라인(2025.08)」 Ⅳ. 컴포넌트 > 레이아웃·표현 > 10. 탭(445~458쪽).

## 개요 (445쪽)

탭은 버튼을 눌러 상호배타적인 여러 콘텐츠 섹션을 전환하는 컴포넌트다. 섹션이 같은 영역에서 전환되므로 탐색 맥락을 유지하고 작은 공간에 많은 콘텐츠를 담을 수 있다.

### 용례

| 구분 | 경우 |
|---|---|
| 사용하기 적합한 경우 | 대부분의 사용자에게 첫 번째 섹션이 가장 중요·유용할 때 |
| | 한 번에 두 개 이상의 섹션을 볼 필요가 없을 때 |
| | 섹션을 빠르게 전환해야 할 때 |
| 사용하기 적합하지 않은 경우 | 서로 다른 탭의 정보를 비교해야 할 때 — 한 패널 정보를 외운 채 다른 패널로 넘어가 기억에 의존해 비교하게 된다 |
| | 이해에 순서가 중요할 때 — 모든 내용을 순서대로 읽어야 하면 단계 마법사 같은 패턴이 적합. 단계 마법사는 앞 단계를 완료해야 다음 섹션을 볼 수 있지만, 탭은 탐색 순서를 사용자가 정한다 |

## 유형 (446쪽)

| 유형 | 설명 |
|---|---|
| 수평 탭 | 탭이 좌→우 순서, 탭과 패널이 상/하 배치 |
| 수직 탭 | 탭이 상→하 순서, 탭과 패널이 좌/우 배치 |

## 구조 (447쪽)

| 번호 | 요소 | 설명 |
|---|---|---|
| 1 | 탭 | 상호작용에 반응하는 박스 영역. 실행 시 상응하는 콘텐츠가 패널에 표시 |
| 2 | 탭 레이블 | 표시할 패널의 제목 |
| 3 | 인디케이터 | 탭이 선택된 상태임을 알리는 시각적 식별자 |
| 4 | 탭 패널 | 콘텐츠 표시 영역 |
| 5 | 탭 탐색 버튼(선택) | 보이지 않는 나머지 탭을 탐색하는 버튼 |

## 사용성 가이드라인 (448~454쪽)

1. **탭과 패널의 관계를 명확히 인지하게 표현한다.** 인접 영역에 배치해 패널이 선택된 탭의 콘텐츠임을 알게 한다. 탭과 패널 배경색을 같게 하면 관련성이 더 강조된다.
2. **레이블은 섹션 정보를 예측할 수 있게 명확히 쓴다.** 선택되지 않은 탭의 내용은 숨겨지므로 레이블이 모호하면 클릭 여부를 판단하지 못해 필요한 탭을 놓친다.
3. **탭에 사용 불가 상태를 쓰지 않는다.** 표시할 콘텐츠가 없으면 탭을 삭제하거나, 선택 시 패널에 콘텐츠가 없는 이유를 설명한다.
4. **중첩 시 수준별 탭을 명확히 구분한다.** 탭은 콘텐츠를 숨겨 두고 사용자가 표시 여부를 고르게 하므로 중첩은 인지 부담을 더 키워 바람직하지 않다. 불가피하면 중첩된 탭 스타일을 시각적으로 분명히 구분한다(피해야 할 사례: 같은 스타일의 탭 두 줄).
5. **수직 탭은 수평 배치가 어려울 때 쓴다.** 많은 탭을 탐색 컨트롤 없이 한 번에 보여야 할 때 쓸 수 있다. 수평 탭 높이만큼 공간을 아끼므로 섹션 높이가 고정적이고 탭 영역 높이가 제한될 때 적합하다. 다만 탭이 패널 위에 있는 형태가 더 익숙하므로 관계 표현에 더 주의한다.
6. **항목이 많아 일렬 배치가 어려우면 별도 탐색 컨트롤을 제공한다.** 탭이 6개를 초과하면 인지 부담이 커지고 레이아웃 문제가 생길 수 있다. 모든 탭이 너비 안에 표시될 수 없으면 숨은 탭을 여는 팝업 버튼이나 좌/우 이동 컨트롤을 제공한다.

## 접근성 가이드라인 (455~457쪽)

| # | 지침 | 근거 |
|---|---|---|
| 1 | 선택 상태를 색상으로만 구분하지 않는다. 밑줄, 1px 이상 테두리 차이, 식별자 등 크기·형태 단서를 준다. | KWCAG 2.2 색에 무관한 콘텐츠 인식, WCAG 2.1 Use of Color (A) |
| 2 | 탭을 키보드로 탐색·실행할 수 있게 한다. | KWCAG 2.2 키보드 사용 보장, WCAG 2.1 Keyboard (A), No Keyboard Trap (A) |
| 3 | 모든 탭의 초점 상태를 시각적으로 명확히 구분한다. | KWCAG 2.2 초점 이동과 표시, WCAG 2.1 Focus Visible (AA), Non-text Contrast (AA) |
| 4 | 레이블과 선택 상태를 텍스트로 제공해 스크린 리더가 인지하게 한다. 탭에 `role="tab"`, 선택 탭에 `aria-selected="true"`, 또는 `title="현재 탭"`·`title="선택됨"`. | KWCAG 2.2 적절한 대체 텍스트 제공, WCAG 2.1 Name, Role, Value (A) |
| 5 | 탭과 패널의 역할·관계를 스크린 리더로 확인하게 한다. 목록 영역 `role="tablist"`, 탭 `role="tab"`, 패널 `role="tabpanel"`. 각각 `id`를 주고 `aria-controls="[패널 id]"`, `aria-labelledby="[탭 id]"`로 연결한다. | KWCAG 2.2 콘텐츠의 선형화, WCAG 2.1 Info and Relationships (A), Name, Role, Value (A) |

지침 5 원문은 "탭 버튼에는 aria-controls=…, aria-labelledby=…을 설정"이라고 적어 두 속성을 모두 탭 버튼에 두는 것처럼 읽힌다. `aria-labelledby="[탭 버튼 id]"`는 값이 탭 버튼을 가리키므로 탭 패널에 두는 것이 맞는 해석이다(원문 표현의 오기로 판단).

## 상호작용 가이드라인 (458쪽)

| 구분 | 입력 | 동작 |
|---|---|---|
| 탭 탐색 | Tab, Shift+Tab | 모든 탭에 접근할 수 있어야 함 |
| 패널 전환 | Click | 탭이 선택되고 패널이 관련 콘텐츠로 전환 |
| 패널 전환 | Enter | 초점이 있는 탭이 선택되고 패널 전환 |

원문은 모든 탭을 Tab 키로 접근하는 방식을 정한다. WAI-ARIA 작성 관례(선택 탭만 Tab 순서에 두고 ←/→로 이동)는 원문에 없으므로, 적용할 경우에도 원문의 Tab 접근 요구와 충돌하지 않는지 확인한다.

## 구현 예

```html
<div class="krds-tab">
  <div role="tablist" aria-label="신청 안내">
    <button type="button" role="tab" id="tab-target" aria-selected="true" aria-controls="panel-target">지원 대상</button>
    <button type="button" role="tab" id="tab-docs" aria-selected="false" aria-controls="panel-docs">제출 서류</button>
  </div>
  <div role="tabpanel" id="panel-target" aria-labelledby="tab-target">…</div>
  <div role="tabpanel" id="panel-docs" aria-labelledby="tab-docs" hidden>…</div>
</div>
```

```css
.krds-tab [role="tab"][aria-selected="true"] { border-block-end: 3px solid currentColor; font-weight: 700; }
```

```js
document.querySelectorAll('.krds-tab [role="tab"]').forEach((tab) => {
  tab.addEventListener('click', () => {
    const list = tab.closest('[role="tablist"]');
    list.querySelectorAll('[role="tab"]').forEach((other) => {
      const selected = other === tab;
      other.setAttribute('aria-selected', String(selected));
      document.getElementById(other.getAttribute('aria-controls')).hidden = !selected;
    });
  });
});
```
