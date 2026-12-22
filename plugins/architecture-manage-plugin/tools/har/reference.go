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

func referenceCLI(args []string, out io.Writer) error {
	if len(args) == 0 || (args[0] != "follow" && args[0] != "fork" && args[0] != "list") {
		return errors.New("har reference follow ADR_ID [--at T] | fork --parent PROJECT --at T | list")
	}
	action := args[0]
	f := flag.NewFlagSet("reference "+action, flag.ContinueOnError)
	path := f.String("db", "", "SQLite 경로")
	pid := f.String("project", "", "프로젝트 ID")
	at := f.String("at", time.Now().UTC().Format(utcFormat), "적용 시작 시각 (YYYY-MM-DDTHH:MM:SSZ)")
	parent := f.String("parent", "", "분기 원본 프로젝트 ID")
	var rest []string
	for i := 1; i < len(args); i++ {
		if strings.HasPrefix(args[i], "-") {
			if err := f.Parse(args[i:]); err != nil {
				return err
			}
			rest = append(rest, f.Args()...)
			break
		}
		rest = append(rest, args[i])
	}
	if _, err := time.Parse(utcFormat, *at); err != nil || len(*at) != 20 {
		return errors.New("--at은 YYYY-MM-DDTHH:MM:SSZ 형식이어야 합니다")
	}
	if (action == "follow") != (len(rest) == 1) || action != "follow" && len(rest) != 0 {
		return errors.New("follow에만 공통 ADR ID 하나를 지정합니다")
	}
	if (action == "fork") != (*parent != "") {
		return errors.New("--parent는 fork에만 사용합니다")
	}
	cfg, err := loadProject(*pid)
	if err != nil {
		return err
	}
	p, err := storePath(*path)
	if err != nil {
		return err
	}
	db, err := openStore(p, false, action != "list")
	if err != nil {
		return err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var result object
	switch action {
	case "follow":
		result, err = follow(tx, cfg, rest[0], *at)
	case "fork":
		result, err = fork(tx, cfg, *parent, *at)
	default:
		result, err = references(tx, cfg.ID)
	}
	if err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	return enc.Encode(result)
}

func follow(tx *sql.Tx, cfg projectConfig, adr, at string) (object, error) {
	warnings, err := registerProject(tx, cfg)
	if err != nil {
		return nil, err
	}
	var owner sql.NullString
	if err = tx.QueryRow("SELECT project_id FROM adr WHERE id=?", adr).Scan(&owner); err != nil {
		return nil, fmt.Errorf("%s: %w", adr, err)
	}
	if owner.Valid {
		return nil, fmt.Errorf("%s는 공통 ADR이 아닙니다", adr)
	}
	if _, err = tx.Exec("INSERT INTO project_adr_reference(project_id,source_adr_id,mode,starts_at) VALUES(?,?,'FOLLOW',?)", cfg.ID, adr, at); err != nil {
		return nil, fmt.Errorf("채택 등록 실패: %w", err)
	}
	result := object{"projectId": cfg.ID, "follow": adr, "startsAt": at}
	if len(warnings) > 0 {
		result["warnings"] = warnings
	}
	return result, nil
}

func fork(tx *sql.Tx, cfg projectConfig, parent, at string) (object, error) {
	if parent == cfg.ID {
		return nil, errors.New("자기 자신에서 분기할 수 없습니다")
	}
	warnings, err := registerProject(tx, cfg)
	if err != nil {
		return nil, err
	}
	var exists int
	if err = tx.QueryRow("SELECT count(*) FROM project WHERE id=?", parent).Scan(&exists); err != nil || exists == 0 {
		return nil, fmt.Errorf("원본 프로젝트 %s의 기록이 없습니다", parent)
	}
	var stored, since sql.NullString
	if err = tx.QueryRow("SELECT parent_id,forked_at FROM project WHERE id=?", cfg.ID).Scan(&stored, &since); err != nil {
		return nil, err
	}
	if stored.Valid {
		if stored.String != parent || since.String != at {
			return nil, fmt.Errorf("이미 %s에서 %s에 분기한 프로젝트입니다", stored.String, since.String)
		}
	} else if _, err = tx.Exec("UPDATE project SET parent_id=?,forked_at=? WHERE id=?", parent, at, cfg.ID); err != nil {
		return nil, err
	}
	rows, err := tx.Query("SELECT adr_id,rid FROM fork_policy WHERE child=? ORDER BY adr_id", cfg.ID)
	if err != nil {
		return nil, err
	}
	type pin struct{ adr, revision string }
	var pins []pin
	for rows.Next() {
		var p pin
		if err = rows.Scan(&p.adr, &p.revision); err != nil {
			rows.Close()
			return nil, err
		}
		pins = append(pins, p)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return nil, err
	}
	pinned := []object{}
	for _, p := range pins {
		var n int
		if err = tx.QueryRow("SELECT count(*) FROM project_adr_reference WHERE project_id=? AND source_adr_id=? AND mode='PIN'", cfg.ID, p.adr).Scan(&n); err != nil {
			return nil, err
		}
		if n == 0 {
			if _, err = tx.Exec("INSERT INTO project_adr_reference(project_id,source_adr_id,source_revision_id,mode,starts_at) VALUES(?,?,?,'PIN',?)", cfg.ID, p.adr, p.revision, at); err != nil {
				return nil, fmt.Errorf("%s 고정 실패: %w", p.adr, err)
			}
		}
		pinned = append(pinned, object{"adrId": p.adr, "revisionId": p.revision})
	}
	result := object{"projectId": cfg.ID, "parent": parent, "forkedAt": at, "pinned": pinned}
	if len(warnings) > 0 {
		result["warnings"] = warnings
	}
	return result, nil
}

func references(tx *sql.Tx, project string) (object, error) {
	var data string
	err := tx.QueryRow(`SELECT json_group_array(json_object('adrId',source_adr_id,'mode',mode,'revisionId',source_revision_id,'startsAt',starts_at) ORDER BY starts_at,source_adr_id) FROM project_adr_reference WHERE project_id=?`, project).Scan(&data)
	if err != nil {
		return nil, err
	}
	var parent, since sql.NullString
	if err = tx.QueryRow("SELECT parent_id,forked_at FROM project WHERE id=?", project).Scan(&parent, &since); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	result := object{"projectId": project, "references": json.RawMessage(data)}
	if parent.Valid {
		result["parent"], result["forkedAt"] = parent.String, since.String
	}
	return result, nil
}
