---
name: krds-typography
description: KRDS 타이포그래피 규칙으로 정부·공공 서비스의 글꼴·글자 크기·두께·줄 간격·헤딩 계층을 정하거나 검수할 때 사용한다. Pretendard GOV 서체, 기본 17px, line-height 150%, rem 단위, display·heading·body 글자 스케일(PC/모바일), navigation·label 역할 토큰, h1~h5 매핑, 텍스트 명도 대비를 다룬다. "KRDS 폰트 크기 맞춰줘", "h2는 몇 px?", "본문 글자 크기 기준", "line-height 얼마로?", "모바일 헤딩 사이즈", "글자 대비 괜찮아?" 같은 요청에 적용한다.
---

# KRDS 타이포그래피 (Typography)

출처: 「디지털 정부서비스 UI/UX 가이드라인(2025.08)」 102~125쪽. 스케일 표 전체는 [타이포그래피 상세](../../resources/krds-typography/reference.md)를 읽는다.

## 핵심 규칙

1. **서체**: 표준형은 국·영문 모두 **Pretendard GOV**. 확장형은 가독성 높은 고딕 계열(노토 산스, 나눔 고딕, 스포카 한 산스 추천)을 쓰고, 고딕이 아닌 자체 폰트는 디스플레이·배너에만 쓴다.
2. **두께**: 표준형은 regular(400)·bold(700) 두 가지. 일반적으로 두께 종류는 최대 4가지 이내, 이상적인 조합은 400·500·700. light·thin·extra bold는 피한다.
3. **줄 간격**: 최소 **150%**, px가 아닌 em·% 같은 상대 단위.
4. **기본 크기**: 본문 최소 16px. Pretendard GOV는 작아 보여 **17px**(body-medium)을 기본으로 한다.
5. **단위**: 코드에서는 rem. 루트를 62.5%(=10px)로 두면 1.7rem = 17px.
6. **스케일**: display(배너·마케팅) / heading(h1~h5) / body. heading과 body의 크기 차는 1.25~1.5배가 이상적이다.
7. **역할 토큰**: navigation(헤더·메인 메뉴·사이드 메뉴·콘텐츠 내 탐색), label(버튼·인풋·체크박스·라디오의 label·placeholder).
8. **밑줄은 텍스트 링크에만** 쓴다. 강조는 색상·굵기로 한다.
9. **대비**: 일반 텍스트 4.5:1(매직넘버 50), 큰 텍스트 3:1(40)이 AA 최소. 선명한 화면 모드는 본문 15:1, 헤딩·레이블·아이콘 7:1, 시각 보조 4.5:1.

## 빠른 참조 (PC / 모바일, px)

| 계층 | 토큰 | PC | 모바일 |
|---|---|---|---|
| h1 | heading-xlarge~large | 40~32 | 28~24 |
| h2 | heading-large~medium | 32~24 | 24~22 |
| h3 | heading-medium~small | 24~19 | 22~19 |
| h4 | heading-small~xsmall | 19~17 | 19~17 |
| h5 | heading-xsmall~xxsmall | 17~15 | 17~15 |
| 본문 | body-medium | 17 | 17 |

## 검수 체크리스트

- [ ] 본문이 17px(최소 16px) 이상이고 line-height가 150% 이상이다.
- [ ] 헤딩 레벨이 h1~h5 범위표를 따르고, 본문과 크기가 같으면 굵기로 위계를 둔다.
- [ ] 글자 크기가 rem 등 상대 단위로 구현되었다.
- [ ] 텍스트 색상이 크기별 대비 기준을 만족한다.
- [ ] 강조 목적의 밑줄이 없다.
