package main

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
)

var approvedDeletion = struct {
	sync.Mutex
	byADR map[string]string
}{byADR: map[string]string{}}

func authorizedCorrection(args []driver.Value) (driver.Value, error) {
	adr, _ := args[0].(string)
	approvedDeletion.Lock()
	defer approvedDeletion.Unlock()
	if id, ok := approvedDeletion.byADR[adr]; ok {
		return id, nil
	}
	return nil, nil
}

type correctionInput struct {
	Initial   string `json:"initialJudgment"`
	Corrected string `json:"correctedJudgment"`
	Reason    string `json:"reason"`
	Revision  string `json:"revisionId"`
	Review    string `json:"reviewId"`
	Glossary  string `json:"glossaryId"`
	Model     string `json:"c4ModelId"`
	Element   string `json:"c4ElementId"`
}

func correctionCLI(args []string, in io.Reader, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("har correction add < JSON | list [--all-projects] | delete-adr --correction ID --adr ADR_ID --confirm ADR_ID")
	}
	switch args[0] {
	case "add":
		var input correctionInput
		if err := decodeOne(in, &input); err != nil {
			return err
		}
		result, err := storeCLI("correction add", args[1:], true, func(tx *sql.Tx, cfg projectConfig, _ *flag.FlagSet) (object, error) {
			return input.save(tx, cfg.ID)
		}, nil)
		return emit(out, result, err)
	case "list":
		var all bool
		result, err := storeCLI("correction list", args[1:], false, func(tx *sql.Tx, cfg projectConfig, _ *flag.FlagSet) (object, error) {
			var data string
			err := tx.QueryRow(`SELECT json_group_array(json_object('id',id,'projectId',project_id,'recordedAt',recorded_at,
 'initialJudgment',initial_judgment,'correctedJudgment',corrected_judgment,'reason',reason,'revisionId',revision_id,
 'reviewId',review_id,'glossaryId',glossary_id,'c4ModelId',c4_model_id,'c4ElementId',c4_element_id) ORDER BY recorded_at,id)
 FROM correction WHERE ? OR project_id=?`, all, cfg.ID).Scan(&data)
			return object{"corrections": json.RawMessage(data)}, err
		}, func(f *flag.FlagSet) {
			f.BoolVar(&all, "all-projects", false, "다른 프로젝트의 교정도 조회")
		})
		return emit(out, result, err)
	case "delete-adr":
		var correction, adr, confirm string
		result, err := storeCLI("correction delete-adr", args[1:], true, func(tx *sql.Tx, cfg projectConfig, _ *flag.FlagSet) (object, error) {
			if adr == "" || correction == "" || confirm != adr {
				return nil, errors.New("--correction, --adr와 개발자가 승인한 같은 ADR ID를 --confirm에 지정하세요")
			}
			return deleteMisattributed(tx, cfg.ID, correction, adr)
		}, func(f *flag.FlagSet) {
			f.StringVar(&correction, "correction", "", "승인 근거가 된 교정 ID")
			f.StringVar(&adr, "adr", "", "삭제할 오귀속 ADR ID")
			f.StringVar(&confirm, "confirm", "", "개발자가 승인한 삭제 대상 ADR ID")
		})
		return emit(out, result, err)
	}
	return errors.New("지원하지 않는 correction 명령")
}

func (c correctionInput) save(tx *sql.Tx, project string) (object, error) {
	if strings.TrimSpace(c.Initial) == "" || strings.TrimSpace(c.Corrected) == "" {
		return nil, errors.New("initialJudgment와 correctedJudgment가 필요합니다")
	}
	id, err := newID()
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(`INSERT INTO correction(id,project_id,recorded_at,initial_judgment,corrected_judgment,reason,revision_id,review_id,glossary_id,c4_model_id,c4_element_id)
 VALUES(?,?,?,?,?,?,?,?,?,?,?)`, id, project, time.Now().UTC().Format(utcFormat), c.Initial, c.Corrected, nullable(strings.TrimSpace(c.Reason)),
		nullable(c.Revision), nullable(c.Review), nullable(c.Glossary), nullable(c.Model), nullable(c.Element))
	if err != nil {
		return nil, fmt.Errorf("교정 저장 실패: %w", err)
	}
	return object{"id": id}, nil
}

func deleteMisattributed(tx *sql.Tx, project, correction, adr string) (object, error) {
	var owner sql.NullString
	if err := tx.QueryRow("SELECT project_id FROM adr WHERE id=?", adr).Scan(&owner); err != nil {
		return nil, fmt.Errorf("%s: %w", adr, err)
	}
	if !owner.Valid || owner.String == project {
		return nil, errors.New("다른 프로젝트로 잘못 귀속된 ADR만 삭제할 수 있습니다")
	}
	var blockers []string
	checks := []struct{ label, query string }{
		{"다른 판본이 이 ADR을 참조합니다", "SELECT count(*) FROM relation WHERE target_adr_id=?"},
		{"이 ADR의 판본에 관계가 있습니다", "SELECT count(*) FROM relation e JOIN revision r ON r.id=e.source_revision_id WHERE r.adr_id=?"},
		{"Review가 이 ADR의 판본을 기준 또는 결과로 사용합니다", "SELECT count(*) FROM review v JOIN revision r ON r.id IN (v.base_revision_id,v.result_revision_id) WHERE r.adr_id=?"},
		{"근거가 연결돼 있습니다", "SELECT count(*) FROM revision_evidence x JOIN revision r ON r.id=x.revision_id WHERE r.adr_id=?"},
		{"프로젝트 참조가 있습니다", "SELECT count(*) FROM project_adr_reference WHERE source_adr_id=?"},
		{"교정이 이 ADR의 판본을 가리킵니다", "SELECT count(*) FROM correction c JOIN revision r ON r.id=c.revision_id WHERE r.adr_id=?"},
	}
	for _, check := range checks {
		var n int
		if err := tx.QueryRow(check.query, adr).Scan(&n); err != nil {
			return nil, err
		}
		if n > 0 {
			blockers = append(blockers, check.label)
		}
	}
	if len(blockers) > 0 {
		return nil, fmt.Errorf("삭제할 수 없습니다: %s", strings.Join(blockers, "; "))
	}
	approvedDeletion.Lock()
	approvedDeletion.byADR[adr] = correction
	approvedDeletion.Unlock()
	defer func() {
		approvedDeletion.Lock()
		delete(approvedDeletion.byADR, adr)
		approvedDeletion.Unlock()
	}()
	deleted := 0
	for {
		var rid string
		err := tx.QueryRow("SELECT id FROM latest_revision WHERE adr_id=?", adr).Scan(&rid)
		if errors.Is(err, sql.ErrNoRows) {
			break
		}
		if err != nil {
			return nil, err
		}
		if _, err = tx.Exec("DELETE FROM revision WHERE id=?", rid); err != nil {
			return nil, fmt.Errorf("판본 삭제 거부(교정이 바른 프로젝트의 같은 Topic 판본과 사유를 가리키는지 확인하세요): %w", err)
		}
		deleted++
	}
	if _, err := tx.Exec("DELETE FROM adr WHERE id=?", adr); err != nil {
		return nil, err
	}
	return object{"deletedAdr": adr, "revisionsDeleted": deleted, "correctionId": correction, "fromProject": owner.String}, nil
}
