package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func beginReview(t *testing.T, question string) object {
	t.Helper()
	return command(t, "review", "start", "--question", question, "--topic", "topic-001")
}

func TestReviewLifecycle(t *testing.T) {
	central(t)
	dir := t.TempDir()
	writeHAR(t, dir, "001", "")
	file := filepath.Join(dir, "HAR-001-test.md")
	q := "렌더러를 변경할까?"
	id := beginReview(t, q)["id"].(string)
	if beginReview(t, q)["id"] != id {
		t.Fatal("duplicate")
	}
	rejectCommand(t, "review", "show", "--id", id, "--project", "other")
	rejectCommand(t, "review", "show", "--id", id, "--common")
	appendText := func(data string) error {
		return reviewCLI([]string{"append", "--id", id}, strings.NewReader(data), new(bytes.Buffer))
	}
	const text = `[{"speaker":"user","sourceKey":"t1","original":"  원문\n"}]`
	for range 2 {
		if err := appendText(text); err != nil {
			t.Fatal(err)
		}
	}
	if appendText(`[{"speaker":"assistant","original":"ok","sourceKey":"t2"},{"speaker":"user","sourceKey":"t1","original":"다른 내용"}]`) == nil {
		t.Fatal("conflict")
	}
	command(t, "review", "defer", "--id", id, "--reason", "실험 대기")
	if len(command(t, "review", "list")["reviews"].([]any)) != 0 || len(command(t, "review", "list", "--all")["reviews"].([]any)) != 1 {
		t.Fatal("list")
	}
	if appendText(text) == nil {
		t.Fatal("deferred write")
	}
	v := command(t, "review", "resume", "--id", id)
	turns := v["utterances"].([]any)
	if len(turns) != 1 || turns[0].(object)["original"] != "  원문\n" || v["changed"] != false {
		t.Fatal(v)
	}
	writeHAR(t, dir, "001", "reviewId: wrong")
	rejectCommand(t, "review", "adopt", "--id", id, "--file", file, "--reason", "확정")
	writeHAR(t, dir, "001", "relatedTo: [HAR-999]")
	rejectCommand(t, "review", "adopt", "--id", id, "--file", file, "--reason", "확정")
	rejectCommand(t, "HAR-001")
	writeHAR(t, dir, "001", "")
	adopted := command(t, "review", "adopt", "--id", id, "--file", file, "--reason", "확정")
	rev := adopted["resultRevisionId"].(string)
	if adopted["outcome"] != "ADOPT" || command(t, "HAR-001")["revisionId"] != rev {
		t.Fatal(adopted)
	}
	rejectCommand(t, "review", "reject", "--id", id, "--reason", "취소")
	if appendText(text) == nil {
		t.Fatal("late write")
	}
	id = beginReview(t, "보완?")["id"].(string)
	command(t, "review", "defer", "--id", id, "--reason", "다른 변경")
	replace(t, file, "테스트", "다른 결정")
	command(t, "import", "HAR-001", "--docs", dir, "--reason", "개정", "--expect", rev)
	v = command(t, "review", "resume", "--id", id)
	if v["baseRevisionId"] != rev || v["changed"] != true {
		t.Fatal(v)
	}
	replace(t, file, "다른 결정", "보완")
	rejectCommand(t, "review", "adopt", "--id", id, "--file", file, "--reason", "보완", "--expect", rev)
	updated := command(t, "review", "adopt", "--id", id, "--file", file, "--reason", "보완", "--expect", v["currentRevisionId"].(string))
	if updated["baseRevisionId"] != rev || updated["resultRevisionId"] == rev {
		t.Fatal(updated)
	}
	id = beginReview(t, "전환?")["id"].(string)
	rejected := command(t, "review", "reject", "--id", id, "--reason", "비용")
	if rejected["resultRevisionId"] != nil || rejected["outcome"] != "REJECT" {
		t.Fatal(rejected)
	}
}

func TestCommonReview(t *testing.T) {
	central(t)
	id := command(t, "review", "start", "--common", "--topic", "topic-001", "--question", "공통?")["id"].(string)
	dir := t.TempDir()
	writeHAR(t, dir, "001", "")
	file := filepath.Join(dir, "HAR-001-test.md")
	rejectCommand(t, "review", "adopt", "--id", id, "--common", "--file", file, "--reason", "결정")
	replace(t, file, "projectId: adr-harness", "common: true")
	replace(t, file, "effectiveFrom: \"2026", "effectiveFrom: \"2099")
	uid := command(t, "id")["id"].(string)
	replace(t, file, "HAR-001", uid)
	name := filepath.Join(dir, uid+".md")
	if err := os.Rename(file, name); err != nil {
		t.Fatal(err)
	}
	command(t, "review", "adopt", "--id", id, "--common", "--file", name, "--reason", "결정")
	v := command(t, "review", "show", "--id", id, "--common")
	if v["currentRevisionId"] != nil || v["latestRevisionId"] != v["resultRevisionId"] {
		t.Fatal(v)
	}
}
