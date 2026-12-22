package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"strings"
	"time"
)

func commonCLI(args []string, out io.Writer) error {
	if len(args) == 0 || args[0] != "list" {
		return errors.New("har common list [--project ID] [--at T]")
	}
	var at string
	result, err := storeCLI("common list", args[1:], false, func(tx *sql.Tx, cfg projectConfig, _ *flag.FlagSet) (object, error) {
		if _, err := time.Parse(utcFormat, at); err != nil || len(at) != 20 {
			return nil, errors.New("--at은 YYYY-MM-DDTHH:MM:SSZ 형식이어야 합니다")
		}
		return commonList(tx, cfg.ID, at)
	}, func(f *flag.FlagSet) {
		f.StringVar(&at, "at", time.Now().UTC().Format(utcFormat), "기준 시각")
	})
	return emit(out, result, err)
}

func commonList(tx *sql.Tx, project, at string) (object, error) {
	sqlFile, err := ddl.ReadFile("effective_candidates.sql")
	if err != nil {
		return nil, err
	}
	candidates := strings.TrimSuffix(strings.TrimSpace(string(sqlFile)), ";")
	rows, err := tx.Query(selected+`, applied AS (SELECT adr_id,origin FROM (`+candidates+`))
 SELECT a.id,a.topic_id,s.id,s.decision_statement,s.raw,
  (SELECT origin FROM applied p WHERE p.adr_id=a.id),
  EXISTS(SELECT 1 FROM project_adr_reference f WHERE f.project_id=:project_id AND f.mode='FOLLOW' AND f.source_adr_id=a.id),
  (SELECT json_group_array(json_object('kind',e.kind,'id',o.id)) FROM latest_relation e JOIN adr o ON o.id=e.source_adr_id
    WHERE e.target_adr_id=a.id AND o.project_id=:project_id AND e.kind IN ('supersedes','retires','exceptionTo'))
 FROM adr a JOIN selected s ON s.adr_id=a.id
 WHERE a.project_id IS NULL ORDER BY a.id`, sql.Named("at", at), sql.Named("as_of", at), sql.Named("project_id", project))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []object{}
	for rows.Next() {
		var id, topic, revision, decision, replaced string
		var raw []byte
		var origin sql.NullString
		var followed bool
		if err = rows.Scan(&id, &topic, &revision, &decision, &raw, &origin, &followed, &replaced); err != nil {
			return nil, err
		}
		policy, _ := readBool(raw, "policy")
		always, _ := readFlag(raw)
		kind := "optional"
		if policy {
			kind = "policy"
		}
		state := "notAdopted"
		switch {
		case origin.Valid:
			state = "applied"
		case followed:
			state = "followedNotEffective"
		}
		list = append(list, object{"id": id, "topicId": topic, "revisionId": revision, "decision": decision, "kind": kind,
			"alwaysRead": always, "followed": followed, "state": state, "projectRelations": json.RawMessage(replaced)})
	}
	return object{"projectId": project, "asOf": at, "common": list}, rows.Err()
}
