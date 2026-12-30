import assert from "node:assert/strict";
import { test } from "node:test";
import { checkAdrLinks, readAdr } from "./check-adr-links.mjs";
import { validateModelFile } from "./validate.mjs";

const NOW = new Date(2026, 11, 30, 0, 30);
const doc = (id, extra = "", status = "Accepted") => readAdr(`---\nid: "${id}"\nstatus: ${status}\n${extra}\ndecision: "결정"\n---\n\n# 제목\n`);
const model = (...adrs) => ({
  schemaVersion: 2,
  viewLevel: "system",
  systems: [{ id: "sys", name: "상점", type: "system", position: { x: 0, y: 0 }, connections: [], group: "주문", adrs }],
  containers: [],
  components: [],
  codeElements: [],
});
const ref = (id, extra = {}) => ({ id, reason: "다시 봐야 한다", ...extra });
const errorsOf = (references, ...adrs) => checkAdrLinks(model(...references), adrs, NOW).errors.join("\n");

test("채택된 ADR과 이어받은 ADR의 참조를 허용한다", () => {
  const result = checkAdrLinks(model(ref("ADR-1"), ref("OLD-1", { source: "origin" })), [doc("ADR-1")], NOW);
  assert.deepEqual(result, { errors: [], checked: 1, external: 1 });
});

test("없는 ADR과 채택되지 않은 ADR을 찾는다", () => {
  assert.match(errorsOf([ref("ADR-9")], doc("ADR-1")), /문서가 없습니다/);
  assert.match(errorsOf([ref("ADR-1")], doc("ADR-1", "", "Proposed")), /채택된 문서가 아닙니다/);
});

test("공통 ADR과 이유 없는 참조를 찾는다", () => {
  assert.match(errorsOf([ref("ADR-1", { source: "common" })], doc("ADR-1")), /공통 ADR/);
  assert.match(errorsOf([{ id: "ADR-1" }], doc("ADR-1")), /reason/);
});

const REPLACEMENTS = {
  "짧은 목록": "supersedes: [ADR-1, ADR-3]",
  "줄 목록": "supersedes:\n  - ADR-1",
  "들여쓰지 않은 줄 목록": "supersedes:\n- adrId: ADR-1\n  reason: 바꾼다",
  "여러 줄 객체": 'supersedes:\n  - adrId: "ADR-1"\n    reason: "바꾼다"',
  "한 줄 객체": 'supersedes: [{adrId: "ADR-1", reason: "바꾼다"}]',
  "부분 대체와 전체 대체": 'supersedes: [{adrId: "ADR-3", details: {scope: {screen: admin}}}, {adrId: "ADR-1", reason: "바꾼다"}]',
};
for (const [name, relation] of Object.entries(REPLACEMENTS))
  test(`대체된 ADR을 찾는다: ${name}`, () => {
    assert.match(errorsOf([ref("ADR-1")], doc("ADR-1"), doc("ADR-2", relation)), /ADR-2로 대체/);
  });

test("오늘 효력이 시작된 대체를 반영한다", () => {
  assert.match(errorsOf([ref("ADR-1")], doc("ADR-1"), doc("ADR-2", 'effectiveFrom: "2026-12-30"\nsupersedes: [ADR-1]')), /대체/);
});

test("폐기된 ADR을 찾는다", () => {
  assert.match(errorsOf([ref("ADR-1")], doc("ADR-1"), doc("ADR-2", "retires: [ADR-1]")), /ADR-2로 폐기/);
});

test("부분 대체, 채택 전 대체, 발효 전 대체는 현행 참조로 허용한다", () => {
  const partial = 'supersedes: [{adrId: "ADR-1", reason: "일부", details: {scope: {screen: admin}}}]';
  assert.equal(errorsOf([ref("ADR-1")], doc("ADR-1"), doc("ADR-2", partial)), "");
  assert.equal(errorsOf([ref("ADR-1")], doc("ADR-1"), doc("ADR-2", "supersedes: [ADR-1]", "Proposed")), "");
  assert.equal(errorsOf([ref("ADR-1")], doc("ADR-1"), doc("ADR-2", 'effectiveFrom: "2027-02-01"\nsupersedes: [ADR-1]')), "");
});

test("관계 뒤에 오는 다른 필드를 대체 대상으로 읽지 않는다", () => {
  assert.equal(errorsOf([ref("ADR-1")], doc("ADR-1"), doc("ADR-2", "supersedes: [ADR-3]\nrelatedTo: [ADR-1]")), "");
});

test("모델 검증기가 adrs와 group의 형식을 확인한다", () => {
  assert.deepEqual(validateModelFile(model(ref("ADR-1"), ref("ADR-1", { source: "origin" }))).errors, []);
  assert.match(validateModelFile(model(ref("ADR-1"), ref("ADR-1"))).errors.join(), /중복/);
  assert.match(validateModelFile(model({ id: "ADR-1" })).errors.join(), /reason/);
  const blank = model();
  blank.systems[0].group = "";
  assert.match(validateModelFile(blank).errors.join(), /group/);
});
