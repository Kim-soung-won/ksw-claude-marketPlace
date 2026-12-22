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

type wordInput struct {
	Spelling     string `json:"spelling"`
	Meaning      string `json:"meaning"`
	Abbreviation string `json:"abbreviation"`
	Usage        string `json:"abbreviationUsage"`
}

type formInput struct {
	Kind     string `json:"kind"`
	Spelling string `json:"spelling"`
	Usage    string `json:"usage"`
}

type termInput struct {
	English     string      `json:"englishName"`
	Scope       string      `json:"meaningScope"`
	Definition  string      `json:"definition"`
	ProjectOnly bool        `json:"projectOnly"`
	Words       []wordInput `json:"words"`
	Domain      string      `json:"domain"`
	Forms       []formInput `json:"forms"`
}

type domainInput struct {
	Name       string `json:"name"`
	Constraint string `json:"constraint"`
	CodeGroup  string `json:"codeGroupTermId"`
}

type codeInput struct {
	Group      string `json:"groupTermId"`
	Meaning    string `json:"meaning"`
	Definition string `json:"definition"`
	Code       string `json:"code"`
	Exception  *struct {
		Boundary string `json:"boundary"`
		External string `json:"externalCode"`
		Reason   string `json:"reason"`
	} `json:"projectException"`
}

func termCLI(args []string, in io.Reader, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("har term add|domain|code < JSON | find QUERY")
	}
	action := args[0]
	if action == "find" {
		if len(args) < 2 || strings.HasPrefix(args[1], "-") {
			return errors.New("har term find QUERY [--project ID]")
		}
		query := args[1]
		result, err := storeCLI("term find", args[2:], false, func(tx *sql.Tx, cfg projectConfig, _ *flag.FlagSet) (object, error) {
			return findTerms(tx, cfg.ID, query)
		}, nil)
		return emit(out, result, err)
	}
	var save func(*sql.Tx, string) (object, error)
	switch action {
	case "add":
		var input termInput
		if err := decodeOne(in, &input); err != nil {
			return err
		}
		save = input.save
	case "domain":
		var input domainInput
		if err := decodeOne(in, &input); err != nil {
			return err
		}
		save = input.save
	case "code":
		var input codeInput
		if err := decodeOne(in, &input); err != nil {
			return err
		}
		save = input.save
	default:
		return errors.New("지원하지 않는 term 명령")
	}
	result, err := storeCLI("term "+action, args[1:], true, func(tx *sql.Tx, cfg projectConfig, _ *flag.FlagSet) (object, error) {
		return save(tx, cfg.ID)
	}, nil)
	return emit(out, result, err)
}

func (t termInput) save(tx *sql.Tx, project string) (object, error) {
	english, scope := strings.Join(strings.Fields(t.English), " "), strings.TrimSpace(t.Scope)
	if english == "" || scope == "" || strings.TrimSpace(t.Definition) == "" {
		return nil, errors.New("englishName, meaningScope, definition이 필요합니다")
	}
	var owner any
	if t.ProjectOnly {
		owner = project
	}
	var existing, definition string
	err := tx.QueryRow(`SELECT id,definition_ko FROM glossary WHERE meaning_scope=? AND english_name=? AND (project_id IS NULL OR project_id=?)
 ORDER BY project_id IS NULL DESC LIMIT 1`, scope, english, project).Scan(&existing, &definition)
	if err == nil {
		return object{"conflict": true, "existingId": existing, "existingDefinition": definition}, fmt.Errorf("같은 의미 범위의 %s 정의가 이미 있습니다(%s). 기존 정의를 보존하고 차이를 개발자와 검토하세요", english, existing)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	given := map[string]string{}
	abbreviations := map[string]wordInput{}
	for _, w := range t.Words {
		key := strings.ToLower(strings.TrimSpace(w.Spelling))
		given[key] = strings.TrimSpace(w.Meaning)
		if w.Abbreviation != "" {
			if strings.TrimSpace(w.Usage) == "" {
				return nil, fmt.Errorf("%s 약어에는 abbreviationUsage(통용 범위)가 필요합니다", w.Spelling)
			}
			abbreviations[key] = w
		}
	}
	id, err := newID()
	if err != nil {
		return nil, err
	}
	var domain any
	if t.Domain != "" {
		var did string
		if err = tx.QueryRow("SELECT id FROM logical_domain WHERE name=?", t.Domain).Scan(&did); err != nil {
			return nil, fmt.Errorf("논리 도메인 %s가 없습니다. term domain으로 먼저 등록하세요", t.Domain)
		}
		domain = did
	}
	if _, err = tx.Exec("INSERT INTO glossary(id,project_id,meaning_scope,english_name,definition_ko,logical_domain_id) VALUES(?,?,?,?,?,?)", id, owner, scope, english, strings.TrimSpace(t.Definition), domain); err != nil {
		return nil, err
	}
	created := []string{}
	for i, spelling := range strings.Fields(english) {
		var wid string
		err = tx.QueryRow("SELECT id FROM word WHERE spelling=?", spelling).Scan(&wid)
		if errors.Is(err, sql.ErrNoRows) {
			meaning := given[strings.ToLower(spelling)]
			if meaning == "" {
				return nil, fmt.Errorf("새 단어 %s의 뜻을 words에 지정하세요", spelling)
			}
			if wid, err = newID(); err != nil {
				return nil, err
			}
			if _, err = tx.Exec("INSERT INTO word(id,spelling,meaning_ko) VALUES(?,?,?)", wid, spelling, meaning); err != nil {
				return nil, err
			}
			created = append(created, spelling)
		} else if err != nil {
			return nil, err
		}
		if _, err = tx.Exec("INSERT INTO term_component(term_id,position,word_id) VALUES(?,?,?)", id, i+1, wid); err != nil {
			return nil, err
		}
		if a, ok := abbreviations[strings.ToLower(spelling)]; ok {
			fid, err := newID()
			if err != nil {
				return nil, err
			}
			if _, err = tx.Exec("INSERT OR IGNORE INTO naming_form(id,word_id,form_kind,spelling,usage_scope) VALUES(?,?,'abbreviation',?,?)", fid, wid, a.Abbreviation, a.Usage); err != nil {
				return nil, err
			}
		}
	}
	var invalid int
	if err = tx.QueryRow("SELECT count(*) FROM invalid_components WHERE id=?", id).Scan(&invalid); err != nil {
		return nil, err
	}
	if invalid > 0 {
		return nil, errors.New("구성 단어와 영문 이름이 일치하지 않습니다")
	}
	for _, f := range t.Forms {
		fid, err := newID()
		if err != nil {
			return nil, err
		}
		if _, err = tx.Exec("INSERT INTO naming_form(id,term_id,form_kind,spelling,usage_scope) VALUES(?,?,?,?,?)", fid, id, f.Kind, f.Spelling, f.Usage); err != nil {
			return nil, fmt.Errorf("표기 %s 저장 실패: %w", f.Spelling, err)
		}
	}
	return object{"id": id, "common": owner == nil, "newWords": created}, nil
}

func (d domainInput) save(tx *sql.Tx, _ string) (object, error) {
	id, err := newID()
	if err != nil {
		return nil, err
	}
	if _, err = tx.Exec("INSERT INTO logical_domain(id,name,constraint_ko,code_group_id) VALUES(?,?,?,?)", id, strings.TrimSpace(d.Name), d.Constraint, nullable(d.CodeGroup)); err != nil {
		return nil, fmt.Errorf("논리 도메인 저장 실패: %w", err)
	}
	return object{"id": id}, nil
}

func (c codeInput) save(tx *sql.Tx, project string) (object, error) {
	var id string
	err := tx.QueryRow("SELECT id FROM code_meaning WHERE group_term_id=? AND meaning_name=?", c.Group, c.Meaning).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		if id, err = newID(); err != nil {
			return nil, err
		}
		if _, err = tx.Exec("INSERT INTO code_meaning(id,group_term_id,meaning_name,definition_ko,recommended_code) VALUES(?,?,?,?,?)", id, c.Group, c.Meaning, c.Definition, c.Code); err != nil {
			return nil, fmt.Errorf("코드 의미 저장 실패: %w", err)
		}
	} else if err != nil {
		return nil, err
	}
	result := object{"id": id}
	if c.Exception != nil {
		if _, err = tx.Exec("INSERT INTO project_code_exception(project_id,code_meaning_id,boundary,external_code,exception_reason) VALUES(?,?,?,?,?)", project, id, c.Exception.Boundary, c.Exception.External, c.Exception.Reason); err != nil {
			return nil, fmt.Errorf("프로젝트 예외 저장 실패: %w", err)
		}
		result["projectException"] = c.Exception.Boundary
	}
	return result, nil
}

func findTerms(tx *sql.Tx, project, query string) (object, error) {
	like := "%" + query + "%"
	var data string
	err := tx.QueryRow(`SELECT json_group_array(json_object('id',g.id,'common',g.project_id IS NULL,'meaningScope',g.meaning_scope,
 'englishName',g.english_name,'definition',g.definition_ko,'domain',d.name,'domainConstraint',d.constraint_ko,
 'words',(SELECT json_group_array(json_object('position',c.position,'spelling',w.spelling,'meaning',w.meaning_ko)) FROM term_component c JOIN word w ON w.id=c.word_id WHERE c.term_id=g.id),
 'forms',(SELECT json_group_array(json_object('kind',f.form_kind,'spelling',f.spelling,'usage',f.usage_scope)) FROM naming_form f WHERE f.term_id=g.id),
 'codes',(SELECT json_group_array(json_object('meaning',m.meaning_name,'code',m.recommended_code,'definition',m.definition_ko,
   'exceptions',(SELECT json_group_array(json_object('boundary',x.boundary,'externalCode',x.external_code,'reason',x.exception_reason)) FROM project_code_exception x WHERE x.code_meaning_id=m.id AND x.project_id=?)))
   FROM code_meaning m WHERE m.group_term_id=g.id))
 ORDER BY g.project_id IS NULL, g.meaning_scope, g.english_name)
 FROM glossary g LEFT JOIN logical_domain d ON d.id=g.logical_domain_id
 WHERE (g.project_id IS NULL OR g.project_id=?) AND (g.english_name LIKE ? OR g.definition_ko LIKE ? OR g.meaning_scope LIKE ?
  OR EXISTS (SELECT 1 FROM naming_form f WHERE f.term_id=g.id AND f.spelling LIKE ?))`, project, project, like, like, like, like).Scan(&data)
	if err != nil {
		return nil, err
	}
	var words string
	err = tx.QueryRow(`SELECT json_group_array(json_object('spelling',w.spelling,'meaning',w.meaning_ko,
 'abbreviations',(SELECT json_group_array(json_object('spelling',f.spelling,'usage',f.usage_scope)) FROM naming_form f WHERE f.word_id=w.id AND f.form_kind='abbreviation')))
 FROM word w WHERE w.spelling LIKE ? OR w.meaning_ko LIKE ?`, like, like).Scan(&words)
	if err != nil {
		return nil, err
	}
	return object{"terms": json.RawMessage(data), "words": json.RawMessage(words)}, nil
}
