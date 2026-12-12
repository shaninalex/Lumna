DROP TABLE IF EXISTS sessions;

CREATE TABLE refresh_tokens
(
	id          integer PRIMARY KEY AUTOINCREMENT,
	identity_id integer  NOT NULL,
	hash        text     NOT NULL,
	client_id   text,
	scopes      text,
	expires_at  datetime NOT NULL,
	revoked     numeric  NOT NULL DEFAULT false,
	created_at  datetime          DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (identity_id) REFERENCES identities (id) ON DELETE CASCADE ON UPDATE CASCADE
);
