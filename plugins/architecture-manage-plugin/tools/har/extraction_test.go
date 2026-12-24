package main

import (
	"fmt"
	"path/filepath"
	"testing"
)

// 분리 후 원본이 개정되어도 출처에는 지정한 판본의 결정문을 표시한다.
func TestExtractedFrom(t *testing.T) {
	path := central(t)
	dir := t.TempDir()
	writeHAR(t, dir, "001", "")
	writeHAR(t, dir, "003", "")
	command(t, "import", "--docs", dir)
	origin := command(t, "history", "HAR-001")["head"].(string)
	other := command(t, "history", "HAR-003")["head"].(string)
	replace(t, filepath.Join(dir, "HAR-001-test.md"), "decision: 테스트", "decision: revised")
	command(t, "import", "HAR-001", "--docs", dir, "--expect", origin, "--reason", "TTL 분리")
	link := func(id string) string {
		return fmt.Sprintf("extractedFrom: [{adrId: HAR-001, reason: TTL 분리, details: {originRevisionId: %q, part: TTL}}]", id)
	}
	for _, bad := range []string{"extractedFrom: [HAR-001]", link("missing"), link(other), link(" "), "extractedFrom: [{adrId: HAR-001, reason: TTL, details: {originRevisionId: " + origin + "}}]"} {
		writeHAR(t, dir, "002", bad)
		rejectCommand(t, "import", "--docs", dir)
		rejectCommand(t, "HAR-002")
	}
	review := command(t,"review","start","--topic","topic-002","--question","TTL 정책은?")["id"].(string)
 adopt:=[]string{"review","adopt","--id",review,"--file",filepath.Join(dir,"HAR-002-test.md"),"--reason","독립적인 TTL 정책"}
 writeHAR(t,dir,"002",link(other))
 rejectCommand(t,adopt...)
 writeHAR(t, dir, "002", link(origin))
 command(t,adopt...)
 command(t, "import", "--docs", dir)
	check := func() {
		child := command(t, "HAR-002")
		forward := child["related"].([]any)[0].(object)
		parent := command(t, "HAR-001")
		reverse := parent["referencedBy"].([]any)[0].(object)
		for _, e := range []object{forward, reverse} {
			details := e["details"].(object)
			if e["kind"] != "extractedFrom" || details["originRevisionId"] != origin || details["part"] != "TTL" {
				t.Fatal(e)
			}
		}
		if parent["decision"] != "revised" || forward["originDecision"] != "테스트" || forward["decision"] != nil || reverse["id"] != "HAR-002" || parent["selection"] != "current" || child["selection"] != "current" {
			t.Fatal(parent, child)
		}
		if len(command(t, "context")["needsReview"].([]any)) != 0 {
			t.Fatal("lineage triggered review")
		}
	}
	check()
	copyPath := filepath.Join(t.TempDir(), "merged.sqlite")
	t.Setenv("HAR_DB", copyPath)
	command(t, "init")
	command(t, "merge", "--from", path)
	check()
}

func TestRelationUpgrade(t *testing.T) {
	path := central(t)
	dir := t.TempDir()
	writeHAR(t, dir, "001", "")
	writeHAR(t, dir, "002", "relatedTo: [HAR-001]")
	command(t, "import", "--docs", dir)
	db, err := openStore(path, false, true)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec("DROP TRIGGER preserve_extraction_origin; PRAGMA user_version=3")
	db.Close()
	if err != nil {
		t.Fatal(err)
	}
	rejectCommand(t, "status")
	command(t, "backup", filepath.Join(t.TempDir(), "v3.db"))
	command(t, "init")
	command(t, "status")
	db, err = openStore(path, false, true)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var count int
	if err = db.QueryRow("SELECT count(*) FROM latest_relation WHERE kind='relatedTo'").Scan(&count); err != nil || count != 1 {
		t.Fatal(count, err)
	}
	for _, q := range []string{
		"DELETE FROM relation", "UPDATE relation SET relation_reason='x'",
		"INSERT INTO relation SELECT source_revision_id,'dependsOn',target_adr_id,'x',NULL,'{}' FROM relation",
	} {
		if _, err = db.Exec(q); err == nil {
			t.Fatal(q)
		}
	}
}
