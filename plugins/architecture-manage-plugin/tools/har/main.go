package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func run(args []string, out io.Writer) error {
	if len(args) > 0 && args[0] == "sync" {
		return syncCLI(args[1:], os.Stdin, out)
	}
	if len(args) > 0 && args[0] == "review" {
		return reviewCLI(args[1:], os.Stdin, out)
	}
	if len(args) > 0 && args[0] == "reference" {
		return referenceCLI(args[1:], out)
	}
	if len(args) > 0 && args[0] == "evidence" {
		return evidenceCLI(args[1:], os.Stdin, out)
	}
	if len(args) > 0 && args[0] == "alternative" {
		return alternativeCLI(args[1:], os.Stdin, out)
	}
	if len(args) > 0 && args[0] == "correction" {
		return correctionCLI(args[1:], os.Stdin, out)
	}
	if len(args) > 0 && args[0] == "term" {
		return termCLI(args[1:], os.Stdin, out)
	}
	if len(args) > 0 && args[0] == "merge" {
		return mergeCLI(args[1:], out)
	}
	if len(args) > 0 && args[0] == "common" {
		return commonCLI(args[1:], out)
	}
	if len(args) == 1 && args[0] == "id" {
		id, err := newID()
		if err != nil {
			return err
		}
		return json.NewEncoder(out).Encode(object{"id": id})
	}
	opts := flag.NewFlagSet("har", flag.ContinueOnError)
	docs := opts.String("docs", "", "원문 디렉터리 (조회 시 임시 DB 사용)")
	file := opts.String("db", "", "개인 DB 파일, 기본값은 HAR_DB 또는 사용자 설정 디렉터리")
	pid := opts.String("project", "", "프로젝트 ID (기본값은 .architecture/project.yaml)")
	archive := opts.String("archive", "", "최초 이관할 과거 판본 디렉터리")
	expect := opts.String("expect", "", "변경할 문서의 현재 판본 ID")
	reason := opts.String("reason", "", "새 판본을 확정하는 이유")
	version := opts.String("revision", "", "특정 판본 ID")
	check := opts.Bool("check", false, "import 호환성 검사 후 전체 롤백")
	raw := opts.Bool("raw", false, "원문 출력")
	doctor := opts.Bool("doctor", false, "내장 SQLite와 스키마 및 시간대 검사")
	at := opts.String("at", time.Now().UTC().Format(utcFormat), "기준 시각 (YYYY-MM-DDTHH:MM:SSZ)")
	cmd, id := "show", ""
	var flags []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") && !harID.MatchString(a) {
			flags = append(flags, a)
			f := opts.Lookup(strings.TrimLeft(a, "-"))
			if f != nil && f.Name != "check" && f.Name != "raw" && f.Name != "doctor" && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
		} else if (a == "context" || a == "init" || a == "import" || a == "history" || a == "status" || a == "backup") && cmd == "show" && id == "" {
			cmd = a
		} else if id == "" {
			id = a
		} else {
			return errors.New("문서 ID는 하나만 지정하세요")
		}
	}
	opts.Usage = func() {
		fmt.Fprintln(opts.Output(), "har [context | sync scan|apply | id | review | common | reference | evidence | alternative | correction | term | merge | init | import | history | status | backup FILE] [ID] [options]")
		opts.PrintDefaults()
	}
	if err := opts.Parse(flags); err != nil {
		return err
	}
	if cmd == "context" && (id != "" || *version != "" || *raw || *doctor) {
		return errors.New("har context [--project ID] [--at UTC] [--db FILE]")
	}
	if *check && (cmd != "import" || *doctor) {
		return errors.New("--check는 import에서만 사용합니다")
	}
	if cmd == "backup" && (id == "" || *raw || *version != "") {
		return errors.New("har backup 새파일경로")
	}
	if *raw && id == "" || *version != "" && id == "" || cmd == "history" && (id == "" || *raw && *version == "") || id != "" && (cmd == "init" || cmd == "status") {
		return errors.New("ID와 --raw/--revision 조합을 확인하세요")
	}
	if cmd != "import" && (*archive != "" || *expect != "" || *reason != "") {
		return errors.New("가져오기 옵션은 import에만 사용합니다")
	}
	if cmd == "import" && (*raw || *version != "" || (*expect != "" || *reason != "") && (id == "" || *expect == "" || strings.TrimSpace(*reason) == "" || *archive != "")) {
		return errors.New("변경 확정에는 import ID --expect 판본 --reason 이유를 사용하세요")
	}
	if _, err := time.Parse(utcFormat, *at); err != nil || len(*at) != 20 {
		return errors.New("--at은 YYYY-MM-DDTHH:MM:SSZ 형식이어야 합니다")
	}
	zone, err := time.LoadLocation("Asia/Seoul")
	if err != nil {
		return err
	}
	temporary := cmd == "show" && *docs != ""
	if *docs != "" && cmd != "import" && (!temporary || *file != "" || *version != "") {
		return errors.New("임시 조회와 중앙 DB 옵션을 혼용할 수 없습니다")
	}
	var db *sql.DB
	var path string
	if temporary || *doctor {
		db, err = database()
	} else {
		path, err = storePath(*file)
		if err != nil {
			return err
		}
		if _, statErr := os.Lstat(path); *check && os.IsNotExist(statErr) {
			db, err = database()
		} else {
			db, err = openStoreMode(path, cmd == "init", cmd == "import", cmd)
		}
	}
	if err != nil {
		return err
	}
	defer db.Close()
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if cmd == "backup" {
		stats, err := backup(db, id)
		if err != nil {
			return err
		}
		return enc.Encode(stats)
	}
	if *doctor || cmd == "init" || cmd == "status" {
		var v, ok string
		var count int
		if err = db.QueryRow("SELECT sqlite_version(),count(*) FROM sqlite_schema WHERE type='table'").Scan(&v, &count); err != nil {
			return err
		}
		if err = db.QueryRow("PRAGMA integrity_check").Scan(&ok); err != nil {
			return err
		}
		if count != 22 || ok != "ok" {
			return errors.New("스키마 검사 실패")
		}
		if *doctor {
			_, err = fmt.Fprintf(out, "%s %s/%s, SQLite %s, %d tables, Asia/Seoul OK\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, v, count)
			return err
		}
		var projects, docs, revisions, edges, invalid int
		err = db.QueryRow(`SELECT (SELECT count(*) FROM project),(SELECT count(*) FROM adr),(SELECT count(*) FROM revision),(SELECT count(*) FROM relation),(SELECT count(*) FROM pragma_foreign_key_check)`).Scan(&projects, &docs, &revisions, &edges, &invalid)
		if err != nil {
			return err
		}
		if invalid != 0 {
			return errors.New("외래 키 무결성 검사 실패")
		}
		return enc.Encode(object{"db": path, "projects": projects, "documents": docs, "revisions": revisions, "relations": edges, "integrity": ok, "tables": count, "sqlite": v})
	}
	owner := project
	cfg := projectConfig{ID: project}
	if !temporary || *pid != "" {
		cfg, err = loadProject(*pid)
		if err != nil {
			return err
		}
		owner = cfg.ID
	}
	if temporary || cmd == "import" {
		if *docs == "" {
			*docs = filepath.Join("docs", "adr")
		}
		b := batch{check: *check, project: owner, dir: *docs, archive: *archive, expected: *expect, reason: *reason, zone: zone, cfg: cfg}
		if cmd == "import" {
			b.only = id
		}
		stats, err := b.apply(db)
		if err != nil {
			return err
		}
		if !temporary {
			return enc.Encode(stats)
		}
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var result object
	var data []byte
	if cmd == "context" {
		result, err = contextSummary(tx, owner, *at)
	} else if cmd == "history" || *version != "" {
		result, data, err = history(tx, owner, id, *version)
	} else if id == "" {
		result, err = summary(tx, *at, owner)
	} else {
		result, data, err = lookup(tx, id, *at, owner, !temporary)
	}
	if err != nil {
		return err
	}
	if *raw {
		_, err = out.Write(data)
		return err
	}
	return enc.Encode(result)
}
func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
