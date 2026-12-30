package main

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func command(t *testing.T, args ...string) object {
	t.Helper()
	var buf bytes.Buffer
	if err := run(args, &buf); err != nil {
		t.Fatal(args, err)
	}
	var v object
	if err := json.Unmarshal(buf.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func rejectCommand(t *testing.T, args ...string) {
	t.Helper()
	if err := run(args, new(bytes.Buffer)); err == nil {
		t.Fatalf("accepted %v", args)
	}
}

func central(t *testing.T) string {
	t.Helper()
	t.Chdir(t.TempDir())
	if err := os.Mkdir(".architecture", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(".architecture/project.yaml", []byte("projectId: adr-harness\n"), 0600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "db ?# 한글", "central.sqlite3")
	t.Setenv("HAR_DB", path)
	rejectCommand(t, "status")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("read created db")
	}
	command(t, "init")
	command(t, "init")
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("permissions", err)
	}
	return path
}

func replace(t *testing.T, file, old, newValue string) {
	t.Helper()
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	data := strings.Replace(string(raw), old, newValue, 1)
	if data == string(raw) {
		t.Fatal("fixture mismatch")
	}
	if err = os.WriteFile(file, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestCentral(t *testing.T) {
	path := central(t)
	dir := t.TempDir()
	writeHAR(t, dir, "001", "")
	writeHAR(t, dir, "002", "relatedTo: [HAR-001]")
	imp := []string{"import", "--docs", dir, "--project", project}
	command(t, imp...)
	head := command(t, "history", "HAR-002", "--project", project)["head"].(string)
	if command(t, imp...)["unchanged"] != float64(2) {
		t.Fatal("duplicate")
	}
	file := filepath.Join(dir, "HAR-002-test.md")
	original, _ := os.ReadFile(file)
	replace(t, file, "2026-12-17\"\ndecision", "2027-03-01\"\ndecision")
	replace(t, file, "relatedTo: [HAR-001]", "supersedes: [HAR-001]")
	rejectCommand(t, imp...)
	update := append(imp, "HAR-002", "--expect", head, "--reason", "통합")
	command(t, update...)
	if command(t, update...)["revisionsAdded"] != float64(0) {
		t.Fatal("retry created extra revision")
	}
	replace(t, file, "테스트", "변경")
	rejectCommand(t, update...)
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	for at, want := range map[string]string{"2027-02-28T14:59:59Z": "current", "2027-02-28T15:00:00Z": "superseded"} {
		if command(t, "HAR-001", "--project", project, "--at", at)["selection"] != want {
			t.Fatal(at)
		}
	}
	db, err := openStore(path, false, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"DELETE FROM revision", "UPDATE relation SET kind='retires'", "UPDATE adr SET project_id=NULL"} {
		if _, e := db.Exec(q); e == nil {
			t.Fatal("protection disabled", q)
		}
	}
	if _, err = db.Exec("INSERT INTO workspace(root,project_id) VALUES('/private',?)", project); err != nil {
		t.Fatal(err)
	}
	db.Close()
	target := filepath.Join(t.TempDir(), "moved.sqlite")
	command(t, "backup", target)
	rejectCommand(t, "backup", target)
	db, err = openStore(target, false, false)
	if err != nil {
		t.Fatal(err)
	}
	var n int
	if err = db.QueryRow("SELECT count(*) FROM workspace").Scan(&n); err != nil || n != 0 {
		t.Fatal("workspace leaked")
	}
	db.Close()
	var buf bytes.Buffer
	err = run([]string{"HAR-002", "--db", target, "--project", project, "--revision", head, "--raw"}, &buf)
	if err != nil || !bytes.Equal(buf.Bytes(), original) {
		t.Fatal("archive lost", err)
	}
	if command(t, "status", "--db", target)["revisions"] != float64(3) {
		t.Fatal("backup")
	}
}

func TestScopeAndRollback(t *testing.T) {
	central(t)
	dir := t.TempDir()
	writeHAR(t, dir, "001", "")
	writeHAR(t, dir, "002", "relatedTo: [HAR-999]")
	rejectCommand(t, "import", "--docs", dir, "--project", project)
	if command(t, "status")["documents"] != float64(0) {
		t.Fatal("partial import")
	}
	writeHAR(t, dir, "002", "")
	replace(t, filepath.Join(dir, "HAR-002-test.md"), "projectId: adr-harness", "common: true")
	command(t, "import", "--docs", dir, "--project", project)
	rejectCommand(t, "HAR-001", "--project", "p2")
	rejectCommand(t, "history", "HAR-001", "--project", "p2")
	file := filepath.Join(dir, "HAR-001-test.md")
	replace(t, file, "projectId: adr-harness", "projectId: p2")
	rejectCommand(t, "import", "--docs", dir, "--project", "p2")
	replace(t, file, "HAR-001", "HAR-003")
	if err := os.Rename(file, filepath.Join(dir, "HAR-003-test.md")); err != nil {
		t.Fatal(err)
	}
	if command(t, "import", "--docs", dir, "--project", "p2")["unchanged"] != float64(1) {
		t.Fatal("common duplicated")
	}
	if command(t, "status")["documents"] != float64(3) || command(t, "--project", "p2")["documents"] != float64(2) {
		t.Fatal("scope leak")
	}
}

func TestRejectUnrelatedDB(t *testing.T) {
	path := filepath.Join(t.TempDir(), "unrelated")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("CREATE TABLE example(value TEXT)"); err != nil {
		t.Fatal(err)
	}
	db.Close()
	if err = os.Chmod(path, 0600); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(path)
	rejectCommand(t, "init", "--db", path)
	after, _ := os.ReadFile(path)
	if !bytes.Equal(before, after) {
		t.Fatal("unrelated DB modified")
	}
}

func TestConcurrentWriters(t *testing.T) {
	path := central(t)
	dir := t.TempDir()
	writeHAR(t, dir, "001", "")
	command(t, "import", "--docs", dir, "--project", project)
	head := command(t, "history", "HAR-001", "--project", project)["head"].(string)
	zone, _ := time.LoadLocation("Asia/Seoul")
	results := make(chan error, 2)
	for _, value := range []string{"first", "second"} {
		d := t.TempDir()
		writeHAR(t, d, "001", "")
		replace(t, filepath.Join(d, "HAR-001-test.md"), "테스트", value)
		db, err := openStore(path, false, true)
		if err != nil {
			t.Fatal(err)
		}
		b := batch{project: project, dir: d, only: "HAR-001", expected: head, reason: value, zone: zone}
		go func() { defer db.Close(); _, err := b.apply(db); results <- err }()
	}
	failures := 0
	for range 2 {
		if err := <-results; err != nil {
			if !strings.Contains(err.Error(), "원문 차이") {
				t.Fatal(err)
			}
			failures++
		}
	}
	if failures != 1 || command(t, "status")["revisions"] != float64(2) {
		t.Fatal("stale write accepted")
	}
}

func TestArchiveImport(t *testing.T) {
	path := central(t)
	docs, archive := t.TempDir(), t.TempDir()
	writeHAR(t, docs, "039", "")
	writeHAR(t, docs, "040", "")
	current := filepath.Join(docs, "HAR-040-test.md")
	oldRaw, err := os.ReadFile(current)
	if err != nil {
		t.Fatal(err)
	}
	name := "HAR-040-r1.md"
	files := []string{filepath.Join(archive, name)}
	if err = os.WriteFile(files[0], oldRaw, 0600); err != nil {
		t.Fatal(err)
	}
	manifest := fmt.Sprintf("%x  %s\n", sha256.Sum256(oldRaw), name)
	if err = os.WriteFile(filepath.Join(archive, "SHA256SUMS"), []byte(manifest), 0600); err != nil {
		t.Fatal(err)
	}
	writeHAR(t, docs, "040", "supersedes: [HAR-039]")
	replace(t, current, "2026-12-17", "2026-12-22")
	replace(t, current, "2026-12-17", "2026-12-22")
	args := []string{"import", "--docs", docs, "--archive", archive, "--project", project}
	if r := command(t, args...); r["added"] != float64(2) || r["revisionsAdded"] != float64(2+len(files)) {
		t.Fatal(r)
	}
	if r := command(t, args...); r["unchanged"] != float64(2) || r["revisionsAdded"] != float64(0) {
		t.Fatal(r)
	}
	db, err := openStore(path, false, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var n int
		id := archiveName.FindStringSubmatch(filepath.Base(f))[1]
		err = db.QueryRow("SELECT count(*) FROM revision WHERE adr_id=? AND raw=?", id, raw).Scan(&n)
		if err != nil || n != 1 {
			t.Fatal(f, err, n)
		}
	}
	old := command(t, "HAR-040", "--project", project, "--at", "2026-12-21T14:59:59Z")
	now := command(t, "HAR-040", "--project", project, "--at", "2026-12-21T15:00:00Z")
	if old["revisionId"] == now["revisionId"] {
		t.Fatal("wrong revision at transition")
	}
	for _, r := range old["related"].([]any) {
		if r.(map[string]any)["kind"] == "supersedes" {
			t.Fatal("future edge")
		}
	}
	if command(t, "HAR-039", "--project", project, "--at", "2026-12-21T15:00:00Z")["selection"] != "superseded" {
		t.Fatal("missing supersession")
	}
}

func TestProjectCheckpoint(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		path := central(t)
		db, err := openStore(path, false, true)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = db.Exec("INSERT INTO project(id,name) VALUES ('p','P'),('q','Q')"); err != nil {
			t.Fatal(err)
		}
		if legacy {
			if _, err = db.Exec("ALTER TABLE project DROP COLUMN last_reviewed_commit"); err != nil {
				t.Fatal(err)
			}
		}
		db.Close()
		command(t, "status")
		command(t, "init")
		db, err = openStore(path, false, true)
		if err != nil {
			t.Fatal(err)
		}
		var n int
		if err = db.QueryRow("SELECT count(*) FROM project WHERE last_reviewed_commit IS NULL").Scan(&n); err != nil || n != 2 {
			t.Fatal(n, err)
		}
		update := "UPDATE project SET last_reviewed_commit=? WHERE id='p'"
		for _, bad := range []string{"", "abc1234", strings.Repeat("g", 40), strings.Repeat("a", 41), strings.Repeat("a", 40) + "\x00junk"} {
			if _, err = db.Exec(update, bad); err == nil {
				t.Fatal("invalid checkpoint", bad)
			}
		}
		for _, size := range []int{40, 64} {
			hash := strings.Repeat("ab", size/2)
			if _, err = db.Exec(update, hash); err != nil {
				t.Fatal(err)
			}
			command(t, "init")
			if err = db.QueryRow("SELECT count(*) FROM project WHERE (id='p' AND last_reviewed_commit=?) OR (id='q' AND last_reviewed_commit IS NULL)", hash).Scan(&n); err != nil || n != 2 {
				t.Fatal(n, err)
			}
		}
		db.Close()
	}
}

// 이전 스키마의 공통 데이터는 보존하고 귀속된 데이터는 자동 전환하지 않는다.
func TestCommonGlossaryMigration(t *testing.T) {
	for _, kind := range []string{"shared", "local", "external"} {
		t.Run(kind, func(t *testing.T) {
			path := central(t)
			db, err := openStore(path, false, true)
			if err != nil {
				t.Fatal(err)
			}
			_, err = db.Exec(`DROP INDEX glossary_shared;
 ALTER TABLE glossary ADD COLUMN project_id TEXT REFERENCES project(id);
 CREATE UNIQUE INDEX glossary_local ON glossary(project_id,meaning_scope,english_name);
 CREATE UNIQUE INDEX glossary_shared ON glossary(meaning_scope,english_name) WHERE project_id IS NULL;
 CREATE TABLE project_code_exception(project_id TEXT,code_meaning_id TEXT,boundary TEXT,external_code TEXT,exception_reason TEXT);
 INSERT INTO project(id,name) VALUES('demo','demo');
 INSERT INTO glossary(id,meaning_scope,english_name,definition_ko) VALUES('g','order','status','상태');
 INSERT INTO word VALUES('w','status','상태');
 INSERT INTO term_component VALUES('g',1,'w');
 INSERT INTO code_meaning VALUES('c','g','Paid','결제됨','PAID');
 PRAGMA user_version=2;`)
			if err != nil {
				t.Fatal(err)
			}
			switch kind {
			case "local":
				_, err = db.Exec("UPDATE glossary SET project_id='demo'")
			case "external":
				_, err = db.Exec("INSERT INTO project_code_exception VALUES('demo','c','pay','00','계약')")
			}
			if err != nil {
				t.Fatal(err)
			}
			db.Close()
			rejectCommand(t, "status")
			command(t, "backup", filepath.Join(t.TempDir(), "old.db"))
			if kind == "shared" {
				command(t, "init")
				if command(t, "init")["tables"] != float64(22) {
					t.Fatal("테이블 개수")
				}
				db, err = openStore(path, false, false)
				if err != nil {
					t.Fatal(err)
				}
				defer db.Close()
				var value string
				if err = db.QueryRow("SELECT recommended_code FROM code_meaning WHERE group_term_id='g'").Scan(&value); err != nil || value != "PAID" {
					t.Fatal(value, err)
				}
				return
			}
			rejectCommand(t, "init")
			db, err = openStoreMode(path, false, false, "backup")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			var count int
			if err = db.QueryRow("SELECT (SELECT count(project_id) FROM glossary)+(SELECT count(*) FROM project_code_exception)").Scan(&count); err != nil || count != 1 {
				t.Fatal(count, err)
			}
		})
	}
}
