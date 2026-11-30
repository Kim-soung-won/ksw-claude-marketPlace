# 체크박스 상세

출처: 「디지털 정부서비스 UI/UX 가이드라인(2025.08)」 Ⅳ. 컴포넌트 > 선택 > 02. 체크박스(538~550쪽).

## 개요 (538~540쪽)

체크박스는 여러 옵션 중 한 개 이상의 값을 고르게 할 때 쓴다. 한 옵션의 선택이 다른 옵션의 선택에 영향을 주지 않는다.

원문은 "체크박스 옵션의 선택은 상호배타적이므로 한 개의 옵션을 선택하는 것은 다른 옵션의 선택에 영향을 미치지 않는다"라고 적었다. 뒤 문장의 뜻(서로 독립)과 맞추려면 '상호배타적이지 않으므로'가 맞아 보이며, 원문 오기로 판단한다.

### 용례 (538쪽)

| 구분 | 경우 |
|---|---|
| 사용하기 적합한 경우 | 옵션 목록에서 여러 값을 고를 수 있는 경우 — 필터링, 약관·조건 선택 등 |
| 사용하기 적합하지 않은 경우 | 한 개의 옵션만 고르는 경우 — 라디오 버튼. 선택하자마자 적용되는 경우 — 토글 스위치 사용을 고려. 체크박스는 적용·제출 같은 별도 확정 행위가 필요한 큰 과업 플로 안에서 부분적으로 옵션을 고를 때 적합하다 |

### 유형 (539쪽)

| 유형 | 상태 | 설명 |
|---|---|---|
| 한 그룹 내 모든 옵션을 독립적으로 선택 | 선택됨, 선택 안 됨 | 가장 기본적인 유형 |
| 전체 옵션을 선택 | 선택됨, 선택 안 됨, 중간 | 옵션이 의미상 상하 관계일 때 상위 옵션 선택·해제로 모든 하위 옵션을 선택·해제한다. 하위 옵션 일부만 선택되면 상위 옵션은 중간 상태. 전체 선택 옵션이 있으면 모든 옵션을 고를 수 있음을 분명히 알고 효율적으로 선택할 수 있다 |

### 구조 (540쪽)

| 번호 | 요소 | 설명 |
|---|---|---|
| 1 | 그룹 레이블(선택) | 옵션 목록의 카테고리 설명 또는 옵션 선택 도움말 |
| 2 | 체크박스 양식 | 현재 선택 상태 표시 |
| 3 | 체크박스 레이블 | 선택하거나 선택 해제할 정보 |

## 사용성 가이드라인 (541~545쪽)

1. **기본적으로 옵션을 가나다순으로 정렬한다.** (542쪽) 많이 고르는 옵션을 앞에 두면 빠르게 고를 수 있지만 특정 기준의 정렬이 편견·차별을 강화할 수 있다. 명확한 근거가 없으면 가나다순이 가장 안전하다.
2. **체크박스는 수직으로, 레이블은 양식 오른쪽에 둔다.** (543쪽) 가독성과 옵션 구분을 위해 수직 배치하고 레이블을 일관된 위치에 둔다. 수평 배치가 필요하면 레이블이 지나치게 길지 않아야 한다.
3. **레이블은 분명하고 정확하게 쓴다.** (544쪽) 어떤 옵션을 고르는지 이해할 수 있어야 한다.
4. **전체 선택 옵션이 있으면 중간 상태를 명확히 표현한다.** (545쪽) 하위 옵션 일부만 선택됐는데 상위 옵션이 선택 상태로 남으면 혼동을 준다. 예시는 '결과값' 상위 옵션 아래 '평균저수율(%)·평균저수량·방류량·유입량·강수량' 하위 옵션 목록이다.

원문 543~545쪽은 머리글이 '접근성 가이드라인'·'상호작용 가이드라인'으로, 546~549쪽은 '개요'·'사용성 가이드라인'으로 표기되어 있으나 본문 번호와 내용 기준으로 위와 같이 정리했다(원문 머리글 표기 오류로 보인다).

## 접근성 가이드라인 (546~549쪽)

| # | 지침 | 근거 |
|---|---|---|
| 1 | 체크박스·체크 아이콘과 인접 배경 간 명도 대비를 3:1 이상으로 한다. 배경과 체크 아이콘은 선택 상태와 컴포넌트 정체를 알려주는 핵심 시각 정보다. | KWCAG 2.2 텍스트 콘텐츠의 명도 대비, WCAG 2.1 Non-text Contrast (AA) |
| 2 | 선택 상태를 색상으로만 구분하지 않고 색 이외의 시각적 단서를 준다. | KWCAG 2.2 색에 무관한 콘텐츠 인식, WCAG 2.1 Use of Color (A) |
| 3 | 키보드로 탐색·실행할 수 있게 한다. 커스텀 디자인을 쓸 때 기본 체크박스에 `display:none`·`visibility:hidden`·`opacity:0`을 적용하면 스크린 리더가 역할을 인지하지 못하고 키보드로 선택할 수 없다. | KWCAG 2.2 키보드 사용 보장, WCAG 2.1 Keyboard (A), No Keyboard Trap (A) |
| 4 | 키보드 초점을 명확히 표시한다. 커스텀 디자인이면 초점 스타일을 주고, 요소를 시각적으로 숨길 때는 보이는 양식과 숨긴 요소의 크기·위치를 일치시킨다. | KWCAG 2.2 초점 이동과 표시, WCAG 2.1 Focus Visible (AA), Non-text Contrast (AA) |
| 5 | 접근 가능한 이름을 `<label>`·`title`·`aria-label`·`aria-labelledby` 중 하나로 준다. 가급적 `<label>`로 레이블 클릭 시에도 선택되게 한다. | KWCAG 2.2 레이블 제공, WCAG 2.1 Info and Relationships (A), Name, Role, Value (A) |
| 6 | `<fieldset>`·`<legend>`로 그룹 레이블과 체크박스 그룹의 관계를 전달한다. | WCAG 2.1 Info and Relationships (A), Labels or Instructions (A) |

## 상호작용 가이드라인 (550쪽)

| 구분 | 입력 | 동작 |
|---|---|---|
| 옵션 탐색 | Tab, Shift+Tab | 모든 체크박스에 접근 |
| 옵션 선택·해제 | Click | 양식 또는 레이블을 눌러 선택·해제. 양식은 조작하기에 작으므로 레이블까지 상호작용을 확장해 구현 |
| 옵션 선택·해제 | Space | 초점이 있는 양식의 값 선택 |

## 구현 예

```html
<fieldset class="krds-checkbox-group">
  <legend>조회 항목</legend>
  <div class="krds-checkbox">
    <input type="checkbox" id="all" aria-controls="items">
    <label for="all">결과값 전체</label>
  </div>
  <div id="items">
    <div class="krds-checkbox"><input type="checkbox" id="c1" name="item" value="rain"><label for="c1">강수량(mm)</label></div>
    <div class="krds-checkbox"><input type="checkbox" id="c2" name="item" value="inflow"><label for="c2">유입량(백만m3)</label></div>
  </div>
</fieldset>
```

```js
const all = document.getElementById('all');
const items = [...document.querySelectorAll('#items input[type="checkbox"]')];
const sync = () => {
  const checked = items.filter((item) => item.checked).length;
  all.checked = checked === items.length;
  all.indeterminate = checked > 0 && checked < items.length;
};
all.addEventListener('change', () => { items.forEach((item) => { item.checked = all.checked; }); sync(); });
items.forEach((item) => item.addEventListener('change', sync));
```

커스텀 양식은 라디오 버튼과 같이 기본 `input`에 `appearance: none`을 적용해 직접 꾸미고, 선택·중간 상태를 체크·가로선 아이콘 모양으로 구분한다.
