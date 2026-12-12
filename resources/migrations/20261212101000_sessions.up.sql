DROP TABLE IF EXISTS refresh_tokens;

CREATE TABLE sessions
(
	id                  INTEGER PRIMARY KEY AUTOINCREMENT,
	identity_id         INTEGER  NOT NULL,
	token_hash          TEXT     NOT NULL,
	ip                  TEXT,
	user_agent          TEXT,
	created_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	last_seen_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	idle_expires_at     DATETIME NOT NULL,
	absolute_expires_at DATETIME NOT NULL,
	sudo_until          DATETIME NULL,
	revoked_at          DATETIME NULL,
	revoked_reason      TEXT     NULL,

	FOREIGN KEY (identity_id) REFERENCES identities (id) ON DELETE CASCADE ON UPDATE CASCADE
);

CREATE UNIQUE INDEX uni_sessions_token_hash ON sessions (token_hash);
CREATE INDEX idx_sessions_identity_id ON sessions (identity_id);
CREATE INDEX idx_sessions_expires_at ON sessions (idle_expires_at, absolute_expires_at);
