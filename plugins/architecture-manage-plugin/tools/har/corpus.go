package main

import (
	"bytes"
	"database/sql"
	"database/sql/driver"
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/google/uuid"
	"go.yaml.in/yaml/v3"
	"modernc.org/sqlite"
)

//go:embed adr.sql alternative_pilot.sql correction_pilot.sql history.sql effective_candidates.sql
var ddl embed.FS

const project = "adr-harness"
const utcFormat = "2006-01-02T15:04:05Z"

func init() {
	sqlite.MustRegisterScalarFunction("correction_for", 2, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		return authorizedCorrection(args)
	})
}

type edge struct {
	Kind       string
	Target     string         `yaml:"adrId"`
	Reason     *string        `yaml:"reason"`
	Discovered *string        `yaml:"discoveredAt"`
	Details    map[string]any `yaml:"details"`
}
type document struct {
	ID        string         `yaml:"id"`
	Topic     string         `yaml:"topicId"`
	Scope     map[string]any `yaml:"scope"`
	Status    string
	Decision  string
	Recorded  string               `yaml:"recordedAt"`
	Effective string               `yaml:"effectiveFrom"`
	Fields    map[string]yaml.Node `yaml:",inline"`
	raw       []byte
	edges     []edge
}

var harID = regexp.MustCompile(`^((HAR|ADR)-[0-9]{3,}|[A-Za-z0-9_-]{22})$`)

func parse(path string, b []byte, project string) (document, error) {
	var d document
	var err error
	parts := bytes.SplitN(bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")), []byte("---\n"), 3)
	if len(parts) != 3 || len(parts[0]) != 0 {
		return d, errors.New("YAML 헤더가 없습니다")
	}
	var header map[string]any
	if err = yaml.Unmarshal(parts[1], &header); err != nil {
		return d, err
	}
	var problems []error
	var identity struct {
		ID string `yaml:"id"`
	}
	if err = yaml.Unmarshal(parts[1], &identity); err != nil {
		return d, err
	}
	id := identity.ID
	if !harID.MatchString(id) {
		problems = append(problems, errors.New("id는 ADR-001, HAR-001 또는 22자 UUID 형식이어야 합니다"))
	} else if name := filepath.Base(path); name != id+".md" && !strings.HasPrefix(name, id+"-") {
		problems = append(problems, fmt.Errorf("파일명은 %s.md 또는 %s-제목.md 형식이어야 합니다", id, id))
	}
	for _, key := range []string{"topicId", "decision"} {
		if v, _ := header[key].(string); strings.TrimSpace(v) == "" {
			problems = append(problems, fmt.Errorf("%s 문자열 필요", key))
		}
	}
	if header["status"] != "Accepted" {
		problems = append(problems, errors.New("status는 채택을 확인한 Accepted만 허용합니다"))
	}
	scope, _ := header["scope"].(map[string]any)
	if !validScope(scope, project) {
		problems = append(problems, errors.New("scope는 {projectId: 해당프로젝트ID, 하위영역: 값...} 또는 {common: true} 형식이어야 합니다"))
	}
	if v, ok := header["policy"]; ok {
		if _, valid := v.(bool); !valid {
			problems = append(problems, errors.New("policy에는 true 또는 false를 사용하세요"))
		} else if v == true && scope["common"] != true {
			problems = append(problems, errors.New("policy: true는 scope가 {common: true}인 공통 ADR에만 쓸 수 있습니다"))
		}
	}
	if header["recordedAt"] == nil {
		problems = append(problems, errors.New("recordedAt 필요"))
	}
	if len(problems) > 0 {
		return d, errors.Join(problems...)
	}
	if err = yaml.Unmarshal(parts[1], &d); err != nil {
		return d, err
	}
	if _, err = time.Parse(time.DateOnly, d.Recorded); err != nil {
		return d, errors.New("recordedAt은 YYYY-MM-DD 형식이어야 합니다")
	}
	for _, k := range []string{"relatedTo", "dependsOn", "supersedes", "retires", "exceptionTo", "extractedFrom"} {
		nodes, ok := d.Fields[k]
		if !ok {
			continue
		}
		if nodes.Kind != yaml.SequenceNode {
			return d, fmt.Errorf("%s 관계 목록 오류", k)
		}
		for _, n := range nodes.Content {
			var e edge
			switch n.Kind {
			case yaml.ScalarNode:
				e.Target = n.Value
			case yaml.MappingNode:
				for i := 0; i < len(n.Content); i += 2 {
					switch n.Content[i].Value {
					case "adrId", "reason", "discoveredAt", "details":
					default:
						return d, fmt.Errorf("알 수 없는 관계 필드 %s", n.Content[i].Value)
					}
				}
				if err = n.Decode(&e); err != nil {
					return d, err
				}
			default:
				return d, errors.New("관계 형식 오류")
			}
			if k == "extractedFrom" {
				origin, _ := e.Details["originRevisionId"].(string)
				part, _ := e.Details["part"].(string)
				if e.Reason == nil || strings.TrimSpace(*e.Reason) == "" || strings.TrimSpace(origin) == "" || strings.TrimSpace(part) == "" {
					return d, errors.New("extractedFrom에는 reason, details.originRevisionId, details.part 문자열이 필요합니다")
				}
			}
			e.Kind = k
			d.edges = append(d.edges, e)
		}
	}
	d.raw = b
	return d, nil
}

var iso = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}(T\d{2}:\d{2}(:\d{2})?(Z|[+-]\d{2}:[0-5]\d)?)?$`)

func effective(v string, zone *time.Location) (day, offset, instant any, err error) {
	if v == "" {
		return
	}
	if !iso.MatchString(v) {
		return nil, nil, nil, errors.New("effectiveFrom 형식 오류")
	}
	for _, layout := range []string{time.DateOnly, "2006-01-02T15:04", "2006-01-02T15:04:05", "2006-01-02T15:04Z07:00", time.RFC3339} {
		t, e := time.ParseInLocation(layout, v, zone)
		if e != nil {
			continue
		}
		if !strings.Contains(layout, "Z") {
			if t.Format(layout) != v || t.Add(time.Hour).Format("2006-01-02T15:04:05") == t.Format("2006-01-02T15:04:05") || t.Add(-time.Hour).Format("2006-01-02T15:04:05") == t.Format("2006-01-02T15:04:05") {
				return nil, nil, nil, errors.New("모호한 현지 시각입니다. UTC 오프셋을 명시하세요")
			}
		}
		if layout == time.DateOnly {
			return v, t.Format("-07:00"), nil, nil
		}
		return nil, nil, t.UTC().Format(utcFormat), nil
	}
	return nil, nil, nil, errors.New("effectiveFrom 날짜 오류")
}

func newID() (string, error) {
	u, err := uuid.NewRandom()
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(u[:]), nil
}

func insert(tx *sql.Tx, d document, zone *time.Location, prev *string, reason string) (string, error) {
	day, offset, instant, err := effective(d.Effective, zone)
	if err != nil {
		return "", err
	}
	rid, err := newID()
	if err != nil {
		return "", err
	}

	for _, e := range d.edges {
		if e.Details == nil {
			e.Details = map[string]any{}
		}
		details, err := json.Marshal(e.Details)
		if err != nil {
			return "", err
		}
		if _, err = tx.Exec("INSERT INTO relation VALUES(?,?,?,?,?,?)", rid, e.Kind, e.Target, e.Reason, e.Discovered, string(details)); err != nil {
			return "", err
		}
	}
	scope, err := json.Marshal(d.Scope)
	if err != nil {
		return "", err
	}
	_, err = tx.Exec(`INSERT INTO revision(id,adr_id,recorded_at,scope,decision_statement,raw,previous_id,change_summary,effective_from_date,effective_date_offset,effective_from_at)
 VALUES(?,?,?,?,?,?,?,?,?,?,?)`, rid, d.ID, d.Recorded, string(scope), d.Decision, d.raw, prev, reason, day, offset, instant)
	return rid, err
}

func validScope(scope map[string]any, project string) bool {
	if scope["common"] == true {
		return len(scope) == 1
	}
	if scope["projectId"] != project {
		return false
	}
	for key, value := range scope {
		text, ok := value.(string)
		if key == "common" || !ok || strings.TrimSpace(text) == "" || strings.TrimSpace(key) == "" {
			return false
		}
	}
	return true
}

func narrowed(scope string) bool {
	var fields map[string]any
	if json.Unmarshal([]byte(scope), &fields) != nil {
		return true
	}
	for key := range fields {
		if key != "projectId" && key != "common" {
			return true
		}
	}
	return false
}

// 과거 원문과 보관본은 그대로 둔다. 현행 문서 비교에서만 폐지된
// 최상위 alwaysRead를 제외한다. 본문과 중첩 키는 비교 대상이다.
func sameDecisionSource(old, next []byte) bool {
	if bytes.Equal(old, next) {
		return true
	}
	if !bytes.Contains(old, []byte("alwaysRead")) && !bytes.Contains(next, []byte("alwaysRead")) {
		return false
	}
	split := func(raw []byte) [][]byte {
		return bytes.SplitN(bytes.ReplaceAll(raw, []byte("\r\n"), []byte("\n")), []byte("---\n"), 3)
	}
	a, b := split(old), split(next)
	if len(a) != 3 || len(b) != 3 || !bytes.Equal(a[2], b[2]) {
		return false
	}
	strip := func(header []byte) ([]byte, []byte) {
		var fields map[string]yaml.Node
		if yaml.Unmarshal(header, &fields) != nil {
			return nil, nil
		}
		v, ok := fields["alwaysRead"]
		delete(fields, "alwaysRead")
		rest, err := yaml.Marshal(fields)
		if err != nil {
			return nil, nil
		}
		if !ok {
			return rest, nil
		}
		flag, err := yaml.Marshal(&v)
		if err != nil {
			return nil, nil
		}
		return rest, flag
	}
	left, x := strip(a[1])
	right, y := strip(b[1])
	return left != nil && right != nil && !bytes.Equal(x, y) && bytes.Equal(left, right)
}
