package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

func readFlag(raw []byte) (bool, error) { return readBool(raw, "alwaysRead") }

func readBool(raw []byte, key string) (bool, error) {
	parts := bytes.SplitN(bytes.ReplaceAll(raw, []byte("\r\n"), []byte("\n")), []byte("---\n"), 3)
	if len(parts) != 3 || len(parts[0]) != 0 {
		return false, nil
	}
	var fields map[string]yaml.Node
	if err := yaml.Unmarshal(parts[1], &fields); err != nil {
		return false, err
	}
	v, ok := fields[key]
	if !ok {
		return false, nil
	}
	if v.ShortTag() != "!!bool" {
		return false, fmt.Errorf("%s에는 true 또는 false를 사용하세요", key)
	}
	var enabled bool
	err := v.Decode(&enabled)
	return enabled, err
}

type contextEntry struct {
	id, revision, topic, decision, origin   string
	scope                                   object
	enabled, uncertain, withdrawal, retired bool
	next                                    []string
}

// 프로젝트 소유, 공통 채택 및 분기 고정 판본을 먼저 한정한다.
// alwaysRead가 없는 후속 결정도 이전 결정을 대체할 수 있으므로 선별은 마지막에 한다.
func contextSummary(tx *sql.Tx, project, at string) (object, error) {
	sqlFile, err := ddl.ReadFile("effective_candidates.sql")
	if err != nil {
		return nil, err
	}
	sqlText := strings.TrimSuffix(strings.TrimSpace(string(sqlFile)), ";")
	rows, err := tx.Query(`WITH eligible AS (
 `+sqlText+`
 UNION ALL SELECT a.id,r.id,r.scope,r.decision_statement,'unknown'
 FROM latest_revision r JOIN adr a ON a.id=r.adr_id
 WHERE r.effective_start_utc IS NULL AND (a.project_id=:project_id OR
 (a.project_id IS NULL AND adr_flag(r.raw,'policy')=1) OR
 (a.project_id IS NULL AND EXISTS(SELECT 1 FROM project_adr_reference p WHERE
 p.project_id=:project_id AND p.mode='FOLLOW' AND p.source_adr_id=a.id AND p.starts_at<=:as_of)))
 )
 SELECT a.id,r.id,a.topic_id,r.decision_statement,e.origin,r.scope,r.raw
 FROM eligible e JOIN revision r ON e.id=r.id JOIN adr a ON a.id=r.adr_id
 ORDER BY a.id,r.id`, sql.Named("project_id", project), sql.Named("as_of", at))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	entries := map[string]*contextEntry{}
	var ordered []*contextEntry
	for rows.Next() {
		c := new(contextEntry)
		var data []byte
		var scope string
		if err = rows.Scan(&c.id, &c.revision, &c.topic, &c.decision, &c.origin, &scope, &data); err != nil {
			return nil, err
		}
		if err = json.Unmarshal([]byte(scope), &c.scope); err != nil {
			return nil, err
		}
		c.enabled, err = readFlag(data)
		c.enabled = c.enabled || c.origin == "policy"
		c.uncertain = err != nil || len(c.scope) != 1 || c.origin == "unknown"
		if prev := entries[c.id]; prev != nil {
			prev.uncertain = true
			prev.enabled = prev.enabled || c.enabled
			continue
		}
		ordered = append(ordered, c)
		entries[c.id] = c
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	for _, c := range ordered {
		links, e := tx.Query("SELECT kind,target_adr_id,json_type(details,'$.scope') IS NOT NULL FROM relation WHERE source_revision_id=? AND kind IN ('supersedes','retires','exceptionTo')", c.revision)
		if e != nil {
			return nil, e
		}
		for links.Next() {
			var kind, target string
			var partial bool
			if err = links.Scan(&kind, &target, &partial); err != nil {
				links.Close()
				return nil, err
			}
			t := entries[target]
			if partial && kind != "exceptionTo" {
				if t != nil {
					t.uncertain = true
				}
				continue
			}
			switch kind {
			case "supersedes":
				if t != nil {
					t.next = append(t.next, c.id)
				}
			case "retires":
				c.withdrawal = true
				if t != nil && t.origin != "common" && t.origin != "policy" {
					if c.uncertain {
						t.uncertain = true
					} else {
						t.retired = true
					}
				}
			case "exceptionTo":
				c.uncertain = true
				if t != nil {
					t.uncertain = true
				}
			}
		}
		if err = links.Err(); err != nil {
			return nil, err
		}
	}
	// 순환, 중복 후속 결정, 세부 범위나 효력 미확정은 자동 적용하지 않는다.
	winners := map[string]string{}
	conflicts := map[string]bool{}
	for _, c := range ordered {
		if c.withdrawal {
			continue
		}
		seen := map[string]bool{}
		cur := c
		for {
			if cur.uncertain || cur.withdrawal || seen[cur.id] || len(cur.next) > 1 || cur.retired && len(cur.next) > 0 {
				conflicts[c.topic] = true
				break
			}
			seen[cur.id] = true
			if cur.retired {
				break
			}
			if len(cur.next) == 0 {
				if prev := winners[c.topic]; prev != "" && prev != cur.id {
					conflicts[c.topic] = true
				}
				winners[c.topic] = cur.id
				break
			}
			cur = entries[cur.next[0]]
		}
	}
	decisions, issues := []object{}, []object{}
	for _, c := range ordered {
		if c.withdrawal || c.retired && !conflicts[c.topic] {
			continue
		}
		if c.uncertain || conflicts[c.topic] {
			issues = append(issues, object{"id": c.id, "topicId": c.topic, "revisionId": c.revision})
			continue
		}
		if c.enabled && winners[c.topic] == c.id {
			decisions = append(decisions, object{"id": c.id, "revisionId": c.revision, "decision": c.decision, "scope": c.scope, "origin": c.origin})
		}
	}
	var started sql.NullString
	if err = tx.QueryRow("SELECT started_on FROM project WHERE id=?", project).Scan(&started); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	result := object{"projectId": project, "asOf": at, "decisions": decisions, "needsReview": issues}
	if started.Valid {
		result["startedOn"] = started.String
	}
	return result, nil
}
