package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

type reviewRequest struct {
	action, project, id, topic, question, reason, file, expect string
	all, common, unresolved                                    bool
	cfg                                                        projectConfig
	areas                                                      map[string]string
	warnings                                                   []string
	turns                                                      []turn
}

type turn struct{ Speaker, Original, SourceKey string }

func reviewCLI(args []string, in io.Reader, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("har review start|list|show|append|defer|resume|reject|adopt [options]")
	}
	r := reviewRequest{action: args[0]}
	f := flag.NewFlagSet("review "+r.action, flag.ContinueOnError)
	path := f.String("db", "", "SQLite 경로")
	f.StringVar(&r.project, "project", "", "프로젝트 ID")
	f.BoolVar(&r.common, "common", false, "공통 Review만 선택")
	switch r.action {
	case "start":
		f.StringVar(&r.topic, "topic", "", "Topic ID")
		f.StringVar(&r.question, "question", "", "결정할 질문")
		f.Func("area", "하위 적용 범위 key=value (반복 가능)", func(v string) error {
			key, value, ok := strings.Cut(v, "=")
			key, value = strings.TrimSpace(key), strings.TrimSpace(value)
			if !ok || key == "" || value == "" || key == "projectId" || key == "common" {
				return errors.New("--area는 key=value 형식의 하위 범위입니다")
			}
			if r.areas == nil {
				r.areas = map[string]string{}
			}
			if _, dup := r.areas[key]; dup {
				return fmt.Errorf("--area %s 중복", key)
			}
			r.areas[key] = value
			return nil
		})
	case "list":
		f.StringVar(&r.topic, "topic", "", "특정 Topic만 조회")
		f.BoolVar(&r.all, "all", false, "유예·완료 포함")
	case "show", "append", "defer", "resume", "reject", "adopt":
		f.StringVar(&r.id, "id", "", "Review ID")
		if r.action == "adopt" || r.action == "reject" || r.action == "defer" {
			f.StringVar(&r.reason, "reason", "", "결정 또는 유예 사유")
		}
		if r.action == "adopt" {
			f.StringVar(&r.file, "file", "", "확정된 Markdown 경로")
			f.StringVar(&r.expect, "expect", "", "검토한 현재 판본 ID")
		}
	default:
		return errors.New("지원하지 않는 Review 명령")
	}
	if err := f.Parse(args[1:]); err != nil {
		return err
	}
	if f.NArg() != 0 {
		return errors.New("옵션 이름을 지정하세요")
	}
	for _, key := range []string{"id", "topic", "question", "file", "reason"} {
		if key == "topic" && r.action == "list" {
			continue
		}
		if v := f.Lookup(key); v != nil && strings.TrimSpace(v.Value.String()) == "" {
			return fmt.Errorf("--%s 필요", key)
		}
	}
	if r.action == "append" {
		dec := json.NewDecoder(in)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&r.turns); err != nil {
			return err
		}
		if len(r.turns) == 0 || dec.Decode(new(any)) != io.EOF {
			return errors.New("발화 JSON 배열 하나가 필요합니다")
		}
	}
	var err error
	if r.common {
		if r.project != "" || len(r.areas) > 0 {
			return errors.New("--common에는 --project와 --area를 함께 사용할 수 없습니다")
		}
	} else if r.cfg, err = loadProject(r.project); err != nil {
		return err
	} else {
		r.project = r.cfg.ID
	}
	p, err := storePath(*path)
	if err != nil {
		return err
	}
	db, err := openStore(p, false, r.action != "list" && r.action != "show")
	if err != nil {
		return err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := r.execute(tx)
	if err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(result)
}

func (r reviewRequest) owner() any {
	if r.common {
		return nil
	}
	return r.project
}

const reviewFields = `json_object('id',v.id,'topicId',v.topic_id,'scope',json(v.scope),'question',v.question,
 'status',v.review_status_code,'outcome',v.review_outcome_code,'deferralReason',v.deferral_reason,
 'outcomeReason',v.outcome_reason,'baseRevisionId',v.base_revision_id,'resultRevisionId',v.result_revision_id)`

func (r reviewRequest) execute(tx *sql.Tx) (object, error) {
	if r.action == "list" {
		var data string
		err := tx.QueryRow(`SELECT json_group_array(`+reviewFields+` ORDER BY v.rowid) FROM review v WHERE v.project_id IS ? AND (?='' OR v.topic_id=?) AND (? OR v.review_status_code='PENDING')`, r.owner(), r.topic, r.topic, r.all).Scan(&data)
		return object{"reviews": json.RawMessage(data)}, err
	}
	var status, scope string
	if r.action != "start" {
		err := tx.QueryRow("SELECT topic_id,review_status_code,coalesce(json(scope),'') FROM review WHERE id=? AND project_id IS ?", r.id, r.owner()).Scan(&r.topic, &status, &scope)
		if err != nil {
			return nil, fmt.Errorf("범위 내 Review 조회 실패 %w", err)
		}
		var stored map[string]any
		if json.Unmarshal([]byte(scope), &stored) == nil {
			for k, v := range stored {
				if text, ok := v.(string); ok && k != "projectId" {
					if r.areas == nil {
						r.areas = map[string]string{}
					}
					r.areas[k] = text
				}
			}
		}
		if r.action != "show" && scope != r.scope() {
			return nil, ambiguous
		}
		if r.action != "show" && ((r.action == "resume" && status != "DEFERRED") || (r.action != "resume" && status != "PENDING")) {
			return nil, fmt.Errorf("%s 상태에서 %s 불가", status, r.action)
		}
	}
	var err error
	switch r.action {
	case "start":
		err = r.start(tx)
	case "append":
		err = r.appendTurns(tx)
	case "defer":
		_, err = tx.Exec("UPDATE review SET review_status_code='DEFERRED',deferral_reason=? WHERE id=?", r.reason, r.id)
	case "resume":
		_, err = tx.Exec("UPDATE review SET review_status_code='PENDING' WHERE id=?", r.id)
	case "reject":
		_, err = tx.Exec("UPDATE review SET review_status_code='COMPLETED',review_outcome_code='REJECT',outcome_reason=? WHERE id=?", r.reason, r.id)
	case "adopt":
		err = r.adopt(tx)
	}
	if err != nil {
		return nil, err
	}
	var raw string
	if err = tx.QueryRow("SELECT "+reviewFields+" FROM review v WHERE id=?", r.id).Scan(&raw); err != nil {
		return nil, err
	}
	var result object
	if err = json.Unmarshal([]byte(raw), &result); err != nil {
		return nil, err
	}
	if r.unresolved {
		result["needsReview"] = true
	}
	if len(r.warnings) > 0 {
		result["warnings"] = r.warnings
	}
	if r.action == "show" || r.action == "resume" {
		var turns string
		err = tx.QueryRow(`SELECT json_group_array(json_object('seq',seq,'speaker',speaker,'original',original,'sourceKey',source_key) ORDER BY seq) FROM utterance WHERE review_id=?`, r.id).Scan(&turns)
		if err != nil {
			return nil, err
		}
		result["utterances"] = json.RawMessage(turns)
		var gitChecks string
		err = tx.QueryRow(`SELECT json_group_array(json(e.data) ORDER BY e.rowid) FROM review_evidence re JOIN evidence e ON e.id=re.evidence_id WHERE re.review_id=? AND e.kind='check' AND json_extract(e.data,'$.source')='git'`, r.id).Scan(&gitChecks)
		if err != nil {
			return nil, err
		}
		result["gitChecks"] = json.RawMessage(gitChecks)
		var records string
		err = tx.QueryRow(`SELECT json_group_array(json_object('id',e.id,'kind',e.kind,'recordedAt',e.recorded_at,'alternativeId',re.alternative_id,'data',json(e.data)) ORDER BY e.rowid) FROM review_evidence re JOIN evidence e ON e.id=re.evidence_id WHERE re.review_id=? AND e.kind IN ('incident','experiment')`, r.id).Scan(&records)
		if err != nil {
			return nil, err
		}
		result["evidence"] = json.RawMessage(records)
		var alternatives string
		err = tx.QueryRow(`SELECT json_group_array(json_object('id',a.id,'name',a.name,'design',a.design_description,'common',json(iif(a.project_id IS NULL,'true','false')),'role',ra.role,'context',ra.context,'retentionReason',ra.retention_reason) ORDER BY ra.rowid) FROM review_alternative ra JOIN alternative a ON a.id=ra.alternative_id WHERE ra.review_id=?`, r.id).Scan(&alternatives)
		if err != nil {
			return nil, err
		}
		result["alternatives"] = json.RawMessage(alternatives)
		cur, e := r.current(tx)
		if errors.Is(e, ambiguous) || scope != r.scope() {
			result["needsReview"] = true
		} else if e != nil {
			return nil, e
		} else {
			result["currentRevisionId"] = cur.revision
			result["latestRevisionId"] = cur.head
			result["currentAdrId"] = cur.adr
			result["changed"] = result["baseRevisionId"] != cur.revision
		}
		var base *string
		if err = tx.QueryRow("SELECT (SELECT adr_id FROM revision WHERE id=?)", result["baseRevisionId"]).Scan(&base); err != nil {
			return nil, err
		}
		result["baseAdrId"] = base
	}
	return result, nil
}

var ambiguous = errors.New("현재 판본이 불명확하거나 세부 범위·참조를 별도 검토해야 합니다")

type anchor struct {
	adr      string
	revision any
	head     string
}

// 초기 CLI는 단일 소유 범위만 처리한다. 다른 Topic으로 대체됐거나 참조가 있으면 자동 귀속하지 않는다.
func (r reviewRequest) current(tx *sql.Tx) (anchor, error) {
	var a anchor
	var count int
	err := tx.QueryRow(`SELECT count(*) FROM project_adr_reference p JOIN adr a ON a.id=p.source_adr_id WHERE p.project_id=? AND a.topic_id=?`, r.owner(), r.topic).Scan(&count)
	if err != nil {
		return a, err
	}
	if count > 0 {
		return a, ambiguous
	}
	var scope string
	err = tx.QueryRow(`SELECT count(*),coalesce(min(a.id),''),coalesce(min(r.id),''),coalesce(min(r.scope),'') FROM adr a LEFT JOIN latest_revision r ON r.adr_id=a.id WHERE a.project_id IS ? AND a.topic_id=?`, r.owner(), r.topic).Scan(&count, &a.adr, &a.head, &scope)
	if err != nil || count == 0 {
		return a, err
	}
	var fields object
	if count != 1 || json.Unmarshal([]byte(scope), &fields) != nil || len(fields) != 1 {
		return a, ambiguous
	}
	at := time.Now().UTC().Format(utcFormat)
	state, _, err := resolve(tx, a.adr, r.topic, at)
	if err != nil {
		return a, err
	}
	if state == "retired" {
		return anchor{}, nil
	}
	if state != "current" && state != "not_selected" {
		return a, ambiguous
	}
	var active string
	err = tx.QueryRow(selected+"SELECT id FROM selected WHERE adr_id=:id", sql.Named("at", at), sql.Named("id", a.adr)).Scan(&active)
	if err == sql.ErrNoRows && state == "not_selected" {
		return a, nil
	}
	if err != nil {
		return a, err
	}
	if state != "current" {
		return a, ambiguous
	}
	a.revision = active
	return a, nil
}

func (r *reviewRequest) start(tx *sql.Tx) error {
	a, err := r.current(tx)
	if errors.Is(err, ambiguous) {
		r.unresolved = true
		a = anchor{}
	} else if err != nil {
		return err
	}
	err = tx.QueryRow("SELECT id FROM review WHERE project_id IS ? AND topic_id=? AND question=? AND review_status_code<>'COMPLETED' AND json(scope)=json(?)", r.owner(), r.topic, r.question, r.scope()).Scan(&r.id)
	if err == nil {
		return nil
	}
	if err != sql.ErrNoRows {
		return err
	}
	r.id, err = newID()
	if err != nil {
		return err
	}
	if !r.common {
		cfg := r.cfg
		if cfg.ID != r.project {
			cfg = projectConfig{ID: r.project}
		}
		if r.warnings, err = registerProject(tx, cfg); err != nil {
			return err
		}
	}
	if _, err = tx.Exec("INSERT OR IGNORE INTO topic(id,question) VALUES(?,?)", r.topic, r.question); err != nil {
		return err
	}
	_, err = tx.Exec(`INSERT INTO review(id,topic_id,project_id,question,review_status_code,scope,base_revision_id) VALUES(?,?,?,?,'PENDING',?,?)`, r.id, r.topic, r.owner(), r.question, r.scope(), a.revision)
	return err
}

func (r reviewRequest) scope() string {
	if r.common {
		return `{"common":true}`
	}
	fields := object{"projectId": r.project}
	for k, v := range r.areas {
		fields[k] = v
	}
	b, _ := json.Marshal(fields)
	return string(b)
}

func (r reviewRequest) appendTurns(tx *sql.Tx) error {
	var seq int
	if err := tx.QueryRow("SELECT coalesce(max(seq),0) FROM utterance WHERE review_id=?", r.id).Scan(&seq); err != nil {
		return err
	}
	for _, v := range r.turns {
		if strings.TrimSpace(v.Original) == "" || strings.TrimSpace(v.SourceKey) == "" || (v.Speaker != "user" && v.Speaker != "assistant") {
			return errors.New("발화의 speaker, original, sourceKey를 확인하세요")
		}
		var speaker, original string
		err := tx.QueryRow("SELECT speaker,original FROM utterance WHERE review_id=? AND source_key=?", r.id, v.SourceKey).Scan(&speaker, &original)
		if err == nil {
			if speaker != v.Speaker || original != v.Original {
				return errors.New("같은 sourceKey의 원문이 다릅니다")
			}
			continue
		}
		if err != sql.ErrNoRows {
			return err
		}
		id, err := newID()
		if err != nil {
			return err
		}
		seq++
		if _, err = tx.Exec("INSERT INTO utterance(id,review_id,seq,speaker,original,source_key) VALUES(?,?,?,?,?,?)", id, r.id, seq, v.Speaker, v.Original, v.SourceKey); err != nil {
			return err
		}
	}
	return nil
}

func (r reviewRequest) adopt(tx *sql.Tx) error {
	raw, err := os.ReadFile(r.file)
	if err != nil {
		return err
	}
	d, err := parse(r.file, raw, r.project)
	if err != nil {
		return err
	}
	if link, ok := d.Fields["reviewId"]; ok && link.Value != r.id {
		return errors.New("Markdown의 reviewId가 다릅니다")
	}
	if _, err = time.Parse(time.DateOnly, d.Recorded); err != nil {
		return errors.New("recordedAt 날짜를 확인하세요")
	}
	if d.Topic != r.topic || d.Scope["projectId"] != r.owner() || d.Effective == "" {
		return errors.New("Topic, 소유 범위, 효력일을 확인하세요")
	}
	var known int
	if err = tx.QueryRow("SELECT count(*) FROM adr WHERE id=?", d.ID).Scan(&known); err != nil {
		return err
	}
	fresh := known == 0 && r.expect == ""
	addresses := false
	for _, e := range d.edges {
		addresses = addresses || e.Kind == "supersedes" || e.Kind == "retires" || e.Kind == "exceptionTo"
	}
	narrow := r.scope() != `{"projectId":"`+r.project+`"}` && !r.common
	a, err := r.current(tx)
	if fresh && (narrow || errors.Is(err, ambiguous) && addresses) {
		a, err = anchor{}, nil
	}
	if err != nil {
		return err
	}
	if a.adr != "" && a.head != a.revision {
		return errors.New("발효 대기 중인 판본을 먼저 확인하세요")
	}
	if (a.adr != "" && (d.ID != a.adr || a.revision != r.expect)) || (a.adr == "" && r.expect != "") {
		return errors.New("동일 ADR의 현재 판본과 비교 후 --expect를 확인하세요")
	}
	zone, err := projectZone(tx, r.project)
	if err != nil {
		return err
	}
	b := batch{project: r.project, only: d.ID, expected: r.expect, reason: r.reason, zone: zone}
	result, err := b.write(tx, map[string][]document{d.ID: {d}})
	if err != nil {
		return err
	}
	if result["revisionsAdded"] != 1 {
		return errors.New("변경 없는 원문입니다")
	}
	_, err = tx.Exec(`UPDATE review SET review_status_code='COMPLETED',review_outcome_code='ADOPT',outcome_reason=?,result_revision_id=(SELECT id FROM latest_revision WHERE adr_id=?) WHERE id=?`, r.reason, d.ID, r.id)
	return err
}
