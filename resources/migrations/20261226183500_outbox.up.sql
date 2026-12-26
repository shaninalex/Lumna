CREATE TABLE outbox
(
	id           INTEGER  PRIMARY KEY AUTOINCREMENT,
	event_id     TEXT     NOT NULL,
	event_type   TEXT     NOT NULL,
	subscriber   TEXT     NOT NULL,
	payload      TEXT     NOT NULL,
	headers      TEXT     NULL,
	status       TEXT     NOT NULL DEFAULT 'pending'
		CHECK (status IN ('pending', 'processing', 'completed', 'dead')),
	attempts     INTEGER  NOT NULL DEFAULT 0,
	max_attempts INTEGER  NOT NULL DEFAULT 10,
	next_run_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	locked_until DATETIME NULL,
	last_error   TEXT     NULL,
	created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	processed_at DATETIME NULL
);

CREATE UNIQUE INDEX uni_outbox_event_subscriber
	ON outbox (event_id, subscriber);

CREATE INDEX idx_outbox_pending
	ON outbox (next_run_at, id)
	WHERE status = 'pending';

CREATE INDEX idx_outbox_processing
	ON outbox (locked_until)
	WHERE status = 'processing';

CREATE INDEX idx_outbox_cleanup
	ON outbox (processed_at)
	WHERE status = 'completed';
