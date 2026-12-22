-- 입력은 :project_id와 UTC 초 단위 :as_of다.
-- 세부 범위와 대체, 예외, 충돌을 판단하기 전의 후보 목록이다.
WITH RECURSIVE
following(adr_id,since) AS (
  SELECT source_adr_id,max(starts_at) FROM project_adr_reference
  WHERE project_id=:project_id AND mode='FOLLOW' AND starts_at<=:as_of
  GROUP BY source_adr_id
),
chain(id,adr_id,prior,depth) AS (
  SELECT r.id,r.adr_id,r.previous_id,0 FROM latest_revision r JOIN adr a ON a.id=r.adr_id
  WHERE a.project_id=:project_id OR a.project_id IS NULL
  UNION ALL
  SELECT r.id,r.adr_id,r.previous_id,chain.depth+1
  FROM chain JOIN revision r ON r.id=chain.prior
),
ranked AS (
  SELECT r.id,r.adr_id,
    row_number() OVER(PARTITION BY r.adr_id ORDER BY chain.depth) AS pos
  FROM chain JOIN revision r ON chain.id=r.id
  WHERE r.effective_start_utc<=:as_of
),
eligible AS (SELECT id,adr_id FROM ranked WHERE pos=1),
picked AS (
  SELECT e.id,'own' AS origin FROM eligible e JOIN adr a ON a.id=e.adr_id
  WHERE a.project_id=:project_id
  UNION ALL
  SELECT e.id,'common' FROM eligible e JOIN following f ON f.adr_id=e.adr_id
  JOIN revision r ON r.id=e.id
  WHERE json_type(r.scope,'$.common')='true' AND json_type(r.scope,'$.projectId') IS NULL
    AND NOT EXISTS (
      SELECT 1 FROM eligible w JOIN adr a ON a.id=w.adr_id
      JOIN revision v ON v.id=w.id JOIN relation t ON t.source_revision_id=w.id
      WHERE a.project_id=:project_id AND t.kind='retires' AND t.target_adr_id=f.adr_id
        AND v.effective_start_utc>=f.since
        AND json_extract(v.scope,'$.projectId')=:project_id
        AND NOT EXISTS (SELECT 1 FROM json_each(v.scope) WHERE key<>'projectId')
    )
  UNION ALL
  SELECT e.id,'policy' FROM eligible e JOIN adr a ON a.id=e.adr_id JOIN revision r ON r.id=e.id
  WHERE a.project_id IS NULL AND adr_flag(r.raw,'policy')=1
    AND json_type(r.scope,'$.common')='true' AND json_type(r.scope,'$.projectId') IS NULL
    AND e.adr_id NOT IN (SELECT adr_id FROM following)
    AND NOT EXISTS (
      SELECT 1 FROM eligible w JOIN adr o ON o.id=w.adr_id
      JOIN revision v ON v.id=w.id JOIN relation t ON t.source_revision_id=w.id
      WHERE o.project_id=:project_id AND t.kind='retires' AND t.target_adr_id=e.adr_id
        AND json_extract(v.scope,'$.projectId')=:project_id
        AND NOT EXISTS (SELECT 1 FROM json_each(v.scope) WHERE key<>'projectId')
    )
  UNION ALL
  SELECT i.source_revision_id,'inherited' FROM project_adr_reference i
  JOIN project p ON p.id=i.project_id JOIN adr a ON a.id=i.source_adr_id
  WHERE i.project_id=:project_id AND i.mode='PIN' AND i.starts_at<=:as_of
    AND i.starts_at=p.forked_at AND a.project_id=p.parent_id

)
SELECT r.adr_id,r.id,r.scope,r.decision_statement,p.origin
FROM picked p JOIN revision r ON r.id=p.id
WHERE r.effective_start_utc<=:as_of AND EXISTS (
  SELECT 1 FROM project WHERE id=:project_id AND archived_at IS NULL AND
  (forked_at IS NULL OR forked_at<=:as_of)
);
