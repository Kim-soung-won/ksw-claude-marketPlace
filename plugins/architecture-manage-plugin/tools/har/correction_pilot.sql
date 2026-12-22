-- 교정한 판단별로 한 행을 기록한다.
BEGIN;
CREATE TABLE correction (
  id TEXT PRIMARY KEY,
  project_id TEXT NOT NULL REFERENCES project(id),
  recorded_at TEXT NOT NULL,
  initial_judgment TEXT NOT NULL CHECK(length(trim(initial_judgment))>0),
  corrected_judgment TEXT NOT NULL CHECK(length(trim(corrected_judgment))>0),
  reason TEXT,
  revision_id TEXT REFERENCES revision(id),
  review_id TEXT REFERENCES review(id),
  glossary_id TEXT REFERENCES glossary(id),
  c4_model_id TEXT CHECK(c4_model_id IS NULL OR length(trim(c4_model_id))>0),
  c4_element_id TEXT CHECK(c4_element_id IS NULL OR length(trim(c4_element_id))>0),
  CHECK(c4_element_id IS NULL OR c4_model_id IS NOT NULL),
  CHECK(coalesce(revision_id,review_id,glossary_id,c4_model_id) IS NOT NULL)
) STRICT;
-- 공통 정의의 범위를 유지하면서 참조한다.
CREATE VIEW correction_scope_conflict AS
SELECT c.id FROM correction c
LEFT JOIN revision v ON v.id=c.revision_id
LEFT JOIN adr a ON a.id=v.adr_id
LEFT JOIN review r ON r.id=c.review_id
LEFT JOIN glossary g ON g.id=c.glossary_id
WHERE a.project_id<>c.project_id OR r.project_id<>c.project_id OR g.project_id<>c.project_id;
CREATE TRIGGER check_correction_scope AFTER INSERT ON correction BEGIN
  SELECT RAISE(ABORT,'correction scope mismatch')
    WHERE EXISTS(SELECT 1 FROM correction_scope_conflict WHERE id=NEW.id);
END;
CREATE TRIGGER check_correction_scope_update AFTER UPDATE ON correction BEGIN
  SELECT RAISE(ABORT,'correction scope mismatch')
    WHERE EXISTS(SELECT 1 FROM correction_scope_conflict WHERE id=NEW.id);
END;
COMMIT;
