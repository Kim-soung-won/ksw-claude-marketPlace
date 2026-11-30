# 레이아웃 상세

출처: 「디지털 정부서비스 UI/UX 가이드라인(2025.08)」 139~161쪽.

## 그리드 요소 (140~143쪽)

| 요소 | 정의 | 규칙 |
|---|---|---|
| Screen margin | 화면 양쪽 가장자리 여백 | 최소 large 24px, medium 24px, small 16px. 모바일 터치 오류 방지를 위해 필수 |
| Column | 콘텐츠 영역의 수직 분할 | large 12~16, medium 8~12, small 4~6. 백분율로 설정, 한 화면에서 칼럼 수 혼용 금지 |
| Gutter | 칼럼 사이 간격 | 칼럼 폭의 절반 이하. large·medium 최소 16 / 최적 24, small 16 |

## 브레이크포인트 (144~146쪽)

단계는 최소 3~최대 6단계. 적을수록 관리가 쉽고, 많을수록 세분화되지만 복잡해진다.

| 브레이크포인트 | 뷰포트 | 칼럼(적정-최대) | 가터(최소-적정) | 최소 스크린 마진 |
|---|---|---|---|---|
| xsmall | ~359px | 4-6 | 16-16 | 16px |
| small | 360px~ | 4-6 | 16-16 | 16px |
| medium | 768px~ | 8-12 | 16-24 | 24px |
| large | 1024px~ | 12-16 | 16-24 | 24px |
| xlarge | 1280px~ | 12-16 | 16-24 | 24px |
| xxlarge | 1440px~ | 12-16 | 16-24 | 24px |

- 표준형: 고정 콘텐츠 영역, small~xlarge 4단계(small 4칼럼/16, medium 8/16, large 12/24, xlarge 12/24). xsmall 기기는 최적화 대상이 아니다.
- 확장형: 3~6단계 적용 가능. 단 위 표의 뷰포트·칼럼·가터·최소 마진을 지킨다.

## 콘텐츠 영역 (147~148쪽)

| 유형 | 설명 |
|---|---|
| 제한된 콘텐츠 영역(고정형) | 일정 해상도 이상에서 폭 고정. 표준형은 최대 1200px |
| 풀 반응형/유연한 콘텐츠 영역(가변형) | 화면 크기에 따라 유동. 큰 화면에서 지나치게 넓어지지 않게 조정 |

표준형: 스크린 마진(24px) + 콘텐츠(1200px)가 기기 폭(1248px)보다 작으면 콘텐츠 영역 유지, 기기가 더 좁으면 콘텐츠 영역 축소.

CSS 예:

```css
.krds-container {
  max-width: 1200px;
  margin-inline: auto;
  padding-inline: 24px;
  box-sizing: content-box;
}
@media (max-width: 767px) {
  .krds-container { padding-inline: 16px; }
}
```

## 서브 페이지 레이아웃 (149~151쪽)

브레이크포인트 large(1024px) 이상에서 정보 구조에 따라 변형한다.

| 영역 | 설명 |
|---|---|
| Header | 화면 최상단 영역 |
| Left menu (선택) | 서브 화면 내 이동 메뉴 |
| Main contents | 본문 |
| Right menu (선택) | 본문 구조를 훑고 빠르게 이동하는 탐색 수단 |
| Footer | 마지막 요소. 길을 잃은 사용자가 대면하는 정보 |

- 왼쪽 메뉴: 사이드 메뉴. 깊은 계층·복잡한 IA에 적합. 표준형은 사이드 메뉴 포함 최대 1200px.
- 오른쪽 메뉴: 콘텐츠 내 탐색, 도움 패널, 빠른 메뉴. 표준형 콘텐츠 내 탐색은 콘텐츠 영역 밖에서 플로팅, 도움 패널은 우측에서 펼쳐진다.
- 양쪽 메뉴: 작은 화면에서는 콘텐츠 가독성을 위해 메뉴 배치를 조정한다.

## 간격 (152~153쪽)

- 모든 간격은 8-point grid 기준. 간격 값은 primitive token `number`에서 가져오며 8 또는 4의 배수를 쓴다.
- 확인된 primitive 값: `number-0`=0, `number-1`=2px, `number-2`=4px, `number-3`=8px, `number-4`=12px. 가이드 본문 사례에서 `number-10`=24px, `number-11`=32px, `number-14`=40px, `number-18`=64px, `gap-3`=8px, `gap-5`=16px, `gap-7`=24px, `padding-6`=16px가 쓰인다. 그 밖의 값은 프로젝트 토큰에서 확인한다.
- 갭: 컴포넌트 사이 간격(카드, 리스트 항목, 그리드).
- 패딩: 컴포넌트 내부 여백.
- 반응형 간격: 표준형은 PC·모바일 두 유형으로 레이아웃 간격·텍스트 간격·카드 패딩을 제공한다.

| 모드 | 범위 | 기준 콘텐츠 폭 | 사용 |
|---|---|---|---|
| Mobile | small(360~), medium(768~) | 348px | 태블릿 포함 소형 기기 |
| PC | large(1024~), xlarge(1280~) | 1200px | 데스크톱·대형 화면 |

## 간격 적용 (154~160쪽)

### 레이아웃 (155쪽) — header-body-footer 구조

| 구간 | PC | Mobile |
|---|---|---|
| Header-breadcrumb | 24px (number-10) | 24px (number-10) |
| Left-contents | 64px (number-18) | - |
| Contents-right | 40px (number-14) | - |
| Contents-footer | 64px (number-18) | 40px (number-14) |
| Breadcrumb-contents(h1) | 40px (number-14) | 32px (number-11) |

### 콘텐츠 계층 (156쪽) — 헤딩과 본문 사이 간격

| 간격 토큰 | 값 |
|---|---|
| title-body-large (H1 → body-large) | 24px |
| h1-h2 | 48px |
| title-body-medium (H2 → body-medium) | 20px |
| h2-h3 | 40px |
| h3-h4 | 24px |
| title-body-medium (H4 → body-medium) | 20px |
| h4-h5 | 16px |
| title-body-small (H5 → body-small) | 16px |

### 컴포넌트 리스트 (157~158쪽)

| 대상 | 간격 |
|---|---|
| 카드 리스트(세로형·가로형·모듈형) | gap-7(24px). 세로형 카드 리스트는 대체로 gutter 값 |
| 인풋·카드·셀렉트 가로 조합 | gap-5(16px) |
| 인풋 세로 조합 | 인풋 크기에 따라 gap-5~gap-7(16~24px) |
| 체크박스·라디오 목록 | 크기에 따라 gap-5~gap-7(16~24px). 가로형은 gap-7(24px) 이상 |

### 컴포넌트 내 패딩 (159~160쪽)

카드·모달·인포박스·알럿 등 컨테이너는 `padding-card` 토큰을 쓴다.

| 토큰 | PC | Mobile |
|---|---|---|
| padding-card-large | padding-10 | padding-8 |
| padding-card-medium | padding-9 | padding-8 |
| padding-card-small | padding-8 | padding-7 |

텍스트 입력 필드: 레이블 → 부가 설명 → 입력 박스 → 시스템 메시지 순, 요소 간 gap-3(8px), 입력 박스 padding-6(16px).

## 사용 가이드 (161쪽)

- 디바이스별 스크린 마진 최솟값을 유지한다. 모바일에서 가장자리 여백이 없으면 터치가 어렵다.
