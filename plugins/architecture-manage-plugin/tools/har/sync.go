package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"regexp"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

// Base 다음부터 Tip까지 검토한다. Base가 비어 있으면 전체 이력이다.

type syncRange struct {
	Project string `json:"projectId"`
	Branch  string `json:"branch"`
	Base    string `json:"base"`
	Tip     string `json:"tip"`
}

type syncProposal struct {
	ID          string `json:"id"`
	Topic       string `json:"topicId"`
	Question    string `json:"question"`
	Observation string `json:"observation"`
}

type syncReport struct {
	Range           syncRange      `json:"range"`
	Reviews         []syncProposal `json:"reviews"`
	NoReviewsReason string         `json:"noReviewsReason"`
	cfg             projectConfig
}

func gitOutput(args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"--no-replace-objects", "--no-optional-locks"}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_NO_LAZY_FETCH=1", "GIT_TERMINAL_PROMPT=0")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	b, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return string(b), nil
}

func gitLine(args ...string) (string, error) {
	s, err := gitOutput(args...)
	return strings.TrimSuffix(s, "\n"), err
}

func ancestor(base, tip string) error {
	if base == "" || base == tip {
		return nil
	}
	if _, err := gitOutput("merge-base", "--is-ancestor", base, tip); err != nil {
		return fmt.Errorf("이전 커밋이 없거나 이력이 분기됐습니다. 검토 범위를 확인하세요: %w", err)
	}
	return nil
}

// 로컬 기본 브랜치와 원격 추적 브랜치 중 한쪽이 다른 쪽의 조상일 때만 앞선 커밋을 사용한다.

func defaultTip(branch string) (string, string, error) {
	head, err := gitLine("symbolic-ref", "-q", "refs/remotes/origin/HEAD")
	const prefix = "refs/remotes/origin/"
	if err == nil && strings.HasPrefix(head, prefix) {
		name := strings.TrimPrefix(head, prefix)
		if branch != "" && branch != name {
			return "", "", errors.New("origin/HEAD와 지정한 기본 브랜치가 다릅니다")
		}
		branch = name
	} else {
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 1 {
			return "", "", errors.New("origin/HEAD 확인 실패")
		}
		if branch == "" {
			return "", "", errors.New("기본 브랜치를 확인할 수 없습니다. 확인된 이름을 --branch로 지정하세요")
		}
	}
	if _, err := gitOutput("check-ref-format", "refs/heads/"+branch); err != nil {
		return "", "", err
	}
	local := "refs/heads/" + branch
	remote := prefix + branch
	refs, err := gitLine("for-each-ref", "--format=%(refname) %(objectname)", local, remote)
	if err != nil {
		return "", "", err
	}
	var tip string
	for _, row := range strings.Split(refs, "\n") {
		ref, oid, _ := strings.Cut(row, " ")
		if ref != local && ref != remote {
			continue
		}
		if tip == "" || ancestor(tip, oid) == nil {
			tip = oid
		} else if err = ancestor(oid, tip); err != nil {
			return "", "", err
		}
	}
	if tip == "" {
		return "", "", fmt.Errorf("기본 브랜치 %s를 찾을 수 없습니다", branch)
	}
	return branch, tip, nil
}

func checkProject(project, tip string) error {
	const config = ".architecture/project.yaml"
	file, err := gitLine("ls-tree", "--full-tree", "--name-only", tip, "--", ":(top)"+config)
	if err != nil || file == "" {
		return err
	}
	raw, err := gitOutput("show", tip+":"+config)
	if err != nil {
		return err
	}
	var cfg struct {
		Project string `yaml:"projectId"`
	}
	if err = yaml.Unmarshal([]byte(raw), &cfg); err != nil || cfg.Project != project {
		return errors.New("기본 브랜치의 projectId가 다릅니다")
	}
	return nil
}

func checkpoint(db *sql.DB, project string) (string, error) {
	var base string
	err := db.QueryRow("SELECT coalesce(last_reviewed_commit,'') FROM project WHERE id=?", project).Scan(&base)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("검토 지점 조회 실패 (기존 v2 DB는 har init으로 이관): %w", err)
	}
	return base, nil
}

func signal(file string) string {
	lower := strings.ToLower(file)
	switch path.Base(lower) {
	case "package.json", "go.mod", "cargo.toml", "pom.xml", "requirements.txt", "pyproject.toml", "build.gradle":
		return "dependencies"
	case "dockerfile", "compose.yaml", "docker-compose.yml", "makefile":
		return "build"
	}
	switch {
	case strings.HasPrefix(lower, "docs/adr/"):
		return "adr"
	case strings.HasSuffix(lower, ".sql") || strings.Contains("/"+lower, "/migrations/"):
		return "data"
	case strings.HasSuffix(lower, ".proto") || strings.Contains(lower, "openapi") || strings.HasSuffix(lower, ".graphql"):
		return "contract"
	}
	return "other"
}

func scanGit(r syncRange) (object, error) {
	changes, commits := []object{}, []object{}
	result := object{"range": r, "commits": commits, "changes": changes, "upToDate": r.Base == r.Tip}
	if r.Base == r.Tip {
		return result, nil
	}
	rev := r.Tip
	args := []string{"ls-tree", "--full-tree", "-r", "-z", "--name-only", r.Tip}
	if r.Base != "" {
		rev = r.Base + ".." + r.Tip
		args = []string{"diff", "--no-ext-diff", "--no-textconv", "--no-renames", "--ignore-submodules=none", "--name-status", "-z", r.Base, r.Tip, "--"}
	}
	log, err := gitOutput("log", "--no-color", "--no-show-signature", "--reverse", "--topo-order", "-z", "--format=%H%x00%s", rev, "--")
	if err != nil {
		return nil, err
	}
	fields := strings.Split(strings.TrimSuffix(log, "\x00"), "\x00")
	if len(fields)%2 != 0 {
		return nil, errors.New("커밋 목록을 해석할 수 없습니다")
	}
	for i := 0; i < len(fields); i += 2 {
		commits = append(commits, object{"id": fields[i], "subject": fields[i+1]})
	}
	files, err := gitOutput(args...)
	if err != nil {
		return nil, err
	}
	for files != "" {
		kind := "A"
		var ok bool
		if r.Base != "" {
			kind, files, ok = strings.Cut(files, "\x00")
			if !ok {
				return nil, errors.New("Git 변경 유형 누락")
			}
		}
		var file string
		file, files, ok = strings.Cut(files, "\x00")
		if !ok || file == "" {
			return nil, errors.New("Git 파일 경로 누락")
		}
		changes = append(changes, object{"status": kind, "path": file, "signal": signal(file)})
	}
	result["commits"], result["changes"] = commits, changes
	return result, nil
}

var fullCommit = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)

func syncCLI(args []string, in io.Reader, out io.Writer) error {
	if len(args) == 0 || (args[0] != "scan" && args[0] != "apply") {
		return errors.New("har sync scan|apply [--branch NAME] [--db FILE]")
	}
	apply := args[0] == "apply"
	opts := flag.NewFlagSet("sync "+args[0], flag.ContinueOnError)
	file := opts.String("db", "", "SQLite 경로")
	branch := opts.String("branch", "", "origin/HEAD가 없을 때 확인한 기본 브랜치")
	if err := opts.Parse(args[1:]); err != nil {
		return err
	}
	if opts.NArg() != 0 {
		return errors.New("분석 결과는 표준 입력 JSON으로 전달하세요")
	}
	var report syncReport
	if apply {

		dec := json.NewDecoder(in)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&report); err != nil {
			return err
		}
		if dec.Decode(new(any)) != io.EOF {
			return errors.New("분석 결과 JSON 하나만 입력하세요")
		}
	}
	cfg, err := loadProject("")
	if err != nil {
		return err
	}
	project := cfg.ID
	report.cfg = cfg
	shallow, err := gitLine("rev-parse", "--is-shallow-repository")
	if err != nil {
		return err
	}
	if shallow != "false" {
		return errors.New("얕은 복제본은 전체 이력을 확인한 뒤 다시 실행하세요")
	}
	name, tip, err := defaultTip(*branch)
	if err != nil {
		return err
	}
	if err = checkProject(project, tip); err != nil {
		return err
	}
	p, err := storePath(*file)
	if err != nil {
		return err
	}
	db, err := openStore(p, false, apply)
	if err != nil {
		return err
	}
	defer db.Close()
	base, err := checkpoint(db, project)
	if err != nil {
		return err
	}
	r := syncRange{project, name, base, tip}
	if err = ancestor(base, tip); err != nil {
		return err
	}
	var result object
	if !apply {
		if result, err = scanGit(r); err == nil {
			result["projectRegistered"], err = projectRegistered(db, project)
		}
	} else {
		result, err = report.save(db, r)
	}
	if err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(result)
}

func (s syncReport) save(db *sql.DB, now syncRange) (object, error) {
	r := s.Range
	if r.Project != now.Project || r.Branch != now.Branch || r.Base != now.Base || !fullCommit.MatchString(r.Tip) || r.Base == r.Tip {
		return nil, errors.New("분석 범위가 다르거나 이미 처리됐습니다. 다시 scan하세요")
	}
	if exact, err := gitLine("rev-parse", "--verify", r.Tip+"^{commit}"); err != nil || exact != r.Tip {
		return nil, errors.New("분석한 커밋의 전체 ID를 확인하세요")
	}
	if err := ancestor(r.Base, r.Tip); err != nil {
		return nil, err
	}
	if err := ancestor(r.Tip, now.Tip); err != nil {
		return nil, err
	}
	if err := checkProject(r.Project, r.Tip); err != nil {
		return nil, err
	}
	if s.Reviews == nil || (len(s.Reviews) == 0) != (strings.TrimSpace(s.NoReviewsReason) != "") {
		return nil, errors.New("reviews 배열이 필요하며 빈 배열에는 noReviewsReason을 명시하세요")
	}
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	cfg := s.cfg
	if cfg.ID != r.Project {
		cfg = projectConfig{ID: r.Project}
	}
	warnings, err := registerProject(tx, cfg)
	if err != nil {
		return nil, err
	}
	ids := []string{}
	seen := map[string]bool{}
	for _, proposal := range s.Reviews {
		id, err := proposal.record(tx, r)
		if err != nil {
			return nil, err
		}
		if seen[id] {
			return nil, errors.New("같은 검토가 중복 지정됐습니다")
		}
		seen[id] = true
		ids = append(ids, id)
	}
	// 다른 세션이 먼저 지점을 갱신했다면 후보와 근거를 포함한 트랜잭션 전체를 취소한다.

	res, err := tx.Exec("UPDATE project SET last_reviewed_commit=? WHERE id=? AND coalesce(last_reviewed_commit,'')=?", r.Tip, r.Project, r.Base)
	if err != nil {
		return nil, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n != 1 {
		return nil, errors.New("검토 지점이 변경됐습니다. 다시 scan하세요")
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	result := object{"projectId": r.Project, "lastReviewedCommit": r.Tip, "reviewIds": ids}
	if len(warnings) > 0 {
		result["warnings"] = warnings
	}
	return result, nil
}

func (p syncProposal) record(tx *sql.Tx, r syncRange) (string, error) {
	if strings.TrimSpace(p.Observation) == "" {
		return "", errors.New("Review에 남길 변경 근거가 필요합니다")
	}
	id := p.ID
	if id == "" {
		if strings.TrimSpace(p.Topic) == "" || strings.TrimSpace(p.Question) == "" {
			return "", errors.New("topicId와 question이 필요합니다")
		}
		req := reviewRequest{project: r.Project, topic: p.Topic, question: p.Question}
		if err := req.start(tx); err != nil {
			return "", err
		}
		id = req.id
	} else if p.Topic != "" || p.Question != "" {
		return "", errors.New("기존 Review에는 id만 지정하세요")
	}
	var status string
	err := tx.QueryRow("SELECT review_status_code FROM review WHERE id=? AND project_id=?", id, r.Project).Scan(&status)
	if err != nil {
		return "", fmt.Errorf("프로젝트의 Review를 확인하세요: %w", err)
	}
	if status == "COMPLETED" {
		return "", errors.New("완료한 Review는 수정할 수 없습니다")
	}
	evidence, err := newID()
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(object{"source": "git", "range": r, "observation": p.Observation})
	if err != nil {
		return "", err
	}
	if _, err = tx.Exec("INSERT INTO evidence(id,kind,recorded_at,data) VALUES(?,'check',?,?)", evidence, time.Now().UTC().Format(utcFormat), string(data)); err != nil {
		return "", err
	}
	_, err = tx.Exec("INSERT INTO review_evidence(review_id,evidence_id) VALUES(?,?)", id, evidence)
	return id, err
}
