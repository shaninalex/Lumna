CREATE TABLE identity_workspaces_new
(
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	identity_id  INTEGER  NOT NULL,
	workspace_id INTEGER  NOT NULL,
	created_at   DATETIME DEFAULT CURRENT_TIMESTAMP,
	role         TEXT     NOT NULL DEFAULT 'member',

	CONSTRAINT uni_identity_workspaces_identity_workspace UNIQUE (identity_id, workspace_id),
	FOREIGN KEY (identity_id) REFERENCES identities (id) ON DELETE CASCADE,
	FOREIGN KEY (workspace_id) REFERENCES workspaces (id) ON DELETE CASCADE
);

INSERT INTO identity_workspaces_new (identity_id, workspace_id, created_at, role)
SELECT identity_id, workspace_id, created_at, role
FROM identity_workspaces
ORDER BY created_at ASC, workspace_id ASC, identity_id ASC;

DROP TABLE identity_workspaces;
ALTER TABLE identity_workspaces_new RENAME TO identity_workspaces;
