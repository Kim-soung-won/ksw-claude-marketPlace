package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func stdinCommand(t *testing.T, input string, args ...string) (object, error) {
	t.Helper()
	var buf bytes.Buffer
	var err error
	switch args[0] {
	case "evidence":
		err = evidenceCLI(args[1:], strings.NewReader(input), &buf)
	case "alternative":
		err = alternativeCLI(args[1:], strings.NewReader(input), &buf)
	case "correction":
		err = correctionCLI(args[1:], strings.NewReader(input), &buf)
	case "term":
		err = termCLI(args[1:], strings.NewReader(input), &buf)
	}
	if err != nil {
		return nil, err
	}
	var v object
	if e := jsonDecode(buf.Bytes(), &v); e != nil {
		t.Fatal(e)
	}
	return v, nil
}

func mustStdin(t *testing.T, input string, args ...string) object {
	t.Helper()
	v, err := stdinCommand(t, input, args...)
	if err != nil {
		t.Fatal(args, err)
	}
	return v
}

func TestEvidenceAndReverseLookup(t *testing.T) {
	central(t)
	dir := t.TempDir()
	writeHAR(t, dir, "001", "")
	writeHAR(t, dir, "002", "dependsOn: [{adrId: HAR-001, reason: 조회 방식에 의존}]")
	command(t, "import", "--docs", dir)
	head := command(t, "HAR-001")
	refs := head["referencedBy"].([]any)
	if len(refs) != 1 || refs[0].(object)["id"] != "HAR-002" || refs[0].(object)["selection"] != "current" {
		t.Fatal(head)
	}
	review := beginReview(t, "캐시를 도입할까?")["id"].(string)
	if _, err := stdinCommand(t, `{"kind":"experiment","reviewId":"`+review+`","data":{"metric":"p95"}}`, "evidence", "add"); err == nil {
		t.Fatal("missing experiment fields")
	}
	mustStdin(t, `{"kind":"experiment","reviewId":"`+review+`","revisionId":"`+head["revisionId"].(string)+`","data":{"measuredAt":"2026-12-22","environment":"로컬","conditions":"노드 1000개","metric":"p95 지연","unit":"ms","result":"120"}}`, "evidence", "add")
	mustStdin(t, `{"kind":"incident","reviewId":"`+review+`","data":{"symptom":"목록 중복","requested":"롤백","applied":"yes","resolved":"unknown"}}`, "evidence", "add")
	if v := command(t, "review", "show", "--id", review); len(v["evidence"].([]any)) != 2 {
		t.Fatal(v)
	}
	if v := command(t, "HAR-001"); len(v["evidence"].([]any)) != 1 || len(v["reviews"].([]any)) != 1 {
		t.Fatal(v)
	}
}

func TestAlternatives(t *testing.T) {
	central(t)
	review := beginReview(t, "목록 조회 방식을 바꿀까?")["id"].(string)
	cursor := mustStdin(t, `{"reviewId":"`+review+`","name":"Cursor","design":"마지막 ID 기준 조회","role":"subject","context":"중복 발생","retentionReason":"대량 목록 재검토"}`, "alternative", "add")
	id := cursor["id"].(string)
	mustStdin(t, `{"reviewId":"`+review+`","name":"Cursor","design":"정렬 키 복합 커서","role":"comparison","context":"정렬 변경 대비","retentionReason":"정렬 다양화 시","extends":[{"id":"`+id+`","reason":"단일 키 커서를 확장"}]}`, "alternative", "add")
	if _, err := stdinCommand(t, `{"reviewId":"`+review+`","id":"`+id+`","role":"comparison","context":"중복","retentionReason":"중복"}`, "alternative", "add"); err == nil {
		t.Fatal("duplicate link")
	}
	other := command(t, "review", "start", "--topic", "topic-x", "--question", "피드 조회 방식", "--project", "feed")["id"].(string)
	shown := command(t, "review", "show", "--id", review)["alternatives"].([]any)
	if len(shown) != 2 {
		t.Fatalf("연결한 대안 누락: %v", shown)
	}
	first := shown[0].(object)
	if first["id"] != id || first["name"] != "Cursor" || first["design"] != "마지막 ID 기준 조회" || first["role"] != "subject" || first["context"] != "중복 발생" || first["retentionReason"] != "대량 목록 재검토" || first["common"] != true {
		t.Fatalf("대안 내용: %v", first)
	}
	if v := command(t, "review", "show", "--id", other, "--project", "feed"); len(v["alternatives"].([]any)) != 0 {
		t.Fatalf("다른 Review의 대안 노출: %v", v["alternatives"])
	}
	mustStdin(t, `{"reviewId":"`+other+`","id":"`+id+`","role":"subject","context":"피드","retentionReason":"피드 확장"}`, "alternative", "add", "--project", "feed")
	hist := command(t, "alternative", "history", "--name", "cursor")
	list := hist["alternatives"].([]any)
	if len(list) != 2 {
		t.Fatal(hist)
	}
	for _, item := range list {
		a := item.(object)
		if a["id"] == id && len(a["reviews"].([]any)) != 2 {
			t.Fatal("cross project", a)
		}
	}
}

func TestCorrectionDeletion(t *testing.T) {
	central(t)
	wrong := t.TempDir()
	writeHAR(t, wrong, "020", "")
	replace(t, filepath.Join(wrong, "HAR-020-test.md"), "projectId: adr-harness", "projectId: wrong")
	command(t, "import", "--docs", wrong, "--project", "wrong")
	right := t.TempDir()
	writeHAR(t, right, "021", "")
	replace(t, filepath.Join(right, "HAR-021-test.md"), "topicId: topic-021", "topicId: topic-020")
	command(t, "import", "--docs", right)
	kept := command(t, "HAR-021")["revisionId"].(string)
	c := mustStdin(t, `{"initialJudgment":"wrong 프로젝트 결정으로 기록","correctedJudgment":"adr-harness 결정","reason":"저장소 귀속 오류","revisionId":"`+kept+`"}`, "correction", "add")["id"].(string)
	if _, err := stdinCommand(t, "", "correction", "delete-adr", "--correction", c, "--adr", "HAR-020", "--confirm", "HAR-021"); err == nil {
		t.Fatal("confirm mismatch")
	}
	v := mustStdin(t, "", "correction", "delete-adr", "--correction", c, "--adr", "HAR-020", "--confirm", "HAR-020")
	if v["revisionsDeleted"] != float64(1) {
		t.Fatal(v)
	}
	rejectCommand(t, "HAR-020", "--project", "wrong")
	if len(mustStdin(t, "", "correction", "list")["corrections"].([]any)) != 1 {
		t.Fatal("list")
	}
}

func TestGlossary(t *testing.T) {
	central(t)
	mustStdin(t, `{"name":"금액","constraint":"0 이상 정수"}`, "term", "domain")
	v := mustStdin(t, `{"englishName":"order amount","meaningScope":"주문","definition":"주문 총액","domain":"금액","words":[{"spelling":"order","meaning":"주문"},{"spelling":"amount","meaning":"금액","abbreviation":"amt","abbreviationUsage":"DB 컬럼"}]}`, "term", "add")
	if v["common"] != true || len(v["newWords"].([]any)) != 2 {
		t.Fatal(v)
	}
	if _, err := stdinCommand(t, `{"englishName":"order amount","meaningScope":"주문","definition":"다른 정의"}`, "term", "add"); err == nil {
		t.Fatal("conflict")
	}
	if _, err := stdinCommand(t, `{"englishName":"order status","meaningScope":"주문","definition":"주문 상태"}`, "term", "add"); err == nil {
		t.Fatal("new word without meaning")
	}
	status := mustStdin(t, `{"englishName":"order status","meaningScope":"주문","definition":"주문 상태","words":[{"spelling":"status","meaning":"상태"}]}`, "term", "add")["id"].(string)
	mustStdin(t, `{"groupTermId":"`+status+`","meaning":"결제 완료","definition":"결제가 끝남","code":"PAID"}`, "term", "code")
	if _, err := stdinCommand(t, `{"projectOnly":true,"englishName":"local"}`, "term", "add"); err == nil {
		t.Fatal("projectOnly")
	}
	if _, err := stdinCommand(t, `{"groupTermId":"`+status+`","meaning":"취소","definition":"취소됨","code":"CANCEL","projectException":{}}`, "term", "code"); err == nil {
		t.Fatal("projectException")
	}
	if len(command(t, "term", "find", "amt")["words"].([]any)) == 0 {
		t.Fatal("약어 역조회 실패")
	}
	found := command(t, "term", "find", "order", "--project", "other")
	if len(found["terms"].([]any)) != 2 {
		t.Fatal(found)
	}
	words := command(t, "term", "find", "amount")["words"].([]any)
	if len(words) != 1 || len(words[0].(object)["abbreviations"].([]any)) != 1 {
		t.Fatal(words)
	}
	t.Chdir(t.TempDir())
	if err := os.Mkdir(".git", 0700); err != nil {
		t.Fatal(err)
	}
	if found := command(t, "term", "find", "order"); len(found["terms"].([]any)) != 2 {
		t.Fatal("설정 없는 저장소에서 공통 사전 조회 실패", found)
	}
	saved := mustStdin(t, `{"englishName":"order date","meaningScope":"주문","definition":"주문한 날짜","words":[{"spelling":"date","meaning":"날짜"}]}`, "term", "add")
	if saved["warnings"] != nil || command(t, "status")["projects"] != float64(0) {
		t.Fatal("공통 용어 등록이 프로젝트를 등록함", saved)
	}
}

func jsonDecode(b []byte, v any) error { return json.Unmarshal(b, v) }

func TestMergeDevices(t *testing.T) {
	a := central(t)
	dir := t.TempDir()
	writeHAR(t, dir, "001", "")
	command(t, "import", "--docs", dir)
	review := beginReview(t, "캐시를 도입할까?")["id"].(string)
	b := filepath.Join(t.TempDir(), "b.sqlite3")
	command(t, "backup", b)
	mustStdin(t, `{"kind":"experiment","reviewId":"`+review+`","data":{"measuredAt":"2026-12-22","environment":"A","conditions":"c","metric":"m","unit":"ms","result":"1"}}`, "evidence", "add")
	t.Setenv("HAR_DB", b)
	if err := reviewCLI([]string{"append", "--id", review}, strings.NewReader(`[{"speaker":"user","sourceKey":"b1","original":"B 기기에서 남긴 말"}]`), new(bytes.Buffer)); err != nil {
		t.Fatal(err)
	}
	command(t, "review", "defer", "--id", review, "--reason", "측정 후 결정")
	other := t.TempDir()
	writeHAR(t, other, "002", "")
	command(t, "import", "--docs", other)
	t.Setenv("HAR_DB", a)
	rejectCommand(t, "merge", "--from", b, "--check")
	t.Setenv("HAR_DB", b)
	command(t, "review", "resume", "--id", review)
	t.Setenv("HAR_DB", a)
	v := command(t, "merge", "--from", b)
	if v["saved"] != true || v["inserted"].(object)["utterance"] != float64(1) || v["inserted"].(object)["adr"] != float64(1) {
		t.Fatal(v)
	}
	if again := command(t, "merge", "--from", b); len(again["inserted"].(object)) != 0 {
		t.Fatal("not idempotent", again)
	}
	command(t, "HAR-002")
	if s := command(t, "review", "show", "--id", review); len(s["evidence"].([]any)) != 1 {
		t.Fatal(s)
	}
	t.Setenv("HAR_DB", b)
	back := command(t, "merge", "--from", a)
	if back["inserted"].(object)["evidence"] != float64(1) {
		t.Fatal(back)
	}
}

func TestMergeSameImport(t *testing.T) {
	a := central(t)
	dir := t.TempDir()
	writeHAR(t, dir, "001", "")
	command(t, "import", "--docs", dir)
	b := filepath.Join(t.TempDir(), "b.sqlite3")
	t.Setenv("HAR_DB", b)
	command(t, "init")
	command(t, "import", "--docs", dir)
	rev := command(t, "HAR-001")["revisionId"].(string)
	mustStdin(t, `{"kind":"incident","revisionId":"`+rev+`","data":{"symptom":"s","requested":"r","applied":"a","resolved":"unknown"}}`, "evidence", "add")
	t.Setenv("HAR_DB", a)
	v := command(t, "merge", "--from", b)
	if v["inserted"].(object)["revision"] != nil || v["inserted"].(object)["revision_evidence"] != float64(1) {
		t.Fatal(v)
	}
	if got := command(t, "HAR-001"); len(got["evidence"].([]any)) != 1 {
		t.Fatal(got)
	}
	file := filepath.Join(dir, "HAR-001-test.md")
	appendBody := func(text string) {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(file, append(raw, []byte("\n"+text+"\n")...), 0600); err != nil {
			t.Fatal(err)
		}
	}
	appendBody("B 기기 보완")
	t.Setenv("HAR_DB", b)
	command(t, "import", "HAR-001", "--docs", dir, "--expect", rev, "--reason", "B 보완")
	t.Setenv("HAR_DB", a)
	writeHAR(t, dir, "001", "")
	appendBody("A 기기 보완")
	local := command(t, "HAR-001")["revisionId"].(string)
	command(t, "import", "HAR-001", "--docs", dir, "--expect", local, "--reason", "A 보완")
	rejectCommand(t, "merge", "--from", b)
}

func TestPolicyAndOptionalCommon(t *testing.T) {
	central(t)
	common := t.TempDir()
	writeHAR(t, common, "100", "policy: true")
	replace(t, filepath.Join(common, "HAR-100-test.md"), "projectId: adr-harness", "common: true")
	writeHAR(t, common, "101", "alwaysRead: true")
	replace(t, filepath.Join(common, "HAR-101-test.md"), "projectId: adr-harness", "common: true")
	command(t, "import", "--docs", common)

	bad := t.TempDir()
	writeHAR(t, bad, "102", "policy: true")
	rejectCommand(t, "import", "--docs", bad)

	ids := func(v object) []string {
		var out []string
		for _, d := range v["decisions"].([]any) {
			out = append(out, d.(object)["id"].(string)+":"+d.(object)["origin"].(string))
		}
		return out
	}
	if got := ids(command(t, "context")); len(got) != 0 {
		t.Fatal("policy applies without follow", got)
	}
	list := command(t, "common", "list")["common"].([]any)
	if len(list) != 2 || list[0].(object)["kind"] != "policy" || list[0].(object)["state"] != "notAdopted" || list[1].(object)["state"] != "notAdopted" {
		t.Fatal(list)
	}
	if _, present := list[1].(object)["alwaysRead"]; present {
		t.Fatal("obsolete field", list)
	}
	free := command(t, "review", "start", "--topic", "topic-100", "--question", "독립적인 검토", "--project", "independent")
	if free["needsReview"] == true || free["baseRevisionId"] != nil {
		t.Fatal(free)
	}
	command(t, "reference", "follow", "HAR-100", "--at", "2026-12-01T00:00:00Z")
	if got := ids(command(t, "context")); len(got) != 1 || got[0] != "HAR-100:common" {
		t.Fatal(got)
	}
	command(t, "reference", "follow", "HAR-101", "--at", "2026-12-01T00:00:00Z")
	if got := ids(command(t, "context")); len(got) != 2 {
		t.Fatal("optional after follow", got)
	}

	v := command(t, "review", "start", "--topic", "topic-100", "--question", "이 프로젝트는 다른 정책을 쓸까?")
	if v["needsReview"] != true {
		t.Fatal("policy topic should need review", v)
	}
	rid := v["id"].(string)
	own := t.TempDir()
	writeHAR(t, own, "103", "reviewId: "+rid)
	plain := filepath.Join(own, "HAR-103-test.md")
	replace(t, plain, "topicId: topic-103", "topicId: topic-100")
	rejectCommand(t, "review", "adopt", "--id", rid, "--file", plain, "--reason", "관계 없이 덮어쓰기")
	writeHAR(t, own, "104", "reviewId: "+rid+"\nalwaysRead: true\nsupersedes: [{adrId: HAR-100, reason: 외부 규격}]")
	file := filepath.Join(own, "HAR-104-test.md")
	replace(t, file, "topicId: topic-104", "topicId: topic-100")
	command(t, "review", "adopt", "--id", rid, "--file", file, "--reason", "외부 규격 때문에 대체")
	got := ids(command(t, "context"))
	if len(got) != 2 || got[0] != "HAR-101:common" || got[1] != "HAR-104:own" {
		t.Fatal("project supersedes policy", got)
	}
	command(t, "review", "start", "--topic", "topic-x", "--question", "다른 프로젝트 질문", "--project", "other")
	if v := command(t, "context", "--project", "other"); len(ids(v)) != 0 {
		t.Fatal("unfollowed policy leaked", v)
	}

	review2 := command(t, "review", "start", "--topic", "topic-101", "--question", "공통 결정을 대체할까?")["id"].(string)
	writeHAR(t, own, "105", "reviewId: "+review2+"\nalwaysRead: true\nsupersedes: [{adrId: HAR-101, reason: 프로젝트 고유}]")
	f2 := filepath.Join(own, "HAR-105-test.md")
	replace(t, f2, "topicId: topic-105", "topicId: topic-101")
	command(t, "review", "adopt", "--id", review2, "--file", f2, "--reason", "공통 결정 대체")
	got = ids(command(t, "context"))
	if len(got) != 2 || got[0] != "HAR-104:own" || got[1] != "HAR-105:own" {
		t.Fatal("project supersedes followed common", got)
	}
	command(t, "reference", "follow", "HAR-100", "--at", "2026-12-01T00:00:00Z", "--project", "other")
	r3 := command(t, "review", "start", "--topic", "topic-100", "--question", "이 정책을 그만 따를까?", "--project", "other")["id"].(string)
	writeHAR(t, own, "106", "reviewId: "+r3+"\nretires: [{adrId: HAR-100, reason: 대상 아님}]")
	f3 := filepath.Join(own, "HAR-106-test.md")
	replace(t, f3, "topicId: topic-106", "topicId: topic-100")
	replace(t, f3, "projectId: adr-harness", "projectId: other")
	command(t, "review", "adopt", "--id", r3, "--file", f3, "--reason", "정책 적용 제외", "--project", "other")
	if v := command(t, "context", "--project", "other"); len(ids(v)) != 0 {
		t.Fatal("retired policy", v)
	}
	if got := ids(command(t, "context")); len(got) != 2 {
		t.Fatal("retire is per project", got)
	}

}
