package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func syncRepo(t *testing.T) func(...string) string {
	t.Helper()
	central(t)
	t.Chdir(t.TempDir())
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	git := func(args ...string) string {
		t.Helper()
		b, err := exec.Command("git", append([]string{"-c", "user.email=test@example.invalid", "-c", "user.name=Test", "-c", "core.hooksPath=/dev/null"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("%q: %v %s", args, err, b)
		}
		return strings.TrimSpace(string(b))
	}
	git("init", "-b", "trunk")
	if err := os.Mkdir(".architecture", 0700); err != nil {
		t.Fatal(err)
	}
	writeFileForSync(t, ".architecture/project.yaml", "projectId: demo\n")
	git("add", ".")
	git("commit", "-m", "first")
	return git
}
func writeFileForSync(t *testing.T, file, data string) {
	t.Helper()
	if err := os.WriteFile(file, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}
func applyReport(t *testing.T, r object, reviews []object, reason string, accept bool) object {
	t.Helper()
	data, err := json.Marshal(object{"range": r, "reviews": reviews, "noReviewsReason": reason})
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	err = syncCLI([]string{"apply", "--branch", "trunk"}, bytes.NewReader(data), &buf)
	if (err == nil) != accept {
		t.Fatalf("accept=%v err=%v %s", accept, err, buf.String())
	}
	if !accept {
		return nil
	}
	var result object
	if err = json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	return result
}
func TestSyncWorkflow(t *testing.T) {
	git := syncRepo(t)
	rejectCommand(t, "sync", "scan")
	scan := func() object { return command(t, "sync", "scan", "--branch", "trunk") }
	initial := scan()
	first := initial["range"].(object)
	if first["base"] != "" || first["tip"] != git("rev-parse", "HEAD") || initial["projectRegistered"] != false {
		t.Fatal(initial)
	}
	applyReport(t, first, []object{}, "", false)
	applied := applyReport(t, first, []object{}, "초기 설정", true)
	if notices, _ := applied["warnings"].([]any); len(notices) != 1 || !strings.Contains(notices[0].(string), "demo를 DB에 새로 등록") {
		t.Fatal(applied)
	}
	if advanced := scan(); advanced["upToDate"] != true || advanced["projectRegistered"] != true {
		t.Fatal("not advanced", advanced)
	}
	git("update-ref", "refs/remotes/origin/trunk", "HEAD")
	git("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/trunk")
	rejectCommand(t, "sync", "scan", "--branch", "feature")
	git("switch", "-c", "feature")
	file := "계약\n 이름.proto"
	writeFileForSync(t, file, "message Product {}")
	git("add", ".")
	git("commit", "-m", "계약 추가")
	if command(t, "sync", "scan")["upToDate"] != true {
		t.Fatal("feature leaked")
	}
	git("switch", "trunk")
	git("merge", "--no-ff", "feature", "-m", "merge API")
	git("switch", "feature")
	writeFileForSync(t, "untracked", "ignored")
	writeFileForSync(t, file, "dirty")
	report := command(t, "sync", "scan")
	changes := report["changes"].([]any)
	if len(changes) != 1 || changes[0].(object)["path"] != file || changes[0].(object)["signal"] != "contract" || len(report["commits"].([]any)) != 2 {
		t.Fatal(report)
	}
	r := report["range"].(object)
	proposal := object{"topicId": "product", "question": "상품을 전송할까?", "observation": "상품 타입 추가"}
	applyReport(t, r, []object{proposal, {"id": "missing", "observation": "fail"}}, "", false)
	if len(command(t, "review", "list")["reviews"].([]any)) != 0 || scan()["range"].(object)["base"] != first["tip"] {
		t.Fatal("partial write")
	}
	// 검토 중 새 커밋이 추가된 경우를 재현한다.
	git("switch", "trunk")
	git("commit", "--allow-empty", "-m", "later")
	id := applyReport(t, r, []object{proposal}, "", true)["reviewIds"].([]any)[0].(string)
	applyReport(t, r, []object{proposal}, "", false)
	second := scan()
	if second["range"].(object)["base"] != r["tip"] || len(second["commits"].([]any)) != 1 {
		t.Fatal(second)
	}
	command(t, "review", "defer", "--id", id, "--reason", "대기")
	applyReport(t, second["range"].(object), []object{{"id": id, "observation": "기존 기록과 대조"}}, "", true)
	v := command(t, "review", "show", "--id", id)
	if v["status"] != "DEFERRED" || len(v["gitChecks"].([]any)) != 2 || len(v["utterances"].([]any)) != 0 {
		t.Fatal(v)
	}
	if !scan()["upToDate"].(bool) {
		t.Fatal("deferred review blocked advance")
	}
	git("update-ref", "refs/heads/trunk", first["tip"].(string))
	rejectCommand(t, "sync", "scan")
}
func TestSyncGuard(t *testing.T) {
	git := syncRepo(t)
	scan := func() object { return command(t, "sync", "scan", "--branch", "trunk")["range"].(object) }
	r := scan()
	r["projectId"] = "other"
	applyReport(t, r, []object{}, "wrong", false)
	git("switch", "-c", "experiment")
	git("commit", "--allow-empty", "-m", "experiment")
	r = scan()
	r["tip"] = git("rev-parse", "HEAD")
	applyReport(t, r, []object{}, "wrong", false)
	git("switch", "trunk")
	git("commit", "--allow-empty", "-m", "conflict")
	git("update-ref", "refs/remotes/origin/trunk", "experiment")
	rejectCommand(t, "sync", "scan", "--branch", "trunk")
	git("update-ref", "-d", "refs/remotes/origin/trunk")
	writeFileForSync(t, ".architecture/project.yaml", "projectId: other\n")
	rejectCommand(t, "sync", "scan", "--branch", "trunk")
}

func TestSyncSameRangeConcurrent(t *testing.T) {
	git := syncRepo(t)
	r := syncRange{Project: "demo", Branch: "trunk", Tip: git("rev-parse", "trunk")}
	report := syncReport{Range: r, Reviews: []syncProposal{{Topic: "database", Question: "DB 선택", Observation: "DB 변경"}}}
	results := make(chan error, 2)
	for range 2 {
		go func() {
			db, err := openStore(os.Getenv("HAR_DB"), false, true)
			if err == nil {
				defer db.Close()
				_, err = report.save(db, r)
			}
			results <- err
		}()
	}
	a, b := <-results, <-results
	if (a == nil) == (b == nil) {
		t.Fatal(a, b)
	}
	reviews := command(t, "review", "list")["reviews"].([]any)
	if len(reviews) != 1 {
		t.Fatal(reviews)
	}
	v := command(t, "review", "show", "--id", reviews[0].(object)["id"].(string))
	if len(v["gitChecks"].([]any)) != 1 {
		t.Fatal(v)
	}
}

func TestSyncRemoteAndReuse(t *testing.T) {
	git := syncRepo(t)
	id := command(t, "review", "start", "--topic", "list", "--question", "목록 변경")["id"].(string)
	git("switch", "-c", "feature")
	git("commit", "--allow-empty", "-m", "remote")
	git("update-ref", "refs/remotes/origin/trunk", "HEAD")
	git("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/trunk")
	r := command(t, "sync", "scan")["range"].(object)
	if r["tip"] != git("rev-parse", "HEAD") {
		t.Fatal(r)
	}
	p := object{"topicId": "list", "question": "목록 변경", "observation": "기존 후보와 일치"}
	if applyReport(t, r, []object{p}, "", true)["reviewIds"].([]any)[0] != id {
		t.Fatal("duplicate")
	}
	command(t, "review", "reject", "--id", id, "--reason", "기각")
	git("commit", "--allow-empty", "-m", "next")
	git("update-ref", "refs/remotes/origin/trunk", "HEAD")
	next := command(t, "sync", "scan")["range"].(object)
	applyReport(t, next, []object{{"id": id, "observation": "완료 건 변경 시도"}}, "", false)
	applyReport(t, next, []object{}, "추가 변경 없음", true)
}
