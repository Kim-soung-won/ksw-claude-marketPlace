-- 기본 스키마 이후 적용한다.
BEGIN;
CREATE TABLE alternative_relation (
  alternative_id TEXT NOT NULL REFERENCES alternative(id),
  kind TEXT NOT NULL CHECK(kind IN ('extends','relatedTo')),
  target_id TEXT NOT NULL REFERENCES alternative(id),
  reason TEXT NOT NULL CHECK(length(trim(reason))>0),
  PRIMARY KEY(alternative_id,kind,target_id),
  CHECK(alternative_id<>target_id),
  CHECK(kind<>'relatedTo' OR alternative_id<target_id)
) STRICT;
CREATE INDEX alternatives_by_target ON alternative_relation(target_id,kind,alternative_id);

-- 직접 확장한 대안만 따라간다. 비교는 계승 관계를 만들지 않는다.
CREATE TRIGGER no_extension_cycle BEFORE INSERT ON alternative_relation
WHEN NEW.kind='extends' BEGIN
  SELECT RAISE(ABORT,'extension cycle') WHERE EXISTS (
    WITH RECURSIVE ancestors(id) AS (
      SELECT NEW.target_id
      UNION
      SELECT e.target_id FROM alternative_relation e
      JOIN ancestors a ON e.alternative_id=a.id WHERE e.kind='extends'
    )
    SELECT 1 FROM ancestors WHERE id=NEW.alternative_id
  );
END;
CREATE TRIGGER replace_relation_endpoints
BEFORE UPDATE OF alternative_id,kind,target_id ON alternative_relation BEGIN
  SELECT RAISE(ABORT,'replace relationship to change endpoints or type');
END;
CREATE VIEW alternative_relations(alternative_id,kind,target_id,reason) AS
  SELECT alternative_id,kind,target_id,reason FROM alternative_relation
  UNION ALL
  SELECT target_id,kind,alternative_id,reason FROM alternative_relation WHERE kind='relatedTo';
COMMIT;
