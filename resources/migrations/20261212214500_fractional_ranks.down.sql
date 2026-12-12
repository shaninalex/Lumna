ALTER TABLE work_items ADD COLUMN rank_num NUMERIC;

WITH ordered AS (
	SELECT id, ROW_NUMBER() OVER (PARTITION BY scope_id, stage_id ORDER BY rank ASC, id ASC) AS rn
	FROM work_items
)
UPDATE work_items
SET rank_num = (SELECT rn FROM ordered WHERE ordered.id = work_items.id);

ALTER TABLE work_items DROP COLUMN rank;
ALTER TABLE work_items RENAME COLUMN rank_num TO rank;

ALTER TABLE stages ADD COLUMN position_num NUMERIC;

WITH ordered AS (
	SELECT id, ROW_NUMBER() OVER (PARTITION BY scope_id ORDER BY position ASC, id ASC) AS rn
	FROM stages
)
UPDATE stages
SET position_num = (SELECT rn FROM ordered WHERE ordered.id = stages.id);

ALTER TABLE stages DROP COLUMN position;
ALTER TABLE stages RENAME COLUMN position_num TO position;
