package main

import (
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
)

type mergeTable struct {
	name  string
	key   []string
	remap []string
}

var mergeBefore = []mergeTable{
	{name: "topic", key: []string{"id"}},
	{name: "adr", key: []string{"id"}},
	{name: "alternative", key: []string{"id"}},
	{name: "word", key: []string{"id"}},
	{name: "logical_domain", key: []string{"id"}},
	{name: "glossary", key: []string{"id"}},
	{name: "term_component", key: []string{"term_id", "position"}},
	{name: "naming_form", key: []string{"id"}},
	{name: "code_meaning", key: []string{"id"}},
	{name: "project_code_exception", key: []string{"project_id", "code_meaning_id", "boundary"}},
	{name: "alternative_relation", key: []string{"alternative_id", "kind", "target_id"}},
	{name: "evidence", key: []string{"id"}},
}

var mergeAfter = []mergeTable{
	{name: "project_adr_reference", key: []string{"project_id", "source_adr_id", "mode", "starts_at"}, remap: []string{"source_revision_id"}},
}

var mergeChildren = []mergeTable{
	{name: "utterance", key: []string{"id"}},
	{name: "review_alternative", key: []string{"review_id", "alternative_id"}},
	{name: "review_evidence", key: []string{"review_id", "evidence_id"}},
}

var mergeLast = []mergeTable{
	{name: "revision_evidence", key: []string{"revision_id", "evidence_id"}, remap: []string{"revision_id"}},
	{name: "correction", key: []string{"id"}, remap: []string{"revision_id"}},
}

type merger struct {
	tx        *sql.Tx
	inserted  map[string]int
	conflicts []object
	warnings  []string
	revisions map[string]string
}

func mergeCLI(args []string, out io.Writer) error {
	f := flag.NewFlagSet("merge", flag.ContinueOnError)
	path := f.String("db", "", "병합받을 SQLite 경로")
	from := f.String("from", "", "다른 기기에서 가져온 SQLite 백업")
	check := f.Bool("check", false, "저장하지 않고 병합 결과만 확인")
	if err := f.Parse(args); err != nil {
		return err
	}
	if *from == "" || f.NArg() > 0 {
		return errors.New("har merge --from BACKUP.sqlite [--check]")
	}
	source, err := openStore(*from, false, false)
	if err != nil {
		return fmt.Errorf("가져올 DB: %w", err)
	}
	source.Close()
	p, err := storePath(*path)
	if err != nil {
		return err
	}
	if p == *from {
		return errors.New("같은 DB는 병합할 수 없습니다")
	}
	db, err := openStore(p, true, true)
	if err != nil {
		return err
	}
	defer db.Close()
	if _, err = db.Exec("ATTACH DATABASE ? AS incoming", *from); err != nil {
		return err
	}
	defer db.Exec("DETACH DATABASE incoming")
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec("PRAGMA defer_foreign_keys=ON"); err != nil {
		return err
	}
	m := &merger{tx: tx, inserted: map[string]int{}, revisions: map[string]string{}}
	if err = m.run(); err != nil {
		return err
	}
	result := object{"from": *from, "inserted": m.inserted, "conflicts": m.conflicts, "saved": false}
	if len(m.warnings) > 0 {
		result["warnings"] = m.warnings
	}
	if m.conflicts == nil {
		result["conflicts"] = []object{}
	}
	if len(m.conflicts) == 0 && !*check {
		if err = tx.Commit(); err != nil {
			return fmt.Errorf("병합 저장 실패: %w", err)
		}
		result["saved"] = true
	}
	if err = emit(out, result, nil); err != nil {
		return err
	}
	if len(m.conflicts) > 0 {
		return fmt.Errorf("충돌 %d건: 아무것도 병합하지 않았습니다. 충돌한 기록을 한쪽 기기에서 정리한 뒤 다시 실행하세요", len(m.conflicts))
	}
	return nil
}

func (m *merger) run() error {
	if err := m.projects(); err != nil {
		return err
	}
	for _, t := range mergeBefore {
		if err := m.table(t, nil); err != nil {
			return err
		}
	}
	if err := m.revisionChain(); err != nil {
		return err
	}
	for _, t := range mergeAfter {
		if err := m.table(t, nil); err != nil {
			return err
		}
	}
	if err := m.reviews(); err != nil {
		return err
	}
	for _, t := range mergeLast {
		if err := m.table(t, nil); err != nil {
			return err
		}
	}
	return nil
}

func (m *merger) conflict(table string, key any, reason string) {
	m.conflicts = append(m.conflicts, object{"table": table, "key": key, "reason": reason})
}

func (m *merger) columns(table string) ([]string, error) {
	rows, err := m.tx.Query("SELECT name FROM pragma_table_xinfo(?) WHERE hidden=0 ORDER BY cid", table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cols []string
	for rows.Next() {
		var c string
		if err = rows.Scan(&c); err != nil {
			return nil, err
		}
		cols = append(cols, c)
	}
	return cols, rows.Err()
}

func (m *merger) load(table string, where string, args ...any) ([]string, [][]any, error) {
	cols, err := m.columns(table)
	if err != nil {
		return nil, nil, err
	}
	rows, err := m.tx.Query("SELECT "+strings.Join(cols, ",")+" FROM incoming."+table+" "+where+" ORDER BY rowid", args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var all [][]any
	for rows.Next() {
		values := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range values {
			ptrs[i] = &values[i]
		}
		if err = rows.Scan(ptrs...); err != nil {
			return nil, nil, err
		}
		all = append(all, values)
	}
	return cols, all, rows.Err()
}

func (m *merger) local(table string, cols []string, key []string, row []any) ([]any, error) {
	where, args := keyFilter(cols, key, row)
	values := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	for i := range values {
		ptrs[i] = &values[i]
	}
	err := m.tx.QueryRow("SELECT "+strings.Join(cols, ",")+" FROM main."+table+" WHERE "+where, args...).Scan(ptrs...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return values, err
}

func keyFilter(cols, key []string, row []any) (string, []any) {
	var parts []string
	var args []any
	for _, k := range key {
		parts = append(parts, k+" IS ?")
		args = append(args, row[index(cols, k)])
	}
	return strings.Join(parts, " AND "), args
}

func index(cols []string, name string) int {
	for i, c := range cols {
		if c == name {
			return i
		}
	}
	return -1
}

func keyOf(cols, key []string, row []any) object {
	o := object{}
	for _, k := range key {
		o[k] = printable(row[index(cols, k)])
	}
	return o
}

func printable(v any) any {
	if b, ok := v.([]byte); ok {
		return string(b)
	}
	return v
}

func same(a, b any) bool {
	return fmt.Sprint(printable(a)) == fmt.Sprint(printable(b)) && (a == nil) == (b == nil)
}

func (m *merger) remap(cols []string, names []string, row []any) {
	for _, name := range names {
		i := index(cols, name)
		if s, ok := row[i].(string); ok {
			if local, mapped := m.revisions[s]; mapped {
				row[i] = local
			}
		}
	}
}

func (m *merger) insert(table string, cols []string, row []any) error {
	marks := strings.TrimSuffix(strings.Repeat("?,", len(cols)), ",")
	_, err := m.tx.Exec("INSERT INTO main."+table+"("+strings.Join(cols, ",")+") VALUES("+marks+")", row...)
	return err
}

func (m *merger) table(t mergeTable, filter func([]string, []any) bool) error {
	cols, rows, err := m.load(t.name, "")
	if err != nil {
		return err
	}
	for _, row := range rows {
		if filter != nil && !filter(cols, row) {
			continue
		}
		m.remap(cols, t.remap, row)
		existing, err := m.local(t.name, cols, t.key, row)
		if err != nil {
			return err
		}
		if existing != nil {
			for i := range cols {
				if !same(existing[i], row[i]) {
					m.conflict(t.name, keyOf(cols, t.key, row), cols[i]+" 값이 기기마다 다릅니다")
					break
				}
			}
			continue
		}
		if err = m.insert(t.name, cols, row); err != nil {
			m.conflict(t.name, keyOf(cols, t.key, row), err.Error())
			continue
		}
		m.inserted[t.name]++
	}
	return nil
}

func (m *merger) projects() error {
	cols, rows, err := m.load("project", "")
	if err != nil {
		return err
	}
	for _, row := range rows {
		existing, err := m.local("project", cols, []string{"id"}, row)
		if err != nil {
			return err
		}
		id := row[0]
		if existing == nil {
			if err = m.insert("project", cols, row); err != nil {
				m.conflict("project", id, err.Error())
				continue
			}
			m.inserted["project"]++
			continue
		}
		for i, c := range cols {
			switch {
			case same(existing[i], row[i]) || row[i] == nil:
			case existing[i] == nil:
				if _, err = m.tx.Exec("UPDATE main.project SET "+c+"=? WHERE id=?", row[i], id); err != nil {
					m.conflict("project", id, err.Error())
				}
			case c == "last_reviewed_commit" || c == "name":
				m.warnings = append(m.warnings, fmt.Sprintf("프로젝트 %v의 %s는 이 기기 값을 유지했습니다(가져온 값 %v)", id, c, printable(row[i])))
			default:
				m.conflict("project", id, c+" 값이 기기마다 다릅니다")
			}
		}
	}
	return nil
}

func (m *merger) revisionChain() error {
	cols, rows, err := m.load("revision", "")
	if err != nil {
		return err
	}
	pending := rows
	for len(pending) > 0 {
		var next [][]any
		progressed := false
		for _, row := range pending {
			id, prev := row[index(cols, "id")].(string), row[index(cols, "previous_id")]
			if p, ok := prev.(string); ok {
				if _, known := m.revisions[p]; !known {
					next = append(next, row)
					continue
				}
				prev = m.revisions[p]
			}
			progressed = true
			if err = m.revision(cols, row, id, prev); err != nil {
				return err
			}
		}
		if !progressed {
			for _, row := range next {
				m.conflict("revision", row[index(cols, "id")], "앞 판본을 찾을 수 없습니다")
			}
			break
		}
		pending = next
	}
	return nil
}

func (m *merger) revision(cols []string, row []any, id string, prev any) error {
	adr := row[index(cols, "adr_id")]
	var exists int
	if err := m.tx.QueryRow("SELECT count(*) FROM main.revision WHERE id=?", id).Scan(&exists); err != nil {
		return err
	}
	if exists > 0 {
		m.revisions[id] = id
		return nil
	}
	var successor, raw string
	var start sql.NullString
	err := m.tx.QueryRow("SELECT id,raw,effective_start_utc FROM main.revision WHERE adr_id=? AND previous_id IS ?", adr, prev).Scan(&successor, &raw, &start)
	if err == nil {
		var incomingStart sql.NullString
		if err = m.tx.QueryRow("SELECT effective_start_utc FROM incoming.revision WHERE id=?", id).Scan(&incomingStart); err != nil {
			return err
		}
		if raw == fmt.Sprint(printable(row[index(cols, "raw")])) && start == incomingStart {
			m.revisions[id] = successor
			return nil
		}
		m.conflict("revision", object{"adrId": adr, "incoming": id, "local": successor}, "같은 앞 판본 뒤에 기기마다 다른 판본이 있습니다. 두 원문을 비교해 한쪽에서 새 판본으로 정리하세요")
		m.revisions[id] = id
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	ecols, edges, err := m.load("relation", "WHERE source_revision_id=?", id)
	if err != nil {
		return err
	}
	for _, edge := range edges {
		if err = m.insert("relation", ecols, edge); err != nil {
			m.conflict("relation", keyOf(ecols, []string{"source_revision_id", "kind", "target_adr_id"}, edge), err.Error())
		} else {
			m.inserted["relation"]++
		}
	}
	row[index(cols, "previous_id")] = prev
	if err = m.insert("revision", cols, row); err != nil {
		m.conflict("revision", id, err.Error())
	} else {
		m.inserted["revision"]++
	}
	m.revisions[id] = id
	return nil
}

func (m *merger) reviews() error {
	cols, rows, err := m.load("review", "")
	if err != nil {
		return err
	}
	final := map[string][]any{}
	for _, row := range rows {
		m.remap(cols, []string{"base_revision_id", "result_revision_id"}, row)
		id := row[0].(string)
		existing, err := m.local("review", cols, []string{"id"}, row)
		if err != nil {
			return err
		}
		if existing == nil {
			opened := append([]any(nil), row...)
			opened[index(cols, "review_status_code")] = "PENDING"
			for _, c := range []string{"review_outcome_code", "deferral_reason", "result_revision_id", "outcome_reason"} {
				opened[index(cols, c)] = nil
			}
			if err = m.insert("review", cols, opened); err != nil {
				m.conflict("review", id, err.Error())
				continue
			}
			m.inserted["review"]++
			final[id] = row
			continue
		}
		differs := false
		for i := range cols {
			differs = differs || !same(existing[i], row[i])
		}
		if !differs {
			continue
		}
		status := index(cols, "review_status_code")
		if existing[status] != "COMPLETED" && row[status] == "COMPLETED" {
			final[id] = row
			continue
		}
		if existing[status] == "COMPLETED" && row[status] != "COMPLETED" {
			m.warnings = append(m.warnings, fmt.Sprintf("Review %s는 이 기기에서 이미 완료된 상태를 유지했습니다", id))
			continue
		}
		if same(existing[status], row[status]) {
			fillable := true
			merged := append([]any(nil), existing...)
			for i := range cols {
				if same(existing[i], row[i]) {
					continue
				}
				if existing[i] != nil && row[i] != nil {
					fillable = false
					break
				}
				if existing[i] == nil {
					merged[i] = row[i]
				}
			}
			if fillable {
				final[id] = merged
				continue
			}
		}
		m.conflict("review", id, "기기마다 Review 상태나 사유가 다릅니다")
	}
	for _, t := range mergeChildren {
		if err = m.table(t, nil); err != nil {
			return err
		}
	}
	for _, row := range rows {
		id := row[0].(string)
		target, ok := final[id]
		if !ok {
			continue
		}
		var sets []string
		var args []any
		for _, c := range []string{"review_status_code", "review_outcome_code", "deferral_reason", "result_revision_id", "outcome_reason"} {
			sets = append(sets, c+"=?")
			args = append(args, target[index(cols, c)])
		}
		if _, err = m.tx.Exec("UPDATE main.review SET "+strings.Join(sets, ",")+" WHERE id=?", append(args, id)...); err != nil {
			m.conflict("review", id, err.Error())
		}
	}
	return nil
}
