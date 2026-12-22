package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeHAR(t *testing.T, dir, id, extra string) {
	t.Helper()
	data := fmt.Sprintf("---\nid: HAR-%s\ntopicId: topic-%s\nstatus: Accepted\nscope: {projectId: adr-harness}\nrecordedAt: \"2026-12-17\"\neffectiveFrom: \"2026-12-17\"\ndecision: 테스트\n%s\n---\n\n# 원문\n", id, id, extra)
	if err := os.WriteFile(filepath.Join(dir, "HAR-"+id+"-test.md"), []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}
func readResult(t *testing.T, dir string) object {
	t.Helper()
	var b bytes.Buffer
	if err := run([]string{"--docs", dir, "HAR-001", "--at", "2026-12-22T00:00:00Z"}, &b); err != nil {
		t.Fatal(err)
	}
	var v object
	if err := json.Unmarshal(b.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	return v
}
func TestSupersession(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "HAR [한글]")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	writeHAR(t, dir, "001", "")
	writeHAR(t, dir, "002", "supersedes: [HAR-001]")
	writeHAR(t, dir, "003", "supersedes: [HAR-002]")
	r := readResult(t, dir)
	if r["selection"] != "superseded" || fmt.Sprint(r["replacementPath"]) != "[HAR-001 HAR-002 HAR-003]" {
		t.Fatal(r)
	}
	writeHAR(t, dir, "004", "supersedes: [HAR-001]")
	if readResult(t, dir)["selection"] != "needs_review" {
		t.Fatal("conflict")
	}
	writeHAR(t, dir, "004", "relatedTo: [HAR-001]")
	writeHAR(t, dir, "001", "supersedes: [HAR-003]")
	if readResult(t, dir)["selection"] != "needs_review" {
		t.Fatal("cycle")
	}
}
func TestInvalid(t *testing.T) {
	for _, edge := range []string{"dependsOn: [HAR-999]", "supersedes: [HAR-001]", "relatedTo: [HAR-999]", "decision: repeated", "relatedTo: [{adrId: HAR-001, unsupported: true}]"} {
		dir := t.TempDir()
		writeHAR(t, dir, "001", edge)
		if err := run([]string{"--docs", dir}, new(bytes.Buffer)); err == nil {
			t.Fatal(edge)
		}
	}
}
func TestSeoul(t *testing.T) {
	z, err := time.LoadLocation("Asia/Seoul")
	if err != nil {
		t.Fatal(err)
	}
	day, offset, _, err := effective("2026-12-22", z)
	if err != nil || day != "2026-12-22" || offset != "+09:00" {
		t.Fatal(day, offset, err)
	}
	for _, v := range []string{"2026-12-22T00:00", "2026-12-22T00:00:00+09:00", "2026-12-21T15:00:00Z"} {
		_, _, instant, err := effective(v, z)
		if err != nil || instant != "2026-12-21T15:00:00Z" {
			t.Fatal(v, instant, err)
		}
	}
}
