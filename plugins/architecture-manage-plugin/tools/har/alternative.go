package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
)

type alternativeLink struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
}

type alternativeInput struct {
	Review      string            `json:"reviewId"`
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Design      string            `json:"design"`
	ProjectOnly bool              `json:"projectOnly"`
	Role        string            `json:"role"`
	Context     string            `json:"context"`
	Retention   string            `json:"retentionReason"`
	Extends     []alternativeLink `json:"extends"`
	RelatedTo   []alternativeLink `json:"relatedTo"`
}

func alternativeCLI(args []string, in io.Reader, out io.Writer) error {
	if len(args) == 0 || (args[0] != "add" && args[0] != "history") {
		return errors.New("har alternative add < JSON | history --name NAME|--id ID")
	}
	if args[0] == "add" {
		var input alternativeInput
		if err := decodeOne(in, &input); err != nil {
			return err
		}
		result, err := storeCLI("alternative add", args[1:], true, func(tx *sql.Tx, cfg projectConfig, _ *flag.FlagSet) (object, error) {
			return input.save(tx, cfg.ID)
		}, nil)
		return emit(out, result, err)
	}
	var name, id string
	result, err := storeCLI("alternative history", args[1:], false, func(tx *sql.Tx, cfg projectConfig, _ *flag.FlagSet) (object, error) {
		if (name == "") == (id == "") {
			return nil, errors.New("--name 또는 --id 중 하나를 지정하세요")
		}
		return alternativeHistory(tx, cfg.ID, name, id)
	}, func(f *flag.FlagSet) {
		f.StringVar(&name, "name", "", "대안 이름(대소문자 무시)")
		f.StringVar(&id, "id", "", "대안 ID")
	})
	return emit(out, result, err)
}

func (a alternativeInput) save(tx *sql.Tx, project string) (object, error) {
	if a.Role != "subject" && a.Role != "comparison" {
		return nil, errors.New("role은 subject 또는 comparison입니다")
	}
	if strings.TrimSpace(a.Context) == "" || strings.TrimSpace(a.Retention) == "" {
		return nil, errors.New("context와 retentionReason이 필요합니다")
	}
	var status string
	var owner sql.NullString
	if err := tx.QueryRow("SELECT review_status_code,project_id FROM review WHERE id=? AND (project_id=? OR project_id IS NULL)", a.Review, project).Scan(&status, &owner); err != nil {
		return nil, fmt.Errorf("프로젝트의 Review %s를 찾을 수 없습니다", a.Review)
	}
	if status == "COMPLETED" {
		return nil, errors.New("완료한 Review에는 대안을 연결하지 않습니다")
	}
	id := a.ID
	created := false
	if id == "" {
		if strings.TrimSpace(a.Name) == "" || strings.TrimSpace(a.Design) == "" {
			return nil, errors.New("새 대안에는 name과 design이 필요합니다. 기존 대안은 id로 연결합니다")
		}
		var err error
		if id, err = newID(); err != nil {
			return nil, err
		}
		var scope any
		if a.ProjectOnly {
			if !owner.Valid {
				return nil, errors.New("공통 Review의 대안은 프로젝트 전용으로 만들 수 없습니다")
			}
			scope = owner.String
		}
		if _, err = tx.Exec("INSERT INTO alternative(id,project_id,name,design_description) VALUES(?,?,?,?)", id, scope, strings.TrimSpace(a.Name), strings.TrimSpace(a.Design)); err != nil {
			return nil, err
		}
		created = true
	} else if a.Name != "" || a.Design != "" || a.ProjectOnly {
		return nil, errors.New("기존 대안에는 id만 지정합니다")
	}
	if _, err := tx.Exec("INSERT INTO review_alternative(review_id,alternative_id,role,context,retention_reason) VALUES(?,?,?,?,?)", a.Review, id, a.Role, a.Context, a.Retention); err != nil {
		return nil, fmt.Errorf("Review 연결 실패: %w", err)
	}
	for _, group := range []struct {
		kind  string
		links []alternativeLink
	}{{"extends", a.Extends}, {"relatedTo", a.RelatedTo}} {
		for _, link := range group.links {
			if strings.TrimSpace(link.Reason) == "" {
				return nil, fmt.Errorf("%s 관계에는 reason이 필요합니다", group.kind)
			}
			source, target := id, link.ID
			if group.kind == "relatedTo" && target < source {
				source, target = target, source
			}
			if _, err := tx.Exec("INSERT OR IGNORE INTO alternative_relation(alternative_id,kind,target_id,reason) VALUES(?,?,?,?)", source, group.kind, target, link.Reason); err != nil {
				return nil, fmt.Errorf("%s %s 관계 실패: %w", group.kind, link.ID, err)
			}
		}
	}
	return object{"id": id, "created": created, "reviewId": a.Review, "role": a.Role}, nil
}

func alternativeHistory(tx *sql.Tx, project, name, id string) (object, error) {
	rows, err := tx.Query(`SELECT id,project_id,name,design_description FROM alternative
 WHERE (?<>'' AND id=?) OR (?<>'' AND name=? COLLATE NOCASE) ORDER BY id`, id, id, name, name)
	if err != nil {
		return nil, err
	}
	type found struct {
		id, name, design string
		owner            sql.NullString
	}
	var list []found
	for rows.Next() {
		var f found
		if err = rows.Scan(&f.id, &f.owner, &f.name, &f.design); err != nil {
			rows.Close()
			return nil, err
		}
		if f.owner.Valid && f.owner.String != project {
			continue
		}
		list = append(list, f)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return nil, err
	}
	items := []object{}
	for _, f := range list {
		var reviews, relations string
		err = tx.QueryRow(`SELECT json_group_array(json_object('reviewId',review_id,'projectId',project_id,'topicId',topic_id,'role',role,
 'status',review_status_code,'outcome',proposal_outcome,'adoptedRevisionId',adopted_revision_id,'context',context,'retentionReason',retention_reason)
 ORDER BY review_id) FROM alternative_history WHERE alternative_id=?`, f.id).Scan(&reviews)
		if err != nil {
			return nil, err
		}
		err = tx.QueryRow(`SELECT json_group_array(json_object('kind',kind,'id',target_id,'reason',reason)) FROM alternative_relations WHERE alternative_id=?`, f.id).Scan(&relations)
		if err != nil {
			return nil, err
		}
		item := object{"id": f.id, "name": f.name, "design": f.design, "common": !f.owner.Valid, "reviews": json.RawMessage(reviews), "relations": json.RawMessage(relations)}
		items = append(items, item)
	}
	return object{"alternatives": items}, nil
}
