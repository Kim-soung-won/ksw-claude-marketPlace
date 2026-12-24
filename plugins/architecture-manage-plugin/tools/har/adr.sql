-- v4 기본 스키마. 설치 순서는 store.go에서 관리한다.
-- 모든 쓰기 연결은 외래 키와 재귀 트리거를 사용한다.
PRAGMA foreign_keys = ON;
PRAGMA recursive_triggers = ON;
BEGIN;
CREATE TABLE project (
  id TEXT PRIMARY KEY, name TEXT NOT NULL, started_on TEXT, time_zone TEXT,
  parent_id TEXT REFERENCES project(id), forked_at TEXT, archived_at TEXT,
  -- 기본 브랜치의 마지막 검토 커밋. 최초 검토 전에는 NULL이다.
  last_reviewed_commit TEXT CHECK (last_reviewed_commit IS NULL OR (
    length(last_reviewed_commit) IN (40,64)
    AND instr(last_reviewed_commit, char(0)) = 0
    AND last_reviewed_commit NOT GLOB '*[^0-9a-f]*')),
  CHECK (parent_id IS NULL OR parent_id <> id)
) STRICT;
-- 장치별 단서는 내보내지 않는다.
CREATE TABLE workspace (
  root TEXT PRIMARY KEY, project_id TEXT NOT NULL REFERENCES project(id),
  remote_hint TEXT
) STRICT;
CREATE TABLE topic (
  id TEXT PRIMARY KEY, question TEXT NOT NULL CHECK(length(trim(question))>0),
  categories TEXT NOT NULL DEFAULT '[]' CHECK(json_type(categories)='array')
) STRICT;

-- 프로젝트가 NULL이면 공통 결정이다. 누락된 정보로 추측하지 않는다.
CREATE TABLE adr (
  id TEXT PRIMARY KEY, topic_id TEXT NOT NULL REFERENCES topic(id),
  project_id TEXT REFERENCES project(id),
  UNIQUE(id,project_id)
) STRICT;
CREATE INDEX adr_by_project ON adr(project_id,topic_id);
CREATE INDEX adr_by_topic ON adr(topic_id);

-- YAML을 포함한 Markdown 원문 전체를 보존한다.
-- previous_id는 기대하는 최신 판본이다. 두 번째 후속 판본은 쓰기 충돌이다.
CREATE TABLE revision (
  id TEXT PRIMARY KEY, adr_id TEXT NOT NULL REFERENCES adr(id),
  previous_id TEXT UNIQUE, recorded_at TEXT NOT NULL,
  effective_from_at TEXT, -- UTC 초 단위 시각
  effective_from_date TEXT, -- 시각을 지정하지 않은 현지 날짜
  effective_date_offset TEXT, -- 저장할 때 해당 날짜 자정의 시차를 고정한다.
  effective_start_utc TEXT GENERATED ALWAYS AS (
    CASE WHEN effective_from_date IS NOT NULL THEN
      strftime('%Y-%m-%dT%H:%M:%SZ',effective_from_date||'T00:00:00'||effective_date_offset)
    ELSE effective_from_at END
  ) STORED,
  scope TEXT NOT NULL CHECK(json_type(scope)='object' AND json(scope)<>'{}'),
  decision_statement TEXT NOT NULL CHECK(length(trim(decision_statement))>0),
  change_summary TEXT, raw BLOB NOT NULL CHECK(length(raw)>0),
  CHECK(effective_from_date IS NULL OR effective_from_at IS NULL),
  CHECK((effective_from_date IS NULL)=(effective_date_offset IS NULL)),
  CHECK(effective_from_date IS NULL OR (
    length(effective_from_date)=10 AND date(effective_from_date,'+0 days') IS effective_from_date
    AND effective_date_offset GLOB '[+-][0-9][0-9]:[0-5][0-9]'
    AND effective_start_utc IS NOT NULL)),
  CHECK(effective_from_at IS NULL OR (
    length(effective_from_at)=20 AND strftime('%Y-%m-%dT%H:%M:%SZ',effective_from_at,'+0 seconds') IS effective_from_at)),
  UNIQUE(adr_id,id),
  FOREIGN KEY(adr_id,previous_id) REFERENCES revision(adr_id,id),
  CHECK(previous_id IS NULL OR previous_id<>id)
) STRICT;
CREATE UNIQUE INDEX first_revision ON revision(adr_id) WHERE previous_id IS NULL;
CREATE INDEX revision_date ON revision(adr_id,effective_start_utc);
CREATE TRIGGER check_revision BEFORE INSERT ON revision BEGIN
  SELECT RAISE(ABORT,'scope mismatch') WHERE
    json_extract(NEW.scope,'$.projectId') IS NOT (SELECT project_id FROM adr WHERE id=NEW.adr_id);
  SELECT RAISE(ABORT,'missing predecessor') WHERE NEW.previous_id IS NOT NULL
    AND NOT EXISTS(SELECT 1 FROM revision WHERE id=NEW.previous_id AND adr_id=NEW.adr_id);
END;
CREATE TRIGGER no_revision_edit BEFORE UPDATE ON revision BEGIN
  SELECT RAISE(ABORT,'append a new revision');
END;
CREATE TRIGGER no_revision_delete BEFORE DELETE ON revision BEGIN
  SELECT RAISE(ABORT,'preserve original');
END;
CREATE VIEW latest_revision AS
  SELECT r.* FROM revision r WHERE NOT EXISTS
  (SELECT 1 FROM revision n WHERE n.previous_id=r.id);

-- 프로젝트 참조는 추가만 한다. 철회는 해당 프로젝트의 retires 관계로 기록한다.
CREATE TABLE project_adr_reference (
  project_id TEXT NOT NULL REFERENCES project(id),
  source_adr_id TEXT NOT NULL REFERENCES adr(id),
  source_revision_id TEXT,
  mode TEXT NOT NULL CHECK(mode IN ('PIN','FOLLOW')),
  starts_at TEXT NOT NULL CHECK(length(starts_at)=20 AND
    strftime('%Y-%m-%dT%H:%M:%SZ',starts_at,'+0 seconds') IS starts_at),
  PRIMARY KEY(project_id,source_adr_id,starts_at),
  FOREIGN KEY(source_adr_id,source_revision_id) REFERENCES revision(adr_id,id),
  CHECK((mode='PIN')=(source_revision_id IS NOT NULL))
) STRICT;
CREATE UNIQUE INDEX one_project_pin ON project_adr_reference(project_id,source_adr_id)
  WHERE mode='PIN';
CREATE INDEX reference_by_source ON project_adr_reference(source_adr_id,project_id);
CREATE TRIGGER check_project_reference BEFORE INSERT ON project_adr_reference BEGIN
  SELECT RAISE(ABORT,'duplicate reference') WHERE EXISTS (
    SELECT 1 FROM project_adr_reference WHERE project_id=NEW.project_id
    AND source_adr_id=NEW.source_adr_id AND (starts_at=NEW.starts_at OR mode='PIN' OR NEW.mode='PIN'));
  SELECT RAISE(ABORT,'invalid fork origin') WHERE NEW.mode='PIN' AND NOT EXISTS (
    SELECT 1 FROM project p JOIN adr a ON a.project_id=p.parent_id
    JOIN revision r ON r.adr_id=a.id
    WHERE p.id=NEW.project_id AND a.id=NEW.source_adr_id AND r.id=NEW.source_revision_id
      AND p.forked_at=NEW.starts_at AND r.recorded_at<=p.forked_at
      AND r.effective_start_utc<=p.forked_at
      AND json_extract(r.scope,'$.projectId')=p.parent_id);
  SELECT RAISE(ABORT,'explicit common ADR required') WHERE NEW.mode='FOLLOW' AND NOT EXISTS (
    SELECT 1 FROM adr a JOIN latest_revision r ON r.adr_id=a.id
    WHERE a.id=NEW.source_adr_id AND a.project_id IS NULL
      AND json_type(r.scope,'$.common')='true' AND json_type(r.scope,'$.projectId') IS NULL);
END;
CREATE TRIGGER keep_project_reference BEFORE UPDATE ON project_adr_reference
BEGIN SELECT RAISE(ABORT,'immutable project reference'); END;
CREATE TRIGGER keep_reference_history BEFORE DELETE ON project_adr_reference
BEGIN SELECT RAISE(ABORT,'preserve reference history'); END;

-- 뒤늦게 발견한 정보가 과거 분기 기준을 바꾸지 않도록 한다.
CREATE VIEW IF NOT EXISTS fork_policy AS
WITH RECURSIVE chain(child,at,adr_id,rid,prior,depth) AS (
  SELECT p.id,p.forked_at,a.id,r.id,r.previous_id,0
    FROM project p JOIN adr a ON a.project_id=p.parent_id
    JOIN latest_revision r ON r.adr_id=a.id
  UNION ALL
  SELECT c.child,c.at,c.adr_id,r.id,r.previous_id,c.depth+1
    FROM chain c JOIN revision r ON r.id=c.prior
), ranked AS (
  SELECT c.child,c.adr_id,c.rid,r.scope,r.effective_start_utc,
         row_number() OVER (PARTITION BY c.child,c.adr_id ORDER BY c.depth) AS pos
    FROM chain c JOIN revision r ON r.id=c.rid
    WHERE r.recorded_at<=c.at AND (r.effective_start_utc<=c.at OR r.effective_start_utc IS NULL)
), current AS (SELECT * FROM ranked WHERE pos=1)
SELECT s.child,s.adr_id,s.rid FROM current s
WHERE s.effective_start_utc IS NOT NULL AND NOT EXISTS (
    SELECT 1 FROM current t JOIN relation e ON e.source_revision_id=t.rid
    WHERE t.child=s.child AND e.target_adr_id=s.adr_id AND e.kind IN ('retires','supersedes')
      AND (json(t.scope)=json(s.scope) OR NOT EXISTS (
          SELECT 1 FROM json_each(t.scope) WHERE key<>'projectId'))
);
CREATE TRIGGER validate_fork_pin BEFORE INSERT ON project_adr_reference
WHEN NEW.mode='PIN' AND NOT EXISTS (
  SELECT 1 FROM fork_policy WHERE child=NEW.project_id AND adr_id=NEW.source_adr_id
    AND rid=NEW.source_revision_id)
BEGIN SELECT RAISE(ABORT,'unresolved or stale fork revision'); END;

-- 판본마다 해당 시점의 관계 전체를 기록한다.
-- BEGIN relation-v4
CREATE TABLE relation (
  source_revision_id TEXT NOT NULL REFERENCES revision(id),
  kind TEXT NOT NULL CHECK(kind IN ('dependsOn','relatedTo','supersedes','retires','exceptionTo','extractedFrom')),
  target_adr_id TEXT NOT NULL REFERENCES adr(id),
  relation_reason TEXT, discovered_at TEXT,
  details TEXT NOT NULL DEFAULT '{}' CHECK(json_type(details)='object'),
  PRIMARY KEY(source_revision_id,kind,target_adr_id),
  CHECK(kind NOT IN ('dependsOn','extractedFrom') OR coalesce(length(trim(relation_reason)),0)>0),
  CHECK(kind <> 'extractedFrom' OR (
    json_type(details,'$.originRevisionId') IS 'text' AND length(trim(details->>'$.originRevisionId'))>0 AND
    json_type(details,'$.part') IS 'text' AND length(trim(details->>'$.part'))>0))
) STRICT;
CREATE INDEX reverse_relation ON relation(target_adr_id,kind);
CREATE VIEW latest_relation AS SELECT r.adr_id AS source_adr_id,e.*
  FROM latest_revision r JOIN relation e ON e.source_revision_id=r.id;
CREATE TRIGGER check_relation BEFORE INSERT ON relation BEGIN
  SELECT RAISE(ABORT,'self reference') WHERE NEW.target_adr_id=
    (SELECT adr_id FROM revision WHERE id=NEW.source_revision_id);
  SELECT RAISE(ABORT,'extractedFrom: originRevisionId must belong to target ADR')
    WHERE NEW.kind='extractedFrom' AND NOT EXISTS (
      SELECT 1 FROM revision WHERE adr_id=NEW.target_adr_id AND id=(NEW.details->>'$.originRevisionId'));
END;
CREATE TRIGGER preserve_extraction_origin BEFORE DELETE ON revision
WHEN EXISTS(SELECT 1 FROM relation WHERE target_adr_id=OLD.adr_id AND kind='extractedFrom'
            AND (details->>'$.originRevisionId')=OLD.id)
BEGIN SELECT RAISE(ABORT,'preserve extraction origin'); END;
-- END relation-v4

-- 최초 ADR 전에 검토할 수 있다. 채택 시 정확한 결과 판본을 가리킨다.
CREATE TABLE review (
  id TEXT PRIMARY KEY, topic_id TEXT NOT NULL REFERENCES topic(id),
  project_id TEXT REFERENCES project(id), question TEXT NOT NULL,
  review_status_code TEXT NOT NULL CHECK(review_status_code IN ('PENDING','DEFERRED','COMPLETED')),
  review_outcome_code TEXT CHECK(review_outcome_code IN ('ADOPT','REJECT')),
  deferral_reason TEXT, result_revision_id TEXT REFERENCES revision(id),
  outcome_reason TEXT,
  -- 구형 기록에서만 적용 범위가 NULL일 수 있다.
  scope TEXT CHECK(scope IS NULL OR json_type(scope)='object'),
  base_revision_id TEXT REFERENCES revision(id),
  CHECK((review_status_code='COMPLETED')=(review_outcome_code IS NOT NULL)),
  CHECK(review_status_code<>'DEFERRED' OR deferral_reason IS NOT NULL),
  CHECK(deferral_reason IS NULL OR length(trim(deferral_reason, char(9,10,13,32)))>0),
  CHECK(outcome_reason IS NULL OR (review_status_code='COMPLETED'
    AND length(trim(outcome_reason, char(9,10,13,32)))>0)),
  CHECK((result_revision_id IS NOT NULL)=(review_outcome_code IS 'ADOPT'))
) STRICT;
CREATE INDEX pending_reviews ON review(project_id,review_status_code);
-- 검토의 시작 판본과 결과 판본 검증
CREATE INDEX reviews_by_base ON review(base_revision_id) WHERE base_revision_id IS NOT NULL;

-- 시작 판본은 범위가 더 넓어도 된다. 결과는 정확히 일치해야 한다.
CREATE VIEW invalid_review_result AS
SELECT v.id FROM review v
JOIN revision r ON r.id=v.result_revision_id JOIN adr a ON a.id=r.adr_id
WHERE v.topic_id<>a.topic_id OR v.project_id IS NOT a.project_id
 OR (v.scope IS NOT NULL AND (
   EXISTS (SELECT key,type,value FROM json_each(v.scope)
           EXCEPT SELECT key,type,value FROM json_each(r.scope))
   OR EXISTS (SELECT key,type,value FROM json_each(r.scope)
              EXCEPT SELECT key,type,value FROM json_each(v.scope))));

CREATE VIEW invalid_review_base AS
SELECT v.id FROM review v
JOIN revision b ON b.id=v.base_revision_id JOIN adr a ON a.id=b.adr_id
WHERE a.topic_id<>v.topic_id
 OR (a.project_id IS NOT v.project_id AND NOT EXISTS (
   SELECT 1 FROM project_adr_reference ref
   WHERE ref.project_id=v.project_id AND ref.source_adr_id=a.id AND (
     (ref.mode='PIN' AND ref.source_revision_id=b.id) OR
     (ref.mode='FOLLOW' AND a.project_id IS NULL AND json_type(b.scope,'$.common')='true'))))
 OR EXISTS (SELECT key,type,value FROM json_each(b.scope) WHERE key NOT IN ('projectId','common')
            EXCEPT SELECT key,type,value FROM json_each(v.scope));

CREATE TRIGGER review_anchor_insert BEFORE INSERT ON review BEGIN
  SELECT RAISE(ABORT,'review already exists') WHERE EXISTS(SELECT 1 FROM review WHERE id=NEW.id);
  SELECT RAISE(ABORT,'explicit review scope required') WHERE NEW.scope IS NULL
    OR json_type(NEW.scope) IS NOT 'object'
    OR (NEW.project_id IS NOT NULL AND (json_extract(NEW.scope,'$.projectId') IS NOT NEW.project_id
        OR json_type(NEW.scope,'$.common') IS NOT NULL))
    OR (NEW.project_id IS NULL AND (json_type(NEW.scope,'$.common') IS NOT 'true'
        OR json_type(NEW.scope,'$.projectId') IS NOT NULL))
    OR (json_type(NEW.scope,'$.screen') IS NOT NULL AND
       (json_type(NEW.scope,'$.screen')<>'text' OR trim(json_extract(NEW.scope,'$.screen'))=''))
    OR EXISTS(SELECT key FROM json_each(NEW.scope) GROUP BY key HAVING count(*)>1);
END;
CREATE TRIGGER freeze_review_anchor BEFORE UPDATE ON review
WHEN NEW.id<>OLD.id OR NEW.project_id IS NOT OLD.project_id OR NEW.topic_id<>OLD.topic_id
  OR NEW.scope IS NOT OLD.scope OR NEW.base_revision_id IS NOT OLD.base_revision_id
BEGIN SELECT RAISE(ABORT,'keep original review scope and base'); END;
CREATE TRIGGER check_review_insert AFTER INSERT ON review BEGIN
  SELECT RAISE(ABORT,'wrong review base') WHERE EXISTS(SELECT 1 FROM invalid_review_base WHERE id=NEW.id);
  SELECT RAISE(ABORT,'wrong review target') WHERE EXISTS(SELECT 1 FROM invalid_review_result WHERE id=NEW.id);
END;
CREATE TRIGGER check_review_update AFTER UPDATE ON review BEGIN
  SELECT RAISE(ABORT,'legacy review scope unknown') WHERE NEW.scope IS NULL AND
    (NEW.review_status_code<>OLD.review_status_code OR NEW.result_revision_id IS NOT OLD.result_revision_id);
  SELECT RAISE(ABORT,'wrong review base') WHERE EXISTS(SELECT 1 FROM invalid_review_base WHERE id=NEW.id);
  SELECT RAISE(ABORT,'wrong review target') WHERE EXISTS(SELECT 1 FROM invalid_review_result WHERE id=NEW.id);
END;
-- 이름만으로 설계 대안의 동일성을 판단하지 않는다.
CREATE TABLE alternative (
  id TEXT PRIMARY KEY,
  project_id TEXT REFERENCES project(id), -- 재사용 가능한 대안은 NULL
  name TEXT NOT NULL CHECK(length(trim(name))>0),
  design_description TEXT NOT NULL CHECK(length(trim(design_description))>0)
) STRICT;
CREATE INDEX alternative_by_name ON alternative(name COLLATE NOCASE);

CREATE TABLE review_alternative (
  review_id TEXT NOT NULL REFERENCES review(id),
  alternative_id TEXT NOT NULL REFERENCES alternative(id),
  role TEXT NOT NULL CHECK(role IN ('subject','comparison')),
  context TEXT NOT NULL CHECK(length(trim(context))>0),
  retention_reason TEXT NOT NULL CHECK(length(trim(retention_reason))>0),
  PRIMARY KEY(review_id,alternative_id)
) STRICT;
CREATE UNIQUE INDEX one_subject_per_review ON review_alternative(review_id) WHERE role='subject';
CREATE INDEX reviews_by_alternative ON review_alternative(alternative_id,review_id);
CREATE VIEW alternative_history AS
SELECT ra.*, r.topic_id, r.project_id, r.review_status_code,
  CASE WHEN ra.role='subject' THEN r.review_outcome_code END AS proposal_outcome,
  CASE WHEN ra.role='subject' THEN r.result_revision_id END AS adopted_revision_id
FROM review_alternative ra JOIN review r ON r.id=ra.review_id;

-- 공통 대안이나 해당 프로젝트의 대안을 검토할 수 있다.
CREATE VIEW invalid_alternative_scope AS
SELECT ra.review_id,ra.alternative_id FROM review_alternative ra
JOIN review r ON r.id=ra.review_id JOIN alternative a ON a.id=ra.alternative_id
WHERE a.project_id IS NOT NULL AND a.project_id IS NOT r.project_id;
CREATE TRIGGER check_option_scope AFTER INSERT ON review_alternative BEGIN
  SELECT RAISE(ABORT,'different alternative scope') WHERE EXISTS
    (SELECT 1 FROM invalid_alternative_scope WHERE review_id=NEW.review_id AND alternative_id=NEW.alternative_id);
END;
CREATE TRIGGER check_option_move AFTER UPDATE OF review_id,alternative_id ON review_alternative BEGIN
  SELECT RAISE(ABORT,'different alternative scope') WHERE EXISTS
    (SELECT 1 FROM invalid_alternative_scope WHERE review_id=NEW.review_id AND alternative_id=NEW.alternative_id);
END;
CREATE TRIGGER check_review_move AFTER UPDATE OF project_id ON review BEGIN
  SELECT RAISE(ABORT,'different alternative scope') WHERE EXISTS
    (SELECT 1 FROM invalid_alternative_scope WHERE review_id=NEW.id);
END;
CREATE TRIGGER check_option_owner AFTER UPDATE OF project_id ON alternative BEGIN
  SELECT RAISE(ABORT,'different alternative scope') WHERE EXISTS
    (SELECT 1 FROM invalid_alternative_scope WHERE alternative_id=NEW.id);
END;

CREATE TABLE utterance (
  id TEXT PRIMARY KEY, review_id TEXT NOT NULL REFERENCES review(id),
  seq INTEGER NOT NULL CHECK(seq>0), speaker TEXT NOT NULL CHECK(speaker IN ('user','assistant')),
  original TEXT NOT NULL, source_key TEXT, UNIQUE(review_id,seq), UNIQUE(review_id,source_key)
) STRICT;

-- 검토와 판본에서 근거를 공유할 수 있다.
CREATE TABLE evidence (
  id TEXT PRIMARY KEY, kind TEXT NOT NULL CHECK(kind IN ('incident','experiment','check','run')),
  recorded_at TEXT NOT NULL, parent_id TEXT REFERENCES evidence(id),
  data TEXT NOT NULL CHECK(json_type(data)='object'),
  CHECK(parent_id IS NULL OR parent_id<>id),
  CHECK(kind<>'run' OR parent_id IS NOT NULL)
) STRICT;
CREATE TRIGGER check_run BEFORE INSERT ON evidence WHEN NEW.kind='run' BEGIN
  SELECT RAISE(ABORT,'expected check') WHERE NOT EXISTS
    (SELECT 1 FROM evidence WHERE id=NEW.parent_id AND kind='check');
END;
CREATE TABLE revision_evidence (
  revision_id TEXT NOT NULL REFERENCES revision(id), evidence_id TEXT NOT NULL REFERENCES evidence(id),
  PRIMARY KEY(revision_id,evidence_id)
) STRICT;
-- NULL은 검토 전체를 뜻한다. 여러 대안이 같은 실험을 참조할 수 있다.
CREATE TABLE review_evidence (
  review_id TEXT NOT NULL REFERENCES review(id),
  evidence_id TEXT NOT NULL REFERENCES evidence(id),
  alternative_id TEXT,
  FOREIGN KEY(review_id,alternative_id) REFERENCES review_alternative(review_id,alternative_id),
  UNIQUE(review_id,alternative_id,evidence_id)
) STRICT;
CREATE UNIQUE INDEX review_wide_evidence ON review_evidence(review_id,evidence_id)
  WHERE alternative_id IS NULL;

-- 사전 정의는 공통이며 의미 범위와 값의 제약은 다르다.
CREATE TABLE glossary (
  id TEXT PRIMARY KEY,
  meaning_scope TEXT NOT NULL COLLATE NOCASE,
  english_name TEXT NOT NULL COLLATE NOCASE,
  definition_ko TEXT NOT NULL,
  logical_domain_id TEXT REFERENCES logical_domain(id),
  CHECK(meaning_scope NOT IN ('','-') AND meaning_scope=trim(meaning_scope, char(9,10,13,32))),
  CHECK(english_name NOT IN ('','-') AND english_name=trim(english_name, char(9,10,13,32))),
  CHECK(length(trim(definition_ko, char(9,10,13,32)))>0)
) STRICT;
CREATE UNIQUE INDEX glossary_shared ON glossary(meaning_scope,english_name);
CREATE TABLE logical_domain (
  id TEXT PRIMARY KEY, name TEXT NOT NULL UNIQUE COLLATE NOCASE CHECK(length(trim(name))>0),
  constraint_ko TEXT NOT NULL CHECK(length(trim(constraint_ko))>0),
  code_group_id TEXT REFERENCES glossary(id)
) STRICT;

-- 같은 단어를 여러 위치와 용어에 재사용할 수 있다.
CREATE TABLE word (
  id TEXT PRIMARY KEY, spelling TEXT NOT NULL UNIQUE COLLATE NOCASE CHECK(length(trim(spelling))>0),
  meaning_ko TEXT NOT NULL CHECK(length(trim(meaning_ko))>0)
) STRICT;
CREATE TABLE term_component (
  term_id TEXT NOT NULL REFERENCES glossary(id),
  position INTEGER NOT NULL CHECK(position>0),
  word_id TEXT NOT NULL REFERENCES word(id),
  PRIMARY KEY(term_id,position)
) STRICT;
-- 저장 전에 전체 구성과 순서를 확인한다.
CREATE VIEW invalid_components AS
SELECT g.id FROM glossary g LEFT JOIN term_component c ON g.id=c.term_id
LEFT JOIN word w ON w.id=c.word_id
GROUP BY g.id
HAVING count(c.position)=0 OR max(c.position)<>count(c.position)
 OR lower(group_concat(w.spelling,' ' ORDER BY c.position))<>lower(g.english_name);

-- 표기는 단어나 특정 범위의 정의에 속한다. 전역 유일성을 가정하지 않는다.
CREATE TABLE naming_form (
  id TEXT PRIMARY KEY,
  term_id TEXT REFERENCES glossary(id), word_id TEXT REFERENCES word(id),
  form_kind TEXT NOT NULL CHECK(form_kind IN ('abbreviation','source','example','candidate')),
  spelling TEXT NOT NULL CHECK(length(trim(spelling))>0),
  usage_scope TEXT NOT NULL CHECK(length(trim(usage_scope))>0),
  CHECK((term_id IS NULL)<>(word_id IS NULL)),
  UNIQUE(term_id,form_kind,spelling,usage_scope),
  UNIQUE(word_id,form_kind,spelling,usage_scope)
) STRICT;
CREATE TABLE code_meaning (
  id TEXT PRIMARY KEY,
  group_term_id TEXT NOT NULL REFERENCES glossary(id),
  meaning_name TEXT NOT NULL COLLATE NOCASE CHECK(length(trim(meaning_name))>0),
  definition_ko TEXT NOT NULL CHECK(length(trim(definition_ko))>0),
  recommended_code TEXT NOT NULL COLLATE NOCASE CHECK(length(trim(recommended_code))>0),
  UNIQUE(group_term_id,meaning_name), UNIQUE(group_term_id,recommended_code)
) STRICT;
PRAGMA user_version=4;
COMMIT;
