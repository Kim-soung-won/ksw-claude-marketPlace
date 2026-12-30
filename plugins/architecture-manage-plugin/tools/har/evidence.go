package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"
)

var evidenceFields = map[string][]string{
	"experiment": {"measuredAt", "environment", "conditions", "metric", "unit", "result"},
	"incident":   {"symptom", "requested", "applied", "resolved"},
}

type evidenceInput struct {
	Kind        string         `json:"kind"`
	Review      string         `json:"reviewId"`
	Revision    string         `json:"revisionId"`
	Alternative string         `json:"alternativeId"`
	Data        map[string]any `json:"data"`
}

func decodeOne(in io.Reader, v any) error {
	dec := json.NewDecoder(in)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if dec.Decode(new(any)) != io.EOF {
		return errors.New("JSON 하나만 입력하세요")
	}
	return nil
}

func storeCLI(name string, args []string, write bool, body func(*sql.Tx, projectConfig, *flag.FlagSet) (object, error), setup func(*flag.FlagSet)) (object, error) {
	f := flag.NewFlagSet(name, flag.ContinueOnError)
	path := f.String("db", "", "SQLite 경로")
	pid := f.String("project", "", "프로젝트 ID")
	if setup != nil {
		setup(f)
	}
	if err := f.Parse(args); err != nil {
		return nil, err
	}
	cfg, err := loadProject(*pid)
	if err != nil {
		return nil, err
	}
	return withStore(*path, write, func(tx *sql.Tx) (object, error) {
		if !write {
			return body(tx, cfg, f)
		}
		warnings, err := registerProject(tx, cfg)
		if err != nil {
			return nil, err
		}
		result, err := body(tx, cfg, f)
		if err != nil {
			return nil, err
		}
		if len(warnings) > 0 {
			result["warnings"] = warnings
		}
		return result, nil
	})
}

func commonStoreCLI(name string, args []string, write bool, body func(*sql.Tx) (object, error)) (object, error) {
	f := flag.NewFlagSet(name, flag.ContinueOnError)
	path := f.String("db", "", "SQLite 경로")
	f.String("project", "", "공통 사전 명령에서는 사용하지 않음")
	if err := f.Parse(args); err != nil {
		return nil, err
	}
	return withStore(*path, write, body)
}

func withStore(path string, write bool, body func(*sql.Tx) (object, error)) (object, error) {
	p, err := storePath(path)
	if err != nil {
		return nil, err
	}
	db, err := openStore(p, false, write)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	result, err := body(tx)
	if err != nil || !write {
		return result, err
	}
	return result, tx.Commit()
}

func emit(out io.Writer, result object, err error) error {
	if err != nil {
		return err
	}
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	return enc.Encode(result)
}

func evidenceCLI(args []string, in io.Reader, out io.Writer) error {
	if len(args) == 0 || args[0] != "add" {
		return errors.New("har evidence add < JSON")
	}
	var input evidenceInput
	if err := decodeOne(in, &input); err != nil {
		return err
	}
	result, err := storeCLI("evidence add", args[1:], true, func(tx *sql.Tx, cfg projectConfig, _ *flag.FlagSet) (object, error) {
		return input.save(tx, cfg.ID)
	}, nil)
	return emit(out, result, err)
}

func (e evidenceInput) save(tx *sql.Tx, project string) (object, error) {
	required, ok := evidenceFields[e.Kind]
	if !ok {
		return nil, errors.New("kind는 experiment 또는 incident입니다")
	}
	var missing []string
	for _, key := range required {
		if v, ok := e.Data[key].(string); !ok || strings.TrimSpace(v) == "" {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("data에 %s 문자열이 필요합니다. 모르는 값은 미확인으로 적으세요", strings.Join(missing, ", "))
	}
	if e.Review == "" && e.Revision == "" {
		return nil, errors.New("reviewId 또는 revisionId가 필요합니다")
	}
	if e.Alternative != "" && e.Review == "" {
		return nil, errors.New("alternativeId는 reviewId와 함께 지정합니다")
	}
	if e.Review != "" {
		var n int
		if err := tx.QueryRow("SELECT count(*) FROM review WHERE id=? AND (project_id=? OR project_id IS NULL)", e.Review, project).Scan(&n); err != nil || n == 0 {
			return nil, fmt.Errorf("프로젝트의 Review %s를 찾을 수 없습니다", e.Review)
		}
	}
	if e.Revision != "" {
		var n int
		if err := tx.QueryRow("SELECT count(*) FROM revision r JOIN adr a ON a.id=r.adr_id WHERE r.id=? AND (a.project_id=? OR a.project_id IS NULL)", e.Revision, project).Scan(&n); err != nil || n == 0 {
			return nil, fmt.Errorf("프로젝트의 판본 %s를 찾을 수 없습니다", e.Revision)
		}
	}
	id, err := newID()
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(e.Data)
	if err != nil {
		return nil, err
	}
	if _, err = tx.Exec("INSERT INTO evidence(id,kind,recorded_at,data) VALUES(?,?,?,?)", id, e.Kind, time.Now().UTC().Format(utcFormat), string(data)); err != nil {
		return nil, err
	}
	if e.Review != "" {
		if _, err = tx.Exec("INSERT INTO review_evidence(review_id,evidence_id,alternative_id) VALUES(?,?,?)", e.Review, id, nullable(e.Alternative)); err != nil {
			return nil, fmt.Errorf("Review 연결 실패: %w", err)
		}
	}
	if e.Revision != "" {
		if _, err = tx.Exec("INSERT INTO revision_evidence(revision_id,evidence_id) VALUES(?,?)", e.Revision, id); err != nil {
			return nil, err
		}
	}
	return object{"id": id, "kind": e.Kind}, nil
}
