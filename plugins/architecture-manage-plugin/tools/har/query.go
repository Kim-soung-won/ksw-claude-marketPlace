package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

type object = map[string]any

func summary(db *sql.Tx, at, project string) (object, error) {
	sqlFile, err := ddl.ReadFile("effective_candidates.sql")
	if err != nil {
		return nil, err
	}
	query := strings.TrimSuffix(strings.TrimSpace(string(sqlFile)), ";")
	var docs, edges, count int
	err = db.QueryRow("SELECT (SELECT count(*) FROM adr WHERE project_id=:project_id OR project_id IS NULL),(SELECT count(*) FROM latest_relation e JOIN adr a ON a.id=e.source_adr_id WHERE a.project_id=:project_id OR a.project_id IS NULL),count(*) FROM ("+query+")", sql.Named("project_id", project), sql.Named("as_of", at)).Scan(&docs, &edges, &count)
	if err != nil {
		return nil, err
	}
	rows, err := db.Query("SELECT topic_id,count(*) FROM adr WHERE project_id=? OR project_id IS NULL GROUP BY topic_id HAVING count(*)>1", project)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	shared := object{}
	for rows.Next() {
		var k string
		var n int
		if err = rows.Scan(&k, &n); err != nil {
			return nil, err
		}
		shared[k] = n
	}
	return object{"documents": docs, "relations": edges, "asOf": at, "candidates": count, "sharedTopics": shared}, rows.Err()
}

// 효력일이 미래인 판본은 이전 판본으로 거슬러 올라간다. 효력 미확정은 선택을 보류한다.
const selected = `WITH RECURSIVE chain(id,prior,depth) AS (
 SELECT id,previous_id,0 FROM latest_revision
 UNION ALL SELECT r.id,r.previous_id,c.depth+1 FROM chain c JOIN revision r ON r.id=c.prior
), ranked AS (
 SELECT r.*,row_number() OVER(PARTITION BY r.adr_id ORDER BY c.depth) AS pos
 FROM revision r JOIN chain c ON r.id=c.id
 WHERE r.effective_start_utc<=:at OR r.effective_start_utc IS NULL
), selected AS (SELECT * FROM ranked WHERE pos=1) `

func resolve(db *sql.Tx, id, topic, at string) (string, []string, error) {
	rows, err := db.Query(selected+`SELECT a.id,a.topic_id,r.effective_start_utc,r.scope,e.kind,e.target_adr_id,json_type(e.details,'$.scope') IS NOT NULL
 FROM adr a JOIN selected r ON r.adr_id=a.id
 LEFT JOIN relation e ON e.source_revision_id=r.id AND e.kind IN ('supersedes','retires','exceptionTo')
 WHERE a.project_id IS (SELECT project_id FROM adr WHERE id=:id)`, sql.Named("at", at), sql.Named("id", id))
	if err != nil {
		return "", nil, err
	}
	defer rows.Close()
	next := map[string][]string{}
	uncertain := map[string]bool{}
	withdrawn := map[string]bool{}
	retired := map[string]bool{}
	seeds := map[string]bool{}
	for rows.Next() {
		var aid, subject, scope string
		var start, kind, target sql.NullString
		var partial sql.NullBool
		if err = rows.Scan(&aid, &subject, &start, &scope, &kind, &target, &partial); err != nil {
			return "", nil, err
		}
		if subject == topic {
			seeds[aid] = true
		}
		if !start.Valid || narrowed(scope) {
			uncertain[aid] = true
		}
		if partial.Bool && kind.String != "exceptionTo" {
			uncertain[target.String] = true
			continue
		}
		switch kind.String {
		case "supersedes":
			next[target.String] = append(next[target.String], aid)
		case "retires":
			withdrawn[aid] = true
			if start.Valid {
				retired[target.String] = true
			} else {
				uncertain[target.String] = true
			}
		case "exceptionTo":
			uncertain[aid] = true
			uncertain[target.String] = true
		}
	}
	if err = rows.Err(); err != nil {
		return "", nil, err
	}
	winner := ""
	path := []string{}
	idRetired := false
	for seed := range seeds {
		if uncertain[seed] {
			return "needs_review", []string{}, nil
		}
		if withdrawn[seed] {
			continue
		}
		seen := map[string]bool{}
		cur := seed
		ended := false
		for {
			if seen[cur] || uncertain[cur] || withdrawn[cur] || len(next[cur]) > 1 || retired[cur] && len(next[cur]) > 0 {
				return "needs_review", []string{}, nil
			}
			seen[cur] = true
			if seed == id {
				path = append(path, cur)
			}
			if retired[cur] {
				ended = true
				break
			}
			if len(next[cur]) == 0 {
				break
			}
			cur = next[cur][0]
		}
		if ended {
			if seed == id {
				idRetired = true
			}
			continue
		}
		if winner != "" && winner != cur {
			return "needs_review", []string{}, nil
		}
		winner = cur
	}
	if idRetired {
		return "retired", path, nil
	}
	if len(path) > 1 {
		return "superseded", path, nil
	}
	if winner == id {
		return "current", []string{}, nil
	}
	return "not_selected", []string{}, nil
}

func lookup(db *sql.Tx, id, at, project string, central bool) (object, []byte, error) {
	var topic, scope, decision, rid string
	var start *string
	var raw []byte
	err := db.QueryRow(selected+`SELECT a.topic_id,r.scope,r.decision_statement,r.effective_start_utc,r.raw,r.id
 FROM adr a JOIN latest_revision h ON h.adr_id=a.id LEFT JOIN selected s ON s.adr_id=a.id
 JOIN revision r ON r.id=coalesce(s.id,h.id) WHERE a.id=:id AND (a.project_id=:project OR a.project_id IS NULL)`, sql.Named("at", at), sql.Named("id", id), sql.Named("project", project)).Scan(&topic, &scope, &decision, &start, &raw, &rid)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", id, err)
	}
	state, path, err := resolve(db, id, topic, at)
	if err != nil {
		return nil, nil, err
	}
	var replacement object
	if len(path) > 1 {
		last := path[len(path)-1]
		var statement string
		err = db.QueryRow(selected+"SELECT decision_statement FROM selected WHERE adr_id=:id", sql.Named("at", at), sql.Named("id", last)).Scan(&statement)
		if err != nil {
			return nil, nil, err
		}
		replacement = object{"id": last, "decision": statement}
	}
	related, err := relationList(db, selected+`SELECT e.kind,e.target_adr_id,e.relation_reason,a.topic_id,s.decision_statement,e.details,origin.decision_statement
 FROM relation e
 LEFT JOIN revision origin ON e.kind='extractedFrom' AND origin.adr_id=e.target_adr_id AND origin.id=(e.details->>'$.originRevisionId')
 LEFT JOIN adr a ON a.id=e.target_adr_id LEFT JOIN selected s ON s.adr_id=e.target_adr_id
 WHERE e.source_revision_id=:rid ORDER BY 1,2`, at, sql.Named("rid", rid))
	if err != nil {
		return nil, nil, err
	}
	referencedBy, err := relationList(db, selected+`SELECT e.kind,a.id,e.relation_reason,a.topic_id,s.decision_statement,e.details,NULL
 FROM relation e JOIN selected s ON s.id=e.source_revision_id JOIN adr a ON a.id=s.adr_id
 WHERE e.target_adr_id=:id AND (a.project_id=:project OR a.project_id IS NULL) ORDER BY 1,2`, at, sql.Named("id", id), sql.Named("project", project))
	if err != nil {
		return nil, nil, err
	}
	result := object{"id": id, "topic": topic, "scope": json.RawMessage(scope), "decision": decision, "effectiveFromUTC": start, "asOf": at, "selection": state, "supersededBy": replacement, "replacementPath": path, "related": related, "referencedBy": referencedBy}
	if central {
		result["revisionId"] = rid
		var reviews, evidence string
		err = db.QueryRow(`SELECT json_group_array(json_object('id',id,'question',question,'status',review_status_code,'outcome',review_outcome_code,'scope',json(scope)) ORDER BY rowid)
 FROM review WHERE topic_id=? AND (project_id=? OR project_id IS NULL)`, topic, project).Scan(&reviews)
		if err != nil {
			return nil, nil, err
		}
		err = db.QueryRow(`SELECT json_group_array(json_object('id',e.id,'kind',e.kind,'recordedAt',e.recorded_at,
 'summary',CASE e.kind WHEN 'experiment' THEN json_object('metric',json_extract(e.data,'$.metric'),'result',json_extract(e.data,'$.result'),'measuredAt',json_extract(e.data,'$.measuredAt'))
 WHEN 'incident' THEN json_object('symptom',json_extract(e.data,'$.symptom'),'applied',json_extract(e.data,'$.applied'),'resolved',json_extract(e.data,'$.resolved'))
 ELSE json(e.data) END) ORDER BY e.rowid) FROM revision_evidence x JOIN evidence e ON e.id=x.evidence_id WHERE x.revision_id=?`, rid).Scan(&evidence)
		if err != nil {
			return nil, nil, err
		}
		result["reviews"], result["evidence"] = json.RawMessage(reviews), json.RawMessage(evidence)
	}
	return result, raw, nil
}

func relationList(db *sql.Tx, query, at string, args ...any) ([]object, error) {
	rows, err := db.Query(query, append([]any{sql.Named("at", at)}, args...)...)
	if err != nil {
		return nil, err
	}
	type row struct {
		kind, id             string
		reason               *string
		topic, about, origin sql.NullString
		details              string
	}
	var found []row
	for rows.Next() {
		var r row
		if err = rows.Scan(&r.kind, &r.id, &r.reason, &r.topic, &r.about, &r.details, &r.origin); err != nil {
			rows.Close()
			return nil, err
		}
		found = append(found, r)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return nil, err
	}
	list := []object{}
	for _, r := range found {
		item := object{"kind": r.kind, "id": r.id, "reason": r.reason}
		if r.kind == "extractedFrom" {
			item["details"] = json.RawMessage(r.details)
			if r.origin.Valid {
				// 분리 근거에 현재 판본의 결정이나 효력을 섞지 않는다.
				item["originDecision"] = r.origin.String
				list = append(list, item)
				continue
			}
		}
		if r.about.Valid {
			item["decision"] = r.about.String
		}
		if r.topic.Valid {
			state, _, err := resolve(db, r.id, r.topic.String, at)
			if err != nil {
				return nil, err
			}
			item["selection"] = state
		}
		list = append(list, item)
	}
	return list, nil
}

func history(db *sql.Tx, project, id, version string) (object, []byte, error) {
	rows, err := db.Query(`WITH RECURSIVE chain(id,prior,depth) AS (
 SELECT r.id,r.previous_id,0 FROM latest_revision r JOIN adr a ON a.id=r.adr_id
 WHERE a.id=? AND (a.project_id=? OR a.project_id IS NULL)
 UNION ALL SELECT r.id,r.previous_id,c.depth+1 FROM revision r JOIN chain c ON c.prior=r.id)
 SELECT r.id,r.previous_id,r.recorded_at,r.effective_start_utc,r.decision_statement,r.change_summary,r.raw,
 (SELECT json_group_array(json_object('kind',e.kind,'id',e.target_adr_id,'reason',e.relation_reason,
 'discoveredAt',e.discovered_at,'details',json(e.details))) FROM relation e WHERE e.source_revision_id=r.id)
 FROM chain c JOIN revision r ON r.id=c.id ORDER BY c.depth`, id, project)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var list []object
	for rows.Next() {
		var rid, recorded, decision, edges string
		var prev, start, reason *string
		var raw []byte
		if err = rows.Scan(&rid, &prev, &recorded, &start, &decision, &reason, &raw, &edges); err != nil {
			return nil, nil, err
		}
		item := object{"revisionId": rid, "previousId": prev, "recordedAt": recorded, "effectiveFromUTC": start, "decision": decision, "changeSummary": reason, "related": json.RawMessage(edges)}
		if version == rid {
			return item, raw, nil
		}
		list = append(list, item)
	}
	if err = rows.Err(); err != nil {
		return nil, nil, err
	}
	if len(list) == 0 || version != "" {
		return nil, nil, fmt.Errorf("%s 판본을 찾을 수 없습니다", id)
	}
	return object{"id": id, "head": list[0]["revisionId"], "revisions": list}, nil, nil
}
