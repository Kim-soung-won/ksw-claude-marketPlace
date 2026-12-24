package main

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// 이 도구가 생성한 DB만 연다. 다른 SQLite 파일에 자동으로 DDL을 적용하지 않는다.
const appID = 0x48415232

func storePath(override string) (string, error) {
	if override == "" {
		override = os.Getenv("HAR_DB")
	}
	if override != "" {
		return filepath.Abs(override)
	}
	root, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "architecture-manage-plugin", "adr.sqlite3"), nil
}

func projectID(explicit string) (string, error) {
	cfg, err := loadProject(explicit)
	return cfg.ID, err
}

func openStore(file string, init, write bool) (*sql.DB, error) {
	return openStoreMode(file, init, write, "")
}

func openStoreMode(file string, init, write bool, command string) (*sql.DB, error) {
	memory := file == ":memory:"
	if !memory {
		if init {
			if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
				return nil, err
			}
			f, err := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if err == nil {
				if err = f.Close(); err != nil {
					return nil, err
				}
			} else if !os.IsExist(err) {
				return nil, err
			}
		}
		info, err := os.Lstat(file)
		if err != nil {
			return nil, fmt.Errorf("중앙 DB를 확인하세요 (최초 실행은 har init): %w", err)
		}
		if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
			return nil, fmt.Errorf("개인용 일반 파일(권한 0600)이 필요합니다: %s", file)
		}
	}
	dsn := ":memory:"
	if !memory {
		u := url.URL{Scheme: "file", Path: file}
		q := url.Values{"mode": {"ro"}, "_pragma": {"busy_timeout(5000)", "foreign_keys(1)", "recursive_triggers(1)"}}
		if init || write {
			q.Set("mode", "rw")
			q.Set("_txlock", "immediate")
		}
		u.RawQuery = q.Encode()
		dsn = u.String()
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err = prepare(db, init, command); err != nil {
		db.Close()
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return db, nil
}

func prepare(db *sql.DB, initialize bool, command string) error {
	if _, err := db.Exec("PRAGMA foreign_keys=ON; PRAGMA recursive_triggers=ON;"); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var app, version, n int
	if err = tx.QueryRow("SELECT application_id,user_version,(SELECT count(*) FROM sqlite_schema) FROM pragma_application_id,pragma_user_version").Scan(&app, &version, &n); err != nil {
		return err
	}
	if app == 0 && version == 0 && n == 0 && initialize {
		for _, name := range []string{"adr.sql", "alternative_pilot.sql", "correction_pilot.sql", "history.sql"} {
			b, err := ddl.ReadFile(name)
			if err != nil {
				return err
			}
			// 개별 파일의 트랜잭션 대신 전체 스키마에 하나의 트랜잭션을 사용한다.
			var script bytes.Buffer
			for _, line := range strings.Split(string(b), "\n") {
				if line == "BEGIN;" || line == "COMMIT;" || strings.HasPrefix(line, "PRAGMA foreign_keys") || strings.HasPrefix(line, "PRAGMA recursive_triggers") {
					continue
				}
				script.WriteString(line + "\n")
			}
			if _, err = tx.Exec(script.String()); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
		if _, err = tx.Exec(fmt.Sprintf("PRAGMA application_id=%d", appID)); err != nil {
			return err
		}
	} else if app != appID || (version != 2 && version != 3 && version != 4) {
		return fmt.Errorf("지원하지 않는 DB 형식 (app=%d, version=%d)", app, version)
	}
	var tables, guards, fk, recursive int
	err = tx.QueryRow(`SELECT (SELECT count(*) FROM sqlite_schema WHERE type='table' AND name NOT LIKE 'sqlite_%'),
 (SELECT count(*) FROM sqlite_schema WHERE type='trigger' AND name IN
 ('freeze_adr','no_revision_edit','no_revision_delete','no_late_edge','closed_review','freeze_relation_UPDATE','freeze_relation_DELETE')),
 (SELECT foreign_keys FROM pragma_foreign_keys),(SELECT recursive_triggers FROM pragma_recursive_triggers)`).Scan(&tables, &guards, &fk, &recursive)
	if err != nil {
		return err
	}
	expected := 22
	if version == 2 {
		expected = 23
	}
	if tables != expected || guards != 7 || fk != 1 || recursive != 1 {
		return errors.New("스키마 또는 기록 보호 규칙이 누락됐습니다")
	}
	if version == 2 {
		switch command {
		case "backup":
			return tx.Commit()
		case "init":
			if err := migrateGlossary(tx); err != nil {
				return err
			}
		default:
			return errors.New("기존 DB는 har backup 후 har init으로 공통 사전 형식으로 이관하세요")
		}
	}
	if version == 2 || version == 3 {
		if command == "backup" {
			return tx.Commit()
		}
		if command != "init" {
			return errors.New("기존 DB는 har backup 후 har init으로 관계 형식(v4)에 이관하세요")
		}
		if err := migrateRelations(tx); err != nil {
			return fmt.Errorf("관계 이관 실패: %w", err)
		}
	}
	var protected int
 if err=tx.QueryRow(`SELECT count(*) FROM sqlite_schema WHERE type='trigger' AND name IN ('check_relation','preserve_extraction_origin')`).Scan(&protected); err!=nil{return err}
 if protected!=2 {return errors.New("분리 출처 보호 규칙이 누락됐습니다")}
 if initialize && app == appID {
		var found int
		if err := tx.QueryRow("SELECT count(*) FROM pragma_table_info('project') WHERE name='last_reviewed_commit'").Scan(&found); err != nil {
			return err
		}
		if found == 0 {
			if _, err := tx.Exec(`ALTER TABLE project ADD COLUMN last_reviewed_commit TEXT
				CHECK (last_reviewed_commit IS NULL OR (
					length(last_reviewed_commit) IN (40,64)
					AND instr(last_reviewed_commit, char(0)) = 0
					AND last_reviewed_commit NOT GLOB '*[^0-9a-f]*'))`); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func database() (*sql.DB, error) { return openStore(":memory:", true, true) }

// 일관된 SQLite 스냅샷을 만들고 기기 전용 작업 경로를 제외한다.
func backup(db *sql.DB, destination string) (object, error) {
	path, err := filepath.Abs(destination)
	if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	complete := false
	defer func() {
		if !complete {
			os.Remove(path)
		}
	}()
	if err = f.Close(); err != nil {
		return nil, err
	}
	if _, err = db.Exec("VACUUM INTO ?", path); err != nil {
		return nil, err
	}
	copyDB, err := openStoreMode(path, false, true, "backup")
	if err != nil {
		return nil, err
	}
	defer copyDB.Close()
	if _, err = copyDB.Exec("PRAGMA secure_delete=ON; DELETE FROM workspace;"); err != nil {
		return nil, err
	}
	var integrity string
	var invalid int
	if err = copyDB.QueryRow("PRAGMA integrity_check").Scan(&integrity); err != nil {
		return nil, err
	}
	if err = copyDB.QueryRow("SELECT count(*) FROM pragma_foreign_key_check").Scan(&invalid); err != nil {
		return nil, err
	}
	if invalid != 0 || integrity != "ok" {
		return nil, errors.New("백업 검증 실패")
	}
	complete = true
	return object{"backup": path, "integrity": integrity}, nil
}

// 기존 프로젝트의 정의나 외부 계약을 임의로 공통화하거나 삭제하지 않는다.
func migrateGlossary(tx *sql.Tx) error {
	var local, exceptions int
	if err := tx.QueryRow("SELECT (SELECT count(project_id) FROM glossary), (SELECT count(*) FROM project_code_exception)").Scan(&local, &exceptions); err != nil {
		return err
	}
	if local != 0 || exceptions != 0 {
		return fmt.Errorf("이관 보류: 프로젝트 전용 용어 %d건, 외부 코드 예외 %d건. 백업 후 해당 프로젝트로 분리하세요", local, exceptions)
	}
	_, err := tx.Exec(`DROP VIEW correction_scope_conflict;
 CREATE VIEW correction_scope_conflict AS
 SELECT c.id FROM correction c
 LEFT JOIN revision v ON v.id=c.revision_id
 LEFT JOIN adr a ON a.id=v.adr_id
 LEFT JOIN review r ON r.id=c.review_id
 WHERE a.project_id<>c.project_id OR r.project_id<>c.project_id;
 DROP TABLE project_code_exception;
 DROP INDEX glossary_local;
 DROP INDEX glossary_shared;
 ALTER TABLE glossary DROP COLUMN project_id;
 CREATE UNIQUE INDEX glossary_shared ON glossary(meaning_scope,english_name);
 PRAGMA user_version=3;`)
	if err != nil {
		return err
	}
	var violations int
	if err = tx.QueryRow("SELECT count(*) FROM pragma_foreign_key_check").Scan(&violations); err != nil {
		return err
	}
	if violations != 0 {
		return fmt.Errorf("사전 이관 중 외래 키 위반 %d건", violations)
	}
	return nil
}

// relation의 CHECK를 확장한다. 기존 판본의 관계를 먼저 복원한 다음 추가·변경 방지 규칙을 복구한다.
func migrateRelations(tx *sql.Tx) error {
	schema, err := ddl.ReadFile("adr.sql")
	if err != nil {
		return err
	}
	_, tail, ok := strings.Cut(string(schema), "-- BEGIN relation-v4")
	definition, _, end := strings.Cut(tail, "-- END relation-v4")
	if !ok || !end {
		return errors.New("relation DDL 누락")
	}
	history, err := ddl.ReadFile("history.sql")
	if err != nil {
		return err
	}
	_, tail, ok = strings.Cut(string(history), "-- BEGIN relation-guards")
	guards, _, end := strings.Cut(tail, "-- END relation-guards")
	if !ok || !end {
		return errors.New("관계 보호 규칙 누락")
	}
	_, err = tx.Exec(`CREATE TEMP TABLE old_relation AS SELECT * FROM relation;
DROP VIEW latest_relation;
DROP TRIGGER IF EXISTS preserve_extraction_origin;
DROP TABLE relation;
` + definition + `
INSERT INTO relation SELECT * FROM old_relation;
DROP TABLE old_relation;
` + guards + "PRAGMA user_version=4;")
	if err != nil {
		return err
	}
	var violations int
	if err = tx.QueryRow("SELECT count(*) FROM pragma_foreign_key_check").Scan(&violations); err != nil {
		return err
	}
	if violations != 0 {
		return fmt.Errorf("관계 이관 중 외래 키 위반 %d건", violations)
	}
	return nil
}
