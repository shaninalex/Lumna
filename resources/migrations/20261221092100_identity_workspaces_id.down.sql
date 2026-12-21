CREATE TABLE identity_workspaces_old
(
	identity_id  INTEGER NOT NULL,
	workspace_id INTEGER NOT NULL,
	created_at   DATETIME DEFAULT CURRENT_TIMESTAMP,
	role         TEXT    NOT NULL DEFAULT 'member',

	PRIMARY KEY (identity_id, workspace_id),
	FOREIGN KEY (identity_id) REFERENCES identities (id) ON DELETE CASCADE,
	FOREIGN KEY (workspace_id) REFERENCES workspaces (id) ON DELETE CASCADE
);

INSERT INTO identity_workspaces_old (identity_id, workspace_id, created_at, role)
SELECT identity_id, workspace_id, created_at, role
FROM identity_workspaces;

DROP TABLE identity_workspaces;
ALTER TABLE identity_workspaces_old RENAME TO identity_workspaces;
