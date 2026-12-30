import { readFileSync, readdirSync, realpathSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const LEVELS = ["systems", "containers", "components", "codeElements"];
const ENDING_KINDS = ["supersedes", "retires"];

const scalar = (head, key) =>
  head.match(new RegExp(`^${key}:[ \\t]*(.*)$`, "m"))?.[1].replace(/\s+#.*$/, "").replace(/^(["'])(.*)\1$/, "$2").trim();

const relationBlock = (head, kind) =>
  head.match(new RegExp(`^${kind}:(.*(?:\\n(?:[ \\t-].*)?)*)`, "m"))?.[1] ?? "";

function wholeTargets(block) {
  if (!block.includes("adrId")) return block.split(/[\s,[\]"']+/).filter((id) => /\w/.test(id));
  return block
    .split(/(?=\badrId["']?\s*:)/)
    .slice(1)
    .filter((entry) => !/\bscope["']?\s*:/.test(entry))
    .map((entry) => entry.match(/adrId["']?\s*:\s*["']?([\w-]+)/)?.[1])
    .filter(Boolean);
}

export function readAdr(text) {
  const head = text.replace(/\r\n/g, "\n").match(/^---\n([\s\S]*?)\n---/)?.[1];
  const id = head && scalar(head, "id");
  if (!id) return undefined;
  return {
    id,
    status: scalar(head, "status"),
    effectiveFrom: scalar(head, "effectiveFrom"),
    ends: ENDING_KINDS.flatMap((kind) => wholeTargets(relationBlock(head, kind)).map((target) => ({ kind, target }))),
  };
}

const localDate = (date) => [date.getFullYear(), date.getMonth() + 1, date.getDate()].map((part) => String(part).padStart(2, "0")).join("-");

const inEffect = (adr, now) =>
  adr.status === "Accepted" && !(adr.effectiveFrom && adr.effectiveFrom.slice(0, 10) > localDate(now));

export function checkAdrLinks(model, adrs, now = new Date()) {
  const errors = [];
  const documents = new Map(adrs.map((adr) => [adr.id, adr]));
  const endedBy = new Map();
  for (const adr of adrs) {
    if (!inEffect(adr, now)) continue;
    for (const { kind, target } of adr.ends) endedBy.set(target, { kind, by: adr.id });
  }
  let checked = 0;
  let external = 0;
  for (const element of LEVELS.flatMap((level) => model[level] ?? [])) {
    for (const { id, source, reason } of element.adrs ?? []) {
      const at = `${element.id}: ${id}`;
      if (!id || !reason?.trim()) errors.push(`${at} 참조에는 id와 reason이 필요합니다`);
      if (source === "common") errors.push(`${at} 공통 ADR은 참조하지 않습니다. 프로젝트의 ADR을 적으세요`);
      if (source) {
        external += 1;
        continue;
      }
      checked += 1;
      const ended = endedBy.get(id);
      if (!documents.has(id)) errors.push(`${at} 문서가 없습니다. 이어받은 ADR이면 source를 적으세요`);
      else if (documents.get(id).status !== "Accepted") errors.push(`${at} 채택된 문서가 아닙니다`);
      else if (ended) errors.push(`${at} ${ended.by}로 ${ended.kind === "retires" ? "폐기" : "대체"}됐습니다`);
    }
  }
  return { errors, checked, external };
}

function run([modelPath, adrDir]) {
  if (!adrDir) {
    console.error("사용법: node <플러그인 루트>/schema/check-adr-links.mjs <모델.json> <ADR 폴더>");
    return 2;
  }
  let model;
  let adrs;
  try {
    model = JSON.parse(readFileSync(modelPath, "utf8"));
    adrs = readdirSync(adrDir)
      .filter((file) => file.endsWith(".md"))
      .map((file) => readAdr(readFileSync(join(adrDir, file), "utf8")))
      .filter(Boolean);
  } catch (error) {
    console.error(`읽을 수 없습니다: ${error.message}`);
    return 2;
  }
  const { errors, checked, external } = checkAdrLinks(model, adrs);
  if (errors.length) {
    console.error(errors.join("\n"));
    return 1;
  }
  console.log(`ADR 참조 ${checked}개 확인${external ? `, 다른 프로젝트의 참조 ${external}개는 확인하지 않음` : ""}`);
  return 0;
}

if (process.argv[1] && realpathSync(process.argv[1]) === fileURLToPath(import.meta.url)) process.exitCode = run(process.argv.slice(2));
