package main

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type batch struct {
	check                                         bool
	project, dir, archive, only, expected, reason string
	zone                                          *time.Location
	cfg                                           projectConfig
}

var archiveName = regexp.MustCompile(`^(.+)-r([1-9][0-9]*)\.md$`)
var legacyDate = regexp.MustCompile(`Accepted · 기록일 (\d{4}-\d{2}-\d{2})`)

func (b batch) read() (map[string][]document, error) {
	files, err := os.ReadDir(b.dir)
	if err != nil {
		return nil, err
	}
	var problems []error
	docs := map[string][]document{}
	for _, file := range files {
		name := file.Name()
		if !strings.HasSuffix(name, ".md") || file.IsDir() || strings.EqualFold(name, "README.md") {
			continue
		}
		if b.only != "" && name != b.only+".md" && !strings.HasPrefix(name, b.only+"-") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(b.dir, name))
		if err != nil {
			return nil, err
		}
		d, err := parse(name, raw, b.project)
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", name, err))
			continue
		}
		if b.only != "" && d.ID != b.only {
			continue
		}
		if _, ok := docs[d.ID]; ok {
			problems = append(problems, fmt.Errorf("%s 중복 ID: %s", name, d.ID))
			continue
		}
		docs[d.ID] = []document{d}
	}
	if len(problems) > 0 {
		return nil, errors.Join(problems...)
	}
	if len(docs) == 0 {
		return nil, fmt.Errorf("%s에 대상 문서가 없습니다", b.dir)
	}
	if b.archive == "" {
		return docs, nil
	}
	manifest, err := os.ReadFile(filepath.Join(b.archive, "SHA256SUMS"))
	if err != nil {
		return nil, err
	}
	archives := map[string]map[int]document{}
	for _, line := range strings.Split(strings.TrimSpace(string(manifest)), "\n") {
		pair := strings.Fields(line)
		if len(pair) != 2 || filepath.Base(pair[1]) != pair[1] {
			return nil, errors.New("SHA256SUMS 형식 오류")
		}
		name := pair[1]
		m := archiveName.FindStringSubmatch(name)
		if m == nil || len(docs[m[1]]) != 1 {
			return nil, fmt.Errorf("현행 문서와 연결할 수 없는 보관본: %s", name)
		}
		base := docs[m[1]][0]
		n, err := strconv.Atoi(m[2])
		if err != nil {
			return nil, err
		}
		raw, err := os.ReadFile(filepath.Join(b.archive, name))
		if err != nil {
			return nil, err
		}
		if fmt.Sprintf("%x", sha256.Sum256(raw)) != pair[0] {
			return nil, fmt.Errorf("보관본 체크섬 불일치: %s", name)
		}
		var d document
		if bytes.HasPrefix(raw, []byte("---")) {
			d, err = parse(name, raw, b.project)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
		} else {
			// 과거 본문형 결정은 원문에서 명시된 기록일과 결정 절만 사용한다.
			text := strings.ReplaceAll(string(raw), "\r\n", "\n")
			date := legacyDate.FindStringSubmatch(text)
			_, body, ok := strings.Cut(text, "\n## 결정\n")
			if !ok || date == nil || !strings.HasPrefix(text, "# "+base.ID+" · ") {
				return nil, fmt.Errorf("본문형 보관본을 해석할 수 없습니다: %s", name)
			}
			statement, _, _ := strings.Cut(body, "\n## ")
			d = document{ID: base.ID, Topic: base.Topic, Scope: base.Scope, Recorded: date[1], Decision: strings.TrimSpace(statement), raw: raw}
		}
		if d.ID != base.ID || d.Topic != base.Topic || d.Scope["projectId"] != base.Scope["projectId"] {
			return nil, fmt.Errorf("보관본 귀속 불일치: %s", name)
		}
		if archives[d.ID] == nil {
			archives[d.ID] = map[int]document{}
		}
		if _, ok := archives[d.ID][n]; ok {
			return nil, fmt.Errorf("보관 순서 중복: %s", name)
		}
		archives[d.ID][n] = d
	}
	for id, versions := range archives {
		var seq []document
		for i := 1; i <= len(versions); i++ {
			d, ok := versions[i]
			if !ok {
				return nil, fmt.Errorf("%s r%d 누락", id, i)
			}
			seq = append(seq, d)
		}
		docs[id] = append(seq, docs[id]...)
	}
	return docs, nil
}

func (b batch) apply(db *sql.DB) (object, error) {
	docs, err := b.read()
	if err != nil {
		return nil, err
	}
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	result, err := b.write(tx, docs)
	if err != nil {
		return nil, err
	}
	if b.check {
		var invalid int
		if err = tx.QueryRow("SELECT count(*) FROM pragma_foreign_key_check").Scan(&invalid); err != nil {
			return nil, err
		}
		if invalid != 0 {
			return nil, fmt.Errorf("외래 키 오류 %d건", invalid)
		}
		return object{"check": true, "wouldImport": result}, tx.Rollback()
	}
	return result, tx.Commit()
}

func (b batch) write(tx *sql.Tx, docs map[string][]document) (object, error) {
	var err error
	if _, err = tx.Exec("PRAGMA defer_foreign_keys=ON"); err != nil {
		return nil, err
	}
	var warnings []string
	if b.project != "" {
		cfg := b.cfg
		if cfg.ID != b.project {
			cfg = projectConfig{ID: b.project}
		}
		if warnings, err = registerProject(tx, cfg); err != nil {
			return nil, err
		}
		if b.zone, err = projectZone(tx, b.project); err != nil {
			return nil, err
		}
	}
	var ids []string
	for id := range docs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	added, unchanged, revisions := 0, 0, 0
	for _, id := range ids {
		seq := docs[id]
		d := seq[len(seq)-1]
		var topic, head string
		var owner any
		var raw []byte
		err = tx.QueryRow(`SELECT a.topic_id,a.project_id,r.id,r.raw FROM adr a JOIN latest_revision r ON r.adr_id=a.id WHERE a.id=?`, id).Scan(&topic, &owner, &head, &raw)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			if b.expected != "" {
				return nil, fmt.Errorf("%s 기준 판본이 없습니다", id)
			}
			if _, err = tx.Exec("INSERT OR IGNORE INTO topic(id,question) VALUES(?,?)", d.Topic, d.Topic); err != nil {
				return nil, err
			}
			if _, err = tx.Exec("INSERT INTO adr VALUES(?,?,?)", id, d.Topic, d.Scope["projectId"]); err != nil {
				return nil, err
			}
			added++
		case err != nil:
			return nil, err
		case topic != d.Topic || owner != d.Scope["projectId"]:
			return nil, fmt.Errorf("%s의 소유 프로젝트 또는 Topic이 다릅니다", id)
		default:
			if len(seq) > 1 {
				// 최초 이관에서 빠진 과거 원문을 최신 판본 뒤에 붙이지 않는다.
				rows, err := tx.Query(`WITH RECURSIVE chain(id,depth) AS (
     SELECT id,1 FROM revision WHERE adr_id=? AND previous_id IS NULL
     UNION ALL SELECT r.id,c.depth+1 FROM chain c JOIN revision r ON r.previous_id=c.id)
     SELECT r.raw FROM chain c JOIN revision r ON r.id=c.id ORDER BY depth`, id)
				if err != nil {
					return nil, err
				}
				n := 0
				for rows.Next() {
					var data []byte
					if err = rows.Scan(&data); err != nil {
						rows.Close()
						return nil, err
					}
					if n < len(seq)-1 && !bytes.Equal(data, seq[n].raw) {
						rows.Close()
						return nil, fmt.Errorf("%s 과거 판본 불일치", id)
					}
					n++
				}
				rows.Close()
				if err = rows.Err(); err != nil {
					return nil, err
				}
				if n < len(seq) {
					return nil, fmt.Errorf("%s 기존 이력이 불완전합니다", id)
				}
			}
			if sameDecisionSource(raw, d.raw) {
				unchanged++
				continue
			}
			if b.expected != head || b.only != id || strings.TrimSpace(b.reason) == "" {
				return nil, fmt.Errorf("%s 원문 차이. 현행 판본 %s을 확인하고 결정이 변경된 경우에만 --expect 및 --reason으로 기록하세요", id, head)
			}
		}
		for i, version := range seq {
			var prev *string
			if head != "" {
				prev = &head
			}
			reason := b.reason
			if i < len(seq)-1 {
				reason = fmt.Sprintf("보관본 r%d", i+1)
			}
			head, err = insert(tx, version, b.zone, prev, reason)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", id, err)
			}
			revisions++
		}
	}
	var bad string
	err = tx.QueryRow(`SELECT e.target_adr_id FROM relation e JOIN revision r ON r.id=e.source_revision_id
 JOIN adr a ON a.id=r.adr_id LEFT JOIN adr t ON t.id=e.target_adr_id
 WHERE (a.project_id=? OR a.project_id IS NULL) AND (t.id IS NULL OR (a.project_id IS NOT NULL AND t.project_id IS NOT NULL AND t.project_id<>a.project_id
 AND NOT EXISTS (SELECT 1 FROM project_adr_reference p WHERE p.project_id=a.project_id AND p.source_adr_id=t.id AND p.mode='PIN'))) LIMIT 1`, b.project).Scan(&bad)
	if err == nil {
		return nil, fmt.Errorf("대상 누락 또는 프로젝트가 다른 관계: %s", bad)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	result := object{"projectId": b.project, "added": added, "unchanged": unchanged, "revisionsAdded": revisions}
	if len(warnings) > 0 {
		result["warnings"] = warnings
	}
	return result, nil
}
