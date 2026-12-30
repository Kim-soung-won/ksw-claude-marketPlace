package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLeadingDashID(t *testing.T) {
	central(t)
	dir := t.TempDir()
	id := "-123456789012345678901"
	writeHAR(t, dir, "001", "")
	file := filepath.Join(dir, "HAR-001-test.md")
	replace(t, file, "HAR-001", id)
	if err := os.Rename(file, filepath.Join(dir, id+".md")); err != nil {
		t.Fatal(err)
	}
	command(t, "import", id, "--docs", dir)
	if v := command(t, id); v["id"] != id {
		t.Fatal(v)
	}
	command(t, "history", id)
	if len(command(t, "id")["id"].(string)) != 22 {
		t.Fatal("ID length")
	}
	var out bytes.Buffer
	if err := run([]string{id, "--raw"}, &out); err != nil || !strings.Contains(out.String(), id) {
		t.Fatal(err)
	}
}

func TestImportCheck(t *testing.T) {
	dir := t.TempDir()
	writeHAR(t, dir, "001", "")
	db := filepath.Join(t.TempDir(), "missing.db")
	t.Setenv("HAR_DB", db)
	args := []string{"import", "--check", "--docs", dir, "--project", project}
	if command(t, args...)["check"] != true {
		t.Fatal("missing preview")
	}
	if _, err := os.Stat(db); !os.IsNotExist(err) {
		t.Fatal("created DB")
	}
	central(t)
	command(t, args...)
	if command(t, "status")["documents"] != float64(0) {
		t.Fatal("preview committed")
	}
	writeFileForSync(t, filepath.Join(dir, "002-old.md"), "---\nid: ADR-002\nscope: old\nstatus: accepted\n---\n")
	var out bytes.Buffer
	err := run(args, &out)
	for _, key := range []string{"002-old.md", "scope", "status", "decision", "recordedAt", "topicId", "파일명"} {
		if err == nil || !strings.Contains(err.Error(), key) {
			t.Fatal(key, err)
		}
	}
	rejectCommand(t, "import", "--docs", dir)
	if command(t, "status")["documents"] != float64(0) {
		t.Fatal("partial import")
	}
	if err = os.Remove(filepath.Join(dir, "002-old.md")); err != nil {
		t.Fatal(err)
	}
	command(t, "import", "--docs", dir)
	replace(t, filepath.Join(dir, "HAR-001-test.md"), "테스트", "개정")
	rejectCommand(t, args...)
	head := command(t, "HAR-001")["revisionId"].(string)
	command(t, append(args, "HAR-001", "--expect", head, "--reason", "개정")...)
	if command(t, "HAR-001")["revisionId"] != head {
		t.Fatal("preview advanced head")
	}
}

func TestContext(t *testing.T) {
	dbfile := central(t)
	dir := t.TempDir()
	writeHAR(t, dir, "001", "alwaysRead: true")
	writeHAR(t, dir, "002", "alwaysRead: false")
	writeHAR(t, dir, "003", "")
	writeHAR(t, dir, "004", "alwaysRead: true")
	replace(t, filepath.Join(dir, "HAR-004-test.md"), "projectId: adr-harness", "common: true")
	command(t, "import", "--docs", dir)
	at := func(when string) []any { return command(t, "context", "--at", when)["decisions"].([]any) }
	now := "2026-12-22T00:00:00Z"
	if len(at(now)) != 3 || len(at("2026-12-15T00:00:00Z")) != 0 {
		t.Fatal(at(now))
	}
	if len(command(t, "context", "--project", "other")["decisions"].([]any)) != 0 {
		t.Fatal("scope leak")
	}
	db, err := openStore(dbfile, false, true)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec("INSERT INTO project_adr_reference(project_id,source_adr_id,mode,starts_at) VALUES(?,?,'FOLLOW',?)", project, "HAR-004", now)
	db.Close()
	if err != nil {
		t.Fatal(err)
	}
	if len(at(now)) != 4 {
		t.Fatal(at(now))
	}
	first := at(now)[0].(object)
	if first["id"] != "HAR-001" || first["decision"] != "테스트" || first["scope"].(object)["projectId"] != project {
		t.Fatal(first)
	}
	f := filepath.Join(dir, "HAR-001-test.md")
	rid := beginReview(t, "현행 검토")["id"].(string)
	for _, flag := range []string{"alwaysRead: false", "alwaysRead: true", ""} {
		writeHAR(t, dir, "001", flag)
		got := command(t, "import", "HAR-001", "--docs", dir, "--expect", first["revisionId"].(string), "--reason", "이전 표기 정리")
		if got["revisionsAdded"] != float64(0) || command(t, "review", "show", "--id", rid)["changed"] != false {
			t.Fatal(got)
		}
	}
	replace(t, f, "effectiveFrom: \"2026-12-17\"", "effectiveFrom: \"2027-01-01\"")
	command(t, "import", "HAR-001", "--docs", dir, "--expect", first["revisionId"].(string), "--reason", "효력 변경")
	if len(at(now)) != 4 || len(at("2027-01-01T00:00:00Z")) != 4 || at("2027-01-01T00:00:00Z")[0].(object)["revisionId"] == first["revisionId"] {
		t.Fatal("wrong revision")
	}
	writeHAR(t, dir, "005", "supersedes: [HAR-001]")
	command(t, "import", "HAR-005", "--docs", dir)
	if len(at(now)) != 4 {
		t.Fatal(at(now))
	}
	writeHAR(t, dir, "006", "alwaysRead: \"true\"")
	command(t, "import", "--check", "--docs", dir)
	writeHAR(t, dir, "006", "alwaysRead: true")
	replace(t, filepath.Join(dir, "HAR-006-test.md"), "topic-006", "topic-004")
	command(t, "import", "--docs", dir)
	summary := command(t, "context", "--at", now)
	if len(summary["decisions"].([]any)) != 3 || len(summary["needsReview"].([]any)) != 2 {
		t.Fatal(summary)
	}
}

func TestRetiredWithinProject(t *testing.T) {
	dir := t.TempDir()
	writeHAR(t, dir, "001", "alwaysRead: true")
	writeHAR(t, dir, "002", "retires: [HAR-001]")
	if v := readResult(t, dir); v["selection"] != "retired" {
		t.Fatal(v)
	}
	central(t)
	command(t, "import", "--docs", dir)
	ctx := command(t, "context", "--at", "2026-12-22T00:00:00Z")
	if len(ctx["decisions"].([]any)) != 0 || len(ctx["needsReview"].([]any)) != 0 {
		t.Fatal(ctx)
	}
	v := beginReview(t, "폐기한 결정을 다시 도입할까?")
	if v["baseRevisionId"] != nil || v["needsReview"] != nil {
		t.Fatal(v)
	}
	writeHAR(t, dir, "003", "retires: [HAR-001]")
	replace(t, filepath.Join(dir, "HAR-003-test.md"), "effectiveFrom: \"2026-12-17\"\n", "")
	if v := readResult(t, dir); v["selection"] != "needs_review" {
		t.Fatal("unknown effective date", v)
	}
}

func TestAmbiguousReviewStart(t *testing.T) {
	central(t)
	dir := t.TempDir()
	writeHAR(t, dir, "001", "")
	writeHAR(t, dir, "002", "exceptionTo: [HAR-001]")
	command(t, "import", "--docs", dir)
	v := beginReview(t, "예외가 있는 정책을 바꿀까?")
	if v["needsReview"] != true || v["baseRevisionId"] != nil {
		t.Fatal(v)
	}
	if beginReview(t, "예외가 있는 정책을 바꿀까?")["id"] != v["id"] {
		t.Fatal("duplicate")
	}
	id := v["id"].(string)
	if command(t, "review", "show", "--id", id)["needsReview"] != true {
		t.Fatal("show")
	}
	rejectCommand(t, "review", "adopt", "--id", id, "--file", filepath.Join(dir, "HAR-001-test.md"), "--reason", "자동 확정 금지")
}

func TestProjectSettings(t *testing.T) {
	central(t)
	if err := os.WriteFile(".architecture/project.yaml", []byte("projectId: adr-harness\ntimeZone: UTC\nstartedOn: \"2026-12-01\"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	writeHAR(t, dir, "001", "")
	command(t, "import", "--docs", dir)
	if v := command(t, "HAR-001"); v["effectiveFromUTC"] != "2026-12-17T00:00:00Z" {
		t.Fatal("zone", v)
	}
	if v := command(t, "context"); v["startedOn"] != "2026-12-01" {
		t.Fatal(v)
	}
	if err := os.WriteFile(".architecture/project.yaml", []byte("projectId: adr-harness\ntimeZone: Asia/Seoul\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if v := beginReview(t, "시간대를 바꿀까?"); v["warnings"] == nil {
		t.Fatal("expected stored zone warning", v)
	}
	if err := os.WriteFile(".architecture/project.yaml", []byte("projectId: adr-harness\ntimeZone: Mars/Base\n"), 0600); err != nil {
		t.Fatal(err)
	}
	rejectCommand(t, "context")
}

func TestNarrowScope(t *testing.T) {
	central(t)
	dir := t.TempDir()
	writeHAR(t, dir, "001", "")
	writeHAR(t, dir, "002", "exceptionTo: [HAR-001]")
	admin := filepath.Join(dir, "HAR-002-test.md")
	replace(t, admin, "topicId: topic-002", "topicId: topic-001")
	replace(t, admin, "scope: {projectId: adr-harness}", "scope: {projectId: adr-harness, screen: admin}")
	command(t, "import", "--docs", dir)
	if v := command(t, "HAR-002"); v["selection"] != "needs_review" {
		t.Fatal(v)
	}
	if v := command(t, "context"); len(v["needsReview"].([]any)) != 2 {
		t.Fatal(v)
	}
	v := command(t, "review", "start", "--topic", "topic-001", "--question", "관리자 화면 차트를 바꿀까?", "--area", "screen=reports")
	if v["needsReview"] != true || v["scope"].(object)["screen"] != "reports" {
		t.Fatal(v)
	}
	id := v["id"].(string)
	if err := reviewCLI([]string{"append", "--id", id}, strings.NewReader(`[{"speaker":"user","sourceKey":"n1","original":"보고서 화면만 바꾸자"}]`), new(bytes.Buffer)); err != nil {
		t.Fatal(err)
	}
	writeHAR(t, dir, "003", "reviewId: "+id)
	report := filepath.Join(dir, "HAR-003-test.md")
	replace(t, report, "topicId: topic-003", "topicId: topic-001")
	replace(t, report, "scope: {projectId: adr-harness}", "scope: {projectId: adr-harness, screen: reports}")
	if command(t, "review", "adopt", "--id", id, "--file", report, "--reason", "보고서 화면 한정")["status"] != "COMPLETED" {
		t.Fatal("narrow adoption")
	}
	other := command(t, "review", "start", "--topic", "topic-001", "--question", "전체 정책을 바꿀까?")["id"].(string)
	rejectCommand(t, "review", "adopt", "--id", other, "--file", filepath.Join(dir, "HAR-001-test.md"), "--reason", "기존 판본 개정")
	rejectCommand(t, "review", "start", "--topic", "topic-001", "--question", "q", "--area", "projectId=x")
}

func TestReferences(t *testing.T) {
	central(t)
	dir := t.TempDir()
	writeHAR(t, dir, "004", "alwaysRead: true")
	replace(t, filepath.Join(dir, "HAR-004-test.md"), "projectId: adr-harness", "common: true")
	writeHAR(t, dir, "001", "")
	command(t, "import", "--docs", dir)
	rejectCommand(t, "reference", "follow", "HAR-001")
	command(t, "reference", "follow", "HAR-004", "--at", "2026-12-20T00:00:00Z")
	rejectCommand(t, "reference", "follow", "HAR-004", "--at", "2026-12-20T00:00:00Z")
	vctx := command(t, "context", "--at", "2026-12-22T00:00:00Z")
	items := vctx["decisions"].([]any)
	if len(items) != 2 || items[0].(object)["origin"] != "own" || items[1].(object)["origin"] != "common" {
		t.Fatal(vctx)
	}
	if v := command(t, "reference", "list"); len(v["references"].([]any)) != 1 {
		t.Fatal(v)
	}
	origin := t.TempDir()
	writeHAR(t, origin, "010", "alwaysRead: true")
	replace(t, filepath.Join(origin, "HAR-010-test.md"), "projectId: adr-harness", "projectId: origin")
	command(t, "import", "--docs", origin, "--project", "origin")
	fork := command(t, "reference", "fork", "--parent", "origin", "--at", "2026-12-20T00:00:00Z", "--project", "child")
	if len(fork["pinned"].([]any)) != 1 {
		t.Fatal(fork)
	}
	if v := command(t, "context", "--project", "child", "--at", "2026-12-22T00:00:00Z"); len(v["decisions"].([]any)) != 1 || v["decisions"].([]any)[0].(object)["origin"] != "inherited" {
		t.Fatal(v)
	}
	child := t.TempDir()
	writeHAR(t, child, "011", "alwaysRead: true\nsupersedes: [HAR-010]")
	f := filepath.Join(child, "HAR-011-test.md")
	replace(t, f, "projectId: adr-harness", "projectId: child")
	replace(t, f, "topicId: topic-011", "topicId: topic-010")
	command(t, "import", "--docs", child, "--project", "child")
	v := command(t, "context", "--project", "child", "--at", "2026-12-22T00:00:00Z")
	decisions := v["decisions"].([]any)
	if len(decisions) != 1 || decisions[0].(object)["id"] != "HAR-011" {
		t.Fatal(v)
	}
	rejectCommand(t, "reference", "fork", "--parent", "adr-harness", "--at", "2026-12-21T00:00:00Z", "--project", "child")
}
