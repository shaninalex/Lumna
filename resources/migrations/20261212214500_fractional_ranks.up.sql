ALTER TABLE stages ADD COLUMN position_rank TEXT NOT NULL DEFAULT 'a0';

WITH ordered AS (
	SELECT id, ROW_NUMBER() OVER (PARTITION BY scope_id ORDER BY position ASC, id ASC) - 1 AS rn
	FROM stages
)
UPDATE stages
SET position_rank = 'd' || printf('%04d', (SELECT rn FROM ordered WHERE ordered.id = stages.id));

ALTER TABLE stages DROP COLUMN position;
ALTER TABLE stages RENAME COLUMN position_rank TO position;

ALTER TABLE work_items ADD COLUMN rank_text TEXT NOT NULL DEFAULT 'a0';

WITH ordered AS (
	SELECT id, ROW_NUMBER() OVER (PARTITION BY scope_id, stage_id ORDER BY rank ASC, id ASC) - 1 AS rn
	FROM work_items
)
UPDATE work_items
SET rank_text = 'd' || printf('%04d', (SELECT rn FROM ordered WHERE ordered.id = work_items.id));

ALTER TABLE work_items DROP COLUMN rank;
ALTER TABLE work_items RENAME COLUMN rank_text TO rank;
