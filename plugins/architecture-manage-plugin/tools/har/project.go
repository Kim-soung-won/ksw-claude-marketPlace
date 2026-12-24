package main

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

const defaultZone = "Asia/Seoul"

type projectConfig struct {
	ID, TimeZone, StartedOn, Root string
}

func loadProject(explicit string) (projectConfig, error) {
	dir, err := os.Getwd()
	if err != nil {
		return projectConfig{}, err
	}
	for {
		p := filepath.Join(dir, ".architecture", "project.yaml")
		b, err := os.ReadFile(p)
		if err == nil {
			var cfg struct {
				Project   string `yaml:"projectId"`
				TimeZone  string `yaml:"timeZone"`
				StartedOn string `yaml:"startedOn"`
			}
			if err = yaml.Unmarshal(b, &cfg); err != nil || strings.TrimSpace(cfg.Project) == "" {
				return projectConfig{}, fmt.Errorf("%s의 projectId를 확인하세요", p)
			}
			found := projectConfig{ID: cfg.Project, TimeZone: cfg.TimeZone, StartedOn: cfg.StartedOn, Root: dir}
			if strings.TrimSpace(explicit) != "" && explicit != cfg.Project {
				return projectConfig{ID: explicit}, nil
			}
			return found, found.validate()
		}
		if !os.IsNotExist(err) {
			return projectConfig{}, err
		}
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil || filepath.Dir(dir) == dir {
			break
		}
		dir = filepath.Dir(dir)
	}
	if strings.TrimSpace(explicit) != "" {
		return projectConfig{ID: explicit}, nil
	}
	return projectConfig{}, errors.New("프로젝트를 찾을 수 없습니다. --project 또는 .architecture/project.yaml의 projectId를 지정하세요")
}

func (c projectConfig) validate() error {
	if c.TimeZone != "" {
		if _, err := time.LoadLocation(c.TimeZone); err != nil {
			return fmt.Errorf("timeZone %q를 확인하세요", c.TimeZone)
		}
	}
	if c.StartedOn != "" {
		if _, err := time.Parse(time.DateOnly, c.StartedOn); err != nil {
			return errors.New("startedOn은 YYYY-MM-DD 형식이어야 합니다")
		}
	}
	return nil
}

func projectZone(tx interface {
	QueryRow(string, ...any) *sql.Row
}, project string) (*time.Location, error) {
	name := defaultZone
	if tx != nil && project != "" {
		var stored sql.NullString
		err := tx.QueryRow("SELECT time_zone FROM project WHERE id=?", project).Scan(&stored)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		if stored.Valid && stored.String != "" {
			name = stored.String
		}
	}
	return time.LoadLocation(name)
}

func projectRegistered(q interface {
	QueryRow(string, ...any) *sql.Row
}, id string) (bool, error) {
	var found int
	err := q.QueryRow("SELECT 1 FROM project WHERE id=?", id).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func remoteHint(root string) string {
	out, err := exec.Command("git", "-C", root, "remote", "get-url", "origin").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func registerProject(tx *sql.Tx, cfg projectConfig) ([]string, error) {
	var warnings []string
	if cfg.ID == "" {
		return nil, nil
	}
	inserted, err := tx.Exec("INSERT OR IGNORE INTO project(id,name) VALUES(?,?)", cfg.ID, cfg.ID)
	if err != nil {
		return nil, err
	}
	if n, err := inserted.RowsAffected(); err != nil {
		return nil, err
	} else if n == 1 {
		warnings = append(warnings, fmt.Sprintf("프로젝트 %s를 DB에 새로 등록했습니다. 의도한 프로젝트인지 개발자에게 알리세요", cfg.ID))
	}
	for _, field := range []struct{ column, value string }{{"time_zone", cfg.TimeZone}, {"started_on", cfg.StartedOn}} {
		if field.value == "" {
			continue
		}
		var stored sql.NullString
		if err := tx.QueryRow("SELECT "+field.column+" FROM project WHERE id=?", cfg.ID).Scan(&stored); err != nil {
			return nil, err
		}
		switch {
		case !stored.Valid:
			if _, err := tx.Exec("UPDATE project SET "+field.column+"=? WHERE id=?", field.value, cfg.ID); err != nil {
				return nil, err
			}
		case stored.String != field.value:
			warnings = append(warnings, fmt.Sprintf("project.yaml의 %s(%s)가 저장된 값(%s)과 다릅니다. 저장된 값을 사용합니다", field.column, field.value, stored.String))
		}
	}
	if cfg.Root == "" {
		return warnings, nil
	}
	remote := remoteHint(cfg.Root)
	var owner string
	err = tx.QueryRow("SELECT project_id FROM workspace WHERE root=?", cfg.Root).Scan(&owner)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		if _, err = tx.Exec("INSERT INTO workspace(root,project_id,remote_hint) VALUES(?,?,?)", cfg.Root, cfg.ID, nullable(remote)); err != nil {
			return nil, err
		}
	case err != nil:
		return nil, err
	case owner != cfg.ID:
		warnings = append(warnings, fmt.Sprintf("이 경로는 프로젝트 %s로 기록된 적이 있습니다. projectId 변경 여부를 확인하세요", owner))
	}
	if remote != "" {
		rows, err := tx.Query("SELECT DISTINCT project_id FROM workspace WHERE remote_hint=? AND project_id<>?", remote, cfg.ID)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var other string
			if err = rows.Scan(&other); err != nil {
				return nil, err
			}
			warnings = append(warnings, fmt.Sprintf("같은 Remote를 쓰는 프로젝트 %s가 있습니다. 복제된 projectId인지 확인하세요", other))
		}
		if err = rows.Err(); err != nil {
			return nil, err
		}
	}
	return warnings, nil
}

func nullable(v string) any {
	if v == "" {
		return nil
	}
	return v
}
