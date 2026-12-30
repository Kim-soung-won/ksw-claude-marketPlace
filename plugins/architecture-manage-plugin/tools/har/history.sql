-- v2 초기화의 마지막 단계다.

CREATE TRIGGER freeze_adr BEFORE UPDATE OF id,topic_id,project_id ON adr
WHEN EXISTS(SELECT 1 FROM revision WHERE adr_id=OLD.id)
BEGIN SELECT RAISE(ABORT,'preserve identity'); END;
CREATE TRIGGER freeze_adr_delete BEFORE DELETE ON adr
WHEN EXISTS(SELECT 1 FROM revision WHERE adr_id=OLD.id)
BEGIN SELECT RAISE(ABORT,'preserve identity'); END;
CREATE TRIGGER closed_review BEFORE UPDATE ON review
WHEN OLD.review_status_code='COMPLETED'
BEGIN SELECT RAISE(ABORT,'review closed'); END;
CREATE TRIGGER closed_review_delete BEFORE DELETE ON review
WHEN OLD.review_status_code='COMPLETED'
BEGIN SELECT RAISE(ABORT,'review closed'); END;
CREATE TRIGGER no_late_utterance BEFORE INSERT ON utterance
WHEN (SELECT review_status_code FROM review WHERE id=NEW.review_id)='COMPLETED'
BEGIN SELECT RAISE(ABORT,'review closed'); END;
-- BEGIN relation-guards
CREATE TRIGGER freeze_relation_UPDATE BEFORE UPDATE ON relation
        BEGIN SELECT RAISE(ABORT,'preserve relation'); END;
CREATE TRIGGER freeze_relation_DELETE BEFORE DELETE ON relation
        BEGIN SELECT RAISE(ABORT,'preserve relation'); END;
CREATE TRIGGER no_late_edge BEFORE INSERT ON relation
WHEN EXISTS(SELECT 1 FROM revision WHERE id=NEW.source_revision_id)
BEGIN SELECT RAISE(ABORT,'revision closed'); END;
-- END relation-guards
CREATE TRIGGER check_prepared_edges BEFORE INSERT ON revision
WHEN EXISTS(SELECT 1 FROM relation WHERE source_revision_id=NEW.id AND target_adr_id=NEW.adr_id)
BEGIN SELECT RAISE(ABORT,'self reference'); END;
CREATE TRIGGER freeze_review_alternative_INSERT BEFORE INSERT ON review_alternative
        WHEN EXISTS(SELECT 1 FROM review WHERE id IN (NEW.review_id) AND review_status_code='COMPLETED')
        BEGIN SELECT RAISE(ABORT,'review closed'); END;
CREATE TRIGGER freeze_review_alternative_UPDATE BEFORE UPDATE ON review_alternative
        WHEN EXISTS(SELECT 1 FROM review WHERE id IN (OLD.review_id,NEW.review_id) AND review_status_code='COMPLETED')
        BEGIN SELECT RAISE(ABORT,'review closed'); END;
CREATE TRIGGER freeze_review_alternative_DELETE BEFORE DELETE ON review_alternative
        WHEN EXISTS(SELECT 1 FROM review WHERE id IN (OLD.review_id) AND review_status_code='COMPLETED')
        BEGIN SELECT RAISE(ABORT,'review closed'); END;
CREATE TRIGGER freeze_review_evidence_INSERT BEFORE INSERT ON review_evidence
        WHEN EXISTS(SELECT 1 FROM review WHERE id IN (NEW.review_id) AND review_status_code='COMPLETED')
        BEGIN SELECT RAISE(ABORT,'review closed'); END;
CREATE TRIGGER freeze_review_evidence_UPDATE BEFORE UPDATE ON review_evidence
        WHEN EXISTS(SELECT 1 FROM review WHERE id IN (OLD.review_id,NEW.review_id) AND review_status_code='COMPLETED')
        BEGIN SELECT RAISE(ABORT,'review closed'); END;
CREATE TRIGGER freeze_review_evidence_DELETE BEFORE DELETE ON review_evidence
        WHEN EXISTS(SELECT 1 FROM review WHERE id IN (OLD.review_id) AND review_status_code='COMPLETED')
        BEGIN SELECT RAISE(ABORT,'review closed'); END;
CREATE TRIGGER freeze_utterance_UPDATE BEFORE UPDATE ON utterance
        BEGIN SELECT RAISE(ABORT,'preserve utterance'); END;
CREATE TRIGGER freeze_utterance_DELETE BEFORE DELETE ON utterance
        BEGIN SELECT RAISE(ABORT,'preserve utterance'); END;
CREATE TRIGGER freeze_evidence_UPDATE BEFORE UPDATE ON evidence
        BEGIN SELECT RAISE(ABORT,'preserve evidence'); END;
CREATE TRIGGER freeze_evidence_DELETE BEFORE DELETE ON evidence
        BEGIN SELECT RAISE(ABORT,'preserve evidence'); END;
CREATE TRIGGER freeze_revision_evidence_UPDATE BEFORE UPDATE ON revision_evidence
        BEGIN SELECT RAISE(ABORT,'preserve revision_evidence'); END;
CREATE TRIGGER freeze_revision_evidence_DELETE BEFORE DELETE ON revision_evidence
        BEGIN SELECT RAISE(ABORT,'preserve revision_evidence'); END;
CREATE TRIGGER preserve_closed_option BEFORE UPDATE ON alternative
WHEN EXISTS (SELECT 1 FROM review_alternative ra JOIN review r ON r.id=ra.review_id
             WHERE ra.alternative_id=OLD.id AND r.review_status_code='COMPLETED')
BEGIN SELECT RAISE(ABORT,'preserve reviewed alternative'); END;
CREATE TRIGGER preserve_closed_option_delete BEFORE DELETE ON alternative
WHEN EXISTS (SELECT 1 FROM review_alternative ra JOIN review r ON r.id=ra.review_id
             WHERE ra.alternative_id=OLD.id AND r.review_status_code='COMPLETED')
BEGIN SELECT RAISE(ABORT,'preserve reviewed alternative'); END;

-- 설치 트랜잭션에서 기존 보호 규칙을 교체한다.
DROP TRIGGER no_revision_delete;

CREATE TRIGGER no_revision_delete BEFORE DELETE ON revision
WHEN NOT EXISTS (
  SELECT 1 FROM correction c
  JOIN revision kept ON kept.id=c.revision_id
  JOIN adr dst ON dst.id=kept.adr_id AND dst.project_id=c.project_id
  JOIN adr src ON src.id=OLD.adr_id AND src.topic_id=dst.topic_id
  WHERE c.id=correction_for(OLD.adr_id,OLD.id)
    AND src.project_id<>dst.project_id AND length(trim(c.reason))>0
)
BEGIN SELECT RAISE(ABORT,'preserve original'); END;
